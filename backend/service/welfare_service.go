package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"time"

	"gameops/backend/global"
	"gameops/backend/model"
	redisutil "gameops/backend/utils/redis"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type WelfareService struct {
	cache *redisutil.Cache
}

func NewWelfareService() *WelfareService {
	return &WelfareService{cache: redisutil.NewCache(global.Redis)}
}

type WelfareItemInput struct {
	ItemID   uint64 `json:"itemId" binding:"required"`
	ItemName string `json:"itemName" binding:"required"`
	Amount   int64  `json:"amount" binding:"required"`
}

type WelfareCreateRequest struct {
	TaskName    string             `json:"taskName" binding:"required"`
	ScopeType   int8               `json:"scopeType" binding:"required"`
	ChannelCode string             `json:"channelCode"`
	ServerID    uint64             `json:"serverId"`
	MinLevel    int                `json:"minLevel"`
	MailTitle   string             `json:"mailTitle" binding:"required"`
	MailContent string             `json:"mailContent" binding:"required"`
	ExecMode    int8               `json:"execMode" binding:"required"`
	ExecuteAt   string             `json:"executeAt"`
	LimitCount  int                `json:"limitCount"`
	Items       []WelfareItemInput `json:"items" binding:"required"`
}

type WelfareListQuery struct {
	Status  int
	StartAt string
	EndAt   string
}

type WelfareProgress struct {
	TaskID       uint64 `json:"taskId"`
	Total       int64  `json:"total"`
	Success     int64  `json:"success"`
	Failed      int64  `json:"failed"`
	Processed   int64  `json:"processed"`
	Percent     int64  `json:"percent"`
	Status      int8   `json:"status"`
	UpdatedAt   string `json:"updatedAt"`
	FromCache   bool   `json:"fromCache"`
}

type welfareTarget struct {
	UID      uint64
	RoleID   uint64
	ServerID uint64
}

type welfareFailure struct {
	Target welfareTarget
	Reason string
}

func (s *WelfareService) CreateTask(req WelfareCreateRequest, adminID uint64, operator string) (*model.GameWelfareTask, error) {
	if len(req.Items) == 0 {
		return nil, errors.New("至少配置一个道具")
	}
	for _, item := range req.Items {
		if item.Amount <= 0 {
			return nil, errors.New("道具数量必须大于0")
		}
	}
	executeAt := time.Now()
	if req.ExecMode == 2 {
		if req.ExecuteAt == "" {
			return nil, errors.New("定时执行必须选择执行时间")
		}
		parsed, err := time.ParseInLocation("2006-01-02 15:04:05", req.ExecuteAt, time.Local)
		if err != nil {
			return nil, err
		}
		executeAt = parsed
	}
	if req.LimitCount < 0 {
		return nil, errors.New("发放上限不能小于0")
	}
	task := &model.GameWelfareTask{
		TaskName:    req.TaskName,
		ScopeType:   req.ScopeType,
		ChannelCode: req.ChannelCode,
		ServerID:    req.ServerID,
		MinLevel:    req.MinLevel,
		MailTitle:   req.MailTitle,
		MailContent: req.MailContent,
		ExecMode:    req.ExecMode,
		ExecuteAt:   executeAt,
		LimitCount:  req.LimitCount,
		Status:      model.WelfareStatusPending,
		CreatedBy:   adminID,
		BaseModel:   model.BaseModel{Operator: operator},
	}
	err := global.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(task).Error; err != nil {
			return err
		}
		items := make([]model.GameWelfareItem, 0, len(req.Items))
		for _, item := range req.Items {
			items = append(items, model.GameWelfareItem{
				TaskID:    task.ID,
				ItemID:    item.ItemID,
				ItemName:  item.ItemName,
				Amount:    item.Amount,
				BaseModel: model.BaseModel{Operator: operator},
			})
		}
		return tx.Create(&items).Error
	})
	return task, err
}

func (s *WelfareService) ListTasks(pageNum, pageSize int, q WelfareListQuery) ([]model.GameWelfareTask, int64, error) {
	db := global.DB.Model(&model.GameWelfareTask{}).Preload("Items")
	if q.Status > 0 {
		db = db.Where("status = ?", q.Status)
	}
	if q.StartAt != "" {
		db = db.Where("created_at >= ?", q.StartAt)
	}
	if q.EndAt != "" {
		db = db.Where("created_at <= ?", q.EndAt)
	}
	var total int64
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var list []model.GameWelfareTask
	err := db.Order("id desc").Limit(pageSize).Offset((pageNum - 1) * pageSize).Find(&list).Error
	return list, total, err
}

func (s *WelfareService) CancelTask(taskID uint64, operator string) error {
	result := global.DB.Model(&model.GameWelfareTask{}).
		Where("id = ? AND status = ?", taskID, model.WelfareStatusPending).
		Updates(map[string]interface{}{"status": model.WelfareStatusCanceled, "operator": operator})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return errors.New("只有待执行任务可取消")
	}
	return nil
}

func (s *WelfareService) Progress(ctx context.Context, taskID uint64) (*WelfareProgress, error) {
	key := redisutil.WelfareTaskProgressKey(taskID)
	values, err := s.cache.HGetAll(ctx, key)
	if err != nil {
		return nil, err
	}
	if len(values) > 0 {
		progress := progressFromMap(taskID, values)
		progress.FromCache = true
		return progress, nil
	}
	var task model.GameWelfareTask
	if err := global.DB.First(&task, taskID).Error; err != nil {
		return nil, err
	}
	total := int64(task.TotalCount)
	success := int64(task.SuccessCount)
	failed := int64(task.FailCount)
	percent := int64(0)
	if total > 0 {
		percent = (success + failed) * 100 / total
	}
	return &WelfareProgress{
		TaskID:     taskID,
		Total:      total,
		Success:    success,
		Failed:     failed,
		Processed:  success + failed,
		Percent:    percent,
		Status:     task.Status,
		UpdatedAt:  task.UpdatedAt.Format(time.RFC3339),
		FromCache: false,
	}, nil
}

func (s *WelfareService) Failures(pageNum, pageSize int, taskID uint64) ([]model.GameWelfareFail, int64, error) {
	db := global.DB.Model(&model.GameWelfareFail{}).Where("task_id = ?", taskID)
	var total int64
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var list []model.GameWelfareFail
	err := db.Order("id desc").Limit(pageSize).Offset((pageNum - 1) * pageSize).Find(&list).Error
	return list, total, err
}

func (s *WelfareService) RetryFailures(sourceTaskID uint64, adminID uint64, operator string) (*model.GameWelfareTask, error) {
	var source model.GameWelfareTask
	if err := global.DB.Preload("Items").First(&source, sourceTaskID).Error; err != nil {
		return nil, err
	}
	var fails []model.GameWelfareFail
	if err := global.DB.Where("task_id = ? AND status IN ?", sourceTaskID, []int8{1, 3}).Find(&fails).Error; err != nil {
		return nil, err
	}
	if len(fails) == 0 {
		return nil, errors.New("没有可补发失败玩家")
	}
	uids := make([]string, 0, len(fails))
	for _, fail := range fails {
		uids = append(uids, strconv.FormatUint(fail.UID, 10))
	}
	task := &model.GameWelfareTask{
		TaskName:        "补发-" + source.TaskName,
		ScopeType:       model.WelfareScopeRetryUIDs,
		TargetUIDs:      strings.Join(uids, ","),
		MailTitle:       source.MailTitle,
		MailContent:     source.MailContent,
		ExecMode:        1,
		ExecuteAt:       time.Now(),
		LimitCount:      len(fails),
		Status:          model.WelfareStatusPending,
		RetryFromTaskID: sourceTaskID,
		CreatedBy:       adminID,
		BaseModel:       model.BaseModel{Operator: operator},
	}
	err := global.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(task).Error; err != nil {
			return err
		}
		items := make([]model.GameWelfareItem, 0, len(source.Items))
		for _, item := range source.Items {
			items = append(items, model.GameWelfareItem{
				TaskID:    task.ID,
				ItemID:    item.ItemID,
				ItemName:  item.ItemName,
				Amount:    item.Amount,
				BaseModel: model.BaseModel{Operator: operator},
			})
		}
		return tx.Create(&items).Error
	})
	return task, err
}

// ExecuteDueTasks 被定时调度器调用。它只负责捞待执行任务并为每个任务开独立协程，
// 真正的重复执行保护在 ExecuteTask 内部依赖 Redis 分布式锁完成。
func (s *WelfareService) ExecuteDueTasks(ctx context.Context) {
	var tasks []model.GameWelfareTask
	err := global.DB.Where("status = ? AND execute_at <= ?", model.WelfareStatusPending, time.Now()).
		Order("execute_at asc").
		Limit(20).
		Find(&tasks).Error
	if err != nil {
		return
	}
	for _, task := range tasks {
		taskID := task.ID
		go func() {
			_ = s.ExecuteTask(ctx, taskID)
		}()
	}
}

func (s *WelfareService) ExecuteTask(ctx context.Context, taskID uint64) error {
	lock := redisutil.NewLock(global.Redis, redisutil.WelfareTaskLockKey(taskID), global.Config.Task.LockTTL)
	locked, err := lock.TryLock(ctx)
	if err != nil {
		return err
	}
	if !locked {
		return nil
	}
	defer lock.Unlock(context.Background())

	var task model.GameWelfareTask
	if err := global.DB.Preload("Items").First(&task, taskID).Error; err != nil {
		return err
	}
	if task.Status != model.WelfareStatusPending {
		return nil
	}
	// 先用数据库条件 CAS 把任务从待执行改成执行中。
	// 这能防住 Redis 短暂不可用或锁过期后的重复抢占。
	changed := global.DB.Model(&model.GameWelfareTask{}).
		Where("id = ? AND status = ?", taskID, model.WelfareStatusPending).
		Updates(map[string]interface{}{"status": model.WelfareStatusRunning})
	if changed.Error != nil {
		return changed.Error
	}
	if changed.RowsAffected == 0 {
		return nil
	}

	total, err := s.countTargets(&task)
	if err != nil {
		s.markTaskFailed(taskID, err.Error())
		return err
	}
	if task.LimitCount > 0 && total > int64(task.LimitCount) {
		total = int64(task.LimitCount)
	}
	_ = global.DB.Model(&model.GameWelfareTask{}).Where("id = ?", taskID).Update("total_count", total).Error
	s.initProgress(ctx, taskID, total)

	var successCount int64
	var failCount int64
	lastID := uint64(0)
	processed := int64(0)
	for processed < total {
		if ctx.Err() != nil {
			s.markTaskStopped(taskID)
			return ctx.Err()
		}
		remain := int(total - processed)
		limit := global.Config.Task.BatchSize
		if remain < limit {
			limit = remain
		}
		targets, nextID, err := s.fetchTargets(&task, lastID, limit)
		if err != nil {
			s.markTaskFailed(taskID, err.Error())
			return err
		}
		if len(targets) == 0 {
			break
		}
		batchSuccess, batchFail := s.dispatchBatch(ctx, &task, targets)
		successCount += int64(batchSuccess)
		failCount += int64(batchFail)
		processed += int64(len(targets))
		lastID = nextID
	}
	finalStatus := model.WelfareStatusSuccess
	failReason := ""
	if failCount > 0 {
		finalStatus = model.WelfareStatusFailed
		failReason = "部分玩家发放失败，可在失败明细中补发"
	}
	err = global.DB.Model(&model.GameWelfareTask{}).Where("id = ?", taskID).Updates(map[string]interface{}{
		"status":        finalStatus,
		"success_count": successCount,
		"fail_count":    failCount,
		"fail_reason":   failReason,
	}).Error
	if err != nil {
		return err
	}
	// 任务结束后清理去重与失败 UID 临时缓存，进度 Hash 保留 1 小时供前端展示最终态。
	_ = s.cache.Del(ctx, redisutil.WelfareTaskDoneUIDKey(taskID), redisutil.WelfareTaskFailUIDKey(taskID))
	_ = s.cache.HSet(ctx, redisutil.WelfareTaskProgressKey(taskID), "status", finalStatus, "updatedAt", time.Now().Format(time.RFC3339))
	_ = s.cache.Expire(ctx, redisutil.WelfareTaskProgressKey(taskID), time.Hour)
	return nil
}

func (s *WelfareService) initProgress(ctx context.Context, taskID uint64, total int64) {
	key := redisutil.WelfareTaskProgressKey(taskID)
	_ = s.cache.HSet(ctx, key,
		"total", total,
		"success", 0,
		"failed", 0,
		"processed", 0,
		"status", model.WelfareStatusRunning,
		"updatedAt", time.Now().Format(time.RFC3339),
	)
	_ = s.cache.Expire(ctx, key, 24*time.Hour)
	_ = s.cache.Expire(ctx, redisutil.WelfareTaskDoneUIDKey(taskID), 24*time.Hour)
	_ = s.cache.Expire(ctx, redisutil.WelfareTaskFailUIDKey(taskID), 24*time.Hour)
}

func (s *WelfareService) countTargets(task *model.GameWelfareTask) (int64, error) {
	if task.ScopeType == model.WelfareScopeRetryUIDs {
		uids := parseUIDs(task.TargetUIDs)
		if len(uids) == 0 {
			return 0, nil
		}
		var total int64
		err := global.DB.Model(&model.PlayerRole{}).
			Joins("JOIN player_account pa ON pa.uid = player_role.uid AND pa.deleted_at IS NULL").
			Where("player_role.deleted_at IS NULL AND player_role.status = ? AND pa.status = ? AND player_role.uid IN ?", 1, 1, uids).
			Count(&total).Error
		return total, err
	}
	db := s.targetBaseQuery(task)
	var total int64
	err := db.Count(&total).Error
	return total, err
}

func (s *WelfareService) fetchTargets(task *model.GameWelfareTask, lastID uint64, limit int) ([]welfareTarget, uint64, error) {
	var rows []model.PlayerRole
	if task.ScopeType == model.WelfareScopeRetryUIDs {
		uids := parseUIDs(task.TargetUIDs)
		db := global.DB.Model(&model.PlayerRole{}).
			Joins("JOIN player_account pa ON pa.uid = player_role.uid AND pa.deleted_at IS NULL").
			Where("player_role.deleted_at IS NULL AND player_role.status = ? AND pa.status = ? AND player_role.uid IN ? AND player_role.id > ?", 1, 1, uids, lastID).
			Order("player_role.id asc").
			Limit(limit)
		if err := db.Find(&rows).Error; err != nil {
			return nil, lastID, err
		}
	} else {
		db := s.targetBaseQuery(task).Where("player_role.id > ?", lastID).Order("player_role.id asc").Limit(limit)
		if err := db.Find(&rows).Error; err != nil {
			return nil, lastID, err
		}
	}
	targets := make([]welfareTarget, 0, len(rows))
	nextID := lastID
	for _, row := range rows {
		targets = append(targets, welfareTarget{UID: row.UID, RoleID: row.ID, ServerID: row.ServerID})
		if row.ID > nextID {
			nextID = row.ID
		}
	}
	return targets, nextID, nil
}

func (s *WelfareService) targetBaseQuery(task *model.GameWelfareTask) *gorm.DB {
	db := global.DB.Model(&model.PlayerRole{}).
		Joins("JOIN player_account pa ON pa.uid = player_role.uid AND pa.deleted_at IS NULL").
		Where("player_role.deleted_at IS NULL AND player_role.status = ? AND pa.status = ?", 1, 1)
	switch task.ScopeType {
	case model.WelfareScopeChannel:
		db = db.Where("pa.channel_code = ?", task.ChannelCode)
	case model.WelfareScopeServer:
		db = db.Where("player_role.server_id = ?", task.ServerID)
	case model.WelfareScopeMinLevel:
		db = db.Where("player_role.level >= ?", task.MinLevel)
	}
	return db
}

func (s *WelfareService) dispatchBatch(ctx context.Context, task *model.GameWelfareTask, targets []welfareTarget) (int, int) {
	type result struct {
		target    welfareTarget
		duplicate bool
		err       error
	}
	sem := make(chan struct{}, global.Config.Task.Concurrency)
	resultCh := make(chan result, len(targets))
	var wg sync.WaitGroup

	for _, target := range targets {
		select {
		case <-ctx.Done():
			return 0, len(targets)
		default:
		}
		sem <- struct{}{}
		wg.Add(1)
		go func(target welfareTarget) {
			defer wg.Done()
			defer func() { <-sem }()
			duplicate, err := s.validateTargetWithRetry(ctx, task.ID, target, 2)
			resultCh <- result{target: target, duplicate: duplicate, err: err}
		}(target)
	}
	wg.Wait()
	close(resultCh)

	validTargets := make([]welfareTarget, 0, len(targets))
	failures := make([]welfareFailure, 0)
	success := 0
	for item := range resultCh {
		if item.err != nil {
			failures = append(failures, welfareFailure{Target: item.target, Reason: item.err.Error()})
		} else if item.duplicate {
			success++
		} else {
			validTargets = append(validTargets, item.target)
		}
	}
	if len(validTargets) > 0 {
		// 每一批玩家进入一个 MySQL 事务：邮件、附件、GM日志批量写入。
		// 任何一条写入失败都会让整批回滚，随后把本批玩家写入失败明细，支持补发。
		if err := s.grantBatch(ctx, task, validTargets); err != nil {
			for _, target := range validTargets {
				failures = append(failures, welfareFailure{Target: target, Reason: err.Error()})
			}
		} else {
			success += len(validTargets)
		}
	}
	if len(failures) > 0 {
		_ = s.writeFailures(ctx, task.ID, failures, task.Operator)
	}
	failed := len(failures)
	s.incrProgress(ctx, task.ID, success, failed)
	return success, failed
}

func (s *WelfareService) validateTargetWithRetry(ctx context.Context, taskID uint64, target welfareTarget, retries int) (bool, error) {
	var lastErr error
	for attempt := 0; attempt <= retries; attempt++ {
		if ctx.Err() != nil {
			return false, ctx.Err()
		}
		duplicate, err := s.validateTarget(ctx, taskID, target)
		if err == nil {
			return duplicate, nil
		}
		lastErr = err
		time.Sleep(time.Duration(attempt+1) * 100 * time.Millisecond)
	}
	return false, lastErr
}

func (s *WelfareService) validateTarget(ctx context.Context, taskID uint64, target welfareTarget) (bool, error) {
	doneKey := redisutil.WelfareTaskDoneUIDKey(taskID)
	uidText := strconv.FormatUint(target.UID, 10)
	done, err := s.cache.SIsMember(ctx, doneKey, uidText)
	if err != nil {
		return false, err
	}
	if done {
		return true, nil
	}
	var existing int64
	if err := global.DB.Model(&model.GameMail{}).Where("welfare_task_id = ? AND uid = ?", taskID, target.UID).Count(&existing).Error; err != nil {
		return false, err
	}
	if existing > 0 {
		_ = s.cache.SAdd(ctx, doneKey, uidText)
		return true, nil
	}
	var account model.PlayerAccount
	if err := global.DB.Where("uid = ? AND status = ?", target.UID, 1).First(&account).Error; err != nil {
		return false, fmt.Errorf("玩家不存在或已封禁: %w", err)
	}
	return false, nil
}

func (s *WelfareService) grantBatch(ctx context.Context, task *model.GameWelfareTask, targets []welfareTarget) error {
	if len(targets) == 0 {
		return nil
	}
	createdMails := make([]model.GameMail, 0, len(targets))
	err := global.DB.Transaction(func(tx *gorm.DB) error {
		mails := make([]model.GameMail, 0, len(targets))
		for _, target := range targets {
			mails = append(mails, model.GameMail{
				UID:           target.UID,
				RoleID:        target.RoleID,
				ServerID:      target.ServerID,
				Title:         task.MailTitle,
				Content:       task.MailContent,
				SendType:      4,
				Status:        1,
				WelfareTaskID: task.ID,
				AdminID:       task.CreatedBy,
				BaseModel:     model.BaseModel{Operator: task.Operator},
			})
		}
		if err := tx.Create(&mails).Error; err != nil {
			return err
		}
		createdMails = mails
		attachments := make([]model.GameMailItem, 0, len(mails)*len(task.Items))
		logs := make([]model.PlayerGMLog, 0, len(mails))
		for idx, mail := range mails {
			target := targets[idx]
			for _, item := range task.Items {
				attachments = append(attachments, model.GameMailItem{
					MailID:    mail.ID,
					ItemID:    item.ItemID,
					ItemName:  item.ItemName,
					Amount:    item.Amount,
					BaseModel: model.BaseModel{Operator: task.Operator},
				})
			}
			detail, _ := json.Marshal(map[string]interface{}{
				"taskId": task.ID,
				"items":  task.Items,
			})
			logs = append(logs, model.PlayerGMLog{
				UID:       target.UID,
				RoleID:    target.RoleID,
				AdminID:   task.CreatedBy,
				Action:    "welfare_task_grant",
				Reason:    task.TaskName,
				Detail:    string(detail),
				BaseModel: model.BaseModel{Operator: task.Operator},
			})
		}
		if len(attachments) > 0 {
			if err := tx.Create(&attachments).Error; err != nil {
				return err
			}
		}
		if len(logs) > 0 {
			if err := tx.Create(&logs).Error; err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return err
	}
	doneKey := redisutil.WelfareTaskDoneUIDKey(task.ID)
	for _, mail := range createdMails {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		_ = s.cache.SAdd(ctx, doneKey, strconv.FormatUint(mail.UID, 10))
	}
	return nil
}

func (s *WelfareService) writeFailures(ctx context.Context, taskID uint64, failures []welfareFailure, operator string) error {
	failKey := redisutil.WelfareTaskFailUIDKey(taskID)
	return global.DB.Transaction(func(tx *gorm.DB) error {
		for _, failure := range failures {
			uidText := strconv.FormatUint(failure.Target.UID, 10)
			_ = s.cache.SAdd(ctx, failKey, uidText)
			row := model.GameWelfareFail{
				TaskID:    taskID,
				UID:       failure.Target.UID,
				RoleID:    failure.Target.RoleID,
				Reason:    truncate(failure.Reason, 255),
				RetryCount: 2,
				Status:    1,
				BaseModel: model.BaseModel{Operator: operator},
			}
			err := tx.Clauses(clause.OnConflict{
				Columns: []clause.Column{{Name: "task_id"}, {Name: "uid"}},
				DoUpdates: clause.Assignments(map[string]interface{}{
					"reason":      row.Reason,
					"retry_count": gorm.Expr("retry_count + 1"),
					"status":      1,
					"operator":    operator,
				}),
			}).Create(&row).Error
			if err != nil {
				return err
			}
		}
		return nil
	})
}

func (s *WelfareService) incrProgress(ctx context.Context, taskID uint64, success, failed int) {
	key := redisutil.WelfareTaskProgressKey(taskID)
	_ = s.cache.HIncrBy(ctx, key, "success", int64(success))
	_ = s.cache.HIncrBy(ctx, key, "failed", int64(failed))
	_ = s.cache.HIncrBy(ctx, key, "processed", int64(success+failed))
	_ = s.cache.HSet(ctx, key, "updatedAt", time.Now().Format(time.RFC3339))
}

func (s *WelfareService) markTaskFailed(taskID uint64, reason string) {
	_ = global.DB.Model(&model.GameWelfareTask{}).Where("id = ?", taskID).Updates(map[string]interface{}{
		"status":      model.WelfareStatusFailed,
		"fail_reason": truncate(reason, 255),
	}).Error
}

func (s *WelfareService) markTaskStopped(taskID uint64) {
	_ = global.DB.Model(&model.GameWelfareTask{}).
		Where("id = ? AND status = ?", taskID, model.WelfareStatusRunning).
		Updates(map[string]interface{}{"status": model.WelfareStatusStopped, "fail_reason": "服务关闭，中断执行"}).Error
}

func (s *WelfareService) MarkRunningTasksStopped() {
	_ = global.DB.Model(&model.GameWelfareTask{}).
		Where("status = ?", model.WelfareStatusRunning).
		Updates(map[string]interface{}{"status": model.WelfareStatusStopped, "fail_reason": "服务关闭，中断执行"}).Error
}

func parseUIDs(raw string) []uint64 {
	parts := strings.Split(raw, ",")
	uids := make([]uint64, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		uid, err := strconv.ParseUint(part, 10, 64)
		if err == nil && uid > 0 {
			uids = append(uids, uid)
		}
	}
	return uids
}

func progressFromMap(taskID uint64, values map[string]string) *WelfareProgress {
	total := mustInt64(values["total"])
	success := mustInt64(values["success"])
	failed := mustInt64(values["failed"])
	processed := mustInt64(values["processed"])
	status := int8(mustInt64(values["status"]))
	percent := int64(0)
	if total > 0 {
		percent = processed * 100 / total
	}
	if percent > 100 {
		percent = 100
	}
	return &WelfareProgress{
		TaskID:     taskID,
		Total:      total,
		Success:    success,
		Failed:     failed,
		Processed:  processed,
		Percent:    percent,
		Status:     status,
		UpdatedAt:  values["updatedAt"],
		FromCache: true,
	}
}

func mustInt64(raw string) int64 {
	value, _ := strconv.ParseInt(raw, 10, 64)
	return value
}

func truncate(raw string, max int) string {
	if len(raw) <= max {
		return raw
	}
	return raw[:max]
}

# 游戏运营管理后台 MVP

前后端分离后台，技术栈：

- 前端：Vue3 + Vite + Element Plus + Pinia + Axios
- 后端：Go 1.22 + Gin + GORM v2 + MySQL 8.0 + Redis 7
- 权限：JWT + RBAC 菜单/按钮权限
- 重点模块：定时批量全服福利发放系统，覆盖 Go 协程调度、Redis 分布式锁、Redis Set/Hash 缓存、MySQL 批量事务、失败补发

## 项目结构

```text
GameOps
├── backend
│   ├── api                 # Gin 控制器
│   ├── config              # MySQL/Redis/环境配置
│   ├── global              # 全局 DB/Redis/Config
│   ├── middleware          # JWT、按钮权限、日志、异常恢复
│   ├── model               # GORM 模型
│   ├── router              # RESTful 路由
│   ├── service             # 业务逻辑，福利任务核心在 welfare_service.go
│   ├── task                # 全局协程定时调度器
│   └── utils               # 响应、分页、JWT、密码、Redis工具
├── frontend
│   ├── src
│   │   ├── api             # Axios 请求封装
│   │   ├── components      # 搜索、表格、弹窗、进度条通用组件
│   │   ├── layout          # 后台布局
│   │   ├── router          # 路由鉴权
│   │   ├── store           # Pinia 用户/权限状态
│   │   └── views           # 页面，福利页在 welfare/WelfareTaskList.vue
│   └── vite.config.js
└── sql
    └── game_ops.sql        # MySQL 8.0 建表 + 初始化数据
```

## 启动步骤

1. 导入 MySQL：

```bash
mysql -uroot -p < sql/game_ops.sql
```

2. 启动 Redis 7：

```bash
redis-server
```

3. 启动后端：

```bash
cd backend
go mod tidy
MYSQL_USER=root MYSQL_PASSWORD=123456 MYSQL_DB=game_ops REDIS_ADDR=127.0.0.1:6379 go run .
```

4. 启动前端：

```bash
cd frontend
npm install
npm run dev
```

默认访问：

- 前端：http://localhost:5173
- 后端：http://localhost:8080
- 默认账号：admin / 123456

## 核心接口

认证与权限：

- `POST /api/auth/login` 登录
- `GET /api/auth/current` 当前用户权限
- `GET /api/system/menus` 菜单树
- `POST /api/system/roles` 创建/编辑角色并绑定菜单按钮

玩家与财务：

- `GET /api/players/accounts` 玩家账号分页检索
- `POST /api/players/accounts/status` 封禁、解封、禁言
- `GET /api/players/roles` 角色列表
- `GET /api/orders/recharges` 充值订单分页查询
- `POST /api/orders/refund` 单订单事务退款

GM 与配置：

- `POST /api/gm/items/send` 单玩家道具发放
- `POST /api/gm/mails/send` 单人/单服/全服即时邮件
- `POST /api/gm/announcements` 公告新增编辑
- `GET /api/servers` 区服列表
- `GET /api/channels` 渠道列表

福利任务：

- `GET /api/welfare/tasks` 福利任务分页查询
- `POST /api/welfare/tasks` 创建立即/定时福利任务
- `POST /api/welfare/tasks/:id/cancel` 取消待执行任务
- `GET /api/welfare/tasks/:id/progress` 读取 Redis Hash 实时进度
- `GET /api/welfare/tasks/:id/failures` 失败玩家明细
- `POST /api/welfare/tasks/:id/retry` 基于失败明细创建补发任务

## 福利任务关键实现

后端重点文件：

- `backend/task/scheduler.go`：全局 goroutine 调度器，定时扫描 `status=待执行` 且到达 `execute_at` 的任务。
- `backend/service/welfare_service.go`：福利任务核心业务。
- `backend/utils/redis/lock.go`：Redis 分布式锁，`SET NX EX` 抢锁，Lua 校验 token 释放锁。
- `backend/utils/redis/cache.go`：Redis Set/Hash 封装。

Redis key：

- `gameops:welfare:task:{id}:lock`：任务执行锁，防止多协程/多实例重复执行。
- `gameops:welfare:task:{id}:done_uids`：已发放 UID Set，用于任务内去重。
- `gameops:welfare:task:{id}:progress`：进度 Hash，字段为 `total/success/failed/processed/status/updatedAt`。
- `gameops:welfare:task:{id}:fail_uids`：失败 UID 临时 Set。

MySQL 事务策略：

- 任务创建：主任务表 `game_welfare_task` 和道具中间表 `game_welfare_item` 同事务写入。
- 任务执行：按分页批次拉取玩家，每批玩家使用一个事务批量写入 `game_mail`、`game_mail_item`、`player_gm_log`。
- 批次失败：整批回滚，并写入 `game_welfare_fail` 失败明细。
- 任务完成：统一更新主任务状态、成功数、失败数；清理去重/失败 UID 临时缓存，保留进度 Hash 1 小时。

边界处理：

- 重复执行：Redis 锁 + 数据库 `WHERE status=待执行` CAS 双重保护。
- 发放中服务退出：主进程捕获 SIGINT/SIGTERM，调度器停止后把执行中任务标记为 `已中断`。
- 玩家不存在或已封禁：校验阶段失败，进入失败明细，支持补发。
- Redis 去重丢失：执行时还会查询 `game_mail.welfare_task_id + uid`，避免服务重启后重复发同一任务邮件。

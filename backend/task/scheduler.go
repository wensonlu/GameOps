package task

import (
	"context"
	"log"
	"sync"
	"time"

	"gameops/backend/global"
	"gameops/backend/service"
)

type Scheduler struct {
	ctx     context.Context
	cancel  context.CancelFunc
	wg      sync.WaitGroup
	welfare *service.WelfareService
}

func NewScheduler() *Scheduler {
	ctx, cancel := context.WithCancel(context.Background())
	return &Scheduler{
		ctx:     ctx,
		cancel:  cancel,
		welfare: service.NewWelfareService(),
	}
}

func (s *Scheduler) Start() {
	s.wg.Add(1)
	go func() {
		defer s.wg.Done()
		ticker := time.NewTicker(global.Config.Task.ScanInterval)
		defer ticker.Stop()
		log.Println("welfare scheduler started")
		s.welfare.ExecuteDueTasks(s.ctx)
		for {
			select {
			case <-s.ctx.Done():
				log.Println("welfare scheduler stopping")
				return
			case <-ticker.C:
				s.welfare.ExecuteDueTasks(s.ctx)
			}
		}
	}()
}

func (s *Scheduler) Stop() {
	s.cancel()
	s.wg.Wait()
	s.welfare.MarkRunningTasksStopped()
}

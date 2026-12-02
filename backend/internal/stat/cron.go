// Package stat 负责统计聚合与进程内定时任务。
package stat

import (
	"log/slog"

	"github.com/robfig/cron/v3"
)

// Scheduler 是进程内定时任务调度器。
type Scheduler struct {
	cron *cron.Cron
	log  *slog.Logger
}

// New 构造调度器。
func New(log *slog.Logger) *Scheduler {
	return &Scheduler{
		cron: cron.New(cron.WithSeconds(), cron.WithChain(cron.Recover(cron.DefaultLogger))),
		log:  log,
	}
}

// Start 注册每日聚合任务并启动。
// 统计口径见 docs/design/03.数据库设计.md 3.6；具体聚合待 dashboard/stat 模块实现。
func (s *Scheduler) Start() error {
	if _, err := s.cron.AddFunc("0 5 0 * * *", func() {
		s.log.Info("stat aggregation job triggered", "job", "daily_aggregate")
	}); err != nil {
		return err
	}
	s.cron.Start()
	return nil
}

// Stop 停止调度器并等待运行中的任务结束。
func (s *Scheduler) Stop() {
	<-s.cron.Stop().Done()
}

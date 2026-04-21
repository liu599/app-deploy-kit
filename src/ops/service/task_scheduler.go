package service

import (
	"sync"

	"github.com/liu599/FileServer/src/ops/store"
	"github.com/liu599/FileServer/src/setting"
	"github.com/robfig/cron/v3"
)

var (
	schedulerOnce sync.Once
	schedulerErr  error
)

func StartScheduler() error {
	if !setting.OpsSQLiteEnabled {
		return nil
	}

	schedulerOnce.Do(func() {
		tasks, err := store.ListTasks()
		if err != nil {
			schedulerErr = err
			return
		}

		c := cron.New(cron.WithParser(cron.NewParser(
			cron.Minute | cron.Hour | cron.Dom | cron.Month | cron.Dow,
		)))

		for _, task := range tasks {
			if !task.IsActive || task.TriggerMode != "cron" || task.CronExpr == "" {
				continue
			}

			taskID := task.ID
			if _, err := c.AddFunc(task.CronExpr, func() {
				_, _ = TriggerTask(taskID, "cron")
			}); err != nil {
				schedulerErr = err
				return
			}
		}

		if schedulerErr == nil {
			c.Start()
		}
	})

	return schedulerErr
}

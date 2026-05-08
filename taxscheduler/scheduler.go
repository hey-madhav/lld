package taxscheduler

import (
	"context"
	"time"
)

type Scheduler struct {
	repo  ScheduleRepository
	queue JobQueue
}

func (s *Scheduler) Start(ctx context.Context) {
	ticker := time.NewTicker(time.Second)

	for {
		select {
		case <-ticker.C:
			s.run()

		case <-ctx.Done():
			return
		}
	}
}

func (s *Scheduler) run(){
	schedules := s.repo.GetDueSchedules(time.Now())

	for _, schedule := range schedules {
		s.queue.Enqueue(schedule.JobID)
		s.repo.UpdateNextRun(schedule)
	}
}
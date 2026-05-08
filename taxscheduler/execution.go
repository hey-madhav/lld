package taxscheduler

import "time"

type Execution struct {
	ID        string
	JobID     string
	Status    string
	Retry     int
	MaxRetry  int
	NextRunAt time.Time
}

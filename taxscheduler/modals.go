package taxscheduler

import "time"

type Schedule struct {
	ID        string
	CronExpr  string
	JobID     string
	NextRunAt time.Time
}

type Job struct {
	ID      string
	Type    string
	Payload map[string]interface{}
}
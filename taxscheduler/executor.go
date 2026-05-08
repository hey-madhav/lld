package taxscheduler

type Executor struct {
	queue   JobQueue
	workers int
}

func (e *Executor) Start() {
	for i := 0; i < e.workers; i++ {
		go e.worker()
	}
}

func (e *Executor) worker() {
	for job := range e.queue.Dequeue() {
		process(job)
	}
}

func process(job Job) {
	err := execute(job)

	if err != nil {
		retry(job)
	}
}

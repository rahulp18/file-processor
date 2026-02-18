package files

type Job struct {
	FileID     string
	RetryCount int
}
type JobQueue interface {
	Enqueue(job Job)
}

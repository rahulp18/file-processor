package files

type JobQueue interface {
	Enqueue(fileID string)
}

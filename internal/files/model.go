package files

import "time"

type FileStatus string

const (
	StatusPending    FileStatus = "PENDING"
	StatusProcessing FileStatus = "PROCESSING"
	StatusCompleted  FileStatus = "COMPLETED"
	StatusFailed     FileStatus = "FAILED"
)

type File struct {
	ID           string
	OriginalName string
	StoredName   string
	MimeType     string
	SizeBytes    int64
	Status       FileStatus
	FilePath     string
	ErrorMessage *string

	TotalRows int
	ValidRows int

	CreatedAt time.Time
	UpdatedAt time.Time
}

package worker

import (
	"context"
	"encoding/csv"
	"file-processor/internal/files"

	"log"
	"os"
)

type Worker struct {
	jobs    chan string
	service *files.Service
}

func NewWorker(service *files.Service) *Worker {
	return &Worker{
		jobs:    make(chan string, 100),
		service: service,
	}
}
func (w *Worker) Enqueue(fileID string) {
	w.jobs <- fileID
}
func (w *Worker) Start(ctx context.Context) {
	log.Println("Worker started")

	for {
		select {
		case <-ctx.Done():
			log.Println("Worker stopped")
			return
		case fileID := <-w.jobs:
			w.process(fileID)
		}
	}

}

func (w *Worker) process(fileID string) {
	log.Println("Processing file:", fileID)
	// 1 Mark File PROCESSING

	err := w.service.MarkProcessing(context.Background(), fileID)
	if err != nil {
		log.Println("Failed to mark processing", err)
		return
	}

	// 2 GET FILE INFO
	f, err := w.service.GetFileByID(context.Background(), fileID)
	if err != nil {
		log.Println("Failed to get file into")
		return
	}
	// 3 OPEN FILE
	file, err := os.Open(f.FilePath)
	if err != nil {
		log.Println("FAILED to process file", err.Error())
		_ = w.service.MarkFailed(context.Background(), fileID, err.Error())
		return
	}
	defer file.Close()

	// 4. READ CSV
	reader := csv.NewReader(file)

	total := 0
	valid := 0
	for {
		record, err := reader.Read()
		if err != nil {
			break
		}
		total++
		// SIMPLE VALIDATION all columns must be not empty
		ok := true
		for _, col := range record {
			if col == "" {
				ok = false
				break
			}
		}
		if ok {
			valid++
		}
	}
	// 5. mark as completed
	err = w.service.MarkCompleted(context.Background(), fileID, total, valid)
	if err != nil {
		log.Println("Failed to mark completed", err)
		_ = w.service.MarkFailed(context.Background(), fileID, err.Error())
		return
	}
	log.Println("Completed file:", fileID)
}

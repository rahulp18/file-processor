package worker

import (
	"context"
	"encoding/csv"
	"file-processor/internal/files"
	"fmt"
	"io"
	"strings"
	"time"

	"log"
	"os"
)

type Worker struct {
	jobs        chan files.Job
	service     *files.Service
	concurrency int
}

const MaxRetries = 3

func NewWorker(service *files.Service, concurrency int) *Worker {
	return &Worker{
		jobs:        make(chan files.Job, 100),
		service:     service,
		concurrency: concurrency,
	}
}
func (w *Worker) Enqueue(job files.Job) {
	w.jobs <- job
}
func (w *Worker) Start(ctx context.Context) {
	log.Println("Worker pool started with concurrency:", w.concurrency)

	for i := 0; i < w.concurrency; i++ {
		go w.run(ctx, i+1)
	}

}
func (w *Worker) run(ctx context.Context, workerID int) {
	log.Println("worker started: ", workerID)

	for {
		select {
		case <-ctx.Done():

			log.Println("Worker stopped")
			return
		case job := <-w.jobs:
			w.process(ctx, job)
		}
	}
}

func (w *Worker) process(ctx context.Context, job files.Job) {
	fileID := job.FileID

	for {
		select {
		case <-ctx.Done():
			log.Println("Precessing cancelled for file:", fileID)
			failCtx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			defer cancel()
			_ = w.service.MarkFailed(failCtx, fileID, "Processing cancelled due to shutdown")
			return
		default:
		}
		log.Println("Processing file:", fileID)
		err := w.tryProcess(ctx, job)
		if err != nil {
			job.RetryCount++
			if job.RetryCount < MaxRetries {
				log.Println("Retrying file: ", fileID, "Retry attempt: ", job.RetryCount)
				time.Sleep(2 * time.Second)
				continue
			} else {
				log.Println("Max retries reached, marking file FAILED:", fileID)
				failCtx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
				defer cancel()
				_ = w.service.MarkFailed(failCtx, fileID, err.Error())
				return
			}
		}
		return
	}

}

func (w *Worker) tryProcess(ctx context.Context, job files.Job) error {
	fileID := job.FileID
	// 1 Mark File PROCESSING

	err := w.service.MarkProcessing(ctx, fileID)
	if err != nil {

		return err
	}

	// 2 GET FILE INFO
	f, err := w.service.GetFileByID(ctx, fileID)
	if err != nil {

		return err
	}
	// 3 OPEN FILE
	file, err := os.Open(f.FilePath)
	if err != nil {

		return err
	}
	defer file.Close()

	// 4. READ CSV
	reader := csv.NewReader(file)

	total := 0
	valid := 0
	for {
		select {
		case <-ctx.Done():

			return fmt.Errorf("Processing cancelled due to shutdown")
		default:
		}
		record, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {

			return err
		}
		total++
		// SIMPLE VALIDATION all columns must be not empty
		ok := true
		for _, col := range record {
			if strings.TrimSpace(col) == "" {
				ok = false
				break
			}
		}
		if ok {
			valid++
		}
	}
	// 5. mark as completed
	err = w.service.MarkCompleted(ctx, fileID, total, valid)
	if err != nil {

		return err
	}
	log.Println("Completed file:", fileID)
	return nil
}

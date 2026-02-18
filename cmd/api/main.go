package main

import (
	"context"
	"file-processor/internal/config"
	"file-processor/internal/db"
	"file-processor/internal/files"
	"file-processor/internal/worker"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	cfg := config.Load()

	database, err := db.Connect(cfg.DBURL)
	if err != nil {
		log.Fatal("DB connection error :", err)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	defer database.Close()
	mux := http.NewServeMux()
	fileRepo := files.NewRepository(database)
	fileService := files.NewService(fileRepo, cfg.UploadDir)
	jobWorker := worker.NewWorker(fileService, 5)
	fileHandler := files.NewHandler(fileService, jobWorker)
	jobWorker.Start(ctx)
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})
	mux.HandleFunc("/files/upload", fileHandler.Upload)
	mux.HandleFunc("/files/", fileHandler.GetFileByID)

	server := &http.Server{
		Addr:    ":" + cfg.Port,
		Handler: mux,
	}
	go func() {
		log.Println("Server is running on port " + cfg.Port)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal(err)
		}
	}()
	<-ctx.Done()
	log.Println("Shutdown signal received")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Println("Server shutdown error", err)
	} else {
		log.Println("Server shutdown complete")
	}
}

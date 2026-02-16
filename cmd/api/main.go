package main

import (
	"context"
	"file-processor/internal/config"
	"file-processor/internal/db"
	"file-processor/internal/files"
	"file-processor/internal/worker"
	"log"
	"net/http"
)

func main() {
	cfg := config.Load()

	database, err := db.Connect(cfg.DBURL)
	if err != nil {
		log.Fatal("DB connection error :", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	defer database.Close()
	mux := http.NewServeMux()
	fileRepo := files.NewRepository(database)
	fileService := files.NewService(fileRepo, cfg.UploadDir)
	jobWorker := worker.NewWorker(fileService)
	fileHandler := files.NewHandler(fileService, jobWorker)
	go jobWorker.Start(ctx)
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

	log.Println("Server is running on port " + cfg.Port)
	if err := server.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}

package config

import "os"

type Config struct {
	Port      string
	DBURL     string
	UploadDir string
}

func Load() Config {
	port := os.Getenv("PORT")
	if port == "" {
		port = "4200"
	}
	dbURL := os.Getenv("DB_URL")
	if dbURL == "" {
		dbURL = "postgres://postgres:root@localhost:5432/file_processor?sslmode=disable"
	}
	uploadDir := os.Getenv("UPLOAD_DIR")
	if uploadDir == "" {
		uploadDir = "uploads"
	}
	return Config{
		Port:      port,
		DBURL:     dbURL,
		UploadDir: uploadDir,
	}
}

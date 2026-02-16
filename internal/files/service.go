package files

import (
	"context"
	"fmt"
	"io"
	"mime/multipart"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/google/uuid"
)

type Service struct {
	repo      *Repository
	uploadDir string
}

func NewService(repo *Repository, uploadDir string) *Service {
	return &Service{
		repo:      repo,
		uploadDir: uploadDir,
	}
}
func (s *Service) Upload(ctx context.Context, fileHeader *multipart.FileHeader) (*File, error) {
	src, err := fileHeader.Open()

	if err != nil {
		return nil, err
	}
	defer src.Close()

	if err := os.MkdirAll(s.uploadDir, 0755); err != nil {
		return nil, err
	}
	ext := strings.ToLower(filepath.Ext(fileHeader.Filename))
	if ext != ".csv" {
		return nil, fmt.Errorf("only .csv files are allowed")
	}

	mime := strings.ToLower(fileHeader.Header.Get("Content-Type"))
	if mime != "text/csv" && mime != "application/vnd.ms-excel" && mime != "application/csv" {
		return nil, fmt.Errorf("invalid file type: %s", mime)
	}

	id := uuid.New().String()
	storedName := fmt.Sprintf("%s_%d%s", id, time.Now().Unix(), filepath.Ext((fileHeader.Filename)))
	dstPath := filepath.Join(s.uploadDir, storedName)

	dst, err := os.Create(dstPath)

	if err != nil {
		return nil, err
	}
	defer dst.Close()

	size, err := io.Copy(dst, src)
	if err != nil {
		return nil, err
	}
	f := &File{
		ID:           id,
		OriginalName: fileHeader.Filename,
		StoredName:   storedName,
		MimeType:     fileHeader.Header.Get("Content-Type"),
		SizeBytes:    size,
		Status:       StatusPending,
		FilePath:     dstPath,
	}
	if err := s.repo.Create(ctx, f); err != nil {
		return nil, err
	}
	return f, nil
}

func (s *Service) GetFileByID(ctx context.Context, fileID string) (*File, error) {
	return s.repo.GetFileByID(ctx, fileID)
}

func (s *Service) MarkProcessing(ctx context.Context, fileID string) error {
	return s.repo.MarkProcessing(ctx, fileID)
}
func (s *Service) MarkFailed(ctx context.Context, fileID string, message string) error {
	return s.repo.MarkFailed(ctx, fileID, message)
}
func (s *Service) MarkCompleted(ctx context.Context, fileID string, total int, valid int) error {
	return s.repo.MarkCompleted(ctx, fileID, total, valid)
}

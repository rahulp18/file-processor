package files

import (
	"encoding/json"

	"net/http"
	"strings"
)

type Handler struct {
	service *Service
	queue   JobQueue
}

func NewHandler(service *Service, queue JobQueue) *Handler {
	return &Handler{
		service: service,
		queue:   queue,
	}
}

func (h *Handler) Upload(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 10<<20)

	if err := r.ParseMultipartForm(10 << 20); err != nil {
		http.Error(w, "Invalid multiform format", http.StatusBadRequest)
		return
	}
	fileHeader, _, err := r.FormFile("file")
	if err != nil {
		http.Error(w, "file is required (field name:file)", http.StatusBadRequest)
		return
	}
	fileHeader.Close()
	headers := r.MultipartForm.File["file"]

	if len(headers) == 0 {
		http.Error(w, "file missing", http.StatusBadRequest)
		return
	}
	uploaded, err := h.service.Upload(r.Context(), headers[0])
	if err != nil {
		http.Error(w, "Upload failed"+err.Error(), http.StatusInternalServerError)
		return
	}
	h.queue.Enqueue(Job{
		FileID:     uploaded.ID,
		RetryCount: 0,
	})
	resp := map[string]any{
		"id":            uploaded.ID,
		"original_name": uploaded.OriginalName,
		"stored_name":   uploaded.StoredName,
		"status":        uploaded.Status,
		"size_bytes":    uploaded.SizeBytes,
		"file_path":     uploaded.FilePath,
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

func (h *Handler) GetFileByID(w http.ResponseWriter, r *http.Request) {
	if http.MethodGet != r.Method {
		http.Error(w, "method are not allowed", http.StatusMethodNotAllowed)
		return
	}
	path := strings.TrimPrefix(r.URL.Path, "/files/")
	id := strings.TrimSpace(path)
	if id == "" {
		http.Error(w, "file id is required", http.StatusBadRequest)
		return
	}
	f, err := h.service.GetFileByID(r.Context(), id)
	if err != nil {
		http.Error(w, "Failed to get details "+err.Error(), http.StatusInternalServerError)
		return
	}
	resp := map[string]any{
		"id":            f.ID,
		"original_name": f.OriginalName,
		"stored_name":   f.StoredName,
		"mime_type":     f.MimeType,
		"size_bytes":    f.SizeBytes,
		"status":        f.Status,
		"error_message": f.ErrorMessage,
		"total_rows":    f.TotalRows,
		"valid_rows":    f.ValidRows,
		"created_at":    f.CreatedAt,
		"updated_at":    f.UpdatedAt,
		"file_path":     f.FilePath,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

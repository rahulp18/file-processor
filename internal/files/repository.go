package files

import (
	"context"
	"database/sql"
)

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{
		db: db,
	}
}

func (r *Repository) Create(ctx context.Context, f *File) error {
	query := `INSERT INTO files(id,original_name,stored_name,file_path,mime_type,size_bytes,status) VALUES ($1,$2,$3,$4,$5,$6,$7)`
	_, err := r.db.ExecContext(ctx, query, f.ID, f.OriginalName, f.StoredName, f.FilePath, f.MimeType, f.SizeBytes, string(f.Status))

	return err
}

func (r *Repository) GetFileByID(ctx context.Context, fileID string) (*File, error) {
	query := `SELECT id,original_name,stored_name,file_path,mime_type,size_bytes,status,error_message,valid_rows,total_rows,created_at,updated_at FROM files WHERE id=$1`
	var f File
	err := r.db.QueryRowContext(ctx, query, fileID).Scan(&f.ID,
		&f.OriginalName,
		&f.StoredName,
		&f.FilePath,
		&f.MimeType,
		&f.SizeBytes,
		&f.Status,
		&f.ErrorMessage,
		&f.TotalRows,
		&f.ValidRows,
		&f.CreatedAt,
		&f.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &f, nil
}

func (r *Repository) MarkProcessing(ctx context.Context, fileID string) error {
	query := `UPDATE files SET status='PROCESSING',updated_at=NOW() WHERE id=$1`
	_, err := r.db.ExecContext(ctx, query, fileID)
	return err
}

func (r *Repository) MarkFailed(ctx context.Context, fileID string, message string) error {
	query := `UPDATE files SET status='FAILED',updated_at=NOW(),error_message=$1  WHERE id=$2`
	_, err := r.db.ExecContext(ctx, query, message, fileID)
	return err
}
func (r *Repository) MarkCompleted(ctx context.Context, fileID string, total, valid int) error {
	query := `UPDATE files SET status='COMPLETED',updated_at=NOW(),total_rows=$1,valid_rows=$2  WHERE id=$3`
	_, err := r.db.ExecContext(ctx, query, total, valid, fileID)
	return err
}

package store

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/irfanekon/snippy/internal/model"
	"github.com/irfanekon/snippy/pkg/util"
)

var (
	ErrPasteNotFound = errors.New("paste not found")
	ErrPasteExpired  = errors.New("paste has expired")
)

type PasteStore struct {
	db *sql.DB
}

func NewPasteStore(db *PostgresStore) *PasteStore {
	return &PasteStore{db: db.DB()}
}

func (s *PasteStore) Create(ctx context.Context, paste *model.Paste) error {
	query := `
		INSERT INTO pastes (id, content, language, expires_at, burn_after_read, view_count, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`
	_, err := s.db.ExecContext(ctx, query,
		paste.ID, paste.Content, paste.Language, paste.ExpiresAt,
		paste.BurnAfterRead, paste.ViewCount, paste.CreatedAt,
	)
	return err
}

func (s *PasteStore) Get(ctx context.Context, id string) (*model.Paste, error) {
	query := `
		SELECT id, content, language, expires_at, burn_after_read, view_count, created_at
		FROM pastes WHERE id = $1
	`
	row := s.db.QueryRowContext(ctx, query, id)

	paste := &model.Paste{}
	var expiresAt sql.NullTime
	err := row.Scan(&paste.ID, &paste.Content, &paste.Language, &expiresAt,
		&paste.BurnAfterRead, &paste.ViewCount, &paste.CreatedAt)
	if err == sql.ErrNoRows {
		return nil, ErrPasteNotFound
	}
	if err != nil {
		return nil, err
	}
	if expiresAt.Valid {
		paste.ExpiresAt = &expiresAt.Time
	}
	return paste, nil
}

func (s *PasteStore) IncrementViewCount(ctx context.Context, id string) error {
	query := `UPDATE pastes SET view_count = view_count + 1 WHERE id = $1`
	result, err := s.db.ExecContext(ctx, query, id)
	if err != nil {
		return err
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return ErrPasteNotFound
	}
	return nil
}

func (s *PasteStore) Delete(ctx context.Context, id string) error {
	query := `DELETE FROM pastes WHERE id = $1`
	result, err := s.db.ExecContext(ctx, query, id)
	if err != nil {
		return err
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return ErrPasteNotFound
	}
	return nil
}

func (s *PasteStore) CleanupExpired(ctx context.Context) (int64, error) {
	query := `DELETE FROM pastes WHERE expires_at IS NOT NULL AND expires_at < $1`
	result, err := s.db.ExecContext(ctx, query, time.Now())
	if err != nil {
		return 0, err
	}
	return result.RowsAffected()
}

func GenerateID() string {
	return util.RandomString(12)
}

package database

import (
	"context"
	"database/sql"
	

	"github.com/sumedh210/URL-Shortner/internal/models"
)

type Postgres struct{
	db *sql.DB
}

func (p *Postgres) GetByShortCode(ctx context.Context, shortCode string) (*models.URL, error) {
	query := `
	SELECT id, short_code, original_url, created_at, expires_at, is_active
	FROM urls
	WHERE short_code = $1`
	
	row := p.db.QueryRowContext(ctx, query, shortCode)

	var url models.URL

	err:= row.Scan(
		&url.ID,
		&url.ShortCode,
		&url.OriginalURL,
		&url.CreatedAt,
		&url.ExpiresAt,
		&url.IsActive,
	)

	if err == sql.ErrNoRows {
		return nil, nil
	}

	if err != nil {
		return nil, err
	}

	return &url, nil
}
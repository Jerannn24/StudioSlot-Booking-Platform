package studio

import (
	"context"
	"database/sql"
)

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

type Studio struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	ImageURL    string `json:"image_url"`
	Is_Open     bool   `json:"is_open"`
}

func (r *Repository) FindStudioByID(
	ctx context.Context,
	studioID string,
) (*Studio, error) {
	studio := &Studio{}

	err := r.db.QueryRowContext(ctx, `
		SELECT studio_id, name, image_url, description, is_open
		FROM studios
		WHERE id = $1
	`, studioID).Scan(
		&studio.ID,
		&studio.Name,
		&studio.Description,
		&studio.ImageURL,
		&studio.Is_Open,
	)

	if err != nil {
		return nil, err
	}

	return studio, nil
}

func (r *Repository) GetAllStudios(ctx context.Context) ([]*Studio, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT studio_id, name, image_url, description, is_open
		FROM studios
	`)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var studios []*Studio
	for rows.Next() {
		studio := &Studio{}
		err := rows.Scan(
			&studio.ID,
			&studio.Name,
			&studio.ImageURL,
			&studio.Description,
			&studio.Is_Open,
		)

		if err != nil {
			return nil, err
		}

		studios = append(studios, studio)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return studios, nil
}


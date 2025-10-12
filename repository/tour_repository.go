package repository

import (
	"context"
	"tour-service/models"

	"github.com/jackc/pgx/v5/pgxpool"
)

type TourRepository struct {
	DB *pgxpool.Pool
}

func NewTourRepository(db *pgxpool.Pool) *TourRepository {
	return &TourRepository{DB: db}
}

func (r *TourRepository) CreateTour(ctx context.Context, tour *models.Tour) error {
	query := `INSERT INTO tours (name, description, difficulty, tags, price, status, author_id)
              VALUES ($1, $2, $3, $4, $5, $6, $7) RETURNING id, created_at`
	return r.DB.QueryRow(ctx, query, tour.Name, tour.Description, tour.Difficulty, tour.Tags, tour.Price, tour.Status, tour.AuthorID).
		Scan(&tour.ID, &tour.CreatedAt)
}

func (r *TourRepository) GetToursByAuthor(ctx context.Context, authorID string) ([]*models.Tour, error) {
    query := `SELECT id, name, description, difficulty, tags, price, status, author_id, created_at
              FROM tours WHERE author_id = $1`
    
    rows, err := r.DB.Query(ctx, query, authorID)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    var tours []*models.Tour
    for rows.Next() {
        t := &models.Tour{}
        var tags []string
        err := rows.Scan(&t.ID, &t.Name, &t.Description, &t.Difficulty, &tags,
                         &t.Price, &t.Status, &t.AuthorID, &t.CreatedAt)
        if err != nil {
            return nil, err
        }
        t.Tags = tags
        tours = append(tours, t)
    }
    return tours, nil
}

func (r *TourRepository) GetTourById(ctx context.Context, id string) (*models.Tour, error) {
    query := `SELECT id, name, description, difficulty, tags, price, status, author_id, created_at
              FROM tours WHERE id = $1`
    t := &models.Tour{}
    var tags []string
    err := r.DB.QueryRow(ctx, query, id).Scan(
        &t.ID, &t.Name, &t.Description, &t.Difficulty, &tags,
        &t.Price, &t.Status, &t.AuthorID, &t.CreatedAt,
    )
    if err != nil {
        return nil, err
    }
    t.Tags = tags
    return t, nil
}

func (r *TourRepository) GetAllTours(ctx context.Context) ([]*models.Tour, error) {

	rows, err := r.DB.Query(ctx, `
		SELECT id, name, description, difficulty, tags, price, status, author_id, created_at 
		FROM tours 
		ORDER BY created_at DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tours []*models.Tour
	for rows.Next() {
		var t models.Tour
		var tags []string
		err := rows.Scan(
			&t.ID,
			&t.Name,
			&t.Description,
			&t.Difficulty,
			&tags,
			&t.Price,
			&t.Status,
			&t.AuthorID,
			&t.CreatedAt,
		)
		if err != nil {
			return nil, err
		}
		t.Tags = tags
		tours = append(tours, &t)
	}
	return tours, nil
}



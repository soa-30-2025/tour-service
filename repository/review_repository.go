package repository

import (
	"context"
	"database/sql"
	"tour-service/models"

	"github.com/lib/pq"
)

type ReviewRepository struct {
	DB *sql.DB
}

func NewReviewRepository(db *sql.DB) *ReviewRepository {
	return &ReviewRepository{DB: db}
}

func (r *ReviewRepository) CreateReview(ctx context.Context, review *models.Review) (*models.Review, error) {
	query := `
		INSERT INTO reviews (tour_id, tourist_id, rating, comment, visit_date, images)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, tour_id, tourist_id, rating, comment, visit_date, created_at, images;
	`

	row := r.DB.QueryRowContext(ctx, query,
		review.TourID,
		review.TouristID,
		review.Rating,
		review.Comment,
		review.VisitDate,
		pq.Array(review.Images),
	)

	var newReview models.Review
	err := row.Scan(
		&newReview.ID,
		&newReview.TourID,
		&newReview.TouristID,
		&newReview.Rating,
		&newReview.Comment,
		&newReview.VisitDate,
		&newReview.CreatedAt,
		pq.Array(&newReview.Images),
	)
	if err != nil {
		return nil, err
	}

	return &newReview, nil
}

func (r *ReviewRepository) GetReviewsByTour(ctx context.Context, tourID string) ([]*models.Review, error) {
	query := `
		SELECT id, tour_id, tourist_id, rating, comment, visit_date, created_at, images
		FROM reviews
		WHERE tour_id = $1
		ORDER BY created_at DESC;
	`

	rows, err := r.DB.QueryContext(ctx, query, tourID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var reviews []*models.Review
	for rows.Next() {
		var review models.Review
		err := rows.Scan(
			&review.ID,
			&review.TourID,
			&review.TouristID,
			&review.Rating,
			&review.Comment,
			&review.VisitDate,
			&review.CreatedAt,
			pq.Array(&review.Images),
		)
		if err != nil {
			return nil, err
		}
		reviews = append(reviews, &review)
	}
	return reviews, nil
}

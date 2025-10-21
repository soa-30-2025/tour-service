package repository

import (
	"context"
	"tour-service/models"

	"github.com/jackc/pgx/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)


type ReviewRepository struct {
	DB *pgxpool.Pool
}

func NewReviewRepository(db *pgxpool.Pool) *ReviewRepository {
	return &ReviewRepository{DB: db}
}

func (r *ReviewRepository) CreateReview(ctx context.Context, review *models.Review) error {
    query := `
        INSERT INTO reviews (tour_id, tourist_id, rating, comment, visit_date, images, created_at)
        VALUES ($1, $2, $3, $4, $5, $6, $7) 
        RETURNING id`
    
    var imagesArray pgtype.TextArray
    if err := imagesArray.Set(review.Images); err != nil {
        return err
    }
    
    err := r.DB.QueryRow(ctx, query, 
        review.TourID, 
        review.TouristID,
        review.Rating,
        review.Comment,
        review.VisitDate,
        &imagesArray,
        review.CreatedAt,
    ).Scan(&review.ID)
    
    return err
}

/*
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
	*/

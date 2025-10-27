package repository

import (
	"context"
	"log"
	"tour-service/models"

	"github.com/jackc/pgx/v5"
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
    
    err := r.DB.QueryRow(ctx, query, 
        review.TourID, 
        review.TouristID,
        review.Rating,
        review.Comment,
        review.VisitDate,
        review.Images, 
        review.CreatedAt,
    ).Scan(&review.ID)
    
    if err != nil {
        log.Printf("ERROR in database insert: %v", err)
    } else {
        log.Printf("Review inserted successfully with ID: %s", review.ID)
    }
    return err
}

func (r *ReviewRepository) GetReviewsByTour(ctx context.Context, tourID string) ([]*models.Review, error) {
	query := `
		SELECT id, tour_id, tourist_id, rating, comment, visit_date, images, created_at
		FROM reviews 
		WHERE tour_id = $1 
		ORDER BY created_at DESC`
	
	rows, err := r.DB.Query(ctx, query, tourID)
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
			&review.Images, 
			&review.CreatedAt,
		)
		if err != nil {
			return nil, err
		}
		
		reviews = append(reviews, &review)
	}
	
	return reviews, nil
}

// CheckIfReviewExists proverava da li turista već ima review za turu
func (r *ReviewRepository) CheckIfReviewExists(ctx context.Context, tourID, touristID string) (bool, string, error) {
    var reviewID string
    
    query := `
        SELECT id FROM reviews 
        WHERE tour_id = $1 AND tourist_id = $2
        LIMIT 1
    `
    
    err := r.DB.QueryRow(ctx, query, tourID, touristID).Scan(&reviewID)
    if err != nil {
        if err == pgx.ErrNoRows {
            return false, "", nil
        }
        return false, "", err
    }
    
    return true, reviewID, nil
}
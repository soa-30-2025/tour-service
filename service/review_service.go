package services

import (
	"context"
	"time"

	"tour-service/models"
	"tour-service/repository"
)

type ReviewService struct {
	Repo *repository.ReviewRepository
}

func NewReviewService(repo *repository.ReviewRepository) *ReviewService {
	return &ReviewService{Repo: repo}
}

func (s *ReviewService) CreateReview(ctx context.Context, review *models.Review) (*models.Review, error) {
	review.CreatedAt = time.Now()
	return s.Repo.CreateReview(ctx, review)
}

func (s *ReviewService) GetReviewsByTour(ctx context.Context, tourID string) ([]*models.Review, error) {
	return s.Repo.GetReviewsByTour(ctx, tourID)
}

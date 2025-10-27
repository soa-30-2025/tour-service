package services

import (
	"context"
	"log"

	"tour-service/models"
	"tour-service/repository"
	"tour-service/storage"
)

type ReviewService struct {
    Repo  *repository.ReviewRepository
    Store *storage.DiskStore
}

func NewReviewService(repo *repository.ReviewRepository, store *storage.DiskStore) *ReviewService {
    return &ReviewService{
        Repo:  repo,
        Store: store,
    }
}

func (s *ReviewService) CreateReview(ctx context.Context, review *models.Review, images []*models.ReviewImage) (*models.Review, error) {    
    var savedImageURLs []string
    for i, img := range images {
        if img != nil && len(img.Data) > 0 {
            log.Printf("Processing image %d: %s", i, img.Filename)
            imagePath, err := s.Store.SaveBytes(ctx, review.TourID, img.Filename, img.Data)
            if err != nil {
                log.Printf("ERROR saving image %d: %v", i, err)
                return nil, err
            }
            savedImageURLs = append(savedImageURLs, imagePath)
        }
    }
    
    review.Images = savedImageURLs
    
    if err := s.Repo.CreateReview(ctx, review); err != nil {
        return nil, err
    }
    
    return review, nil
}


func (s *ReviewService) GetReviewsByTour(ctx context.Context, tourID string) ([]*models.Review, error) {
    return s.Repo.GetReviewsByTour(ctx, tourID)
}

func (s *ReviewService) CheckIfReviewExists(ctx context.Context, tourID, touristID string) (bool, string, error) {
    return s.Repo.CheckIfReviewExists(ctx, tourID, touristID)
}
package services

import (
	"context"
	"tour-service/models"
	"tour-service/repository"
)

type TourService struct {
	Repo *repository.TourRepository
}

func NewTourService(repo *repository.TourRepository) *TourService {
	return &TourService{Repo: repo}
}

func (s *TourService) CreateTour(ctx context.Context, tour *models.Tour) error {
	tour.Status = "draft"
	tour.Price = 0
	return s.Repo.CreateTour(ctx, tour)
}

func (s *TourService) GetToursByAuthor(ctx context.Context, authorID string) ([]*models.Tour, error) {
    return s.Repo.GetToursByAuthor(ctx, authorID)
}

func (s *TourService) GetTourById(ctx context.Context, id string) (*models.Tour, error) {
    return s.Repo.GetTourById(ctx, id)
}

func (s *TourService) GetAllTours(ctx context.Context) ([]*models.Tour, error) {
	return s.Repo.GetAllTours(ctx)
}



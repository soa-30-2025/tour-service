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

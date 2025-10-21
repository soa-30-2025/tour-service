package services

import (
	"context"
	"fmt"

	"tour-service/models"
	"tour-service/repository"
	"tour-service/storage"
)

type TourService struct {
	Repo  *repository.TourRepository
	store *storage.DiskStore
}

var ErrInvalidStatus = fmt.Errorf("invalid tour status")

func NewTourService(repo *repository.TourRepository, s *storage.DiskStore) *TourService {
	return &TourService{Repo: repo, store: s}
}

func (s *TourService) CreateTour(ctx context.Context, tour *models.Tour) (string, error) {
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

func (s *TourService) AddKeypoint(ctx context.Context, tourID string, order int, name, desc string, lat, lon float64, imageBytes []byte, filename string) (*models.Keypoint, error) {
	var imagePath string
	var err error
	if len(imageBytes) > 0 && filename != "" {
		imagePath, err = s.store.SaveBytes(ctx, tourID, filename, imageBytes)
		if err != nil {
			return nil, err
		}
	}
	id, err := s.Repo.InsertKeypoint(ctx, tourID, order, name, desc, lat, lon, imagePath)
	if err != nil {
		return nil, err
	}

	kp := &models.Keypoint{
		ID:          id,
		TourID:      tourID,
		Order:       order,
		Name:        name,
		Description: desc,
		Lat:         lat,
		Lon:         lon,
		ImagePath:   imagePath,
	}
	return kp, nil
}

func (s *TourService) UpdateTour(ctx context.Context, id string, name, description, difficulty string, tags []string, travelTimes map[string]int, lengthKm float64, status string) (*models.Tour, error) {
	// here you can add business validation, e.g.:
	// - check that status is one of allowed values
	// - if publishing, validate business rules: >=2 keypoints, etc.
	// For now, we simply forward to repo.

	// example validation (optional)
	allowed := map[string]bool{"draft": true, "published": true, "archived": true}
	if status != "" && !allowed[status] {
		return nil, ErrInvalidStatus
	}

	return s.Repo.UpdateTour(ctx, id, name, description, difficulty, tags, travelTimes, lengthKm, status)
}

func (s *TourService) GetTourWithKeypoints(ctx context.Context, id string) (*models.Tour, []*models.Keypoint, error) {
	// ovde repo može da ima jednu metodu koja vraća tour + keypoints,
	// ili mi ovde pozovemo repo.GetTourById i repo.GetKeypointsByTour
	// Pretpostavimo da repo ima GetTourById (napravljeno gore) i GetKeypointsByTour (implementiraj ako nema)
	tour, err := s.Repo.GetTourById(ctx, id)
	if err != nil {
		return nil, nil, err
	}

	// pokušaj da iskoristimo repo metodu za keypoints: GetKeypointsByTour
	kps, err := s.Repo.GetKeypointsByTour(ctx, id)
	if err != nil {
		return tour, nil, err
	}

	return tour, kps, nil
}

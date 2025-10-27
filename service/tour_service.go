package services

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"os"
	"time"

	"tour-service/models"
	"tour-service/repository"
	"tour-service/saga"
	"tour-service/storage"

	"go.opentelemetry.io/otel"
)

type TourService struct {
	Repo  *repository.TourRepository
	store *storage.DiskStore
	pub   *saga.Publisher
	sub   *saga.Subscriber
}

var ErrInvalidStatus = fmt.Errorf("invalid tour status")

func NewTourService(repo *repository.TourRepository, s *storage.DiskStore, pub *saga.Publisher, sub *saga.Subscriber) *TourService {
	t := &TourService{
		Repo:  repo,
		store: s,
		pub:   pub,
		sub:   sub,
	}
	t.setupSubscribers()
	return t
}

func (t *TourService) setupSubscribers() {
	err := t.sub.Subscribe("purchase.command", func(msgData []byte) {
		t.handleCheckoutCommand(msgData)
	})
	if err != nil {
		log.Fatalf("Failed to subscribe to purchase.command: %v", err)
	}
}

func (t *TourService) handleCheckoutCommand(data []byte) {
	var cmd models.CheckoutCommand
	if err := json.Unmarshal(data, &cmd); err != nil {
		log.Printf("[PURCHASE SERVICE] Invalid reply received: %v", err)
		return
	}

	ctx := context.Background()

	var failedReason string
	allToursValid := true

	for _, item := range cmd.Items {
		isValid, reason := t.Repo.ValidateSingleTour(ctx, item)

		if !isValid {
			allToursValid = false
			failedReason = reason
			break
		}
	}

	reply := models.PurchaseReply{
		SagaID: cmd.SagaID,
		UserID: cmd.UserID,
	}

	if allToursValid {
		reply.Type = models.ToursValidated
	} else {
		reply.Type = models.ToursInvalid
		reply.Reason = failedReason
	}

	if err := t.pub.Publish("purchase.reply", reply); err != nil {
		log.Printf("[TOUR SERVICE] Failed to publish reply for Saga %s: %v", cmd.SagaID, err)
	}
}

func (s *TourService) CreateTour(ctx context.Context, tour *models.Tour) (*models.Tour, error) {
	tour.Status = "draft"
	return s.Repo.CreateTour(ctx, tour)
}

func (s *TourService) GetToursByAuthor(ctx context.Context, authorID string) ([]*models.Tour, error) {
	return s.Repo.GetToursByAuthor(ctx, authorID)
}

func (s *TourService) GetTourById(ctx context.Context, id string) (*models.Tour, error) {
	return s.Repo.GetTourById(ctx, id)
}

func (s *TourService) GetAllTours(ctx context.Context) ([]*models.Tour, error) {
	tracer := otel.Tracer("tour-service.service")
	ctx, span := tracer.Start(ctx, "TourService.GetAllTours")
	defer span.End()

	tours, err := s.Repo.GetAllTours(ctx)
	if err != nil {
		span.RecordError(err)
	}
	return tours, err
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

func (s *TourService) UpdateTour(ctx context.Context, id string, name, description, difficulty string, tags []string, travelTimes map[string]int, lengthKm float64, status string, price float64, departure_date time.Time) (*models.Tour, error) {
	allowed := map[string]bool{"draft": true, "published": true, "archived": true}
	if status != "" && !allowed[status] {
		return nil, ErrInvalidStatus
	}

	return s.Repo.UpdateTour(ctx, id, name, description, difficulty, tags, travelTimes, lengthKm, status, price, departure_date)
}

func (s *TourService) GetTourWithKeypoints(ctx context.Context, id string) (*models.Tour, []*models.Keypoint, error) {
	tour, err := s.Repo.GetTourById(ctx, id)
	if err != nil {
		return nil, nil, err
	}

	kps, err := s.Repo.GetKeypointsByTour(ctx, id)
	if err != nil {
		return tour, nil, err
	}

	return tour, kps, nil
}

func (s *TourService) OpenKeypointImage(ctx context.Context, keypointID string) (io.ReadCloser, error) {

	imgPath, err := s.Repo.GetKeypointImagePath(ctx, keypointID)
	if err != nil {
		return nil, err
	}
	if imgPath == "" {
		return nil, fmt.Errorf("no image for keypoint")
	}

	abs := s.store.ResolvePath(imgPath)
	f, err := os.Open(abs)
	if err != nil {
		return nil, err
	}

	return f, nil
}

func (s *TourService) ReorderKeypoints(ctx context.Context, tourID string, orderedIDs []string) error {
	return s.Repo.ReorderKeypoints(ctx, tourID, orderedIDs)
}

func (s *TourService) UpdateKeypoint(ctx context.Context, keypointID string, name, description *string, lat, lon *float64) (*models.Keypoint, error) {
	return s.Repo.UpdateKeypoint(ctx, keypointID, name, description, lat, lon)
}

func (s *TourService) DeleteKeypoint(ctx context.Context, keypointID string) error {
	return s.Repo.DeleteKeypoint(ctx, keypointID)
}

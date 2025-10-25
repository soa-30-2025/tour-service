package services

import (
	"context"
	"time"
	"tour-service/models"
	"tour-service/proto/stakeholder"
	"tour-service/proto/tour"
	"tour-service/repository"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type TourExecutionService struct {
	executionRepo  *repository.TourExecutionRepo
	tourRepo       *repository.TourRepository
	positionClient stakeholder.StakeholderClient
}

// NewTourExecutionService - KREIRAJ OVU FUNKCIJU
func NewTourExecutionService(executionRepo *repository.TourExecutionRepo, tourRepo *repository.TourRepository, positionClient stakeholder.StakeholderClient) *TourExecutionService {
	return &TourExecutionService{
		executionRepo:  executionRepo,
		tourRepo:       tourRepo,
		positionClient: positionClient,
	}
}

// StartTour - kreira novu tour execution sesiju
func (s *TourExecutionService) StartTour(ctx context.Context, touristID, tourID string) (*tour.TourExecution, error) {
	// Proveri da li turista već ima aktivnu turu
	activeExecution, _ := s.executionRepo.GetActiveByTouristID(ctx, touristID)
	if activeExecution != nil {
		return nil, status.Errorf(codes.FailedPrecondition, "tourist already has an active tour")
	}

	// Proveri da li turista ima postavljenu poziciju PREKO STAKEHOLDER SERVISA
	positionResp, err := s.positionClient.GetCurrentPosition(ctx, &stakeholder.GetPositionRequest{})
	if err != nil {
		return nil, status.Errorf(codes.FailedPrecondition, "tourist must set position first using position simulator: %v", err)
	}

	position := positionResp.GetPosition()
	if position == nil {
		return nil, status.Errorf(codes.FailedPrecondition, "tourist position not found")
	}

	// Proveri da li tura postoji i da li je objavljena ili arhivirana
	tourData, err := s.tourRepo.GetTourById(ctx, tourID)
	if err != nil {
		return nil, status.Errorf(codes.NotFound, "tour not found")
	}

	if tourData.Status != "published" && tourData.Status != "archived" {
		return nil, status.Errorf(codes.FailedPrecondition, "tour is not available for execution")
	}

	// Kreiraj tour execution
	execution, err := s.executionRepo.Create(ctx, tourID, touristID, position.GetLatitude(), position.GetLongitude())
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to start tour: %v", err)
	}

	return s.toProtoExecution(execution), nil
}

// toProtoExecution - konvertuje model u proto message
func (s *TourExecutionService) toProtoExecution(execution *models.TourExecution) *tour.TourExecution {
	protoExecution := &tour.TourExecution{
		Id:            execution.ID,
		TourId:        execution.TourID,
		TouristId:     execution.TouristID,
		Status:        execution.Status,
		Lat:           execution.Lat,
		Lng:           execution.Lng,
		StartTime:     timestamppb.New(execution.StartTime),
		LastActivity:  timestamppb.New(execution.LastActivity),
		CompletedKeyPoints: []*tour.CompletedKeyPoint{},
	}
	
	if execution.EndTime != nil {
		protoExecution.EndTime = timestamppb.New(*execution.EndTime)
	}
	
	return protoExecution
}

func (s *TourExecutionService) UpdateTourExecution(ctx context.Context, touristID, executionID, newStatus string, lat, lng float64) (*tour.TourExecution, error) {
    execution, err := s.executionRepo.GetByID(ctx, executionID)
    if err != nil {
        return nil, status.Errorf(codes.NotFound, "tour execution not found")
    }
    
    if execution.TouristID != touristID {
        return nil, status.Errorf(codes.PermissionDenied, "tour execution does not belong to this tourist")
    }
    
    var endTime *time.Time
    if newStatus == "completed" || newStatus == "abandoned" {
        if execution.Status != "completed" && execution.Status != "abandoned" {
            now := time.Now()
            endTime = &now
        }
    }
    
    updateLatLng := false
    if lat != 0 && lng != 0 && (lat != execution.Lat || lng != execution.Lng) {
        updateLatLng = true
    }
    
    updatedExecution, err := s.executionRepo.Update(ctx, executionID, newStatus, lat, lng, endTime, updateLatLng)
    if err != nil {
        return nil, status.Errorf(codes.Internal, "failed to update tour execution: %v", err)
    }
    
    return s.toProtoExecution(updatedExecution), nil
}
package services

import (
	"context"
	"fmt"
	"math"
	"time"
	"tour-service/models"
	"tour-service/proto/stakeholder"
	"tour-service/proto/tour"
	"tour-service/repository"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type TourExecutionService struct {
	executionRepo  *repository.TourExecutionRepo
	tourRepo       *repository.TourRepository
	positionClient stakeholder.StakeholderClient
}

func NewTourExecutionService(executionRepo *repository.TourExecutionRepo, tourRepo *repository.TourRepository, positionClient stakeholder.StakeholderClient) *TourExecutionService {
	return &TourExecutionService{
		executionRepo:  executionRepo,
		tourRepo:       tourRepo,
		positionClient: positionClient,
	}
}

func (s *TourExecutionService) StartTour(ctx context.Context, touristID, tourID string) (*tour.TourExecution, error) {
	activeExecution, _ := s.executionRepo.GetActiveByTouristID(ctx, touristID)
	if activeExecution != nil {
		return nil, status.Errorf(codes.FailedPrecondition, "tourist already has an active tour")
	}

	md := metadata.Pairs("x-user-id", touristID)
	ctxWithMetadata := metadata.NewOutgoingContext(ctx, md)

	positionResp, err := s.positionClient.GetCurrentPosition(ctxWithMetadata, &stakeholder.GetPositionRequest{})
	if err != nil {
		return nil, status.Errorf(codes.FailedPrecondition, "tourist must set position first using position simulator: %v", err)
	}

	position := positionResp.GetPosition()
	if position == nil {
		return nil, status.Errorf(codes.FailedPrecondition, "tourist position not found")
	}

	tourData, err := s.tourRepo.GetTourById(ctx, tourID)
	if err != nil {
		return nil, status.Errorf(codes.NotFound, "tour not found")
	}

	if tourData.Status != "published" && tourData.Status != "archived" {
		return nil, status.Errorf(codes.FailedPrecondition, "tour is not available for execution")
	}

	execution, err := s.executionRepo.Create(ctx, tourID, touristID, position.GetLatitude(), position.GetLongitude())
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to start tour: %v", err)
	}

	return s.toProtoExecution(execution), nil
}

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

func (s *TourExecutionService) CheckKeypointProximity(ctx context.Context, touristID, executionID string) (bool, error) {
    execution, err := s.executionRepo.GetByID(ctx, executionID)

	md := metadata.Pairs("x-user-id", touristID)
    ctxWithMetadata := metadata.NewOutgoingContext(ctx, md)

    positionResp, err := s.positionClient.GetCurrentPosition(ctxWithMetadata, &stakeholder.GetPositionRequest{})
    if err != nil {
        return false, status.Errorf(codes.Internal, "failed to get tourist position: %v", err)
    }

    position := positionResp.GetPosition()
    if position == nil {
        return false, status.Errorf(codes.NotFound, "tourist position not found")
    }

    _, err = s.executionRepo.Update(ctx, executionID, "", position.GetLatitude(), position.GetLongitude(), nil, true)
    if err != nil {
        return false, status.Errorf(codes.Internal, "failed to update position: %v", err)
    }

    _, keypoints, err := s.tourRepo.GetTourWithKeypoints(ctx, execution.TourID)
    if err != nil {
        return false, status.Errorf(codes.Internal, "failed to get tour keypoints: %v", err)
    }

    if len(keypoints) == 0 {
        return false, nil
    }

    completedKeypoints, err := s.executionRepo.GetCompletedKeypoints(ctx, executionID)
    if err != nil {
        return false, status.Errorf(codes.Internal, "failed to get completed keypoints: %v", err)
    }

    nextKeypoint := s.findNextKeypoint(keypoints, completedKeypoints)
    if nextKeypoint == nil {
        return false, nil 
    }

    distance := calculateDistance(
        position.GetLatitude(), 
        position.GetLongitude(),
        nextKeypoint.Lat, 
        nextKeypoint.Lon,
    )

    isNear := distance <= 500

    if isNear {
        err = s.executionRepo.CompleteKeypoint(ctx, executionID, nextKeypoint.ID)
        if err != nil {
            return false, status.Errorf(codes.Internal, "failed to complete keypoint: %v", err)
        }
    }

    return isNear, nil
}

func (s *TourExecutionService) findNextKeypoint(keypoints []*models.Keypoint, completedKeypoints []*models.CompletedKeyPoint) *models.Keypoint {
    completedMap := make(map[string]bool)
    for _, ckp := range completedKeypoints {
        completedMap[ckp.KeyPointID] = true
    }

    for _, kp := range keypoints {
        if !completedMap[kp.ID] {
            return kp
        }
    }

    return nil 
}

func calculateDistance(lat1, lon1, lat2, lon2 float64) float64 {
    const R = 6371000 
    
    dLat := (lat2 - lat1) * math.Pi / 180
    dLon := (lon2 - lon1) * math.Pi / 180
    
    a := math.Sin(dLat/2)*math.Sin(dLat/2) +
        math.Cos(lat1*math.Pi/180)*math.Cos(lat2*math.Pi/180)*
            math.Sin(dLon/2)*math.Sin(dLon/2)
    
    c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))
    
    return R * c
}

func (s *TourExecutionService) GetCompletionStatus(ctx context.Context, executionID string) (map[string]interface{}, error) {
    completedCount, totalCount, err := s.executionRepo.GetCompletedKeypointsCount(ctx, executionID)
    if err != nil {
        return nil, status.Errorf(codes.Internal, "failed to get completion status: %v", err)
    }
    
    allCompleted := completedCount >= totalCount && totalCount > 0
    
    return map[string]interface{}{
        "completed_keypoints": completedCount,
        "total_keypoints":     totalCount,
        "all_completed":       allCompleted,
        "progress":            fmt.Sprintf("%d/%d", completedCount, totalCount),
    }, nil
}

func (s *TourExecutionService) GetTourExecutionByTourAndTourist(ctx context.Context, tourID, touristID string) (*models.TourExecution, error) {
    return s.executionRepo.FindByTourAndTourist(ctx, tourID, touristID)
}



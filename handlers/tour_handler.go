package handlers

import (
	"context"
	"io"
	"log"

	"time"
	"tour-service/models"
	tourpb "tour-service/proto/tour"
	services "tour-service/service"
	"tour-service/utils"

	"go.opentelemetry.io/otel"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

const imageChunkSize = 64 * 1024

type TourHandler struct {
	tourpb.UnimplementedTourServiceServer
	Service       *services.TourService
	ReviewService *services.ReviewService
	ExecutionService *services.TourExecutionService
}

func (h *TourHandler) CreateTour(ctx context.Context, req *tourpb.CreateTourRequest) (*tourpb.CreateTourResponse, error) {
	meta := utils.ExtractMetadata(ctx)
	authorID := meta["x-user-id"]

	tour := &models.Tour{
		Name:          req.Name,
		Description:   req.Description,
		Difficulty:    req.Difficulty,
		Tags:          req.Tags,
		AuthorID:      authorID,
		TravelTimes:   req.TravelTimes,
		Price:         req.Price,
		DepartureDate: req.DepartureDate.AsTime(),
	}

	createdTour, err := h.Service.CreateTour(ctx, tour)
	if err != nil {
		return nil, err
	}

	t := &tourpb.Tour{
		Id:          createdTour.ID,
		Name:        createdTour.Name,
		Description: createdTour.Description,
		Difficulty:  createdTour.Difficulty,
		Tags:        createdTour.Tags,
		Status:      createdTour.Status,
		Price:       createdTour.Price,
		TravelTimes: createdTour.TravelTimes,
		CreatedAt:   timestamppb.New(createdTour.CreatedAt),
		UpdatedAt:   createdTour.UpdatedAt.Format(time.RFC3339),
	}

	return &tourpb.CreateTourResponse{Tour: t}, nil
}

func (h *TourHandler) GetToursByAuthor(ctx context.Context, req *tourpb.GetToursByAuthorRequest) (*tourpb.GetToursByAuthorResponse, error) {
	authorID := req.GetAuthorId()
	tours, err := h.Service.GetToursByAuthor(ctx, authorID)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "get tours by author: %v", err)
	}

	var pbTours []*tourpb.Tour
	for _, t := range tours {
		pbt := modelTourToPb(t)
		pbTours = append(pbTours, pbt)
	}
	return &tourpb.GetToursByAuthorResponse{Tours: pbTours}, nil
}

func (h *TourHandler) GetTour(ctx context.Context, req *tourpb.GetTourRequest) (*tourpb.GetTourResponse, error) {
	t, kps, err := h.Service.GetTourWithKeypoints(ctx, req.GetId())
	if err != nil {
		return nil, status.Errorf(codes.NotFound, "tour not found: %v", err)
	}
	pbTour := modelTourToPb(t)
	var pbKps []*tourpb.Keypoint
	for _, kp := range kps {
		pbk := &tourpb.Keypoint{
			Id:          kp.ID,
			TourId:      kp.TourID,
			Order:       int32(kp.Order),
			Name:        kp.Name,
			Description: kp.Description,
			Lat:         kp.Lat,
			Lon:         kp.Lon,
			ImagePath:   kp.ImagePath,
		}
		if !kp.CreatedAt.IsZero() {
			pbk.CreatedAt = kp.CreatedAt.Format(time.RFC3339)
		}
		if !kp.UpdatedAt.IsZero() {
			pbk.UpdatedAt = kp.UpdatedAt.Format(time.RFC3339)
		}
		pbKps = append(pbKps, pbk)
	}
	return &tourpb.GetTourResponse{Tour: pbTour, Keypoints: pbKps}, nil
}

func (h *TourHandler) GetAllTours(ctx context.Context, req *tourpb.GetAllToursRequest) (*tourpb.GetAllToursResponse, error) {
	tracer := otel.Tracer("tour-service")
	ctx, span := tracer.Start(ctx, "GetAllTours")
	defer span.End()

	tours, err := h.Service.GetAllTours(ctx)
	if err != nil {
		span.RecordError(err)
		return nil, status.Errorf(codes.Internal, "get all tours: %v", err)
	}
	var pbTours []*tourpb.Tour
	for _, t := range tours {
		pbTours = append(pbTours, modelTourToPb(t))
	}
	return &tourpb.GetAllToursResponse{Tours: pbTours}, nil
}

func (h *TourHandler) AddKeypoint(ctx context.Context, req *tourpb.AddKeypointRequest) (*tourpb.AddKeypointResponse, error) {
	kp, err := h.Service.AddKeypoint(ctx, req.TourId, int(req.Order), req.Name, req.Description, req.Lat, req.Lon, req.Image, req.ImageFilename)
	if err != nil {
		return nil, err
	}
	pbk := &tourpb.Keypoint{
		Id: kp.ID, TourId: kp.TourID, Order: int32(kp.Order), Name: kp.Name, Description: kp.Description,
		Lat: kp.Lat, Lon: kp.Lon, ImagePath: kp.ImagePath, CreatedAt: time.Now().Format(time.RFC3339),
	}
	return &tourpb.AddKeypointResponse{Keypoint: pbk}, nil
}

func (h *TourHandler) UpdateTour(ctx context.Context, req *tourpb.UpdateTourRequest) (*tourpb.UpdateTourResponse, error) {
	// convert pb map to go map if needed (pb.TravelTimes is map<string,int32> -> map[string]int)
	var travelTimes map[string]int
	if req.TravelTimes != nil {
		travelTimes = make(map[string]int, len(req.TravelTimes))
		for k, v := range req.TravelTimes {
			travelTimes[k] = int(v)
		}
	}

	// convert tags []string already match

	t, err := h.Service.UpdateTour(ctx, req.GetId(), req.GetName(), req.GetDescription(), req.GetDifficulty(), req.GetTags(), travelTimes, req.GetLengthKm(), req.GetStatus(), req.GetPrice(), req.GetDepartureDate().AsTime())
	if err != nil {
		// map service repo errors to gRPC status codes
		if err == services.ErrInvalidStatus {
			return nil, status.Errorf(codes.InvalidArgument, "invalid status: %v", err)
		}
		return nil, status.Errorf(codes.Internal, "update tour: %v", err)
	}

	// map models.Tour -> pb.Tour
	pbt := &tourpb.Tour{
		Id:          t.ID,
		AuthorId:    t.AuthorID,
		Name:        t.Name,
		Description: t.Description,
		Difficulty:  t.Difficulty,
		Tags:        t.Tags,
		LengthKm:    t.LengthKm,
		Status:      t.Status,
	}

	if t.TravelTimes != nil {
		pbt.TravelTimes = make(map[string]int32, len(t.TravelTimes))
		for k, v := range t.TravelTimes {
			pbt.TravelTimes[k] = int32(v)
		}
	}
	// optional: set created/updated/published/archived as strings if pb has them

	// if t.UpdatedAt.IsZero() == false {
	// 	pbt.UpdatedAt = t.UpdatedAt.Format(time.RFC3339)
	// }
	// if t.PublishedAt != nil {
	// 	pbt.PublishedAt = t.PublishedAt.Format(time.RFC3339)
	// }
	// if t.ArchivedAt != nil {
	// 	pbt.ArchivedAt = t.ArchivedAt.Format(time.RFC3339)
	// }

	return &tourpb.UpdateTourResponse{Tour: pbt}, nil
}

func modelTourToPb(t *models.Tour) *tourpb.Tour {
	pbt := &tourpb.Tour{
		Id:          t.ID,
		AuthorId:    t.AuthorID,
		Name:        t.Name,
		Description: t.Description,
		Difficulty:  t.Difficulty,
		Tags:        t.Tags,
		LengthKm:    t.LengthKm,
		Status:      t.Status,
		Price:       t.Price,
	}
	if t.TravelTimes != nil {
		pbt.TravelTimes = make(map[string]int32, len(t.TravelTimes))
		for k, v := range t.TravelTimes {
			pbt.TravelTimes[k] = int32(v)
		}
	}
	if !t.DepartureDate.IsZero() {
		pbt.DepartureDate = timestamppb.New(t.DepartureDate)
	}
	if !t.CreatedAt.IsZero() {
		pbt.CreatedAt = timestamppb.New(t.CreatedAt)
	}
	if !t.UpdatedAt.IsZero() {
		pbt.UpdatedAt = t.UpdatedAt.Format(time.RFC3339)
	}
	if t.PublishedAt != nil {
		pbt.PublishedAt = t.PublishedAt.Format(time.RFC3339)
	}
	if t.ArchivedAt != nil {
		pbt.ArchivedAt = t.ArchivedAt.Format(time.RFC3339)
	}
	return pbt
}

func (h *TourHandler) CreateReview(ctx context.Context, req *tourpb.CreateReviewRequest) (*tourpb.CreateReviewResponse, error) {
	meta := utils.ExtractMetadata(ctx)
	touristID := meta["x-user-id"]

	var images []*models.ReviewImage
	log.Printf("Number of images: %d", len(req.Images))
	for i, img := range req.Images {
		if img != nil {
			log.Printf("Image %d: %s (%s, %d bytes)", i, img.Filename, img.ContentType, len(img.Data))
			images = append(images, &models.ReviewImage{
				Data:        img.Data,
				Filename:    img.Filename,
				ContentType: img.ContentType,
			})
		}
	}

	review := &models.Review{
		TourID:    req.TourId,
		TouristID: touristID,
		Rating:    int(req.Rating),
		Comment:   req.Comment,
		VisitDate: req.VisitDate.AsTime(),
		CreatedAt: time.Now(),
	}

	createdReview, err := h.ReviewService.CreateReview(ctx, review, images)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to create review: %v", err)
	}

	pbReview := &tourpb.Review{
		Id:        createdReview.ID,
		TourId:    createdReview.TourID,
		TouristId: createdReview.TouristID,
		Rating:    int32(createdReview.Rating),
		Comment:   createdReview.Comment,
		VisitDate: timestamppb.New(createdReview.VisitDate),
		CreatedAt: timestamppb.New(createdReview.CreatedAt),
		ImageUrls: createdReview.Images,
	}

	return &tourpb.CreateReviewResponse{Review: pbReview}, nil
}

func (h *TourHandler) GetReviewsByTour(ctx context.Context, req *tourpb.GetReviewsByTourRequest) (*tourpb.GetReviewsByTourResponse, error) {
	if h.ReviewService == nil {
		return nil, status.Errorf(codes.Internal, "review service not initialized")
	}

	reviews, err := h.ReviewService.GetReviewsByTour(ctx, req.TourId)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to get reviews: %v", err)
	}

	var pbReviews []*tourpb.Review
	for _, review := range reviews {
		pbReview := &tourpb.Review{
			Id:        review.ID,
			TourId:    review.TourID,
			TouristId: review.TouristID,
			Rating:    int32(review.Rating),
			Comment:   review.Comment,
			VisitDate: timestamppb.New(review.VisitDate),
			CreatedAt: timestamppb.New(review.CreatedAt),
			ImageUrls: review.Images,
		}
		pbReviews = append(pbReviews, pbReview)
	}

	return &tourpb.GetReviewsByTourResponse{Reviews: pbReviews}, nil
}

func (h *TourHandler) GetKeypointImage(req *tourpb.GetKeypointImageRequest, stream tourpb.TourService_GetKeypointImageServer) error {
	ctx := stream.Context()
	rc, err := h.Service.OpenKeypointImage(ctx, req.GetKeypointId())
	if err != nil {
		return status.Errorf(codes.NotFound, "image not found: %v", err)
	}
	defer rc.Close()

	buf := make([]byte, imageChunkSize)
	for {
		n, readErr := rc.Read(buf)
		if n > 0 {
			chunk := &tourpb.ImageChunk{Data: buf[:n]}
			if err := stream.Send(chunk); err != nil {
				return status.Errorf(codes.Internal, "send chunk error: %v", err)
			}
		}
		if readErr != nil {
			if readErr == io.EOF {
				break
			}

			return status.Errorf(codes.Internal, "read file error: %v", readErr)
		}
	}
	return nil
}

func (h *TourHandler) ReorderKeypoints(ctx context.Context, req *tourpb.ReorderKeypointsRequest) (*tourpb.ReorderKeypointsResponse, error) {
	err := h.Service.ReorderKeypoints(ctx, req.TourId, req.OrderedIds)
	if err != nil {
		return nil, err
	}

	return &tourpb.ReorderKeypointsResponse{Ok: true}, nil
}

func (h *TourHandler) UpdateKeypoint(ctx context.Context, req *tourpb.UpdateKeypointRequest) (*tourpb.UpdateKeypointResponse, error) {
	var namePtr, descPtr *string
	var latPtr, lonPtr *float64

	if req.GetName() != "" {
		n := req.GetName()
		namePtr = &n
	}
	if req.GetDescription() != "" {
		d := req.GetDescription()
		descPtr = &d
	}

	if req.Lat != 0 || req.Lon != 0 {
		lat := req.Lat
		lon := req.Lon
		latPtr = &lat
		lonPtr = &lon
	}
	kp, err := h.Service.UpdateKeypoint(ctx, req.KeypointId, namePtr, descPtr, latPtr, lonPtr)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "update failed: %v", err)
	}

	return &tourpb.UpdateKeypointResponse{
		Keypoint: &tourpb.Keypoint{
			Id:          kp.ID,
			TourId:      kp.TourID,
			Order:       int32(kp.Order),
			Name:        kp.Name,
			Description: kp.Description,
			Lat:         kp.Lat,
			Lon:         kp.Lon,
			ImagePath:   kp.ImagePath,
			CreatedAt:   kp.CreatedAt.Format(time.RFC3339),
			UpdatedAt:   kp.UpdatedAt.Format(time.RFC3339),
		},
	}, nil
}

func (h *TourHandler) DeleteKeypoint(ctx context.Context, req *tourpb.DeleteKeypointRequest) (*tourpb.DeleteKeypointResponse, error) {
	if err := h.Service.DeleteKeypoint(ctx, req.KeypointId); err != nil {
		return nil, status.Errorf(codes.Internal, "delete failed: %v", err)
	}
	return &tourpb.DeleteKeypointResponse{Ok: true}, nil
}

func (h *TourHandler) StartTour(ctx context.Context, req *tourpb.StartTourRequest) (*tourpb.StartTourResponse, error) {
	meta := utils.ExtractMetadata(ctx)
    touristID := meta["x-user-id"]
	
	execution, err := h.ExecutionService.StartTour(ctx, touristID, req.GetTourId())
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to start tour: %v", err)
	}

	return &tourpb.StartTourResponse{
		Execution: execution,
	}, nil
}

func (h *TourHandler) UpdateTourExecution(ctx context.Context, req *tourpb.UpdateTourExecutionRequest) (*tourpb.UpdateTourExecutionResponse, error) {
	meta := utils.ExtractMetadata(ctx)
    touristID := meta["x-user-id"]
    
    execution, err := h.ExecutionService.UpdateTourExecution(ctx, touristID, req.GetExecutionId(), req.GetStatus(), req.GetLat(), req.GetLng())
    if err != nil {
        return nil, status.Errorf(codes.Internal, "failed to update tour execution: %v", err)
    }

    return &tourpb.UpdateTourExecutionResponse{
        Execution: execution,
    }, nil
}

func (h *TourHandler) CheckKeypointProximity(ctx context.Context, req *tourpb.CheckKeypointProximityRequest) (*tourpb.CheckKeypointProximityResponse, error) {
    meta := utils.ExtractMetadata(ctx)
    touristID := meta["x-user-id"]
    
    result, err := h.ExecutionService.CheckKeypointProximity(ctx, touristID, req.GetExecutionId())
    if err != nil {
        return nil, status.Errorf(codes.Internal, "failed to check keypoint proximity: %v", err)
    }

    return &tourpb.CheckKeypointProximityResponse{
        IsNearKeypoint: result,
    }, nil
}

func (h *TourHandler) GetCompletionStatus(ctx context.Context, req *tourpb.GetCompletionStatusRequest) (*tourpb.GetCompletionStatusResponse, error) {
    completionStatus, err := h.ExecutionService.GetCompletionStatus(ctx, req.GetExecutionId())
    if err != nil {
        return nil, status.Errorf(codes.Internal, "failed to get completion status: %v", err)
    }
    
    return &tourpb.GetCompletionStatusResponse{
        CompletedKeypoints: int32(completionStatus["completed_keypoints"].(int)),
        TotalKeypoints:     int32(completionStatus["total_keypoints"].(int)),
        AllCompleted:       completionStatus["all_completed"].(bool),
        Progress:           completionStatus["progress"].(string),
    }, nil
}

func (h *TourHandler) GetTourExecutionByUserAndTour(
	ctx context.Context,
	req *tourpb.GetTourExecutionByUserAndTourRequest,
) (*tourpb.GetTourExecutionByUserAndTourResponse, error) {

	execution, err := h.ExecutionService.GetTourExecutionByTourAndTourist(ctx, req.TourId, req.TouristId)
	if err != nil {
		return nil, status.Errorf(codes.NotFound, "tour execution not found or not completed/abandoned: %v", err)
	}

	startTime := timestamppb.New(execution.StartTime)
	lastActivity := timestamppb.New(execution.LastActivity)
	var endTime *timestamppb.Timestamp
	if execution.EndTime != nil {
		endTime = timestamppb.New(*execution.EndTime)
	}

	pbExecution := &tourpb.TourExecution{
		Id:           execution.ID,
		TourId:       execution.TourID,
		TouristId:    execution.TouristID,
		Status:       execution.Status,
		Lat:          execution.Lat,
		Lng:          execution.Lng,
		StartTime:    startTime,
		EndTime:      endTime,
		LastActivity: lastActivity,
	}

	return &tourpb.GetTourExecutionByUserAndTourResponse{
		Execution: pbExecution,
	}, nil
}

func (h *TourHandler) CheckReviewExists(ctx context.Context, req *tourpb.CheckReviewExistsRequest) (*tourpb.CheckReviewExistsResponse, error) {
    exists, reviewID, err := h.ReviewService.CheckIfReviewExists(ctx, req.GetTourId(), req.GetTouristId())
    if err != nil {
        return nil, status.Errorf(codes.Internal, "failed to check review existence: %v", err)
    }
    
    return &tourpb.CheckReviewExistsResponse{
        Exists:   exists,
        ReviewId: reviewID,
    }, nil
}

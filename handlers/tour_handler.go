package handlers

import (
	"context"

	"time"
	"tour-service/models"
	tourpb "tour-service/proto/tour"
	services "tour-service/service"

	//"tour-service/utils"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/google/uuid" //POSLE OVO OBRISI
)

type TourHandler struct {
	tourpb.UnimplementedTourServiceServer
	Service *services.TourService
	ReviewService *services.ReviewService
}

func (h *TourHandler) CreateTour(ctx context.Context, req *tourpb.CreateTourRequest) (*tourpb.CreateTourResponse, error) {
	//meta := utils.ExtractMetadata(ctx)
	//authorID := meta["x-user-id"]

	tour := &models.Tour{
		Name:        req.Name,
		Description: req.Description,
		Difficulty:  req.Difficulty,
		Tags:        req.Tags,
		AuthorID:    uuid.New().String(),
		TravelTimes: req.TravelTimes,
	}

	id, err := h.Service.CreateTour(ctx, tour)
	if err != nil {
		return nil, err
	}
	t := &tourpb.Tour{Id: id, Name: req.Name, Description: req.Description, Difficulty: req.Difficulty, Tags: req.Tags}
	return &tourpb.CreateTourResponse{Tour: t}, nil
}

func (h *TourHandler) ListToursByAuthor(ctx context.Context, req *tourpb.GetToursByAuthorRequest) (*tourpb.GetToursByAuthorResponse, error) {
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

// ListAllTours handler
func (h *TourHandler) ListTours(ctx context.Context, req *tourpb.GetAllToursRequest) (*tourpb.GetAllToursResponse, error) {
	// req može imati filtere (status, limit, offset). Ovaj primer ignorise filter i vraća sve.
	tours, err := h.Service.GetAllTours(ctx)
	if err != nil {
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

	t, err := h.Service.UpdateTour(ctx, req.GetId(), req.GetName(), req.GetDescription(), req.GetDifficulty(), req.GetTags(), travelTimes, req.GetLengthKm(), req.GetStatus())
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
	}
	if t.TravelTimes != nil {
		pbt.TravelTimes = make(map[string]int32, len(t.TravelTimes))
		for k, v := range t.TravelTimes {
			pbt.TravelTimes[k] = int32(v)
		}
	}
	// if !t.CreatedAt.IsZero() {
	// 	pbt.CreatedAt = t.CreatedAt.Format(time.RFC3339)
	// }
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
    var images []*models.ReviewImage
    for _, img := range req.Images {
        if img != nil {
            images = append(images, &models.ReviewImage{
                Data:        img.Data,        // bytes data
                Filename:    img.Filename,    // string filename
                ContentType: img.ContentType, // string content_type
            })
        }
    }

    review := &models.Review{
        TourID:     req.TourId,
        TouristID:  uuid.New().String(), // Zamijeni sa pravim ID iz auth
        Rating:     int(req.Rating),
        Comment:    req.Comment,
        VisitDate:  req.VisitDate.AsTime(),
        CreatedAt:  time.Now(),
        // Images će biti postavljen u service layer nakon što se slike sačuvaju
    }

    createdReview, err := h.ReviewService.CreateReview(ctx, review, images)
    if err != nil {
        return nil, status.Errorf(codes.Internal, "failed to create review: %v", err)
    }

    pbReview := &tourpb.Review{
        Id:         createdReview.ID,
        TourId:     createdReview.TourID,
        TouristId:  createdReview.TouristID,
        Rating:     int32(createdReview.Rating),
        Comment:    createdReview.Comment,
        VisitDate:  timestamppb.New(createdReview.VisitDate),
        CreatedAt:  timestamppb.New(createdReview.CreatedAt),
        ImageUrls:  createdReview.Images, // Ovo su sada sačuvane putanje slika
    }

    return &tourpb.CreateReviewResponse{Review: pbReview}, nil
}

func (h *TourHandler) GetReviewsByTour(ctx context.Context, req *tourpb.GetReviewsByTourRequest) (*tourpb.GetReviewsByTourResponse, error) {
    if h.ReviewService == nil {
        return nil, status.Errorf(codes.Internal, "review service not initialized")
    }

    // Pozovi service da dobiješ reviews za tour
    reviews, err := h.ReviewService.GetReviewsByTour(ctx, req.TourId)
    if err != nil {
        return nil, status.Errorf(codes.Internal, "failed to get reviews: %v", err)
    }

    // Konvertuj models.Review u tourpb.Review
    var pbReviews []*tourpb.Review
    for _, review := range reviews {
        pbReview := &tourpb.Review{
            Id:         review.ID,
            TourId:     review.TourID,
            TouristId:  review.TouristID,
            Rating:     int32(review.Rating),
            Comment:    review.Comment,
            VisitDate:  timestamppb.New(review.VisitDate),
            CreatedAt:  timestamppb.New(review.CreatedAt),
            ImageUrls:  review.Images, // Koristi Images polje iz modela
        }
        pbReviews = append(pbReviews, pbReview)
    }

    return &tourpb.GetReviewsByTourResponse{Reviews: pbReviews}, nil
}


package handlers

import (
	"context"
	"time"
	"tour-service/models"
	pb "tour-service/proto/tour"
	services "tour-service/service"
	"tour-service/utils"

	"google.golang.org/protobuf/types/known/timestamppb"
)

type TourHandler struct {
	pb.UnimplementedTourServiceServer
	Service *services.TourService
}

func (h *TourHandler) CreateTour(ctx context.Context, req *pb.CreateTourRequest) (*pb.CreateTourResponse, error) {
    meta := utils.ExtractMetadata(ctx)
    authorID := meta["x-user-id"]

	tour := &models.Tour{
		Name:        req.Name,
		Description: req.Description,
		Difficulty:  req.Difficulty,
		Tags:        req.Tags,
		AuthorID:    authorID,
	}

	if err := h.Service.CreateTour(ctx, tour); err != nil {
		return nil, err
	}

	return &pb.CreateTourResponse{
		Tour: &pb.Tour{
			Id:          tour.ID,
			Name:        tour.Name,
			Description: tour.Description,
			Difficulty:  tour.Difficulty,
			Tags:        tour.Tags,
			Price:       tour.Price,
			Status:      tour.Status,
			AuthorId:    tour.AuthorID,
			CreatedAt:   timestamppb.New(time.Now()),
		},
	}, nil
}

func (h *TourHandler) GetToursByAuthor(ctx context.Context, req *pb.GetToursByAuthorRequest) (*pb.GetToursByAuthorResponse, error) {
    tours, err := h.Service.GetToursByAuthor(ctx, req.AuthorId)
    if err != nil {
        return nil, err
    }

    var pbTours []*pb.Tour
    for _, t := range tours {
        pbTours = append(pbTours, &pb.Tour{
            Id: t.ID,
            Name: t.Name,
            Description: t.Description,
            Difficulty: t.Difficulty,
            Tags: t.Tags,
            Price: t.Price,
            Status: t.Status,
            AuthorId: t.AuthorID,
            CreatedAt: timestamppb.New(t.CreatedAt),
        })
    }

    return &pb.GetToursByAuthorResponse{
        Tours: pbTours,
    }, nil
}

func (h *TourHandler) GetTourById(ctx context.Context, req *pb.GetTourByIdRequest) (*pb.GetTourByIdResponse, error) {
    t, err := h.Service.GetTourById(ctx, req.Id)
    if err != nil {
        return nil, err
    }
    return &pb.GetTourByIdResponse{
        Tour: &pb.Tour{
            Id:          t.ID,
            Name:        t.Name,
            Description: t.Description,
            Difficulty:  t.Difficulty,
            Tags:        t.Tags,
            Price:       t.Price,
            Status:      t.Status,
            AuthorId:    t.AuthorID,
            CreatedAt:   timestamppb.New(t.CreatedAt),
        },
    }, nil
}

func (h *TourHandler) GetAllTours(ctx context.Context, req *pb.GetAllToursRequest) (*pb.GetAllToursResponse, error) {
	tours, err := h.Service.GetAllTours(ctx)
	if err != nil {
		return nil, err
	}

	var pbTours []*pb.Tour
	for _, t := range tours {
		pbTours = append(pbTours, &pb.Tour{
			Id:          t.ID,
			Name:        t.Name,
			Description: t.Description,
			Difficulty:  t.Difficulty,
			Tags:        t.Tags,
			Price:       t.Price,
			Status:      t.Status,
			AuthorId:    t.AuthorID,
			CreatedAt:   timestamppb.New(t.CreatedAt),
		})
	}

	return &pb.GetAllToursResponse{Tours: pbTours}, nil
}



package handlers

import (
	"context"
	"tour-service/models"
	pb "tour-service/proto/tour"
	services "tour-service/service"
)

type TourHandler struct {
	pb.UnimplementedTourServiceServer
	Service *services.TourService
}

func (h *TourHandler) CreateTour(ctx context.Context, req *pb.CreateTourRequest) (*pb.CreateTourResponse, error) {
	tour := &models.Tour{
		Name:        req.Name,
		Description: req.Description,
		Difficulty:  req.Difficulty,
		Tags:        req.Tags,
		AuthorID:    req.AuthorId,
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
			CreatedAt:   tour.CreatedAt.String(),
		},
	}, nil
}

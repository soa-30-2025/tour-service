package main

import (
	"context"
	"fmt"
	"log"
	"net"

	"tour-service/handlers"
	pb "tour-service/proto/tour"
	"tour-service/repository"
	services "tour-service/service"

	"os"

	"github.com/jackc/pgx/v5/pgxpool"
	"google.golang.org/grpc"
)

func main() {
	dbUrl := os.Getenv("DATABASE_URL")
	if dbUrl == "" {
		dbUrl = "postgres://postgres:password@postgres:5432/tourdb?sslmode=disable"
	}

	pool, err := pgxpool.New(context.Background(), dbUrl)
	if err != nil {
		log.Fatalf("❌ Neuspešno povezivanje sa bazom: %v", err)
	}
	defer pool.Close()

	repo := &repository.TourRepository{DB: pool}
	service := &services.TourService{Repo: repo}
	handler := &handlers.TourHandler{Service: service}

	lis, err := net.Listen("tcp", ":50054")
	if err != nil {
		log.Fatalf("Failed to listen: %v", err)
	}

	grpcServer := grpc.NewServer()
	pb.RegisterTourServiceServer(grpcServer, handler)

	fmt.Println("Tour service running on port 50054")
	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("Failed to serve: %v", err)
	}
}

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
	"tour-service/storage"

	"os"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
	"google.golang.org/grpc"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Fatalln("Error while loading .env file")
	}

	dbUrl := os.Getenv("DATABASE_URL")

	pool, err := pgxpool.New(context.Background(), dbUrl)
	if err != nil {
		log.Fatalf("Neuspešno povezivanje sa bazom: %v", err)
	}
	defer pool.Close()

	repo := &repository.TourRepository{DB: pool}



	store := &storage.DiskStore{BaseDir: "./uploads"}
	service := services.NewTourService(repo, store)
	
	diskStore := storage.NewDiskStore("./uploads")

	reviewRepo := &repository.ReviewRepository{DB: pool}
	    reviewService := &services.ReviewService{
        Repo:  reviewRepo,
        Store: diskStore, 
    }

	handler := &handlers.TourHandler{
		Service:       service,
		ReviewService: reviewService, 
	}

	port := os.Getenv("PORT")
	lis, err := net.Listen("tcp", ":"+port)
	if err != nil {
		log.Fatalf("Failed to listen: %v", err)
	}

	grpcServer := grpc.NewServer()
	pb.RegisterTourServiceServer(grpcServer, handler)

	fmt.Println("Tour service running on port" + port)
	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("Failed to serve: %v", err)
	}
}

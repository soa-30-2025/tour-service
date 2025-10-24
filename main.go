package main

import (
	"context"
	"fmt"
	"log"
	"net"

	"tour-service/handlers"
	pb "tour-service/proto/tour"
	"tour-service/repository"
	"tour-service/saga"
	services "tour-service/service"
	"tour-service/storage"

	"os"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
	"github.com/nats-io/nats.go"
	"google.golang.org/grpc"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Fatalln("Error while loading .env file")
	}

	natsURL := os.Getenv("NATS_URL")
	dbUrl := os.Getenv("DATABASE_URL")

	pool, err := pgxpool.New(context.Background(), dbUrl)
	if err != nil {
		log.Fatalf("Neuspešno povezivanje sa bazom: %v", err)
	}
	defer pool.Close()

	repo := &repository.TourRepository{DB: pool}
	storage := &storage.DiskStore{BaseDir: "./uploads"}
	nc, _ := nats.Connect(natsURL)
	pub := saga.NewPublisher(nc)
	sub := saga.NewSubscriber(nc)
	service := services.NewTourService(repo, storage, pub, sub)
	handler := &handlers.TourHandler{Service: service}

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

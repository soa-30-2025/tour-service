package main

import (
	"context"
	"fmt"
	"log"
	"net"

	"tour-service/handlers"
	stakeholderpb "tour-service/proto/stakeholder"
	pb "tour-service/proto/tour"
	"tour-service/repository"
	"tour-service/saga"
	services "tour-service/service"
	"tour-service/storage"
	"tour-service/utils"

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

	shutdown := utils.InitTracer()
	defer shutdown(context.Background())
  
	positionClient, positionConn, err := setupPositionClient()
	if err != nil {
		log.Fatalf("failed to connect to position service: %v", err)
	}
	defer positionConn.Close()

	repo := &repository.TourRepository{DB: pool}

	store := &storage.DiskStore{BaseDir: "./uploads"}
	nc, _ := nats.Connect(natsURL)
	pub := saga.NewPublisher(nc)
	sub := saga.NewSubscriber(nc)
	service := services.NewTourService(repo, store, pub, sub)
	diskStore := storage.NewDiskStore("./uploads")

	reviewRepo := &repository.ReviewRepository{DB: pool}
	reviewService := &services.ReviewService{
		Repo:  reviewRepo,
		Store: diskStore,
	}

	executionRepo := &repository.TourExecutionRepo{DB: pool}
	executionService := services.NewTourExecutionService(executionRepo, repo, positionClient)

	handler := &handlers.TourHandler{
		Service:       service,
		ReviewService: reviewService, 
		ExecutionService: executionService,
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

func setupPositionClient() (stakeholderpb.StakeholderClient, *grpc.ClientConn, error) {
	address := os.Getenv("POSITION_SERVICE_URL")
	if address == "" {
		address = "localhost:50051" // default value
	}
	
	conn, err := grpc.Dial(address, grpc.WithInsecure())
	if err != nil {
		return nil, nil, err
	}
	client := stakeholderpb.NewStakeholderClient(conn)
	return client, conn, nil
}

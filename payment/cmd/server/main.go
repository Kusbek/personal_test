package main

import (
	"context"
	"fmt"
	"log"
	"net"
	"payment/config"
	"payment/db"
	"payment/internal/repository"
	"payment/internal/service"
	pb "payment/pb/payment"

	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

func main() {
	cfg := config.Config()

	ctx := context.Background()

	database, err := db.Init(ctx, cfg)
	if err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}

	addr := fmt.Sprintf(":%d", cfg.App.Port)
	lis, err := net.Listen("tcp", addr)
	if err != nil {
		log.Fatalf("failed to listen on %s: %v", addr, err)
	}

	repo := repository.NewPaymentRepository(database)

	grpcServer := grpc.NewServer()
	pb.RegisterPaymentServiceServer(grpcServer, service.NewPaymentService(repo))
	reflection.Register(grpcServer)

	log.Printf("gRPC server listening on %s", addr)
	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}

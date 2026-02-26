package main

import (
	"fmt"
	"log"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"

	"orders/config"
	"orders/internal/app/repository"
	service "orders/internal/app/service"
	"orders/internal/app/workflow"
	inventoryclient "orders/internal/clients/inventory"
	paymentclient "orders/internal/clients/payment"
	pb "orders/pb/orders"

	temporal "go.temporal.io/sdk/client"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/plugin/dbresolver"
)

func main() {
	cfg := config.Config()

	database, err := dbConncect(cfg)
	if err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}

	payment, paymentConn, err := paymentclient.New(cfg.Clients.Payment.Address)
	if err != nil {
		log.Fatalf("failed to connect to payment service: %v", err)
	}
	defer paymentConn.Close()

	inventory, inventoryConn, err := inventoryclient.New(cfg.Clients.Inventory.Address)
	if err != nil {
		log.Fatalf("failed to connect to inventory service: %v", err)
	}
	defer inventoryConn.Close()

	temporalClient, err := temporal.Dial(temporal.Options{
		HostPort:  cfg.Temporal.Host,
		Namespace: cfg.Temporal.Namespace,
	})
	if err != nil {
		log.Fatal(fmt.Errorf("unable to connect to temporal: %w", err))
	}
	defer temporalClient.Close()

	orderRepo := repository.NewOrderRepository(database)
	orderWorkFlow := workflow.NewOrderWorkflow(temporalClient, payment, inventory, orderRepo)
	orderService := service.NewOrderService(temporalClient, orderWorkFlow, orderRepo)

	if err := orderWorkFlow.Start(); err != nil {
		log.Fatalf("failed to start temporal worker: %v", err)
	}

	grpcServer := grpc.NewServer()
	pb.RegisterOrderServiceServer(grpcServer, orderService)
	reflection.Register(grpcServer)

	addr := fmt.Sprintf(":%d", cfg.App.Port)
	lis, err := net.Listen("tcp", addr)
	if err != nil {
		log.Fatalf("failed to listen on %s: %v", addr, err)
	}

	grpcErrCh := make(chan error, 1)
	go func() {
		log.Printf("gRPC server listening on %s", addr)
		if err := grpcServer.Serve(lis); err != nil {
			grpcErrCh <- err
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	select {
	case sig := <-quit:
		log.Printf("received signal %s, initiating graceful shutdown...", sig)
	case err := <-grpcErrCh:
		log.Printf("gRPC server error: %v", err)
	}

	log.Println("stopping gRPC server...")
	grpcServer.GracefulStop()

	log.Println("stopping temporal worker...")
	orderWorkFlow.Stop()

	log.Println("shutdown complete")
}

func dbConncect(cfg *config.AppConfig) (*gorm.DB, error) {
	db, err := gorm.Open(postgres.Open(cfg.Database.Postgres.WriteDSN), &gorm.Config{
		TranslateError: true,
	})
	if err != nil {
		return nil, err
	}

	db.Use(dbresolver.Register(dbresolver.Config{
		Replicas: []gorm.Dialector{postgres.Open(cfg.Database.Postgres.WriteDSN)},
	}))

	sqlDB, err := db.DB()
	if err != nil {
		return nil, err
	}

	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetMaxOpenConns(100)
	sqlDB.SetConnMaxLifetime(time.Hour)

	return db, nil
}

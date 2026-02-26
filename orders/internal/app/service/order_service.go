package service

import (
	"context"
	"errors"

	"orders/internal/app/dto"
	"orders/internal/app/repository"
	"orders/internal/app/workflow"
	"orders/model"
	pb "orders/pb/orders"

	temporal "go.temporal.io/sdk/client"
	temporalerr "go.temporal.io/sdk/temporal"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type OrderService struct {
	pb.UnimplementedOrderServiceServer
	temporalClient temporal.Client
	orderWorkflow  workflow.OrderWorkflow
	orderRepo      repository.OrderRepository
}

func NewOrderService(temporalClient temporal.Client, orderWorkflow workflow.OrderWorkflow, orderRepo repository.OrderRepository) *OrderService {
	return &OrderService{temporalClient: temporalClient, orderWorkflow: orderWorkflow, orderRepo: orderRepo}
}

func (s *OrderService) CreateOrder(ctx context.Context, req *pb.CreateOrderRequest) (*pb.CreateOrderResponse, error) {
	if req.CustomerId == "" {
		return nil, status.Error(codes.InvalidArgument, "customer_id is required")
	}
	if len(req.Items) == 0 {
		return nil, status.Error(codes.InvalidArgument, "items must not be empty")
	}

	opts := temporal.StartWorkflowOptions{
		TaskQueue: workflow.CreateOrderTaskQueue,
	}

	order := dto.OrderFromCreateRequest(req)

	we, err := s.temporalClient.ExecuteWorkflow(ctx, opts, s.orderWorkflow.CreateOrderWorkflow, order)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to start workflow: %s", err)
	}

	var result *model.Order
	if err = we.Get(ctx, &result); err != nil {
		var appErr *temporalerr.ApplicationError
		if errors.As(err, &appErr) {
			return nil, status.Errorf(codes.Internal, "workflow failed: %s", appErr.Message())
		}
		return nil, status.Errorf(codes.Internal, "failed to get workflow result: %s", err)
	}

	return dto.CreateOrderResponseFromModel(result), nil
}

func (s *OrderService) GetOrder(ctx context.Context, req *pb.GetOrderRequest) (*pb.GetOrderResponse, error) {
	if req.OrderId == 0 {
		return nil, status.Error(codes.InvalidArgument, "order_id is required")
	}

	order, err := s.orderRepo.GetByID(ctx, req.OrderId)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, status.Errorf(codes.NotFound, "order %d not found", req.OrderId)
		}
		return nil, status.Errorf(codes.Internal, "failed to get order: %v", err)
	}

	return dto.GetOrderResponseFromModel(order), nil
}

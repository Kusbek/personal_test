package service

import (
	"context"
	"errors"
	"inventory/internal/domain"
	"inventory/internal/repository"
	pb "inventory/pb/inventory"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type InventoryService struct {
	pb.UnimplementedInventoryServiceServer
	repo repository.InventoryRepository
}

func NewInventoryService(repo repository.InventoryRepository) *InventoryService {
	return &InventoryService{repo: repo}
}

func (s *InventoryService) ReserveStock(ctx context.Context, req *pb.ReserveStockRequest) (*pb.ReserveStockResponse, error) {
	if len(req.Items) == 0 {
		return nil, status.Error(codes.InvalidArgument, "items are required")
	}

	items := toDomainReservations(req.Items)

	if err := s.repo.Reserve(ctx, req.OrderId, items); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, status.Error(codes.NotFound, "item not found")
		}
		if errors.Is(err, repository.ErrInsufficientStock) {
			return nil, status.Error(codes.FailedPrecondition, "insufficient_stock")
		}
		return nil, status.Errorf(codes.Internal, "failed to reserve stock: %v", err)
	}

	return &pb.ReserveStockResponse{
		OrderId: req.OrderId,
		Status:  pb.InventoryStatus_INVENTORY_STATUS_RESERVED,
		Message: "stock reserved successfully",
	}, nil
}

func (s *InventoryService) ReleaseStock(ctx context.Context, req *pb.ReleaseStockRequest) (*pb.ReleaseStockResponse, error) {
	if len(req.Items) == 0 {
		return nil, status.Error(codes.InvalidArgument, "items are required")
	}

	items := toDomainReservations(req.Items)

	if err := s.repo.Release(ctx, req.OrderId, items); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, status.Error(codes.NotFound, "item not found")
		}
		return nil, status.Errorf(codes.Internal, "failed to release stock: %v", err)
	}

	return &pb.ReleaseStockResponse{
		OrderId: req.OrderId,
		Status:  pb.InventoryStatus_INVENTORY_STATUS_AVAILABLE,
		Message: "stock released successfully",
	}, nil
}

func (s *InventoryService) GetStock(ctx context.Context, req *pb.GetStockRequest) (*pb.GetStockResponse, error) {
	item, err := s.repo.GetByItemID(ctx, req.ItemId)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, status.Errorf(codes.NotFound, "item %d not found", req.ItemId)
		}
		return nil, status.Errorf(codes.Internal, "failed to get stock: %v", err)
	}

	return &pb.GetStockResponse{
		ItemId:   item.ItemID,
		Quantity: int32(item.Quantity),
		Reserved: int32(item.Reserved),
		Status:   toProtoStatus(item.Status),
	}, nil
}

func toDomainReservations(items []*pb.StockItemRequest) []domain.StockReservation {
	result := make([]domain.StockReservation, len(items))
	for i, item := range items {
		result[i] = domain.StockReservation{
			ItemID:   item.ItemId,
			Quantity: item.Quantity,
		}
	}
	return result
}

func toProtoStatus(s domain.InventoryStatus) pb.InventoryStatus {
	switch s {
	case domain.InventoryStatusReserved:
		return pb.InventoryStatus_INVENTORY_STATUS_RESERVED
	case domain.InventoryStatusOutOfStock:
		return pb.InventoryStatus_INVENTORY_STATUS_OUT_OF_STOCK
	default:
		return pb.InventoryStatus_INVENTORY_STATUS_AVAILABLE
	}
}

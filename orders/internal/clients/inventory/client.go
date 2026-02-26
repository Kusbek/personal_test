package inventory

import (
	"context"
	"fmt"

	"orders/model"
	inventorypb "orders/pb/inventory"

	"go.temporal.io/sdk/temporal"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
)

type Client interface {
	ReserveStock(ctx context.Context, orderID int64, items []model.OrderItem) error
	ReleaseStock(ctx context.Context, orderID int64, items []model.OrderItem) error
	GetStock(ctx context.Context, itemID int64) (*model.StockInfo, error)
}

type grpcClient struct {
	svc inventorypb.InventoryServiceClient
}

func New(addr string) (Client, *grpc.ClientConn, error) {
	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, nil, fmt.Errorf("connect to inventory service: %w", err)
	}
	return &grpcClient{svc: inventorypb.NewInventoryServiceClient(conn)}, conn, nil
}

func (c *grpcClient) ReserveStock(ctx context.Context, orderID int64, items []model.OrderItem) error {
	stockItems := make([]*inventorypb.StockItemRequest, len(items))
	for i, item := range items {
		stockItems[i] = &inventorypb.StockItemRequest{
			ItemId:   int64(item.CatalogItemID),
			Quantity: item.Quantity,
		}
	}
	_, err := c.svc.ReserveStock(ctx, &inventorypb.ReserveStockRequest{
		OrderId: orderID,
		Items:   stockItems,
	})
	if err != nil {
		if status.Code(err) == codes.FailedPrecondition {
			return temporal.NewApplicationError("out of stock", "ErrOutOfStock")
		}
		return fmt.Errorf("reserve stock rpc: %w", err)
	}

	return nil
}

func (c *grpcClient) ReleaseStock(ctx context.Context, orderID int64, items []model.OrderItem) error {
	stockItems := make([]*inventorypb.StockItemRequest, len(items))
	for i, item := range items {
		stockItems[i] = &inventorypb.StockItemRequest{
			ItemId:   int64(item.CatalogItemID),
			Quantity: item.Quantity,
		}
	}
	_, err := c.svc.ReleaseStock(ctx, &inventorypb.ReleaseStockRequest{
		OrderId: orderID,
		Items:   stockItems,
	})
	if err != nil {
		return fmt.Errorf("release stock rpc: %w", err)
	}
	return nil
}

func (c *grpcClient) GetStock(ctx context.Context, itemID int64) (*model.StockInfo, error) {
	resp, err := c.svc.GetStock(ctx, &inventorypb.GetStockRequest{ItemId: itemID})
	if err != nil {
		return nil, fmt.Errorf("get stock rpc: %w", err)
	}

	statusMap := map[inventorypb.InventoryStatus]model.StockStatus{
		inventorypb.InventoryStatus_INVENTORY_STATUS_AVAILABLE:    model.StockStatusAvailable,
		inventorypb.InventoryStatus_INVENTORY_STATUS_RESERVED:     model.StockStatusReserved,
		inventorypb.InventoryStatus_INVENTORY_STATUS_OUT_OF_STOCK: model.StockStatusOutOfStock,
	}

	return &model.StockInfo{
		ItemID:   resp.ItemId,
		Quantity: resp.Quantity,
		Reserved: resp.Reserved,
		Status:   statusMap[resp.Status],
	}, nil
}

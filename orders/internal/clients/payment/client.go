package payment

import (
	"context"
	"fmt"

	paymentpb "orders/pb/payment"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type Client interface {
	ProcessPayment(ctx context.Context, orderID int64, customerID string, amount float64, currency string) (int64, error)
	RefundPayment(ctx context.Context, orderID int64, paymentID int64, amount float64, currency string) error
}

type grpcClient struct {
	svc paymentpb.PaymentServiceClient
}

func New(addr string) (Client, *grpc.ClientConn, error) {
	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, nil, fmt.Errorf("connect to payment service: %w", err)
	}
	return &grpcClient{svc: paymentpb.NewPaymentServiceClient(conn)}, conn, nil
}

func (c *grpcClient) ProcessPayment(ctx context.Context, orderID int64, customerID string, amount float64, currency string) (int64, error) {
	resp, err := c.svc.ProcessPayment(ctx, &paymentpb.ProcessPaymentRequest{
		OrderId:    orderID,
		CustomerId: customerID,
		Amount: &paymentpb.Money{
			Amount:   amount,
			Currency: currency,
		},
	})
	if err != nil {
		return 0, fmt.Errorf("process payment rpc: %w", err)
	}
	if resp.Status == paymentpb.PaymentStatus_PAYMENT_STATUS_FAILED {
		return 0, fmt.Errorf("payment failed: %s", resp.Message)
	}
	return resp.PaymentId, nil
}

func (c *grpcClient) RefundPayment(ctx context.Context, orderID int64, paymentID int64, amount float64, currency string) error {
	resp, err := c.svc.RefundPayment(ctx, &paymentpb.RefundPaymentRequest{
		OrderId:   orderID,
		PaymentId: paymentID,
		Amount: &paymentpb.Money{
			Amount:   amount,
			Currency: currency,
		},
	})
	if err != nil {
		return fmt.Errorf("refund payment rpc: %w", err)
	}
	if resp.Status == paymentpb.PaymentStatus_PAYMENT_STATUS_FAILED {
		return fmt.Errorf("refund failed: %s", resp.Message)
	}
	return nil
}

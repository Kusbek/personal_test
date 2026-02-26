package service

import (
	"context"
	"payment/internal/domain"
	"payment/internal/repository"
	pb "payment/pb/payment"
	"strings"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type PaymentService struct {
	pb.UnimplementedPaymentServiceServer
	repo repository.PaymentRepository
}

func NewPaymentService(repo repository.PaymentRepository) *PaymentService {
	return &PaymentService{repo: repo}
}

func (s *PaymentService) ProcessPayment(ctx context.Context, req *pb.ProcessPaymentRequest) (*pb.ProcessPaymentResponse, error) {
	if req.Amount == nil {
		return nil, status.Error(codes.InvalidArgument, "amount is required")
	}

	payment := &domain.Payment{
		OrderID:    req.OrderId,
		CustomerID: req.CustomerId,
		Amount:     req.Amount.Amount,
		Currency:   req.Amount.Currency,
		Status:     domain.PaymentStatusSucceeded,
	}

	txRecord := &domain.PaymentTransaction{
		Type:     domain.TransactionTypeCharge,
		Amount:   payment.Amount,
		Currency: payment.Currency,
		Status:   payment.Status,
	}

	payment, err := s.repo.CreateWithTransaction(ctx, payment, txRecord)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to process payment: %v", err)
	}

	return &pb.ProcessPaymentResponse{
		PaymentId:    payment.ID,
		OrderId:      payment.OrderID,
		Status:       toProtoPaymentStatus(payment.Status),
		Message:      "payment processed successfully",
		Transactions: toProtoTransactions(payment.Transactions),
	}, nil
}

func (s *PaymentService) RefundPayment(ctx context.Context, req *pb.RefundPaymentRequest) (*pb.RefundPaymentResponse, error) {
	if req.Amount == nil {
		return nil, status.Error(codes.InvalidArgument, "amount is required")
	}

	payment, err := s.repo.GetByID(ctx, req.PaymentId)
	if err != nil {
		return nil, status.Errorf(codes.NotFound, "payment %d not found: %v", req.PaymentId, err)
	}

	txRecord := &domain.PaymentTransaction{
		PaymentID: payment.ID,
		Type:      domain.TransactionTypeRefund,
		Amount:    req.Amount.Amount,
		Currency:  req.Amount.Currency,
		Status:    domain.PaymentStatusRefunded,
	}

	updated, err := s.repo.RefundWithTransaction(ctx, payment.ID, domain.PaymentStatusRefunded, txRecord)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to refund payment: %v", err)
	}

	return &pb.RefundPaymentResponse{
		PaymentId:    updated.ID,
		OrderId:      updated.OrderID,
		Status:       toProtoPaymentStatus(updated.Status),
		Message:      "payment refunded successfully",
		Transactions: toProtoTransactions(updated.Transactions),
	}, nil
}

func (s *PaymentService) GetPayment(ctx context.Context, req *pb.GetPaymentRequest) (*pb.GetPaymentResponse, error) {
	payment, err := s.repo.GetByID(ctx, req.PaymentId)
	if err != nil {
		return nil, status.Errorf(codes.NotFound, "payment %d not found: %v", req.PaymentId, err)
	}

	return toProtoPayment(payment), nil
}

func toProtoPaymentStatus(s domain.PaymentStatus) pb.PaymentStatus {
	return pb.PaymentStatus(pb.PaymentStatus_value["PAYMENT_STATUS_"+strings.ToUpper(string(s))])
}

func toProtoPayment(p *domain.Payment) *pb.GetPaymentResponse {
	return &pb.GetPaymentResponse{
		PaymentId:  p.ID,
		OrderId:    p.OrderID,
		CustomerId: p.CustomerID,
		Amount: &pb.Money{
			Amount:   p.Amount,
			Currency: p.Currency,
		},
		Status:       toProtoPaymentStatus(p.Status),
		Transactions: toProtoTransactions(p.Transactions),
	}
}

func toProtoTransactions(txs []domain.PaymentTransaction) []*pb.Transaction {
	result := make([]*pb.Transaction, len(txs))
	for i, tx := range txs {
		result[i] = &pb.Transaction{
			Id:        tx.ID,
			PaymentId: tx.PaymentID,
			Type:      string(tx.Type),
			Amount: &pb.Money{
				Amount:   tx.Amount,
				Currency: tx.Currency,
			},
			Status:    toProtoPaymentStatus(tx.Status),
			CreatedAt: tx.CreatedAt.Unix(),
		}
	}
	return result
}

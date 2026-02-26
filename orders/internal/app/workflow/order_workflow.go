package workflow

import (
	"fmt"
	"orders/internal/app/repository"
	inventoryclient "orders/internal/clients/inventory"
	paymentclient "orders/internal/clients/payment"
	"orders/model"
	"time"

	temporalClient "go.temporal.io/sdk/client"
	"go.temporal.io/sdk/temporal"
	temporalWorker "go.temporal.io/sdk/worker"
	"go.temporal.io/sdk/workflow"
)

const (
	CreateOrderTaskQueue = "create_order_queue"
)

type OrderWorkflow interface {
	CreateOrderWorkflow(ctx workflow.Context, order *model.Order) (*model.Order, error)
}

type orderWorkflow struct {
	orderRepo       repository.OrderRepository
	paymentClient   paymentclient.Client
	inventoryClient inventoryclient.Client
	worker          temporalWorker.Worker
}

func NewOrderWorkflow(temporalClient temporalClient.Client, paymentClient paymentclient.Client, inventoryClient inventoryclient.Client, orderRepo repository.OrderRepository) *orderWorkflow {
	owf := &orderWorkflow{
		paymentClient:   paymentClient,
		inventoryClient: inventoryClient,
		orderRepo:       orderRepo,
	}

	worker := temporalWorker.New(temporalClient, CreateOrderTaskQueue, temporalWorker.Options{})
	worker.RegisterWorkflow(owf.CreateOrderWorkflow)
	worker.RegisterActivity(owf.orderRepo.Create)
	worker.RegisterActivity(owf.inventoryClient.GetStock)
	worker.RegisterActivity(owf.inventoryClient.ReserveStock)
	worker.RegisterActivity(owf.inventoryClient.ReleaseStock)
	worker.RegisterActivity(owf.paymentClient.ProcessPayment)
	worker.RegisterActivity(owf.paymentClient.RefundPayment)
	worker.RegisterActivity(owf.orderRepo.UpdateStatus)

	owf.worker = worker

	return owf
}

func (owf *orderWorkflow) Start() error {
	return owf.worker.Start()
}

func (owf *orderWorkflow) Stop() {
	owf.worker.Stop()
}

func (owf *orderWorkflow) CreateOrderWorkflow(ctx workflow.Context, order *model.Order) (*model.Order, error) {
	retryPolicy := &temporal.RetryPolicy{
		MaximumAttempts:        3,
		NonRetryableErrorTypes: []string{"ErrOutOfStock"},
	}

	options := workflow.ActivityOptions{
		StartToCloseTimeout: 100 * time.Second,
		RetryPolicy:         retryPolicy,
	}

	ctx = workflow.WithActivityOptions(ctx, options)

	err := workflow.ExecuteActivity(ctx, owf.orderRepo.Create, order).Get(ctx, order)
	if err != nil {
		return nil, fmt.Errorf("failed to create order: %w", err)
	}

	err = workflow.ExecuteActivity(ctx, owf.inventoryClient.ReserveStock, int64(order.ID), order.Items).Get(ctx, nil)
	if err != nil {
		_ = workflow.ExecuteActivity(ctx, owf.orderRepo.UpdateStatus, order.ID, model.OrderStatusFailed).Get(ctx, order)
		return nil, fmt.Errorf("failed to reserve stock")
	}

	var paymentID int64
	err = workflow.ExecuteActivity(
		ctx,
		owf.paymentClient.ProcessPayment,
		int64(order.ID), order.UserID, order.Total.AmountAsFloat(), order.Total.Currency).
		Get(ctx, &paymentID)
	if err != nil {
		_ = workflow.ExecuteActivity(ctx, owf.inventoryClient.ReleaseStock, int64(order.ID), order.Items).Get(ctx, nil)
		_ = workflow.ExecuteActivity(ctx, owf.orderRepo.UpdateStatus, order.ID, model.OrderStatusFailed).Get(ctx, order)
		return nil, fmt.Errorf("failed to process payment")
	}

	err = workflow.ExecuteActivity(ctx, owf.orderRepo.UpdateStatus, order.ID, model.OrderStatusConfirmed).Get(ctx, order)
	if err != nil {
		_ = workflow.ExecuteActivity(ctx, owf.paymentClient.RefundPayment, int64(order.ID), paymentID, order.Total.AmountAsFloat(), order.Total.Currency).Get(ctx, nil)
		_ = workflow.ExecuteActivity(ctx, owf.inventoryClient.ReleaseStock, int64(order.ID), order.Items).Get(ctx, nil)
		_ = workflow.ExecuteActivity(ctx, owf.orderRepo.UpdateStatus, order.ID, model.OrderStatusFailed).Get(ctx, order)
		return nil, fmt.Errorf("failed to confirm order: %w", err)
	}

	return order, nil
}

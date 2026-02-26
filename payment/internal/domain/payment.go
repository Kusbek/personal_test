package domain

import "time"

type PaymentStatus string

const (
	PaymentStatusSucceeded PaymentStatus = "succeeded"
	PaymentStatusFailed    PaymentStatus = "failed"
	PaymentStatusRefunded  PaymentStatus = "refunded"
)

type TransactionType string

const (
	TransactionTypeCharge TransactionType = "charge"
	TransactionTypeRefund TransactionType = "refund"
)

type Payment struct {
	ID           int64
	OrderID      int64
	CustomerID   string
	Amount       float64
	Currency     string
	Status       PaymentStatus
	Transactions []PaymentTransaction
	CreatedAt    time.Time
	UpdatedAt    time.Time
	DeletedAt    *time.Time
}

func (Payment) TableName() string { return "payments" }

type PaymentTransaction struct {
	ID        int64
	PaymentID int64
	Type      TransactionType
	Amount    float64
	Currency  string
	Status    PaymentStatus
	CreatedAt time.Time
}

func (PaymentTransaction) TableName() string { return "payment_transactions" }

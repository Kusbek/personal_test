package model

import (
	"errors"
	"time"
)

var ErrOutOfStock = errors.New("out of stock")

type OrderStatus string

const (
	OrderStatusPending      OrderStatus = "PENDING"
	OrderStatusConfirmed    OrderStatus = "CONFIRMED"
	OrderStatusFailed       OrderStatus = "FAILED"
	OrderStatusCompensating OrderStatus = "COMPENSATING"
)

type Money struct {
	Amount   int
	Currency string
}

func (m Money) AmountAsFloat() float64 {
	return float64(m.Amount) / 100
}

type Order struct {
	ID        int
	UserID    string
	Status    OrderStatus
	Total     Money `gorm:"embedded;embeddedPrefix:total_"`
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt *time.Time
	Items     []OrderItem
}

func (Order) TableName() string { return "orders" }

type OrderItem struct {
	ID            int
	OrderID       int
	CatalogItemID int
	Quantity      int32
	Price         Money `gorm:"embedded;embeddedPrefix:price_"`
	CreatedAt     time.Time
	UpdatedAt     time.Time
	DeletedAt     *time.Time
}

func (OrderItem) TableName() string { return "order_items" }

type StockStatus string

const (
	StockStatusAvailable  StockStatus = "available"
	StockStatusReserved   StockStatus = "reserved"
	StockStatusOutOfStock StockStatus = "out_of_stock"
)

type StockInfo struct {
	ItemID   int64
	Quantity int32
	Reserved int32
	Status   StockStatus
}

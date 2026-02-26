package domain

import "time"

type InventoryStatus string

const (
	InventoryStatusAvailable  InventoryStatus = "available"
	InventoryStatusReserved   InventoryStatus = "reserved"
	InventoryStatusOutOfStock InventoryStatus = "out_of_stock"
)

type InventoryItem struct {
	ID        int64
	ItemID    int64
	Quantity  int
	Reserved  int
	Status    InventoryStatus
	CreatedAt time.Time
	UpdatedAt time.Time
}

func (InventoryItem) TableName() string { return "inventory_items" }

type StockReservation struct {
	ID        int64
	OrderID   int64
	ItemID    int64
	Quantity  int32
	CreatedAt time.Time
}

func (StockReservation) TableName() string { return "stock_reservations" }

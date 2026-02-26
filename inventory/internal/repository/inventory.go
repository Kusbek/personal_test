package repository

import (
	"context"
	"errors"
	"inventory/internal/domain"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var (
	ErrNotFound         = errors.New("record not found")
	ErrInsufficientStock = errors.New("insufficient stock")
)

type InventoryRepository interface {
	GetByItemID(ctx context.Context, itemID int64) (*domain.InventoryItem, error)
	Reserve(ctx context.Context, orderID int64, items []domain.StockReservation) error
	Release(ctx context.Context, orderID int64, items []domain.StockReservation) error
}

type inventoryRepository struct {
	db *gorm.DB
}

func NewInventoryRepository(db *gorm.DB) InventoryRepository {
	return &inventoryRepository{db: db}
}

func (r *inventoryRepository) GetByItemID(ctx context.Context, itemID int64) (*domain.InventoryItem, error) {
	var item domain.InventoryItem
	if err := r.db.WithContext(ctx).Where("item_id = ?", itemID).First(&item).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &item, nil
}

func (r *inventoryRepository) Reserve(ctx context.Context, orderID int64, items []domain.StockReservation) error {
	return r.db.WithContext(ctx).Transaction(func(db *gorm.DB) error {
		for _, item := range items {
			var inv domain.InventoryItem
			if err := db.Clauses(clause.Locking{Strength: "UPDATE"}).
				Where("item_id = ?", item.ItemID).
				First(&inv).Error; err != nil {
				if errors.Is(err, gorm.ErrRecordNotFound) {
					return ErrNotFound
				}
				return err
			}

			reservation := domain.StockReservation{
				OrderID:  orderID,
				ItemID:   item.ItemID,
				Quantity: item.Quantity,
			}
			result := db.Clauses(clause.OnConflict{DoNothing: true}).Create(&reservation)
			if result.Error != nil {
				return result.Error
			}
			if result.RowsAffected == 0 {
				// Conflict: reservation already exists for this order+item — idempotent, skip.
				continue
			}

			if inv.Quantity-inv.Reserved < int(item.Quantity) {
				return ErrInsufficientStock
			}

			newReserved := inv.Reserved + int(item.Quantity)
			status := computeStatus(inv.Quantity, newReserved)

			if err := db.Model(&domain.InventoryItem{}).
				Where("item_id = ?", item.ItemID).
				Updates(map[string]interface{}{
					"reserved":   newReserved,
					"status":     status,
					"updated_at": time.Now(),
				}).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

func (r *inventoryRepository) Release(ctx context.Context, orderID int64, items []domain.StockReservation) error {
	return r.db.WithContext(ctx).Transaction(func(db *gorm.DB) error {
		for _, item := range items {
			result := db.Where("order_id = ? AND item_id = ?", orderID, item.ItemID).
				Delete(&domain.StockReservation{})
			if result.Error != nil && !errors.Is(result.Error, gorm.ErrRecordNotFound) {
				return result.Error
			}
			if result.RowsAffected == 0 {
				continue
			}

			var inv domain.InventoryItem
			if err := db.Clauses(clause.Locking{Strength: "UPDATE"}).
				Where("item_id = ?", item.ItemID).
				First(&inv).Error; err != nil {
				return err
			}

			newReserved := inv.Reserved - int(item.Quantity)
			if newReserved < 0 {
				newReserved = 0
			}
			status := computeStatus(inv.Quantity, newReserved)

			if err := db.Model(&domain.InventoryItem{}).
				Where("item_id = ?", item.ItemID).
				Updates(map[string]interface{}{
					"reserved":   newReserved,
					"status":     status,
					"updated_at": time.Now(),
				}).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

func computeStatus(quantity, reserved int) domain.InventoryStatus {
	if quantity == 0 {
		return domain.InventoryStatusOutOfStock
	}
	if reserved >= quantity {
		return domain.InventoryStatusReserved
	}
	return domain.InventoryStatusAvailable
}

package repository

import (
	"context"
	"errors"
	"payment/internal/domain"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var ErrNotFound = errors.New("record not found")

type PaymentRepository interface {
	GetByID(ctx context.Context, id int64) (*domain.Payment, error)
	CreateWithTransaction(ctx context.Context, p *domain.Payment, tx *domain.PaymentTransaction) (*domain.Payment, error)
	RefundWithTransaction(ctx context.Context, id int64, status domain.PaymentStatus, tx *domain.PaymentTransaction) (*domain.Payment, error)
}

type paymentRepository struct {
	db *gorm.DB
}

func NewPaymentRepository(db *gorm.DB) PaymentRepository {
	return &paymentRepository{db: db}
}

func (r *paymentRepository) GetByID(ctx context.Context, id int64) (*domain.Payment, error) {
	var p domain.Payment
	if err := r.db.WithContext(ctx).Preload("Transactions").First(&p, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &p, nil
}

func (r *paymentRepository) CreateWithTransaction(ctx context.Context, p *domain.Payment, tx *domain.PaymentTransaction) (*domain.Payment, error) {
	var result domain.Payment
	err := r.db.WithContext(ctx).Transaction(func(db *gorm.DB) error {
		var existing domain.Payment
		err := db.Preload("Transactions").Where("order_id = ?", p.OrderID).First(&existing).Error
		if err == nil {
			result = existing
			return nil
		}
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		if err := db.Create(p).Error; err != nil {
			return err
		}
		tx.PaymentID = p.ID
		if err := db.Create(tx).Error; err != nil {
			return err
		}
		p.Transactions = []domain.PaymentTransaction{*tx}
		result = *p
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &result, nil
}

func (r *paymentRepository) RefundWithTransaction(ctx context.Context, id int64, s domain.PaymentStatus, tx *domain.PaymentTransaction) (*domain.Payment, error) {
	var result domain.Payment
	err := r.db.WithContext(ctx).Transaction(func(db *gorm.DB) error {
		var p domain.Payment
		if err := db.Preload("Transactions").First(&p, id).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrNotFound
			}
			return err
		}
		if p.Status == s {
			result = p
			return nil
		}
		if err := db.Model(&p).Update("status", s).Error; err != nil {
			return err
		}
		p.Status = s
		if err := db.Clauses(clause.OnConflict{DoNothing: true}).Create(tx).Error; err != nil {
			return err
		}
		p.Transactions = append(p.Transactions, *tx)
		result = p
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &result, nil
}

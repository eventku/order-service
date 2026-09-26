package transaction

import (
	"context"
	"go-projects/order-service/internal/adapter/outbound/entity"

	"gorm.io/gorm"
)

func (r transaction) GetByTxID(ctx context.Context, orm *gorm.DB, txID string) (entity.Transaction, error) {
	var resp entity.Transaction
	if err := orm.WithContext(ctx).
		Model(&entity.Transaction{}).
		Where("tx_id = ?", txID).
		First(&resp).Error; err != nil {
		return resp, err
	}

	return resp, nil
}

type IGetByTxID interface {
	GetByTxID(ctx context.Context, orm *gorm.DB, txID string) (entity.Transaction, error)
}

package transaction

import (
	"context"
	"go-projects/order-service/internal/adapter/outbound/entity"

	"gorm.io/gorm"
)

func (r transaction) UpdateStatus(ctx context.Context, orm *gorm.DB, trx entity.Transaction) error {
	values := map[string]interface{}{"status": trx.Status}
	if trx.PaymentAt != nil {
		values["payment_at"] = trx.PaymentAt
	}

	// Model wajib supaya GORM tahu tabel target saat Updates pakai map.
	err := orm.WithContext(ctx).
		Model(&entity.Transaction{}).
		Where("tx_id = ?", trx.TxID).
		Updates(values).Error
	if err != nil {
		return err
	}

	return nil
}

type IUpdateStatus interface {
	UpdateStatus(ctx context.Context, orm *gorm.DB, trx entity.Transaction) error
}

package ticket

import (
	"context"
	"errors"
	"time"

	obEntity "go-projects/order-service/internal/adapter/outbound/entity"
	entity "go-projects/order-service/internal/service/entity/ticket"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

var ErrTransactionNotFound = errors.New("transaction not found")

// PurchaseCallback memproses notifikasi callback Duitku untuk event
// berbayar: verifikasi signature, tandai transaksi final (idempotent
// terhadap retry notifikasi), lalu -- kalau sukses -- kurangi kuota event
// dan terbitkan tiket (mirror langkah "free event" di Purchase, tapi
// dipicu dari sini karena tiket paid baru terbit setelah pembayaran
// dikonfirmasi).
func (s service) PurchaseCallback(ctx context.Context, req entity.PurchaseCallbackRequest) (err error) {
	var (
		orm              = s.repository.DB
		quotaDecremented bool
	)

	if _, err = s.External.Duitku.Callback(ctx, obEntity.DuitkuCallbackRequest{
		Amount:          req.Amount,
		MerchantOrderId: req.MerchantOrderId,
		Signature:       req.Signature,
	}); err != nil {
		return err
	}

	record, err := s.Repository.Transaction.GetByTxID(ctx, orm, req.MerchantOrderId)
	if err != nil {
		return ErrTransactionNotFound
	}

	// idempotent: Duitku bisa mengirim ulang notifikasi; transaksi yang
	// sudah final (bukan PENDING) tidak diproses ulang.
	if record.Status != obEntity.TransactionStatusPending {
		return nil
	}

	defer func() {
		if err != nil && quotaDecremented {
			if compErr := s.External.Event.IncrementQuota(context.Background(), record.EventID, record.Quantity); compErr != nil {
				s.logger.Error("failed to compensate event quota after failed purchase callback",
					zap.Int64("event_id", record.EventID),
					zap.Int64("quantity", record.Quantity),
					zap.Error(compErr),
				)
			}
		}
	}()

	newStatus := obEntity.TransactionStatusCancelled
	if req.ResultCode == obEntity.DuitkuResultCodeSuccess {
		newStatus = obEntity.TransactionStatusSuccessful
	}

	// event tetap divalidasi ada di backoffice-service sebelum tiket terbit.
	event, err := s.External.Event.GetByID(ctx, record.EventID)
	if err != nil {
		return err
	}
	validUntil := event.StartDate
	if !event.EndDate.IsZero() {
		validUntil = event.EndDate
	}

	trx := orm.Begin()
	defer func() {
		if r := recover(); r != nil {
			trx.Rollback()
		}
	}()

	update := obEntity.Transaction{TxID: record.TxID, Status: newStatus}
	if newStatus == obEntity.TransactionStatusSuccessful {
		now := time.Now()
		update.PaymentAt = &now
	}
	if err = s.Repository.Transaction.UpdateStatus(ctx, trx, update); err != nil {
		trx.Rollback()
		return err
	}

	if newStatus == obEntity.TransactionStatusSuccessful {
		if err = s.External.Event.DecrementQuota(ctx, record.EventID, record.Quantity); err != nil {
			trx.Rollback()
			return err
		}
		quotaDecremented = true

		for i := int64(0); i < record.Quantity; i++ {
			ticket := obEntity.UserTicket{
				UserID:     record.UserID,
				EventID:    record.EventID,
				Code:       uuid.NewString(),
				Status:     obEntity.UserTicketStatusActive,
				ValidUntil: validUntil,
			}
			if err = s.Repository.UserTicket.Create(ctx, trx, ticket); err != nil {
				trx.Rollback()
				return err
			}
		}

		// TODO(email): distribusikan tiket ke email pendaftaran, sama seperti
		// free event di Purchase (menyusul bareng mekanisme email).
	}

	if err = trx.Commit().Error; err != nil {
		return err
	}

	return nil
}

type IPurchaseCallback interface {
	PurchaseCallback(ctx context.Context, req entity.PurchaseCallbackRequest) error
}

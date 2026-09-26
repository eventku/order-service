package duitku

import (
	"context"

	"go-projects/order-service/internal/adapter/outbound/entity"
)

// Callback memverifikasi signature notifikasi callback dari Duitku. Tidak
// ada panggilan HTTP di sini -- Duitku yang memanggil kita, bukan sebaliknya.
// Mengembalikan req apa adanya kalau signature valid, atau
// ErrInvalidSignature kalau tidak.
func (e *external) Callback(ctx context.Context, req entity.DuitkuCallbackRequest) (entity.DuitkuCallbackRequest, error) {
	expected := e.callbackSignature(req.Amount, req.MerchantOrderId)
	if expected != req.Signature {
		return entity.DuitkuCallbackRequest{}, ErrInvalidSignature
	}

	return req, nil
}

type ICallback interface {
	Callback(ctx context.Context, req entity.DuitkuCallbackRequest) (entity.DuitkuCallbackRequest, error)
}

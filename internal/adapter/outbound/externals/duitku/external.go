package duitku

import (
	"context"

	"go-projects/order-service/config"
	"go-projects/order-service/internal/adapter/outbound/entity"
	pkgHttp "go-projects/order-service/pkg/http"
)

var (
	DuitkuInquiryEndpoint          = "/api/merchant/v2/inquiry"
	DuitkuTransactionCheckEndpoint = "/api/merchant/transactionStatus"
)

type External interface {
	// Inquiry membuat transaksi baru di Duitku ("Request Transaction") dan
	// mengembalikan PaymentUrl untuk diselesaikan oleh customer.
	Inquiry(ctx context.Context, req entity.DuitkuInquiryRequest) (entity.DuitkuInquiryResponse, error)
	// TransactionCheck mengecek status transaksi ke Duitku (dipakai sebagai
	// fallback kalau callback tidak/belum diterima).
	TransactionCheck(ctx context.Context, req entity.DuitkuTransactionCheckRequest) (entity.DuitkuTransactionCheckResponse, error)
	// Callback memverifikasi signature notifikasi callback yang dikirim
	// Duitku ke order-service. Tidak melakukan panggilan HTTP keluar; murni
	// validasi berbasis merchant code & API key.
	Callback(ctx context.Context, req entity.DuitkuCallbackRequest) (entity.DuitkuCallbackRequest, error)
}

type external struct {
	http         *pkgHttp.Client
	merchantCode string
	apiKey       string
	callbackUrl  string
	returnUrl    string
}

// New membangun klien dari config/duitku.go (DUITKU_URL, DUITKU_API_KEY,
// DUITKU_MERCHANT_CODE, DUITKU_CALLBACK_URL, DUITKU_RETURN_URL). Duitku tidak
// pakai header auth statis; kredensial dikirim per-request lewat body +
// signature, jadi tidak ada header default di sini.
func New() External {
	cfg := config.LoadDuitkuConfig()
	return &external{
		http:         pkgHttp.New(cfg.Url, map[string]string{}, 0),
		merchantCode: cfg.MerchantCode,
		apiKey:       cfg.ApiKey,
		callbackUrl:  cfg.CallbackUrl,
		returnUrl:    cfg.ReturnUrl,
	}
}

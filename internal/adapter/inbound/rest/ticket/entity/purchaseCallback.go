package entity

import (
	ucEntity "go-projects/order-service/internal/service/entity/ticket"
)

// PurchaseCallbackRequest adalah body notifikasi callback Duitku, dikirim
// sebagai application/x-www-form-urlencoded. Struct tag "form" dipakai oleh
// fiber's BodyParser untuk content-type tersebut.
type PurchaseCallbackRequest struct {
	MerchantCode     string `form:"merchantCode" json:"merchantCode"`
	Amount           string `form:"amount" json:"amount"`
	MerchantOrderId  string `form:"merchantOrderId" json:"merchantOrderId"`
	ProductDetails   string `form:"productDetail" json:"productDetail"`
	AdditionalParam  string `form:"additionalParam" json:"additionalParam"`
	MerchantUserInfo string `form:"merchantUserInfo" json:"merchantUserInfo"`
	PaymentCode      string `form:"paymentCode" json:"paymentCode"`
	ResultCode       string `form:"resultCode" json:"resultCode"`
	MerchantUserId   string `form:"merchantUserId" json:"merchantUserId"`
	Reference        string `form:"reference" json:"reference"`
	Signature        string `form:"signature" json:"signature"`
}

func (r PurchaseCallbackRequest) ToUcEntity() ucEntity.PurchaseCallbackRequest {
	return ucEntity.PurchaseCallbackRequest{
		MerchantOrderId: r.MerchantOrderId,
		Amount:          r.Amount,
		ResultCode:      r.ResultCode,
		Reference:       r.Reference,
		Signature:       r.Signature,
	}
}

package ticket

import ucEvent "go-projects/order-service/internal/service/entity/event"

type (
	PurchaseRequest struct {
		TxID    string                `json:"tx_id"`
		Email   string                `json:"email"`
		Answers []ucEvent.AnswerInput `json:"answers"`
		// PaymentMethod: kode channel Duitku (mis. "VC", "BC", "M2"). Boleh
		// kosong -- Duitku akan menampilkan halaman pemilihan channel sendiri.
		PaymentMethod string `json:"payment_method"`
	}

	PurchaseResponse struct {
		Status string `json:"status"`
		// PaymentUrl & Reference hanya terisi untuk event berbayar (redirect
		// customer ke PaymentUrl untuk menyelesaikan pembayaran di Duitku).
		PaymentUrl string `json:"payment_url,omitempty"`
		Reference  string `json:"reference,omitempty"`
	}
)

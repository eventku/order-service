package entity

import ucEntity "go-projects/order-service/internal/service/entity/ticket"

type (
	RedeemRequest struct {
		TicketCode string `json:"ticket_code"`
	}
)

func (r RedeemRequest) ToUcEntity() ucEntity.RedeemRequest {
	return ucEntity.RedeemRequest{
		TicketCode: r.TicketCode,
	}
}

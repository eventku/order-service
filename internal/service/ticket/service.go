package ticket

import (
	"go-projects/order-service/internal/adapter/outbound"
	"go-projects/order-service/pkg"
)

type TicketService interface {
	IPurchase
	IPurchaseCallback
	IRedeem
	IInitOrder
	IListEventTickets
}

type service struct {
	outbound.Outbound
	cache      *pkg.Redis
	repository *pkg.SQL
	logger     *pkg.Logger
}

func New(
	outbound outbound.Outbound,
	pkg pkg.Package,
) TicketService {
	return &service{
		Outbound:   outbound,
		cache:      pkg.Cache,
		repository: pkg.DB,
		logger:     pkg.Log,
	}
}

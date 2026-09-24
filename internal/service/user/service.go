package user

import (
	"go-projects/order-service/internal/adapter/outbound"
	"go-projects/order-service/pkg"
)

type UserService interface {
	ICreateUser
	IGetAll
}

type service struct {
	outbound.Outbound
	cache      *pkg.Redis
	repository *pkg.SQL
}

func New(
	outbound outbound.Outbound,
	pkg pkg.Package,
) UserService {
	return &service{
		Outbound:   outbound,
		cache:      pkg.Cache,
		repository: pkg.DB,
	}
}

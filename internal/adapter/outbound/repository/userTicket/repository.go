package userTicket

import "go-projects/order-service/pkg"

type Repository interface {
	ICreate
	IRedeemTicket
	IGetOneByCode
	IListByEventWithEmail
}

type userTicket struct {
	Package pkg.Package
}

func New(pkg pkg.Package) Repository {
	return &userTicket{
		Package: pkg,
	}
}

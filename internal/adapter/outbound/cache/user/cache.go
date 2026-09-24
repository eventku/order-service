package user

import "go-projects/order-service/pkg"

type Cache interface {
	IGetAllUser
	ISetAllUser
}

type userCache struct {
	Package pkg.Package
}

func New(pkg pkg.Package) Cache {
	return &userCache{
		Package: pkg,
	}
}

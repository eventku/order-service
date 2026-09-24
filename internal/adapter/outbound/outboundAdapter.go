package outbound

import (
	"go-projects/order-service/internal/adapter/outbound/cache"
	"go-projects/order-service/internal/adapter/outbound/externals"
	"go-projects/order-service/internal/adapter/outbound/repository"

	"go.uber.org/dig"
)

type Outbound struct {
	dig.In

	Cache      cache.Cache
	Repository repository.Repository
	External   externals.External
}

func Register(container *dig.Container) error {
	if err := repository.Register(container); err != nil {
		return err
	}
	if err := cache.Register(container); err != nil {
		return err
	}
	if err := externals.Register(container); err != nil {
		return err
	}

	return nil
}

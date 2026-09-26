package externals

import (
	"go-projects/order-service/internal/adapter/outbound/externals/duitku"
	"go-projects/order-service/internal/adapter/outbound/externals/event"

	"go.uber.org/dig"
)

type External struct {
	dig.In

	// inject external service here
	// Mail mail
	Event  event.External
	Duitku duitku.External
}

func Register(container *dig.Container) error {
	if err := container.Provide(event.New); err != nil {
		return err
	}
	if err := container.Provide(duitku.New); err != nil {
		return err
	}

	return nil
}

package externals

import (
	"go-projects/hexagonal-example/internal/adapter/outbound/externals/event"

	"go.uber.org/dig"
)

type External struct {
	dig.In

	// inject external service here
	// Mail mail
	// Payment payment
	Event event.Client
}

func Register(container *dig.Container) error {
	if err := container.Provide(event.New); err != nil {
		return err
	}

	return nil
}

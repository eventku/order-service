package event

import (
	"context"
	"os"

	"go-projects/order-service/internal/adapter/outbound/entity"
	pkgHttp "go-projects/order-service/pkg/http"
)

type External interface {
	GetByID(ctx context.Context, id int64) (entity.EventResponse, error)
	GetFormFieldsByEvent(ctx context.Context, id int64) ([]entity.EventFormField, error)
	DecrementQuota(ctx context.Context, id, qty int64) error
	IncrementQuota(ctx context.Context, id, qty int64) error
}

type external struct {
	http *pkgHttp.Client
}

// New membangun klien dari env (BACKOFFICE_BASE_URL, INTERNAL_SERVICE_TOKEN),
// mengikuti pola pkg/token: tanpa dependency DI, cukup baca env langsung.
func New() External {
	return &external{
		http: pkgHttp.New(
			os.Getenv("BACKOFFICE_BASE_URL"),
			map[string]string{"X-Internal-Token": os.Getenv("INTERNAL_SERVICE_TOKEN")},
			0,
		),
	}
}

// Package event adalah klien HTTP ke internal API event milik
// backoffice-service. order-service tidak lagi menyentuh tabel events secara
// langsung — ini disiapkan supaya kedua service bisa dipisah database-nya
// tanpa mengubah kontrak di sisi order-service lagi nanti.
package event

import (
	"context"
	"os"

	"go-projects/order-service/internal/adapter/outbound/entity"
	pkgHttp "go-projects/order-service/pkg/http"
)

// Client adalah port keluar ke backoffice-service untuk data event & quota.
type Client interface {
	// GetByID mengambil event tanpa validasi tanggal (date ditentukan server-side).
	GetByID(ctx context.Context, id int64) (entity.EventResponse, error)
	// GetFormFieldsByEvent mengambil definisi formulir pendaftaran sebuah event.
	GetFormFieldsByEvent(ctx context.Context, id int64) ([]entity.EventFormField, error)
	// DecrementQuota mengurangi quota_remaining di backoffice-service secara
	// atomic. ErrInsufficientQuota bila stok tidak cukup.
	DecrementQuota(ctx context.Context, id, qty int64) error
	// IncrementQuota mengembalikan quota_remaining. Dipakai sebagai kompensasi
	// saga saat DecrementQuota sukses tapi penerbitan tiket di order-service
	// gagal setelahnya (decrement tidak lagi ikut DB transaction lokal).
	IncrementQuota(ctx context.Context, id, qty int64) error
}

type client struct {
	http *pkgHttp.Client
}

// New membangun klien dari env (BACKOFFICE_BASE_URL, INTERNAL_SERVICE_TOKEN),
// mengikuti pola pkg/token: tanpa dependency DI, cukup baca env langsung.
func New() Client {
	return &client{
		http: pkgHttp.New(
			os.Getenv("BACKOFFICE_BASE_URL"),
			map[string]string{"X-Internal-Token": os.Getenv("INTERNAL_SERVICE_TOKEN")},
			0,
		),
	}
}

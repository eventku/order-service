// Package event adalah klien HTTP ke internal API event milik
// backoffice-service. order-service tidak lagi menyentuh tabel events secara
// langsung — ini disiapkan supaya kedua service bisa dipisah database-nya
// tanpa mengubah kontrak di sisi order-service lagi nanti.
package event

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"

	"go-projects/hexagonal-example/internal/adapter/outbound/entity"
)

var (
	ErrEventNotFound     = errors.New("event not found")
	ErrInsufficientQuota = errors.New("insufficient event quota")
)

// Event adalah bentuk event yang dibutuhkan order-service (subset dari yang
// dipunya backoffice-service).
type Event struct {
	ID        int64
	Name      string
	Price     float64
	StartDate time.Time
	EndDate   time.Time
}

// Client adalah port keluar ke backoffice-service untuk data event & quota.
type Client interface {
	// GetByID mengambil event tanpa validasi tanggal (date ditentukan server-side).
	GetByID(ctx context.Context, id int64) (Event, error)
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
	baseURL       string
	internalToken string
	http          *http.Client
}

// New membangun klien dari env (BACKOFFICE_BASE_URL, INTERNAL_SERVICE_TOKEN),
// mengikuti pola pkg/token: tanpa dependency DI, cukup baca env langsung.
func New() Client {
	return &client{
		baseURL:       os.Getenv("BACKOFFICE_BASE_URL"),
		internalToken: os.Getenv("INTERNAL_SERVICE_TOKEN"),
		http:          &http.Client{Timeout: 5 * time.Second},
	}
}

func (c *client) do(ctx context.Context, method, path string, body, out any) error {
	var reqBody io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return err
		}
		reqBody = bytes.NewReader(b)
	}

	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, reqBody)
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Internal-Token", c.internalToken)

	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("backoffice-service: %w", err)
	}
	defer resp.Body.Close()

	switch resp.StatusCode {
	case http.StatusOK, http.StatusCreated:
		if out == nil {
			return nil
		}
		return json.NewDecoder(resp.Body).Decode(out)
	case http.StatusNotFound:
		return ErrEventNotFound
	case http.StatusConflict:
		return ErrInsufficientQuota
	default:
		raw, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("backoffice-service: unexpected status %d: %s", resp.StatusCode, raw)
	}
}

type eventResponse struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Price     float64   `json:"price"`
	StartDate time.Time `json:"start_date"`
	EndDate   time.Time `json:"end_date"`
}

func (c *client) GetByID(ctx context.Context, id int64) (Event, error) {
	var resp eventResponse
	if err := c.do(ctx, http.MethodGet, fmt.Sprintf("/v1/api/internal/events/%d", id), nil, &resp); err != nil {
		return Event{}, err
	}
	return Event{
		ID:        resp.ID,
		Name:      resp.Name,
		Price:     resp.Price,
		StartDate: resp.StartDate,
		EndDate:   resp.EndDate,
	}, nil
}

type formFieldsResponse struct {
	EventID int64                   `json:"event_id"`
	Fields  []entity.EventFormField `json:"fields"`
}

func (c *client) GetFormFieldsByEvent(ctx context.Context, id int64) ([]entity.EventFormField, error) {
	var resp formFieldsResponse
	if err := c.do(ctx, http.MethodGet, fmt.Sprintf("/v1/api/internal/events/%d/form", id), nil, &resp); err != nil {
		return nil, err
	}
	return resp.Fields, nil
}

type quotaRequest struct {
	Quantity int64 `json:"quantity"`
}

func (c *client) DecrementQuota(ctx context.Context, id, qty int64) error {
	return c.do(ctx, http.MethodPost, fmt.Sprintf("/v1/api/internal/events/%d/quota/decrement", id), quotaRequest{Quantity: qty}, nil)
}

func (c *client) IncrementQuota(ctx context.Context, id, qty int64) error {
	return c.do(ctx, http.MethodPost, fmt.Sprintf("/v1/api/internal/events/%d/quota/increment", id), quotaRequest{Quantity: qty}, nil)
}

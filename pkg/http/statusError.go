package http

import "fmt"

// StatusError dikembalikan saat response bukan 2xx. Caller pakai errors.As
// untuk memetakan StatusCode ke error domain spesifik (mis. 404 -> not found,
// 409 -> conflict) sesuai kebutuhan masing-masing klien.
type StatusError struct {
	StatusCode int
	Body       []byte
}

func (e *StatusError) Error() string {
	return fmt.Sprintf("unexpected status %d: %s", e.StatusCode, e.Body)
}

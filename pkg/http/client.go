// Package http adalah pembungkus tipis di atas net/http untuk memanggil API
// service lain (service-to-service, mis. backoffice-service, atau eksternal
// seperti payment gateway). Dipakai bareng oleh paket-paket di
// internal/adapter/outbound/externals supaya request/response plumbing (JSON
// marshal, header, status code) tidak ditulis ulang di tiap klien.
package http

import (
	"net/http"
	"time"
)

// Client memanggil satu base URL dengan header statis yang selalu dikirim
// (mis. shared secret internal atau API key).
type Client struct {
	baseURL string
	headers map[string]string
	http    *http.Client
}

// New membangun Client. timeout <= 0 dipetakan ke default 5 detik.
func New(baseURL string, headers map[string]string, timeout time.Duration) *Client {
	if timeout <= 0 {
		timeout = 5 * time.Second
	}
	return &Client{
		baseURL: baseURL,
		headers: headers,
		http:    &http.Client{Timeout: timeout},
	}
}

package event

import (
	"errors"
	"net/http"

	pkgHttp "go-projects/order-service/pkg/http"
)

// mapErr memetakan status code HTTP ke error domain event. Status lain
// (termasuk kegagalan jaringan) dikembalikan apa adanya.
func mapErr(err error) error {
	var statusErr *pkgHttp.StatusError
	if errors.As(err, &statusErr) {
		switch statusErr.StatusCode {
		case http.StatusNotFound:
			return ErrEventNotFound
		case http.StatusConflict:
			return ErrInsufficientQuota
		}
	}
	return err
}

package event

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"go-projects/order-service/internal/adapter/outbound/entity"
)

var (
	ErrEventNotFound        = errors.New("event not found")
	BackofficeEventEndpoint = "/backoffice/v1/internal/events/%d"
)

func (c *external) GetByID(ctx context.Context, id int64) (entity.EventResponse, error) {
	var resp entity.EventResponse
	if err := c.http.Do(ctx, http.MethodGet, fmt.Sprintf(BackofficeEventEndpoint, id), nil, &resp); err != nil {
		return entity.EventResponse{}, mapErr(err)
	}
	return resp, nil
}

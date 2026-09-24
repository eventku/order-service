package event

import (
	"context"
	"fmt"
	"net/http"

	"go-projects/order-service/internal/adapter/outbound/entity"
)

func (c *client) IncrementQuota(ctx context.Context, id, qty int64) error {
	err := c.http.Do(ctx, http.MethodPost, fmt.Sprintf("/backoffice/v1/internal/events/%d/quota/increment", id), entity.QuotaRequest{Quantity: qty}, nil)
	return mapErr(err)
}

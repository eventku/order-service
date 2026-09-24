package event

import (
	"context"
	"fmt"
	"net/http"

	"go-projects/order-service/internal/adapter/outbound/entity"
)

func (c *client) GetFormFieldsByEvent(ctx context.Context, id int64) ([]entity.EventFormField, error) {
	var resp entity.EventFormFieldsResponse
	if err := c.http.Do(ctx, http.MethodGet, fmt.Sprintf("/backoffice/v1/internal/events/%d/form", id), nil, &resp); err != nil {
		return nil, mapErr(err)
	}
	return resp.Fields, nil
}

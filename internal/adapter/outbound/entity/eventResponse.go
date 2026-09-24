package entity

import "time"

// EventResponse adalah bentuk event yang dikembalikan internal API
// backoffice-service (lihat externals/event.Client.GetByID).
type EventResponse struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Price     float64   `json:"price"`
	StartDate time.Time `json:"start_date"`
	EndDate   time.Time `json:"end_date"`
}

// EventFormFieldsResponse adalah bentuk definisi formulir pendaftaran event
// yang dikembalikan internal API backoffice-service (lihat
// externals/event.Client.GetFormFieldsByEvent).
type EventFormFieldsResponse struct {
	EventID int64            `json:"event_id"`
	Fields  []EventFormField `json:"fields"`
}

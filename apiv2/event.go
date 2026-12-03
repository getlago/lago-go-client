// Code generated from Lago OpenAPI 7991669dbcb1b97b6fa841b1e8114efe97d0a9b3; DO NOT EDIT.

package apiv2

import "context"

type EventService struct{ resource }

// GetList calls GET /events.
func (r *EventService) GetList(ctx context.Context, options ...Query) (*EventsPaginated, error) {
	var result EventsPaginated
	if err := r.client.request(ctx, "GET", "/events", r.identifiers(map[string]string{}), mergeQuery(options), nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Create calls POST /events.
func (r *EventService) Create(ctx context.Context, input *EventCreate, options ...Query) (*EventObject, error) {
	var result Event
	if err := r.client.request(ctx, "POST", "/events", r.identifiers(map[string]string{}), mergeQuery(options), map[string]any{"event": input}, &result); err != nil {
		return nil, err
	}
	return result.Event, nil
}

// CreateBatch calls POST /events/batch.
func (r *EventService) CreateBatch(ctx context.Context, input []EventInput, options ...Query) ([]EventObject, error) {
	var result EventsCollection
	if err := r.client.request(ctx, "POST", "/events/batch", r.identifiers(map[string]string{}), mergeQuery(options), map[string]any{"events": input}, &result); err != nil {
		return nil, err
	}
	return result.Events, nil
}

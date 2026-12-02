// Code generated from Lago OpenAPI fdb05a70dea2c243467b0dd886416d38a2159e8f; DO NOT EDIT.

package v2

import "context"

type APILogService struct{ resource }

// GetList calls GET /api_logs.
func (r *APILogService) GetList(ctx context.Context, options ...Query) (*APILogsPaginated, error) {
	var result APILogsPaginated
	if err := r.client.request(ctx, "GET", "/api_logs", r.identifiers(map[string]string{}), mergeQuery(options), nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Get calls GET /api_logs/{request_id}.
func (r *APILogService) Get(ctx context.Context, requestID string, options ...Query) (*APILogObject, error) {
	var result APILog
	if err := r.client.request(ctx, "GET", "/api_logs/{request_id}", r.identifiers(map[string]string{"request_id": requestID}), mergeQuery(options), nil, &result); err != nil {
		return nil, err
	}
	return result.APILog, nil
}

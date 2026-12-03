// Code generated from Lago OpenAPI 7991669dbcb1b97b6fa841b1e8114efe97d0a9b3; DO NOT EDIT.

package apiv2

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

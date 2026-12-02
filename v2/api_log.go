// Code generated from Lago OpenAPI a63d2a81b6302d2539b64acec9dc94b1f57e1af0; DO NOT EDIT.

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

// Code generated from Lago OpenAPI fdb05a70dea2c243467b0dd886416d38a2159e8f; DO NOT EDIT.

package v2

import "context"

type SecurityLogService struct{ resource }

// GetList calls GET /security_logs.
func (r *SecurityLogService) GetList(ctx context.Context, options ...Query) (*SecurityLogsPaginated, error) {
	var result SecurityLogsPaginated
	if err := r.client.request(ctx, "GET", "/security_logs", r.identifiers(map[string]string{}), mergeQuery(options), nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Get calls GET /security_logs/{log_id}.
func (r *SecurityLogService) Get(ctx context.Context, logID string, options ...Query) (*SecurityLogObject, error) {
	var result SecurityLog
	if err := r.client.request(ctx, "GET", "/security_logs/{log_id}", r.identifiers(map[string]string{"log_id": logID}), mergeQuery(options), nil, &result); err != nil {
		return nil, err
	}
	return result.SecurityLog, nil
}

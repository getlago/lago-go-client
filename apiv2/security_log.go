// Code generated from Lago OpenAPI 7991669dbcb1b97b6fa841b1e8114efe97d0a9b3; DO NOT EDIT.

package apiv2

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

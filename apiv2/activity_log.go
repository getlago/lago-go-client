// Code generated from Lago OpenAPI 7991669dbcb1b97b6fa841b1e8114efe97d0a9b3; DO NOT EDIT.

package apiv2

import "context"

type ActivityLogService struct{ resource }

// GetList calls GET /activity_logs.
func (r *ActivityLogService) GetList(ctx context.Context, options ...Query) (*ActivityLogsPaginated, error) {
	var result ActivityLogsPaginated
	if err := r.client.request(ctx, "GET", "/activity_logs", r.identifiers(map[string]string{}), mergeQuery(options), nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Get calls GET /activity_logs/{activity_id}.
func (r *ActivityLogService) Get(ctx context.Context, activityID string, options ...Query) (*ActivityLogObject, error) {
	var result ActivityLog
	if err := r.client.request(ctx, "GET", "/activity_logs/{activity_id}", r.identifiers(map[string]string{"activity_id": activityID}), mergeQuery(options), nil, &result); err != nil {
		return nil, err
	}
	return result.ActivityLog, nil
}

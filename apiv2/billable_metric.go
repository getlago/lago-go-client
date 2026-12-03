// Code generated from Lago OpenAPI 7991669dbcb1b97b6fa841b1e8114efe97d0a9b3; DO NOT EDIT.

package apiv2

import "context"

type BillableMetricService struct{ resource }

// GetList calls GET /billable_metrics.
func (r *BillableMetricService) GetList(ctx context.Context, options ...Query) (*BillableMetricsPaginated, error) {
	var result BillableMetricsPaginated
	if err := r.client.request(ctx, "GET", "/billable_metrics", r.identifiers(map[string]string{}), mergeQuery(options), nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Create calls POST /billable_metrics.
func (r *BillableMetricService) Create(ctx context.Context, input *BillableMetricCreate, options ...Query) (*BillableMetricEndpointObject, error) {
	var result BillableMetric
	if err := r.client.request(ctx, "POST", "/billable_metrics", r.identifiers(map[string]string{}), mergeQuery(options), map[string]any{"billable_metric": input}, &result); err != nil {
		return nil, err
	}
	return result.BillableMetric, nil
}

// Get calls GET /billable_metrics/{code}.
func (r *BillableMetricService) Get(ctx context.Context, code string, options ...Query) (*BillableMetricEndpointObject, error) {
	var result BillableMetric
	if err := r.client.request(ctx, "GET", "/billable_metrics/{code}", r.identifiers(map[string]string{"code": code}), mergeQuery(options), nil, &result); err != nil {
		return nil, err
	}
	return result.BillableMetric, nil
}

// Update calls PUT /billable_metrics/{code}.
func (r *BillableMetricService) Update(ctx context.Context, input *BillableMetricUpdate, code string, options ...Query) (*BillableMetricEndpointObject, error) {
	var result BillableMetric
	if err := r.client.request(ctx, "PUT", "/billable_metrics/{code}", r.identifiers(map[string]string{"code": code}), mergeQuery(options), map[string]any{"billable_metric": input}, &result); err != nil {
		return nil, err
	}
	return result.BillableMetric, nil
}

// Patch calls PATCH /billable_metrics/{code}.
func (r *BillableMetricService) Patch(ctx context.Context, input *BillableMetricUpdate, code string, options ...Query) (*BillableMetricEndpointObject, error) {
	var result BillableMetric
	if err := r.client.request(ctx, "PATCH", "/billable_metrics/{code}", r.identifiers(map[string]string{"code": code}), mergeQuery(options), map[string]any{"billable_metric": input}, &result); err != nil {
		return nil, err
	}
	return result.BillableMetric, nil
}

// Delete calls DELETE /billable_metrics/{code}.
func (r *BillableMetricService) Delete(ctx context.Context, code string, options ...Query) (*BillableMetricEndpointObject, error) {
	var result BillableMetric
	if err := r.client.request(ctx, "DELETE", "/billable_metrics/{code}", r.identifiers(map[string]string{"code": code}), mergeQuery(options), nil, &result); err != nil {
		return nil, err
	}
	return result.BillableMetric, nil
}

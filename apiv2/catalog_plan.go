// Code generated from Lago OpenAPI 7991669dbcb1b97b6fa841b1e8114efe97d0a9b3; DO NOT EDIT.

package apiv2

import "context"

type CatalogPlanService struct{ resource }

// GetList calls GET /plans.
func (r *CatalogPlanService) GetList(ctx context.Context, options ...Query) (*CatalogPlansPaginated, error) {
	var result CatalogPlansPaginated
	if err := r.client.request(ctx, "GET", "/plans", r.identifiers(map[string]string{}), mergeQuery(options), nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Create calls POST /plans.
func (r *CatalogPlanService) Create(ctx context.Context, input *CatalogPlanCreate, options ...Query) (*CatalogPlanObject, error) {
	var result CatalogPlan
	if err := r.client.request(ctx, "POST", "/plans", r.identifiers(map[string]string{}), mergeQuery(options), map[string]any{"plan": input}, &result); err != nil {
		return nil, err
	}
	return result.Plan, nil
}

// Get calls GET /plans/{code}.
func (r *CatalogPlanService) Get(ctx context.Context, code string, options ...Query) (*CatalogPlanObject, error) {
	var result CatalogPlan
	if err := r.client.request(ctx, "GET", "/plans/{code}", r.identifiers(map[string]string{"code": code}), mergeQuery(options), nil, &result); err != nil {
		return nil, err
	}
	return result.Plan, nil
}

// Update calls PUT /plans/{code}.
func (r *CatalogPlanService) Update(ctx context.Context, input *CatalogPlanUpdate, code string, options ...Query) (*CatalogPlanObject, error) {
	var result CatalogPlan
	if err := r.client.request(ctx, "PUT", "/plans/{code}", r.identifiers(map[string]string{"code": code}), mergeQuery(options), map[string]any{"plan": input}, &result); err != nil {
		return nil, err
	}
	return result.Plan, nil
}

// Patch calls PATCH /plans/{code}.
func (r *CatalogPlanService) Patch(ctx context.Context, input *CatalogPlanUpdate, code string, options ...Query) (*CatalogPlanObject, error) {
	var result CatalogPlan
	if err := r.client.request(ctx, "PATCH", "/plans/{code}", r.identifiers(map[string]string{"code": code}), mergeQuery(options), map[string]any{"plan": input}, &result); err != nil {
		return nil, err
	}
	return result.Plan, nil
}

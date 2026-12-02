// Code generated from Lago OpenAPI da58e617cebd16c790cca833e5cf697eaa36a08a; DO NOT EDIT.

package v2

import "context"

type PlanAppliedRateCardService struct{ resource }

// GetList calls GET /plans/{plan_code}/applied_rate_cards.
func (r *PlanAppliedRateCardService) GetList(ctx context.Context, options ...Query) (*PlanAppliedRateCardsPaginated, error) {
	var result PlanAppliedRateCardsPaginated
	if err := r.client.request(ctx, "GET", "/plans/{plan_code}/applied_rate_cards", r.identifiers(map[string]string{}), mergeQuery(options), nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Create calls POST /plans/{plan_code}/applied_rate_cards.
func (r *PlanAppliedRateCardService) Create(ctx context.Context, input any, options ...Query) (*PlanAppliedRateCardObject, error) {
	var result PlanAppliedRateCard
	if err := r.client.request(ctx, "POST", "/plans/{plan_code}/applied_rate_cards", r.identifiers(map[string]string{}), mergeQuery(options), map[string]any{"applied_rate_card": input}, &result); err != nil {
		return nil, err
	}
	return result.AppliedRateCard, nil
}

// Get calls GET /plans/{plan_code}/applied_rate_cards/{code}.
func (r *PlanAppliedRateCardService) Get(ctx context.Context, code string, options ...Query) (*PlanAppliedRateCardObject, error) {
	var result PlanAppliedRateCard
	if err := r.client.request(ctx, "GET", "/plans/{plan_code}/applied_rate_cards/{code}", r.identifiers(map[string]string{"code": code}), mergeQuery(options), nil, &result); err != nil {
		return nil, err
	}
	return result.AppliedRateCard, nil
}

// Update calls PUT /plans/{plan_code}/applied_rate_cards/{code}.
func (r *PlanAppliedRateCardService) Update(ctx context.Context, input any, code string, options ...Query) (*PlanAppliedRateCardObject, error) {
	var result PlanAppliedRateCard
	if err := r.client.request(ctx, "PUT", "/plans/{plan_code}/applied_rate_cards/{code}", r.identifiers(map[string]string{"code": code}), mergeQuery(options), map[string]any{"applied_rate_card": input}, &result); err != nil {
		return nil, err
	}
	return result.AppliedRateCard, nil
}

// Patch calls PATCH /plans/{plan_code}/applied_rate_cards/{code}.
func (r *PlanAppliedRateCardService) Patch(ctx context.Context, input any, code string, options ...Query) (*PlanAppliedRateCardObject, error) {
	var result PlanAppliedRateCard
	if err := r.client.request(ctx, "PATCH", "/plans/{plan_code}/applied_rate_cards/{code}", r.identifiers(map[string]string{"code": code}), mergeQuery(options), map[string]any{"applied_rate_card": input}, &result); err != nil {
		return nil, err
	}
	return result.AppliedRateCard, nil
}

// Delete calls DELETE /plans/{plan_code}/applied_rate_cards/{code}.
func (r *PlanAppliedRateCardService) Delete(ctx context.Context, code string, options ...Query) (*PlanAppliedRateCardObject, error) {
	var result PlanAppliedRateCard
	if err := r.client.request(ctx, "DELETE", "/plans/{plan_code}/applied_rate_cards/{code}", r.identifiers(map[string]string{"code": code}), mergeQuery(options), nil, &result); err != nil {
		return nil, err
	}
	return result.AppliedRateCard, nil
}

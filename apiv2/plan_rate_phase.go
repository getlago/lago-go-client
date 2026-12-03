// Code generated from Lago OpenAPI 7991669dbcb1b97b6fa841b1e8114efe97d0a9b3; DO NOT EDIT.

package apiv2

import "context"

type PlanRatePhaseService struct{ resource }

// GetList calls GET /plans/{plan_code}/applied_rate_cards/{applied_rate_card_code}/rate_phases.
func (r *PlanRatePhaseService) GetList(ctx context.Context, options ...Query) (*PlanRatePhasesCollection, error) {
	var result PlanRatePhasesCollection
	if err := r.client.request(ctx, "GET", "/plans/{plan_code}/applied_rate_cards/{applied_rate_card_code}/rate_phases", r.identifiers(map[string]string{}), mergeQuery(options), nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Create calls POST /plans/{plan_code}/applied_rate_cards/{applied_rate_card_code}/rate_phases.
func (r *PlanRatePhaseService) Create(ctx context.Context, input *RatePhaseCreate, options ...Query) (*RatePhaseObject, error) {
	var result PlanRatePhase
	if err := r.client.request(ctx, "POST", "/plans/{plan_code}/applied_rate_cards/{applied_rate_card_code}/rate_phases", r.identifiers(map[string]string{}), mergeQuery(options), map[string]any{"rate_phase": input}, &result); err != nil {
		return nil, err
	}
	return result.RatePhase, nil
}

// Update calls PUT /plans/{plan_code}/applied_rate_cards/{applied_rate_card_code}/rate_phases/{code}.
func (r *PlanRatePhaseService) Update(ctx context.Context, input *RatePhaseUpdate, code string, options ...Query) (*RatePhaseObject, error) {
	var result PlanRatePhase
	if err := r.client.request(ctx, "PUT", "/plans/{plan_code}/applied_rate_cards/{applied_rate_card_code}/rate_phases/{code}", r.identifiers(map[string]string{"code": code}), mergeQuery(options), map[string]any{"rate_phase": input}, &result); err != nil {
		return nil, err
	}
	return result.RatePhase, nil
}

// Patch calls PATCH /plans/{plan_code}/applied_rate_cards/{applied_rate_card_code}/rate_phases/{code}.
func (r *PlanRatePhaseService) Patch(ctx context.Context, input *RatePhaseUpdate, code string, options ...Query) (*RatePhaseObject, error) {
	var result PlanRatePhase
	if err := r.client.request(ctx, "PATCH", "/plans/{plan_code}/applied_rate_cards/{applied_rate_card_code}/rate_phases/{code}", r.identifiers(map[string]string{"code": code}), mergeQuery(options), map[string]any{"rate_phase": input}, &result); err != nil {
		return nil, err
	}
	return result.RatePhase, nil
}

// Delete calls DELETE /plans/{plan_code}/applied_rate_cards/{applied_rate_card_code}/rate_phases/{code}.
func (r *PlanRatePhaseService) Delete(ctx context.Context, code string, options ...Query) (*RatePhaseObject, error) {
	var result PlanRatePhase
	if err := r.client.request(ctx, "DELETE", "/plans/{plan_code}/applied_rate_cards/{applied_rate_card_code}/rate_phases/{code}", r.identifiers(map[string]string{"code": code}), mergeQuery(options), nil, &result); err != nil {
		return nil, err
	}
	return result.RatePhase, nil
}

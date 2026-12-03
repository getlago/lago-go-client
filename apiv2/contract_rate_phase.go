// Code generated from Lago OpenAPI 7991669dbcb1b97b6fa841b1e8114efe97d0a9b3; DO NOT EDIT.

package apiv2

import "context"

type ContractRatePhaseService struct{ resource }

// GetList calls GET /contracts/{contract_external_id}/applied_rate_cards/{applied_rate_card_code}/rate_phases.
func (r *ContractRatePhaseService) GetList(ctx context.Context, options ...Query) (*ContractRatePhasesCollection, error) {
	var result ContractRatePhasesCollection
	if err := r.client.request(ctx, "GET", "/contracts/{contract_external_id}/applied_rate_cards/{applied_rate_card_code}/rate_phases", r.identifiers(map[string]string{}), mergeQuery(options), nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Create calls POST /contracts/{contract_external_id}/applied_rate_cards/{applied_rate_card_code}/rate_phases.
func (r *ContractRatePhaseService) Create(ctx context.Context, input *RatePhaseCreate, options ...Query) (*RatePhaseObject, error) {
	var result ContractRatePhase
	if err := r.client.request(ctx, "POST", "/contracts/{contract_external_id}/applied_rate_cards/{applied_rate_card_code}/rate_phases", r.identifiers(map[string]string{}), mergeQuery(options), map[string]any{"rate_phase": input}, &result); err != nil {
		return nil, err
	}
	return result.RatePhase, nil
}

// Update calls PUT /contracts/{contract_external_id}/applied_rate_cards/{applied_rate_card_code}/rate_phases/{code}.
func (r *ContractRatePhaseService) Update(ctx context.Context, input *RatePhaseUpdate, code string, options ...Query) (*RatePhaseObject, error) {
	var result ContractRatePhase
	if err := r.client.request(ctx, "PUT", "/contracts/{contract_external_id}/applied_rate_cards/{applied_rate_card_code}/rate_phases/{code}", r.identifiers(map[string]string{"code": code}), mergeQuery(options), map[string]any{"rate_phase": input}, &result); err != nil {
		return nil, err
	}
	return result.RatePhase, nil
}

// Patch calls PATCH /contracts/{contract_external_id}/applied_rate_cards/{applied_rate_card_code}/rate_phases/{code}.
func (r *ContractRatePhaseService) Patch(ctx context.Context, input *RatePhaseUpdate, code string, options ...Query) (*RatePhaseObject, error) {
	var result ContractRatePhase
	if err := r.client.request(ctx, "PATCH", "/contracts/{contract_external_id}/applied_rate_cards/{applied_rate_card_code}/rate_phases/{code}", r.identifiers(map[string]string{"code": code}), mergeQuery(options), map[string]any{"rate_phase": input}, &result); err != nil {
		return nil, err
	}
	return result.RatePhase, nil
}

// Delete calls DELETE /contracts/{contract_external_id}/applied_rate_cards/{applied_rate_card_code}/rate_phases/{code}.
func (r *ContractRatePhaseService) Delete(ctx context.Context, code string, options ...Query) (*RatePhaseObject, error) {
	var result ContractRatePhase
	if err := r.client.request(ctx, "DELETE", "/contracts/{contract_external_id}/applied_rate_cards/{applied_rate_card_code}/rate_phases/{code}", r.identifiers(map[string]string{"code": code}), mergeQuery(options), nil, &result); err != nil {
		return nil, err
	}
	return result.RatePhase, nil
}

// Code generated from Lago OpenAPI 7991669dbcb1b97b6fa841b1e8114efe97d0a9b3; DO NOT EDIT.

package apiv2

import "context"

type ContractAppliedRateCardService struct{ resource }

// GetList calls GET /contracts/{contract_external_id}/applied_rate_cards.
func (r *ContractAppliedRateCardService) GetList(ctx context.Context, options ...Query) (*ContractAppliedRateCardsPaginated, error) {
	var result ContractAppliedRateCardsPaginated
	if err := r.client.request(ctx, "GET", "/contracts/{contract_external_id}/applied_rate_cards", r.identifiers(map[string]string{}), mergeQuery(options), nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Create calls POST /contracts/{contract_external_id}/applied_rate_cards.
func (r *ContractAppliedRateCardService) Create(ctx context.Context, input *ContractAppliedRateCardCreate, options ...Query) (*ContractAppliedRateCardObject, error) {
	var result ContractAppliedRateCard
	if err := r.client.request(ctx, "POST", "/contracts/{contract_external_id}/applied_rate_cards", r.identifiers(map[string]string{}), mergeQuery(options), map[string]any{"applied_rate_card": input}, &result); err != nil {
		return nil, err
	}
	return result.AppliedRateCard, nil
}

// Get calls GET /contracts/{contract_external_id}/applied_rate_cards/{code}.
func (r *ContractAppliedRateCardService) Get(ctx context.Context, code string, options ...Query) (*ContractAppliedRateCardObject, error) {
	var result ContractAppliedRateCard
	if err := r.client.request(ctx, "GET", "/contracts/{contract_external_id}/applied_rate_cards/{code}", r.identifiers(map[string]string{"code": code}), mergeQuery(options), nil, &result); err != nil {
		return nil, err
	}
	return result.AppliedRateCard, nil
}

// Update calls PUT /contracts/{contract_external_id}/applied_rate_cards/{code}.
func (r *ContractAppliedRateCardService) Update(ctx context.Context, input *ContractAppliedRateCardUpdate, code string, options ...Query) (*ContractAppliedRateCardObject, error) {
	var result ContractAppliedRateCard
	if err := r.client.request(ctx, "PUT", "/contracts/{contract_external_id}/applied_rate_cards/{code}", r.identifiers(map[string]string{"code": code}), mergeQuery(options), map[string]any{"applied_rate_card": input}, &result); err != nil {
		return nil, err
	}
	return result.AppliedRateCard, nil
}

// Patch calls PATCH /contracts/{contract_external_id}/applied_rate_cards/{code}.
func (r *ContractAppliedRateCardService) Patch(ctx context.Context, input *ContractAppliedRateCardUpdate, code string, options ...Query) (*ContractAppliedRateCardObject, error) {
	var result ContractAppliedRateCard
	if err := r.client.request(ctx, "PATCH", "/contracts/{contract_external_id}/applied_rate_cards/{code}", r.identifiers(map[string]string{"code": code}), mergeQuery(options), map[string]any{"applied_rate_card": input}, &result); err != nil {
		return nil, err
	}
	return result.AppliedRateCard, nil
}

// Delete calls DELETE /contracts/{contract_external_id}/applied_rate_cards/{code}.
func (r *ContractAppliedRateCardService) Delete(ctx context.Context, code string, options ...Query) (*ContractAppliedRateCardObject, error) {
	var result ContractAppliedRateCard
	if err := r.client.request(ctx, "DELETE", "/contracts/{contract_external_id}/applied_rate_cards/{code}", r.identifiers(map[string]string{"code": code}), mergeQuery(options), nil, &result); err != nil {
		return nil, err
	}
	return result.AppliedRateCard, nil
}

// Code generated from Lago OpenAPI 7991669dbcb1b97b6fa841b1e8114efe97d0a9b3; DO NOT EDIT.

package apiv2

import "context"

type ContractService struct{ resource }

// GetList calls GET /contracts.
func (r *ContractService) GetList(ctx context.Context, options ...Query) (*ContractsPaginated, error) {
	var result ContractsPaginated
	if err := r.client.request(ctx, "GET", "/contracts", r.identifiers(map[string]string{}), mergeQuery(options), nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Create calls POST /contracts.
func (r *ContractService) Create(ctx context.Context, input *ContractCreate, options ...Query) (*ContractObject, error) {
	var result Contract
	if err := r.client.request(ctx, "POST", "/contracts", r.identifiers(map[string]string{}), mergeQuery(options), map[string]any{"contract": input}, &result); err != nil {
		return nil, err
	}
	return result.Contract, nil
}

// Get calls GET /contracts/{external_id}.
func (r *ContractService) Get(ctx context.Context, externalID string, options ...Query) (*ContractObject, error) {
	var result Contract
	if err := r.client.request(ctx, "GET", "/contracts/{external_id}", r.identifiers(map[string]string{"external_id": externalID}), mergeQuery(options), nil, &result); err != nil {
		return nil, err
	}
	return result.Contract, nil
}

// Update calls PUT /contracts/{external_id}.
func (r *ContractService) Update(ctx context.Context, input *ContractUpdate, externalID string, options ...Query) (*ContractObject, error) {
	var result Contract
	if err := r.client.request(ctx, "PUT", "/contracts/{external_id}", r.identifiers(map[string]string{"external_id": externalID}), mergeQuery(options), map[string]any{"contract": input}, &result); err != nil {
		return nil, err
	}
	return result.Contract, nil
}

// Patch calls PATCH /contracts/{external_id}.
func (r *ContractService) Patch(ctx context.Context, input *ContractUpdate, externalID string, options ...Query) (*ContractObject, error) {
	var result Contract
	if err := r.client.request(ctx, "PATCH", "/contracts/{external_id}", r.identifiers(map[string]string{"external_id": externalID}), mergeQuery(options), map[string]any{"contract": input}, &result); err != nil {
		return nil, err
	}
	return result.Contract, nil
}

// Delete calls DELETE /contracts/{external_id}.
func (r *ContractService) Delete(ctx context.Context, externalID string, options ...Query) (*ContractObject, error) {
	var result Contract
	if err := r.client.request(ctx, "DELETE", "/contracts/{external_id}", r.identifiers(map[string]string{"external_id": externalID}), mergeQuery(options), nil, &result); err != nil {
		return nil, err
	}
	return result.Contract, nil
}

// Publish calls POST /contracts/{external_id}/publish.
func (r *ContractService) Publish(ctx context.Context, externalID string, options ...Query) (*ContractObject, error) {
	var result Contract
	if err := r.client.request(ctx, "POST", "/contracts/{external_id}/publish", r.identifiers(map[string]string{"external_id": externalID}), mergeQuery(options), nil, &result); err != nil {
		return nil, err
	}
	return result.Contract, nil
}

// CurrentUsage calls GET /contracts/{external_id}/current_usage.
func (r *ContractService) CurrentUsage(ctx context.Context, externalID string, options ...Query) (*ContractUsageObject, error) {
	var result ContractUsage
	if err := r.client.request(ctx, "GET", "/contracts/{external_id}/current_usage", r.identifiers(map[string]string{"external_id": externalID}), mergeQuery(options), nil, &result); err != nil {
		return nil, err
	}
	return result.CurrentUsage, nil
}

// Code generated from Lago OpenAPI 7991669dbcb1b97b6fa841b1e8114efe97d0a9b3; DO NOT EDIT.

package apiv2

import "context"

type ContractAlertService struct{ resource }

// GetList calls GET /contracts/{contract_external_id}/alerts.
func (r *ContractAlertService) GetList(ctx context.Context, options ...Query) (*ContractAlertsPaginated, error) {
	var result ContractAlertsPaginated
	if err := r.client.request(ctx, "GET", "/contracts/{contract_external_id}/alerts", r.identifiers(map[string]string{}), mergeQuery(options), nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Create calls POST /contracts/{contract_external_id}/alerts.
func (r *ContractAlertService) Create(ctx context.Context, input *ContractAlertCreate, options ...Query) (*ContractAlertObject, error) {
	var result ContractAlert
	if err := r.client.request(ctx, "POST", "/contracts/{contract_external_id}/alerts", r.identifiers(map[string]string{}), mergeQuery(options), map[string]any{"alert": input}, &result); err != nil {
		return nil, err
	}
	return result.Alert, nil
}

// Get calls GET /contracts/{contract_external_id}/alerts/{code}.
func (r *ContractAlertService) Get(ctx context.Context, code string, options ...Query) (*ContractAlertObject, error) {
	var result ContractAlert
	if err := r.client.request(ctx, "GET", "/contracts/{contract_external_id}/alerts/{code}", r.identifiers(map[string]string{"code": code}), mergeQuery(options), nil, &result); err != nil {
		return nil, err
	}
	return result.Alert, nil
}

// Update calls PUT /contracts/{contract_external_id}/alerts/{code}.
func (r *ContractAlertService) Update(ctx context.Context, input *ContractAlertUpdate, code string, options ...Query) (*ContractAlertObject, error) {
	var result ContractAlert
	if err := r.client.request(ctx, "PUT", "/contracts/{contract_external_id}/alerts/{code}", r.identifiers(map[string]string{"code": code}), mergeQuery(options), map[string]any{"alert": input}, &result); err != nil {
		return nil, err
	}
	return result.Alert, nil
}

// Patch calls PATCH /contracts/{contract_external_id}/alerts/{code}.
func (r *ContractAlertService) Patch(ctx context.Context, input *ContractAlertUpdate, code string, options ...Query) (*ContractAlertObject, error) {
	var result ContractAlert
	if err := r.client.request(ctx, "PATCH", "/contracts/{contract_external_id}/alerts/{code}", r.identifiers(map[string]string{"code": code}), mergeQuery(options), map[string]any{"alert": input}, &result); err != nil {
		return nil, err
	}
	return result.Alert, nil
}

// Delete calls DELETE /contracts/{contract_external_id}/alerts/{code}.
func (r *ContractAlertService) Delete(ctx context.Context, code string, options ...Query) (*ContractAlertObject, error) {
	var result ContractAlert
	if err := r.client.request(ctx, "DELETE", "/contracts/{contract_external_id}/alerts/{code}", r.identifiers(map[string]string{"code": code}), mergeQuery(options), nil, &result); err != nil {
		return nil, err
	}
	return result.Alert, nil
}

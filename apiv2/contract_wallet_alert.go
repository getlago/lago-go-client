// Code generated from Lago OpenAPI 7991669dbcb1b97b6fa841b1e8114efe97d0a9b3; DO NOT EDIT.

package apiv2

import "context"

type ContractWalletAlertService struct{ resource }

// GetList calls GET /contracts/{contract_external_id}/wallets/{wallet_code}/alerts.
func (r *ContractWalletAlertService) GetList(ctx context.Context, options ...Query) (*CatalogWalletAlertsCollection, error) {
	var result CatalogWalletAlertsCollection
	if err := r.client.request(ctx, "GET", "/contracts/{contract_external_id}/wallets/{wallet_code}/alerts", r.identifiers(map[string]string{}), mergeQuery(options), nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Create calls POST /contracts/{contract_external_id}/wallets/{wallet_code}/alerts.
func (r *ContractWalletAlertService) Create(ctx context.Context, input *CatalogWalletAlertCreate, options ...Query) (*CatalogWalletAlertObject, error) {
	var result CatalogWalletAlert
	if err := r.client.request(ctx, "POST", "/contracts/{contract_external_id}/wallets/{wallet_code}/alerts", r.identifiers(map[string]string{}), mergeQuery(options), map[string]any{"alert": input}, &result); err != nil {
		return nil, err
	}
	return result.Alert, nil
}

// Get calls GET /contracts/{contract_external_id}/wallets/{wallet_code}/alerts/{code}.
func (r *ContractWalletAlertService) Get(ctx context.Context, code string, options ...Query) (*CatalogWalletAlertObject, error) {
	var result CatalogWalletAlert
	if err := r.client.request(ctx, "GET", "/contracts/{contract_external_id}/wallets/{wallet_code}/alerts/{code}", r.identifiers(map[string]string{"code": code}), mergeQuery(options), nil, &result); err != nil {
		return nil, err
	}
	return result.Alert, nil
}

// Update calls PUT /contracts/{contract_external_id}/wallets/{wallet_code}/alerts/{code}.
func (r *ContractWalletAlertService) Update(ctx context.Context, input *CatalogWalletAlertUpdate, code string, options ...Query) (*CatalogWalletAlertObject, error) {
	var result CatalogWalletAlert
	if err := r.client.request(ctx, "PUT", "/contracts/{contract_external_id}/wallets/{wallet_code}/alerts/{code}", r.identifiers(map[string]string{"code": code}), mergeQuery(options), map[string]any{"alert": input}, &result); err != nil {
		return nil, err
	}
	return result.Alert, nil
}

// Patch calls PATCH /contracts/{contract_external_id}/wallets/{wallet_code}/alerts/{code}.
func (r *ContractWalletAlertService) Patch(ctx context.Context, input *CatalogWalletAlertUpdate, code string, options ...Query) (*CatalogWalletAlertObject, error) {
	var result CatalogWalletAlert
	if err := r.client.request(ctx, "PATCH", "/contracts/{contract_external_id}/wallets/{wallet_code}/alerts/{code}", r.identifiers(map[string]string{"code": code}), mergeQuery(options), map[string]any{"alert": input}, &result); err != nil {
		return nil, err
	}
	return result.Alert, nil
}

// Delete calls DELETE /contracts/{contract_external_id}/wallets/{wallet_code}/alerts/{code}.
func (r *ContractWalletAlertService) Delete(ctx context.Context, code string, options ...Query) (*CatalogWalletAlertObject, error) {
	var result CatalogWalletAlert
	if err := r.client.request(ctx, "DELETE", "/contracts/{contract_external_id}/wallets/{wallet_code}/alerts/{code}", r.identifiers(map[string]string{"code": code}), mergeQuery(options), nil, &result); err != nil {
		return nil, err
	}
	return result.Alert, nil
}

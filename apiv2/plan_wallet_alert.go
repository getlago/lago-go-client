// Code generated from Lago OpenAPI 7991669dbcb1b97b6fa841b1e8114efe97d0a9b3; DO NOT EDIT.

package apiv2

import "context"

type PlanWalletAlertService struct{ resource }

// GetList calls GET /plans/{plan_code}/wallets/{wallet_code}/alerts.
func (r *PlanWalletAlertService) GetList(ctx context.Context, options ...Query) (*CatalogWalletAlertsCollection, error) {
	var result CatalogWalletAlertsCollection
	if err := r.client.request(ctx, "GET", "/plans/{plan_code}/wallets/{wallet_code}/alerts", r.identifiers(map[string]string{}), mergeQuery(options), nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Create calls POST /plans/{plan_code}/wallets/{wallet_code}/alerts.
func (r *PlanWalletAlertService) Create(ctx context.Context, input *CatalogWalletAlertCreate, options ...Query) (*CatalogWalletAlertObject, error) {
	var result CatalogWalletAlert
	if err := r.client.request(ctx, "POST", "/plans/{plan_code}/wallets/{wallet_code}/alerts", r.identifiers(map[string]string{}), mergeQuery(options), map[string]any{"alert": input}, &result); err != nil {
		return nil, err
	}
	return result.Alert, nil
}

// Get calls GET /plans/{plan_code}/wallets/{wallet_code}/alerts/{code}.
func (r *PlanWalletAlertService) Get(ctx context.Context, code string, options ...Query) (*CatalogWalletAlertObject, error) {
	var result CatalogWalletAlert
	if err := r.client.request(ctx, "GET", "/plans/{plan_code}/wallets/{wallet_code}/alerts/{code}", r.identifiers(map[string]string{"code": code}), mergeQuery(options), nil, &result); err != nil {
		return nil, err
	}
	return result.Alert, nil
}

// Update calls PUT /plans/{plan_code}/wallets/{wallet_code}/alerts/{code}.
func (r *PlanWalletAlertService) Update(ctx context.Context, input *CatalogWalletAlertUpdate, code string, options ...Query) (*CatalogWalletAlertObject, error) {
	var result CatalogWalletAlert
	if err := r.client.request(ctx, "PUT", "/plans/{plan_code}/wallets/{wallet_code}/alerts/{code}", r.identifiers(map[string]string{"code": code}), mergeQuery(options), map[string]any{"alert": input}, &result); err != nil {
		return nil, err
	}
	return result.Alert, nil
}

// Patch calls PATCH /plans/{plan_code}/wallets/{wallet_code}/alerts/{code}.
func (r *PlanWalletAlertService) Patch(ctx context.Context, input *CatalogWalletAlertUpdate, code string, options ...Query) (*CatalogWalletAlertObject, error) {
	var result CatalogWalletAlert
	if err := r.client.request(ctx, "PATCH", "/plans/{plan_code}/wallets/{wallet_code}/alerts/{code}", r.identifiers(map[string]string{"code": code}), mergeQuery(options), map[string]any{"alert": input}, &result); err != nil {
		return nil, err
	}
	return result.Alert, nil
}

// Delete calls DELETE /plans/{plan_code}/wallets/{wallet_code}/alerts/{code}.
func (r *PlanWalletAlertService) Delete(ctx context.Context, code string, options ...Query) (*CatalogWalletAlertObject, error) {
	var result CatalogWalletAlert
	if err := r.client.request(ctx, "DELETE", "/plans/{plan_code}/wallets/{wallet_code}/alerts/{code}", r.identifiers(map[string]string{"code": code}), mergeQuery(options), nil, &result); err != nil {
		return nil, err
	}
	return result.Alert, nil
}

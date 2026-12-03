// Code generated from Lago OpenAPI 7991669dbcb1b97b6fa841b1e8114efe97d0a9b3; DO NOT EDIT.

package apiv2

import "context"

type PlanWalletService struct{ resource }

// GetList calls GET /plans/{plan_code}/wallets.
func (r *PlanWalletService) GetList(ctx context.Context, options ...Query) (*PlanWalletsPaginated, error) {
	var result PlanWalletsPaginated
	if err := r.client.request(ctx, "GET", "/plans/{plan_code}/wallets", r.identifiers(map[string]string{}), mergeQuery(options), nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Create calls POST /plans/{plan_code}/wallets.
func (r *PlanWalletService) Create(ctx context.Context, input *PlanWalletCreate, options ...Query) (*PlanWalletObject, error) {
	var result PlanWallet
	if err := r.client.request(ctx, "POST", "/plans/{plan_code}/wallets", r.identifiers(map[string]string{}), mergeQuery(options), map[string]any{"plan_wallet": input}, &result); err != nil {
		return nil, err
	}
	return result.PlanWallet, nil
}

// Get calls GET /plans/{plan_code}/wallets/{code}.
func (r *PlanWalletService) Get(ctx context.Context, code string, options ...Query) (*PlanWalletObject, error) {
	var result PlanWallet
	if err := r.client.request(ctx, "GET", "/plans/{plan_code}/wallets/{code}", r.identifiers(map[string]string{"code": code}), mergeQuery(options), nil, &result); err != nil {
		return nil, err
	}
	return result.PlanWallet, nil
}

// Update calls PUT /plans/{plan_code}/wallets/{code}.
func (r *PlanWalletService) Update(ctx context.Context, input *PlanWalletUpdate, code string, options ...Query) (*PlanWalletObject, error) {
	var result PlanWallet
	if err := r.client.request(ctx, "PUT", "/plans/{plan_code}/wallets/{code}", r.identifiers(map[string]string{"code": code}), mergeQuery(options), map[string]any{"plan_wallet": input}, &result); err != nil {
		return nil, err
	}
	return result.PlanWallet, nil
}

// Patch calls PATCH /plans/{plan_code}/wallets/{code}.
func (r *PlanWalletService) Patch(ctx context.Context, input *PlanWalletUpdate, code string, options ...Query) (*PlanWalletObject, error) {
	var result PlanWallet
	if err := r.client.request(ctx, "PATCH", "/plans/{plan_code}/wallets/{code}", r.identifiers(map[string]string{"code": code}), mergeQuery(options), map[string]any{"plan_wallet": input}, &result); err != nil {
		return nil, err
	}
	return result.PlanWallet, nil
}

// Delete calls DELETE /plans/{plan_code}/wallets/{code}.
func (r *PlanWalletService) Delete(ctx context.Context, code string, options ...Query) (*PlanWalletObject, error) {
	var result PlanWallet
	if err := r.client.request(ctx, "DELETE", "/plans/{plan_code}/wallets/{code}", r.identifiers(map[string]string{"code": code}), mergeQuery(options), nil, &result); err != nil {
		return nil, err
	}
	return result.PlanWallet, nil
}

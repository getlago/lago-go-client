// Code generated from Lago OpenAPI 7991669dbcb1b97b6fa841b1e8114efe97d0a9b3; DO NOT EDIT.

package apiv2

import "context"

type ContractWalletService struct{ resource }

// GetList calls GET /contracts/{contract_external_id}/wallets.
func (r *ContractWalletService) GetList(ctx context.Context, options ...Query) (*ContractWalletsPaginated, error) {
	var result ContractWalletsPaginated
	if err := r.client.request(ctx, "GET", "/contracts/{contract_external_id}/wallets", r.identifiers(map[string]string{}), mergeQuery(options), nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Create calls POST /contracts/{contract_external_id}/wallets.
func (r *ContractWalletService) Create(ctx context.Context, input *ContractWalletCreate, options ...Query) (*ContractWalletObject, error) {
	var result ContractWallet
	if err := r.client.request(ctx, "POST", "/contracts/{contract_external_id}/wallets", r.identifiers(map[string]string{}), mergeQuery(options), map[string]any{"contract_wallet": input}, &result); err != nil {
		return nil, err
	}
	return result.ContractWallet, nil
}

// Get calls GET /contracts/{contract_external_id}/wallets/{code}.
func (r *ContractWalletService) Get(ctx context.Context, code string, options ...Query) (*ContractWalletObject, error) {
	var result ContractWallet
	if err := r.client.request(ctx, "GET", "/contracts/{contract_external_id}/wallets/{code}", r.identifiers(map[string]string{"code": code}), mergeQuery(options), nil, &result); err != nil {
		return nil, err
	}
	return result.ContractWallet, nil
}

// Update calls PUT /contracts/{contract_external_id}/wallets/{code}.
func (r *ContractWalletService) Update(ctx context.Context, input *ContractWalletUpdate, code string, options ...Query) (*ContractWalletObject, error) {
	var result ContractWallet
	if err := r.client.request(ctx, "PUT", "/contracts/{contract_external_id}/wallets/{code}", r.identifiers(map[string]string{"code": code}), mergeQuery(options), map[string]any{"contract_wallet": input}, &result); err != nil {
		return nil, err
	}
	return result.ContractWallet, nil
}

// Patch calls PATCH /contracts/{contract_external_id}/wallets/{code}.
func (r *ContractWalletService) Patch(ctx context.Context, input *ContractWalletUpdate, code string, options ...Query) (*ContractWalletObject, error) {
	var result ContractWallet
	if err := r.client.request(ctx, "PATCH", "/contracts/{contract_external_id}/wallets/{code}", r.identifiers(map[string]string{"code": code}), mergeQuery(options), map[string]any{"contract_wallet": input}, &result); err != nil {
		return nil, err
	}
	return result.ContractWallet, nil
}

// Delete calls DELETE /contracts/{contract_external_id}/wallets/{code}.
func (r *ContractWalletService) Delete(ctx context.Context, code string, options ...Query) (*ContractWalletObject, error) {
	var result ContractWallet
	if err := r.client.request(ctx, "DELETE", "/contracts/{contract_external_id}/wallets/{code}", r.identifiers(map[string]string{"code": code}), mergeQuery(options), nil, &result); err != nil {
		return nil, err
	}
	return result.ContractWallet, nil
}

// Code generated from Lago OpenAPI 7991669dbcb1b97b6fa841b1e8114efe97d0a9b3; DO NOT EDIT.

package apiv2

import "context"

type ContractWalletTransactionService struct{ resource }

// GetList calls GET /contracts/{contract_external_id}/wallets/{wallet_code}/transactions.
func (r *ContractWalletTransactionService) GetList(ctx context.Context, options ...Query) (*ContractWalletTransactionsPaginated, error) {
	var result ContractWalletTransactionsPaginated
	if err := r.client.request(ctx, "GET", "/contracts/{contract_external_id}/wallets/{wallet_code}/transactions", r.identifiers(map[string]string{}), mergeQuery(options), nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Get calls GET /contracts/{contract_external_id}/wallets/{wallet_code}/transactions/{id}.
func (r *ContractWalletTransactionService) Get(ctx context.Context, id string, options ...Query) (*ContractWalletTransactionObject, error) {
	var result ContractWalletTransaction
	if err := r.client.request(ctx, "GET", "/contracts/{contract_external_id}/wallets/{wallet_code}/transactions/{id}", r.identifiers(map[string]string{"id": id}), mergeQuery(options), nil, &result); err != nil {
		return nil, err
	}
	return result.WalletTransaction, nil
}

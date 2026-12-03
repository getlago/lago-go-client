// Code generated from Lago OpenAPI 7991669dbcb1b97b6fa841b1e8114efe97d0a9b3; DO NOT EDIT.

package apiv2

import "context"

type ContractEntitlementService struct{ resource }

// GetList calls GET /contracts/{contract_external_id}/entitlements.
func (r *ContractEntitlementService) GetList(ctx context.Context, options ...Query) (*ContractEntitlementsCollection, error) {
	var result ContractEntitlementsCollection
	if err := r.client.request(ctx, "GET", "/contracts/{contract_external_id}/entitlements", r.identifiers(map[string]string{}), mergeQuery(options), nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Update calls PATCH /contracts/{contract_external_id}/entitlements.
func (r *ContractEntitlementService) Update(ctx context.Context, input *EntitlementsUpdateInput, options ...Query) ([]ContractEntitlementObject, error) {
	var result ContractEntitlementsCollection
	if err := r.client.request(ctx, "PATCH", "/contracts/{contract_external_id}/entitlements", r.identifiers(map[string]string{}), mergeQuery(options), input, &result); err != nil {
		return nil, err
	}
	return result.Entitlements, nil
}

// Delete calls DELETE /contracts/{contract_external_id}/entitlements/{code}.
func (r *ContractEntitlementService) Delete(ctx context.Context, code string, options ...Query) (*ContractEntitlementObject, error) {
	var result ContractEntitlement
	if err := r.client.request(ctx, "DELETE", "/contracts/{contract_external_id}/entitlements/{code}", r.identifiers(map[string]string{"code": code}), mergeQuery(options), nil, &result); err != nil {
		return nil, err
	}
	return result.Entitlement, nil
}

// DeletePrivilege calls DELETE /contracts/{contract_external_id}/entitlements/{code}/privileges/{privilege_code}.
func (r *ContractEntitlementService) DeletePrivilege(ctx context.Context, code string, privilegeCode string, options ...Query) (*ContractEntitlementObject, error) {
	var result ContractEntitlement
	if err := r.client.request(ctx, "DELETE", "/contracts/{contract_external_id}/entitlements/{code}/privileges/{privilege_code}", r.identifiers(map[string]string{"code": code, "privilege_code": privilegeCode}), mergeQuery(options), nil, &result); err != nil {
		return nil, err
	}
	return result.Entitlement, nil
}

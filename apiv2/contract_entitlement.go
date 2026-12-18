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

// Create calls POST /contracts/{contract_external_id}/entitlements.
func (r *ContractEntitlementService) Create(ctx context.Context, input *EntitlementCreate, options ...Query) (*ContractEntitlementObject, error) {
	var result ContractEntitlement
	if err := r.client.request(ctx, "POST", "/contracts/{contract_external_id}/entitlements", r.identifiers(map[string]string{}), mergeQuery(options), map[string]any{"entitlement": input}, &result); err != nil {
		return nil, err
	}
	return result.Entitlement, nil
}

// Get calls GET /contracts/{contract_external_id}/entitlements/{feature_code}.
func (r *ContractEntitlementService) Get(ctx context.Context, featureCode string, options ...Query) (*ContractEntitlementObject, error) {
	var result ContractEntitlement
	if err := r.client.request(ctx, "GET", "/contracts/{contract_external_id}/entitlements/{feature_code}", r.identifiers(map[string]string{"feature_code": featureCode}), mergeQuery(options), nil, &result); err != nil {
		return nil, err
	}
	return result.Entitlement, nil
}

// Delete calls DELETE /contracts/{contract_external_id}/entitlements/{feature_code}.
func (r *ContractEntitlementService) Delete(ctx context.Context, featureCode string, options ...Query) (*ContractEntitlementObject, error) {
	var result ContractEntitlement
	if err := r.client.request(ctx, "DELETE", "/contracts/{contract_external_id}/entitlements/{feature_code}", r.identifiers(map[string]string{"feature_code": featureCode}), mergeQuery(options), nil, &result); err != nil {
		return nil, err
	}
	return result.Entitlement, nil
}

// UpdateValue calls PUT /contracts/{contract_external_id}/entitlements/{feature_code}/values/{privilege_code}.
func (r *ContractEntitlementService) UpdateValue(ctx context.Context, input *ContractEntitlementValueInput, featureCode string, privilegeCode string, options ...Query) (*ContractEntitlementObject, error) {
	var result ContractEntitlement
	if err := r.client.request(ctx, "PUT", "/contracts/{contract_external_id}/entitlements/{feature_code}/values/{privilege_code}", r.identifiers(map[string]string{"feature_code": featureCode, "privilege_code": privilegeCode}), mergeQuery(options), input, &result); err != nil {
		return nil, err
	}
	return result.Entitlement, nil
}

// PatchValue calls PATCH /contracts/{contract_external_id}/entitlements/{feature_code}/values/{privilege_code}.
func (r *ContractEntitlementService) PatchValue(ctx context.Context, input *ContractEntitlementValueInput, featureCode string, privilegeCode string, options ...Query) (*ContractEntitlementObject, error) {
	var result ContractEntitlement
	if err := r.client.request(ctx, "PATCH", "/contracts/{contract_external_id}/entitlements/{feature_code}/values/{privilege_code}", r.identifiers(map[string]string{"feature_code": featureCode, "privilege_code": privilegeCode}), mergeQuery(options), input, &result); err != nil {
		return nil, err
	}
	return result.Entitlement, nil
}

// DeleteValue calls DELETE /contracts/{contract_external_id}/entitlements/{feature_code}/values/{privilege_code}.
func (r *ContractEntitlementService) DeleteValue(ctx context.Context, featureCode string, privilegeCode string, options ...Query) (*ContractEntitlementObject, error) {
	var result ContractEntitlement
	if err := r.client.request(ctx, "DELETE", "/contracts/{contract_external_id}/entitlements/{feature_code}/values/{privilege_code}", r.identifiers(map[string]string{"feature_code": featureCode, "privilege_code": privilegeCode}), mergeQuery(options), nil, &result); err != nil {
		return nil, err
	}
	return result.Entitlement, nil
}

// DeletePrivilege removes the value of one privilege from the entitlement.
//
// Deprecated: Use DeleteValue instead.
func (r *ContractEntitlementService) DeletePrivilege(ctx context.Context, featureCode string, privilegeCode string, options ...Query) (*ContractEntitlementObject, error) {
	return r.DeleteValue(ctx, featureCode, privilegeCode, options...)
}

// Update calls PATCH /contracts/{contract_external_id}/entitlements with the whole entitlement map.
//
// Deprecated: The API no longer serves this route. Use Create, UpdateValue, PatchValue, DeleteValue or Delete instead.
func (r *ContractEntitlementService) Update(ctx context.Context, input *EntitlementsUpdateInput, options ...Query) ([]ContractEntitlementObject, error) {
	var result ContractEntitlementsCollection
	if err := r.client.request(ctx, "PATCH", "/contracts/{contract_external_id}/entitlements", r.identifiers(map[string]string{}), mergeQuery(options), input, &result); err != nil {
		return nil, err
	}
	return result.Entitlements, nil
}

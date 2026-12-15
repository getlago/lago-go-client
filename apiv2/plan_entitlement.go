// Code generated from Lago OpenAPI 7991669dbcb1b97b6fa841b1e8114efe97d0a9b3; DO NOT EDIT.

package apiv2

import "context"

type PlanEntitlementService struct{ resource }

// GetList calls GET /plans/{plan_code}/entitlements.
func (r *PlanEntitlementService) GetList(ctx context.Context, options ...Query) (*PlanEntitlementsCollection, error) {
	var result PlanEntitlementsCollection
	if err := r.client.request(ctx, "GET", "/plans/{plan_code}/entitlements", r.identifiers(map[string]string{}), mergeQuery(options), nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Create calls POST /plans/{plan_code}/entitlements.
func (r *PlanEntitlementService) Create(ctx context.Context, input *EntitlementCreate, options ...Query) (*PlanEntitlementObject, error) {
	var result PlanEntitlement
	if err := r.client.request(ctx, "POST", "/plans/{plan_code}/entitlements", r.identifiers(map[string]string{}), mergeQuery(options), map[string]any{"entitlement": input}, &result); err != nil {
		return nil, err
	}
	return result.PlanEntitlement, nil
}

// Get calls GET /plans/{plan_code}/entitlements/{feature_code}.
func (r *PlanEntitlementService) Get(ctx context.Context, featureCode string, options ...Query) (*PlanEntitlementObject, error) {
	var result PlanEntitlement
	if err := r.client.request(ctx, "GET", "/plans/{plan_code}/entitlements/{feature_code}", r.identifiers(map[string]string{"feature_code": featureCode}), mergeQuery(options), nil, &result); err != nil {
		return nil, err
	}
	return result.PlanEntitlement, nil
}

// Delete calls DELETE /plans/{plan_code}/entitlements/{feature_code}.
func (r *PlanEntitlementService) Delete(ctx context.Context, featureCode string, options ...Query) (*PlanEntitlementObject, error) {
	var result PlanEntitlement
	if err := r.client.request(ctx, "DELETE", "/plans/{plan_code}/entitlements/{feature_code}", r.identifiers(map[string]string{"feature_code": featureCode}), mergeQuery(options), nil, &result); err != nil {
		return nil, err
	}
	return result.PlanEntitlement, nil
}

// UpdateValue calls PUT /plans/{plan_code}/entitlements/{feature_code}/values/{privilege_code}.
func (r *PlanEntitlementService) UpdateValue(ctx context.Context, input *PlanEntitlementValueInput, featureCode string, privilegeCode string, options ...Query) (*PlanEntitlementObject, error) {
	var result PlanEntitlement
	if err := r.client.request(ctx, "PUT", "/plans/{plan_code}/entitlements/{feature_code}/values/{privilege_code}", r.identifiers(map[string]string{"feature_code": featureCode, "privilege_code": privilegeCode}), mergeQuery(options), input, &result); err != nil {
		return nil, err
	}
	return result.PlanEntitlement, nil
}

// PatchValue calls PATCH /plans/{plan_code}/entitlements/{feature_code}/values/{privilege_code}.
func (r *PlanEntitlementService) PatchValue(ctx context.Context, input *PlanEntitlementValueInput, featureCode string, privilegeCode string, options ...Query) (*PlanEntitlementObject, error) {
	var result PlanEntitlement
	if err := r.client.request(ctx, "PATCH", "/plans/{plan_code}/entitlements/{feature_code}/values/{privilege_code}", r.identifiers(map[string]string{"feature_code": featureCode, "privilege_code": privilegeCode}), mergeQuery(options), input, &result); err != nil {
		return nil, err
	}
	return result.PlanEntitlement, nil
}

// DeleteValue calls DELETE /plans/{plan_code}/entitlements/{feature_code}/values/{privilege_code}.
func (r *PlanEntitlementService) DeleteValue(ctx context.Context, featureCode string, privilegeCode string, options ...Query) (*PlanEntitlementObject, error) {
	var result PlanEntitlement
	if err := r.client.request(ctx, "DELETE", "/plans/{plan_code}/entitlements/{feature_code}/values/{privilege_code}", r.identifiers(map[string]string{"feature_code": featureCode, "privilege_code": privilegeCode}), mergeQuery(options), nil, &result); err != nil {
		return nil, err
	}
	return result.PlanEntitlement, nil
}

// DeletePrivilege removes the value of one privilege from the entitlement.
//
// Deprecated: Use DeleteValue instead.
func (r *PlanEntitlementService) DeletePrivilege(ctx context.Context, featureCode string, privilegeCode string, options ...Query) (*PlanEntitlementObject, error) {
	return r.DeleteValue(ctx, featureCode, privilegeCode, options...)
}

// Replace calls POST /plans/{plan_code}/entitlements with the whole entitlement map.
//
// Deprecated: The API no longer serves this route. Use Create, UpdateValue, PatchValue, DeleteValue or Delete instead.
func (r *PlanEntitlementService) Replace(ctx context.Context, input *EntitlementsUpdateInput, options ...Query) ([]PlanEntitlementObject, error) {
	var result PlanEntitlementsCollection
	if err := r.client.request(ctx, "POST", "/plans/{plan_code}/entitlements", r.identifiers(map[string]string{}), mergeQuery(options), input, &result); err != nil {
		return nil, err
	}
	return result.PlanEntitlements, nil
}

// Update calls PATCH /plans/{plan_code}/entitlements with the whole entitlement map.
//
// Deprecated: The API no longer serves this route. Use Create, UpdateValue, PatchValue, DeleteValue or Delete instead.
func (r *PlanEntitlementService) Update(ctx context.Context, input *EntitlementsUpdateInput, options ...Query) ([]PlanEntitlementObject, error) {
	var result PlanEntitlementsCollection
	if err := r.client.request(ctx, "PATCH", "/plans/{plan_code}/entitlements", r.identifiers(map[string]string{}), mergeQuery(options), input, &result); err != nil {
		return nil, err
	}
	return result.PlanEntitlements, nil
}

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

// Replace calls POST /plans/{plan_code}/entitlements.
func (r *PlanEntitlementService) Replace(ctx context.Context, input *EntitlementsUpdateInput, options ...Query) ([]PlanEntitlementObject, error) {
	var result PlanEntitlementsCollection
	if err := r.client.request(ctx, "POST", "/plans/{plan_code}/entitlements", r.identifiers(map[string]string{}), mergeQuery(options), input, &result); err != nil {
		return nil, err
	}
	return result.PlanEntitlements, nil
}

// Update calls PATCH /plans/{plan_code}/entitlements.
func (r *PlanEntitlementService) Update(ctx context.Context, input *EntitlementsUpdateInput, options ...Query) ([]PlanEntitlementObject, error) {
	var result PlanEntitlementsCollection
	if err := r.client.request(ctx, "PATCH", "/plans/{plan_code}/entitlements", r.identifiers(map[string]string{}), mergeQuery(options), input, &result); err != nil {
		return nil, err
	}
	return result.PlanEntitlements, nil
}

// Get calls GET /plans/{plan_code}/entitlements/{code}.
func (r *PlanEntitlementService) Get(ctx context.Context, code string, options ...Query) (*PlanEntitlementObject, error) {
	var result PlanEntitlement
	if err := r.client.request(ctx, "GET", "/plans/{plan_code}/entitlements/{code}", r.identifiers(map[string]string{"code": code}), mergeQuery(options), nil, &result); err != nil {
		return nil, err
	}
	return result.PlanEntitlement, nil
}

// Delete calls DELETE /plans/{plan_code}/entitlements/{code}.
func (r *PlanEntitlementService) Delete(ctx context.Context, code string, options ...Query) (*PlanEntitlementObject, error) {
	var result PlanEntitlement
	if err := r.client.request(ctx, "DELETE", "/plans/{plan_code}/entitlements/{code}", r.identifiers(map[string]string{"code": code}), mergeQuery(options), nil, &result); err != nil {
		return nil, err
	}
	return result.PlanEntitlement, nil
}

// DeletePrivilege calls DELETE /plans/{plan_code}/entitlements/{code}/privileges/{privilege_code}.
func (r *PlanEntitlementService) DeletePrivilege(ctx context.Context, code string, privilegeCode string, options ...Query) (*PlanEntitlementObject, error) {
	var result PlanEntitlement
	if err := r.client.request(ctx, "DELETE", "/plans/{plan_code}/entitlements/{code}/privileges/{privilege_code}", r.identifiers(map[string]string{"code": code, "privilege_code": privilegeCode}), mergeQuery(options), nil, &result); err != nil {
		return nil, err
	}
	return result.PlanEntitlement, nil
}

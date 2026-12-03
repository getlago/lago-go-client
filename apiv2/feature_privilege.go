// Code generated from Lago OpenAPI 7991669dbcb1b97b6fa841b1e8114efe97d0a9b3; DO NOT EDIT.

package apiv2

import "context"

type FeaturePrivilegeService struct{ resource }

// GetList calls GET /features/{feature_code}/privileges.
func (r *FeaturePrivilegeService) GetList(ctx context.Context, options ...Query) (*FeaturePrivilegesCollection, error) {
	var result FeaturePrivilegesCollection
	if err := r.client.request(ctx, "GET", "/features/{feature_code}/privileges", r.identifiers(map[string]string{}), mergeQuery(options), nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Create calls POST /features/{feature_code}/privileges.
func (r *FeaturePrivilegeService) Create(ctx context.Context, input *FeaturePrivilegeCreate, options ...Query) (*FeaturePrivilegeObject, error) {
	var result FeaturePrivilege
	if err := r.client.request(ctx, "POST", "/features/{feature_code}/privileges", r.identifiers(map[string]string{}), mergeQuery(options), map[string]any{"privilege": input}, &result); err != nil {
		return nil, err
	}
	return result.Privilege, nil
}

// Get calls GET /features/{feature_code}/privileges/{code}.
func (r *FeaturePrivilegeService) Get(ctx context.Context, code string, options ...Query) (*FeaturePrivilegeObject, error) {
	var result FeaturePrivilege
	if err := r.client.request(ctx, "GET", "/features/{feature_code}/privileges/{code}", r.identifiers(map[string]string{"code": code}), mergeQuery(options), nil, &result); err != nil {
		return nil, err
	}
	return result.Privilege, nil
}

// Update calls PUT /features/{feature_code}/privileges/{code}.
func (r *FeaturePrivilegeService) Update(ctx context.Context, input *FeaturePrivilegeUpdate, code string, options ...Query) (*FeaturePrivilegeObject, error) {
	var result FeaturePrivilege
	if err := r.client.request(ctx, "PUT", "/features/{feature_code}/privileges/{code}", r.identifiers(map[string]string{"code": code}), mergeQuery(options), map[string]any{"privilege": input}, &result); err != nil {
		return nil, err
	}
	return result.Privilege, nil
}

// Patch calls PATCH /features/{feature_code}/privileges/{code}.
func (r *FeaturePrivilegeService) Patch(ctx context.Context, input *FeaturePrivilegeUpdate, code string, options ...Query) (*FeaturePrivilegeObject, error) {
	var result FeaturePrivilege
	if err := r.client.request(ctx, "PATCH", "/features/{feature_code}/privileges/{code}", r.identifiers(map[string]string{"code": code}), mergeQuery(options), map[string]any{"privilege": input}, &result); err != nil {
		return nil, err
	}
	return result.Privilege, nil
}

// Delete calls DELETE /features/{feature_code}/privileges/{code}.
func (r *FeaturePrivilegeService) Delete(ctx context.Context, code string, options ...Query) (*FeaturePrivilegeObject, error) {
	var result FeaturePrivilege
	if err := r.client.request(ctx, "DELETE", "/features/{feature_code}/privileges/{code}", r.identifiers(map[string]string{"code": code}), mergeQuery(options), nil, &result); err != nil {
		return nil, err
	}
	return result.Privilege, nil
}

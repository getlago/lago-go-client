// Code generated from Lago OpenAPI 7991669dbcb1b97b6fa841b1e8114efe97d0a9b3; DO NOT EDIT.

package apiv2

import "context"

type FeatureService struct{ resource }

// GetList calls GET /features.
func (r *FeatureService) GetList(ctx context.Context, options ...Query) (*FeaturesPaginated, error) {
	var result FeaturesPaginated
	if err := r.client.request(ctx, "GET", "/features", r.identifiers(map[string]string{}), mergeQuery(options), nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Create calls POST /features.
func (r *FeatureService) Create(ctx context.Context, input *FeatureCreate, options ...Query) (*FeatureObject, error) {
	var result Feature
	if err := r.client.request(ctx, "POST", "/features", r.identifiers(map[string]string{}), mergeQuery(options), map[string]any{"feature": input}, &result); err != nil {
		return nil, err
	}
	return result.Feature, nil
}

// Get calls GET /features/{code}.
func (r *FeatureService) Get(ctx context.Context, code string, options ...Query) (*FeatureObject, error) {
	var result Feature
	if err := r.client.request(ctx, "GET", "/features/{code}", r.identifiers(map[string]string{"code": code}), mergeQuery(options), nil, &result); err != nil {
		return nil, err
	}
	return result.Feature, nil
}

// Update calls PUT /features/{code}.
func (r *FeatureService) Update(ctx context.Context, input *FeatureUpdate, code string, options ...Query) (*FeatureObject, error) {
	var result Feature
	if err := r.client.request(ctx, "PUT", "/features/{code}", r.identifiers(map[string]string{"code": code}), mergeQuery(options), map[string]any{"feature": input}, &result); err != nil {
		return nil, err
	}
	return result.Feature, nil
}

// Patch calls PATCH /features/{code}.
func (r *FeatureService) Patch(ctx context.Context, input *FeatureUpdate, code string, options ...Query) (*FeatureObject, error) {
	var result Feature
	if err := r.client.request(ctx, "PATCH", "/features/{code}", r.identifiers(map[string]string{"code": code}), mergeQuery(options), map[string]any{"feature": input}, &result); err != nil {
		return nil, err
	}
	return result.Feature, nil
}

// Delete calls DELETE /features/{code}.
func (r *FeatureService) Delete(ctx context.Context, code string, options ...Query) (*FeatureObject, error) {
	var result Feature
	if err := r.client.request(ctx, "DELETE", "/features/{code}", r.identifiers(map[string]string{"code": code}), mergeQuery(options), nil, &result); err != nil {
		return nil, err
	}
	return result.Feature, nil
}

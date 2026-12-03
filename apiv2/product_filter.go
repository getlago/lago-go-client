// Code generated from Lago OpenAPI 7991669dbcb1b97b6fa841b1e8114efe97d0a9b3; DO NOT EDIT.

package apiv2

import "context"

type ProductFilterService struct{ resource }

// GetList calls GET /products/{product_code}/filters.
func (r *ProductFilterService) GetList(ctx context.Context, options ...Query) (*ProductFiltersPaginated, error) {
	var result ProductFiltersPaginated
	if err := r.client.request(ctx, "GET", "/products/{product_code}/filters", r.identifiers(map[string]string{}), mergeQuery(options), nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Create calls POST /products/{product_code}/filters.
func (r *ProductFilterService) Create(ctx context.Context, input *ProductFilterCreate, options ...Query) (*ProductFilterObject, error) {
	var result ProductFilter
	if err := r.client.request(ctx, "POST", "/products/{product_code}/filters", r.identifiers(map[string]string{}), mergeQuery(options), map[string]any{"filter": input}, &result); err != nil {
		return nil, err
	}
	return result.Filter, nil
}

// Get calls GET /products/{product_code}/filters/{code}.
func (r *ProductFilterService) Get(ctx context.Context, code string, options ...Query) (*ProductFilterObject, error) {
	var result ProductFilter
	if err := r.client.request(ctx, "GET", "/products/{product_code}/filters/{code}", r.identifiers(map[string]string{"code": code}), mergeQuery(options), nil, &result); err != nil {
		return nil, err
	}
	return result.Filter, nil
}

// Update calls PUT /products/{product_code}/filters/{code}.
func (r *ProductFilterService) Update(ctx context.Context, input *ProductFilterUpdate, code string, options ...Query) (*ProductFilterObject, error) {
	var result ProductFilter
	if err := r.client.request(ctx, "PUT", "/products/{product_code}/filters/{code}", r.identifiers(map[string]string{"code": code}), mergeQuery(options), map[string]any{"filter": input}, &result); err != nil {
		return nil, err
	}
	return result.Filter, nil
}

// Patch calls PATCH /products/{product_code}/filters/{code}.
func (r *ProductFilterService) Patch(ctx context.Context, input *ProductFilterUpdate, code string, options ...Query) (*ProductFilterObject, error) {
	var result ProductFilter
	if err := r.client.request(ctx, "PATCH", "/products/{product_code}/filters/{code}", r.identifiers(map[string]string{"code": code}), mergeQuery(options), map[string]any{"filter": input}, &result); err != nil {
		return nil, err
	}
	return result.Filter, nil
}

// Delete calls DELETE /products/{product_code}/filters/{code}.
func (r *ProductFilterService) Delete(ctx context.Context, code string, options ...Query) (*ProductFilterObject, error) {
	var result ProductFilter
	if err := r.client.request(ctx, "DELETE", "/products/{product_code}/filters/{code}", r.identifiers(map[string]string{"code": code}), mergeQuery(options), nil, &result); err != nil {
		return nil, err
	}
	return result.Filter, nil
}

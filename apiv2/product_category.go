// Code generated from Lago OpenAPI 7991669dbcb1b97b6fa841b1e8114efe97d0a9b3; DO NOT EDIT.

package apiv2

import "context"

type ProductCategoryService struct{ resource }

// GetList calls GET /product_categories.
func (r *ProductCategoryService) GetList(ctx context.Context, options ...Query) (*ProductCategoriesPaginated, error) {
	var result ProductCategoriesPaginated
	if err := r.client.request(ctx, "GET", "/product_categories", r.identifiers(map[string]string{}), mergeQuery(options), nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Create calls POST /product_categories.
func (r *ProductCategoryService) Create(ctx context.Context, input *ProductCategoryCreate, options ...Query) (*ProductCategoryObject, error) {
	var result ProductCategory
	if err := r.client.request(ctx, "POST", "/product_categories", r.identifiers(map[string]string{}), mergeQuery(options), map[string]any{"product_category": input}, &result); err != nil {
		return nil, err
	}
	return result.ProductCategory, nil
}

// Get calls GET /product_categories/{code}.
func (r *ProductCategoryService) Get(ctx context.Context, code string, options ...Query) (*ProductCategoryObject, error) {
	var result ProductCategory
	if err := r.client.request(ctx, "GET", "/product_categories/{code}", r.identifiers(map[string]string{"code": code}), mergeQuery(options), nil, &result); err != nil {
		return nil, err
	}
	return result.ProductCategory, nil
}

// Update calls PUT /product_categories/{code}.
func (r *ProductCategoryService) Update(ctx context.Context, input *ProductCategoryUpdate, code string, options ...Query) (*ProductCategoryObject, error) {
	var result ProductCategory
	if err := r.client.request(ctx, "PUT", "/product_categories/{code}", r.identifiers(map[string]string{"code": code}), mergeQuery(options), map[string]any{"product_category": input}, &result); err != nil {
		return nil, err
	}
	return result.ProductCategory, nil
}

// Patch calls PATCH /product_categories/{code}.
func (r *ProductCategoryService) Patch(ctx context.Context, input *ProductCategoryUpdate, code string, options ...Query) (*ProductCategoryObject, error) {
	var result ProductCategory
	if err := r.client.request(ctx, "PATCH", "/product_categories/{code}", r.identifiers(map[string]string{"code": code}), mergeQuery(options), map[string]any{"product_category": input}, &result); err != nil {
		return nil, err
	}
	return result.ProductCategory, nil
}

// Delete calls DELETE /product_categories/{code}.
func (r *ProductCategoryService) Delete(ctx context.Context, code string, options ...Query) (*ProductCategoryObject, error) {
	var result ProductCategory
	if err := r.client.request(ctx, "DELETE", "/product_categories/{code}", r.identifiers(map[string]string{"code": code}), mergeQuery(options), nil, &result); err != nil {
		return nil, err
	}
	return result.ProductCategory, nil
}

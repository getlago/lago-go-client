// Code generated from Lago OpenAPI 7991669dbcb1b97b6fa841b1e8114efe97d0a9b3; DO NOT EDIT.

package apiv2

import "context"

type ProductService struct{ resource }

// GetList calls GET /products.
func (r *ProductService) GetList(ctx context.Context, options ...Query) (*ProductsPaginated, error) {
	var result ProductsPaginated
	if err := r.client.request(ctx, "GET", "/products", r.identifiers(map[string]string{}), mergeQuery(options), nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Create calls POST /products.
func (r *ProductService) Create(ctx context.Context, input *ProductCreate, options ...Query) (*ProductObject, error) {
	var result Product
	if err := r.client.request(ctx, "POST", "/products", r.identifiers(map[string]string{}), mergeQuery(options), map[string]any{"product": input}, &result); err != nil {
		return nil, err
	}
	return result.Product, nil
}

// Get calls GET /products/{code}.
func (r *ProductService) Get(ctx context.Context, code string, options ...Query) (*ProductObject, error) {
	var result Product
	if err := r.client.request(ctx, "GET", "/products/{code}", r.identifiers(map[string]string{"code": code}), mergeQuery(options), nil, &result); err != nil {
		return nil, err
	}
	return result.Product, nil
}

// Update calls PUT /products/{code}.
func (r *ProductService) Update(ctx context.Context, input *ProductUpdate, code string, options ...Query) (*ProductObject, error) {
	var result Product
	if err := r.client.request(ctx, "PUT", "/products/{code}", r.identifiers(map[string]string{"code": code}), mergeQuery(options), map[string]any{"product": input}, &result); err != nil {
		return nil, err
	}
	return result.Product, nil
}

// Patch calls PATCH /products/{code}.
func (r *ProductService) Patch(ctx context.Context, input *ProductUpdate, code string, options ...Query) (*ProductObject, error) {
	var result Product
	if err := r.client.request(ctx, "PATCH", "/products/{code}", r.identifiers(map[string]string{"code": code}), mergeQuery(options), map[string]any{"product": input}, &result); err != nil {
		return nil, err
	}
	return result.Product, nil
}

// Delete calls DELETE /products/{code}.
func (r *ProductService) Delete(ctx context.Context, code string, options ...Query) (*ProductObject, error) {
	var result Product
	if err := r.client.request(ctx, "DELETE", "/products/{code}", r.identifiers(map[string]string{"code": code}), mergeQuery(options), nil, &result); err != nil {
		return nil, err
	}
	return result.Product, nil
}

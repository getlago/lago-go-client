// Code generated from Lago OpenAPI 7991669dbcb1b97b6fa841b1e8114efe97d0a9b3; DO NOT EDIT.

package apiv2

import "context"

type TaxService struct{ resource }

// GetList calls GET /taxes.
func (r *TaxService) GetList(ctx context.Context, options ...Query) (*TaxesPaginated, error) {
	var result TaxesPaginated
	if err := r.client.request(ctx, "GET", "/taxes", r.identifiers(map[string]string{}), mergeQuery(options), nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Create calls POST /taxes.
func (r *TaxService) Create(ctx context.Context, input *TaxCreate, options ...Query) (*TaxObject, error) {
	var result Tax
	if err := r.client.request(ctx, "POST", "/taxes", r.identifiers(map[string]string{}), mergeQuery(options), map[string]any{"tax": input}, &result); err != nil {
		return nil, err
	}
	return result.Tax, nil
}

// Get calls GET /taxes/{code}.
func (r *TaxService) Get(ctx context.Context, code string, options ...Query) (*TaxObject, error) {
	var result Tax
	if err := r.client.request(ctx, "GET", "/taxes/{code}", r.identifiers(map[string]string{"code": code}), mergeQuery(options), nil, &result); err != nil {
		return nil, err
	}
	return result.Tax, nil
}

// Update calls PUT /taxes/{code}.
func (r *TaxService) Update(ctx context.Context, input *TaxUpdate, code string, options ...Query) (*TaxObject, error) {
	var result Tax
	if err := r.client.request(ctx, "PUT", "/taxes/{code}", r.identifiers(map[string]string{"code": code}), mergeQuery(options), map[string]any{"tax": input}, &result); err != nil {
		return nil, err
	}
	return result.Tax, nil
}

// Patch calls PATCH /taxes/{code}.
func (r *TaxService) Patch(ctx context.Context, input *TaxUpdate, code string, options ...Query) (*TaxObject, error) {
	var result Tax
	if err := r.client.request(ctx, "PATCH", "/taxes/{code}", r.identifiers(map[string]string{"code": code}), mergeQuery(options), map[string]any{"tax": input}, &result); err != nil {
		return nil, err
	}
	return result.Tax, nil
}

// Delete calls DELETE /taxes/{code}.
func (r *TaxService) Delete(ctx context.Context, code string, options ...Query) (*TaxObject, error) {
	var result Tax
	if err := r.client.request(ctx, "DELETE", "/taxes/{code}", r.identifiers(map[string]string{"code": code}), mergeQuery(options), nil, &result); err != nil {
		return nil, err
	}
	return result.Tax, nil
}

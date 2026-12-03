// Code generated from Lago OpenAPI 7991669dbcb1b97b6fa841b1e8114efe97d0a9b3; DO NOT EDIT.

package apiv2

import "context"

type FeeService struct{ resource }

// GetList calls GET /fees.
func (r *FeeService) GetList(ctx context.Context, options ...Query) (*FeesPaginated, error) {
	var result FeesPaginated
	if err := r.client.request(ctx, "GET", "/fees", r.identifiers(map[string]string{}), mergeQuery(options), nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Get calls GET /fees/{lago_id}.
func (r *FeeService) Get(ctx context.Context, lagoID string, options ...Query) (*FeeObject, error) {
	var result Fee
	if err := r.client.request(ctx, "GET", "/fees/{lago_id}", r.identifiers(map[string]string{"lago_id": lagoID}), mergeQuery(options), nil, &result); err != nil {
		return nil, err
	}
	return result.Fee, nil
}

// Update calls PUT /fees/{lago_id}.
func (r *FeeService) Update(ctx context.Context, input *FeeUpdate, lagoID string, options ...Query) (*FeeObject, error) {
	var result Fee
	if err := r.client.request(ctx, "PUT", "/fees/{lago_id}", r.identifiers(map[string]string{"lago_id": lagoID}), mergeQuery(options), map[string]any{"fee": input}, &result); err != nil {
		return nil, err
	}
	return result.Fee, nil
}

// Patch calls PATCH /fees/{lago_id}.
func (r *FeeService) Patch(ctx context.Context, input *FeeUpdate, lagoID string, options ...Query) (*FeeObject, error) {
	var result Fee
	if err := r.client.request(ctx, "PATCH", "/fees/{lago_id}", r.identifiers(map[string]string{"lago_id": lagoID}), mergeQuery(options), map[string]any{"fee": input}, &result); err != nil {
		return nil, err
	}
	return result.Fee, nil
}

// Delete calls DELETE /fees/{lago_id}.
func (r *FeeService) Delete(ctx context.Context, lagoID string, options ...Query) (*FeeObject, error) {
	var result Fee
	if err := r.client.request(ctx, "DELETE", "/fees/{lago_id}", r.identifiers(map[string]string{"lago_id": lagoID}), mergeQuery(options), nil, &result); err != nil {
		return nil, err
	}
	return result.Fee, nil
}

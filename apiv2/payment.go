// Code generated from Lago OpenAPI 7991669dbcb1b97b6fa841b1e8114efe97d0a9b3; DO NOT EDIT.

package apiv2

import "context"

type PaymentService struct{ resource }

// GetList calls GET /payments.
func (r *PaymentService) GetList(ctx context.Context, options ...Query) (*PaymentsPaginated, error) {
	var result PaymentsPaginated
	if err := r.client.request(ctx, "GET", "/payments", r.identifiers(map[string]string{}), mergeQuery(options), nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Create calls POST /payments.
func (r *PaymentService) Create(ctx context.Context, input *PaymentCreate, options ...Query) (*PaymentObject, error) {
	var result Payment
	if err := r.client.request(ctx, "POST", "/payments", r.identifiers(map[string]string{}), mergeQuery(options), map[string]any{"payment": input}, &result); err != nil {
		return nil, err
	}
	return result.Payment, nil
}

// Get calls GET /payments/{lago_id}.
func (r *PaymentService) Get(ctx context.Context, lagoID string, options ...Query) (*PaymentObject, error) {
	var result Payment
	if err := r.client.request(ctx, "GET", "/payments/{lago_id}", r.identifiers(map[string]string{"lago_id": lagoID}), mergeQuery(options), nil, &result); err != nil {
		return nil, err
	}
	return result.Payment, nil
}

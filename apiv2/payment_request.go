// Code generated from Lago OpenAPI 7991669dbcb1b97b6fa841b1e8114efe97d0a9b3; DO NOT EDIT.

package apiv2

import "context"

type PaymentRequestService struct{ resource }

// GetList calls GET /payment_requests.
func (r *PaymentRequestService) GetList(ctx context.Context, options ...Query) (*PaymentRequestsPaginated, error) {
	var result PaymentRequestsPaginated
	if err := r.client.request(ctx, "GET", "/payment_requests", r.identifiers(map[string]string{}), mergeQuery(options), nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Create calls POST /payment_requests.
func (r *PaymentRequestService) Create(ctx context.Context, input *PaymentRequestCreate, options ...Query) (*PaymentRequestObject, error) {
	var result PaymentRequest
	if err := r.client.request(ctx, "POST", "/payment_requests", r.identifiers(map[string]string{}), mergeQuery(options), map[string]any{"payment_request": input}, &result); err != nil {
		return nil, err
	}
	return result.PaymentRequest, nil
}

// Get calls GET /payment_requests/{lago_id}.
func (r *PaymentRequestService) Get(ctx context.Context, lagoID string, options ...Query) (*PaymentRequestObject, error) {
	var result PaymentRequest
	if err := r.client.request(ctx, "GET", "/payment_requests/{lago_id}", r.identifiers(map[string]string{"lago_id": lagoID}), mergeQuery(options), nil, &result); err != nil {
		return nil, err
	}
	return result.PaymentRequest, nil
}

// Code generated from Lago OpenAPI a63d2a81b6302d2539b64acec9dc94b1f57e1af0; DO NOT EDIT.

package v2

import "context"

type PaymentReceiptService struct{ resource }

// GetList calls GET /payment_receipts.
func (r *PaymentReceiptService) GetList(ctx context.Context, options ...Query) (*PaymentReceiptsPaginated, error) {
	var result PaymentReceiptsPaginated
	if err := r.client.request(ctx, "GET", "/payment_receipts", r.identifiers(map[string]string{}), mergeQuery(options), nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Get calls GET /payment_receipts/{lago_id}.
func (r *PaymentReceiptService) Get(ctx context.Context, lagoID string, options ...Query) (*PaymentReceiptObject, error) {
	var result PaymentReceipt
	if err := r.client.request(ctx, "GET", "/payment_receipts/{lago_id}", r.identifiers(map[string]string{"lago_id": lagoID}), mergeQuery(options), nil, &result); err != nil {
		return nil, err
	}
	return result.PaymentReceipt, nil
}

// ResendEmail calls POST /payment_receipts/{lago_id}/resend_email.
func (r *PaymentReceiptService) ResendEmail(ctx context.Context, lagoID string, input *ResendEmailInput, options ...Query) error {
	return r.client.request(ctx, "POST", "/payment_receipts/{lago_id}/resend_email", r.identifiers(map[string]string{"lago_id": lagoID}), mergeQuery(options), input, nil)
}

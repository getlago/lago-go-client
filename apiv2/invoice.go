// Code generated from Lago OpenAPI 7991669dbcb1b97b6fa841b1e8114efe97d0a9b3; DO NOT EDIT.

package apiv2

import "context"

type InvoiceService struct{ resource }

// GetList calls GET /invoices.
func (r *InvoiceService) GetList(ctx context.Context, options ...Query) (*InvoicesPaginated, error) {
	var result InvoicesPaginated
	if err := r.client.request(ctx, "GET", "/invoices", r.identifiers(map[string]string{}), mergeQuery(options), nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Get calls GET /invoices/{lago_id}.
func (r *InvoiceService) Get(ctx context.Context, lagoID string, options ...Query) (*InvoiceObject, error) {
	var result Invoice
	if err := r.client.request(ctx, "GET", "/invoices/{lago_id}", r.identifiers(map[string]string{"lago_id": lagoID}), mergeQuery(options), nil, &result); err != nil {
		return nil, err
	}
	return result.Invoice, nil
}

// Update calls PUT /invoices/{lago_id}.
func (r *InvoiceService) Update(ctx context.Context, input *InvoiceUpdate, lagoID string, options ...Query) (*InvoiceObject, error) {
	var result Invoice
	if err := r.client.request(ctx, "PUT", "/invoices/{lago_id}", r.identifiers(map[string]string{"lago_id": lagoID}), mergeQuery(options), map[string]any{"invoice": input}, &result); err != nil {
		return nil, err
	}
	return result.Invoice, nil
}

// Patch calls PATCH /invoices/{lago_id}.
func (r *InvoiceService) Patch(ctx context.Context, input *InvoiceUpdate, lagoID string, options ...Query) (*InvoiceObject, error) {
	var result Invoice
	if err := r.client.request(ctx, "PATCH", "/invoices/{lago_id}", r.identifiers(map[string]string{"lago_id": lagoID}), mergeQuery(options), map[string]any{"invoice": input}, &result); err != nil {
		return nil, err
	}
	return result.Invoice, nil
}

// Delete calls DELETE /invoices/{lago_id}.
func (r *InvoiceService) Delete(ctx context.Context, lagoID string, options ...Query) (*InvoiceObject, error) {
	var result Invoice
	if err := r.client.request(ctx, "DELETE", "/invoices/{lago_id}", r.identifiers(map[string]string{"lago_id": lagoID}), mergeQuery(options), nil, &result); err != nil {
		return nil, err
	}
	return result.Invoice, nil
}

// Void calls POST /invoices/{lago_id}/void.
func (r *InvoiceService) Void(ctx context.Context, lagoID string, input *VoidInvoiceInput, options ...Query) (*InvoiceObject, error) {
	var result Invoice
	if err := r.client.request(ctx, "POST", "/invoices/{lago_id}/void", r.identifiers(map[string]string{"lago_id": lagoID}), mergeQuery(options), input, &result); err != nil {
		return nil, err
	}
	return result.Invoice, nil
}

// LoseDispute calls POST /invoices/{lago_id}/lose_dispute.
func (r *InvoiceService) LoseDispute(ctx context.Context, lagoID string, options ...Query) (*InvoiceObject, error) {
	var result Invoice
	if err := r.client.request(ctx, "POST", "/invoices/{lago_id}/lose_dispute", r.identifiers(map[string]string{"lago_id": lagoID}), mergeQuery(options), nil, &result); err != nil {
		return nil, err
	}
	return result.Invoice, nil
}

// DownloadPDF calls POST /invoices/{lago_id}/download_pdf.
func (r *InvoiceService) DownloadPDF(ctx context.Context, lagoID string, options ...Query) (*InvoiceObject, error) {
	var result Invoice
	if err := r.client.request(ctx, "POST", "/invoices/{lago_id}/download_pdf", r.identifiers(map[string]string{"lago_id": lagoID}), mergeQuery(options), nil, &result); err != nil {
		return nil, err
	}
	return result.Invoice, nil
}

// ResendEmail calls POST /invoices/{lago_id}/resend_email.
func (r *InvoiceService) ResendEmail(ctx context.Context, lagoID string, input *ResendEmailInput, options ...Query) error {
	return r.client.request(ctx, "POST", "/invoices/{lago_id}/resend_email", r.identifiers(map[string]string{"lago_id": lagoID}), mergeQuery(options), input, nil)
}

// RetryTaxes calls POST /invoices/{lago_id}/retry_taxes.
func (r *InvoiceService) RetryTaxes(ctx context.Context, lagoID string, options ...Query) (*InvoiceObject, error) {
	var result Invoice
	if err := r.client.request(ctx, "POST", "/invoices/{lago_id}/retry_taxes", r.identifiers(map[string]string{"lago_id": lagoID}), mergeQuery(options), nil, &result); err != nil {
		return nil, err
	}
	return result.Invoice, nil
}

// RetryPayment calls POST /invoices/{lago_id}/retry_payment.
func (r *InvoiceService) RetryPayment(ctx context.Context, lagoID string, input *RetryInvoicePaymentInput, options ...Query) error {
	return r.client.request(ctx, "POST", "/invoices/{lago_id}/retry_payment", r.identifiers(map[string]string{"lago_id": lagoID}), mergeQuery(options), input, nil)
}

// Finalize calls PUT /invoices/{lago_id}/finalize.
func (r *InvoiceService) Finalize(ctx context.Context, lagoID string, options ...Query) (*InvoiceObject, error) {
	var result Invoice
	if err := r.client.request(ctx, "PUT", "/invoices/{lago_id}/finalize", r.identifiers(map[string]string{"lago_id": lagoID}), mergeQuery(options), nil, &result); err != nil {
		return nil, err
	}
	return result.Invoice, nil
}

// Refresh calls PUT /invoices/{lago_id}/refresh.
func (r *InvoiceService) Refresh(ctx context.Context, lagoID string, options ...Query) (*InvoiceObject, error) {
	var result Invoice
	if err := r.client.request(ctx, "PUT", "/invoices/{lago_id}/refresh", r.identifiers(map[string]string{"lago_id": lagoID}), mergeQuery(options), nil, &result); err != nil {
		return nil, err
	}
	return result.Invoice, nil
}

// PaymentURL calls POST /invoices/{lago_id}/payment_url.
func (r *InvoiceService) PaymentURL(ctx context.Context, lagoID string, options ...Query) (*InvoicePaymentURLObject, error) {
	var result InvoicePaymentURL
	if err := r.client.request(ctx, "POST", "/invoices/{lago_id}/payment_url", r.identifiers(map[string]string{"lago_id": lagoID}), mergeQuery(options), nil, &result); err != nil {
		return nil, err
	}
	return result.PaymentURL, nil
}

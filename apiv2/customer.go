// Code generated from Lago OpenAPI 7991669dbcb1b97b6fa841b1e8114efe97d0a9b3; DO NOT EDIT.

package apiv2

import "context"

type CustomerService struct{ resource }

// GetList calls GET /customers.
func (r *CustomerService) GetList(ctx context.Context, options ...Query) (*CustomersPaginated, error) {
	var result CustomersPaginated
	if err := r.client.request(ctx, "GET", "/customers", r.identifiers(map[string]string{}), mergeQuery(options), nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Create calls POST /customers.
func (r *CustomerService) Create(ctx context.Context, input *CustomerCreate, options ...Query) (*CustomerEndpointObject, error) {
	var result Customer
	if err := r.client.request(ctx, "POST", "/customers", r.identifiers(map[string]string{}), mergeQuery(options), map[string]any{"customer": input}, &result); err != nil {
		return nil, err
	}
	return result.Customer, nil
}

// Get calls GET /customers/{external_id}.
func (r *CustomerService) Get(ctx context.Context, externalID string, options ...Query) (*CustomerEndpointObject, error) {
	var result Customer
	if err := r.client.request(ctx, "GET", "/customers/{external_id}", r.identifiers(map[string]string{"external_id": externalID}), mergeQuery(options), nil, &result); err != nil {
		return nil, err
	}
	return result.Customer, nil
}

// Update calls PUT /customers/{external_id}.
func (r *CustomerService) Update(ctx context.Context, input *CustomerUpdate, externalID string, options ...Query) (*CustomerEndpointObject, error) {
	var result Customer
	if err := r.client.request(ctx, "PUT", "/customers/{external_id}", r.identifiers(map[string]string{"external_id": externalID}), mergeQuery(options), map[string]any{"customer": input}, &result); err != nil {
		return nil, err
	}
	return result.Customer, nil
}

// Patch calls PATCH /customers/{external_id}.
func (r *CustomerService) Patch(ctx context.Context, input *CustomerUpdate, externalID string, options ...Query) (*CustomerEndpointObject, error) {
	var result Customer
	if err := r.client.request(ctx, "PATCH", "/customers/{external_id}", r.identifiers(map[string]string{"external_id": externalID}), mergeQuery(options), map[string]any{"customer": input}, &result); err != nil {
		return nil, err
	}
	return result.Customer, nil
}

// Delete calls DELETE /customers/{external_id}.
func (r *CustomerService) Delete(ctx context.Context, externalID string, options ...Query) (*CustomerEndpointObject, error) {
	var result Customer
	if err := r.client.request(ctx, "DELETE", "/customers/{external_id}", r.identifiers(map[string]string{"external_id": externalID}), mergeQuery(options), nil, &result); err != nil {
		return nil, err
	}
	return result.Customer, nil
}

// CheckoutURL calls POST /customers/{customer_external_id}/checkout_url.
func (r *CustomerService) CheckoutURL(ctx context.Context, customerExternalID string, options ...Query) (*CheckoutURLObject, error) {
	var result CheckoutURL
	if err := r.client.request(ctx, "POST", "/customers/{customer_external_id}/checkout_url", r.identifiers(map[string]string{"customer_external_id": customerExternalID}), mergeQuery(options), nil, &result); err != nil {
		return nil, err
	}
	return result.CheckoutURL, nil
}

// GetInvoiceList calls GET /customers/{customer_external_id}/invoices.
func (r *CustomerService) GetInvoiceList(ctx context.Context, customerExternalID string, options ...Query) (*InvoicesPaginated, error) {
	var result InvoicesPaginated
	if err := r.client.request(ctx, "GET", "/customers/{customer_external_id}/invoices", r.identifiers(map[string]string{"customer_external_id": customerExternalID}), mergeQuery(options), nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// GetCreditNoteList calls GET /customers/{customer_external_id}/credit_notes.
func (r *CustomerService) GetCreditNoteList(ctx context.Context, customerExternalID string, options ...Query) (*CreditNotesPaginated, error) {
	var result CreditNotesPaginated
	if err := r.client.request(ctx, "GET", "/customers/{customer_external_id}/credit_notes", r.identifiers(map[string]string{"customer_external_id": customerExternalID}), mergeQuery(options), nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// GetPaymentList calls GET /customers/{customer_external_id}/payments.
func (r *CustomerService) GetPaymentList(ctx context.Context, customerExternalID string, options ...Query) (*PaymentsPaginated, error) {
	var result PaymentsPaginated
	if err := r.client.request(ctx, "GET", "/customers/{customer_external_id}/payments", r.identifiers(map[string]string{"customer_external_id": customerExternalID}), mergeQuery(options), nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// GetPaymentRequestList calls GET /customers/{customer_external_id}/payment_requests.
func (r *CustomerService) GetPaymentRequestList(ctx context.Context, customerExternalID string, options ...Query) (*PaymentRequestsPaginated, error) {
	var result PaymentRequestsPaginated
	if err := r.client.request(ctx, "GET", "/customers/{customer_external_id}/payment_requests", r.identifiers(map[string]string{"customer_external_id": customerExternalID}), mergeQuery(options), nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// GetPaymentMethodList calls GET /customers/{customer_external_id}/payment_methods.
func (r *CustomerService) GetPaymentMethodList(ctx context.Context, customerExternalID string, options ...Query) (*PaymentMethodsPaginated, error) {
	var result PaymentMethodsPaginated
	if err := r.client.request(ctx, "GET", "/customers/{customer_external_id}/payment_methods", r.identifiers(map[string]string{"customer_external_id": customerExternalID}), mergeQuery(options), nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// DeletePaymentMethod calls DELETE /customers/{customer_external_id}/payment_methods/{lago_id}.
func (r *CustomerService) DeletePaymentMethod(ctx context.Context, customerExternalID string, lagoID string, options ...Query) (*PaymentMethodObject, error) {
	var result PaymentMethod
	if err := r.client.request(ctx, "DELETE", "/customers/{customer_external_id}/payment_methods/{lago_id}", r.identifiers(map[string]string{"customer_external_id": customerExternalID, "lago_id": lagoID}), mergeQuery(options), nil, &result); err != nil {
		return nil, err
	}
	return result.PaymentMethod, nil
}

// SetDefaultPaymentMethod calls PUT /customers/{customer_external_id}/payment_methods/{lago_id}/set_as_default.
func (r *CustomerService) SetDefaultPaymentMethod(ctx context.Context, customerExternalID string, lagoID string, options ...Query) (*PaymentMethodObject, error) {
	var result PaymentMethod
	if err := r.client.request(ctx, "PUT", "/customers/{customer_external_id}/payment_methods/{lago_id}/set_as_default", r.identifiers(map[string]string{"customer_external_id": customerExternalID, "lago_id": lagoID}), mergeQuery(options), nil, &result); err != nil {
		return nil, err
	}
	return result.PaymentMethod, nil
}

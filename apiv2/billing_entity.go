// Code generated from Lago OpenAPI 7991669dbcb1b97b6fa841b1e8114efe97d0a9b3; DO NOT EDIT.

package apiv2

import "context"

type BillingEntityService struct{ resource }

// GetList calls GET /billing_entities.
func (r *BillingEntityService) GetList(ctx context.Context, options ...Query) (*BillingEntitiesPaginated, error) {
	var result BillingEntitiesPaginated
	if err := r.client.request(ctx, "GET", "/billing_entities", r.identifiers(map[string]string{}), mergeQuery(options), nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Create calls POST /billing_entities.
func (r *BillingEntityService) Create(ctx context.Context, input *BillingEntityCreate, options ...Query) (*BillingEntityObject, error) {
	var result BillingEntity
	if err := r.client.request(ctx, "POST", "/billing_entities", r.identifiers(map[string]string{}), mergeQuery(options), map[string]any{"billing_entity": input}, &result); err != nil {
		return nil, err
	}
	return result.BillingEntity, nil
}

// Get calls GET /billing_entities/{code}.
func (r *BillingEntityService) Get(ctx context.Context, code string, options ...Query) (*BillingEntityObject, error) {
	var result BillingEntity
	if err := r.client.request(ctx, "GET", "/billing_entities/{code}", r.identifiers(map[string]string{"code": code}), mergeQuery(options), nil, &result); err != nil {
		return nil, err
	}
	return result.BillingEntity, nil
}

// Update calls PUT /billing_entities/{code}.
func (r *BillingEntityService) Update(ctx context.Context, input *BillingEntityUpdate, code string, options ...Query) (*BillingEntityObject, error) {
	var result BillingEntity
	if err := r.client.request(ctx, "PUT", "/billing_entities/{code}", r.identifiers(map[string]string{"code": code}), mergeQuery(options), map[string]any{"billing_entity": input}, &result); err != nil {
		return nil, err
	}
	return result.BillingEntity, nil
}

// Patch calls PATCH /billing_entities/{code}.
func (r *BillingEntityService) Patch(ctx context.Context, input *BillingEntityUpdate, code string, options ...Query) (*BillingEntityObject, error) {
	var result BillingEntity
	if err := r.client.request(ctx, "PATCH", "/billing_entities/{code}", r.identifiers(map[string]string{"code": code}), mergeQuery(options), map[string]any{"billing_entity": input}, &result); err != nil {
		return nil, err
	}
	return result.BillingEntity, nil
}

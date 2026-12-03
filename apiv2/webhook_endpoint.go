// Code generated from Lago OpenAPI 7991669dbcb1b97b6fa841b1e8114efe97d0a9b3; DO NOT EDIT.

package apiv2

import "context"

type WebhookEndpointService struct{ resource }

// GetList calls GET /webhook_endpoints.
func (r *WebhookEndpointService) GetList(ctx context.Context, options ...Query) (*WebhookEndpointsPaginated, error) {
	var result WebhookEndpointsPaginated
	if err := r.client.request(ctx, "GET", "/webhook_endpoints", r.identifiers(map[string]string{}), mergeQuery(options), nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Create calls POST /webhook_endpoints.
func (r *WebhookEndpointService) Create(ctx context.Context, input *WebhookEndpointCreate, options ...Query) (*WebhookEndpointObject, error) {
	var result WebhookEndpoint
	if err := r.client.request(ctx, "POST", "/webhook_endpoints", r.identifiers(map[string]string{}), mergeQuery(options), map[string]any{"webhook_endpoint": input}, &result); err != nil {
		return nil, err
	}
	return result.WebhookEndpoint, nil
}

// Get calls GET /webhook_endpoints/{lago_id}.
func (r *WebhookEndpointService) Get(ctx context.Context, lagoID string, options ...Query) (*WebhookEndpointObject, error) {
	var result WebhookEndpoint
	if err := r.client.request(ctx, "GET", "/webhook_endpoints/{lago_id}", r.identifiers(map[string]string{"lago_id": lagoID}), mergeQuery(options), nil, &result); err != nil {
		return nil, err
	}
	return result.WebhookEndpoint, nil
}

// Update calls PUT /webhook_endpoints/{lago_id}.
func (r *WebhookEndpointService) Update(ctx context.Context, input *WebhookEndpointUpdate, lagoID string, options ...Query) (*WebhookEndpointObject, error) {
	var result WebhookEndpoint
	if err := r.client.request(ctx, "PUT", "/webhook_endpoints/{lago_id}", r.identifiers(map[string]string{"lago_id": lagoID}), mergeQuery(options), map[string]any{"webhook_endpoint": input}, &result); err != nil {
		return nil, err
	}
	return result.WebhookEndpoint, nil
}

// Patch calls PATCH /webhook_endpoints/{lago_id}.
func (r *WebhookEndpointService) Patch(ctx context.Context, input *WebhookEndpointUpdate, lagoID string, options ...Query) (*WebhookEndpointObject, error) {
	var result WebhookEndpoint
	if err := r.client.request(ctx, "PATCH", "/webhook_endpoints/{lago_id}", r.identifiers(map[string]string{"lago_id": lagoID}), mergeQuery(options), map[string]any{"webhook_endpoint": input}, &result); err != nil {
		return nil, err
	}
	return result.WebhookEndpoint, nil
}

// Delete calls DELETE /webhook_endpoints/{lago_id}.
func (r *WebhookEndpointService) Delete(ctx context.Context, lagoID string, options ...Query) (*WebhookEndpointObject, error) {
	var result WebhookEndpoint
	if err := r.client.request(ctx, "DELETE", "/webhook_endpoints/{lago_id}", r.identifiers(map[string]string{"lago_id": lagoID}), mergeQuery(options), nil, &result); err != nil {
		return nil, err
	}
	return result.WebhookEndpoint, nil
}

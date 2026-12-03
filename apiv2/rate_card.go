// Code generated from Lago OpenAPI 7991669dbcb1b97b6fa841b1e8114efe97d0a9b3; DO NOT EDIT.

package apiv2

import "context"

type RateCardService struct{ resource }

// GetList calls GET /rate_cards.
func (r *RateCardService) GetList(ctx context.Context, options ...Query) (*RateCardsPaginated, error) {
	var result RateCardsPaginated
	if err := r.client.request(ctx, "GET", "/rate_cards", r.identifiers(map[string]string{}), mergeQuery(options), nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Create calls POST /rate_cards.
func (r *RateCardService) Create(ctx context.Context, input *RateCardCreate, options ...Query) (*RateCardObject, error) {
	var result RateCard
	if err := r.client.request(ctx, "POST", "/rate_cards", r.identifiers(map[string]string{}), mergeQuery(options), map[string]any{"rate_card": input}, &result); err != nil {
		return nil, err
	}
	return result.RateCard, nil
}

// Get calls GET /rate_cards/{code}.
func (r *RateCardService) Get(ctx context.Context, code string, options ...Query) (*RateCardObject, error) {
	var result RateCard
	if err := r.client.request(ctx, "GET", "/rate_cards/{code}", r.identifiers(map[string]string{"code": code}), mergeQuery(options), nil, &result); err != nil {
		return nil, err
	}
	return result.RateCard, nil
}

// Update calls PUT /rate_cards/{code}.
func (r *RateCardService) Update(ctx context.Context, input *RateCardUpdate, code string, options ...Query) (*RateCardObject, error) {
	var result RateCard
	if err := r.client.request(ctx, "PUT", "/rate_cards/{code}", r.identifiers(map[string]string{"code": code}), mergeQuery(options), map[string]any{"rate_card": input}, &result); err != nil {
		return nil, err
	}
	return result.RateCard, nil
}

// Patch calls PATCH /rate_cards/{code}.
func (r *RateCardService) Patch(ctx context.Context, input *RateCardUpdate, code string, options ...Query) (*RateCardObject, error) {
	var result RateCard
	if err := r.client.request(ctx, "PATCH", "/rate_cards/{code}", r.identifiers(map[string]string{"code": code}), mergeQuery(options), map[string]any{"rate_card": input}, &result); err != nil {
		return nil, err
	}
	return result.RateCard, nil
}

// Delete calls DELETE /rate_cards/{code}.
func (r *RateCardService) Delete(ctx context.Context, code string, options ...Query) (*RateCardObject, error) {
	var result RateCard
	if err := r.client.request(ctx, "DELETE", "/rate_cards/{code}", r.identifiers(map[string]string{"code": code}), mergeQuery(options), nil, &result); err != nil {
		return nil, err
	}
	return result.RateCard, nil
}

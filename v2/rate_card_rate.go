// Code generated from Lago OpenAPI a63d2a81b6302d2539b64acec9dc94b1f57e1af0; DO NOT EDIT.

package v2

import "context"

type RateCardRateService struct{ resource }

// GetList calls GET /rate_cards/{rate_card_code}/rates.
func (r *RateCardRateService) GetList(ctx context.Context, options ...Query) (*RateCardRatesCollection, error) {
	var result RateCardRatesCollection
	if err := r.client.request(ctx, "GET", "/rate_cards/{rate_card_code}/rates", r.identifiers(map[string]string{}), mergeQuery(options), nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Create calls POST /rate_cards/{rate_card_code}/rates.
func (r *RateCardRateService) Create(ctx context.Context, input *RateCardRateCreate, options ...Query) (*RateCardRateObject, error) {
	var result RateCardRate
	if err := r.client.request(ctx, "POST", "/rate_cards/{rate_card_code}/rates", r.identifiers(map[string]string{}), mergeQuery(options), map[string]any{"rate": input}, &result); err != nil {
		return nil, err
	}
	return result.Rate, nil
}

// Get calls GET /rate_cards/{rate_card_code}/rates/{code}.
func (r *RateCardRateService) Get(ctx context.Context, code string, options ...Query) (*RateCardRateObject, error) {
	var result RateCardRate
	if err := r.client.request(ctx, "GET", "/rate_cards/{rate_card_code}/rates/{code}", r.identifiers(map[string]string{"code": code}), mergeQuery(options), nil, &result); err != nil {
		return nil, err
	}
	return result.Rate, nil
}

// Update calls PUT /rate_cards/{rate_card_code}/rates/{code}.
func (r *RateCardRateService) Update(ctx context.Context, input *RateCardRateUpdate, code string, options ...Query) (*RateCardRateObject, error) {
	var result RateCardRate
	if err := r.client.request(ctx, "PUT", "/rate_cards/{rate_card_code}/rates/{code}", r.identifiers(map[string]string{"code": code}), mergeQuery(options), map[string]any{"rate": input}, &result); err != nil {
		return nil, err
	}
	return result.Rate, nil
}

// Patch calls PATCH /rate_cards/{rate_card_code}/rates/{code}.
func (r *RateCardRateService) Patch(ctx context.Context, input *RateCardRateUpdate, code string, options ...Query) (*RateCardRateObject, error) {
	var result RateCardRate
	if err := r.client.request(ctx, "PATCH", "/rate_cards/{rate_card_code}/rates/{code}", r.identifiers(map[string]string{"code": code}), mergeQuery(options), map[string]any{"rate": input}, &result); err != nil {
		return nil, err
	}
	return result.Rate, nil
}

// Delete calls DELETE /rate_cards/{rate_card_code}/rates/{code}.
func (r *RateCardRateService) Delete(ctx context.Context, code string, options ...Query) (*RateCardRateObject, error) {
	var result RateCardRate
	if err := r.client.request(ctx, "DELETE", "/rate_cards/{rate_card_code}/rates/{code}", r.identifiers(map[string]string{"code": code}), mergeQuery(options), nil, &result); err != nil {
		return nil, err
	}
	return result.Rate, nil
}

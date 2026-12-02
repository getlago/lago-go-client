// Code generated from Lago OpenAPI da58e617cebd16c790cca833e5cf697eaa36a08a; DO NOT EDIT.

package v2

import "context"

type OrganizationService struct{ resource }

// Get calls GET /organizations.
func (r *OrganizationService) Get(ctx context.Context, options ...Query) (*OrganizationObject, error) {
	var result Organization
	if err := r.client.request(ctx, "GET", "/organizations", r.identifiers(map[string]string{}), mergeQuery(options), nil, &result); err != nil {
		return nil, err
	}
	return result.Organization, nil
}

// Update calls PUT /organizations.
func (r *OrganizationService) Update(ctx context.Context, input any, options ...Query) (*OrganizationObject, error) {
	var result Organization
	if err := r.client.request(ctx, "PUT", "/organizations", r.identifiers(map[string]string{}), mergeQuery(options), map[string]any{"organization": input}, &result); err != nil {
		return nil, err
	}
	return result.Organization, nil
}

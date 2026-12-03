// Code generated from Lago OpenAPI 7991669dbcb1b97b6fa841b1e8114efe97d0a9b3; DO NOT EDIT.

package apiv2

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
func (r *OrganizationService) Update(ctx context.Context, input *OrganizationUpdate, options ...Query) (*OrganizationObject, error) {
	var result Organization
	if err := r.client.request(ctx, "PUT", "/organizations", r.identifiers(map[string]string{}), mergeQuery(options), map[string]any{"organization": input}, &result); err != nil {
		return nil, err
	}
	return result.Organization, nil
}

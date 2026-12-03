// Code generated from Lago OpenAPI 7991669dbcb1b97b6fa841b1e8114efe97d0a9b3; DO NOT EDIT.

package apiv2

import "context"

type CreditNoteService struct{ resource }

// GetList calls GET /credit_notes.
func (r *CreditNoteService) GetList(ctx context.Context, options ...Query) (*CreditNotesPaginated, error) {
	var result CreditNotesPaginated
	if err := r.client.request(ctx, "GET", "/credit_notes", r.identifiers(map[string]string{}), mergeQuery(options), nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Create calls POST /credit_notes.
func (r *CreditNoteService) Create(ctx context.Context, input *CreditNoteCreate, options ...Query) (*CreditNoteObject, error) {
	var result CreditNote
	if err := r.client.request(ctx, "POST", "/credit_notes", r.identifiers(map[string]string{}), mergeQuery(options), map[string]any{"credit_note": input}, &result); err != nil {
		return nil, err
	}
	return result.CreditNote, nil
}

// Get calls GET /credit_notes/{lago_id}.
func (r *CreditNoteService) Get(ctx context.Context, lagoID string, options ...Query) (*CreditNoteObject, error) {
	var result CreditNote
	if err := r.client.request(ctx, "GET", "/credit_notes/{lago_id}", r.identifiers(map[string]string{"lago_id": lagoID}), mergeQuery(options), nil, &result); err != nil {
		return nil, err
	}
	return result.CreditNote, nil
}

// Update calls PUT /credit_notes/{lago_id}.
func (r *CreditNoteService) Update(ctx context.Context, input *CreditNoteUpdate, lagoID string, options ...Query) (*CreditNoteObject, error) {
	var result CreditNote
	if err := r.client.request(ctx, "PUT", "/credit_notes/{lago_id}", r.identifiers(map[string]string{"lago_id": lagoID}), mergeQuery(options), map[string]any{"credit_note": input}, &result); err != nil {
		return nil, err
	}
	return result.CreditNote, nil
}

// Patch calls PATCH /credit_notes/{lago_id}.
func (r *CreditNoteService) Patch(ctx context.Context, input *CreditNoteUpdate, lagoID string, options ...Query) (*CreditNoteObject, error) {
	var result CreditNote
	if err := r.client.request(ctx, "PATCH", "/credit_notes/{lago_id}", r.identifiers(map[string]string{"lago_id": lagoID}), mergeQuery(options), map[string]any{"credit_note": input}, &result); err != nil {
		return nil, err
	}
	return result.CreditNote, nil
}

// Estimate calls POST /credit_notes/estimate.
func (r *CreditNoteService) Estimate(ctx context.Context, input *CreditNoteEstimate, options ...Query) (*EstimatedCreditNoteObject, error) {
	var result EstimatedCreditNote
	if err := r.client.request(ctx, "POST", "/credit_notes/estimate", r.identifiers(map[string]string{}), mergeQuery(options), map[string]any{"credit_note": input}, &result); err != nil {
		return nil, err
	}
	return result.EstimatedCreditNote, nil
}

// DownloadPDF calls POST /credit_notes/{lago_id}/download_pdf.
func (r *CreditNoteService) DownloadPDF(ctx context.Context, lagoID string, options ...Query) (*CreditNoteObject, error) {
	var result CreditNote
	if err := r.client.request(ctx, "POST", "/credit_notes/{lago_id}/download_pdf", r.identifiers(map[string]string{"lago_id": lagoID}), mergeQuery(options), nil, &result); err != nil {
		return nil, err
	}
	return result.CreditNote, nil
}

// DownloadXML calls POST /credit_notes/{lago_id}/download_xml.
func (r *CreditNoteService) DownloadXML(ctx context.Context, lagoID string, options ...Query) (*CreditNoteObject, error) {
	var result CreditNote
	if err := r.client.request(ctx, "POST", "/credit_notes/{lago_id}/download_xml", r.identifiers(map[string]string{"lago_id": lagoID}), mergeQuery(options), nil, &result); err != nil {
		return nil, err
	}
	return result.CreditNote, nil
}

// ResendEmail calls POST /credit_notes/{lago_id}/resend_email.
func (r *CreditNoteService) ResendEmail(ctx context.Context, lagoID string, input *ResendEmailInput, options ...Query) error {
	return r.client.request(ctx, "POST", "/credit_notes/{lago_id}/resend_email", r.identifiers(map[string]string{"lago_id": lagoID}), mergeQuery(options), input, nil)
}

// Void calls PUT /credit_notes/{lago_id}/void.
func (r *CreditNoteService) Void(ctx context.Context, lagoID string, options ...Query) (*CreditNoteObject, error) {
	var result CreditNote
	if err := r.client.request(ctx, "PUT", "/credit_notes/{lago_id}/void", r.identifiers(map[string]string{"lago_id": lagoID}), mergeQuery(options), nil, &result); err != nil {
		return nil, err
	}
	return result.CreditNote, nil
}

// ReplaceMetadata calls POST /credit_notes/{credit_note_id}/metadata.
func (r *CreditNoteService) ReplaceMetadata(ctx context.Context, creditNoteID string, input map[string]*string, options ...Query) (map[string]any, error) {
	var result Metadata
	if err := r.client.request(ctx, "POST", "/credit_notes/{credit_note_id}/metadata", r.identifiers(map[string]string{"credit_note_id": creditNoteID}), mergeQuery(options), map[string]any{"metadata": input}, &result); err != nil {
		return nil, err
	}
	return result.Metadata, nil
}

// UpdateMetadata calls PUT /credit_notes/{credit_note_id}/metadata.
func (r *CreditNoteService) UpdateMetadata(ctx context.Context, creditNoteID string, input map[string]*string, options ...Query) (map[string]any, error) {
	var result Metadata
	if err := r.client.request(ctx, "PUT", "/credit_notes/{credit_note_id}/metadata", r.identifiers(map[string]string{"credit_note_id": creditNoteID}), mergeQuery(options), map[string]any{"metadata": input}, &result); err != nil {
		return nil, err
	}
	return result.Metadata, nil
}

// PatchMetadata calls PATCH /credit_notes/{credit_note_id}/metadata.
func (r *CreditNoteService) PatchMetadata(ctx context.Context, creditNoteID string, input map[string]*string, options ...Query) (map[string]any, error) {
	var result Metadata
	if err := r.client.request(ctx, "PATCH", "/credit_notes/{credit_note_id}/metadata", r.identifiers(map[string]string{"credit_note_id": creditNoteID}), mergeQuery(options), map[string]any{"metadata": input}, &result); err != nil {
		return nil, err
	}
	return result.Metadata, nil
}

// DeleteMetadata calls DELETE /credit_notes/{credit_note_id}/metadata.
func (r *CreditNoteService) DeleteMetadata(ctx context.Context, creditNoteID string, options ...Query) (map[string]any, error) {
	var result Metadata
	if err := r.client.request(ctx, "DELETE", "/credit_notes/{credit_note_id}/metadata", r.identifiers(map[string]string{"credit_note_id": creditNoteID}), mergeQuery(options), nil, &result); err != nil {
		return nil, err
	}
	return result.Metadata, nil
}

// DeleteMetadataKey calls DELETE /credit_notes/{credit_note_id}/metadata/{key}.
func (r *CreditNoteService) DeleteMetadataKey(ctx context.Context, creditNoteID string, key string, options ...Query) (map[string]any, error) {
	var result Metadata
	if err := r.client.request(ctx, "DELETE", "/credit_notes/{credit_note_id}/metadata/{key}", r.identifiers(map[string]string{"credit_note_id": creditNoteID, "key": key}), mergeQuery(options), nil, &result); err != nil {
		return nil, err
	}
	return result.Metadata, nil
}

// Code generated from Lago OpenAPI 7991669dbcb1b97b6fa841b1e8114efe97d0a9b3; DO NOT EDIT.

package apiv2

import "encoding/json"

type TaxCreate struct {
	Name        string           `json:"name"`
	Code        string           `json:"code"`
	Rate        any              `json:"rate"`
	Description Optional[string] `json:"description,omitzero"`
}

type TaxUpdate struct {
	Name        Optional[string] `json:"name,omitzero"`
	Code        Optional[string] `json:"code,omitzero"`
	Rate        Optional[any]    `json:"rate,omitzero"`
	Description Optional[string] `json:"description,omitzero"`
}

type ProductCategoryCreate struct {
	Name               string           `json:"name"`
	Code               string           `json:"code"`
	Description        Optional[string] `json:"description,omitzero"`
	InvoiceDisplayName Optional[string] `json:"invoice_display_name,omitzero"`
}

type ProductCategoryUpdate struct {
	Name               Optional[string] `json:"name,omitzero"`
	Code               Optional[string] `json:"code,omitzero"`
	Description        Optional[string] `json:"description,omitzero"`
	InvoiceDisplayName Optional[string] `json:"invoice_display_name,omitzero"`
}

type ProductCreate struct {
	Name                string           `json:"name"`
	Code                string           `json:"code"`
	Description         Optional[string] `json:"description,omitzero"`
	InvoiceDisplayName  Optional[string] `json:"invoice_display_name,omitzero"`
	ProductType         string           `json:"product_type"`
	ProductCategoryCode Optional[string] `json:"product_category_code,omitzero"`
	BillableMetricCode  Optional[string] `json:"billable_metric_code,omitzero"`
}

type ProductUpdate struct {
	Name                Optional[string] `json:"name,omitzero"`
	Code                Optional[string] `json:"code,omitzero"`
	Description         Optional[string] `json:"description,omitzero"`
	InvoiceDisplayName  Optional[string] `json:"invoice_display_name,omitzero"`
	ProductCategoryCode Optional[string] `json:"product_category_code,omitzero"`
}

type ProductFilterCreate struct {
	Name               string                    `json:"name"`
	Code               string                    `json:"code"`
	Description        Optional[string]          `json:"description,omitzero"`
	InvoiceDisplayName Optional[string]          `json:"invoice_display_name,omitzero"`
	Values             []ProductFilterValueInput `json:"values"`
}

type ProductFilterUpdate struct {
	Name               Optional[string]                    `json:"name,omitzero"`
	Code               Optional[string]                    `json:"code,omitzero"`
	Description        Optional[string]                    `json:"description,omitzero"`
	InvoiceDisplayName Optional[string]                    `json:"invoice_display_name,omitzero"`
	Values             Optional[[]ProductFilterValueInput] `json:"values,omitzero"`
}

type RateCardCreate struct {
	Name                   string                              `json:"name"`
	Code                   string                              `json:"code"`
	Description            Optional[string]                    `json:"description,omitzero"`
	Currency               string                              `json:"currency"`
	BillingTiming          Optional[string]                    `json:"billing_timing,omitzero"`
	Proration              Optional[bool]                      `json:"proration,omitzero"`
	DisplayOnInvoice       Optional[bool]                      `json:"display_on_invoice,omitzero"`
	RegroupPaidFees        Optional[string]                    `json:"regroup_paid_fees,omitzero"`
	AppliedPricingUnitCode Optional[string]                    `json:"applied_pricing_unit_code,omitzero"`
	TaxCodes               Optional[[]string]                  `json:"tax_codes,omitzero"`
	ProductCode            string                              `json:"product_code"`
	ProductFilterCode      Optional[string]                    `json:"product_filter_code,omitzero"`
	Rates                  Optional[[]RateCardCreateRatesItem] `json:"rates,omitzero"`
}

type RateCardCreateRatesItem struct {
	Code                             string                         `json:"code"`
	EffectiveFrom                    string                         `json:"effective_from"`
	RateModel                        string                         `json:"rate_model"`
	RateProperties                   Optional[*RatePropertiesInput] `json:"rate_properties,omitzero"`
	MinAmountCents                   Optional[int64]                `json:"min_amount_cents,omitzero"`
	BillingIntervalCount             Optional[int64]                `json:"billing_interval_count,omitzero"`
	BillingIntervalUnit              string                         `json:"billing_interval_unit"`
	AppliedPricingUnitConversionRate Optional[string]               `json:"applied_pricing_unit_conversion_rate,omitzero"`
}

type RateCardUpdate struct {
	Name                   Optional[string]   `json:"name,omitzero"`
	Code                   Optional[string]   `json:"code,omitzero"`
	Description            Optional[string]   `json:"description,omitzero"`
	Currency               Optional[string]   `json:"currency,omitzero"`
	BillingTiming          Optional[string]   `json:"billing_timing,omitzero"`
	Proration              Optional[bool]     `json:"proration,omitzero"`
	DisplayOnInvoice       Optional[bool]     `json:"display_on_invoice,omitzero"`
	RegroupPaidFees        Optional[string]   `json:"regroup_paid_fees,omitzero"`
	AppliedPricingUnitCode Optional[string]   `json:"applied_pricing_unit_code,omitzero"`
	TaxCodes               Optional[[]string] `json:"tax_codes,omitzero"`
}

type RateCardRateCreate struct {
	Code                             string                         `json:"code"`
	EffectiveFrom                    string                         `json:"effective_from"`
	RateModel                        string                         `json:"rate_model"`
	RateProperties                   Optional[*RatePropertiesInput] `json:"rate_properties,omitzero"`
	MinAmountCents                   Optional[int64]                `json:"min_amount_cents,omitzero"`
	BillingIntervalCount             Optional[int64]                `json:"billing_interval_count,omitzero"`
	BillingIntervalUnit              string                         `json:"billing_interval_unit"`
	AppliedPricingUnitConversionRate Optional[string]               `json:"applied_pricing_unit_conversion_rate,omitzero"`
}

type RateCardRateUpdate struct {
	Code                             Optional[string]               `json:"code,omitzero"`
	EffectiveFrom                    Optional[string]               `json:"effective_from,omitzero"`
	RateModel                        Optional[string]               `json:"rate_model,omitzero"`
	RateProperties                   Optional[*RatePropertiesInput] `json:"rate_properties,omitzero"`
	MinAmountCents                   Optional[int64]                `json:"min_amount_cents,omitzero"`
	BillingIntervalCount             Optional[int64]                `json:"billing_interval_count,omitzero"`
	BillingIntervalUnit              Optional[string]               `json:"billing_interval_unit,omitzero"`
	AppliedPricingUnitConversionRate Optional[string]               `json:"applied_pricing_unit_conversion_rate,omitzero"`
}

type CatalogPlanCreate struct {
	Name               string             `json:"name"`
	Code               string             `json:"code"`
	Description        Optional[string]   `json:"description,omitzero"`
	InvoiceDisplayName Optional[string]   `json:"invoice_display_name,omitzero"`
	Currency           string             `json:"currency"`
	TaxCodes           Optional[[]string] `json:"tax_codes,omitzero"`
}

type CatalogPlanUpdate struct {
	Name               Optional[string]   `json:"name,omitzero"`
	Code               Optional[string]   `json:"code,omitzero"`
	Description        Optional[string]   `json:"description,omitzero"`
	InvoiceDisplayName Optional[string]   `json:"invoice_display_name,omitzero"`
	Currency           Optional[string]   `json:"currency,omitzero"`
	TaxCodes           Optional[[]string] `json:"tax_codes,omitzero"`
}

type PlanAppliedRateCardCreate struct {
	RateCardCode string                                              `json:"rate_card_code"`
	Units        Optional[string]                                    `json:"units,omitzero"`
	RatePhases   Optional[[]PlanAppliedRateCardCreateRatePhasesItem] `json:"rate_phases,omitzero"`
}

type PlanAppliedRateCardCreateRatePhasesItem struct {
	Code                      string                       `json:"code"`
	Position                  int64                        `json:"position"`
	Name                      Optional[string]             `json:"name,omitzero"`
	BillingIntervalCycleCount Optional[int64]              `json:"billing_interval_cycle_count,omitzero"`
	RateOverride              Optional[*RateOverrideInput] `json:"rate_override,omitzero"`
}

type PlanAppliedRateCardUpdate struct {
	Units Optional[string] `json:"units,omitzero"`
}

type RatePhaseCreate struct {
	Code                      string                       `json:"code"`
	Position                  Optional[int64]              `json:"position,omitzero"`
	Name                      Optional[string]             `json:"name,omitzero"`
	BillingIntervalCycleCount Optional[int64]              `json:"billing_interval_cycle_count,omitzero"`
	RateOverride              Optional[*RateOverrideInput] `json:"rate_override,omitzero"`
}

type RatePhaseUpdate struct {
	Code                      Optional[string]             `json:"code,omitzero"`
	Position                  Optional[int64]              `json:"position,omitzero"`
	Name                      Optional[string]             `json:"name,omitzero"`
	BillingIntervalCycleCount Optional[int64]              `json:"billing_interval_cycle_count,omitzero"`
	RateOverride              Optional[*RateOverrideInput] `json:"rate_override,omitzero"`
}

type ContractAppliedRateCardCreate struct {
	RateCardCode      string                                                  `json:"rate_card_code"`
	Units             Optional[string]                                        `json:"units,omitzero"`
	RatePhases        Optional[[]ContractAppliedRateCardCreateRatePhasesItem] `json:"rate_phases,omitzero"`
	BillingAnchorDate Optional[string]                                        `json:"billing_anchor_date,omitzero"`
	BillingScope      Optional[string]                                        `json:"billing_scope,omitzero"`
}

type ContractAppliedRateCardCreateRatePhasesItem struct {
	Code                      string                       `json:"code"`
	Position                  int64                        `json:"position"`
	Name                      Optional[string]             `json:"name,omitzero"`
	BillingIntervalCycleCount Optional[int64]              `json:"billing_interval_cycle_count,omitzero"`
	RateOverride              Optional[*RateOverrideInput] `json:"rate_override,omitzero"`
}

type ContractAppliedRateCardUpdate struct {
	Units             Optional[string] `json:"units,omitzero"`
	BillingAnchorDate Optional[string] `json:"billing_anchor_date,omitzero"`
	BillingScope      Optional[string] `json:"billing_scope,omitzero"`
}

type ContractCreate struct {
	ExternalID           string                                        `json:"external_id"`
	Code                 string                                        `json:"code"`
	ExternalCustomerID   string                                        `json:"external_customer_id"`
	Name                 Optional[string]                              `json:"name,omitzero"`
	PlanCode             Optional[string]                              `json:"plan_code,omitzero"`
	Status               Optional[string]                              `json:"status,omitzero"`
	BillingAnchorDate    Optional[string]                              `json:"billing_anchor_date,omitzero"`
	StartedAt            Optional[string]                              `json:"started_at,omitzero"`
	EndedAt              Optional[string]                              `json:"ended_at,omitzero"`
	ConsolidateInvoice   Optional[bool]                                `json:"consolidate_invoice,omitzero"`
	PurchaseOrderNumber  Optional[string]                              `json:"purchase_order_number,omitzero"`
	InvoiceCustomSection Optional[*ContractCreateInvoiceCustomSection] `json:"invoice_custom_section,omitzero"`
}

type ContractCreateInvoiceCustomSection struct {
	SkipInvoiceCustomSections Optional[bool]     `json:"skip_invoice_custom_sections,omitzero"`
	InvoiceCustomSectionCodes Optional[[]string] `json:"invoice_custom_section_codes,omitzero"`
}

type ContractUpdate struct {
	Name                 Optional[string]                              `json:"name,omitzero"`
	Status               Optional[string]                              `json:"status,omitzero"`
	PlanCode             Optional[string]                              `json:"plan_code,omitzero"`
	BillingAnchorDate    Optional[string]                              `json:"billing_anchor_date,omitzero"`
	StartedAt            Optional[string]                              `json:"started_at,omitzero"`
	EndedAt              Optional[string]                              `json:"ended_at,omitzero"`
	ConsolidateInvoice   Optional[bool]                                `json:"consolidate_invoice,omitzero"`
	PurchaseOrderNumber  Optional[string]                              `json:"purchase_order_number,omitzero"`
	InvoiceCustomSection Optional[*ContractUpdateInvoiceCustomSection] `json:"invoice_custom_section,omitzero"`
}

type ContractUpdateInvoiceCustomSection struct {
	SkipInvoiceCustomSections Optional[bool]     `json:"skip_invoice_custom_sections,omitzero"`
	InvoiceCustomSectionCodes Optional[[]string] `json:"invoice_custom_section_codes,omitzero"`
}

type InvoiceUpdate struct {
	PaymentStatus Optional[string] `json:"payment_status,omitzero"`
}

type FeeUpdate struct {
	PaymentStatus Optional[string] `json:"payment_status,omitzero"`
}

type PaymentCreate struct {
	InvoiceID   string           `json:"invoice_id"`
	AmountCents int64            `json:"amount_cents"`
	Reference   string           `json:"reference"`
	PaidAt      Optional[string] `json:"paid_at,omitzero"`
}

type PaymentRequestCreate struct {
	ExternalCustomerID string                                 `json:"external_customer_id"`
	LagoInvoiceIds     []string                               `json:"lago_invoice_ids"`
	Email              Optional[string]                       `json:"email,omitzero"`
	PaymentMethod      Optional[*PaymentMethodSelectionInput] `json:"payment_method,omitzero"`
}

type CreditNoteCreate struct {
	InvoiceID         string                       `json:"invoice_id"`
	Reason            Optional[string]             `json:"reason,omitzero"`
	Description       Optional[string]             `json:"description,omitzero"`
	CreditAmountCents Optional[int64]              `json:"credit_amount_cents,omitzero"`
	RefundAmountCents Optional[int64]              `json:"refund_amount_cents,omitzero"`
	OffsetAmountCents Optional[int64]              `json:"offset_amount_cents,omitzero"`
	Metadata          Optional[map[string]*string] `json:"metadata,omitzero"`
	Items             []CreditNoteItemInput        `json:"items"`
}

type CreditNoteUpdate struct {
	RefundStatus Optional[string]             `json:"refund_status,omitzero"`
	Metadata     Optional[map[string]*string] `json:"metadata,omitzero"`
}

type CreditNoteEstimate struct {
	InvoiceID string                `json:"invoice_id"`
	Items     []CreditNoteItemInput `json:"items"`
}

type CustomerCreate struct {
	ExternalID                           string                                             `json:"external_id"`
	Name                                 Optional[string]                                   `json:"name,omitzero"`
	Firstname                            Optional[string]                                   `json:"firstname,omitzero"`
	Lastname                             Optional[string]                                   `json:"lastname,omitzero"`
	CustomerType                         Optional[string]                                   `json:"customer_type,omitzero"`
	AccountType                          Optional[string]                                   `json:"account_type,omitzero"`
	Email                                Optional[string]                                   `json:"email,omitzero"`
	Phone                                Optional[string]                                   `json:"phone,omitzero"`
	URL                                  Optional[string]                                   `json:"url,omitzero"`
	LogoURL                              Optional[string]                                   `json:"logo_url,omitzero"`
	AddressLine1                         Optional[string]                                   `json:"address_line1,omitzero"`
	AddressLine2                         Optional[string]                                   `json:"address_line2,omitzero"`
	City                                 Optional[string]                                   `json:"city,omitzero"`
	State                                Optional[string]                                   `json:"state,omitzero"`
	Zipcode                              Optional[string]                                   `json:"zipcode,omitzero"`
	Country                              Optional[string]                                   `json:"country,omitzero"`
	LegalName                            Optional[string]                                   `json:"legal_name,omitzero"`
	LegalNumber                          Optional[string]                                   `json:"legal_number,omitzero"`
	TaxIdentificationNumber              Optional[string]                                   `json:"tax_identification_number,omitzero"`
	Currency                             Optional[string]                                   `json:"currency,omitzero"`
	Timezone                             Optional[string]                                   `json:"timezone,omitzero"`
	FinalizeZeroAmountInvoice            Optional[string]                                   `json:"finalize_zero_amount_invoice,omitzero"`
	SkipInvoiceCustomSections            Optional[bool]                                     `json:"skip_invoice_custom_sections,omitzero"`
	ExternalSalesforceID                 Optional[string]                                   `json:"external_salesforce_id,omitzero"`
	BillingEntityCode                    Optional[string]                                   `json:"billing_entity_code,omitzero"`
	InvoiceGracePeriod                   Optional[int64]                                    `json:"invoice_grace_period,omitzero"`
	PaymentProvider                      Optional[string]                                   `json:"payment_provider,omitzero"`
	PaymentProviderCode                  Optional[string]                                   `json:"payment_provider_code,omitzero"`
	ProviderCustomerID                   Optional[string]                                   `json:"provider_customer_id,omitzero"`
	ProviderPaymentMethods               Optional[[]string]                                 `json:"provider_payment_methods,omitzero"`
	DocumentLocale                       Optional[string]                                   `json:"document_locale,omitzero"`
	PeriodicInvoiceIssuingDateAnchor     Optional[string]                                   `json:"periodic_invoice_issuing_date_anchor,omitzero"`
	PeriodicInvoiceIssuingDateAdjustment Optional[string]                                   `json:"periodic_invoice_issuing_date_adjustment,omitzero"`
	Sync                                 Optional[bool]                                     `json:"sync,omitzero"`
	SyncWithProvider                     Optional[bool]                                     `json:"sync_with_provider,omitzero"`
	ShippingAddress                      Optional[*ShippingAddressInput]                    `json:"shipping_address,omitzero"`
	TaxCodes                             Optional[[]string]                                 `json:"tax_codes,omitzero"`
	InvoiceCustomSectionCodes            Optional[[]string]                                 `json:"invoice_custom_section_codes,omitzero"`
	Metadata                             Optional[[]any]                                    `json:"metadata,omitzero"`
	IntegrationCustomers                 Optional[[]CustomerCreateIntegrationCustomersItem] `json:"integration_customers,omitzero"`
}

type CustomerCreateMetadataItem struct {
	ID string `json:"id"`
}

type CustomerCreateIntegrationCustomersItem struct {
	ID                 Optional[string] `json:"id,omitzero"`
	Code               Optional[string] `json:"code,omitzero"`
	ExternalCustomerID Optional[string] `json:"external_customer_id,omitzero"`
	IntegrationType    string           `json:"integration_type"`
	IntegrationCode    Optional[string] `json:"integration_code,omitzero"`
	SubsidiaryID       Optional[string] `json:"subsidiary_id,omitzero"`
	SyncWithProvider   Optional[bool]   `json:"sync_with_provider,omitzero"`
	TargetedObject     Optional[string] `json:"targeted_object,omitzero"`
}

type CustomerUpdate struct {
	ExternalID                           Optional[string]                                   `json:"external_id,omitzero"`
	Name                                 Optional[string]                                   `json:"name,omitzero"`
	Firstname                            Optional[string]                                   `json:"firstname,omitzero"`
	Lastname                             Optional[string]                                   `json:"lastname,omitzero"`
	CustomerType                         Optional[string]                                   `json:"customer_type,omitzero"`
	AccountType                          Optional[string]                                   `json:"account_type,omitzero"`
	Email                                Optional[string]                                   `json:"email,omitzero"`
	Phone                                Optional[string]                                   `json:"phone,omitzero"`
	URL                                  Optional[string]                                   `json:"url,omitzero"`
	LogoURL                              Optional[string]                                   `json:"logo_url,omitzero"`
	AddressLine1                         Optional[string]                                   `json:"address_line1,omitzero"`
	AddressLine2                         Optional[string]                                   `json:"address_line2,omitzero"`
	City                                 Optional[string]                                   `json:"city,omitzero"`
	State                                Optional[string]                                   `json:"state,omitzero"`
	Zipcode                              Optional[string]                                   `json:"zipcode,omitzero"`
	Country                              Optional[string]                                   `json:"country,omitzero"`
	LegalName                            Optional[string]                                   `json:"legal_name,omitzero"`
	LegalNumber                          Optional[string]                                   `json:"legal_number,omitzero"`
	TaxIdentificationNumber              Optional[string]                                   `json:"tax_identification_number,omitzero"`
	Currency                             Optional[string]                                   `json:"currency,omitzero"`
	Timezone                             Optional[string]                                   `json:"timezone,omitzero"`
	FinalizeZeroAmountInvoice            Optional[string]                                   `json:"finalize_zero_amount_invoice,omitzero"`
	SkipInvoiceCustomSections            Optional[bool]                                     `json:"skip_invoice_custom_sections,omitzero"`
	ExternalSalesforceID                 Optional[string]                                   `json:"external_salesforce_id,omitzero"`
	BillingEntityCode                    Optional[string]                                   `json:"billing_entity_code,omitzero"`
	InvoiceGracePeriod                   Optional[int64]                                    `json:"invoice_grace_period,omitzero"`
	PaymentProvider                      Optional[string]                                   `json:"payment_provider,omitzero"`
	PaymentProviderCode                  Optional[string]                                   `json:"payment_provider_code,omitzero"`
	ProviderCustomerID                   Optional[string]                                   `json:"provider_customer_id,omitzero"`
	ProviderPaymentMethods               Optional[[]string]                                 `json:"provider_payment_methods,omitzero"`
	DocumentLocale                       Optional[string]                                   `json:"document_locale,omitzero"`
	PeriodicInvoiceIssuingDateAnchor     Optional[string]                                   `json:"periodic_invoice_issuing_date_anchor,omitzero"`
	PeriodicInvoiceIssuingDateAdjustment Optional[string]                                   `json:"periodic_invoice_issuing_date_adjustment,omitzero"`
	Sync                                 Optional[bool]                                     `json:"sync,omitzero"`
	SyncWithProvider                     Optional[bool]                                     `json:"sync_with_provider,omitzero"`
	ShippingAddress                      Optional[*ShippingAddressInput]                    `json:"shipping_address,omitzero"`
	TaxCodes                             Optional[[]string]                                 `json:"tax_codes,omitzero"`
	InvoiceCustomSectionCodes            Optional[[]string]                                 `json:"invoice_custom_section_codes,omitzero"`
	Metadata                             Optional[[]any]                                    `json:"metadata,omitzero"`
	IntegrationCustomers                 Optional[[]CustomerUpdateIntegrationCustomersItem] `json:"integration_customers,omitzero"`
}

type CustomerUpdateMetadataItem struct {
	ID string `json:"id"`
}

type CustomerUpdateIntegrationCustomersItem struct {
	ID                 Optional[string] `json:"id,omitzero"`
	Code               Optional[string] `json:"code,omitzero"`
	ExternalCustomerID Optional[string] `json:"external_customer_id,omitzero"`
	IntegrationType    string           `json:"integration_type"`
	IntegrationCode    Optional[string] `json:"integration_code,omitzero"`
	SubsidiaryID       Optional[string] `json:"subsidiary_id,omitzero"`
	SyncWithProvider   Optional[bool]   `json:"sync_with_provider,omitzero"`
	TargetedObject     Optional[string] `json:"targeted_object,omitzero"`
}

type OrganizationUpdate struct {
	Email Optional[string] `json:"email,omitzero"`
	Slug  Optional[string] `json:"slug,omitzero"`
}

type BillingEntityCreate struct {
	Code                                 string             `json:"code"`
	Name                                 string             `json:"name"`
	DefaultCurrency                      Optional[string]   `json:"default_currency,omitzero"`
	Country                              Optional[string]   `json:"country,omitzero"`
	AddressLine1                         Optional[string]   `json:"address_line1,omitzero"`
	AddressLine2                         Optional[string]   `json:"address_line2,omitzero"`
	Phone                                Optional[string]   `json:"phone,omitzero"`
	City                                 Optional[string]   `json:"city,omitzero"`
	State                                Optional[string]   `json:"state,omitzero"`
	Zipcode                              Optional[string]   `json:"zipcode,omitzero"`
	Einvoicing                           Optional[bool]     `json:"einvoicing,omitzero"`
	Email                                Optional[string]   `json:"email,omitzero"`
	LegalName                            Optional[string]   `json:"legal_name,omitzero"`
	LegalNumber                          Optional[string]   `json:"legal_number,omitzero"`
	Timezone                             Optional[string]   `json:"timezone,omitzero"`
	EmailSettings                        Optional[[]string] `json:"email_settings,omitzero"`
	DocumentNumbering                    Optional[string]   `json:"document_numbering,omitzero"`
	DocumentNumberPrefix                 Optional[string]   `json:"document_number_prefix,omitzero"`
	TaxIdentificationNumber              Optional[string]   `json:"tax_identification_number,omitzero"`
	FinalizeZeroAmountInvoice            Optional[bool]     `json:"finalize_zero_amount_invoice,omitzero"`
	InvoiceFooter                        Optional[string]   `json:"invoice_footer,omitzero"`
	InvoiceGracePeriod                   Optional[int64]    `json:"invoice_grace_period,omitzero"`
	DocumentLocale                       Optional[string]   `json:"document_locale,omitzero"`
	EUTaxManagement                      Optional[bool]     `json:"eu_tax_management,omitzero"`
	PeriodicInvoiceIssuingDateAnchor     Optional[string]   `json:"periodic_invoice_issuing_date_anchor,omitzero"`
	PeriodicInvoiceIssuingDateAdjustment Optional[string]   `json:"periodic_invoice_issuing_date_adjustment,omitzero"`
	Logo                                 Optional[string]   `json:"logo,omitzero"`
	TaxCodes                             Optional[[]string] `json:"tax_codes,omitzero"`
	InvoiceCustomSectionCodes            Optional[[]string] `json:"invoice_custom_section_codes,omitzero"`
}

type BillingEntityUpdate struct {
	Code                                 Optional[string]   `json:"code,omitzero"`
	Name                                 Optional[string]   `json:"name,omitzero"`
	DefaultCurrency                      Optional[string]   `json:"default_currency,omitzero"`
	Country                              Optional[string]   `json:"country,omitzero"`
	AddressLine1                         Optional[string]   `json:"address_line1,omitzero"`
	AddressLine2                         Optional[string]   `json:"address_line2,omitzero"`
	Phone                                Optional[string]   `json:"phone,omitzero"`
	City                                 Optional[string]   `json:"city,omitzero"`
	State                                Optional[string]   `json:"state,omitzero"`
	Zipcode                              Optional[string]   `json:"zipcode,omitzero"`
	Einvoicing                           Optional[bool]     `json:"einvoicing,omitzero"`
	Email                                Optional[string]   `json:"email,omitzero"`
	LegalName                            Optional[string]   `json:"legal_name,omitzero"`
	LegalNumber                          Optional[string]   `json:"legal_number,omitzero"`
	Timezone                             Optional[string]   `json:"timezone,omitzero"`
	EmailSettings                        Optional[[]string] `json:"email_settings,omitzero"`
	DocumentNumbering                    Optional[string]   `json:"document_numbering,omitzero"`
	DocumentNumberPrefix                 Optional[string]   `json:"document_number_prefix,omitzero"`
	TaxIdentificationNumber              Optional[string]   `json:"tax_identification_number,omitzero"`
	FinalizeZeroAmountInvoice            Optional[bool]     `json:"finalize_zero_amount_invoice,omitzero"`
	InvoiceFooter                        Optional[string]   `json:"invoice_footer,omitzero"`
	InvoiceGracePeriod                   Optional[int64]    `json:"invoice_grace_period,omitzero"`
	DocumentLocale                       Optional[string]   `json:"document_locale,omitzero"`
	EUTaxManagement                      Optional[bool]     `json:"eu_tax_management,omitzero"`
	PeriodicInvoiceIssuingDateAnchor     Optional[string]   `json:"periodic_invoice_issuing_date_anchor,omitzero"`
	PeriodicInvoiceIssuingDateAdjustment Optional[string]   `json:"periodic_invoice_issuing_date_adjustment,omitzero"`
	Logo                                 Optional[string]   `json:"logo,omitzero"`
	TaxCodes                             Optional[[]string] `json:"tax_codes,omitzero"`
	InvoiceCustomSectionCodes            Optional[[]string] `json:"invoice_custom_section_codes,omitzero"`
}

type BillableMetricCreate struct {
	Name              string                                      `json:"name"`
	Code              string                                      `json:"code"`
	Description       Optional[string]                            `json:"description,omitzero"`
	FieldName         Optional[string]                            `json:"field_name,omitzero"`
	Expression        Optional[string]                            `json:"expression,omitzero"`
	RoundingPrecision Optional[int64]                             `json:"rounding_precision,omitzero"`
	AggregationType   string                                      `json:"aggregation_type"`
	WeightedInterval  Optional[string]                            `json:"weighted_interval,omitzero"`
	Recurring         Optional[bool]                              `json:"recurring,omitzero"`
	RoundingFunction  Optional[string]                            `json:"rounding_function,omitzero"`
	Filters           Optional[[]BillableMetricCreateFiltersItem] `json:"filters,omitzero"`
}

type BillableMetricCreateFiltersItem struct {
	Key    string   `json:"key"`
	Values []string `json:"values"`
}

type BillableMetricUpdate struct {
	Name              Optional[string]                            `json:"name,omitzero"`
	Code              Optional[string]                            `json:"code,omitzero"`
	Description       Optional[string]                            `json:"description,omitzero"`
	FieldName         Optional[string]                            `json:"field_name,omitzero"`
	Expression        Optional[string]                            `json:"expression,omitzero"`
	RoundingPrecision Optional[int64]                             `json:"rounding_precision,omitzero"`
	AggregationType   Optional[string]                            `json:"aggregation_type,omitzero"`
	WeightedInterval  Optional[string]                            `json:"weighted_interval,omitzero"`
	Recurring         Optional[bool]                              `json:"recurring,omitzero"`
	RoundingFunction  Optional[string]                            `json:"rounding_function,omitzero"`
	Filters           Optional[[]BillableMetricUpdateFiltersItem] `json:"filters,omitzero"`
}

type BillableMetricUpdateFiltersItem struct {
	Key    string   `json:"key"`
	Values []string `json:"values"`
}

type EventCreate struct {
	TransactionID           string                   `json:"transaction_id"`
	Code                    string                   `json:"code"`
	ExternalContractID      Optional[string]         `json:"external_contract_id,omitzero"`
	Timestamp               Optional[any]            `json:"timestamp,omitzero"`
	PreciseTotalAmountCents Optional[any]            `json:"precise_total_amount_cents,omitzero"`
	Properties              Optional[map[string]any] `json:"properties,omitzero"`
}

type WebhookEndpointCreate struct {
	Name          Optional[string]   `json:"name,omitzero"`
	WebhookURL    string             `json:"webhook_url"`
	SignatureAlgo Optional[string]   `json:"signature_algo,omitzero"`
	EventTypes    Optional[[]string] `json:"event_types,omitzero"`
}

type WebhookEndpointUpdate struct {
	Name          Optional[string]   `json:"name,omitzero"`
	WebhookURL    Optional[string]   `json:"webhook_url,omitzero"`
	SignatureAlgo Optional[string]   `json:"signature_algo,omitzero"`
	EventTypes    Optional[[]string] `json:"event_types,omitzero"`
}

type FeatureCreate struct {
	Code        string                                `json:"code"`
	Name        Optional[string]                      `json:"name,omitzero"`
	Description Optional[string]                      `json:"description,omitzero"`
	Privileges  Optional[[]FeaturePrivilegeBaseInput] `json:"privileges,omitzero"`
}

type FeatureUpdate struct {
	Name        Optional[string] `json:"name,omitzero"`
	Description Optional[string] `json:"description,omitzero"`
}

type FeaturePrivilegeCreate struct {
	Code          string             `json:"code"`
	Name          Optional[string]   `json:"name,omitzero"`
	ValueType     Optional[string]   `json:"value_type,omitzero"`
	SelectOptions Optional[[]string] `json:"select_options,omitzero"`
}

type FeaturePrivilegeUpdate struct {
	Name          Optional[string]   `json:"name,omitzero"`
	SelectOptions Optional[[]string] `json:"select_options,omitzero"`
}

type PlanWalletCreate struct {
	Code                string                                 `json:"code"`
	Name                Optional[string]                       `json:"name,omitzero"`
	InvoiceDisplayName  Optional[string]                       `json:"invoice_display_name,omitzero"`
	Currency            string                                 `json:"currency"`
	TaxApplication      Optional[string]                       `json:"tax_application,omitzero"`
	Priority            Optional[int64]                        `json:"priority,omitzero"`
	TopUpMinAmountCents Optional[int64]                        `json:"top_up_min_amount_cents,omitzero"`
	TopUpMaxAmountCents Optional[int64]                        `json:"top_up_max_amount_cents,omitzero"`
	TaxCodes            Optional[[]string]                     `json:"tax_codes,omitzero"`
	AppliesTo           Optional[*CatalogWalletAppliesToInput] `json:"applies_to,omitzero"`
	Metadata            Optional[map[string]*string]           `json:"metadata,omitzero"`
}

type PlanWalletUpdate struct {
	Code                Optional[string]                       `json:"code,omitzero"`
	Name                Optional[string]                       `json:"name,omitzero"`
	InvoiceDisplayName  Optional[string]                       `json:"invoice_display_name,omitzero"`
	Currency            Optional[string]                       `json:"currency,omitzero"`
	TaxApplication      Optional[string]                       `json:"tax_application,omitzero"`
	Priority            Optional[int64]                        `json:"priority,omitzero"`
	TopUpMinAmountCents Optional[int64]                        `json:"top_up_min_amount_cents,omitzero"`
	TopUpMaxAmountCents Optional[int64]                        `json:"top_up_max_amount_cents,omitzero"`
	TaxCodes            Optional[[]string]                     `json:"tax_codes,omitzero"`
	AppliesTo           Optional[*CatalogWalletAppliesToInput] `json:"applies_to,omitzero"`
	Metadata            Optional[map[string]*string]           `json:"metadata,omitzero"`
}

type ContractWalletCreate struct {
	Code                string                                 `json:"code"`
	Name                Optional[string]                       `json:"name,omitzero"`
	InvoiceDisplayName  Optional[string]                       `json:"invoice_display_name,omitzero"`
	Currency            string                                 `json:"currency"`
	TaxApplication      Optional[string]                       `json:"tax_application,omitzero"`
	Priority            Optional[int64]                        `json:"priority,omitzero"`
	TopUpMinAmountCents Optional[int64]                        `json:"top_up_min_amount_cents,omitzero"`
	TopUpMaxAmountCents Optional[int64]                        `json:"top_up_max_amount_cents,omitzero"`
	TaxCodes            Optional[[]string]                     `json:"tax_codes,omitzero"`
	AppliesTo           Optional[*CatalogWalletAppliesToInput] `json:"applies_to,omitzero"`
	Metadata            Optional[map[string]*string]           `json:"metadata,omitzero"`
}

type ContractWalletUpdate struct {
	Code                Optional[string]                       `json:"code,omitzero"`
	Name                Optional[string]                       `json:"name,omitzero"`
	InvoiceDisplayName  Optional[string]                       `json:"invoice_display_name,omitzero"`
	Currency            Optional[string]                       `json:"currency,omitzero"`
	TaxApplication      Optional[string]                       `json:"tax_application,omitzero"`
	Priority            Optional[int64]                        `json:"priority,omitzero"`
	TopUpMinAmountCents Optional[int64]                        `json:"top_up_min_amount_cents,omitzero"`
	TopUpMaxAmountCents Optional[int64]                        `json:"top_up_max_amount_cents,omitzero"`
	TaxCodes            Optional[[]string]                     `json:"tax_codes,omitzero"`
	AppliesTo           Optional[*CatalogWalletAppliesToInput] `json:"applies_to,omitzero"`
	Metadata            Optional[map[string]*string]           `json:"metadata,omitzero"`
}

type CatalogWalletAlertCreate struct {
	Code       string                             `json:"code"`
	Name       Optional[string]                   `json:"name,omitzero"`
	AlertType  string                             `json:"alert_type"`
	Thresholds []CatalogWalletAlertThresholdInput `json:"thresholds"`
}

type CatalogWalletAlertUpdate struct {
	Name       Optional[string]                             `json:"name,omitzero"`
	Thresholds Optional[[]CatalogWalletAlertThresholdInput] `json:"thresholds,omitzero"`
}

type ContractAlertCreate struct {
	Code       string                             `json:"code"`
	Name       Optional[string]                   `json:"name,omitzero"`
	AlertType  string                             `json:"alert_type"`
	Scope      []ContractAlertScopeInput          `json:"scope"`
	Window     Optional[ContractAlertWindowInput] `json:"window,omitzero"`
	Thresholds []AlertThresholdInput              `json:"thresholds"`
}

type ContractAlertUpdate struct {
	Name       Optional[string]                `json:"name,omitzero"`
	Thresholds Optional[[]AlertThresholdInput] `json:"thresholds,omitzero"`
}

type TaxObject struct {
	LagoID      string  `json:"lago_id"`
	Name        string  `json:"name"`
	Code        string  `json:"code"`
	Rate        float64 `json:"rate"`
	Description *string `json:"description"`
	CreatedAt   string  `json:"created_at"`
	UpdatedAt   string  `json:"updated_at"`
	DeletedAt   *string `json:"deleted_at"`
}

type CursorPaginationMeta struct {
	NextCursor          *string `json:"next_cursor"`
	PrevCursor          *string `json:"prev_cursor"`
	TotalCount          *int64  `json:"total_count,omitempty"`
	TotalCountEstimated *bool   `json:"total_count_estimated,omitempty"`
}

type TaxesPaginated struct {
	Taxes []TaxObject           `json:"taxes"`
	Meta  *CursorPaginationMeta `json:"meta"`
}

type ErrorBody struct {
	Code    string                 `json:"code"`
	Details []ErrorBodyDetailsItem `json:"details"`
}

type ErrorBodyDetailsItem struct {
	Code  string                    `json:"code"`
	Field string                    `json:"field"`
	Meta  *ErrorBodyDetailsItemMeta `json:"meta"`
}

type ErrorBodyDetailsItemMeta struct {
	Min                  *int64                     `json:"min,omitempty"`
	Max                  *int64                     `json:"max,omitempty"`
	MinLength            *int64                     `json:"min_length,omitempty"`
	MaxLength            *int64                     `json:"max_length,omitempty"`
	MaxItems             *int64                     `json:"max_items,omitempty"`
	AllowedValues        *[]string                  `json:"allowed_values,omitempty"`
	InvalidValues        *[]string                  `json:"invalid_values,omitempty"`
	Value                *string                    `json:"value,omitempty"`
	Resource             *string                    `json:"resource,omitempty"`
	ProviderName         *string                    `json:"provider_name,omitempty"`
	ProviderCode         *string                    `json:"provider_code,omitempty"`
	ProviderErrorCode    *string                    `json:"provider_error_code,omitempty"`
	AdditionalProperties map[string]json.RawMessage `json:"-"`
}

func (v *ErrorBodyDetailsItemMeta) UnmarshalJSON(data []byte) error {
	type alias ErrorBodyDetailsItemMeta
	var value alias
	additional, err := decodeAdditional(data, &value)
	if err != nil {
		return err
	}
	value.AdditionalProperties = additional
	*v = ErrorBodyDetailsItemMeta(value)
	return nil
}
func (v ErrorBodyDetailsItemMeta) MarshalJSON() ([]byte, error) {
	type alias ErrorBodyDetailsItemMeta
	return encodeAdditional(alias(v), v.AdditionalProperties)
}

type TaxBaseInput struct {
	Name        Optional[string] `json:"name,omitzero"`
	Code        Optional[string] `json:"code,omitzero"`
	Rate        Optional[any]    `json:"rate,omitzero"`
	Description Optional[string] `json:"description,omitzero"`
}

type TaxCreateInput struct {
	Tax *TaxCreate `json:"tax"`
}

type Tax struct {
	Tax *TaxObject `json:"tax"`
}

type TaxUpdateInput struct {
	Tax *TaxUpdate `json:"tax"`
}

type ProductCategoryObject struct {
	LagoID             string  `json:"lago_id"`
	Name               string  `json:"name"`
	Code               string  `json:"code"`
	Description        *string `json:"description"`
	InvoiceDisplayName *string `json:"invoice_display_name"`
	CreatedAt          string  `json:"created_at"`
	UpdatedAt          string  `json:"updated_at"`
	DeletedAt          *string `json:"deleted_at"`
}

type ProductCategoriesPaginated struct {
	ProductCategories []ProductCategoryObject `json:"product_categories"`
	Meta              *CursorPaginationMeta   `json:"meta"`
}

type ProductCategoryBaseInput struct {
	Name               Optional[string] `json:"name,omitzero"`
	Code               Optional[string] `json:"code,omitzero"`
	Description        Optional[string] `json:"description,omitzero"`
	InvoiceDisplayName Optional[string] `json:"invoice_display_name,omitzero"`
}

type ProductCategoryCreateInput struct {
	ProductCategory *ProductCategoryCreate `json:"product_category"`
}

type ProductCategory struct {
	ProductCategory *ProductCategoryObject `json:"product_category"`
}

type ProductCategoryUpdateInput struct {
	ProductCategory *ProductCategoryUpdate `json:"product_category"`
}

type BillableMetricObject struct {
	LagoID            string  `json:"lago_id"`
	Name              string  `json:"name"`
	Code              string  `json:"code"`
	Description       *string `json:"description"`
	AggregationType   string  `json:"aggregation_type"`
	WeightedInterval  *string `json:"weighted_interval"`
	Recurring         bool    `json:"recurring"`
	RoundingFunction  *string `json:"rounding_function"`
	RoundingPrecision *int64  `json:"rounding_precision"`
	FieldName         *string `json:"field_name"`
	Expression        *string `json:"expression"`
	CreatedAt         string  `json:"created_at"`
	UpdatedAt         string  `json:"updated_at"`
	DeletedAt         *string `json:"deleted_at"`
}

type ProductObject struct {
	LagoID              string                 `json:"lago_id"`
	Name                string                 `json:"name"`
	Code                string                 `json:"code"`
	Description         *string                `json:"description"`
	InvoiceDisplayName  *string                `json:"invoice_display_name"`
	CreatedAt           string                 `json:"created_at"`
	UpdatedAt           string                 `json:"updated_at"`
	DeletedAt           *string                `json:"deleted_at"`
	ProductCategoryCode *string                `json:"product_category_code"`
	BillableMetricCode  *string                `json:"billable_metric_code"`
	ProductType         string                 `json:"product_type"`
	ProductCategory     *ProductCategoryObject `json:"product_category,omitempty"`
	BillableMetric      *BillableMetricObject  `json:"billable_metric,omitempty"`
}

type ProductsPaginated struct {
	Products []ProductObject       `json:"products"`
	Meta     *CursorPaginationMeta `json:"meta"`
}

type ProductBaseInput struct {
	Name                Optional[string] `json:"name,omitzero"`
	Code                Optional[string] `json:"code,omitzero"`
	Description         Optional[string] `json:"description,omitzero"`
	InvoiceDisplayName  Optional[string] `json:"invoice_display_name,omitzero"`
	ProductType         Optional[string] `json:"product_type,omitzero"`
	ProductCategoryCode Optional[string] `json:"product_category_code,omitzero"`
	BillableMetricCode  Optional[string] `json:"billable_metric_code,omitzero"`
}

type ProductCreateInput struct {
	Product *ProductCreate `json:"product"`
}

type Product struct {
	Product *ProductObject `json:"product"`
}

type ProductUpdateInput struct {
	Product *ProductUpdate `json:"product"`
}

type ProductFilterValueObject struct {
	Key   string  `json:"key"`
	Value *string `json:"value"`
}

type ProductFilterObject struct {
	LagoID              string                     `json:"lago_id"`
	Name                string                     `json:"name"`
	Code                string                     `json:"code"`
	Description         *string                    `json:"description"`
	InvoiceDisplayName  *string                    `json:"invoice_display_name"`
	CreatedAt           string                     `json:"created_at"`
	UpdatedAt           string                     `json:"updated_at"`
	DeletedAt           *string                    `json:"deleted_at"`
	ProductCode         string                     `json:"product_code"`
	ProductCategoryCode *string                    `json:"product_category_code"`
	Values              []ProductFilterValueObject `json:"values"`
}

type ProductFiltersPaginated struct {
	Filters []ProductFilterObject `json:"filters"`
	Meta    *CursorPaginationMeta `json:"meta"`
}

type ProductFilterValueInput struct {
	Key   string           `json:"key"`
	Value Optional[string] `json:"value,omitzero"`
}

type ProductFilterBaseInput struct {
	Name               Optional[string]                    `json:"name,omitzero"`
	Code               Optional[string]                    `json:"code,omitzero"`
	Description        Optional[string]                    `json:"description,omitzero"`
	InvoiceDisplayName Optional[string]                    `json:"invoice_display_name,omitzero"`
	Values             Optional[[]ProductFilterValueInput] `json:"values,omitzero"`
}

type ProductFilterCreateInput struct {
	Filter *ProductFilterCreate `json:"filter"`
}

type ProductFilter struct {
	Filter *ProductFilterObject `json:"filter"`
}

type ProductFilterUpdateInput struct {
	Filter *ProductFilterUpdate `json:"filter"`
}

type RateTierObject struct {
	ToValue       *string `json:"to_value"`
	FlatAmount    any     `json:"flat_amount,omitempty"`
	PerUnitAmount any     `json:"per_unit_amount,omitempty"`
	Rate          any     `json:"rate,omitempty"`
}

type RatePropertiesObject struct {
	Amount                       any                        `json:"amount,omitempty"`
	FreeUnits                    *int64                     `json:"free_units,omitempty"`
	PackageSize                  *int64                     `json:"package_size,omitempty"`
	Rate                         any                        `json:"rate,omitempty"`
	FixedAmount                  any                        `json:"fixed_amount,omitempty"`
	FreeUnitsPerEvents           *int64                     `json:"free_units_per_events,omitempty"`
	FreeUnitsPerTotalAggregation any                        `json:"free_units_per_total_aggregation,omitempty"`
	PerTransactionMinAmount      any                        `json:"per_transaction_min_amount,omitempty"`
	PerTransactionMaxAmount      any                        `json:"per_transaction_max_amount,omitempty"`
	GraduatedRanges              *[]RateTierObject          `json:"graduated_ranges,omitempty"`
	VolumeRanges                 *[]RateTierObject          `json:"volume_ranges,omitempty"`
	GraduatedPercentageRanges    *[]RateTierObject          `json:"graduated_percentage_ranges,omitempty"`
	AdditionalProperties         map[string]json.RawMessage `json:"-"`
}

func (v *RatePropertiesObject) UnmarshalJSON(data []byte) error {
	type alias RatePropertiesObject
	var value alias
	additional, err := decodeAdditional(data, &value, "pricing_group_keys")
	if err != nil {
		return err
	}
	value.AdditionalProperties = additional
	*v = RatePropertiesObject(value)
	return nil
}
func (v RatePropertiesObject) MarshalJSON() ([]byte, error) {
	type alias RatePropertiesObject
	return encodeAdditional(alias(v), v.AdditionalProperties, "pricing_group_keys")
}

type RateCardRateObject struct {
	LagoID                           string                `json:"lago_id"`
	Code                             string                `json:"code"`
	RateCardCode                     *string               `json:"rate_card_code"`
	Status                           string                `json:"status"`
	RateModel                        string                `json:"rate_model"`
	RateProperties                   *RatePropertiesObject `json:"rate_properties"`
	MinAmountCents                   int64                 `json:"min_amount_cents"`
	BillingIntervalCount             int64                 `json:"billing_interval_count"`
	BillingIntervalUnit              string                `json:"billing_interval_unit"`
	AppliedPricingUnitConversionRate *string               `json:"applied_pricing_unit_conversion_rate"`
	EffectiveFrom                    string                `json:"effective_from"`
	CreatedAt                        string                `json:"created_at"`
	UpdatedAt                        string                `json:"updated_at"`
	DeletedAt                        *string               `json:"deleted_at"`
}

type RateCardObject struct {
	LagoID                 string                `json:"lago_id"`
	Name                   string                `json:"name"`
	Code                   string                `json:"code"`
	Description            *string               `json:"description"`
	CreatedAt              string                `json:"created_at"`
	UpdatedAt              string                `json:"updated_at"`
	DeletedAt              *string               `json:"deleted_at"`
	ProductCode            string                `json:"product_code"`
	ProductFilterCode      *string               `json:"product_filter_code"`
	Currency               string                `json:"currency"`
	BillingTiming          string                `json:"billing_timing"`
	Proration              bool                  `json:"proration"`
	DisplayOnInvoice       bool                  `json:"display_on_invoice"`
	RegroupPaidFees        *string               `json:"regroup_paid_fees"`
	AppliedPricingUnitCode *string               `json:"applied_pricing_unit_code"`
	ActiveRate             *RateCardRateObject   `json:"active_rate,omitempty"`
	Rates                  *[]RateCardRateObject `json:"rates,omitempty"`
	Taxes                  *[]TaxObject          `json:"taxes,omitempty"`
	Product                *ProductObject        `json:"product,omitempty"`
	ProductFilter          *ProductFilterObject  `json:"product_filter,omitempty"`
}

type RateCardsPaginated struct {
	RateCards []RateCardObject      `json:"rate_cards"`
	Meta      *CursorPaginationMeta `json:"meta"`
}

type RateTierInput struct {
	ToValue       Optional[any] `json:"to_value,omitzero"`
	FlatAmount    Optional[any] `json:"flat_amount,omitzero"`
	PerUnitAmount Optional[any] `json:"per_unit_amount,omitzero"`
	Rate          Optional[any] `json:"rate,omitzero"`
}

type RatePropertiesInput struct {
	Amount                       Optional[any]              `json:"amount,omitzero"`
	FreeUnits                    Optional[int64]            `json:"free_units,omitzero"`
	PackageSize                  Optional[int64]            `json:"package_size,omitzero"`
	Rate                         Optional[any]              `json:"rate,omitzero"`
	FixedAmount                  Optional[any]              `json:"fixed_amount,omitzero"`
	FreeUnitsPerEvents           Optional[int64]            `json:"free_units_per_events,omitzero"`
	FreeUnitsPerTotalAggregation Optional[any]              `json:"free_units_per_total_aggregation,omitzero"`
	PerTransactionMinAmount      Optional[any]              `json:"per_transaction_min_amount,omitzero"`
	PerTransactionMaxAmount      Optional[any]              `json:"per_transaction_max_amount,omitzero"`
	GraduatedRanges              Optional[[]RateTierInput]  `json:"graduated_ranges,omitzero"`
	VolumeRanges                 Optional[[]RateTierInput]  `json:"volume_ranges,omitzero"`
	GraduatedPercentageRanges    Optional[[]RateTierInput]  `json:"graduated_percentage_ranges,omitzero"`
	AdditionalProperties         map[string]json.RawMessage `json:"-"`
}

func (v *RatePropertiesInput) UnmarshalJSON(data []byte) error {
	type alias RatePropertiesInput
	var value alias
	additional, err := decodeAdditional(data, &value, "pricing_group_keys")
	if err != nil {
		return err
	}
	value.AdditionalProperties = additional
	*v = RatePropertiesInput(value)
	return nil
}
func (v RatePropertiesInput) MarshalJSON() ([]byte, error) {
	type alias RatePropertiesInput
	return encodeAdditional(alias(v), v.AdditionalProperties, "pricing_group_keys")
}

type RateCardRateBaseInput struct {
	Code                             Optional[string]               `json:"code,omitzero"`
	EffectiveFrom                    Optional[string]               `json:"effective_from,omitzero"`
	RateModel                        Optional[string]               `json:"rate_model,omitzero"`
	RateProperties                   Optional[*RatePropertiesInput] `json:"rate_properties,omitzero"`
	MinAmountCents                   Optional[int64]                `json:"min_amount_cents,omitzero"`
	BillingIntervalCount             Optional[int64]                `json:"billing_interval_count,omitzero"`
	BillingIntervalUnit              Optional[string]               `json:"billing_interval_unit,omitzero"`
	AppliedPricingUnitConversionRate Optional[string]               `json:"applied_pricing_unit_conversion_rate,omitzero"`
}

type RateCardBaseInput struct {
	Name                   Optional[string]                       `json:"name,omitzero"`
	Code                   Optional[string]                       `json:"code,omitzero"`
	Description            Optional[string]                       `json:"description,omitzero"`
	Currency               Optional[string]                       `json:"currency,omitzero"`
	BillingTiming          Optional[string]                       `json:"billing_timing,omitzero"`
	Proration              Optional[bool]                         `json:"proration,omitzero"`
	DisplayOnInvoice       Optional[bool]                         `json:"display_on_invoice,omitzero"`
	RegroupPaidFees        Optional[string]                       `json:"regroup_paid_fees,omitzero"`
	AppliedPricingUnitCode Optional[string]                       `json:"applied_pricing_unit_code,omitzero"`
	TaxCodes               Optional[[]string]                     `json:"tax_codes,omitzero"`
	ProductCode            Optional[string]                       `json:"product_code,omitzero"`
	ProductFilterCode      Optional[string]                       `json:"product_filter_code,omitzero"`
	Rates                  Optional[[]RateCardBaseInputRatesItem] `json:"rates,omitzero"`
}

type RateCardBaseInputRatesItem struct {
	Code                             string                         `json:"code"`
	EffectiveFrom                    string                         `json:"effective_from"`
	RateModel                        string                         `json:"rate_model"`
	RateProperties                   Optional[*RatePropertiesInput] `json:"rate_properties,omitzero"`
	MinAmountCents                   Optional[int64]                `json:"min_amount_cents,omitzero"`
	BillingIntervalCount             Optional[int64]                `json:"billing_interval_count,omitzero"`
	BillingIntervalUnit              string                         `json:"billing_interval_unit"`
	AppliedPricingUnitConversionRate Optional[string]               `json:"applied_pricing_unit_conversion_rate,omitzero"`
}

type RateCardCreateInput struct {
	RateCard *RateCardCreate `json:"rate_card"`
}

type RateCard struct {
	RateCard *RateCardObject `json:"rate_card"`
}

type RateCardUpdateInput struct {
	RateCard *RateCardUpdate `json:"rate_card"`
}

type RateCardRatesCollection struct {
	Rates []RateCardRateObject `json:"rates"`
}

type RateCardRateCreateInput struct {
	Rate *RateCardRateCreate `json:"rate"`
}

type RateCardRate struct {
	Rate *RateCardRateObject `json:"rate"`
}

type RateCardRateUpdateInput struct {
	Rate *RateCardRateUpdate `json:"rate"`
}

type CatalogPlanObject struct {
	LagoID             string       `json:"lago_id"`
	Name               string       `json:"name"`
	Code               string       `json:"code"`
	Description        *string      `json:"description"`
	InvoiceDisplayName *string      `json:"invoice_display_name"`
	Currency           string       `json:"currency"`
	CreatedAt          string       `json:"created_at"`
	DeletedAt          *string      `json:"deleted_at"`
	Taxes              *[]TaxObject `json:"taxes,omitempty"`
}

type CatalogPlansPaginated struct {
	Plans []CatalogPlanObject   `json:"plans"`
	Meta  *CursorPaginationMeta `json:"meta"`
}

type CatalogPlanBaseInput struct {
	Name               Optional[string]   `json:"name,omitzero"`
	Code               Optional[string]   `json:"code,omitzero"`
	Description        Optional[string]   `json:"description,omitzero"`
	InvoiceDisplayName Optional[string]   `json:"invoice_display_name,omitzero"`
	Currency           Optional[string]   `json:"currency,omitzero"`
	TaxCodes           Optional[[]string] `json:"tax_codes,omitzero"`
}

type CatalogPlanCreateInput struct {
	Plan *CatalogPlanCreate `json:"plan"`
}

type CatalogPlan struct {
	Plan *CatalogPlanObject `json:"plan"`
}

type CatalogPlanUpdateInput struct {
	Plan *CatalogPlanUpdate `json:"plan"`
}

type PlanAppliedRateCardObject struct {
	LagoID            string  `json:"lago_id"`
	PlanCode          string  `json:"plan_code"`
	RateCardCode      string  `json:"rate_card_code"`
	ProductCode       string  `json:"product_code"`
	ProductFilterCode *string `json:"product_filter_code"`
	Units             *string `json:"units"`
	CreatedAt         string  `json:"created_at"`
	UpdatedAt         string  `json:"updated_at"`
	DeletedAt         *string `json:"deleted_at"`
}

type PlanAppliedRateCardsPaginated struct {
	AppliedRateCards []PlanAppliedRateCardObject `json:"applied_rate_cards"`
	Meta             *CursorPaginationMeta       `json:"meta"`
}

type RateOverrideInput struct {
	RateModel                 string                         `json:"rate_model"`
	RateProperties            Optional[*RatePropertiesInput] `json:"rate_properties,omitzero"`
	MinAmountCents            Optional[int64]                `json:"min_amount_cents,omitzero"`
	BillingIntervalCount      Optional[int64]                `json:"billing_interval_count,omitzero"`
	BillingIntervalUnit       Optional[string]               `json:"billing_interval_unit,omitzero"`
	PricingUnitConversionRate Optional[string]               `json:"pricing_unit_conversion_rate,omitzero"`
}

type RatePhaseBaseInput struct {
	Code                      Optional[string]             `json:"code,omitzero"`
	Position                  Optional[int64]              `json:"position,omitzero"`
	Name                      Optional[string]             `json:"name,omitzero"`
	BillingIntervalCycleCount Optional[int64]              `json:"billing_interval_cycle_count,omitzero"`
	RateOverride              Optional[*RateOverrideInput] `json:"rate_override,omitzero"`
}

type PlanAppliedRateCardBaseInput struct {
	RateCardCode Optional[string]                                       `json:"rate_card_code,omitzero"`
	Units        Optional[string]                                       `json:"units,omitzero"`
	RatePhases   Optional[[]PlanAppliedRateCardBaseInputRatePhasesItem] `json:"rate_phases,omitzero"`
}

type PlanAppliedRateCardBaseInputRatePhasesItem struct {
	Code                      string                       `json:"code"`
	Position                  int64                        `json:"position"`
	Name                      Optional[string]             `json:"name,omitzero"`
	BillingIntervalCycleCount Optional[int64]              `json:"billing_interval_cycle_count,omitzero"`
	RateOverride              Optional[*RateOverrideInput] `json:"rate_override,omitzero"`
}

type PlanAppliedRateCardCreateInput struct {
	AppliedRateCard *PlanAppliedRateCardCreate `json:"applied_rate_card"`
}

type PlanAppliedRateCard struct {
	AppliedRateCard *PlanAppliedRateCardObject `json:"applied_rate_card"`
}

type PlanAppliedRateCardUpdateInput struct {
	AppliedRateCard *PlanAppliedRateCardUpdate `json:"applied_rate_card"`
}

type RateOverrideObject struct {
	LagoID                    string                `json:"lago_id"`
	RateModel                 string                `json:"rate_model"`
	RateProperties            *RatePropertiesObject `json:"rate_properties"`
	MinAmountCents            int64                 `json:"min_amount_cents"`
	BillingIntervalCount      *int64                `json:"billing_interval_count"`
	BillingIntervalUnit       *string               `json:"billing_interval_unit"`
	PricingUnitConversionRate *string               `json:"pricing_unit_conversion_rate"`
	DeletedAt                 *string               `json:"deleted_at"`
}

type RatePhaseObject struct {
	LagoID                    string              `json:"lago_id"`
	Code                      string              `json:"code"`
	Position                  int64               `json:"position"`
	Name                      *string             `json:"name"`
	BillingIntervalCycleCount *int64              `json:"billing_interval_cycle_count"`
	RateOverride              *RateOverrideObject `json:"rate_override"`
	DeletedAt                 *string             `json:"deleted_at"`
}

type PlanRatePhasesCollection struct {
	RatePhases []RatePhaseObject `json:"rate_phases"`
}

type RatePhaseCreateInput struct {
	RatePhase *RatePhaseCreate `json:"rate_phase"`
}

type PlanRatePhase struct {
	RatePhase *RatePhaseObject `json:"rate_phase"`
}

type RatePhaseUpdateInput struct {
	RatePhase *RatePhaseUpdate `json:"rate_phase"`
}

type ContractAppliedRateCardObject struct {
	LagoID             string  `json:"lago_id"`
	ExternalContractID string  `json:"external_contract_id"`
	RateCardCode       string  `json:"rate_card_code"`
	ProductCode        string  `json:"product_code"`
	ProductFilterCode  *string `json:"product_filter_code"`
	Units              *string `json:"units"`
	EffectiveDate      string  `json:"effective_date"`
	BillingAnchorDate  string  `json:"billing_anchor_date"`
	NextBillingAt      *string `json:"next_billing_at"`
	CreatedAt          string  `json:"created_at"`
	UpdatedAt          string  `json:"updated_at"`
	DeletedAt          *string `json:"deleted_at"`
	BillingScope       string  `json:"billing_scope"`
}

type ContractAppliedRateCardsPaginated struct {
	AppliedRateCards []ContractAppliedRateCardObject `json:"applied_rate_cards"`
	Meta             *CursorPaginationMeta           `json:"meta"`
}

type ContractAppliedRateCardBaseInput struct {
	RateCardCode      Optional[string]                                           `json:"rate_card_code,omitzero"`
	Units             Optional[string]                                           `json:"units,omitzero"`
	RatePhases        Optional[[]ContractAppliedRateCardBaseInputRatePhasesItem] `json:"rate_phases,omitzero"`
	BillingAnchorDate Optional[string]                                           `json:"billing_anchor_date,omitzero"`
	BillingScope      Optional[string]                                           `json:"billing_scope,omitzero"`
}

type ContractAppliedRateCardBaseInputRatePhasesItem struct {
	Code                      string                       `json:"code"`
	Position                  int64                        `json:"position"`
	Name                      Optional[string]             `json:"name,omitzero"`
	BillingIntervalCycleCount Optional[int64]              `json:"billing_interval_cycle_count,omitzero"`
	RateOverride              Optional[*RateOverrideInput] `json:"rate_override,omitzero"`
}

type ContractAppliedRateCardCreateInput struct {
	AppliedRateCard *ContractAppliedRateCardCreate `json:"applied_rate_card"`
}

type ContractAppliedRateCard struct {
	AppliedRateCard *ContractAppliedRateCardObject `json:"applied_rate_card"`
}

type ContractAppliedRateCardUpdateInput struct {
	AppliedRateCard *ContractAppliedRateCardUpdate `json:"applied_rate_card"`
}

type ContractRatePhasesCollection struct {
	RatePhases []RatePhaseObject `json:"rate_phases"`
}

type ContractRatePhase struct {
	RatePhase *RatePhaseObject `json:"rate_phase"`
}

type CustomerObject struct {
	LagoID                               string   `json:"lago_id"`
	BillingEntityCode                    string   `json:"billing_entity_code"`
	ExternalID                           string   `json:"external_id"`
	AccountType                          string   `json:"account_type"`
	Name                                 *string  `json:"name"`
	Firstname                            *string  `json:"firstname"`
	Lastname                             *string  `json:"lastname"`
	CustomerType                         *string  `json:"customer_type"`
	SequentialID                         *int64   `json:"sequential_id"`
	Slug                                 *string  `json:"slug"`
	Country                              *string  `json:"country"`
	AddressLine1                         *string  `json:"address_line1"`
	AddressLine2                         *string  `json:"address_line2"`
	State                                *string  `json:"state"`
	Zipcode                              *string  `json:"zipcode"`
	Email                                *string  `json:"email"`
	City                                 *string  `json:"city"`
	URL                                  *string  `json:"url"`
	Phone                                *string  `json:"phone"`
	LogoURL                              *string  `json:"logo_url"`
	LegalName                            *string  `json:"legal_name"`
	LegalNumber                          *string  `json:"legal_number"`
	Currency                             *string  `json:"currency"`
	TaxIdentificationNumber              *string  `json:"tax_identification_number"`
	Timezone                             *string  `json:"timezone"`
	ApplicableTimezone                   string   `json:"applicable_timezone"`
	ExternalSalesforceID                 *string  `json:"external_salesforce_id"`
	FinalizeZeroAmountInvoice            string   `json:"finalize_zero_amount_invoice"`
	SkipInvoiceCustomSections            bool     `json:"skip_invoice_custom_sections"`
	InvoiceGracePeriod                   *int64   `json:"invoice_grace_period"`
	PeriodicInvoiceIssuingDateAnchor     *string  `json:"periodic_invoice_issuing_date_anchor"`
	PeriodicInvoiceIssuingDateAdjustment *string  `json:"periodic_invoice_issuing_date_adjustment"`
	PaymentProvider                      *string  `json:"payment_provider"`
	PaymentProviderCode                  *string  `json:"payment_provider_code"`
	ProviderCustomerID                   *string  `json:"provider_customer_id"`
	ProviderPaymentMethods               []string `json:"provider_payment_methods"`
	DocumentLocale                       *string  `json:"document_locale"`
	CreatedAt                            string   `json:"created_at"`
	UpdatedAt                            string   `json:"updated_at"`
	DeletedAt                            *string  `json:"deleted_at"`
	X402AgentAddress                     *string  `json:"x402_agent_address,omitempty"`
}

type InvoiceCustomSectionObject struct {
	LagoID      string  `json:"lago_id"`
	Code        string  `json:"code"`
	Name        string  `json:"name"`
	Description *string `json:"description"`
	Details     *string `json:"details"`
	DisplayName *string `json:"display_name"`
	CreatedAt   string  `json:"created_at"`
	UpdatedAt   string  `json:"updated_at"`
	DeletedAt   *string `json:"deleted_at"`
}

type ContractObject struct {
	LagoID                     string                           `json:"lago_id"`
	ExternalID                 string                           `json:"external_id"`
	Code                       *string                          `json:"code"`
	LagoCustomerID             string                           `json:"lago_customer_id"`
	ExternalCustomerID         string                           `json:"external_customer_id"`
	Name                       *string                          `json:"name"`
	PlanCode                   *string                          `json:"plan_code"`
	Status                     string                           `json:"status"`
	ConsolidateInvoice         bool                             `json:"consolidate_invoice"`
	PurchaseOrderNumber        *string                          `json:"purchase_order_number"`
	BillingAnchorDate          *string                          `json:"billing_anchor_date"`
	EffectiveBillingAnchorDate *string                          `json:"effective_billing_anchor_date"`
	SkipInvoiceCustomSections  bool                             `json:"skip_invoice_custom_sections"`
	StartedAt                  *string                          `json:"started_at"`
	EndedAt                    *string                          `json:"ended_at"`
	TerminatedAt               *string                          `json:"terminated_at"`
	CanceledAt                 *string                          `json:"canceled_at"`
	CreatedAt                  string                           `json:"created_at"`
	UpdatedAt                  string                           `json:"updated_at"`
	AppliedRateCards           *[]ContractAppliedRateCardObject `json:"applied_rate_cards,omitempty"`
	Plan                       *CatalogPlanObject               `json:"plan,omitempty"`
	Customer                   *CustomerObject                  `json:"customer,omitempty"`
	InvoiceCustomSections      *[]InvoiceCustomSectionObject    `json:"invoice_custom_sections,omitempty"`
}

type ContractsPaginated struct {
	Contracts []ContractObject      `json:"contracts"`
	Meta      *CursorPaginationMeta `json:"meta"`
}

type ContractBaseInput struct {
	ExternalID           Optional[string]                                 `json:"external_id,omitzero"`
	Code                 Optional[string]                                 `json:"code,omitzero"`
	ExternalCustomerID   Optional[string]                                 `json:"external_customer_id,omitzero"`
	Name                 Optional[string]                                 `json:"name,omitzero"`
	PlanCode             Optional[string]                                 `json:"plan_code,omitzero"`
	Status               Optional[string]                                 `json:"status,omitzero"`
	BillingAnchorDate    Optional[string]                                 `json:"billing_anchor_date,omitzero"`
	StartedAt            Optional[string]                                 `json:"started_at,omitzero"`
	EndedAt              Optional[string]                                 `json:"ended_at,omitzero"`
	ConsolidateInvoice   Optional[bool]                                   `json:"consolidate_invoice,omitzero"`
	PurchaseOrderNumber  Optional[string]                                 `json:"purchase_order_number,omitzero"`
	InvoiceCustomSection Optional[*ContractBaseInputInvoiceCustomSection] `json:"invoice_custom_section,omitzero"`
}

type ContractBaseInputInvoiceCustomSection struct {
	SkipInvoiceCustomSections Optional[bool]     `json:"skip_invoice_custom_sections,omitzero"`
	InvoiceCustomSectionCodes Optional[[]string] `json:"invoice_custom_section_codes,omitzero"`
}

type ContractCreateInput struct {
	Contract *ContractCreate `json:"contract"`
}

type Contract struct {
	Contract *ContractObject `json:"contract"`
}

type ContractUpdateInput struct {
	Contract *ContractUpdate `json:"contract"`
}

type RateCardUsageSegmentObject struct {
	RateModel      string         `json:"rate_model"`
	RateProperties map[string]any `json:"rate_properties"`
	Units          string         `json:"units"`
	EventsCount    int64          `json:"events_count"`
	AmountCents    int64          `json:"amount_cents"`
	FromDatetime   string         `json:"from_datetime"`
	ToDatetime     string         `json:"to_datetime"`
}

type RateCardUsageObject struct {
	RateCardCode        string                       `json:"rate_card_code"`
	RateCardName        string                       `json:"rate_card_name"`
	ProductCode         string                       `json:"product_code"`
	ProductName         string                       `json:"product_name"`
	ProductCategoryCode *string                      `json:"product_category_code"`
	ProductCategoryName *string                      `json:"product_category_name"`
	ProductFilterCode   *string                      `json:"product_filter_code"`
	ProductFilterName   *string                      `json:"product_filter_name"`
	InvoiceDisplayName  string                       `json:"invoice_display_name"`
	ProductType         string                       `json:"product_type"`
	BillableMetricCode  *string                      `json:"billable_metric_code"`
	BillingTiming       string                       `json:"billing_timing"`
	RatePhaseCode       *string                      `json:"rate_phase_code"`
	RatePhaseName       *string                      `json:"rate_phase_name"`
	RateSource          string                       `json:"rate_source"`
	Units               string                       `json:"units"`
	EventsCount         int64                        `json:"events_count"`
	AmountCents         int64                        `json:"amount_cents"`
	FromDatetime        string                       `json:"from_datetime"`
	ToDatetime          string                       `json:"to_datetime"`
	Segments            []RateCardUsageSegmentObject `json:"segments"`
}

type ContractUsageObject struct {
	ExternalContractID string                `json:"external_contract_id"`
	ExternalCustomerID string                `json:"external_customer_id"`
	Currency           string                `json:"currency"`
	AmountCents        int64                 `json:"amount_cents"`
	TaxesAmountCents   int64                 `json:"taxes_amount_cents"`
	TotalAmountCents   int64                 `json:"total_amount_cents"`
	RateCards          []RateCardUsageObject `json:"rate_cards"`
}

type ContractUsage struct {
	CurrentUsage *ContractUsageObject `json:"current_usage"`
}

type FeePricingUnitDetailsObject struct {
	LagoPricingUnitID  string `json:"lago_pricing_unit_id"`
	PricingUnitCode    string `json:"pricing_unit_code"`
	ShortName          string `json:"short_name"`
	AmountCents        int64  `json:"amount_cents"`
	PreciseAmountCents string `json:"precise_amount_cents"`
	UnitAmountCents    int64  `json:"unit_amount_cents"`
	PreciseUnitAmount  string `json:"precise_unit_amount"`
	ConversionRate     string `json:"conversion_rate"`
}

type FeeAppliedTaxObject struct {
	LagoID         string  `json:"lago_id"`
	LagoFeeID      string  `json:"lago_fee_id"`
	LagoTaxID      *string `json:"lago_tax_id"`
	TaxName        string  `json:"tax_name"`
	TaxCode        string  `json:"tax_code"`
	TaxRate        float64 `json:"tax_rate"`
	TaxDescription *string `json:"tax_description"`
	AmountCents    int64   `json:"amount_cents"`
	CreatedAt      string  `json:"created_at"`
	UpdatedAt      string  `json:"updated_at"`
}

type InvoiceObject struct {
	LagoID                              string                               `json:"lago_id"`
	Number                              string                               `json:"number"`
	InvoiceType                         string                               `json:"invoice_type"`
	Status                              string                               `json:"status"`
	PaymentStatus                       string                               `json:"payment_status"`
	BillingEntityCode                   string                               `json:"billing_entity_code"`
	LagoCustomerID                      *string                              `json:"lago_customer_id"`
	ExternalCustomerID                  string                               `json:"external_customer_id"`
	Currency                            *string                              `json:"currency"`
	IssuingDate                         *string                              `json:"issuing_date"`
	PaymentDueDate                      *string                              `json:"payment_due_date"`
	PaymentOverdue                      *bool                                `json:"payment_overdue"`
	PurchaseOrderNumber                 *string                              `json:"purchase_order_number"`
	FeesAmountCents                     int64                                `json:"fees_amount_cents"`
	SubTotalExcludingTaxesAmountCents   int64                                `json:"sub_total_excluding_taxes_amount_cents"`
	TaxesAmountCents                    int64                                `json:"taxes_amount_cents"`
	SubTotalIncludingTaxesAmountCents   int64                                `json:"sub_total_including_taxes_amount_cents"`
	CreditNotesAmountCents              int64                                `json:"credit_notes_amount_cents"`
	TotalAmountCents                    int64                                `json:"total_amount_cents"`
	TotalOffsettedCreditNoteAmountCents int64                                `json:"total_offsetted_credit_note_amount_cents"`
	TotalPaidAmountCents                int64                                `json:"total_paid_amount_cents"`
	TotalDueAmountCents                 int64                                `json:"total_due_amount_cents"`
	PDFURL                              *string                              `json:"pdf_url"`
	XMLURL                              *string                              `json:"xml_url"`
	PaymentDisputeLostAt                *string                              `json:"payment_dispute_lost_at"`
	VoidedAt                            *string                              `json:"voided_at"`
	CreatedAt                           string                               `json:"created_at"`
	UpdatedAt                           string                               `json:"updated_at"`
	Fees                                *[]FeeObject                         `json:"fees,omitempty"`
	AppliedTaxes                        *[]InvoiceAppliedTaxObject           `json:"applied_taxes,omitempty"`
	Customer                            *CustomerObject                      `json:"customer,omitempty"`
	Contracts                           *[]ContractObject                    `json:"contracts,omitempty"`
	AppliedInvoiceCustomSections        *[]AppliedInvoiceCustomSectionObject `json:"applied_invoice_custom_sections,omitempty"`
	ErrorDetails                        *[]ErrorDetailObject                 `json:"error_details,omitempty"`
}

type FeeObject struct {
	LagoID                            string                       `json:"lago_id"`
	LagoInvoiceID                     *string                      `json:"lago_invoice_id"`
	FeeType                           string                       `json:"fee_type"`
	LagoCustomerID                    *string                      `json:"lago_customer_id"`
	ExternalCustomerID                *string                      `json:"external_customer_id"`
	LagoContractID                    *string                      `json:"lago_contract_id"`
	ExternalContractID                *string                      `json:"external_contract_id"`
	LagoProductID                     *string                      `json:"lago_product_id"`
	ProductCode                       *string                      `json:"product_code"`
	LagoProductCategoryID             *string                      `json:"lago_product_category_id"`
	ProductCategoryCode               *string                      `json:"product_category_code"`
	LagoProductFilterID               *string                      `json:"lago_product_filter_id"`
	ProductFilterCode                 *string                      `json:"product_filter_code"`
	LagoRateCardID                    *string                      `json:"lago_rate_card_id"`
	RateCardCode                      *string                      `json:"rate_card_code"`
	LagoRateID                        *string                      `json:"lago_rate_id"`
	RateCode                          *string                      `json:"rate_code"`
	LagoRateOverrideID                *string                      `json:"lago_rate_override_id"`
	LagoTrueUpParentFeeID             *string                      `json:"lago_true_up_parent_fee_id"`
	LagoTrueUpFeeID                   *string                      `json:"lago_true_up_fee_id"`
	EventTransactionID                *string                      `json:"event_transaction_id"`
	DisplayOnInvoice                  *bool                        `json:"display_on_invoice"`
	ProductInvoiceDisplayName         *string                      `json:"product_invoice_display_name"`
	ProductCategoryInvoiceDisplayName *string                      `json:"product_category_invoice_display_name"`
	ProductFilterInvoiceDisplayName   *string                      `json:"product_filter_invoice_display_name"`
	Filters                           map[string][]string          `json:"filters"`
	BillingTiming                     string                       `json:"billing_timing"`
	GroupedBy                         map[string]any               `json:"grouped_by"`
	Currency                          string                       `json:"currency"`
	Units                             string                       `json:"units"`
	TotalAggregatedUnits              *string                      `json:"total_aggregated_units"`
	EventsCount                       *int64                       `json:"events_count"`
	UnitAmountCents                   int64                        `json:"unit_amount_cents"`
	PreciseUnitAmountCents            string                       `json:"precise_unit_amount_cents"`
	AmountCents                       int64                        `json:"amount_cents"`
	SubTotalExcludingTaxesAmountCents int64                        `json:"sub_total_excluding_taxes_amount_cents"`
	TaxesAmountCents                  int64                        `json:"taxes_amount_cents"`
	TotalAmountCents                  int64                        `json:"total_amount_cents"`
	AmountDetails                     map[string]any               `json:"amount_details"`
	PricingUnitDetails                *FeePricingUnitDetailsObject `json:"pricing_unit_details"`
	PaymentStatus                     string                       `json:"payment_status"`
	FromDatetime                      *string                      `json:"from_datetime"`
	ToDatetime                        *string                      `json:"to_datetime"`
	SucceededAt                       *string                      `json:"succeeded_at"`
	FailedAt                          *string                      `json:"failed_at"`
	RefundedAt                        *string                      `json:"refunded_at"`
	CreatedAt                         string                       `json:"created_at"`
	UpdatedAt                         string                       `json:"updated_at"`
	DeletedAt                         *string                      `json:"deleted_at"`
	AppliedTaxes                      *[]FeeAppliedTaxObject       `json:"applied_taxes,omitempty"`
	Invoice                           *InvoiceObject               `json:"invoice,omitempty"`
	Product                           *ProductObject               `json:"product,omitempty"`
	ProductFilter                     *ProductFilterObject         `json:"product_filter,omitempty"`
	RateCard                          *RateCardObject              `json:"rate_card,omitempty"`
	Rate                              *RateCardRateObject          `json:"rate,omitempty"`
	Contract                          *ContractObject              `json:"contract,omitempty"`
	Customer                          *CustomerObject              `json:"customer,omitempty"`
	LagoWalletID                      *string                      `json:"lago_wallet_id"`
	WalletCode                        *string                      `json:"wallet_code"`
	LagoWalletTransactionID           *string                      `json:"lago_wallet_transaction_id"`
}

type InvoiceAppliedTaxObject struct {
	LagoID          string  `json:"lago_id"`
	LagoInvoiceID   string  `json:"lago_invoice_id"`
	LagoTaxID       *string `json:"lago_tax_id"`
	TaxName         string  `json:"tax_name"`
	TaxCode         string  `json:"tax_code"`
	TaxRate         float64 `json:"tax_rate"`
	TaxDescription  *string `json:"tax_description"`
	AmountCents     int64   `json:"amount_cents"`
	FeesAmountCents int64   `json:"fees_amount_cents"`
	CreatedAt       string  `json:"created_at"`
	UpdatedAt       string  `json:"updated_at"`
}

type AppliedInvoiceCustomSectionObject struct {
	LagoID        string  `json:"lago_id"`
	LagoInvoiceID string  `json:"lago_invoice_id"`
	Code          string  `json:"code"`
	Details       *string `json:"details"`
	DisplayName   *string `json:"display_name"`
	CreatedAt     string  `json:"created_at"`
	UpdatedAt     string  `json:"updated_at"`
}

type ErrorDetailObject struct {
	LagoID    string         `json:"lago_id"`
	ErrorCode string         `json:"error_code"`
	Details   map[string]any `json:"details"`
	CreatedAt string         `json:"created_at"`
	UpdatedAt string         `json:"updated_at"`
	DeletedAt *string        `json:"deleted_at"`
}

type InvoicesPaginated struct {
	Invoices []InvoiceObject       `json:"invoices"`
	Meta     *CursorPaginationMeta `json:"meta"`
}

type Invoice struct {
	Invoice *InvoiceObject `json:"invoice"`
}

type InvoiceBaseInput struct {
	PaymentStatus Optional[string] `json:"payment_status,omitzero"`
}

type InvoiceUpdateInput struct {
	Invoice *InvoiceUpdate `json:"invoice"`
}

type FeesPaginated struct {
	Fees []FeeObject           `json:"fees"`
	Meta *CursorPaginationMeta `json:"meta"`
}

type Fee struct {
	Fee *FeeObject `json:"fee"`
}

type FeeBaseInput struct {
	PaymentStatus Optional[string] `json:"payment_status,omitzero"`
}

type FeeUpdateInput struct {
	Fee *FeeUpdate `json:"fee"`
}

type VoidInvoiceInput struct {
	GenerateCreditNote Optional[bool]  `json:"generate_credit_note,omitzero"`
	RefundAmount       Optional[int64] `json:"refund_amount,omitzero"`
	CreditAmount       Optional[int64] `json:"credit_amount,omitzero"`
}

type ResendEmailInput struct {
	To  Optional[[]string] `json:"to,omitzero"`
	Cc  Optional[[]string] `json:"cc,omitzero"`
	Bcc Optional[[]string] `json:"bcc,omitzero"`
}

type PaymentMethodSelectionInput struct {
	PaymentMethodType Optional[string] `json:"payment_method_type,omitzero"`
	PaymentMethodID   Optional[string] `json:"payment_method_id,omitzero"`
}

type RetryInvoicePaymentInput struct {
	PaymentMethod Optional[*PaymentMethodSelectionInput] `json:"payment_method,omitzero"`
}

type InvoicePaymentURLObject struct {
	LagoCustomerID     *string `json:"lago_customer_id"`
	ExternalCustomerID string  `json:"external_customer_id"`
	PaymentProvider    *string `json:"payment_provider"`
	LagoInvoiceID      string  `json:"lago_invoice_id"`
	PaymentURL         string  `json:"payment_url"`
}

type InvoicePaymentURL struct {
	PaymentURL *InvoicePaymentURLObject `json:"payment_url"`
}

type PaymentObject struct {
	LagoID              string         `json:"lago_id"`
	LagoCustomerID      string         `json:"lago_customer_id"`
	ExternalCustomerID  string         `json:"external_customer_id"`
	LagoPayableID       *string        `json:"lago_payable_id"`
	PayableType         string         `json:"payable_type"`
	LagoInvoiceIds      []string       `json:"lago_invoice_ids"`
	AmountCents         int64          `json:"amount_cents"`
	Currency            string         `json:"currency"`
	Status              string         `json:"status"`
	PaymentStatus       *string        `json:"payment_status"`
	PaymentType         string         `json:"payment_type"`
	Reference           *string        `json:"reference"`
	PaymentProviderCode *string        `json:"payment_provider_code"`
	PaymentProviderType *string        `json:"payment_provider_type"`
	ProviderPaymentID   *string        `json:"provider_payment_id"`
	ProviderCustomerID  *string        `json:"provider_customer_id"`
	NextAction          map[string]any `json:"next_action"`
	CreatedAt           string         `json:"created_at"`
	UpdatedAt           string         `json:"updated_at"`
}

type PaymentsPaginated struct {
	Payments []PaymentObject       `json:"payments"`
	Meta     *CursorPaginationMeta `json:"meta"`
}

type PaymentBaseInput struct {
	InvoiceID   Optional[string] `json:"invoice_id,omitzero"`
	AmountCents Optional[int64]  `json:"amount_cents,omitzero"`
	Reference   Optional[string] `json:"reference,omitzero"`
	PaidAt      Optional[string] `json:"paid_at,omitzero"`
}

type PaymentCreateInput struct {
	Payment *PaymentCreate `json:"payment"`
}

type Payment struct {
	Payment *PaymentObject `json:"payment"`
}

type PaymentRequestObject struct {
	LagoID             string   `json:"lago_id"`
	LagoCustomerID     string   `json:"lago_customer_id"`
	ExternalCustomerID string   `json:"external_customer_id"`
	Email              *string  `json:"email"`
	AmountCents        int64    `json:"amount_cents"`
	Currency           string   `json:"currency"`
	PaymentStatus      string   `json:"payment_status"`
	LagoInvoiceIds     []string `json:"lago_invoice_ids"`
	CreatedAt          string   `json:"created_at"`
	UpdatedAt          string   `json:"updated_at"`
}

type PaymentRequestsPaginated struct {
	PaymentRequests []PaymentRequestObject `json:"payment_requests"`
	Meta            *CursorPaginationMeta  `json:"meta"`
}

type PaymentRequestBaseInput struct {
	ExternalCustomerID Optional[string]                       `json:"external_customer_id,omitzero"`
	LagoInvoiceIds     Optional[[]string]                     `json:"lago_invoice_ids,omitzero"`
	Email              Optional[string]                       `json:"email,omitzero"`
	PaymentMethod      Optional[*PaymentMethodSelectionInput] `json:"payment_method,omitzero"`
}

type PaymentRequestCreateInput struct {
	PaymentRequest *PaymentRequestCreate `json:"payment_request"`
}

type PaymentRequest struct {
	PaymentRequest *PaymentRequestObject `json:"payment_request"`
}

type PaymentReceiptObject struct {
	LagoID          string         `json:"lago_id"`
	Number          string         `json:"number"`
	LagoPaymentID   string         `json:"lago_payment_id"`
	PDFURL          *string        `json:"pdf_url"`
	XMLURL          *string        `json:"xml_url"`
	PDFURLExpiresAt *string        `json:"pdf_url_expires_at"`
	XMLURLExpiresAt *string        `json:"xml_url_expires_at"`
	CreatedAt       string         `json:"created_at"`
	UpdatedAt       string         `json:"updated_at"`
	Payment         *PaymentObject `json:"payment,omitempty"`
}

type PaymentReceiptsPaginated struct {
	PaymentReceipts []PaymentReceiptObject `json:"payment_receipts"`
	Meta            *CursorPaginationMeta  `json:"meta"`
}

type PaymentReceipt struct {
	PaymentReceipt *PaymentReceiptObject `json:"payment_receipt"`
}

type CreditNoteItemObject struct {
	LagoFeeID   string `json:"lago_fee_id"`
	AmountCents int64  `json:"amount_cents"`
}

type CreditNoteAppliedTaxObject struct {
	LagoTaxID       *string `json:"lago_tax_id"`
	TaxName         string  `json:"tax_name"`
	TaxCode         string  `json:"tax_code"`
	TaxRate         float64 `json:"tax_rate"`
	TaxDescription  *string `json:"tax_description"`
	BaseAmountCents int64   `json:"base_amount_cents"`
	AmountCents     int64   `json:"amount_cents"`
}

type CreditNoteErrorDetailObject struct {
	LagoID    string         `json:"lago_id"`
	ErrorCode string         `json:"error_code"`
	Details   map[string]any `json:"details"`
}

type CreditNoteObject struct {
	LagoID                            string                         `json:"lago_id"`
	BillingEntityCode                 string                         `json:"billing_entity_code"`
	SequentialID                      int64                          `json:"sequential_id"`
	Number                            string                         `json:"number"`
	LagoInvoiceID                     string                         `json:"lago_invoice_id"`
	InvoiceNumber                     string                         `json:"invoice_number"`
	PurchaseOrderNumber               *string                        `json:"purchase_order_number"`
	IssuingDate                       string                         `json:"issuing_date"`
	CreditStatus                      *string                        `json:"credit_status"`
	RefundStatus                      *string                        `json:"refund_status"`
	Reason                            string                         `json:"reason"`
	Description                       *string                        `json:"description"`
	Currency                          string                         `json:"currency"`
	SubTotalExcludingTaxesAmountCents int64                          `json:"sub_total_excluding_taxes_amount_cents"`
	TaxesAmountCents                  int64                          `json:"taxes_amount_cents"`
	SubTotalIncludingTaxesAmountCents int64                          `json:"sub_total_including_taxes_amount_cents"`
	TotalAmountCents                  int64                          `json:"total_amount_cents"`
	BalanceAmountCents                int64                          `json:"balance_amount_cents"`
	CreditAmountCents                 int64                          `json:"credit_amount_cents"`
	RefundAmountCents                 int64                          `json:"refund_amount_cents"`
	OffsetAmountCents                 int64                          `json:"offset_amount_cents"`
	FileURL                           *string                        `json:"file_url"`
	XMLURL                            *string                        `json:"xml_url"`
	SelfBilled                        bool                           `json:"self_billed"`
	CreatedAt                         string                         `json:"created_at"`
	UpdatedAt                         string                         `json:"updated_at"`
	Items                             *[]CreditNoteItemObject        `json:"items,omitempty"`
	AppliedTaxes                      *[]CreditNoteAppliedTaxObject  `json:"applied_taxes,omitempty"`
	Customer                          *CustomerObject                `json:"customer,omitempty"`
	ErrorDetails                      *[]CreditNoteErrorDetailObject `json:"error_details,omitempty"`
	Metadata                          *map[string]any                `json:"metadata,omitempty"`
}

type CreditNotesPaginated struct {
	CreditNotes []CreditNoteObject    `json:"credit_notes"`
	Meta        *CursorPaginationMeta `json:"meta"`
}

type CreditNoteItemInput struct {
	FeeID       string `json:"fee_id"`
	AmountCents any    `json:"amount_cents"`
}

type CreditNoteBaseInput struct {
	InvoiceID         Optional[string]                `json:"invoice_id,omitzero"`
	Reason            Optional[string]                `json:"reason,omitzero"`
	Description       Optional[string]                `json:"description,omitzero"`
	CreditAmountCents Optional[int64]                 `json:"credit_amount_cents,omitzero"`
	RefundAmountCents Optional[int64]                 `json:"refund_amount_cents,omitzero"`
	OffsetAmountCents Optional[int64]                 `json:"offset_amount_cents,omitzero"`
	Metadata          Optional[map[string]*string]    `json:"metadata,omitzero"`
	Items             Optional[[]CreditNoteItemInput] `json:"items,omitzero"`
}

type CreditNoteCreateInput struct {
	CreditNote *CreditNoteCreate `json:"credit_note"`
}

type CreditNote struct {
	CreditNote *CreditNoteObject `json:"credit_note"`
}

type CreditNoteUpdateInput struct {
	CreditNote *CreditNoteUpdate `json:"credit_note"`
}

type CreditNoteEstimateInput struct {
	CreditNote *CreditNoteEstimate `json:"credit_note"`
}

type EstimatedCreditNoteObject struct {
	LagoInvoiceID                     string                       `json:"lago_invoice_id"`
	InvoiceNumber                     string                       `json:"invoice_number"`
	Currency                          string                       `json:"currency"`
	SubTotalExcludingTaxesAmountCents int64                        `json:"sub_total_excluding_taxes_amount_cents"`
	TaxesAmountCents                  int64                        `json:"taxes_amount_cents"`
	SubTotalIncludingTaxesAmountCents int64                        `json:"sub_total_including_taxes_amount_cents"`
	TotalAmountCents                  int64                        `json:"total_amount_cents"`
	MaxCreditableAmountCents          int64                        `json:"max_creditable_amount_cents"`
	MaxRefundableAmountCents          int64                        `json:"max_refundable_amount_cents"`
	Items                             []CreditNoteItemObject       `json:"items"`
	AppliedTaxes                      []CreditNoteAppliedTaxObject `json:"applied_taxes"`
}

type EstimatedCreditNote struct {
	EstimatedCreditNote *EstimatedCreditNoteObject `json:"estimated_credit_note"`
}

type MetadataInput struct {
	Metadata Optional[map[string]*string] `json:"metadata,omitzero"`
}

type Metadata struct {
	Metadata map[string]any `json:"metadata"`
}

type ShippingAddressObject struct {
	AddressLine1 *string `json:"address_line1"`
	AddressLine2 *string `json:"address_line2"`
	City         *string `json:"city"`
	Zipcode      *string `json:"zipcode"`
	State        *string `json:"state"`
	Country      *string `json:"country"`
}

type CustomerMetadataObject struct {
	LagoID           string `json:"lago_id"`
	Key              string `json:"key"`
	Value            string `json:"value"`
	DisplayOnInvoice bool   `json:"display_on_invoice"`
	CreatedAt        string `json:"created_at"`
	UpdatedAt        string `json:"updated_at"`
}

type IntegrationCustomerObject struct {
	LagoID               string                     `json:"lago_id"`
	ExternalCustomerID   *string                    `json:"external_customer_id"`
	Type                 *string                    `json:"type"`
	IntegrationCode      *string                    `json:"integration_code"`
	Code                 *string                    `json:"code"`
	IsDefault            bool                       `json:"is_default"`
	Category             *string                    `json:"category"`
	AdditionalProperties map[string]json.RawMessage `json:"-"`
}

func (v *IntegrationCustomerObject) UnmarshalJSON(data []byte) error {
	type alias IntegrationCustomerObject
	var value alias
	additional, err := decodeAdditional(data, &value)
	if err != nil {
		return err
	}
	value.AdditionalProperties = additional
	*v = IntegrationCustomerObject(value)
	return nil
}
func (v IntegrationCustomerObject) MarshalJSON() ([]byte, error) {
	type alias IntegrationCustomerObject
	return encodeAdditional(alias(v), v.AdditionalProperties)
}

type CustomerEndpointObject struct {
	LagoID                               string                       `json:"lago_id"`
	BillingEntityCode                    string                       `json:"billing_entity_code"`
	ExternalID                           string                       `json:"external_id"`
	AccountType                          string                       `json:"account_type"`
	Name                                 *string                      `json:"name"`
	Firstname                            *string                      `json:"firstname"`
	Lastname                             *string                      `json:"lastname"`
	CustomerType                         *string                      `json:"customer_type"`
	SequentialID                         *int64                       `json:"sequential_id"`
	Slug                                 *string                      `json:"slug"`
	Country                              *string                      `json:"country"`
	AddressLine1                         *string                      `json:"address_line1"`
	AddressLine2                         *string                      `json:"address_line2"`
	State                                *string                      `json:"state"`
	Zipcode                              *string                      `json:"zipcode"`
	Email                                *string                      `json:"email"`
	City                                 *string                      `json:"city"`
	URL                                  *string                      `json:"url"`
	Phone                                *string                      `json:"phone"`
	LogoURL                              *string                      `json:"logo_url"`
	LegalName                            *string                      `json:"legal_name"`
	LegalNumber                          *string                      `json:"legal_number"`
	Currency                             *string                      `json:"currency"`
	TaxIdentificationNumber              *string                      `json:"tax_identification_number"`
	Timezone                             *string                      `json:"timezone"`
	ApplicableTimezone                   string                       `json:"applicable_timezone"`
	ExternalSalesforceID                 *string                      `json:"external_salesforce_id"`
	FinalizeZeroAmountInvoice            string                       `json:"finalize_zero_amount_invoice"`
	SkipInvoiceCustomSections            bool                         `json:"skip_invoice_custom_sections"`
	InvoiceGracePeriod                   *int64                       `json:"invoice_grace_period"`
	PeriodicInvoiceIssuingDateAnchor     *string                      `json:"periodic_invoice_issuing_date_anchor"`
	PeriodicInvoiceIssuingDateAdjustment *string                      `json:"periodic_invoice_issuing_date_adjustment"`
	PaymentProvider                      *string                      `json:"payment_provider"`
	PaymentProviderCode                  *string                      `json:"payment_provider_code"`
	ProviderCustomerID                   *string                      `json:"provider_customer_id"`
	ProviderPaymentMethods               []string                     `json:"provider_payment_methods"`
	DocumentLocale                       *string                      `json:"document_locale"`
	CreatedAt                            string                       `json:"created_at"`
	UpdatedAt                            string                       `json:"updated_at"`
	DeletedAt                            *string                      `json:"deleted_at"`
	X402AgentAddress                     *string                      `json:"x402_agent_address,omitempty"`
	ShippingAddress                      *ShippingAddressObject       `json:"shipping_address"`
	Metadata                             *[]CustomerMetadataObject    `json:"metadata,omitempty"`
	Taxes                                *[]TaxObject                 `json:"taxes,omitempty"`
	IntegrationCustomers                 *[]IntegrationCustomerObject `json:"integration_customers,omitempty"`
}

type CustomersPaginated struct {
	Customers []CustomerEndpointObject `json:"customers"`
	Meta      *CursorPaginationMeta    `json:"meta"`
}

type ShippingAddressInput struct {
	AddressLine1 Optional[string] `json:"address_line1,omitzero"`
	AddressLine2 Optional[string] `json:"address_line2,omitzero"`
	City         Optional[string] `json:"city,omitzero"`
	Zipcode      Optional[string] `json:"zipcode,omitzero"`
	State        Optional[string] `json:"state,omitzero"`
	Country      Optional[string] `json:"country,omitzero"`
}

type CustomerBaseInput struct {
	ExternalID                           Optional[string]                                      `json:"external_id,omitzero"`
	Name                                 Optional[string]                                      `json:"name,omitzero"`
	Firstname                            Optional[string]                                      `json:"firstname,omitzero"`
	Lastname                             Optional[string]                                      `json:"lastname,omitzero"`
	CustomerType                         Optional[string]                                      `json:"customer_type,omitzero"`
	AccountType                          Optional[string]                                      `json:"account_type,omitzero"`
	Email                                Optional[string]                                      `json:"email,omitzero"`
	Phone                                Optional[string]                                      `json:"phone,omitzero"`
	URL                                  Optional[string]                                      `json:"url,omitzero"`
	LogoURL                              Optional[string]                                      `json:"logo_url,omitzero"`
	AddressLine1                         Optional[string]                                      `json:"address_line1,omitzero"`
	AddressLine2                         Optional[string]                                      `json:"address_line2,omitzero"`
	City                                 Optional[string]                                      `json:"city,omitzero"`
	State                                Optional[string]                                      `json:"state,omitzero"`
	Zipcode                              Optional[string]                                      `json:"zipcode,omitzero"`
	Country                              Optional[string]                                      `json:"country,omitzero"`
	LegalName                            Optional[string]                                      `json:"legal_name,omitzero"`
	LegalNumber                          Optional[string]                                      `json:"legal_number,omitzero"`
	TaxIdentificationNumber              Optional[string]                                      `json:"tax_identification_number,omitzero"`
	Currency                             Optional[string]                                      `json:"currency,omitzero"`
	Timezone                             Optional[string]                                      `json:"timezone,omitzero"`
	FinalizeZeroAmountInvoice            Optional[string]                                      `json:"finalize_zero_amount_invoice,omitzero"`
	SkipInvoiceCustomSections            Optional[bool]                                        `json:"skip_invoice_custom_sections,omitzero"`
	ExternalSalesforceID                 Optional[string]                                      `json:"external_salesforce_id,omitzero"`
	BillingEntityCode                    Optional[string]                                      `json:"billing_entity_code,omitzero"`
	InvoiceGracePeriod                   Optional[int64]                                       `json:"invoice_grace_period,omitzero"`
	PaymentProvider                      Optional[string]                                      `json:"payment_provider,omitzero"`
	PaymentProviderCode                  Optional[string]                                      `json:"payment_provider_code,omitzero"`
	ProviderCustomerID                   Optional[string]                                      `json:"provider_customer_id,omitzero"`
	ProviderPaymentMethods               Optional[[]string]                                    `json:"provider_payment_methods,omitzero"`
	DocumentLocale                       Optional[string]                                      `json:"document_locale,omitzero"`
	PeriodicInvoiceIssuingDateAnchor     Optional[string]                                      `json:"periodic_invoice_issuing_date_anchor,omitzero"`
	PeriodicInvoiceIssuingDateAdjustment Optional[string]                                      `json:"periodic_invoice_issuing_date_adjustment,omitzero"`
	Sync                                 Optional[bool]                                        `json:"sync,omitzero"`
	SyncWithProvider                     Optional[bool]                                        `json:"sync_with_provider,omitzero"`
	ShippingAddress                      Optional[*ShippingAddressInput]                       `json:"shipping_address,omitzero"`
	TaxCodes                             Optional[[]string]                                    `json:"tax_codes,omitzero"`
	InvoiceCustomSectionCodes            Optional[[]string]                                    `json:"invoice_custom_section_codes,omitzero"`
	Metadata                             Optional[[]any]                                       `json:"metadata,omitzero"`
	IntegrationCustomers                 Optional[[]CustomerBaseInputIntegrationCustomersItem] `json:"integration_customers,omitzero"`
}

type CustomerBaseInputMetadataItem struct {
	ID string `json:"id"`
}

type CustomerBaseInputIntegrationCustomersItem struct {
	ID                 Optional[string] `json:"id,omitzero"`
	Code               Optional[string] `json:"code,omitzero"`
	ExternalCustomerID Optional[string] `json:"external_customer_id,omitzero"`
	IntegrationType    string           `json:"integration_type"`
	IntegrationCode    Optional[string] `json:"integration_code,omitzero"`
	SubsidiaryID       Optional[string] `json:"subsidiary_id,omitzero"`
	SyncWithProvider   Optional[bool]   `json:"sync_with_provider,omitzero"`
	TargetedObject     Optional[string] `json:"targeted_object,omitzero"`
}

type CustomerCreateInput struct {
	Customer *CustomerCreate `json:"customer"`
}

type Customer struct {
	Customer *CustomerEndpointObject `json:"customer"`
}

type CustomerUpdateInput struct {
	Customer *CustomerUpdate `json:"customer"`
}

type OrganizationObject struct {
	LagoID      string  `json:"lago_id"`
	Name        string  `json:"name"`
	Slug        string  `json:"slug"`
	Email       *string `json:"email"`
	EventsStore string  `json:"events_store"`
	CreatedAt   string  `json:"created_at"`
	UpdatedAt   string  `json:"updated_at"`
}

type Organization struct {
	Organization *OrganizationObject `json:"organization"`
}

type OrganizationUpdateInput struct {
	Organization *OrganizationUpdate `json:"organization"`
}

type BillingEntityObject struct {
	Code                                 string                        `json:"code"`
	Name                                 string                        `json:"name"`
	DefaultCurrency                      string                        `json:"default_currency"`
	Country                              *string                       `json:"country"`
	AddressLine1                         *string                       `json:"address_line1"`
	AddressLine2                         *string                       `json:"address_line2"`
	Phone                                *string                       `json:"phone"`
	City                                 *string                       `json:"city"`
	State                                *string                       `json:"state"`
	Zipcode                              *string                       `json:"zipcode"`
	Einvoicing                           bool                          `json:"einvoicing"`
	Email                                *string                       `json:"email"`
	LegalName                            *string                       `json:"legal_name"`
	LegalNumber                          *string                       `json:"legal_number"`
	Timezone                             string                        `json:"timezone"`
	EmailSettings                        []string                      `json:"email_settings"`
	DocumentNumbering                    string                        `json:"document_numbering"`
	DocumentNumberPrefix                 *string                       `json:"document_number_prefix"`
	TaxIdentificationNumber              *string                       `json:"tax_identification_number"`
	FinalizeZeroAmountInvoice            bool                          `json:"finalize_zero_amount_invoice"`
	InvoiceFooter                        *string                       `json:"invoice_footer"`
	InvoiceGracePeriod                   int64                         `json:"invoice_grace_period"`
	DocumentLocale                       string                        `json:"document_locale"`
	EUTaxManagement                      *bool                         `json:"eu_tax_management"`
	PeriodicInvoiceIssuingDateAnchor     *string                       `json:"periodic_invoice_issuing_date_anchor"`
	PeriodicInvoiceIssuingDateAdjustment *string                       `json:"periodic_invoice_issuing_date_adjustment"`
	LagoID                               string                        `json:"lago_id"`
	IsDefault                            bool                          `json:"is_default"`
	LogoURL                              *string                       `json:"logo_url"`
	CreatedAt                            string                        `json:"created_at"`
	UpdatedAt                            string                        `json:"updated_at"`
	ArchivedAt                           *string                       `json:"archived_at"`
	DeletedAt                            *string                       `json:"deleted_at"`
	Taxes                                *[]TaxObject                  `json:"taxes,omitempty"`
	SelectedInvoiceCustomSections        *[]InvoiceCustomSectionObject `json:"selected_invoice_custom_sections,omitempty"`
}

type BillingEntitiesPaginated struct {
	BillingEntities []BillingEntityObject `json:"billing_entities"`
	Meta            *CursorPaginationMeta `json:"meta"`
}

type BillingEntityBaseInput struct {
	Code                                 Optional[string]   `json:"code,omitzero"`
	Name                                 Optional[string]   `json:"name,omitzero"`
	DefaultCurrency                      Optional[string]   `json:"default_currency,omitzero"`
	Country                              Optional[string]   `json:"country,omitzero"`
	AddressLine1                         Optional[string]   `json:"address_line1,omitzero"`
	AddressLine2                         Optional[string]   `json:"address_line2,omitzero"`
	Phone                                Optional[string]   `json:"phone,omitzero"`
	City                                 Optional[string]   `json:"city,omitzero"`
	State                                Optional[string]   `json:"state,omitzero"`
	Zipcode                              Optional[string]   `json:"zipcode,omitzero"`
	Einvoicing                           Optional[bool]     `json:"einvoicing,omitzero"`
	Email                                Optional[string]   `json:"email,omitzero"`
	LegalName                            Optional[string]   `json:"legal_name,omitzero"`
	LegalNumber                          Optional[string]   `json:"legal_number,omitzero"`
	Timezone                             Optional[string]   `json:"timezone,omitzero"`
	EmailSettings                        Optional[[]string] `json:"email_settings,omitzero"`
	DocumentNumbering                    Optional[string]   `json:"document_numbering,omitzero"`
	DocumentNumberPrefix                 Optional[string]   `json:"document_number_prefix,omitzero"`
	TaxIdentificationNumber              Optional[string]   `json:"tax_identification_number,omitzero"`
	FinalizeZeroAmountInvoice            Optional[bool]     `json:"finalize_zero_amount_invoice,omitzero"`
	InvoiceFooter                        Optional[string]   `json:"invoice_footer,omitzero"`
	InvoiceGracePeriod                   Optional[int64]    `json:"invoice_grace_period,omitzero"`
	DocumentLocale                       Optional[string]   `json:"document_locale,omitzero"`
	EUTaxManagement                      Optional[bool]     `json:"eu_tax_management,omitzero"`
	PeriodicInvoiceIssuingDateAnchor     Optional[string]   `json:"periodic_invoice_issuing_date_anchor,omitzero"`
	PeriodicInvoiceIssuingDateAdjustment Optional[string]   `json:"periodic_invoice_issuing_date_adjustment,omitzero"`
	Logo                                 Optional[string]   `json:"logo,omitzero"`
	TaxCodes                             Optional[[]string] `json:"tax_codes,omitzero"`
	InvoiceCustomSectionCodes            Optional[[]string] `json:"invoice_custom_section_codes,omitzero"`
}

type BillingEntityCreateInput struct {
	BillingEntity *BillingEntityCreate `json:"billing_entity"`
}

type BillingEntity struct {
	BillingEntity *BillingEntityObject `json:"billing_entity"`
}

type BillingEntityUpdateInput struct {
	BillingEntity *BillingEntityUpdate `json:"billing_entity"`
}

type BillableMetricFilterObject struct {
	LagoID    string   `json:"lago_id"`
	Key       string   `json:"key"`
	Values    []string `json:"values"`
	CreatedAt string   `json:"created_at"`
	UpdatedAt string   `json:"updated_at"`
	DeletedAt *string  `json:"deleted_at"`
}

type BillableMetricEndpointObject struct {
	LagoID            string                        `json:"lago_id"`
	Name              string                        `json:"name"`
	Code              string                        `json:"code"`
	Description       *string                       `json:"description"`
	AggregationType   string                        `json:"aggregation_type"`
	WeightedInterval  *string                       `json:"weighted_interval"`
	Recurring         bool                          `json:"recurring"`
	RoundingFunction  *string                       `json:"rounding_function"`
	RoundingPrecision *int64                        `json:"rounding_precision"`
	FieldName         *string                       `json:"field_name"`
	Expression        *string                       `json:"expression"`
	CreatedAt         string                        `json:"created_at"`
	UpdatedAt         string                        `json:"updated_at"`
	DeletedAt         *string                       `json:"deleted_at"`
	Filters           *[]BillableMetricFilterObject `json:"filters,omitempty"`
}

type BillableMetricsPaginated struct {
	BillableMetrics []BillableMetricEndpointObject `json:"billable_metrics"`
	Meta            *CursorPaginationMeta          `json:"meta"`
}

type BillableMetricBaseInput struct {
	Name              Optional[string]                               `json:"name,omitzero"`
	Code              Optional[string]                               `json:"code,omitzero"`
	Description       Optional[string]                               `json:"description,omitzero"`
	FieldName         Optional[string]                               `json:"field_name,omitzero"`
	Expression        Optional[string]                               `json:"expression,omitzero"`
	RoundingPrecision Optional[int64]                                `json:"rounding_precision,omitzero"`
	AggregationType   Optional[string]                               `json:"aggregation_type,omitzero"`
	WeightedInterval  Optional[string]                               `json:"weighted_interval,omitzero"`
	Recurring         Optional[bool]                                 `json:"recurring,omitzero"`
	RoundingFunction  Optional[string]                               `json:"rounding_function,omitzero"`
	Filters           Optional[[]BillableMetricBaseInputFiltersItem] `json:"filters,omitzero"`
}

type BillableMetricBaseInputFiltersItem struct {
	Key    string   `json:"key"`
	Values []string `json:"values"`
}

type BillableMetricCreateInput struct {
	BillableMetric *BillableMetricCreate `json:"billable_metric"`
}

type BillableMetric struct {
	BillableMetric *BillableMetricEndpointObject `json:"billable_metric"`
}

type BillableMetricUpdateInput struct {
	BillableMetric *BillableMetricUpdate `json:"billable_metric"`
}

type EventObject struct {
	TransactionID           string         `json:"transaction_id"`
	ExternalContractID      *string        `json:"external_contract_id"`
	Code                    string         `json:"code"`
	PreciseTotalAmountCents *string        `json:"precise_total_amount_cents"`
	Properties              map[string]any `json:"properties"`
	Timestamp               string         `json:"timestamp"`
}

type EventsPaginated struct {
	Events []EventObject         `json:"events"`
	Meta   *CursorPaginationMeta `json:"meta"`
}

type EventInput struct {
	TransactionID           string                   `json:"transaction_id"`
	Code                    string                   `json:"code"`
	ExternalContractID      Optional[string]         `json:"external_contract_id,omitzero"`
	Timestamp               Optional[any]            `json:"timestamp,omitzero"`
	PreciseTotalAmountCents Optional[any]            `json:"precise_total_amount_cents,omitzero"`
	Properties              Optional[map[string]any] `json:"properties,omitzero"`
}

type EventCreateInput struct {
	Event *EventCreate `json:"event"`
}

type Event struct {
	Event *EventObject `json:"event"`
}

type EventBatchCreateInput struct {
	Events []EventInput `json:"events"`
}

type EventsCollection struct {
	Events []EventObject `json:"events"`
}

type CheckoutURLObject struct {
	LagoCustomerID      string `json:"lago_customer_id"`
	ExternalCustomerID  string `json:"external_customer_id"`
	PaymentProvider     string `json:"payment_provider"`
	PaymentProviderCode string `json:"payment_provider_code"`
	CheckoutURL         string `json:"checkout_url"`
}

type CheckoutURL struct {
	CheckoutURL *CheckoutURLObject `json:"checkout_url"`
}

type PaymentMethodObject struct {
	LagoID              string  `json:"lago_id"`
	LagoCustomerID      string  `json:"lago_customer_id"`
	ExternalCustomerID  string  `json:"external_customer_id"`
	IsDefault           bool    `json:"is_default"`
	PaymentProviderCode *string `json:"payment_provider_code"`
	PaymentProviderName *string `json:"payment_provider_name"`
	PaymentProviderType *string `json:"payment_provider_type"`
	ProviderMethodID    string  `json:"provider_method_id"`
	CreatedAt           string  `json:"created_at"`
	UpdatedAt           string  `json:"updated_at"`
	DeletedAt           *string `json:"deleted_at"`
}

type PaymentMethodsPaginated struct {
	PaymentMethods []PaymentMethodObject `json:"payment_methods"`
	Meta           *CursorPaginationMeta `json:"meta"`
}

type PaymentMethod struct {
	PaymentMethod *PaymentMethodObject `json:"payment_method"`
}

type ActivityLogObject struct {
	ActivityID             string         `json:"activity_id"`
	ActivityType           string         `json:"activity_type"`
	ActivitySource         string         `json:"activity_source"`
	ActivityObject         map[string]any `json:"activity_object"`
	ActivityObjectChanges  map[string]any `json:"activity_object_changes"`
	UserEmail              *string        `json:"user_email"`
	ResourceID             string         `json:"resource_id"`
	ResourceType           string         `json:"resource_type"`
	ExternalCustomerID     *string        `json:"external_customer_id"`
	ExternalSubscriptionID *string        `json:"external_subscription_id"`
	LoggedAt               string         `json:"logged_at"`
	CreatedAt              string         `json:"created_at"`
}

type ActivityLogsPaginated struct {
	ActivityLogs []ActivityLogObject   `json:"activity_logs"`
	Meta         *CursorPaginationMeta `json:"meta"`
}

type ActivityLog struct {
	ActivityLog *ActivityLogObject `json:"activity_log"`
}

type APILogObject struct {
	RequestID       string         `json:"request_id"`
	Client          string         `json:"client"`
	HttpMethod      string         `json:"http_method"`
	HttpStatus      int64          `json:"http_status"`
	RequestOrigin   string         `json:"request_origin"`
	RequestPath     string         `json:"request_path"`
	RequestBody     map[string]any `json:"request_body"`
	RequestResponse map[string]any `json:"request_response"`
	APIVersion      string         `json:"api_version"`
	LoggedAt        string         `json:"logged_at"`
	CreatedAt       string         `json:"created_at"`
}

type APILogsPaginated struct {
	APILogs []APILogObject        `json:"api_logs"`
	Meta    *CursorPaginationMeta `json:"meta"`
}

type APILog struct {
	APILog *APILogObject `json:"api_log"`
}

type SecurityLogObject struct {
	LogID      string         `json:"log_id"`
	LogType    string         `json:"log_type"`
	LogEvent   string         `json:"log_event"`
	UserEmail  *string        `json:"user_email"`
	Resources  map[string]any `json:"resources"`
	DeviceInfo map[string]any `json:"device_info"`
	LoggedAt   string         `json:"logged_at"`
	CreatedAt  string         `json:"created_at"`
}

type SecurityLogsPaginated struct {
	SecurityLogs []SecurityLogObject   `json:"security_logs"`
	Meta         *CursorPaginationMeta `json:"meta"`
}

type SecurityLog struct {
	SecurityLog *SecurityLogObject `json:"security_log"`
}

type WebhookEventTypeEnum string

type WebhookEndpointSigningKeyObject struct {
	LagoID    string `json:"lago_id"`
	SecretKey string `json:"secret_key"`
	CreatedAt string `json:"created_at"`
}

type WebhookEndpointObject struct {
	LagoID        string                             `json:"lago_id"`
	Name          *string                            `json:"name"`
	WebhookURL    string                             `json:"webhook_url"`
	SignatureAlgo string                             `json:"signature_algo"`
	EventTypes    []WebhookEventTypeEnum             `json:"event_types"`
	CreatedAt     string                             `json:"created_at"`
	UpdatedAt     string                             `json:"updated_at"`
	SigningKeys   *[]WebhookEndpointSigningKeyObject `json:"signing_keys,omitempty"`
}

type WebhookEndpointsPaginated struct {
	WebhookEndpoints []WebhookEndpointObject `json:"webhook_endpoints"`
	Meta             *CursorPaginationMeta   `json:"meta,omitempty"`
}

type WebhookEndpointBaseInput struct {
	Name          Optional[string]   `json:"name,omitzero"`
	WebhookURL    Optional[string]   `json:"webhook_url,omitzero"`
	SignatureAlgo Optional[string]   `json:"signature_algo,omitzero"`
	EventTypes    Optional[[]string] `json:"event_types,omitzero"`
}

type WebhookEndpointCreateInput struct {
	WebhookEndpoint *WebhookEndpointCreate `json:"webhook_endpoint"`
}

type WebhookEndpoint struct {
	WebhookEndpoint *WebhookEndpointObject `json:"webhook_endpoint"`
}

type WebhookEndpointUpdateInput struct {
	WebhookEndpoint *WebhookEndpointUpdate `json:"webhook_endpoint"`
}

type FeaturePrivilegeObject struct {
	LagoID        string   `json:"lago_id"`
	FeatureCode   string   `json:"feature_code"`
	Code          string   `json:"code"`
	Name          *string  `json:"name"`
	ValueType     string   `json:"value_type"`
	SelectOptions []string `json:"select_options"`
	CreatedAt     string   `json:"created_at"`
	UpdatedAt     string   `json:"updated_at"`
	DeletedAt     *string  `json:"deleted_at"`
}

type FeatureObject struct {
	LagoID      string                    `json:"lago_id"`
	Code        string                    `json:"code"`
	Name        *string                   `json:"name"`
	Description *string                   `json:"description"`
	CreatedAt   string                    `json:"created_at"`
	UpdatedAt   string                    `json:"updated_at"`
	DeletedAt   *string                   `json:"deleted_at"`
	Privileges  *[]FeaturePrivilegeObject `json:"privileges,omitempty"`
}

type FeaturesPaginated struct {
	Features []FeatureObject       `json:"features"`
	Meta     *CursorPaginationMeta `json:"meta"`
}

type FeaturePrivilegeBaseInput struct {
	Code          string             `json:"code"`
	Name          Optional[string]   `json:"name,omitzero"`
	ValueType     Optional[string]   `json:"value_type,omitzero"`
	SelectOptions Optional[[]string] `json:"select_options,omitzero"`
}

type FeatureCreateInput struct {
	Feature *FeatureCreate `json:"feature"`
}

type Feature struct {
	Feature *FeatureObject `json:"feature"`
}

type FeatureUpdateInput struct {
	Feature *FeatureUpdate `json:"feature"`
}

type FeaturePrivilegesCollection struct {
	Privileges []FeaturePrivilegeObject `json:"privileges"`
}

type FeaturePrivilegeCreateInput struct {
	Privilege *FeaturePrivilegeCreate `json:"privilege"`
}

type FeaturePrivilege struct {
	Privilege *FeaturePrivilegeObject `json:"privilege"`
}

type FeaturePrivilegeUpdateInput struct {
	Privilege *FeaturePrivilegeUpdate `json:"privilege"`
}

type CatalogWalletSelectorObject struct {
	Type               string  `json:"type"`
	Code               string  `json:"code"`
	WithProductFilters *bool   `json:"with_product_filters,omitempty"`
	ProductCode        *string `json:"product_code,omitempty"`
}

type CatalogWalletAppliesToObject struct {
	Include []CatalogWalletSelectorObject `json:"include"`
}

type PlanWalletObject struct {
	LagoID              string                        `json:"lago_id"`
	PlanCode            string                        `json:"plan_code"`
	Code                string                        `json:"code"`
	Name                *string                       `json:"name"`
	InvoiceDisplayName  *string                       `json:"invoice_display_name"`
	Currency            string                        `json:"currency"`
	TaxApplication      string                        `json:"tax_application"`
	Priority            int64                         `json:"priority"`
	TopUpMinAmountCents *int64                        `json:"top_up_min_amount_cents"`
	TopUpMaxAmountCents *int64                        `json:"top_up_max_amount_cents"`
	AppliesTo           *CatalogWalletAppliesToObject `json:"applies_to"`
	CreatedAt           string                        `json:"created_at"`
	UpdatedAt           string                        `json:"updated_at"`
	DeletedAt           *string                       `json:"deleted_at"`
	Taxes               *[]TaxObject                  `json:"taxes,omitempty"`
	Metadata            *map[string]any               `json:"metadata,omitempty"`
}

type PlanWalletsPaginated struct {
	PlanWallets []PlanWalletObject    `json:"plan_wallets"`
	Meta        *CursorPaginationMeta `json:"meta"`
}

type CatalogWalletSelectorInput struct {
	Type               string           `json:"type"`
	Code               string           `json:"code"`
	ProductCode        Optional[string] `json:"product_code,omitzero"`
	WithProductFilters Optional[bool]   `json:"with_product_filters,omitzero"`
}

type CatalogWalletAppliesToInput struct {
	Include Optional[[]CatalogWalletSelectorInput] `json:"include,omitzero"`
}

type PlanWalletCreateInput struct {
	PlanWallet *PlanWalletCreate `json:"plan_wallet"`
}

type PlanWallet struct {
	PlanWallet *PlanWalletObject `json:"plan_wallet"`
}

type PlanWalletUpdateInput struct {
	PlanWallet *PlanWalletUpdate `json:"plan_wallet"`
}

type ContractWalletObject struct {
	LagoID                   string                        `json:"lago_id"`
	LagoContractID           string                        `json:"lago_contract_id"`
	ExternalContractID       string                        `json:"external_contract_id"`
	ContractCode             *string                       `json:"contract_code"`
	ExternalCustomerID       string                        `json:"external_customer_id"`
	Code                     string                        `json:"code"`
	Name                     *string                       `json:"name"`
	InvoiceDisplayName       *string                       `json:"invoice_display_name"`
	Currency                 string                        `json:"currency"`
	TaxApplication           string                        `json:"tax_application"`
	Priority                 int64                         `json:"priority"`
	TopUpMinAmountCents      *int64                        `json:"top_up_min_amount_cents"`
	TopUpMaxAmountCents      *int64                        `json:"top_up_max_amount_cents"`
	AppliesTo                *CatalogWalletAppliesToObject `json:"applies_to"`
	BalanceCents             int64                         `json:"balance_cents"`
	OngoingBalanceCents      int64                         `json:"ongoing_balance_cents"`
	LastOngoingBalanceSyncAt *string                       `json:"last_ongoing_balance_sync_at"`
	TerminatedAt             *string                       `json:"terminated_at"`
	CreatedAt                string                        `json:"created_at"`
	UpdatedAt                string                        `json:"updated_at"`
	DeletedAt                *string                       `json:"deleted_at"`
	Taxes                    *[]TaxObject                  `json:"taxes,omitempty"`
	Metadata                 *map[string]any               `json:"metadata,omitempty"`
}

type ContractWalletsPaginated struct {
	ContractWallets []ContractWalletObject `json:"contract_wallets"`
	Meta            *CursorPaginationMeta  `json:"meta"`
}

type ContractWalletCreateInput struct {
	ContractWallet *ContractWalletCreate `json:"contract_wallet"`
}

type ContractWallet struct {
	ContractWallet *ContractWalletObject `json:"contract_wallet"`
}

type ContractWalletUpdateInput struct {
	ContractWallet *ContractWalletUpdate `json:"contract_wallet"`
}

type ContractWalletTransactionObject struct {
	LagoID                     string  `json:"lago_id"`
	LagoWalletID               string  `json:"lago_wallet_id"`
	WalletCode                 string  `json:"wallet_code"`
	LagoInvoiceID              *string `json:"lago_invoice_id"`
	LagoCreditAllocationID     *string `json:"lago_credit_allocation_id"`
	CreditAllocationCode       *string `json:"credit_allocation_code"`
	Direction                  string  `json:"direction"`
	Status                     string  `json:"status"`
	Reason                     string  `json:"reason"`
	AllocationType             *string `json:"allocation_type"`
	Currency                   string  `json:"currency"`
	PurchaseAmountCents        *int64  `json:"purchase_amount_cents"`
	CreditAmountCents          int64   `json:"credit_amount_cents"`
	RemainingCreditAmountCents *int64  `json:"remaining_credit_amount_cents"`
	Priority                   *int64  `json:"priority"`
	SettledAt                  *string `json:"settled_at"`
	FailedAt                   *string `json:"failed_at"`
	CreatedAt                  string  `json:"created_at"`
	UpdatedAt                  string  `json:"updated_at"`
}

type ContractWalletTransactionsPaginated struct {
	WalletTransactions []ContractWalletTransactionObject `json:"wallet_transactions"`
	Meta               *CursorPaginationMeta             `json:"meta"`
}

type ContractWalletTransaction struct {
	WalletTransaction *ContractWalletTransactionObject `json:"wallet_transaction"`
}

type AlertThresholdObject struct {
	Code      *string  `json:"code"`
	Value     string   `json:"value"`
	Recurring bool     `json:"recurring"`
	NotifyOn  []string `json:"notify_on"`
}

type CatalogWalletAlertObject struct {
	LagoID             string                 `json:"lago_id"`
	LagoWalletID       string                 `json:"lago_wallet_id"`
	WalletCode         string                 `json:"wallet_code"`
	Currency           string                 `json:"currency"`
	PlanCode           *string                `json:"plan_code"`
	LagoContractID     *string                `json:"lago_contract_id"`
	ExternalContractID *string                `json:"external_contract_id"`
	ContractCode       *string                `json:"contract_code"`
	ExternalCustomerID *string                `json:"external_customer_id"`
	Code               string                 `json:"code"`
	Name               *string                `json:"name"`
	AlertType          string                 `json:"alert_type"`
	Direction          string                 `json:"direction"`
	Thresholds         []AlertThresholdObject `json:"thresholds"`
	PreviousValue      *string                `json:"previous_value"`
	LastProcessedAt    *string                `json:"last_processed_at"`
	CreatedAt          string                 `json:"created_at"`
	UpdatedAt          string                 `json:"updated_at"`
}

type CatalogWalletAlertsCollection struct {
	Alerts []CatalogWalletAlertObject `json:"alerts"`
}

type CatalogWalletAlertThresholdInput struct {
	Code      Optional[string]   `json:"code,omitzero"`
	Value     any                `json:"value"`
	Recurring Optional[bool]     `json:"recurring,omitzero"`
	NotifyOn  Optional[[]string] `json:"notify_on,omitzero"`
}

type CatalogWalletAlertCreateInput struct {
	Alert *CatalogWalletAlertCreate `json:"alert"`
}

type CatalogWalletAlert struct {
	Alert *CatalogWalletAlertObject `json:"alert"`
}

type CatalogWalletAlertUpdateInput struct {
	Alert *CatalogWalletAlertUpdate `json:"alert"`
}

type ContractAlertScopeObject struct {
	Type               string    `json:"type"`
	ProductCode        string    `json:"product_code"`
	ProductFilterCodes *[]string `json:"product_filter_codes,omitempty"`
	WithProductFilters *bool     `json:"with_product_filters,omitempty"`
}

type ContractAlertWindowObject struct {
	Type string `json:"type"`
}

type ContractAlertObject struct {
	LagoID             string                     `json:"lago_id"`
	ExternalContractID string                     `json:"external_contract_id"`
	Code               string                     `json:"code"`
	Name               *string                    `json:"name"`
	AlertType          string                     `json:"alert_type"`
	Scope              []ContractAlertScopeObject `json:"scope"`
	Window             *ContractAlertWindowObject `json:"window,omitempty"`
	Direction          string                     `json:"direction"`
	Thresholds         []AlertThresholdObject     `json:"thresholds"`
	PreviousValue      string                     `json:"previous_value"`
	LastProcessedAt    *string                    `json:"last_processed_at"`
	CreatedAt          string                     `json:"created_at"`
	UpdatedAt          string                     `json:"updated_at"`
	DeletedAt          *string                    `json:"deleted_at"`
}

type ContractAlertsPaginated struct {
	Alerts []ContractAlertObject `json:"alerts"`
	Meta   *CursorPaginationMeta `json:"meta"`
}

type ContractAlertScopeInput struct {
	Type               string             `json:"type"`
	ProductCode        string             `json:"product_code"`
	ProductFilterCodes Optional[[]string] `json:"product_filter_codes,omitzero"`
	WithProductFilters Optional[bool]     `json:"with_product_filters,omitzero"`
}

type ContractAlertWindowInput struct {
	Type string `json:"type"`
}

type AlertThresholdInput struct {
	Code      Optional[string]   `json:"code,omitzero"`
	Value     any                `json:"value"`
	Recurring Optional[bool]     `json:"recurring,omitzero"`
	NotifyOn  Optional[[]string] `json:"notify_on,omitzero"`
}

type ContractAlertCreateInput struct {
	Alert *ContractAlertCreate `json:"alert"`
}

type ContractAlert struct {
	Alert *ContractAlertObject `json:"alert"`
}

type ContractAlertUpdateInput struct {
	Alert *ContractAlertUpdate `json:"alert"`
}

type PlanEntitlementValueObject struct {
	PrivilegeCode string `json:"privilege_code"`
	Value         any    `json:"value"`
}

type PlanEntitlementObject struct {
	LagoID      string                       `json:"lago_id"`
	PlanCode    *string                      `json:"plan_code"`
	FeatureCode string                       `json:"feature_code"`
	Values      []PlanEntitlementValueObject `json:"values"`
	CreatedAt   string                       `json:"created_at"`
	UpdatedAt   string                       `json:"updated_at"`
	DeletedAt   *string                      `json:"deleted_at"`
}

type PlanEntitlementsCollection struct {
	PlanEntitlements []PlanEntitlementObject `json:"plan_entitlements"`
	Meta             *CursorPaginationMeta   `json:"meta,omitempty"`
}

type EntitlementCreateValue struct {
	PrivilegeCode string `json:"privilege_code"`
	Value         any    `json:"value"`
}

type EntitlementCreate struct {
	FeatureCode string                   `json:"feature_code"`
	Values      []EntitlementCreateValue `json:"values,omitempty"`
}

type EntitlementCreateInput struct {
	Entitlement *EntitlementCreate `json:"entitlement"`
}

type PlanEntitlementValueInput struct {
	Value any `json:"value"`
}

type ContractEntitlementValueInput struct {
	Value any `json:"value"`
}

type PlanEntitlement struct {
	PlanEntitlement *PlanEntitlementObject `json:"plan_entitlement"`
}

type ContractEntitlementValueObject struct {
	PrivilegeCode string `json:"privilege_code"`
	Value         any    `json:"value"`
	PlanValue     any    `json:"plan_value"`
	Source        string `json:"source"`
}

type ContractEntitlementObject struct {
	LagoContractID string                           `json:"lago_contract_id"`
	FeatureCode    string                           `json:"feature_code"`
	Source         string                           `json:"source"`
	Values         []ContractEntitlementValueObject `json:"values"`
}

type ContractEntitlementsCollection struct {
	Entitlements []ContractEntitlementObject `json:"contract_entitlements"`
	Meta         *CursorPaginationMeta       `json:"meta,omitempty"`
}

type ContractEntitlement struct {
	Entitlement *ContractEntitlementObject `json:"contract_entitlement"`
}

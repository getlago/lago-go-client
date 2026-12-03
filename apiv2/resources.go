// Code generated from Lago OpenAPI 7991669dbcb1b97b6fa841b1e8114efe97d0a9b3; DO NOT EDIT.

package apiv2

type resource struct {
	client  *Client
	parents map[string]string
}

func (r resource) identifiers(child map[string]string) map[string]string {
	result := make(map[string]string, len(r.parents)+len(child))
	for key, value := range r.parents {
		result[key] = value
	}
	for key, value := range child {
		result[key] = value
	}
	return result
}

func (c *Client) Tax() *TaxService {
	return &TaxService{resource{client: c, parents: map[string]string{}}}
}
func (c *Client) ProductCategory() *ProductCategoryService {
	return &ProductCategoryService{resource{client: c, parents: map[string]string{}}}
}
func (c *Client) Product() *ProductService {
	return &ProductService{resource{client: c, parents: map[string]string{}}}
}
func (c *Client) ProductFilter(productCode string) *ProductFilterService {
	return &ProductFilterService{resource{client: c, parents: map[string]string{"product_code": productCode}}}
}
func (c *Client) RateCard() *RateCardService {
	return &RateCardService{resource{client: c, parents: map[string]string{}}}
}
func (c *Client) RateCardRate(rateCardCode string) *RateCardRateService {
	return &RateCardRateService{resource{client: c, parents: map[string]string{"rate_card_code": rateCardCode}}}
}
func (c *Client) Plan() *CatalogPlanService {
	return &CatalogPlanService{resource{client: c, parents: map[string]string{}}}
}
func (c *Client) PlanAppliedRateCard(planCode string) *PlanAppliedRateCardService {
	return &PlanAppliedRateCardService{resource{client: c, parents: map[string]string{"plan_code": planCode}}}
}
func (c *Client) PlanRatePhase(planCode string, appliedRateCardCode string) *PlanRatePhaseService {
	return &PlanRatePhaseService{resource{client: c, parents: map[string]string{"plan_code": planCode, "applied_rate_card_code": appliedRateCardCode}}}
}
func (c *Client) ContractAppliedRateCard(contractExternalID string) *ContractAppliedRateCardService {
	return &ContractAppliedRateCardService{resource{client: c, parents: map[string]string{"contract_external_id": contractExternalID}}}
}
func (c *Client) ContractRatePhase(contractExternalID string, appliedRateCardCode string) *ContractRatePhaseService {
	return &ContractRatePhaseService{resource{client: c, parents: map[string]string{"contract_external_id": contractExternalID, "applied_rate_card_code": appliedRateCardCode}}}
}
func (c *Client) Contract() *ContractService {
	return &ContractService{resource{client: c, parents: map[string]string{}}}
}
func (c *Client) Invoice() *InvoiceService {
	return &InvoiceService{resource{client: c, parents: map[string]string{}}}
}
func (c *Client) Fee() *FeeService {
	return &FeeService{resource{client: c, parents: map[string]string{}}}
}
func (c *Client) Payment() *PaymentService {
	return &PaymentService{resource{client: c, parents: map[string]string{}}}
}
func (c *Client) PaymentRequest() *PaymentRequestService {
	return &PaymentRequestService{resource{client: c, parents: map[string]string{}}}
}
func (c *Client) PaymentReceipt() *PaymentReceiptService {
	return &PaymentReceiptService{resource{client: c, parents: map[string]string{}}}
}
func (c *Client) CreditNote() *CreditNoteService {
	return &CreditNoteService{resource{client: c, parents: map[string]string{}}}
}
func (c *Client) Customer() *CustomerService {
	return &CustomerService{resource{client: c, parents: map[string]string{}}}
}
func (c *Client) Organization() *OrganizationService {
	return &OrganizationService{resource{client: c, parents: map[string]string{}}}
}
func (c *Client) BillingEntity() *BillingEntityService {
	return &BillingEntityService{resource{client: c, parents: map[string]string{}}}
}
func (c *Client) BillableMetric() *BillableMetricService {
	return &BillableMetricService{resource{client: c, parents: map[string]string{}}}
}
func (c *Client) Event() *EventService {
	return &EventService{resource{client: c, parents: map[string]string{}}}
}
func (c *Client) ActivityLog() *ActivityLogService {
	return &ActivityLogService{resource{client: c, parents: map[string]string{}}}
}
func (c *Client) APILog() *APILogService {
	return &APILogService{resource{client: c, parents: map[string]string{}}}
}
func (c *Client) SecurityLog() *SecurityLogService {
	return &SecurityLogService{resource{client: c, parents: map[string]string{}}}
}
func (c *Client) WebhookEndpoint() *WebhookEndpointService {
	return &WebhookEndpointService{resource{client: c, parents: map[string]string{}}}
}
func (c *Client) Feature() *FeatureService {
	return &FeatureService{resource{client: c, parents: map[string]string{}}}
}
func (c *Client) FeaturePrivilege(featureCode string) *FeaturePrivilegeService {
	return &FeaturePrivilegeService{resource{client: c, parents: map[string]string{"feature_code": featureCode}}}
}
func (c *Client) PlanWallet(planCode string) *PlanWalletService {
	return &PlanWalletService{resource{client: c, parents: map[string]string{"plan_code": planCode}}}
}
func (c *Client) ContractWallet(contractExternalID string) *ContractWalletService {
	return &ContractWalletService{resource{client: c, parents: map[string]string{"contract_external_id": contractExternalID}}}
}
func (c *Client) ContractWalletTransaction(contractExternalID string, walletCode string) *ContractWalletTransactionService {
	return &ContractWalletTransactionService{resource{client: c, parents: map[string]string{"contract_external_id": contractExternalID, "wallet_code": walletCode}}}
}
func (c *Client) PlanWalletAlert(planCode string, walletCode string) *PlanWalletAlertService {
	return &PlanWalletAlertService{resource{client: c, parents: map[string]string{"plan_code": planCode, "wallet_code": walletCode}}}
}
func (c *Client) ContractWalletAlert(contractExternalID string, walletCode string) *ContractWalletAlertService {
	return &ContractWalletAlertService{resource{client: c, parents: map[string]string{"contract_external_id": contractExternalID, "wallet_code": walletCode}}}
}
func (c *Client) ContractAlert(contractExternalID string) *ContractAlertService {
	return &ContractAlertService{resource{client: c, parents: map[string]string{"contract_external_id": contractExternalID}}}
}
func (c *Client) PlanEntitlement(planCode string) *PlanEntitlementService {
	return &PlanEntitlementService{resource{client: c, parents: map[string]string{"plan_code": planCode}}}
}
func (c *Client) ContractEntitlement(contractExternalID string) *ContractEntitlementService {
	return &ContractEntitlementService{resource{client: c, parents: map[string]string{"contract_external_id": contractExternalID}}}
}

func (c *Client) CatalogPlan() *CatalogPlanService { return c.Plan() }

func mergeQuery(options []Query) Query {
	result := Query{}
	for _, option := range options {
		for key, value := range option {
			result[key] = value
		}
	}
	return result
}

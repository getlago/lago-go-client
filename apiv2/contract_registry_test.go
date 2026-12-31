// Code generated from Lago OpenAPI 7991669dbcb1b97b6fa841b1e8114efe97d0a9b3; DO NOT EDIT.

package apiv2

import (
	"context"
	"encoding/json"
)

var operationCalls = map[string]func(*Client, context.Context, any, Query, map[string]string) (any, error){
	"findAllTaxes": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		return c.Tax().GetList(ctx, query)
	},
	"createTax": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		typed, err := decodeOperationInput[*TaxCreate](input)
		if err != nil {
			return nil, err
		}
		return c.Tax().Create(ctx, typed, query)
	},
	"findTax": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		return c.Tax().Get(ctx, ids["code"], query)
	},
	"updateTax": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		typed, err := decodeOperationInput[*TaxUpdate](input)
		if err != nil {
			return nil, err
		}
		return c.Tax().Update(ctx, typed, ids["code"], query)
	},
	"patchTax": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		typed, err := decodeOperationInput[*TaxUpdate](input)
		if err != nil {
			return nil, err
		}
		return c.Tax().Patch(ctx, typed, ids["code"], query)
	},
	"destroyTax": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		return c.Tax().Delete(ctx, ids["code"], query)
	},
	"findAllProductCategories": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		return c.ProductCategory().GetList(ctx, query)
	},
	"createProductCategory": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		typed, err := decodeOperationInput[*ProductCategoryCreate](input)
		if err != nil {
			return nil, err
		}
		return c.ProductCategory().Create(ctx, typed, query)
	},
	"findProductCategory": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		return c.ProductCategory().Get(ctx, ids["code"], query)
	},
	"updateProductCategory": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		typed, err := decodeOperationInput[*ProductCategoryUpdate](input)
		if err != nil {
			return nil, err
		}
		return c.ProductCategory().Update(ctx, typed, ids["code"], query)
	},
	"patchProductCategory": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		typed, err := decodeOperationInput[*ProductCategoryUpdate](input)
		if err != nil {
			return nil, err
		}
		return c.ProductCategory().Patch(ctx, typed, ids["code"], query)
	},
	"destroyProductCategory": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		return c.ProductCategory().Delete(ctx, ids["code"], query)
	},
	"findAllProducts": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		return c.Product().GetList(ctx, query)
	},
	"createProduct": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		typed, err := decodeOperationInput[*ProductCreate](input)
		if err != nil {
			return nil, err
		}
		return c.Product().Create(ctx, typed, query)
	},
	"findProduct": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		return c.Product().Get(ctx, ids["code"], query)
	},
	"updateProduct": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		typed, err := decodeOperationInput[*ProductUpdate](input)
		if err != nil {
			return nil, err
		}
		return c.Product().Update(ctx, typed, ids["code"], query)
	},
	"patchProduct": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		typed, err := decodeOperationInput[*ProductUpdate](input)
		if err != nil {
			return nil, err
		}
		return c.Product().Patch(ctx, typed, ids["code"], query)
	},
	"destroyProduct": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		return c.Product().Delete(ctx, ids["code"], query)
	},
	"findAllProductFilters": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		return c.ProductFilter(ids["product_code"]).GetList(ctx, query)
	},
	"createProductFilter": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		typed, err := decodeOperationInput[*ProductFilterCreate](input)
		if err != nil {
			return nil, err
		}
		return c.ProductFilter(ids["product_code"]).Create(ctx, typed, query)
	},
	"findProductFilter": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		return c.ProductFilter(ids["product_code"]).Get(ctx, ids["code"], query)
	},
	"updateProductFilter": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		typed, err := decodeOperationInput[*ProductFilterUpdate](input)
		if err != nil {
			return nil, err
		}
		return c.ProductFilter(ids["product_code"]).Update(ctx, typed, ids["code"], query)
	},
	"patchProductFilter": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		typed, err := decodeOperationInput[*ProductFilterUpdate](input)
		if err != nil {
			return nil, err
		}
		return c.ProductFilter(ids["product_code"]).Patch(ctx, typed, ids["code"], query)
	},
	"destroyProductFilter": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		return c.ProductFilter(ids["product_code"]).Delete(ctx, ids["code"], query)
	},
	"findAllRateCards": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		return c.RateCard().GetList(ctx, query)
	},
	"createRateCard": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		typed, err := decodeOperationInput[*RateCardCreate](input)
		if err != nil {
			return nil, err
		}
		return c.RateCard().Create(ctx, typed, query)
	},
	"findRateCard": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		return c.RateCard().Get(ctx, ids["code"], query)
	},
	"updateRateCard": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		typed, err := decodeOperationInput[*RateCardUpdate](input)
		if err != nil {
			return nil, err
		}
		return c.RateCard().Update(ctx, typed, ids["code"], query)
	},
	"patchRateCard": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		typed, err := decodeOperationInput[*RateCardUpdate](input)
		if err != nil {
			return nil, err
		}
		return c.RateCard().Patch(ctx, typed, ids["code"], query)
	},
	"destroyRateCard": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		return c.RateCard().Delete(ctx, ids["code"], query)
	},
	"findAllRateCardRates": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		return c.RateCardRate(ids["rate_card_code"]).GetList(ctx, query)
	},
	"createRateCardRate": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		typed, err := decodeOperationInput[*RateCardRateCreate](input)
		if err != nil {
			return nil, err
		}
		return c.RateCardRate(ids["rate_card_code"]).Create(ctx, typed, query)
	},
	"findRateCardRate": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		return c.RateCardRate(ids["rate_card_code"]).Get(ctx, ids["code"], query)
	},
	"updateRateCardRate": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		typed, err := decodeOperationInput[*RateCardRateUpdate](input)
		if err != nil {
			return nil, err
		}
		return c.RateCardRate(ids["rate_card_code"]).Update(ctx, typed, ids["code"], query)
	},
	"patchRateCardRate": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		typed, err := decodeOperationInput[*RateCardRateUpdate](input)
		if err != nil {
			return nil, err
		}
		return c.RateCardRate(ids["rate_card_code"]).Patch(ctx, typed, ids["code"], query)
	},
	"destroyRateCardRate": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		return c.RateCardRate(ids["rate_card_code"]).Delete(ctx, ids["code"], query)
	},
	"findAllCatalogPlans": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		return c.Plan().GetList(ctx, query)
	},
	"createCatalogPlan": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		typed, err := decodeOperationInput[*CatalogPlanCreate](input)
		if err != nil {
			return nil, err
		}
		return c.Plan().Create(ctx, typed, query)
	},
	"findCatalogPlan": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		return c.Plan().Get(ctx, ids["code"], query)
	},
	"updateCatalogPlan": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		typed, err := decodeOperationInput[*CatalogPlanUpdate](input)
		if err != nil {
			return nil, err
		}
		return c.Plan().Update(ctx, typed, ids["code"], query)
	},
	"patchCatalogPlan": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		typed, err := decodeOperationInput[*CatalogPlanUpdate](input)
		if err != nil {
			return nil, err
		}
		return c.Plan().Patch(ctx, typed, ids["code"], query)
	},
	"findAllPlanAppliedRateCards": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		return c.PlanAppliedRateCard(ids["plan_code"]).GetList(ctx, query)
	},
	"createPlanAppliedRateCard": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		typed, err := decodeOperationInput[*PlanAppliedRateCardCreate](input)
		if err != nil {
			return nil, err
		}
		return c.PlanAppliedRateCard(ids["plan_code"]).Create(ctx, typed, query)
	},
	"findPlanAppliedRateCard": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		return c.PlanAppliedRateCard(ids["plan_code"]).Get(ctx, ids["code"], query)
	},
	"updatePlanAppliedRateCard": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		typed, err := decodeOperationInput[*PlanAppliedRateCardUpdate](input)
		if err != nil {
			return nil, err
		}
		return c.PlanAppliedRateCard(ids["plan_code"]).Update(ctx, typed, ids["code"], query)
	},
	"patchPlanAppliedRateCard": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		typed, err := decodeOperationInput[*PlanAppliedRateCardUpdate](input)
		if err != nil {
			return nil, err
		}
		return c.PlanAppliedRateCard(ids["plan_code"]).Patch(ctx, typed, ids["code"], query)
	},
	"destroyPlanAppliedRateCard": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		return c.PlanAppliedRateCard(ids["plan_code"]).Delete(ctx, ids["code"], query)
	},
	"findAllPlanRatePhases": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		return c.PlanRatePhase(ids["plan_code"], ids["applied_rate_card_code"]).GetList(ctx, query)
	},
	"createPlanRatePhase": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		typed, err := decodeOperationInput[*RatePhaseCreate](input)
		if err != nil {
			return nil, err
		}
		return c.PlanRatePhase(ids["plan_code"], ids["applied_rate_card_code"]).Create(ctx, typed, query)
	},
	"updatePlanRatePhase": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		typed, err := decodeOperationInput[*RatePhaseUpdate](input)
		if err != nil {
			return nil, err
		}
		return c.PlanRatePhase(ids["plan_code"], ids["applied_rate_card_code"]).Update(ctx, typed, ids["code"], query)
	},
	"patchPlanRatePhase": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		typed, err := decodeOperationInput[*RatePhaseUpdate](input)
		if err != nil {
			return nil, err
		}
		return c.PlanRatePhase(ids["plan_code"], ids["applied_rate_card_code"]).Patch(ctx, typed, ids["code"], query)
	},
	"destroyPlanRatePhase": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		return c.PlanRatePhase(ids["plan_code"], ids["applied_rate_card_code"]).Delete(ctx, ids["code"], query)
	},
	"findAllContractAppliedRateCards": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		return c.ContractAppliedRateCard(ids["contract_external_id"]).GetList(ctx, query)
	},
	"createContractAppliedRateCard": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		typed, err := decodeOperationInput[*ContractAppliedRateCardCreate](input)
		if err != nil {
			return nil, err
		}
		return c.ContractAppliedRateCard(ids["contract_external_id"]).Create(ctx, typed, query)
	},
	"findContractAppliedRateCard": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		return c.ContractAppliedRateCard(ids["contract_external_id"]).Get(ctx, ids["code"], query)
	},
	"updateContractAppliedRateCard": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		typed, err := decodeOperationInput[*ContractAppliedRateCardUpdate](input)
		if err != nil {
			return nil, err
		}
		return c.ContractAppliedRateCard(ids["contract_external_id"]).Update(ctx, typed, ids["code"], query)
	},
	"patchContractAppliedRateCard": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		typed, err := decodeOperationInput[*ContractAppliedRateCardUpdate](input)
		if err != nil {
			return nil, err
		}
		return c.ContractAppliedRateCard(ids["contract_external_id"]).Patch(ctx, typed, ids["code"], query)
	},
	"destroyContractAppliedRateCard": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		return c.ContractAppliedRateCard(ids["contract_external_id"]).Delete(ctx, ids["code"], query)
	},
	"findAllContractRatePhases": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		return c.ContractRatePhase(ids["contract_external_id"], ids["applied_rate_card_code"]).GetList(ctx, query)
	},
	"createContractRatePhase": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		typed, err := decodeOperationInput[*RatePhaseCreate](input)
		if err != nil {
			return nil, err
		}
		return c.ContractRatePhase(ids["contract_external_id"], ids["applied_rate_card_code"]).Create(ctx, typed, query)
	},
	"updateContractRatePhase": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		typed, err := decodeOperationInput[*RatePhaseUpdate](input)
		if err != nil {
			return nil, err
		}
		return c.ContractRatePhase(ids["contract_external_id"], ids["applied_rate_card_code"]).Update(ctx, typed, ids["code"], query)
	},
	"patchContractRatePhase": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		typed, err := decodeOperationInput[*RatePhaseUpdate](input)
		if err != nil {
			return nil, err
		}
		return c.ContractRatePhase(ids["contract_external_id"], ids["applied_rate_card_code"]).Patch(ctx, typed, ids["code"], query)
	},
	"destroyContractRatePhase": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		return c.ContractRatePhase(ids["contract_external_id"], ids["applied_rate_card_code"]).Delete(ctx, ids["code"], query)
	},
	"findAllContracts": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		return c.Contract().GetList(ctx, query)
	},
	"createContract": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		typed, err := decodeOperationInput[*ContractCreate](input)
		if err != nil {
			return nil, err
		}
		return c.Contract().Create(ctx, typed, query)
	},
	"findContract": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		return c.Contract().Get(ctx, ids["external_id"], query)
	},
	"updateContract": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		typed, err := decodeOperationInput[*ContractUpdate](input)
		if err != nil {
			return nil, err
		}
		return c.Contract().Update(ctx, typed, ids["external_id"], query)
	},
	"patchContract": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		typed, err := decodeOperationInput[*ContractUpdate](input)
		if err != nil {
			return nil, err
		}
		return c.Contract().Patch(ctx, typed, ids["external_id"], query)
	},
	"destroyContract": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		return c.Contract().Delete(ctx, ids["external_id"], query)
	},
	"publishContract": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		return c.Contract().Publish(ctx, ids["external_id"], query)
	},
	"findContractCurrentUsage": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		return c.Contract().CurrentUsage(ctx, ids["external_id"], query)
	},
	"findAllInvoices": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		return c.Invoice().GetList(ctx, query)
	},
	"findInvoice": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		return c.Invoice().Get(ctx, ids["lago_id"], query)
	},
	"updateInvoice": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		typed, err := decodeOperationInput[*InvoiceUpdate](input)
		if err != nil {
			return nil, err
		}
		return c.Invoice().Update(ctx, typed, ids["lago_id"], query)
	},
	"patchInvoice": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		typed, err := decodeOperationInput[*InvoiceUpdate](input)
		if err != nil {
			return nil, err
		}
		return c.Invoice().Patch(ctx, typed, ids["lago_id"], query)
	},
	"destroyInvoice": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		return c.Invoice().Delete(ctx, ids["lago_id"], query)
	},
	"voidInvoice": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		typed, err := decodeOperationInput[*VoidInvoiceInput](input)
		if err != nil {
			return nil, err
		}
		return c.Invoice().Void(ctx, ids["lago_id"], typed, query)
	},
	"loseDisputeInvoice": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		return c.Invoice().LoseDispute(ctx, ids["lago_id"], query)
	},
	"downloadPdfInvoice": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		return c.Invoice().DownloadPDF(ctx, ids["lago_id"], query)
	},
	"resendEmailInvoice": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		typed, err := decodeOperationInput[*ResendEmailInput](input)
		if err != nil {
			return nil, err
		}
		return nil, c.Invoice().ResendEmail(ctx, ids["lago_id"], typed, query)
	},
	"retryTaxesInvoice": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		return c.Invoice().RetryTaxes(ctx, ids["lago_id"], query)
	},
	"retryPaymentInvoice": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		typed, err := decodeOperationInput[*RetryInvoicePaymentInput](input)
		if err != nil {
			return nil, err
		}
		return nil, c.Invoice().RetryPayment(ctx, ids["lago_id"], typed, query)
	},
	"finalizeInvoice": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		return c.Invoice().Finalize(ctx, ids["lago_id"], query)
	},
	"refreshInvoice": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		return c.Invoice().Refresh(ctx, ids["lago_id"], query)
	},
	"createInvoicePaymentUrl": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		return c.Invoice().PaymentURL(ctx, ids["lago_id"], query)
	},
	"findAllFees": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		return c.Fee().GetList(ctx, query)
	},
	"findFee": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		return c.Fee().Get(ctx, ids["lago_id"], query)
	},
	"updateFee": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		typed, err := decodeOperationInput[*FeeUpdate](input)
		if err != nil {
			return nil, err
		}
		return c.Fee().Update(ctx, typed, ids["lago_id"], query)
	},
	"patchFee": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		typed, err := decodeOperationInput[*FeeUpdate](input)
		if err != nil {
			return nil, err
		}
		return c.Fee().Patch(ctx, typed, ids["lago_id"], query)
	},
	"destroyFee": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		return c.Fee().Delete(ctx, ids["lago_id"], query)
	},
	"findAllPayments": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		return c.Payment().GetList(ctx, query)
	},
	"createPayment": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		typed, err := decodeOperationInput[*PaymentCreate](input)
		if err != nil {
			return nil, err
		}
		return c.Payment().Create(ctx, typed, query)
	},
	"findPayment": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		return c.Payment().Get(ctx, ids["lago_id"], query)
	},
	"findAllPaymentRequests": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		return c.PaymentRequest().GetList(ctx, query)
	},
	"createPaymentRequest": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		typed, err := decodeOperationInput[*PaymentRequestCreate](input)
		if err != nil {
			return nil, err
		}
		return c.PaymentRequest().Create(ctx, typed, query)
	},
	"findPaymentRequest": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		return c.PaymentRequest().Get(ctx, ids["lago_id"], query)
	},
	"findAllPaymentReceipts": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		return c.PaymentReceipt().GetList(ctx, query)
	},
	"findPaymentReceipt": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		return c.PaymentReceipt().Get(ctx, ids["lago_id"], query)
	},
	"resendPaymentReceiptEmail": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		typed, err := decodeOperationInput[*ResendEmailInput](input)
		if err != nil {
			return nil, err
		}
		return nil, c.PaymentReceipt().ResendEmail(ctx, ids["lago_id"], typed, query)
	},
	"findAllCreditNotes": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		return c.CreditNote().GetList(ctx, query)
	},
	"createCreditNote": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		typed, err := decodeOperationInput[*CreditNoteCreate](input)
		if err != nil {
			return nil, err
		}
		return c.CreditNote().Create(ctx, typed, query)
	},
	"findCreditNote": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		return c.CreditNote().Get(ctx, ids["lago_id"], query)
	},
	"updateCreditNote": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		typed, err := decodeOperationInput[*CreditNoteUpdate](input)
		if err != nil {
			return nil, err
		}
		return c.CreditNote().Update(ctx, typed, ids["lago_id"], query)
	},
	"patchCreditNote": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		typed, err := decodeOperationInput[*CreditNoteUpdate](input)
		if err != nil {
			return nil, err
		}
		return c.CreditNote().Patch(ctx, typed, ids["lago_id"], query)
	},
	"estimateCreditNote": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		typed, err := decodeOperationInput[*CreditNoteEstimate](input)
		if err != nil {
			return nil, err
		}
		return c.CreditNote().Estimate(ctx, typed, query)
	},
	"downloadPdfCreditNote": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		return c.CreditNote().DownloadPDF(ctx, ids["lago_id"], query)
	},
	"downloadXmlCreditNote": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		return c.CreditNote().DownloadXML(ctx, ids["lago_id"], query)
	},
	"resendEmailCreditNote": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		typed, err := decodeOperationInput[*ResendEmailInput](input)
		if err != nil {
			return nil, err
		}
		return nil, c.CreditNote().ResendEmail(ctx, ids["lago_id"], typed, query)
	},
	"voidCreditNote": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		return c.CreditNote().Void(ctx, ids["lago_id"], query)
	},
	"postCreditNoteMetadata": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		typed, err := decodeOperationInput[map[string]*string](input)
		if err != nil {
			return nil, err
		}
		return c.CreditNote().ReplaceMetadata(ctx, ids["credit_note_id"], typed, query)
	},
	"putCreditNoteMetadata": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		typed, err := decodeOperationInput[map[string]*string](input)
		if err != nil {
			return nil, err
		}
		return c.CreditNote().UpdateMetadata(ctx, ids["credit_note_id"], typed, query)
	},
	"patchCreditNoteMetadata": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		typed, err := decodeOperationInput[map[string]*string](input)
		if err != nil {
			return nil, err
		}
		return c.CreditNote().PatchMetadata(ctx, ids["credit_note_id"], typed, query)
	},
	"deleteCreditNoteMetadata": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		return c.CreditNote().DeleteMetadata(ctx, ids["credit_note_id"], query)
	},
	"deleteCreditNoteMetadataKey": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		return c.CreditNote().DeleteMetadataKey(ctx, ids["credit_note_id"], ids["key"], query)
	},
	"findAllCustomers": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		return c.Customer().GetList(ctx, query)
	},
	"createCustomer": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		typed, err := decodeOperationInput[*CustomerCreate](input)
		if err != nil {
			return nil, err
		}
		return c.Customer().Create(ctx, typed, query)
	},
	"findCustomer": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		return c.Customer().Get(ctx, ids["external_id"], query)
	},
	"updateCustomer": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		typed, err := decodeOperationInput[*CustomerUpdate](input)
		if err != nil {
			return nil, err
		}
		return c.Customer().Update(ctx, typed, ids["external_id"], query)
	},
	"patchCustomer": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		typed, err := decodeOperationInput[*CustomerUpdate](input)
		if err != nil {
			return nil, err
		}
		return c.Customer().Patch(ctx, typed, ids["external_id"], query)
	},
	"destroyCustomer": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		return c.Customer().Delete(ctx, ids["external_id"], query)
	},
	"createCustomerCheckoutUrl": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		return c.Customer().CheckoutURL(ctx, ids["customer_external_id"], query)
	},
	"findAllCustomerInvoices": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		return c.Customer().GetInvoiceList(ctx, ids["customer_external_id"], query)
	},
	"findAllCustomerCreditNotes": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		return c.Customer().GetCreditNoteList(ctx, ids["customer_external_id"], query)
	},
	"findAllCustomerPayments": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		return c.Customer().GetPaymentList(ctx, ids["customer_external_id"], query)
	},
	"findAllCustomerPaymentRequests": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		return c.Customer().GetPaymentRequestList(ctx, ids["customer_external_id"], query)
	},
	"findAllCustomerPaymentMethods": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		return c.Customer().GetPaymentMethodList(ctx, ids["customer_external_id"], query)
	},
	"destroyCustomerPaymentMethod": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		return c.Customer().DeletePaymentMethod(ctx, ids["customer_external_id"], ids["lago_id"], query)
	},
	"setDefaultCustomerPaymentMethod": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		return c.Customer().SetDefaultPaymentMethod(ctx, ids["customer_external_id"], ids["lago_id"], query)
	},
	"findOrganization": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		return c.Organization().Get(ctx, query)
	},
	"updateOrganization": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		typed, err := decodeOperationInput[*OrganizationUpdate](input)
		if err != nil {
			return nil, err
		}
		return c.Organization().Update(ctx, typed, query)
	},
	"findAllBillingEntities": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		return c.BillingEntity().GetList(ctx, query)
	},
	"createBillingEntity": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		typed, err := decodeOperationInput[*BillingEntityCreate](input)
		if err != nil {
			return nil, err
		}
		return c.BillingEntity().Create(ctx, typed, query)
	},
	"findBillingEntity": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		return c.BillingEntity().Get(ctx, ids["code"], query)
	},
	"updateBillingEntity": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		typed, err := decodeOperationInput[*BillingEntityUpdate](input)
		if err != nil {
			return nil, err
		}
		return c.BillingEntity().Update(ctx, typed, ids["code"], query)
	},
	"patchBillingEntity": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		typed, err := decodeOperationInput[*BillingEntityUpdate](input)
		if err != nil {
			return nil, err
		}
		return c.BillingEntity().Patch(ctx, typed, ids["code"], query)
	},
	"findAllBillableMetrics": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		return c.BillableMetric().GetList(ctx, query)
	},
	"createBillableMetric": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		typed, err := decodeOperationInput[*BillableMetricCreate](input)
		if err != nil {
			return nil, err
		}
		return c.BillableMetric().Create(ctx, typed, query)
	},
	"findBillableMetric": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		return c.BillableMetric().Get(ctx, ids["code"], query)
	},
	"updateBillableMetric": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		typed, err := decodeOperationInput[*BillableMetricUpdate](input)
		if err != nil {
			return nil, err
		}
		return c.BillableMetric().Update(ctx, typed, ids["code"], query)
	},
	"patchBillableMetric": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		typed, err := decodeOperationInput[*BillableMetricUpdate](input)
		if err != nil {
			return nil, err
		}
		return c.BillableMetric().Patch(ctx, typed, ids["code"], query)
	},
	"destroyBillableMetric": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		return c.BillableMetric().Delete(ctx, ids["code"], query)
	},
	"findAllEvents": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		return c.Event().GetList(ctx, query)
	},
	"createEvent": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		typed, err := decodeOperationInput[*EventCreate](input)
		if err != nil {
			return nil, err
		}
		return c.Event().Create(ctx, typed, query)
	},
	"createEventsBatch": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		typed, err := decodeOperationInput[[]EventInput](input)
		if err != nil {
			return nil, err
		}
		return c.Event().CreateBatch(ctx, typed, query)
	},
	"findAllActivityLogs": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		return c.ActivityLog().GetList(ctx, query)
	},
	"findActivityLog": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		return c.ActivityLog().Get(ctx, ids["activity_id"], query)
	},
	"findAllApiLogs": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		return c.APILog().GetList(ctx, query)
	},
	"findApiLog": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		return c.APILog().Get(ctx, ids["request_id"], query)
	},
	"findAllSecurityLogs": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		return c.SecurityLog().GetList(ctx, query)
	},
	"findSecurityLog": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		return c.SecurityLog().Get(ctx, ids["log_id"], query)
	},
	"findAllWebhookEndpoints": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		return c.WebhookEndpoint().GetList(ctx, query)
	},
	"createWebhookEndpoint": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		typed, err := decodeOperationInput[*WebhookEndpointCreate](input)
		if err != nil {
			return nil, err
		}
		return c.WebhookEndpoint().Create(ctx, typed, query)
	},
	"findWebhookEndpoint": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		return c.WebhookEndpoint().Get(ctx, ids["lago_id"], query)
	},
	"updateWebhookEndpoint": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		typed, err := decodeOperationInput[*WebhookEndpointUpdate](input)
		if err != nil {
			return nil, err
		}
		return c.WebhookEndpoint().Update(ctx, typed, ids["lago_id"], query)
	},
	"patchWebhookEndpoint": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		typed, err := decodeOperationInput[*WebhookEndpointUpdate](input)
		if err != nil {
			return nil, err
		}
		return c.WebhookEndpoint().Patch(ctx, typed, ids["lago_id"], query)
	},
	"destroyWebhookEndpoint": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		return c.WebhookEndpoint().Delete(ctx, ids["lago_id"], query)
	},
	"findAllFeatures": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		return c.Feature().GetList(ctx, query)
	},
	"createFeature": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		typed, err := decodeOperationInput[*FeatureCreate](input)
		if err != nil {
			return nil, err
		}
		return c.Feature().Create(ctx, typed, query)
	},
	"findFeature": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		return c.Feature().Get(ctx, ids["code"], query)
	},
	"updateFeature": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		typed, err := decodeOperationInput[*FeatureUpdate](input)
		if err != nil {
			return nil, err
		}
		return c.Feature().Update(ctx, typed, ids["code"], query)
	},
	"patchFeature": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		typed, err := decodeOperationInput[*FeatureUpdate](input)
		if err != nil {
			return nil, err
		}
		return c.Feature().Patch(ctx, typed, ids["code"], query)
	},
	"destroyFeature": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		return c.Feature().Delete(ctx, ids["code"], query)
	},
	"findAllFeaturePrivileges": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		return c.FeaturePrivilege(ids["feature_code"]).GetList(ctx, query)
	},
	"createFeaturePrivilege": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		typed, err := decodeOperationInput[*FeaturePrivilegeCreate](input)
		if err != nil {
			return nil, err
		}
		return c.FeaturePrivilege(ids["feature_code"]).Create(ctx, typed, query)
	},
	"findFeaturePrivilege": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		return c.FeaturePrivilege(ids["feature_code"]).Get(ctx, ids["code"], query)
	},
	"updateFeaturePrivilege": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		typed, err := decodeOperationInput[*FeaturePrivilegeUpdate](input)
		if err != nil {
			return nil, err
		}
		return c.FeaturePrivilege(ids["feature_code"]).Update(ctx, typed, ids["code"], query)
	},
	"patchFeaturePrivilege": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		typed, err := decodeOperationInput[*FeaturePrivilegeUpdate](input)
		if err != nil {
			return nil, err
		}
		return c.FeaturePrivilege(ids["feature_code"]).Patch(ctx, typed, ids["code"], query)
	},
	"destroyFeaturePrivilege": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		return c.FeaturePrivilege(ids["feature_code"]).Delete(ctx, ids["code"], query)
	},
	"findAllPlanWallets": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		return c.PlanWallet(ids["plan_code"]).GetList(ctx, query)
	},
	"createPlanWallet": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		typed, err := decodeOperationInput[*PlanWalletCreate](input)
		if err != nil {
			return nil, err
		}
		return c.PlanWallet(ids["plan_code"]).Create(ctx, typed, query)
	},
	"findPlanWallet": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		return c.PlanWallet(ids["plan_code"]).Get(ctx, ids["code"], query)
	},
	"updatePlanWallet": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		typed, err := decodeOperationInput[*PlanWalletUpdate](input)
		if err != nil {
			return nil, err
		}
		return c.PlanWallet(ids["plan_code"]).Update(ctx, typed, ids["code"], query)
	},
	"patchPlanWallet": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		typed, err := decodeOperationInput[*PlanWalletUpdate](input)
		if err != nil {
			return nil, err
		}
		return c.PlanWallet(ids["plan_code"]).Patch(ctx, typed, ids["code"], query)
	},
	"destroyPlanWallet": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		return c.PlanWallet(ids["plan_code"]).Delete(ctx, ids["code"], query)
	},
	"findAllContractWallets": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		return c.ContractWallet(ids["contract_external_id"]).GetList(ctx, query)
	},
	"createContractWallet": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		typed, err := decodeOperationInput[*ContractWalletCreate](input)
		if err != nil {
			return nil, err
		}
		return c.ContractWallet(ids["contract_external_id"]).Create(ctx, typed, query)
	},
	"findContractWallet": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		return c.ContractWallet(ids["contract_external_id"]).Get(ctx, ids["code"], query)
	},
	"updateContractWallet": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		typed, err := decodeOperationInput[*ContractWalletUpdate](input)
		if err != nil {
			return nil, err
		}
		return c.ContractWallet(ids["contract_external_id"]).Update(ctx, typed, ids["code"], query)
	},
	"patchContractWallet": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		typed, err := decodeOperationInput[*ContractWalletUpdate](input)
		if err != nil {
			return nil, err
		}
		return c.ContractWallet(ids["contract_external_id"]).Patch(ctx, typed, ids["code"], query)
	},
	"destroyContractWallet": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		return c.ContractWallet(ids["contract_external_id"]).Delete(ctx, ids["code"], query)
	},
	"findAllContractWalletTransactions": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		return c.ContractWalletTransaction(ids["contract_external_id"], ids["wallet_code"]).GetList(ctx, query)
	},
	"findContractWalletTransaction": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		return c.ContractWalletTransaction(ids["contract_external_id"], ids["wallet_code"]).Get(ctx, ids["id"], query)
	},
	"findAllPlanWalletAlerts": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		return c.PlanWalletAlert(ids["plan_code"], ids["wallet_code"]).GetList(ctx, query)
	},
	"createPlanWalletAlert": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		typed, err := decodeOperationInput[*CatalogWalletAlertCreate](input)
		if err != nil {
			return nil, err
		}
		return c.PlanWalletAlert(ids["plan_code"], ids["wallet_code"]).Create(ctx, typed, query)
	},
	"findPlanWalletAlert": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		return c.PlanWalletAlert(ids["plan_code"], ids["wallet_code"]).Get(ctx, ids["code"], query)
	},
	"updatePlanWalletAlert": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		typed, err := decodeOperationInput[*CatalogWalletAlertUpdate](input)
		if err != nil {
			return nil, err
		}
		return c.PlanWalletAlert(ids["plan_code"], ids["wallet_code"]).Update(ctx, typed, ids["code"], query)
	},
	"patchPlanWalletAlert": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		typed, err := decodeOperationInput[*CatalogWalletAlertUpdate](input)
		if err != nil {
			return nil, err
		}
		return c.PlanWalletAlert(ids["plan_code"], ids["wallet_code"]).Patch(ctx, typed, ids["code"], query)
	},
	"destroyPlanWalletAlert": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		return c.PlanWalletAlert(ids["plan_code"], ids["wallet_code"]).Delete(ctx, ids["code"], query)
	},
	"findAllContractWalletAlerts": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		return c.ContractWalletAlert(ids["contract_external_id"], ids["wallet_code"]).GetList(ctx, query)
	},
	"createContractWalletAlert": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		typed, err := decodeOperationInput[*CatalogWalletAlertCreate](input)
		if err != nil {
			return nil, err
		}
		return c.ContractWalletAlert(ids["contract_external_id"], ids["wallet_code"]).Create(ctx, typed, query)
	},
	"findContractWalletAlert": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		return c.ContractWalletAlert(ids["contract_external_id"], ids["wallet_code"]).Get(ctx, ids["code"], query)
	},
	"updateContractWalletAlert": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		typed, err := decodeOperationInput[*CatalogWalletAlertUpdate](input)
		if err != nil {
			return nil, err
		}
		return c.ContractWalletAlert(ids["contract_external_id"], ids["wallet_code"]).Update(ctx, typed, ids["code"], query)
	},
	"patchContractWalletAlert": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		typed, err := decodeOperationInput[*CatalogWalletAlertUpdate](input)
		if err != nil {
			return nil, err
		}
		return c.ContractWalletAlert(ids["contract_external_id"], ids["wallet_code"]).Patch(ctx, typed, ids["code"], query)
	},
	"destroyContractWalletAlert": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		return c.ContractWalletAlert(ids["contract_external_id"], ids["wallet_code"]).Delete(ctx, ids["code"], query)
	},
	"findAllContractAlerts": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		return c.ContractAlert(ids["contract_external_id"]).GetList(ctx, query)
	},
	"createContractAlert": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		typed, err := decodeOperationInput[*ContractAlertCreate](input)
		if err != nil {
			return nil, err
		}
		return c.ContractAlert(ids["contract_external_id"]).Create(ctx, typed, query)
	},
	"findContractAlert": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		return c.ContractAlert(ids["contract_external_id"]).Get(ctx, ids["code"], query)
	},
	"updateContractAlert": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		typed, err := decodeOperationInput[*ContractAlertUpdate](input)
		if err != nil {
			return nil, err
		}
		return c.ContractAlert(ids["contract_external_id"]).Update(ctx, typed, ids["code"], query)
	},
	"patchContractAlert": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		typed, err := decodeOperationInput[*ContractAlertUpdate](input)
		if err != nil {
			return nil, err
		}
		return c.ContractAlert(ids["contract_external_id"]).Patch(ctx, typed, ids["code"], query)
	},
	"destroyContractAlert": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		return c.ContractAlert(ids["contract_external_id"]).Delete(ctx, ids["code"], query)
	},
	"findAllPlanEntitlements": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		return c.PlanEntitlement(ids["plan_code"]).GetList(ctx, query)
	},
	"createPlanEntitlement": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		typed, err := decodeOperationInput[*EntitlementCreate](input)
		if err != nil {
			return nil, err
		}
		return c.PlanEntitlement(ids["plan_code"]).Create(ctx, typed, query)
	},
	"findPlanEntitlement": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		return c.PlanEntitlement(ids["plan_code"]).Get(ctx, ids["feature_code"], query)
	},
	"destroyPlanEntitlement": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		return c.PlanEntitlement(ids["plan_code"]).Delete(ctx, ids["feature_code"], query)
	},
	"updatePlanEntitlementValue": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		typed, err := decodeOperationInput[*PlanEntitlementValueInput](input)
		if err != nil {
			return nil, err
		}
		return c.PlanEntitlement(ids["plan_code"]).UpdateValue(ctx, typed, ids["feature_code"], ids["privilege_code"], query)
	},
	"patchPlanEntitlementValue": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		typed, err := decodeOperationInput[*PlanEntitlementValueInput](input)
		if err != nil {
			return nil, err
		}
		return c.PlanEntitlement(ids["plan_code"]).PatchValue(ctx, typed, ids["feature_code"], ids["privilege_code"], query)
	},
	"destroyPlanEntitlementValue": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		return c.PlanEntitlement(ids["plan_code"]).DeleteValue(ctx, ids["feature_code"], ids["privilege_code"], query)
	},
	"findAllContractEntitlements": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		return c.ContractEntitlement(ids["contract_external_id"]).GetList(ctx, query)
	},
	"createContractEntitlement": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		typed, err := decodeOperationInput[*EntitlementCreate](input)
		if err != nil {
			return nil, err
		}
		return c.ContractEntitlement(ids["contract_external_id"]).Create(ctx, typed, query)
	},
	"findContractEntitlement": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		return c.ContractEntitlement(ids["contract_external_id"]).Get(ctx, ids["feature_code"], query)
	},
	"destroyContractEntitlement": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		return c.ContractEntitlement(ids["contract_external_id"]).Delete(ctx, ids["feature_code"], query)
	},
	"updateContractEntitlementValue": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		typed, err := decodeOperationInput[*ContractEntitlementValueInput](input)
		if err != nil {
			return nil, err
		}
		return c.ContractEntitlement(ids["contract_external_id"]).UpdateValue(ctx, typed, ids["feature_code"], ids["privilege_code"], query)
	},
	"patchContractEntitlementValue": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		typed, err := decodeOperationInput[*ContractEntitlementValueInput](input)
		if err != nil {
			return nil, err
		}
		return c.ContractEntitlement(ids["contract_external_id"]).PatchValue(ctx, typed, ids["feature_code"], ids["privilege_code"], query)
	},
	"destroyContractEntitlementValue": func(c *Client, ctx context.Context, input any, query Query, ids map[string]string) (any, error) {
		return c.ContractEntitlement(ids["contract_external_id"]).DeleteValue(ctx, ids["feature_code"], ids["privilege_code"], query)
	},
}

var schemaFactories = map[string]func() any{
	"TaxObject":                           func() any { return new(TaxObject) },
	"CursorPaginationMeta":                func() any { return new(CursorPaginationMeta) },
	"TaxesPaginated":                      func() any { return new(TaxesPaginated) },
	"ApiError":                            func() any { return new(ErrorBody) },
	"TaxBaseInput":                        func() any { return new(TaxBaseInput) },
	"TaxCreateInput":                      func() any { return new(TaxCreateInput) },
	"Tax":                                 func() any { return new(Tax) },
	"TaxUpdateInput":                      func() any { return new(TaxUpdateInput) },
	"ProductCategoryObject":               func() any { return new(ProductCategoryObject) },
	"ProductCategoriesPaginated":          func() any { return new(ProductCategoriesPaginated) },
	"ProductCategoryBaseInput":            func() any { return new(ProductCategoryBaseInput) },
	"ProductCategoryCreateInput":          func() any { return new(ProductCategoryCreateInput) },
	"ProductCategory":                     func() any { return new(ProductCategory) },
	"ProductCategoryUpdateInput":          func() any { return new(ProductCategoryUpdateInput) },
	"BillableMetricObject":                func() any { return new(BillableMetricObject) },
	"ProductObject":                       func() any { return new(ProductObject) },
	"ProductsPaginated":                   func() any { return new(ProductsPaginated) },
	"ProductBaseInput":                    func() any { return new(ProductBaseInput) },
	"ProductCreateInput":                  func() any { return new(ProductCreateInput) },
	"Product":                             func() any { return new(Product) },
	"ProductUpdateInput":                  func() any { return new(ProductUpdateInput) },
	"ProductFilterValueObject":            func() any { return new(ProductFilterValueObject) },
	"ProductFilterObject":                 func() any { return new(ProductFilterObject) },
	"ProductFiltersPaginated":             func() any { return new(ProductFiltersPaginated) },
	"ProductFilterValueInput":             func() any { return new(ProductFilterValueInput) },
	"ProductFilterBaseInput":              func() any { return new(ProductFilterBaseInput) },
	"ProductFilterCreateInput":            func() any { return new(ProductFilterCreateInput) },
	"ProductFilter":                       func() any { return new(ProductFilter) },
	"ProductFilterUpdateInput":            func() any { return new(ProductFilterUpdateInput) },
	"RateTierObject":                      func() any { return new(RateTierObject) },
	"RatePropertiesObject":                func() any { return new(RatePropertiesObject) },
	"RateCardRateObject":                  func() any { return new(RateCardRateObject) },
	"RateCardObject":                      func() any { return new(RateCardObject) },
	"RateCardsPaginated":                  func() any { return new(RateCardsPaginated) },
	"RateTierInput":                       func() any { return new(RateTierInput) },
	"RatePropertiesInput":                 func() any { return new(RatePropertiesInput) },
	"RateCardRateBaseInput":               func() any { return new(RateCardRateBaseInput) },
	"RateCardBaseInput":                   func() any { return new(RateCardBaseInput) },
	"RateCardCreateInput":                 func() any { return new(RateCardCreateInput) },
	"RateCard":                            func() any { return new(RateCard) },
	"RateCardUpdateInput":                 func() any { return new(RateCardUpdateInput) },
	"RateCardRatesCollection":             func() any { return new(RateCardRatesCollection) },
	"RateCardRateCreateInput":             func() any { return new(RateCardRateCreateInput) },
	"RateCardRate":                        func() any { return new(RateCardRate) },
	"RateCardRateUpdateInput":             func() any { return new(RateCardRateUpdateInput) },
	"CatalogPlanObject":                   func() any { return new(CatalogPlanObject) },
	"CatalogPlansPaginated":               func() any { return new(CatalogPlansPaginated) },
	"CatalogPlanBaseInput":                func() any { return new(CatalogPlanBaseInput) },
	"CatalogPlanCreateInput":              func() any { return new(CatalogPlanCreateInput) },
	"CatalogPlan":                         func() any { return new(CatalogPlan) },
	"CatalogPlanUpdateInput":              func() any { return new(CatalogPlanUpdateInput) },
	"PlanAppliedRateCardObject":           func() any { return new(PlanAppliedRateCardObject) },
	"PlanAppliedRateCardsPaginated":       func() any { return new(PlanAppliedRateCardsPaginated) },
	"RateOverrideInput":                   func() any { return new(RateOverrideInput) },
	"RatePhaseBaseInput":                  func() any { return new(RatePhaseBaseInput) },
	"PlanAppliedRateCardBaseInput":        func() any { return new(PlanAppliedRateCardBaseInput) },
	"PlanAppliedRateCardCreateInput":      func() any { return new(PlanAppliedRateCardCreateInput) },
	"PlanAppliedRateCard":                 func() any { return new(PlanAppliedRateCard) },
	"PlanAppliedRateCardUpdateInput":      func() any { return new(PlanAppliedRateCardUpdateInput) },
	"RateOverrideObject":                  func() any { return new(RateOverrideObject) },
	"RatePhaseObject":                     func() any { return new(RatePhaseObject) },
	"PlanRatePhasesCollection":            func() any { return new(PlanRatePhasesCollection) },
	"RatePhaseCreateInput":                func() any { return new(RatePhaseCreateInput) },
	"PlanRatePhase":                       func() any { return new(PlanRatePhase) },
	"RatePhaseUpdateInput":                func() any { return new(RatePhaseUpdateInput) },
	"ContractAppliedRateCardObject":       func() any { return new(ContractAppliedRateCardObject) },
	"ContractAppliedRateCardsPaginated":   func() any { return new(ContractAppliedRateCardsPaginated) },
	"ContractAppliedRateCardBaseInput":    func() any { return new(ContractAppliedRateCardBaseInput) },
	"ContractAppliedRateCardCreateInput":  func() any { return new(ContractAppliedRateCardCreateInput) },
	"ContractAppliedRateCard":             func() any { return new(ContractAppliedRateCard) },
	"ContractAppliedRateCardUpdateInput":  func() any { return new(ContractAppliedRateCardUpdateInput) },
	"ContractRatePhasesCollection":        func() any { return new(ContractRatePhasesCollection) },
	"ContractRatePhase":                   func() any { return new(ContractRatePhase) },
	"CustomerObject":                      func() any { return new(CustomerObject) },
	"InvoiceCustomSectionObject":          func() any { return new(InvoiceCustomSectionObject) },
	"ContractObject":                      func() any { return new(ContractObject) },
	"ContractsPaginated":                  func() any { return new(ContractsPaginated) },
	"ContractBaseInput":                   func() any { return new(ContractBaseInput) },
	"ContractCreateInput":                 func() any { return new(ContractCreateInput) },
	"Contract":                            func() any { return new(Contract) },
	"ContractUpdateInput":                 func() any { return new(ContractUpdateInput) },
	"RateCardUsageSegmentObject":          func() any { return new(RateCardUsageSegmentObject) },
	"RateCardUsageObject":                 func() any { return new(RateCardUsageObject) },
	"ContractUsageObject":                 func() any { return new(ContractUsageObject) },
	"ContractUsage":                       func() any { return new(ContractUsage) },
	"FeePricingUnitDetailsObject":         func() any { return new(FeePricingUnitDetailsObject) },
	"FeeAppliedTaxObject":                 func() any { return new(FeeAppliedTaxObject) },
	"InvoiceObject":                       func() any { return new(InvoiceObject) },
	"FeeObject":                           func() any { return new(FeeObject) },
	"InvoiceAppliedTaxObject":             func() any { return new(InvoiceAppliedTaxObject) },
	"AppliedInvoiceCustomSectionObject":   func() any { return new(AppliedInvoiceCustomSectionObject) },
	"ErrorDetailObject":                   func() any { return new(ErrorDetailObject) },
	"InvoicesPaginated":                   func() any { return new(InvoicesPaginated) },
	"Invoice":                             func() any { return new(Invoice) },
	"InvoiceBaseInput":                    func() any { return new(InvoiceBaseInput) },
	"InvoiceUpdateInput":                  func() any { return new(InvoiceUpdateInput) },
	"FeesPaginated":                       func() any { return new(FeesPaginated) },
	"Fee":                                 func() any { return new(Fee) },
	"FeeBaseInput":                        func() any { return new(FeeBaseInput) },
	"FeeUpdateInput":                      func() any { return new(FeeUpdateInput) },
	"VoidInvoiceInput":                    func() any { return new(VoidInvoiceInput) },
	"ResendEmailInput":                    func() any { return new(ResendEmailInput) },
	"PaymentMethodSelectionInput":         func() any { return new(PaymentMethodSelectionInput) },
	"RetryInvoicePaymentInput":            func() any { return new(RetryInvoicePaymentInput) },
	"InvoicePaymentUrlObject":             func() any { return new(InvoicePaymentURLObject) },
	"InvoicePaymentUrl":                   func() any { return new(InvoicePaymentURL) },
	"PaymentObject":                       func() any { return new(PaymentObject) },
	"PaymentsPaginated":                   func() any { return new(PaymentsPaginated) },
	"PaymentBaseInput":                    func() any { return new(PaymentBaseInput) },
	"PaymentCreateInput":                  func() any { return new(PaymentCreateInput) },
	"Payment":                             func() any { return new(Payment) },
	"PaymentRequestObject":                func() any { return new(PaymentRequestObject) },
	"PaymentRequestsPaginated":            func() any { return new(PaymentRequestsPaginated) },
	"PaymentRequestBaseInput":             func() any { return new(PaymentRequestBaseInput) },
	"PaymentRequestCreateInput":           func() any { return new(PaymentRequestCreateInput) },
	"PaymentRequest":                      func() any { return new(PaymentRequest) },
	"PaymentReceiptObject":                func() any { return new(PaymentReceiptObject) },
	"PaymentReceiptsPaginated":            func() any { return new(PaymentReceiptsPaginated) },
	"PaymentReceipt":                      func() any { return new(PaymentReceipt) },
	"CreditNoteItemObject":                func() any { return new(CreditNoteItemObject) },
	"CreditNoteAppliedTaxObject":          func() any { return new(CreditNoteAppliedTaxObject) },
	"CreditNoteErrorDetailObject":         func() any { return new(CreditNoteErrorDetailObject) },
	"CreditNoteObject":                    func() any { return new(CreditNoteObject) },
	"CreditNotesPaginated":                func() any { return new(CreditNotesPaginated) },
	"CreditNoteItemInput":                 func() any { return new(CreditNoteItemInput) },
	"CreditNoteBaseInput":                 func() any { return new(CreditNoteBaseInput) },
	"CreditNoteCreateInput":               func() any { return new(CreditNoteCreateInput) },
	"CreditNote":                          func() any { return new(CreditNote) },
	"CreditNoteUpdateInput":               func() any { return new(CreditNoteUpdateInput) },
	"CreditNoteEstimateInput":             func() any { return new(CreditNoteEstimateInput) },
	"EstimatedCreditNoteObject":           func() any { return new(EstimatedCreditNoteObject) },
	"EstimatedCreditNote":                 func() any { return new(EstimatedCreditNote) },
	"MetadataInput":                       func() any { return new(MetadataInput) },
	"Metadata":                            func() any { return new(Metadata) },
	"ShippingAddressObject":               func() any { return new(ShippingAddressObject) },
	"CustomerMetadataObject":              func() any { return new(CustomerMetadataObject) },
	"IntegrationCustomerObject":           func() any { return new(IntegrationCustomerObject) },
	"CustomerEndpointObject":              func() any { return new(CustomerEndpointObject) },
	"CustomersPaginated":                  func() any { return new(CustomersPaginated) },
	"ShippingAddressInput":                func() any { return new(ShippingAddressInput) },
	"CustomerBaseInput":                   func() any { return new(CustomerBaseInput) },
	"CustomerCreateInput":                 func() any { return new(CustomerCreateInput) },
	"Customer":                            func() any { return new(Customer) },
	"CustomerUpdateInput":                 func() any { return new(CustomerUpdateInput) },
	"OrganizationObject":                  func() any { return new(OrganizationObject) },
	"Organization":                        func() any { return new(Organization) },
	"OrganizationUpdateInput":             func() any { return new(OrganizationUpdateInput) },
	"BillingEntityObject":                 func() any { return new(BillingEntityObject) },
	"BillingEntitiesPaginated":            func() any { return new(BillingEntitiesPaginated) },
	"BillingEntityBaseInput":              func() any { return new(BillingEntityBaseInput) },
	"BillingEntityCreateInput":            func() any { return new(BillingEntityCreateInput) },
	"BillingEntity":                       func() any { return new(BillingEntity) },
	"BillingEntityUpdateInput":            func() any { return new(BillingEntityUpdateInput) },
	"BillableMetricFilterObject":          func() any { return new(BillableMetricFilterObject) },
	"BillableMetricEndpointObject":        func() any { return new(BillableMetricEndpointObject) },
	"BillableMetricsPaginated":            func() any { return new(BillableMetricsPaginated) },
	"BillableMetricBaseInput":             func() any { return new(BillableMetricBaseInput) },
	"BillableMetricCreateInput":           func() any { return new(BillableMetricCreateInput) },
	"BillableMetric":                      func() any { return new(BillableMetric) },
	"BillableMetricUpdateInput":           func() any { return new(BillableMetricUpdateInput) },
	"EventObject":                         func() any { return new(EventObject) },
	"EventsPaginated":                     func() any { return new(EventsPaginated) },
	"EventInput":                          func() any { return new(EventInput) },
	"EventCreateInput":                    func() any { return new(EventCreateInput) },
	"Event":                               func() any { return new(Event) },
	"EventBatchCreateInput":               func() any { return new(EventBatchCreateInput) },
	"EventsCollection":                    func() any { return new(EventsCollection) },
	"CheckoutUrlObject":                   func() any { return new(CheckoutURLObject) },
	"CheckoutUrl":                         func() any { return new(CheckoutURL) },
	"PaymentMethodObject":                 func() any { return new(PaymentMethodObject) },
	"PaymentMethodsPaginated":             func() any { return new(PaymentMethodsPaginated) },
	"PaymentMethod":                       func() any { return new(PaymentMethod) },
	"ActivityLogObject":                   func() any { return new(ActivityLogObject) },
	"ActivityLogsPaginated":               func() any { return new(ActivityLogsPaginated) },
	"ActivityLog":                         func() any { return new(ActivityLog) },
	"ApiLogObject":                        func() any { return new(APILogObject) },
	"ApiLogsPaginated":                    func() any { return new(APILogsPaginated) },
	"ApiLog":                              func() any { return new(APILog) },
	"SecurityLogObject":                   func() any { return new(SecurityLogObject) },
	"SecurityLogsPaginated":               func() any { return new(SecurityLogsPaginated) },
	"SecurityLog":                         func() any { return new(SecurityLog) },
	"WebhookEventTypeEnum":                func() any { return new(WebhookEventTypeEnum) },
	"WebhookEndpointSigningKeyObject":     func() any { return new(WebhookEndpointSigningKeyObject) },
	"WebhookEndpointObject":               func() any { return new(WebhookEndpointObject) },
	"WebhookEndpointsPaginated":           func() any { return new(WebhookEndpointsPaginated) },
	"WebhookEndpointBaseInput":            func() any { return new(WebhookEndpointBaseInput) },
	"WebhookEndpointCreateInput":          func() any { return new(WebhookEndpointCreateInput) },
	"WebhookEndpoint":                     func() any { return new(WebhookEndpoint) },
	"WebhookEndpointUpdateInput":          func() any { return new(WebhookEndpointUpdateInput) },
	"FeaturePrivilegeObject":              func() any { return new(FeaturePrivilegeObject) },
	"FeatureObject":                       func() any { return new(FeatureObject) },
	"FeaturesPaginated":                   func() any { return new(FeaturesPaginated) },
	"FeaturePrivilegeBaseInput":           func() any { return new(FeaturePrivilegeBaseInput) },
	"FeatureCreateInput":                  func() any { return new(FeatureCreateInput) },
	"Feature":                             func() any { return new(Feature) },
	"FeatureUpdateInput":                  func() any { return new(FeatureUpdateInput) },
	"FeaturePrivilegesCollection":         func() any { return new(FeaturePrivilegesCollection) },
	"FeaturePrivilegeCreateInput":         func() any { return new(FeaturePrivilegeCreateInput) },
	"FeaturePrivilege":                    func() any { return new(FeaturePrivilege) },
	"FeaturePrivilegeUpdateInput":         func() any { return new(FeaturePrivilegeUpdateInput) },
	"CatalogWalletSelectorObject":         func() any { return new(CatalogWalletSelectorObject) },
	"CatalogWalletAppliesToObject":        func() any { return new(CatalogWalletAppliesToObject) },
	"PlanWalletObject":                    func() any { return new(PlanWalletObject) },
	"PlanWalletsPaginated":                func() any { return new(PlanWalletsPaginated) },
	"CatalogWalletSelectorInput":          func() any { return new(CatalogWalletSelectorInput) },
	"CatalogWalletAppliesToInput":         func() any { return new(CatalogWalletAppliesToInput) },
	"PlanWalletCreateInput":               func() any { return new(PlanWalletCreateInput) },
	"PlanWallet":                          func() any { return new(PlanWallet) },
	"PlanWalletUpdateInput":               func() any { return new(PlanWalletUpdateInput) },
	"ContractWalletObject":                func() any { return new(ContractWalletObject) },
	"ContractWalletsPaginated":            func() any { return new(ContractWalletsPaginated) },
	"ContractWalletCreateInput":           func() any { return new(ContractWalletCreateInput) },
	"ContractWallet":                      func() any { return new(ContractWallet) },
	"ContractWalletUpdateInput":           func() any { return new(ContractWalletUpdateInput) },
	"ContractWalletTransactionObject":     func() any { return new(ContractWalletTransactionObject) },
	"ContractWalletTransactionsPaginated": func() any { return new(ContractWalletTransactionsPaginated) },
	"ContractWalletTransaction":           func() any { return new(ContractWalletTransaction) },
	"AlertThresholdObject":                func() any { return new(AlertThresholdObject) },
	"CatalogWalletAlertObject":            func() any { return new(CatalogWalletAlertObject) },
	"CatalogWalletAlertsCollection":       func() any { return new(CatalogWalletAlertsCollection) },
	"CatalogWalletAlertThresholdInput":    func() any { return new(CatalogWalletAlertThresholdInput) },
	"CatalogWalletAlertCreateInput":       func() any { return new(CatalogWalletAlertCreateInput) },
	"CatalogWalletAlert":                  func() any { return new(CatalogWalletAlert) },
	"CatalogWalletAlertUpdateInput":       func() any { return new(CatalogWalletAlertUpdateInput) },
	"ContractAlertScopeObject":            func() any { return new(ContractAlertScopeObject) },
	"ContractAlertWindowObject":           func() any { return new(ContractAlertWindowObject) },
	"ContractAlertObject":                 func() any { return new(ContractAlertObject) },
	"ContractAlertsPaginated":             func() any { return new(ContractAlertsPaginated) },
	"ContractAlertScopeInput":             func() any { return new(ContractAlertScopeInput) },
	"ContractAlertWindowInput":            func() any { return new(ContractAlertWindowInput) },
	"AlertThresholdInput":                 func() any { return new(AlertThresholdInput) },
	"ContractAlertCreateInput":            func() any { return new(ContractAlertCreateInput) },
	"ContractAlert":                       func() any { return new(ContractAlert) },
	"ContractAlertUpdateInput":            func() any { return new(ContractAlertUpdateInput) },
	"PlanEntitlementValueObject":          func() any { return new(PlanEntitlementValueObject) },
	"PlanEntitlementObject":               func() any { return new(PlanEntitlementObject) },
	"PlanEntitlementsCollection":          func() any { return new(PlanEntitlementsCollection) },
	"EntitlementCreateInput":              func() any { return new(EntitlementCreateInput) },
	"PlanEntitlementValueInput":           func() any { return new(PlanEntitlementValueInput) },
	"ContractEntitlementValueInput":       func() any { return new(ContractEntitlementValueInput) },
	"PlanEntitlement":                     func() any { return new(PlanEntitlement) },
	"ContractEntitlementValueObject":      func() any { return new(ContractEntitlementValueObject) },
	"ContractEntitlementObject":           func() any { return new(ContractEntitlementObject) },
	"ContractEntitlementsCollection":      func() any { return new(ContractEntitlementsCollection) },
	"ContractEntitlement":                 func() any { return new(ContractEntitlement) },
}

func decodeOperationInput[T any](input any) (T, error) {
	var result T
	data, err := json.Marshal(input)
	if err != nil {
		return result, err
	}
	err = json.Unmarshal(data, &result)
	return result, err
}

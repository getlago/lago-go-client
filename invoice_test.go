package lago_test

import (
	"context"
	"maps"
	"testing"
	"time"

	. "github.com/getlago/lago-go-client"
	lt "github.com/getlago/lago-go-client/testing"

	qt "github.com/frankban/quicktest"
)

var mockInvoice = map[string]any{
	"lago_id":                                  "1a901a90-1a90-1a90-1a90-1a901a901a90",
	"billing_entity_code":                      "acme_corp",
	"sequential_id":                            2,
	"number":                                   "LAG-1234-001-002",
	"issuing_date":                             "2022-04-30",
	"payment_dispute_lost_at":                  "2022-09-14T16:35:31Z",
	"payment_due_date":                         "2022-04-30",
	"payment_overdue":                          true,
	"net_payment_term":                         30,
	"invoice_type":                             "subscription",
	"status":                                   "finalized",
	"payment_status":                           "succeeded",
	"currency":                                 "EUR",
	"fees_amount_cents":                        100,
	"coupons_amount_cents":                     10,
	"credit_notes_amount_cents":                10,
	"sub_total_excluding_taxes_amount_cents":   100,
	"taxes_amount_cents":                       20,
	"sub_total_including_taxes_amount_cents":   120,
	"prepaid_credit_amount_cents":              0,
	"progressive_billing_credit_amount_cents":  0,
	"progressive_billing_trigger":              "usage_threshold",
	"total_amount_cents":                       100,
	"total_due_amount_cents":                   40,
	"total_paid_amount_cents":                  60,
	"total_offsetted_credit_note_amount_cents": 10,
	"version_number":                           3,
	"self_billed":                              true,
	"file_url":                                 "https://getlago.com/invoice/file",
	"xml_url":                                  "https://getlago.com/invoice/file.xml",
	"voided_at":                                "2022-09-14T16:35:31Z",
	"web_url":                                  "https://app.getlago.com/acme/customer/1a901a90-1a90-1a90-1a90-1a901a901a90/invoice/2b012b01-2b01-2b01-2b01-2b012b012b01/overview",
	"created_at":                               "2022-04-29T08:59:51Z",
	"updated_at":                               "2022-04-29T08:59:51Z",
	"customer": map[string]any{
		"lago_id":                      "1a901a90-1a90-1a90-1a90-1a901a901a90",
		"sequential_id":                1,
		"slug":                         "LAG-1234-001",
		"external_id":                  "5eb02857-a71e-4ea2-bcf9-57d3a41bc6ba",
		"billing_entity_code":          "acme_corp",
		"address_line1":                "5230 Penfield Ave",
		"address_line2":                nil,
		"applicable_timezone":          "America/Los_Angeles",
		"city":                         "Woodland Hills",
		"country":                      "US",
		"currency":                     "USD",
		"email":                        "dinesh@piedpiper.test",
		"legal_name":                   "Coleman-Blair",
		"legal_number":                 "49-008-2965",
		"logo_url":                     "http://hooli.com/logo.png",
		"name":                         "Gavin Belson",
		"firstname":                    "Gavin",
		"lastname":                     "Belson",
		"account_type":                 "customer",
		"customer_type":                "company",
		"phone":                        "1-171-883-3711 x245",
		"state":                        "CA",
		"tax_identification_number":    "EU123456789",
		"timezone":                     "America/Los_Angeles",
		"url":                          "http://hooli.com",
		"zipcode":                      "91364",
		"net_payment_term":             30,
		"created_at":                   "2022-04-29T08:59:51Z",
		"updated_at":                   "2022-04-29T08:59:51Z",
		"finalize_zero_amount_invoice": "inherit",
		"skip_invoice_custom_sections": false,
		"billing_configuration": map[string]any{
			"invoice_grace_period":  3,
			"payment_provider":      "stripe",
			"payment_provider_code": "stripe-eu-1",
			"provider_customer_id":  "cus_12345",
			"sync":                  true,
			"sync_with_provider":    true,
			"document_locale":       "fr",
			"provider_payment_methods": []string{
				"card",
				"sepa_debit",
				"us_bank_account",
				"bacs_debit",
				"link",
				"boleto",
				"crypto",
				"customer_balance",
			},
			"integration_customers": []map[string]any{},
		},
		"shipping_address": map[string]any{
			"address_line1": "5230 Penfield Ave",
			"address_line2": nil,
			"city":          "Woodland Hills",
			"country":       "US",
			"state":         "CA",
			"zipcode":       "91364",
		},
		"metadata": []map[string]any{
			{
				"lago_id":            "1a901a90-1a90-1a90-1a90-1a901a901a90",
				"key":                "Purchase Order",
				"value":              "123456789",
				"display_in_invoice": true,
				"created_at":         "2022-04-29T08:59:51Z",
			},
		},
		"integration_customers": []map[string]any{
			{
				"lago_id":              "1a901a90-1a90-1a90-1a90-1a901a901a90",
				"type":                 "netsuite",
				"integration_code":     "netsuite-eu-1",
				"external_customer_id": "cus_12345",
				"sync_with_provider":   true,
				"subsidiary_id":        "2",
			},
		},
	},
	"metadata": []map[string]any{
		{
			"lago_id":    "1a901a90-1a90-1a90-1a90-1a901a901a90",
			"key":        "digital_ref_id",
			"value":      "INV-0123456-98765",
			"created_at": "2022-04-29T08:59:51Z",
		},
	},
	"applied_taxes": []map[string]any{
		{
			"lago_id":           "1a901a90-1a90-1a90-1a90-1a901a901a90",
			"lago_tax_id":       "1a901a90-1a90-1a90-1a90-1a901a901a90",
			"tax_name":          "TVA",
			"tax_code":          "french_standard_vat",
			"tax_rate":          20,
			"tax_description":   "French standard VAT",
			"amount_cents":      2000,
			"amount_currency":   "USD",
			"created_at":        "2022-09-14T16:35:31Z",
			"lago_invoice_id":   "1a901a90-1a90-1a90-1a90-1a901a901a90",
			"fees_amount_cents": 20000,
		},
	},
}

var mockInvoiceListResponse = map[string]any{
	"invoices": []map[string]interface{}{
		mockInvoice,
	},
	"meta": map[string]interface{}{
		"current_page": 2,
		"next_page":    3,
		"prev_page":    1,
		"total_pages":  4,
		"total_count":  70,
	},
}

// Mock JSON response structure
var mockInvoicePaymentUrlResponse = map[string]any{
	"invoice_payment_details": map[string]any{
		"lago_customer_id":     "1a901a90-1a90-1a90-1a90-1a901a901a90",
		"lago_invoice_id":      "1a901a90-1a90-1a90-1a90-1a901a901a90",
		"external_customer_id": "cust_1234",
		"payment_provider":     "stripe",
		"payment_url":          "https://example.com/payment",
	},
}

func assertInvoiceGetListResponse(c *qt.C, result *InvoiceResult) {
	c.Assert(result.Invoices, qt.HasLen, 1)

	invoice := result.Invoices[0]
	assertInvoiceResponse(c, &invoice)
}

func assertInvoiceResponse(c *qt.C, result *Invoice) {
	c.Assert(result.LagoID.String(), qt.Equals, "1a901a90-1a90-1a90-1a90-1a901a901a90")
	c.Assert(result.SequentialID, qt.Equals, 2)
	c.Assert(result.BillingEntityCode, qt.Equals, "acme_corp")
	c.Assert(result.Number, qt.Equals, "LAG-1234-001-002")
	c.Assert(result.IssuingDate, qt.Equals, "2022-04-30")
	c.Assert(result.PaymentDisputeLostAt.Format(time.RFC3339), qt.Equals, "2022-09-14T16:35:31Z")
	c.Assert(result.PaymentDueDate, qt.Equals, "2022-04-30")
	c.Assert(result.PaymentOverdue, qt.Equals, true)
	c.Assert(result.SelfBilled, qt.Equals, true)
	c.Assert(result.VoidedAt.Format(time.RFC3339), qt.Equals, "2022-09-14T16:35:31Z")
	c.Assert(result.InvoiceType, qt.Equals, InvoiceType("subscription"))
	c.Assert(result.Status, qt.Equals, InvoiceStatus("finalized"))
	c.Assert(result.PaymentStatus, qt.Equals, InvoicePaymentStatus("succeeded"))
	c.Assert(result.Currency, qt.Equals, Currency("EUR"))
	c.Assert(result.FeesAmountCents, qt.Equals, 100)
	c.Assert(result.TaxesAmountCents, qt.Equals, 20)
	c.Assert(result.CouponsAmountCents, qt.Equals, 10)
	c.Assert(result.CreditNotesAmountCents, qt.Equals, 10)
	c.Assert(result.SubTotalExcludingTaxesAmountCents, qt.Equals, 100)
	c.Assert(result.SubTotalIncludingTaxesAmountCents, qt.Equals, 120)
	c.Assert(result.TotalAmountCents, qt.Equals, 100)
	c.Assert(result.TotalDueAmountCents, qt.Equals, 40)
	c.Assert(result.TotalPaidAmountCents, qt.Equals, 60)
	c.Assert(result.TotalOffsettedCreditNoteAmountCents, qt.Equals, 10)
	c.Assert(result.PrepaidCreditAmountCents, qt.Equals, 0)
	c.Assert(result.ProgressiveBillingCreditAmountCents, qt.Equals, 0)
	c.Assert(result.ProgressiveBillingTrigger, qt.DeepEquals, Ptr(InvoiceProgressiveBillingTriggerUsageThreshold))
	c.Assert(result.NetPaymentTerm, qt.Equals, 30)
	c.Assert(result.FileURL, qt.Equals, "https://getlago.com/invoice/file")
	c.Assert(result.XMLURL, qt.Equals, "https://getlago.com/invoice/file.xml")
	c.Assert(result.WebURL, qt.Equals, "https://app.getlago.com/acme/customer/1a901a90-1a90-1a90-1a90-1a901a901a90/invoice/2b012b01-2b01-2b01-2b01-2b012b012b01/overview")
	c.Assert(result.VersionNumber, qt.Equals, 3)

	c.Assert(result.Metadata, qt.HasLen, 1)
	metadata := result.Metadata[0]
	c.Assert(metadata.LagoID.String(), qt.Equals, "1a901a90-1a90-1a90-1a90-1a901a901a90")
	c.Assert(metadata.Key, qt.Equals, "digital_ref_id")
	c.Assert(metadata.Value, qt.Equals, "INV-0123456-98765")
	c.Assert(metadata.CreatedAt.Format(time.RFC3339), qt.Equals, "2022-04-29T08:59:51Z")

	customer := result.Customer
	c.Assert(customer.LagoID.String(), qt.Equals, "1a901a90-1a90-1a90-1a90-1a901a901a90")
	c.Assert(customer.ExternalID, qt.Equals, "5eb02857-a71e-4ea2-bcf9-57d3a41bc6ba")

	c.Assert(result.BillingPeriods, qt.HasLen, 0)
	c.Assert(result.Subscriptions, qt.HasLen, 0)
}

func assertPaymentUrlResponse(c *qt.C, result *InvoicePaymentDetails) {
	c.Assert(result.LagoCustomerID.String(), qt.Equals, "1a901a90-1a90-1a90-1a90-1a901a901a90")
	c.Assert(result.LagoInvoiceID.String(), qt.Equals, "1a901a90-1a90-1a90-1a90-1a901a901a90")
	c.Assert(result.ExternalCustomerID, qt.Equals, "cust_1234")
	c.Assert(result.PaymentProvider, qt.Equals, "stripe")
	c.Assert(result.PaymentUrl, qt.Equals, "https://example.com/payment")
}

func TestInvoiceRequest_Get(t *testing.T) {
	t.Run("When the invoice is a progressive billing invoice", func(t *testing.T) {
		c := qt.New(t)

		invoice := maps.Clone(mockInvoice)
		invoice["invoice_type"] = "progressive_billing"
		invoice["applied_usage_thresholds"] = []map[string]any{
			{
				"lifetime_usage_amount_cents": 15000,
				"created_at":                  "2022-04-29T08:59:51Z",
				"usage_threshold": map[string]any{
					"lago_id":                "1a901a90-1a90-1a90-1a90-1a901a901a91",
					"threshold_display_name": "Threshold 1",
					"amount_cents":           10000,
					"recurring":              false,
					"created_at":             "2022-04-29T08:59:51Z",
					"updated_at":             "2022-04-29T08:59:51Z",
				},
			},
		}

		server := lt.NewMockServer(c).
			MatchMethod("GET").
			MatchPath("/api/v1/invoices/1a901a90-1a90-1a90-1a90-1a901a901a90").
			MockResponse(map[string]any{"invoice": invoice})
		defer server.Close()

		result, err := server.Client().Invoice().Get(context.Background(), "1a901a90-1a90-1a90-1a90-1a901a901a90")

		c.Assert(err == nil, qt.IsTrue)
		c.Assert(result.InvoiceType, qt.Equals, InvoiceType("progressive_billing"))
		c.Assert(result.AppliedUsageThreshold, qt.HasLen, 1)
		applied := result.AppliedUsageThreshold[0]
		c.Assert(applied.LifetimeUsageAmountCents, qt.Equals, 15000)
		c.Assert(applied.CreatedAt.Format(time.RFC3339), qt.Equals, "2022-04-29T08:59:51Z")
		c.Assert(applied.UsageThreshold.LagoID.String(), qt.Equals, "1a901a90-1a90-1a90-1a90-1a901a901a91")
		c.Assert(applied.UsageThreshold.ThresholdDisplayName, qt.Equals, "Threshold 1")
		c.Assert(applied.UsageThreshold.AmountCents, qt.Equals, 10000)
		c.Assert(applied.UsageThreshold.Recurring, qt.IsFalse)
		c.Assert(applied.UsageThreshold.CreatedAt.Format(time.RFC3339), qt.Equals, "2022-04-29T08:59:51Z")
		c.Assert(applied.UsageThreshold.UpdatedAt.Format(time.RFC3339), qt.Equals, "2022-04-29T08:59:51Z")
	})
}

func TestInvoiceRequest_GetList(t *testing.T) {
	t.Run("When the server is not reachable", func(t *testing.T) {
		c := qt.New(t)

		client := New().SetBaseURL("http://localhost:88888").SetApiKey("test_api_key")
		result, err := client.Invoice().GetList(context.Background(), &InvoiceListInput{})
		c.Assert(result, qt.IsNil)
		c.Assert(err.Error(), qt.Equals, `{"status":0,"error":"","code":"","err":"Get \"http://localhost:88888/api/v1/invoices\": dial tcp: address 88888: invalid port"}`)
	})

	t.Run("When no parameters are provided", func(t *testing.T) {
		c := qt.New(t)

		server := lt.NewMockServer(c).
			MatchMethod("GET").
			MatchPath("/api/v1/invoices").
			MatchQuery("").
			MockResponse(mockInvoiceListResponse)
		defer server.Close()

		result, err := server.Client().Invoice().GetList(context.Background(), &InvoiceListInput{})
		// The method interface should return `error` and not `*Error` but that would break the API.
		// See https://go.dev/doc/faq#nil_error.

		c.Assert(err == nil, qt.IsTrue)
		assertInvoiceGetListResponse(c, result)
	})

	t.Run("When parameters are provided", func(t *testing.T) {
		c := qt.New(t)

		server := lt.NewMockServer(c).
			MatchMethod("GET").
			MatchPath("/api/v1/invoices").
			MatchQuery(map[string]interface{}{
				"per_page":               "10",
				"page":                   "1",
				"external_customer_id":   "CUSTOMER_1",
				"invoice_type":           "subscription",
				"status":                 "finalized",
				"payment_status":         "succeeded",
				"issuing_date_from":      "2022-09-14T00:00:00Z",
				"issuing_date_to":        "2022-09-14T23:59:59Z",
				"amount_from":            "10",
				"amount_to":              "1000",
				"search_term":            "credit",
				"billing_entity_codes[]": []string{"acme_corp", "foo_bar"},
				"settlements[]":          []string{"payment", "credit_note"},
				"currency":               "EUR",
				"payment_overdue":        "true",
				"partially_paid":         "true",
				"self_billed":            "false",
				"payment_dispute_lost":   "true",
				"metadata[key1]":         "10",
				"metadata[key2]":         "value2",
				"purchase_order_number":  "PO-123",
			}).
			MockResponse(mockInvoiceListResponse)
		defer server.Close()

		result, err := server.Client().Invoice().GetList(context.Background(), &InvoiceListInput{
			PerPage:             Ptr(10),
			Page:                Ptr(1),
			IssuingDateFrom:     "2022-09-14T00:00:00Z",
			IssuingDateTo:       "2022-09-14T23:59:59Z",
			ExternalCustomerID:  "CUSTOMER_1",
			InvoiceType:         SubscriptionInvoiceType,
			Status:              InvoiceStatusFinalized,
			PaymentStatus:       InvoicePaymentStatusSucceeded,
			AmountFrom:          Ptr(10),
			AmountTo:            Ptr(1000),
			SearchTerm:          "credit",
			BillingEntityCodes:  []string{"acme_corp", "foo_bar"},
			Settlements:         []InvoiceSettlementType{InvoiceSettlementPayment, InvoiceSettlementCreditNote},
			Currency:            EUR,
			PaymentOverdue:      Ptr(true),
			PartiallyPaid:       Ptr(true),
			SelfBilled:          Ptr(false),
			PaymentDisputeLost:  Ptr(true),
			Metadata:            &InvoiceListInputMetadata{"key1": 10, "key2": "value2"},
			PurchaseOrderNumber: "PO-123",
		})

		c.Assert(err == nil, qt.IsTrue)
		assertInvoiceGetListResponse(c, result)
	})

	t.Run("When an invoice is a progressive billing invoice", func(t *testing.T) {
		c := qt.New(t)

		invoice := maps.Clone(mockInvoice)
		invoice["invoice_type"] = "progressive_billing"
		invoice["applied_usage_thresholds"] = []map[string]any{
			{
				"lifetime_usage_amount_cents": 15000,
				"created_at":                  "2022-04-29T08:59:51Z",
				"usage_threshold": map[string]any{
					"lago_id":                "1a901a90-1a90-1a90-1a90-1a901a901a91",
					"threshold_display_name": nil,
					"amount_cents":           10000,
					"recurring":              false,
					"created_at":             "2022-04-29T08:59:51Z",
					"updated_at":             "2022-04-29T08:59:51Z",
				},
			},
			{
				"lifetime_usage_amount_cents": 25000,
				"created_at":                  "2022-04-30T08:59:51Z",
				"usage_threshold": map[string]any{
					"lago_id":                "1a901a90-1a90-1a90-1a90-1a901a901a92",
					"threshold_display_name": "Every 5k",
					"amount_cents":           5000,
					"recurring":              true,
					"created_at":             "2022-04-29T08:59:51Z",
					"updated_at":             "2022-04-29T08:59:51Z",
				},
			},
		}

		server := lt.NewMockServer(c).
			MatchMethod("GET").
			MatchPath("/api/v1/invoices").
			MatchQuery("").
			MockResponse(map[string]any{
				"invoices": []map[string]any{invoice},
				"meta":     mockInvoiceListResponse["meta"],
			})
		defer server.Close()

		result, err := server.Client().Invoice().GetList(context.Background(), &InvoiceListInput{})

		c.Assert(err == nil, qt.IsTrue)
		c.Assert(result.Invoices, qt.HasLen, 1)
		thresholds := result.Invoices[0].AppliedUsageThreshold
		c.Assert(thresholds, qt.HasLen, 2)
		c.Assert(thresholds[0].LifetimeUsageAmountCents, qt.Equals, 15000)
		c.Assert(thresholds[0].UsageThreshold.ThresholdDisplayName, qt.Equals, "")
		c.Assert(thresholds[0].UsageThreshold.AmountCents, qt.Equals, 10000)
		c.Assert(thresholds[0].UsageThreshold.Recurring, qt.IsFalse)
		c.Assert(thresholds[1].LifetimeUsageAmountCents, qt.Equals, 25000)
		c.Assert(thresholds[1].CreatedAt.Format(time.RFC3339), qt.Equals, "2022-04-30T08:59:51Z")
		c.Assert(thresholds[1].UsageThreshold.LagoID.String(), qt.Equals, "1a901a90-1a90-1a90-1a90-1a901a901a92")
		c.Assert(thresholds[1].UsageThreshold.ThresholdDisplayName, qt.Equals, "Every 5k")
		c.Assert(thresholds[1].UsageThreshold.AmountCents, qt.Equals, 5000)
		c.Assert(thresholds[1].UsageThreshold.Recurring, qt.IsTrue)
	})
}

func TestInvoiceRequest_Download(t *testing.T) {
	t.Run("When the file is already generated", func(t *testing.T) {
		c := qt.New(t)

		server := lt.NewMockServer(c).
			MatchMethod("POST").
			MatchPath("/api/v1/invoices/1a901a90-1a90-1a90-1a90-1a901a901a90/download").
			MockResponse(map[string]any{"invoice": mockInvoice})
		defer server.Close()

		result, err := server.Client().Invoice().Download(context.Background(), "1a901a90-1a90-1a90-1a90-1a901a901a90")

		c.Assert(err == nil, qt.IsTrue)
		assertInvoiceResponse(c, result)
	})

	t.Run("When the file generation is enqueued and the body is empty", func(t *testing.T) {
		c := qt.New(t)

		server := lt.NewMockServer(c).
			MatchMethod("POST").
			MatchPath("/api/v1/invoices/1a901a90-1a90-1a90-1a90-1a901a901a90/download").
			MockEmptyResponse()
		defer server.Close()

		result, err := server.Client().Invoice().Download(context.Background(), "1a901a90-1a90-1a90-1a90-1a901a901a90")

		c.Assert(err == nil, qt.IsTrue)
		c.Assert(result, qt.IsNil)
	})

	t.Run("When the file generation is enqueued and the body holds only whitespace", func(t *testing.T) {
		c := qt.New(t)

		server := lt.NewMockServer(c).
			MatchMethod("POST").
			MatchPath("/api/v1/invoices/1a901a90-1a90-1a90-1a90-1a901a901a90/download").
			MockResponse("\n")
		defer server.Close()

		result, err := server.Client().Invoice().Download(context.Background(), "1a901a90-1a90-1a90-1a90-1a901a901a90")

		c.Assert(err == nil, qt.IsTrue)
		c.Assert(result, qt.IsNil)
	})

	t.Run("When the invoice is not found and the error body is empty", func(t *testing.T) {
		c := qt.New(t)

		server := lt.NewMockServer(c).
			MatchMethod("POST").
			MatchPath("/api/v1/invoices/1a901a90-1a90-1a90-1a90-1a901a901a90/download").
			MockEmptyResponseWithCode(404)
		defer server.Close()

		result, err := server.Client().Invoice().Download(context.Background(), "1a901a90-1a90-1a90-1a90-1a901a901a90")

		c.Assert(result, qt.IsNil)
		c.Assert(err, qt.IsNotNil)
		c.Assert(err.HTTPStatusCode, qt.Equals, 404)
	})
}

func TestInvoiceRequest_Delete(t *testing.T) {
	t.Run("When the server is not reachable", func(t *testing.T) {
		c := qt.New(t)

		client := New().SetBaseURL("http://localhost:88888").SetApiKey("test_api_key")
		result, err := client.Invoice().Delete(context.Background(), "1a901a90-1a90-1a90-1a90-1a901a901a90")
		c.Assert(result, qt.IsNil)
		c.Assert(err != nil, qt.IsTrue)
	})

	t.Run("With an invoiceID in the request", func(t *testing.T) {
		c := qt.New(t)

		server := lt.NewMockServer(c).
			MatchMethod("DELETE").
			MatchPath("/api/v1/invoices/1a901a90-1a90-1a90-1a90-1a901a901a90").
			MockResponse(map[string]any{"invoice": mockInvoice})
		defer server.Close()

		result, err := server.Client().Invoice().Delete(context.Background(), "1a901a90-1a90-1a90-1a90-1a901a901a90")

		c.Assert(err == nil, qt.IsTrue)
		assertInvoiceResponse(c, result)
	})
}

func TestInvoiceRequest_PaymentUrl(t *testing.T) {
	t.Run("When the server is not reachable", func(t *testing.T) {
		c := qt.New(t)

		client := New().SetBaseURL("http://localhost:88888").SetApiKey("test_api_key")
		result, err := client.Invoice().PaymentUrl(context.Background(), "1a901a90-1a90-1a90-1a90-1a901a901a90")
		c.Assert(result, qt.IsNil)
		c.Assert(err.Error(), qt.Equals, `{"status":0,"error":"","code":"","err":"Post \"http://localhost:88888/api/v1/invoices/1a901a90-1a90-1a90-1a90-1a901a901a90/payment_url\": dial tcp: address 88888: invalid port"}`)
	})

	t.Run("With an invoiceID in the request", func(t *testing.T) {
		c := qt.New(t)

		server := lt.NewMockServer(c).
			MatchMethod("POST").
			MatchPath("/api/v1/invoices/1a901a90-1a90-1a90-1a90-1a901a901a90/payment_url").
			MockResponse(mockInvoicePaymentUrlResponse)
		defer server.Close()

		result, err := server.Client().Invoice().PaymentUrl(context.Background(), "1a901a90-1a90-1a90-1a90-1a901a901a90")

		c.Assert(err == nil, qt.IsTrue)
		assertPaymentUrlResponse(c, result)
	})
}

func TestInvoiceRequest_RetryPayment(t *testing.T) {
	t.Run("When retrying payment without a payment method", func(t *testing.T) {
		c := qt.New(t)

		server := lt.NewMockServer(c).
			MatchMethod("POST").
			MatchPath("/api/v1/invoices/1a901a90-1a90-1a90-1a90-1a901a901a90/retry_payment").
			MockEmptyResponse()
		defer server.Close()

		_, err := server.Client().Invoice().RetryPayment(context.Background(), "1a901a90-1a90-1a90-1a90-1a901a901a90")
		c.Assert(err == nil, qt.IsTrue)
	})

	t.Run("When retrying payment with a payment method", func(t *testing.T) {
		c := qt.New(t)

		server := lt.NewMockServer(c).
			MatchMethod("POST").
			MatchPath("/api/v1/invoices/1a901a90-1a90-1a90-1a90-1a901a901a90/retry_payment").
			MatchJSONBody(`{
				"payment_method": {
					"payment_method_type": "card",
					"payment_method_id": "pm_123456"
				}
			}`).
			MockEmptyResponse()
		defer server.Close()

		_, err := server.Client().Invoice().RetryPayment(context.Background(), "1a901a90-1a90-1a90-1a90-1a901a901a90", &PaymentMethodInput{
			PaymentMethodType: "card",
			PaymentMethodID:   "pm_123456",
		})
		c.Assert(err == nil, qt.IsTrue)
	})
}

func TestInvoiceRequest_CreateWithPaymentMethod(t *testing.T) {
	t.Run("When creating a one-off invoice with an invalid payment method", func(t *testing.T) {
		c := qt.New(t)

		server := lt.NewMockServer(c).
			MatchMethod("POST").
			MatchPath("/api/v1/invoices").
			MatchJSONBody(`{
				"invoice": {
					"external_customer_id": "CUSTOMER_1",
					"currency": "USD",
					"fees": [{"add_on_code": "setup_fee", "units": 1}],
					"payment_method": {
						"payment_method_type": "invalid",
						"payment_method_id": "pm_invalid"
					}
				}
			}`).
			MockResponseWithCode(422, map[string]any{
				"status": 422,
				"error":  "Unprocessable Entity",
				"code":   "validation_errors",
				"error_details": map[string]any{
					"payment_method": []string{"invalid_payment_method"},
				},
			})
		defer server.Close()

		result, err := server.Client().Invoice().Create(context.Background(), &InvoiceOneOffInput{
			ExternalCustomerId: "CUSTOMER_1",
			Currency:           "USD",
			Fees: []InvoiceFeesInput{
				{AddOnCode: "setup_fee", Units: 1},
			},
			PaymentMethod: &PaymentMethodInput{
				PaymentMethodType: "invalid",
				PaymentMethodID:   "pm_invalid",
			},
		})
		c.Assert(result, qt.IsNil)
		c.Assert(err, qt.IsNotNil)
		c.Assert(err.HTTPStatusCode, qt.Equals, 422)
		c.Assert(err.Message, qt.Equals, "Unprocessable Entity")
		c.Assert(err.ErrorCode, qt.Equals, "validation_errors")
		c.Assert(err.ErrorDetail, qt.IsNotNil)
		details, detailErr := err.ErrorDetail.Details()
		c.Assert(detailErr, qt.IsNil)
		c.Assert(details["payment_method"], qt.DeepEquals, []string{"invalid_payment_method"})
	})

	t.Run("When creating a one-off invoice with a payment method", func(t *testing.T) {
		c := qt.New(t)

		server := lt.NewMockServer(c).
			MatchMethod("POST").
			MatchPath("/api/v1/invoices").
			MatchJSONBody(`{
				"invoice": {
					"external_customer_id": "CUSTOMER_1",
					"currency": "USD",
					"fees": [{"add_on_code": "setup_fee", "units": 1}],
					"payment_method": {
						"payment_method_type": "card",
						"payment_method_id": "pm_123456"
					}
				}
			}`).
			MockResponse(map[string]any{"invoice": mockInvoice})
		defer server.Close()

		result, err := server.Client().Invoice().Create(context.Background(), &InvoiceOneOffInput{
			ExternalCustomerId: "CUSTOMER_1",
			Currency:           "USD",
			Fees: []InvoiceFeesInput{
				{AddOnCode: "setup_fee", Units: 1},
			},
			PaymentMethod: &PaymentMethodInput{
				PaymentMethodType: "card",
				PaymentMethodID:   "pm_123456",
			},
		})
		c.Assert(err == nil, qt.IsTrue)
		c.Assert(result, qt.IsNotNil)
		c.Assert(result.LagoID.String(), qt.Equals, "1a901a90-1a90-1a90-1a90-1a901a901a90")
	})
}

func TestInvoiceRequest_CreateWithInvoiceCustomSections(t *testing.T) {
	t.Run("When creating a one-off invoice with invoice custom sections", func(t *testing.T) {
		c := qt.New(t)

		server := lt.NewMockServer(c).
			MatchMethod("POST").
			MatchPath("/api/v1/invoices").
			MatchJSONBody(`{
				"invoice": {
					"external_customer_id": "CUSTOMER_1",
					"currency": "USD",
					"fees": [{"add_on_code": "setup_fee", "units": 1}],
					"invoice_custom_section": {
						"invoice_custom_section_codes": ["section_1", "section_2"],
						"skip_invoice_custom_sections": true
					}
				}
			}`).
			MockResponse(map[string]any{"invoice": mockInvoice})
		defer server.Close()

		result, err := server.Client().Invoice().Create(context.Background(), &InvoiceOneOffInput{
			ExternalCustomerId: "CUSTOMER_1",
			Currency:           "USD",
			Fees:               []InvoiceFeesInput{{AddOnCode: "setup_fee", Units: 1}},
			InvoiceCustomSection: &InvoiceCustomSectionInput{
				InvoiceCustomSectionCodes: []string{"section_1", "section_2"},
				SkipInvoiceCustomSections: true,
			},
		})
		c.Assert(err == nil, qt.IsTrue)
		c.Assert(result, qt.IsNotNil)
		c.Assert(result.LagoID.String(), qt.Equals, "1a901a90-1a90-1a90-1a90-1a901a901a90")
	})
}

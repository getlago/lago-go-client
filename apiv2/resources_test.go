package apiv2

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
)

func TestResourceInputsAndActions(t *testing.T) {
	var samples map[string]json.RawMessage
	readFixture(t, "schema_samples.json", &samples)
	tests := []struct {
		name, path, method, body, response string
		query                              Query
		call                               func(*Client) error
	}{
		{"partial update", "/taxes/vat", "PATCH", `{"tax":{"name":"VAT","description":null}}`, "Tax", nil, func(c *Client) error {
			_, err := c.Tax().Patch(context.Background(), &TaxUpdate{Name: Value("VAT"), Description: Null[string]()}, "vat")
			return err
		}},
		{"void invoice", "/invoices/invoice-1/void", "POST", `{"generate_credit_note":false}`, "Invoice", nil, func(c *Client) error {
			_, err := c.Invoice().Void(context.Background(), "invoice-1", &VoidInvoiceInput{GenerateCreditNote: Value(false)})
			return err
		}},
		{"replace metadata", "/credit_notes/cn-1/metadata", "POST", `{"metadata":{}}`, "Metadata", nil, func(c *Client) error {
			_, err := c.CreditNote().ReplaceMetadata(context.Background(), "cn-1", map[string]*string{})
			return err
		}},
		{"list drafts", "/contracts", "GET", "", "ContractsPaginated", Query{"status": []string{"draft"}}, func(c *Client) error {
			_, err := c.Contract().GetList(context.Background(), Query{"status": []string{"draft"}})
			return err
		}},
		{"publish draft", "/contracts/contract-1/publish", "POST", "", "Contract", Query{"contract_code": "default", "expands": []string{"applied_rate_cards"}}, func(c *Client) error {
			_, err := c.Contract().Publish(context.Background(), "contract-1", Query{"contract_code": "default", "expands": []string{"applied_rate_cards"}})
			return err
		}},
		{"update selected contract", "/contracts/contract-1", "PUT", `{"contract":{"name":"Updated contract"}}`, "Contract", Query{"contract_code": "annual + default"}, func(c *Client) error {
			_, err := c.Contract().Update(context.Background(), &ContractUpdate{Name: Value("Updated contract")}, "contract-1", Query{"contract_code": "annual + default"})
			return err
		}},
		{"list taxes", "/taxes", "GET", "", "TaxesPaginated", Query{"limit": 2, "include_total_count": false}, func(c *Client) error {
			_, err := c.Tax().GetList(context.Background(), Query{"limit": 2, "include_total_count": false})
			return err
		}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != test.method || r.URL.Path != "/api/v2"+test.path {
					t.Errorf("unexpected request: %s %s", r.Method, r.URL)
				}
				data, err := io.ReadAll(r.Body)
				if err != nil {
					t.Error(err)
				}
				if test.body == "" {
					if len(data) != 0 {
						t.Errorf("unexpected body: %s", data)
					}
				} else if !jsonEqual(t, data, []byte(test.body)) {
					t.Errorf("unexpected body: %s", data)
				}
				query, err := test.query.values()
				if err != nil {
					t.Error(err)
				}
				if !reflect.DeepEqual(r.URL.Query(), query) {
					t.Errorf("unexpected query: %v", r.URL.Query())
				}
				_, _ = w.Write(samples[test.response])
			}))
			defer server.Close()
			if err := test.call(New().SetBaseURL(server.URL)); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestDraftAndWebhookModels(t *testing.T) {
	var samples map[string]json.RawMessage
	readFixture(t, "schema_samples.json", &samples)
	t.Run("create draft", func(t *testing.T) {
		var envelope map[string]map[string]any
		if err := json.Unmarshal(samples["Contract"], &envelope); err != nil {
			t.Fatal(err)
		}
		envelope["contract"]["status"] = "draft"
		envelope["contract"]["code"] = "initial"
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var body map[string]map[string]any
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Error(err)
			}
			if body["contract"]["code"] != "initial" || body["contract"]["status"] != "draft" || body["contract"]["started_at"] != "2027-01-01T00:00:00Z" {
				t.Errorf("unexpected draft: %v", body)
			}
			if err := json.NewEncoder(w).Encode(envelope); err != nil {
				t.Error(err)
			}
		}))
		defer server.Close()
		contract, err := New().SetBaseURL(server.URL).Contract().Create(context.Background(), &ContractCreate{ExternalID: "contract-1", Code: "initial", ExternalCustomerID: "customer-1", Status: Value("draft"), StartedAt: Value("2027-01-01T00:00:00Z")})
		if err != nil || contract.Status != "draft" || contract.Code == nil || *contract.Code != "initial" {
			t.Fatalf("unexpected draft: %v %v", contract, err)
		}
	})
	t.Run("signing keys", func(t *testing.T) {
		var envelope map[string]map[string]any
		if err := json.Unmarshal(samples["WebhookEndpoint"], &envelope); err != nil {
			t.Fatal(err)
		}
		var key any
		if err := json.Unmarshal(samples["WebhookEndpointSigningKeyObject"], &key); err != nil {
			t.Fatal(err)
		}
		envelope["webhook_endpoint"]["signing_keys"] = []any{key}
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Query().Get("expands[]") != "signing_keys" {
				t.Errorf("missing signing-key expansion: %s", r.URL)
			}
			if err := json.NewEncoder(w).Encode(envelope); err != nil {
				t.Error(err)
			}
		}))
		defer server.Close()
		endpoint, err := New().SetBaseURL(server.URL).WebhookEndpoint().Create(context.Background(), &WebhookEndpointCreate{WebhookURL: "https://example.com/webhooks/lago"}, Query{"expands": []string{"signing_keys"}})
		if err != nil {
			t.Fatal(err)
		}
		if endpoint.SigningKeys == nil || len(*endpoint.SigningKeys) != 1 || (*endpoint.SigningKeys)[0].SecretKey == "" {
			t.Fatal("signing keys lost")
		}
	})
}

func TestRatePropertiesRejectRemovedFieldAndKeepCustomProperties(t *testing.T) {
	var response RatePropertiesObject
	if err := json.Unmarshal([]byte(`{"pricing_group_keys":[]}`), &response); err == nil {
		t.Fatal("removed field accepted")
	}
	_, err := json.Marshal(RatePropertiesInput{AdditionalProperties: map[string]json.RawMessage{"pricing_group_keys": json.RawMessage(`null`)}})
	if err == nil {
		t.Fatal("removed input field accepted")
	}
	data := []byte(`{"amount":"1.234567890123456789","custom":{"pricing_group_keys":["region"]}}`)
	if err := json.Unmarshal(data, &response); err != nil {
		t.Fatal(err)
	}
	actual, err := json.Marshal(response)
	if err != nil {
		t.Fatal(err)
	}
	if !jsonEqual(t, actual, data) {
		t.Fatalf("custom pricing data lost: %s", actual)
	}
}

func TestContractResponseNullableCode(t *testing.T) {
	var contract ContractObject
	if err := json.Unmarshal([]byte(`{"code":null}`), &contract); err != nil {
		t.Fatal(err)
	}
	if contract.Code != nil {
		t.Fatal("expected a null contract code")
	}
	data, err := json.Marshal(contract)
	if err != nil {
		t.Fatal(err)
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		t.Fatal(err)
	}
	if string(fields["code"]) != "null" {
		t.Fatalf("nullable code missing from response: %s", data)
	}
}

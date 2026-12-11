package apiv2

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"reflect"
	"strings"
	"testing"
)

type catalogSyncTransport func(*http.Request) (*http.Response, error)

func (f catalogSyncTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestCatalogEntitlementRequests(t *testing.T) {
	type call struct {
		name, method, path, body, root string
		run                            func(*Client) error
	}
	ctx := context.Background()
	contract := Query{"contract_code": "annual"}
	calls := []call{
		{"plan create", "POST", "/api/v2/plans/standard/entitlements", `{"entitlement":{"feature_code":"analytics","values":[{"privilege_code":"seats","value":10},{"privilege_code":"sso","value":false}]}}`, "plan_entitlement", func(c *Client) error {
			_, err := c.PlanEntitlement("standard").Create(ctx, &EntitlementCreate{FeatureCode: "analytics", Values: Value([]EntitlementCreateValuesItem{{PrivilegeCode: "seats", Value: 10}, {PrivilegeCode: "sso", Value: false}})})
			return err
		}},
		{"plan create without values", "POST", "/api/v2/plans/standard/entitlements", `{"entitlement":{"feature_code":"analytics"}}`, "plan_entitlement", func(c *Client) error {
			_, err := c.PlanEntitlement("standard").Create(ctx, &EntitlementCreate{FeatureCode: "analytics"})
			return err
		}},
		{"plan set value", "PUT", "/api/v2/plans/standard/entitlements/analytics/values/sso", `{"value":false}`, "plan_entitlement", func(c *Client) error {
			_, err := c.PlanEntitlement("standard").UpdateValue(ctx, &PlanEntitlementValueInput{Value: false}, "analytics", "sso")
			return err
		}},
		{"plan remove value", "DELETE", "/api/v2/plans/standard/entitlements/analytics/values/sso", ``, "plan_entitlement", func(c *Client) error {
			_, err := c.PlanEntitlement("standard").DeleteValue(ctx, "analytics", "sso")
			return err
		}},
		{"contract create", "POST", "/api/v2/contracts/customer-1/entitlements", `{"entitlement":{"feature_code":"analytics","values":[{"privilege_code":"seats","value":"20"}]}}`, "contract_entitlement", func(c *Client) error {
			_, err := c.ContractEntitlement("customer-1").Create(ctx, &EntitlementCreate{FeatureCode: "analytics", Values: Value([]EntitlementCreateValuesItem{{PrivilegeCode: "seats", Value: "20"}})}, contract)
			return err
		}},
		{"contract get", "GET", "/api/v2/contracts/customer-1/entitlements/analytics", ``, "contract_entitlement", func(c *Client) error {
			_, err := c.ContractEntitlement("customer-1").Get(ctx, "analytics", contract)
			return err
		}},
		{"contract remove plan value", "PATCH", "/api/v2/contracts/customer-1/entitlements/analytics/values/seats", `{"value":null}`, "contract_entitlement", func(c *Client) error {
			_, err := c.ContractEntitlement("customer-1").PatchValue(ctx, &ContractEntitlementValueInput{Value: Null[any]()}, "analytics", "seats", contract)
			return err
		}},
	}
	for _, tc := range calls {
		t.Run(tc.name, func(t *testing.T) {
			client := New().SetRetryPolicy(nil).SetHTTPClient(&http.Client{Transport: catalogSyncTransport(func(r *http.Request) (*http.Response, error) {
				body, err := io.ReadAll(r.Body)
				if err != nil {
					t.Fatal(err)
				}
				if r.Method != tc.method || r.URL.Path != tc.path {
					t.Fatalf("unexpected request: %s %s", r.Method, r.URL)
				}
				if tc.body == "" {
					if len(body) != 0 {
						t.Fatalf("unexpected body: %s", body)
					}
				} else if !jsonEqual(t, body, []byte(tc.body)) {
					t.Fatalf("unexpected body: %s", body)
				}
				if strings.HasPrefix(tc.path, "/api/v2/contracts/") && r.URL.Query().Get("contract_code") != "annual" {
					t.Fatal("missing contract code")
				}
				return &http.Response{StatusCode: 200, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(`{"` + tc.root + `":{"feature_code":"analytics"}}`)), Request: r}, nil
			})})
			if err := tc.run(client); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestCatalogWalletSelectorsPreserveVariantFields(t *testing.T) {
	for _, body := range []string{
		`{"type":"fee_type","code":"metered"}`,
		`{"type":"product_category","code":"compute"}`,
		`{"type":"product","code":"api_requests","with_product_filters":false}`,
		`{"type":"product_filters","code":"eu","product_code":"api_requests"}`,
	} {
		var selector CatalogWalletSelectorObject
		if err := json.Unmarshal([]byte(body), &selector); err != nil {
			t.Fatal(err)
		}
		if selector.Code == "" {
			t.Fatal("lost selector code")
		}
		encoded, err := json.Marshal(selector)
		if err != nil {
			t.Fatal(err)
		}
		var before, after map[string]any
		if err := json.Unmarshal([]byte(body), &before); err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(encoded, &after); err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(before, after) {
			t.Fatalf("selector changed: %s -> %s", body, encoded)
		}
	}
}

func TestCatalogUsageSegmentsAndRemovedContractFields(t *testing.T) {
	body := `{"rate_model":"standard","rate_properties":{"amount":"100.000000000001"},"units":"1.25","events_count":1,"amount_cents":125,"from_datetime":"2022-04-29T08:59:51.123456Z","to_datetime":"2022-04-30T08:59:51.123456Z"}`
	var segment RateCardUsageSegmentObject
	if err := json.Unmarshal([]byte(body), &segment); err != nil {
		t.Fatal(err)
	}
	if segment.RateProperties["amount"] != "100.000000000001" || segment.Units != "1.25" {
		t.Fatalf("lost precision: %+v", segment)
	}
	for _, model := range []any{ContractCreate{}, ContractUpdate{}, ContractObject{}} {
		if _, ok := reflect.TypeOf(model).FieldByName("BillingTime"); ok {
			t.Fatalf("removed billing_time still exists in %T", model)
		}
	}
}

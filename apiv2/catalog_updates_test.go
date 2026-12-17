package apiv2

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"reflect"
	"strings"
	"testing"
)

type catalogSyncTransport func(*http.Request) (*http.Response, error)

func (f catalogSyncTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestCatalogEntitlementMapsAreWrappedOnce(t *testing.T) {
	for _, owner := range []string{"plan", "contract"} {
		t.Run(owner, func(t *testing.T) {
			responseRoot := "plan_entitlements"
			expectedMethod := "POST"
			path := "/api/v2/plans/standard/entitlements"
			if owner == "contract" {
				responseRoot = "contract_entitlements"
				expectedMethod = "PATCH"
				path = "/api/v2/contracts/customer-1/entitlements"
			}
			client := New().SetRetryPolicy(nil).SetHTTPClient(&http.Client{Transport: catalogSyncTransport(func(r *http.Request) (*http.Response, error) {
				body, err := io.ReadAll(r.Body)
				if err != nil {
					t.Fatal(err)
				}
				if r.Method != expectedMethod || r.URL.Path != path {
					t.Fatalf("unexpected request: %s %s", r.Method, r.URL)
				}
				var sent map[string]any
				if err := json.Unmarshal(body, &sent); err != nil {
					t.Fatal(err)
				}
				if !reflect.DeepEqual(sent, map[string]any{"entitlements": map[string]any{"analytics": map[string]any{"seats": float64(10), "sso": false}}}) {
					t.Fatalf("unexpected body: %s", body)
				}
				if owner == "contract" && r.URL.Query().Get("contract_code") != "annual" {
					t.Fatal("missing contract code")
				}
				return &http.Response{StatusCode: 200, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(`{"` + responseRoot + `":[]}`)), Request: r}, nil
			})})
			input := &EntitlementsUpdateInput{Entitlements: map[string]map[string]any{"analytics": {"seats": 10, "sso": false}}}
			if owner == "plan" {
				if _, err := client.PlanEntitlement("standard").Replace(context.Background(), input); err != nil {
					t.Fatal(err)
				}
			} else {
				if _, err := client.ContractEntitlement("customer-1").Update(context.Background(), input, Query{"contract_code": "annual"}); err != nil {
					t.Fatal(err)
				}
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

func TestCatalogEntitlementListsArePaginated(t *testing.T) {
	transport := func(root string) *http.Client {
		return &http.Client{Transport: catalogSyncTransport(func(r *http.Request) (*http.Response, error) {
			if r.Method != "GET" || r.URL.Query().Get("limit") != "2" || r.URL.Query().Get("before") != "cursor-1" || r.URL.Query().Get("include_total_count") != "true" {
				t.Fatalf("unexpected request: %s %s", r.Method, r.URL)
			}
			body := `{"` + root + `":[],"meta":{"next_cursor":"cursor-2","prev_cursor":null,"total_count":3}}`
			return &http.Response{StatusCode: 200, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(body)), Request: r}, nil
		})}
	}
	query := Query{"limit": 2, "before": "cursor-1", "include_total_count": true}

	plans, err := New().SetRetryPolicy(nil).SetHTTPClient(transport("plan_entitlements")).PlanEntitlement("standard").GetList(context.Background(), query)
	if err != nil {
		t.Fatal(err)
	}
	if plans.Meta == nil || plans.Meta.NextCursor == nil || *plans.Meta.NextCursor != "cursor-2" || plans.Meta.TotalCount == nil || *plans.Meta.TotalCount != 3 {
		t.Fatalf("unexpected plan meta: %+v", plans.Meta)
	}

	contracts, err := New().SetRetryPolicy(nil).SetHTTPClient(transport("contract_entitlements")).ContractEntitlement("contract-1").GetList(context.Background(), query)
	if err != nil {
		t.Fatal(err)
	}
	if contracts.Meta == nil || contracts.Meta.NextCursor == nil || *contracts.Meta.NextCursor != "cursor-2" || contracts.Meta.TotalCount == nil || *contracts.Meta.TotalCount != 3 {
		t.Fatalf("unexpected contract meta: %+v", contracts.Meta)
	}
}

func TestContractEntitlementListParsesSpecResponse(t *testing.T) {
	// Response shape of the findAllContractEntitlements example in lago-openapi.
	body := `{"contract_entitlements":[{"lago_contract_id":"1a901a90-1a90-1a90-1a90-1a901a901a90","feature_code":"analytics","source":"plan","values":[{"privilege_code":"seats","value":20,"plan_value":10,"source":"contract"}]}],"meta":{"next_cursor":null,"prev_cursor":null}}`
	client := New().SetRetryPolicy(nil).SetHTTPClient(&http.Client{Transport: catalogSyncTransport(func(r *http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: 200, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(body)), Request: r}, nil
	})})

	list, err := client.ContractEntitlement("contract_123").GetList(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(list.Entitlements) != 1 {
		t.Fatalf("expected one entitlement, got %+v", list.Entitlements)
	}
	got := list.Entitlements[0]
	if got.FeatureCode != "analytics" || got.Source != "plan" || len(got.Values) != 1 || got.Values[0].PrivilegeCode != "seats" || got.Values[0].Source != "contract" {
		t.Fatalf("unexpected entitlement: %+v", got)
	}
	if list.Meta == nil || list.Meta.NextCursor != nil {
		t.Fatalf("unexpected meta: %+v", list.Meta)
	}
}

func TestCatalogEntitlementListsReturnPaginationErrors(t *testing.T) {
	client := New().SetRetryPolicy(nil).SetHTTPClient(&http.Client{Transport: catalogSyncTransport(func(r *http.Request) (*http.Response, error) {
		body := `{"code":"invalid_pagination_parameter","details":[{"code":"invalid_token","field":"after","meta":{}}]}`
		return &http.Response{StatusCode: 400, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(body)), Request: r}, nil
	})})
	query := Query{"after": "bad"}

	_, planErr := client.PlanEntitlement("standard").GetList(context.Background(), query)
	_, contractErr := client.ContractEntitlement("contract-1").GetList(context.Background(), query)
	for _, err := range []error{planErr, contractErr} {
		var apiError *APIError
		if !errors.As(err, &apiError) || apiError.HTTPStatusCode != 400 || apiError.Code != "invalid_pagination_parameter" || len(apiError.Details) != 1 || apiError.Details[0].Field != "after" {
			t.Fatalf("unexpected error: %v", err)
		}
	}
}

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

func TestContractAlertWindow(t *testing.T) {
	for _, test := range []struct {
		name         string
		window       Optional[ContractAlertWindowInput]
		requestBody  string
		responseBody string
		want         *ContractAlertWindowObject
	}{
		{
			name:         "lifetime",
			window:       Value(ContractAlertWindowInput{Type: "lifetime"}),
			requestBody:  `{"alert":{"code":"lifetime_spend","alert_type":"usage_amount","scope":[],"window":{"type":"lifetime"},"thresholds":[{"value":"100.0"}]}}`,
			responseBody: `{"alert":{"code":"lifetime_spend","window":{"type":"lifetime"}}}`,
			want:         &ContractAlertWindowObject{Type: "lifetime"},
		},
		{
			name:         "unset and missing from the response",
			requestBody:  `{"alert":{"code":"lifetime_spend","alert_type":"usage_amount","scope":[],"thresholds":[{"value":"100.0"}]}}`,
			responseBody: `{"alert":{"code":"lifetime_spend"}}`,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			client := New().SetRetryPolicy(nil).SetHTTPClient(&http.Client{Transport: catalogSyncTransport(func(r *http.Request) (*http.Response, error) {
				body, err := io.ReadAll(r.Body)
				if err != nil {
					t.Fatal(err)
				}
				if r.Method != "POST" || !strings.HasSuffix(r.URL.Path, "/contracts/contract_123/alerts") || !jsonEqual(t, body, []byte(test.requestBody)) {
					t.Fatalf("unexpected request: %s %s %s", r.Method, r.URL, body)
				}
				return &http.Response{StatusCode: 200, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(test.responseBody)), Request: r}, nil
			})})

			alert, err := client.ContractAlert("contract_123").Create(context.Background(), &ContractAlertCreate{
				Code:       "lifetime_spend",
				AlertType:  "usage_amount",
				Scope:      []ContractAlertScopeInput{},
				Window:     test.window,
				Thresholds: []AlertThresholdInput{{Value: "100.0"}},
			})
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(alert.Window, test.want) {
				t.Fatalf("unexpected window: %+v", alert.Window)
			}
		})
	}
}

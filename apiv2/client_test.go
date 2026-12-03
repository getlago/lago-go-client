package apiv2

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	lago "github.com/getlago/lago-go-client"
)

func TestOptionalValues(t *testing.T) {
	type input struct {
		Omitted Optional[string]         `json:"omitted,omitzero"`
		Clear   Optional[string]         `json:"clear,omitzero"`
		Enabled Optional[bool]           `json:"enabled,omitzero"`
		Count   Optional[int64]          `json:"count,omitzero"`
		Items   Optional[[]string]       `json:"items,omitzero"`
		Extra   Optional[map[string]any] `json:"extra,omitzero"`
	}
	value := input{Clear: Null[string](), Enabled: Value(false), Count: Value[int64](0), Items: Value([]string{}), Extra: Value(map[string]any{})}
	data, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != `{"clear":null,"enabled":false,"count":0,"items":[],"extra":{}}` {
		t.Fatalf("unexpected body: %s", data)
	}
	var decoded input
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatal(err)
	}
	if decoded.Omitted.IsSet() || !decoded.Clear.IsNull() {
		t.Fatal("omitted and null fields must remain distinct")
	}
	if enabled, ok := decoded.Enabled.Get(); !ok || enabled {
		t.Fatal("false was lost")
	}
}

func TestRequestURLAndHeaders(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "PATCH" || r.URL.EscapedPath() != "/prefix/api/v2/parents/acme%2Fus/items/reference%2Ename%20%2B%2F%23%25" {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL)
		}
		query := r.URL.Query()
		if !reflect.DeepEqual(query["currencies[]"], []string{"EUR", "USD"}) || query.Get("metadata[team]") != "a&b" || query.Get("after") != "+/=" || query.Get("flag") != "false" || query.Has("skip") {
			t.Errorf("unexpected query: %v", query)
		}
		if r.Header.Get("Authorization") != "Bearer test-key" || r.Header.Get("Content-Type") != "application/json" {
			t.Error("missing headers")
		}
		body, err := io.ReadAll(r.Body)
		if err != nil {
			t.Error(err)
		}
		if string(body) != `{"item":{"description":null,"enabled":false}}` {
			t.Errorf("unexpected body: %s", body)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"amount":123.4567890123456789,"created_at":"2026-12-02T12:34:56.123456Z"}`)
	}))
	defer server.Close()
	client := New().SetBaseURL(server.URL + "/prefix/").SetApiKey("test-key").SetHTTPClient(server.Client())
	var result map[string]any
	err := client.request(context.Background(), "PATCH", "/parents/{parent}/items/{key}", map[string]string{"parent": "acme/us", "key": "reference.name +/#%"}, Query{"currencies": []string{"EUR", "USD"}, "metadata": map[string]string{"team": "a&b"}, "after": "+/=", "flag": false, "skip": nil}, map[string]any{"item": map[string]any{"description": nil, "enabled": false}}, &result)
	if err != nil {
		t.Fatal(err)
	}
	if result["amount"] != json.Number("123.4567890123456789") || result["created_at"] != "2026-12-02T12:34:56.123456Z" {
		t.Fatalf("precision lost: %#v", result)
	}
	if strings.TrimRight(lago.New().HttpClient.BaseURL, "/") != "https://api.getlago.com/api/v1" {
		t.Fatal("v1 configuration changed")
	}
}

func TestInvalidIdentifiersAndBaseURLs(t *testing.T) {
	for _, client := range []*Client{New(), New().SetBaseURL("not-a-url"), New().SetBaseURL("https://example.com/?token=value")} {
		if err := client.request(context.Background(), "GET", "/items/{code}", nil, nil, nil, nil); err == nil {
			t.Fatal("empty identifier accepted")
		}
	}
	for _, base := range []string{"not-a-url", "https://example.com/?token=value"} {
		if _, err := New().SetBaseURL(base).requestURL("/items", nil, nil); err == nil {
			t.Fatal("invalid base URL accepted")
		}
	}
}

func TestHTTPErrorDetails(t *testing.T) {
	for _, status := range []int{400, 401, 403, 404, 422, 500} {
		t.Run(http.StatusText(status), func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(status)
				_, _ = io.WriteString(w, `{"code":"validation_errors","details":[{"code":"value_is_mandatory","field":"name","meta":{}}]}`)
			}))
			defer server.Close()
			err := New().SetBaseURL(server.URL).request(context.Background(), "GET", "/items", nil, nil, nil, nil)
			var apiError *APIError
			if !errors.As(err, &apiError) || apiError.HTTPStatusCode != status || apiError.Code != "validation_errors" || len(apiError.Details) != 1 || apiError.Details[0].Field != "name" {
				t.Fatalf("unexpected error: %#v", err)
			}
		})
	}
}

func TestNonJSONErrorAndEmptySuccess(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/v2/error" {
			w.WriteHeader(502)
			_, _ = io.WriteString(w, "Bad gateway")
			return
		}
		_, _ = io.WriteString(w, " \n")
	}))
	defer server.Close()
	client := New().SetBaseURL(server.URL)
	err := client.request(context.Background(), "GET", "/error", nil, nil, nil, nil)
	var apiError *APIError
	if !errors.As(err, &apiError) || string(apiError.Body) != "Bad gateway" || apiError.HTTPStatusCode != 502 {
		t.Fatalf("unexpected error: %v", err)
	}
	if err := client.request(context.Background(), "POST", "/empty", nil, nil, nil, nil); err != nil {
		t.Fatal(err)
	}
}

func TestRateLimitRetryBodyAndCallback(t *testing.T) {
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			t.Error(err)
		}
		if string(body) != `{"description":null}` {
			t.Errorf("body changed: %s", body)
		}
		if calls.Add(1) == 1 {
			w.WriteHeader(429)
			_, _ = io.WriteString(w, `{"code":"rate_limit_exceeded"}`)
			return
		}
		w.Header().Set("x-ratelimit-limit", "100")
		w.Header().Set("x-ratelimit-remaining", "90")
		_, _ = io.WriteString(w, `{"ok":true}`)
	}))
	defer server.Close()
	var observations []*lago.RateLimitInfo
	policy := lago.DefaultRetryPolicy()
	policy.MaxAttempts = 2
	policy.InitialBackoff = 0
	policy.OnRateLimitInfo = func(info *lago.RateLimitInfo) { observations = append(observations, info) }
	client := New().SetBaseURL(server.URL).SetRetryPolicy(policy)
	if err := client.request(context.Background(), "PATCH", "/items", nil, nil, map[string]any{"description": nil}, new(any)); err != nil {
		t.Fatal(err)
	}
	if calls.Load() != 2 || len(observations) != 1 || *observations[0].Remaining != 90 || observations[0].URL != server.URL+"/api/v2/items" {
		t.Fatal("unexpected retries or callback")
	}
}

func TestRateLimitExhaustionAndCancellation(t *testing.T) {
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		w.Header().Set("x-ratelimit-limit", "100")
		w.Header().Set("x-ratelimit-reset", "100")
		w.WriteHeader(429)
		_, _ = io.WriteString(w, `{"code":"rate_limit_exceeded","details":[]}`)
	}))
	defer server.Close()
	client := New().SetBaseURL(server.URL).SetRetryPolicy(nil)
	err := client.request(context.Background(), "GET", "/items", nil, nil, nil, nil)
	var limited *RateLimitError
	var apiError *APIError
	if !errors.As(err, &limited) || !errors.As(err, &apiError) || *limited.Limit != 100 || apiError.Code != "rate_limit_exceeded" {
		t.Fatalf("unexpected rate limit: %v", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	client.SetRetryPolicy(lago.DefaultRetryPolicy())
	if err := client.request(ctx, "GET", "/items", nil, nil, nil, nil); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("expected cancellation: %v", err)
	}
	if calls.Load() != 2 {
		t.Fatalf("unexpected calls: %d", calls.Load())
	}
}

func TestAdditionalProperties(t *testing.T) {
	type object struct {
		Name string `json:"name"`
	}
	var value object
	extra, err := decodeAdditional([]byte(`{"name":"example","precise":1.234567890123456789}`), &value)
	if err != nil {
		t.Fatal(err)
	}
	if value.Name != "example" || string(extra["precise"]) != "1.234567890123456789" {
		t.Fatal("additional property lost")
	}
	encoded, err := encodeAdditional(value, extra)
	if err != nil || !strings.Contains(string(encoded), `"precise":1.234567890123456789`) {
		t.Fatalf("additional property changed: %s %v", encoded, err)
	}
	if _, err := encodeAdditional(value, map[string]json.RawMessage{"name": json.RawMessage(`"override"`)}); err == nil {
		t.Fatal("field collision accepted")
	}
	if _, err := decodeAdditional([]byte(`{"name":"example","removed":null}`), &value, "removed"); err == nil {
		t.Fatal("forbidden property accepted")
	}
}

func TestResponseDecodeErrorsRetainContext(t *testing.T) {
	for _, body := range []string{"", "null", `{}`, `{"item":null}`, `{"items":[]}`, `not JSON`} {
		t.Run(body, func(t *testing.T) {
			calls := 0
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				calls++
				w.Header().Set("X-Request-ID", "request-1")
				_, _ = io.WriteString(w, body)
			}))
			defer server.Close()
			var result struct {
				Item *struct{ Code string } `json:"item"`
			}
			err := New().SetBaseURL(server.URL).request(context.Background(), "POST", "/items", nil, nil, nil, &result)
			var decodeError *ResponseDecodeError
			if !errors.As(err, &decodeError) || decodeError.HTTPStatusCode != 200 || string(decodeError.Body) != body || decodeError.Headers.Get("X-Request-ID") != "request-1" || errors.Unwrap(err) == nil || calls != 1 {
				t.Fatalf("unexpected response: %v", err)
			}
		})
	}
}
func TestQueriesSupportTimestampsAndOptionalValues(t *testing.T) {
	instant := time.Date(2026, 1, 1, 0, 0, 0, 123456000, time.UTC)
	values, err := (Query{"created_at_from": instant, "flag": Value(false), "skip": Null[string](), "unset": Optional[string]{}, "nested": map[string]any{"code": Value("z")}}).values()
	if err != nil {
		t.Fatal(err)
	}
	if values.Get("created_at_from") != "2026-01-01T00:00:00.123456Z" || values.Get("flag") != "false" || values.Has("skip") || values.Has("unset") || values.Get("nested[code]") != "z" {
		t.Fatalf("unexpected query: %v", values)
	}
	if _, err := (Query{"bad": struct{ Name string }{"x"}}).values(); err == nil {
		t.Fatal("unsupported struct accepted")
	}
}

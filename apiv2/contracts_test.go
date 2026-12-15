package apiv2

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"strings"
	"testing"
)

type operationContract struct {
	ID             string   `json:"operation_id"`
	HTTP           string   `json:"http"`
	Path           string   `json:"path"`
	Parents        []string `json:"parents"`
	IDs            []string `json:"ids"`
	RequestSchema  *string  `json:"request_schema"`
	RequestRoot    *string  `json:"request_root"`
	ResponseSchema *string  `json:"response_schema"`
	ResponseRoot   *string  `json:"response_root"`
	Query          Query    `json:"query"`
}

func readFixture(t *testing.T, path string, target any) {
	t.Helper()
	data, err := os.ReadFile("testdata/" + path)
	if err != nil {
		t.Fatal(err)
	}
	if err := decodeJSON(data, target); err != nil {
		t.Fatal(err)
	}
}

func jsonEqual(t *testing.T, a, b []byte) bool {
	t.Helper()
	var x, y any
	if err := decodeJSON(a, &x); err != nil {
		t.Errorf("invalid JSON: %v", err)
		return false
	}
	if err := decodeJSON(b, &y); err != nil {
		t.Errorf("invalid JSON: %v", err)
		return false
	}
	return reflect.DeepEqual(x, y)
}

func TestOpenAPIOperations(t *testing.T) {
	var fixture struct {
		Revision   string              `json:"openapi_revision"`
		Operations []operationContract `json:"operations"`
	}
	readFixture(t, "operations.json", &fixture)
	var samples map[string]json.RawMessage
	readFixture(t, "schema_samples.json", &samples)
	if fixture.Revision != OpenAPIRevision || len(fixture.Operations) != 214 || len(operationCalls) != 214 {
		t.Fatal("incomplete OpenAPI operation coverage")
	}
	for _, op := range fixture.Operations {
		t.Run(op.ID, func(t *testing.T) {
			ids := map[string]string{}
			path := op.Path
			for _, id := range append(append([]string{}, op.Parents...), op.IDs...) {
				ids[id] = id + "-123"
				path = strings.ReplaceAll(path, "{"+id+"}", ids[id])
			}
			var expectedBody json.RawMessage
			var input any
			if op.RequestSchema != nil {
				expectedBody = samples[*op.RequestSchema]
				input = expectedBody
				if op.RequestRoot != nil {
					var envelope map[string]json.RawMessage
					if err := json.Unmarshal(expectedBody, &envelope); err != nil {
						t.Fatal(err)
					}
					if _, ok := envelope[*op.RequestRoot]; !ok {
						envelope[*op.RequestRoot] = json.RawMessage(`{}`)
					}
					input = envelope[*op.RequestRoot]
					var err error
					expectedBody, err = json.Marshal(envelope)
					if err != nil {
						t.Fatal(err)
					}
				}
			}
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != op.HTTP || r.URL.Path != "/api/v2"+path {
					t.Errorf("unexpected request: %s %s", r.Method, r.URL)
				}
				query, err := op.Query.values()
				if err != nil {
					t.Error(err)
				}
				if !reflect.DeepEqual(r.URL.Query(), query) {
					t.Errorf("query mismatch: %v != %v", r.URL.Query(), query)
				}
				if r.Header.Get("Authorization") != "Bearer test-key" {
					t.Error("missing authorization")
				}
				body, err := io.ReadAll(r.Body)
				if err != nil {
					t.Error(err)
				}
				if expectedBody == nil {
					if len(body) != 0 {
						t.Errorf("unexpected body: %s", body)
					}
				} else if !jsonEqual(t, body, expectedBody) {
					t.Errorf("body mismatch: %s != %s", body, expectedBody)
				}
				if op.ResponseSchema == nil {
					w.WriteHeader(http.StatusNoContent)
					return
				}
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write(samples[*op.ResponseSchema])
			}))
			defer server.Close()
			call, ok := operationCalls[op.ID]
			if !ok {
				t.Fatal("missing operation")
			}
			result, err := call(New().SetBaseURL(server.URL).SetApiKey("test-key"), context.Background(), input, op.Query, ids)
			if err != nil {
				t.Fatal(err)
			}
			if op.ResponseSchema == nil {
				if result != nil {
					t.Fatal("expected nil for empty response")
				}
				return
			}
			expected := samples[*op.ResponseSchema]
			if op.ResponseRoot != nil {
				var envelope map[string]json.RawMessage
				if err := json.Unmarshal(expected, &envelope); err != nil {
					t.Fatal(err)
				}
				expected = envelope[*op.ResponseRoot]
			}
			actual, err := json.Marshal(result)
			if err != nil {
				t.Fatal(err)
			}
			if !jsonEqual(t, actual, expected) {
				t.Errorf("response mismatch: %s != %s", actual, expected)
			}
		})
	}
}

func TestOpenAPISchemaSamples(t *testing.T) {
	var samples map[string]json.RawMessage
	readFixture(t, "schema_samples.json", &samples)
	if len(samples) != 243 || len(schemaFactories) != 243 {
		t.Fatal("incomplete schema coverage")
	}
	for name, sample := range samples {
		t.Run(name, func(t *testing.T) {
			factory, ok := schemaFactories[name]
			if !ok {
				t.Fatal("missing model")
			}
			model := factory()
			if err := decodeJSON(sample, model); err != nil {
				t.Fatal(err)
			}
			actual, err := json.Marshal(model)
			if err != nil {
				t.Fatal(err)
			}
			if !jsonEqual(t, actual, sample) {
				t.Errorf("schema fields lost: %s != %s", actual, sample)
			}
		})
	}
}

package apiv2

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestIndependentAPIResponses(t *testing.T) {
	for _, name := range []string{"contract", "current_usage", "webhook_endpoints", "credit_purchase_invoice"} {
		t.Run(name, func(t *testing.T) {
			body, err := os.ReadFile("testdata/responses/" + name + ".json")
			if err != nil {
				t.Fatal(err)
			}
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write(body) }))
			defer server.Close()
			client := New().SetBaseURL(server.URL)
			ctx := context.Background()
			var result any
			root := ""
			switch name {
			case "contract":
				result, err = client.Contract().Create(ctx, &ContractCreate{ExternalID: "contract-123", ExternalCustomerID: "customer-123", Code: "annual"})
				root = "contract"
			case "current_usage":
				result, err = client.Contract().CurrentUsage(ctx, "contract-123")
				root = "current_usage"
			case "webhook_endpoints":
				result, err = client.WebhookEndpoint().GetList(ctx)
			default:
				result, err = client.Invoice().Get(ctx, "invoice-1")
				root = "invoice"
			}
			if err != nil {
				t.Fatal(err)
			}
			actual, err := json.Marshal(result)
			if err != nil {
				t.Fatal(err)
			}
			expected := body
			if root != "" {
				var response map[string]json.RawMessage
				if err := json.Unmarshal(body, &response); err != nil {
					t.Fatal(err)
				}
				expected = response[root]
			}
			if !jsonEqual(t, actual, expected) {
				t.Fatalf("response changed: %s", actual)
			}
		})
	}
}
func TestPendingDownloadReturnsNilWithoutError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusAccepted) }))
	defer server.Close()
	result, err := New().SetBaseURL(server.URL).Invoice().DownloadPDF(context.Background(), "invoice-1")
	if err != nil || result != nil {
		t.Fatalf("unexpected result: %v, %v", result, err)
	}
}
func TestTypedTaxUpdateSendsAttributesUnderOneRoot(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		if string(body) != `{"tax":{"name":"New"}}` {
			t.Errorf("unexpected body: %s", body)
		}
		_, _ = io.WriteString(w, `{"tax":{"name":"New"}}`)
	}))
	defer server.Close()
	_, err := New().SetBaseURL(server.URL).Tax().Update(context.Background(), &TaxUpdate{Name: Value("New")}, "vat")
	if err != nil {
		t.Fatal(err)
	}
}
func TestSigningKeyFormattingIsRedacted(t *testing.T) {
	key := WebhookEndpointSigningKeyObject{SecretKey: "whsec_fake_test_secret"}
	for _, text := range []string{fmt.Sprint(key), fmt.Sprintf("%#v", key)} {
		if strings.Contains(text, key.SecretKey) {
			t.Fatal("secret exposed")
		}
	}
	body, err := json.Marshal(key)
	if err != nil || !strings.Contains(string(body), key.SecretKey) {
		t.Fatal("serialization changed")
	}
}

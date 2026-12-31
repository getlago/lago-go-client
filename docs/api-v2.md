# API v2 (beta)

The Go client supports all 210 operations in the [v2 OpenAPI specification at commit
`7991669`](https://github.com/getlago/lago-openapi/blob/7991669dbcb1b97b6fa841b1e8114efe97d0a9b3/openapi-lagov2.yaml).

## Configure the client

Import the v2 package from the existing Go module:

```go
import lagov2 "github.com/getlago/lago-go-client/apiv2"

client := lagov2.New().SetApiKey("your-api-key")
euClient := lagov2.New().SetApiKey("your-api-key").SetBaseURL("https://api.eu.getlago.com")
localClient := lagov2.New().SetApiKey("your-api-key").SetBaseURL("http://localhost:3000")
```

Pass the server base URL without `/api/v2`. A path prefix such as `https://example.com/lago` is supported.
The existing root package continues to use API v1. V2 events use the configured API server.

The default HTTP timeout is 10 seconds. Use `SetHTTPClient` to supply a configured `*http.Client`,
and pass a `context.Context` to each resource method for cancellation or request deadlines.
Configure the client before sharing it between goroutines.

## Create, retrieve, and update resources

Methods follow the existing Go client's naming: `Create`, `Get`, `GetList`, `Update`, `Patch`, and `Delete`.
Update methods accept the attributes before the resource identifier.

```go
ctx := context.Background()

tax, err := client.Tax().Create(ctx, &lagov2.TaxCreate{
    Code: "vat",
    Name: "VAT",
    Rate: "20",
})
if err != nil {
    return err
}

tax, err = client.Tax().Get(ctx, tax.Code)
tax, err = client.Tax().Update(ctx, &lagov2.TaxUpdate{Name: lagov2.Value("VAT 20%")}, "vat")
tax, err = client.Tax().Patch(ctx, &lagov2.TaxUpdate{Description: lagov2.Null[string]()}, "vat")
```

Pass resource attributes directly. Methods add the JSON root key required by the endpoint.
They accept the corresponding attribute struct or a map. Types such as `TaxCreate` and `TaxUpdate`
contain attributes; types such as `TaxCreateInput` describe the complete OpenAPI request envelope.
Action inputs such as `VoidInvoiceInput` and `RetryInvoicePaymentInput` describe the full action body.

## Omitted fields and explicit nulls

Optional input fields use `Optional[T]`:

- Leave a field at its zero value to omit it.
- Use `Value(value)` to send a value, including `false`, zero, empty strings, empty slices, and empty maps.
- Use `Null[T]()` to send an explicit JSON null.

For example, `TaxUpdate{Name: Value("VAT")}` sends only `name`, while
`TaxUpdate{Description: Null[string]()}` sends a null `description`.
When an optional field accepts several JSON types, use `Value[any](value)`.
Maps can also represent these choices directly: an absent key is omitted and a key with a nil value sends null.
The server validates supplied attributes.

## Responses and precision

Single-resource methods return typed pointers such as `*TaxObject`.
List methods retain their typed response envelope, including the collection and pagination metadata.
Optional response fields use pointers. Required nullable fields can also be nil.

Decimal strings remain strings, and timestamp strings retain their precision.
Numbers in fields that accept multiple types are decoded as `json.Number` rather than `float64`.
Pricing models retain supported custom fields in `AdditionalProperties` as `json.RawMessage` values.
The typed rate-property models reject the removed top-level `pricing_group_keys` field.

## Cursor pagination and filters

```go
page, err := client.Customer().GetList(ctx, lagov2.Query{
    "limit": 20,
    "include_total_count": true,
    "currencies": []string{"EUR", "USD"},
    "metadata": map[string]string{"reference": "account-123"},
})
if err != nil {
    return err
}
for _, customer := range page.Customers {
    fmt.Println(customer.ExternalID)
}
if page.Meta.NextCursor != nil {
    nextPage, err := client.Customer().GetList(ctx, lagov2.Query{"after": *page.Meta.NextCursor, "limit": 20})
    // Handle err and nextPage.
}
```

Use either `after` or `before`, with `limit` instead of v1's `page` and `per_page`.
Treat cursors as opaque strings. Counts are returned only when requested on the first page.
Rate and rate-phase lists return complete collections without pagination metadata.

`Query` encodes arrays as repeated bracketed parameters and nested maps using bracket notation.
Nil query values are omitted; false, zero, and empty strings are sent.
Use only the filters and expansions supported by the endpoint.

## Nested resources and actions

```go
filters, err := client.ProductFilter("storage").GetList(ctx)
rates, err := client.RateCardRate("storage-rates").GetList(ctx)
phases, err := client.PlanRatePhase("standard", "storage-rates").GetList(ctx)

invoice, err := client.Invoice().Void(ctx, "invoice-id", &lagov2.VoidInvoiceInput{
    GenerateCreditNote: lagov2.Value(false),
})
metadata, err := client.CreditNote().ReplaceMetadata(ctx, "credit-note-id", map[string]string{"reference": "account-123"})
```

Pass parent identifiers when obtaining a nested resource, then pass the child identifier to its methods.
Identifiers are encoded as individual path segments, including periods in metadata keys.
Metadata methods accept the metadata map directly. `ReplaceMetadata` replaces all keys;
`UpdateMetadata` and `PatchMetadata` merge keys.
Methods with no response body, such as `ResendEmail`, return only an error.

## Draft contracts and webhook signing keys

```go
contract, err := client.Contract().Create(ctx, &lagov2.ContractCreate{
    ExternalID: "contract-123",
    Code: "initial",
    ExternalCustomerID: "customer-123",
    Status: lagov2.Value("draft"),
    StartedAt: lagov2.Value("2027-01-01T00:00:00Z"),
})
contract, err = client.Contract().Publish(ctx, "contract-123", lagov2.Query{"expands": []string{"applied_rate_cards"}})

endpoint, err := client.WebhookEndpoint().Create(ctx, &lagov2.WebhookEndpointCreate{
    WebhookURL: "https://example.com/webhooks/lago",
}, lagov2.Query{"expands": []string{"signing_keys"}})
```

Drafts require a start timestamp and do not bill until published.
A contract code is required on creation and cannot be changed. Pass `contract_code` in a `Query`
when several contracts share the external ID, including canceled and terminated contracts.
The selector is optional when the external ID identifies a single contract. It applies to contract
retrieval, updates, termination, publishing, current usage, and nested rate cards and phases.

```go
contract, err = client.Contract().Update(ctx, &lagov2.ContractUpdate{
    Name: lagov2.Value("Updated contract"),
}, "contract-123", lagov2.Query{"contract_code": "initial"})
cards, err := client.ContractAppliedRateCard("contract-123").GetList(ctx, lagov2.Query{"contract_code": "initial"})
```

New webhook endpoints use Standard Webhooks signing. Signing-key expansions require webhook endpoint write permission.
Webhook list and delete operations do not support expansions.

## Errors and retries

Use `errors.As` to inspect v2 errors:

```go
var apiError *lagov2.APIError
var rateLimitError *lagov2.RateLimitError
if errors.As(err, &rateLimitError) {
    fmt.Println(rateLimitError.Reset)
} else if errors.As(err, &apiError) {
    fmt.Println(apiError.HTTPStatusCode, apiError.Code, apiError.Details)
}
```

`APIError` retains the response body, headers, URL, HTTP status, v2 error code, and structured details.
`RateLimitError` unwraps to `APIError` and exposes rate-limit headers.

V2 reuses the existing root package's `lago.RetryPolicy`, including `OnRateLimitInfo`.
The default is three total attempts for HTTP 429 responses. `SetRetryPolicy(nil)` disables retries.
Retries preserve the request body and respect context cancellation. Customize retry settings with
`lago.DefaultRetryPolicy()` and `SetRetryPolicy(policy)`.

## Supported resources

Resource accessors include `Tax`, `ProductCategory`, `Product`, `ProductFilter`, `RateCard`, `RateCardRate`,
`Plan`, `PlanAppliedRateCard`, `PlanRatePhase`, `Contract`, `ContractAppliedRateCard`, `ContractRatePhase`,
`Invoice`, `Fee`, `Payment`, `PaymentRequest`, `PaymentReceipt`, `CreditNote`, `Customer`, `Organization`,
`BillingEntity`, `BillableMetric`, `Event`, `ActivityLog`, `APILog`, `SecurityLog`, and `WebhookEndpoint`.
`CatalogPlan` is an alias for `Plan`.

The resource files under `apiv2/` define all supported methods and their signatures.
Only operations present in the pinned v2 specification are exposed.

## Tests

Run the existing mocked test suite with `go test ./...`. The v2 tests use local mock HTTP servers
and cover every documented operation and all 245 schema samples.

## Features, entitlements, wallets, and alerts

```go
_, err := client.Feature().Get(ctx, "analytics", lagov2.Query{"expands": []string{"privileges"}})
_, err = client.FeaturePrivilege("analytics").GetList(ctx)
_, err = client.PlanEntitlement("standard").Create(ctx, &lagov2.EntitlementCreate{
    FeatureCode: "analytics",
    Values:      []lagov2.EntitlementCreateValue{{PrivilegeCode: "seats", Value: 10}},
})
_, err = client.ContractEntitlement("contract-123").UpdateValue(ctx,
    &lagov2.ContractEntitlementValueInput{Value: 20}, "analytics", "seats",
    lagov2.Query{"contract_code": "annual"})
_, err = client.ContractWalletTransaction("contract-123", "prepaid").GetList(ctx,
    lagov2.Query{"contract_code": "annual"})
```

An entitlement grants one feature: `Create` adds it, `UpdateValue`, `PatchValue` and `DeleteValue` change one privilege value, and `Delete` removes it. Wallet create and update methods take resource attributes, like other resources.

Plan and contract wallets support create, retrieve, update, and delete operations. Wallet transactions are read-only.
Wallet operations require catalog wallets to be enabled for the organization.
Contract alerts and plan/contract wallet alerts have separate resource accessors. Contract usage alerts monitor all contract versions sharing an external identifier; they do not accept `contract_code`.

A contract alert measures usage over its `Window`: `contract_interval` (the default) covers the current billing period of each rate card, and `lifetime` covers usage since the start of the contract, without a reset at renewal. The window cannot change after creation.

```go
alert, err := client.ContractAlert("contract-123").Create(ctx, &lagov2.ContractAlertCreate{
    Code:       "lifetime_spend",
    AlertType:  "usage_amount",
    Scope:      []lagov2.ContractAlertScopeInput{},
    Window:     lagov2.Value(lagov2.ContractAlertWindowInput{Type: "lifetime"}),
    Thresholds: []lagov2.AlertThresholdInput{{Value: "5000000"}},
})
```

Privilege and wallet-alert lists return the complete collection without cursor metadata. Wallet, transaction, feature, contract-alert, plan entitlement and contract entitlement lists use cursor pagination.

Current usage contains totals for each rate card and a `segments` array with each segment's pricing, units, amount, and timestamps.
Applied contract rate cards accept `billing_scope` (`cycle` or `segment`).

## Typed inputs and response errors

Methods take typed resource attributes, such as `*TaxUpdate`, and add the request root once.
Pass the full typed envelope only for operations whose body has no root, such as the entitlement value inputs.

`ResponseDecodeError` retains the HTTP status, URL, headers, raw body, and parsing error.
Missing response roots and unexpected empty responses return this error. Pending document downloads (HTTP 202) return `nil` without an error.
Query values support RFC 3339 `time.Time` values and `Optional` values; unset and null query values are omitted. Unsupported struct values return an error.
The package is named `apiv2` to keep its import path distinct from a future v2 Go module.

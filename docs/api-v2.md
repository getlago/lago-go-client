# API v2 (beta)

## Configure the client

Import the v2 package from the existing Go module:

```go
import lagov2 "github.com/getlago/lago-go-client/v2"

client := lagov2.New().SetApiKey("your-api-key")
euClient := lagov2.New().SetApiKey("your-api-key").SetBaseURL("https://api.eu.getlago.com")
localClient := lagov2.New().SetApiKey("your-api-key").SetBaseURL("http://localhost:3000")
```

Pass the server base URL without `/api/v2`. A path prefix such as `https://example.com/lago` is supported.
The existing root package continues to use API v1. V2 events use the configured API server.

The default HTTP timeout is 10 seconds. Use `SetHTTPClient` to supply a configured `*http.Client`,
and pass a `context.Context` to each resource method for cancellation or request deadlines.
Configure the client before sharing it between goroutines.

## Omitted fields and explicit nulls

Optional input fields use `Optional[T]`:

- Leave a field at its zero value to omit it.
- Use `Value(value)` to send a value, including `false`, zero, empty strings, empty slices, and empty maps.
- Use `Null[T]()` to send an explicit JSON null.

Use `IsSet`, `IsNull`, and `Get` to inspect an optional field. Maps can also express these choices directly:
an absent key is omitted and a key with a nil value sends null.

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

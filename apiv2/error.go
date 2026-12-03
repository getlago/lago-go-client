package apiv2

import (
	"encoding/json"
	"fmt"
	"net/http"
)

// ErrorDetail describes a field validation error from API v2.
type ErrorDetail struct {
	Code  string         `json:"code"`
	Field string         `json:"field"`
	Meta  map[string]any `json:"meta"`
}

// APIError retains the HTTP response and the structured v2 error body.
type APIError struct {
	HTTPStatusCode int
	Code           string
	Details        []ErrorDetail
	URL            string
	Body           []byte
	Headers        http.Header
}

func (e *APIError) Error() string {
	return fmt.Sprintf("Lago API v2: HTTP %d %s", e.HTTPStatusCode, e.Code)
}

func newAPIError(response *http.Response, requestURL string, data []byte) *APIError {
	var body struct {
		Code    string        `json:"code"`
		Details []ErrorDetail `json:"details"`
	}
	_ = json.Unmarshal(data, &body)
	return &APIError{HTTPStatusCode: response.StatusCode, Code: body.Code, Details: body.Details, URL: requestURL, Body: data, Headers: response.Header.Clone()}
}

// RateLimitError is returned when HTTP 429 retries are disabled or exhausted.
// It unwraps to APIError for callers using errors.As.
type RateLimitError struct {
	APIError  *APIError
	Limit     *int
	Remaining *int
	Reset     *int
}

func (e *RateLimitError) Error() string { return e.APIError.Error() }
func (e *RateLimitError) Unwrap() error { return e.APIError }

// ResponseDecodeError indicates that a successful response could not be decoded.
// HTTP context is retained in APIError and the original error is available through errors.Unwrap.
type ResponseDecodeError struct {
	*APIError
	Err error
}

func (e *ResponseDecodeError) Error() string {
	return fmt.Sprintf("decode API v2 response (HTTP %d): %v", e.HTTPStatusCode, e.Err)
}
func (e *ResponseDecodeError) Unwrap() error { return e.Err }

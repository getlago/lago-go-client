package apiv2

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"reflect"
	"regexp"
	"strings"
	"time"

	lago "github.com/getlago/lago-go-client"
)

const BaseURL = "https://api.getlago.com"
const APIPath = "/api/v2/"

var pathParameter = regexp.MustCompile(`\{([^}]+)\}`)

// Client configures API v2 independently of the existing v1 client.
// Configure it before sharing it between goroutines.
type Client struct {
	BaseURL     string
	HTTPClient  *http.Client
	RetryPolicy *lago.RetryPolicy
	apiKey      string
}

func New() *Client {
	return &Client{
		BaseURL:     BaseURL,
		HTTPClient:  &http.Client{Timeout: 10 * time.Second},
		RetryPolicy: lago.DefaultRetryPolicy(),
	}
}

func (c *Client) SetApiKey(key string) *Client { c.apiKey = key; return c }
func (c *Client) SetBaseURL(serverURL string) *Client {
	c.BaseURL = strings.TrimRight(serverURL, "/")
	return c
}
func (c *Client) SetHTTPClient(client *http.Client) *Client { c.HTTPClient = client; return c }

// SetRetryPolicy reuses the v1 retry configuration. Passing nil disables retries.
func (c *Client) SetRetryPolicy(policy *lago.RetryPolicy) *Client { c.RetryPolicy = policy; return c }

func (c *Client) requestURL(path string, identifiers map[string]string, query Query) (string, error) {
	var pathErr error
	path = pathParameter.ReplaceAllStringFunc(path, func(placeholder string) string {
		name := placeholder[1 : len(placeholder)-1]
		value := identifiers[name]
		if value == "" {
			pathErr = fmt.Errorf("path identifier %s must not be empty", name)
		}
		return strings.NewReplacer(".", "%2E", "+", "%2B").Replace(url.PathEscape(value))
	})
	if pathErr != nil {
		return "", pathErr
	}
	base, err := url.Parse(c.BaseURL)
	if err != nil {
		return "", err
	}
	if base.Scheme != "http" && base.Scheme != "https" || base.Host == "" || base.RawQuery != "" || base.Fragment != "" {
		return "", fmt.Errorf("invalid API server base URL")
	}
	uri, err := url.Parse(strings.TrimRight(c.BaseURL, "/") + APIPath + strings.TrimLeft(path, "/"))
	if err != nil {
		return "", err
	}
	values, err := query.values()
	if err != nil {
		return "", err
	}
	uri.RawQuery = values.Encode()
	return uri.String(), nil
}

func (c *Client) request(ctx context.Context, method, path string, identifiers map[string]string, query Query, body, result any) error {
	requestURL, err := c.requestURL(path, identifiers, query)
	if err != nil {
		return err
	}
	var content []byte
	if body != nil {
		content, err = json.Marshal(body)
		if err != nil {
			return err
		}
	}
	httpClient := c.HTTPClient
	if httpClient == nil {
		httpClient = http.DefaultClient
	}
	for attempt := 0; ; attempt++ {
		req, err := http.NewRequestWithContext(ctx, method, requestURL, bytes.NewReader(content))
		if err != nil {
			return err
		}
		req.Header.Set("Authorization", "Bearer "+c.apiKey)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Accept", "application/json")
		req.Header.Set("User-Agent", "lago-go-client/api-v2")
		response, err := httpClient.Do(req)
		if err != nil {
			return err
		}
		data, readErr := io.ReadAll(response.Body)
		_ = response.Body.Close()
		if readErr != nil {
			return readErr
		}
		policy := c.RetryPolicy
		if response.StatusCode == http.StatusTooManyRequests {
			limit := lago.ParseRateLimitError(&lago.Error{HTTPStatusCode: response.StatusCode}, response.Header)
			if policy != nil && policy.EnableRetry && attempt < policy.MaxAttempts-1 {
				if err := lago.WaitForRateLimit(ctx, limit, policy, attempt); err != nil {
					return err
				}
				continue
			}
			return &RateLimitError{APIError: newAPIError(response, requestURL, data), Limit: limit.Limit, Remaining: limit.Remaining, Reset: limit.Reset}
		}
		c.emitRateLimitInfo(response, method, requestURL)
		if response.StatusCode < 200 || response.StatusCode >= 300 {
			return newAPIError(response, requestURL, data)
		}
		if result == nil {
			return nil
		}
		if len(bytes.TrimSpace(data)) == 0 {
			if response.StatusCode == http.StatusAccepted && (strings.HasSuffix(path, "/download_pdf") || strings.HasSuffix(path, "/download_xml")) {
				return nil
			}
			return &ResponseDecodeError{APIError: newAPIError(response, requestURL, data), Err: fmt.Errorf("expected a response body")}
		}
		if err := decodeJSON(data, result); err != nil {
			return &ResponseDecodeError{APIError: newAPIError(response, requestURL, data), Err: err}
		}
		if err := validateResponseRoots(data, result); err != nil {
			return &ResponseDecodeError{APIError: newAPIError(response, requestURL, data), Err: err}
		}
		return nil
	}
}

func validateResponseRoots(data []byte, result any) error {
	typ := reflect.TypeOf(result)
	if typ.Kind() != reflect.Pointer || typ.Elem().Kind() != reflect.Struct {
		return nil
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		return err
	}
	for i := 0; i < typ.Elem().NumField(); i++ {
		tag := typ.Elem().Field(i).Tag.Get("json")
		parts := strings.Split(tag, ",")
		if tag == "" || parts[0] == "-" || len(parts) > 1 {
			continue
		}
		raw, ok := fields[parts[0]]
		if !ok || bytes.Equal(bytes.TrimSpace(raw), []byte("null")) {
			return fmt.Errorf("missing response field %s", parts[0])
		}
	}
	return nil
}

func (c *Client) emitRateLimitInfo(response *http.Response, method, requestURL string) {
	if c.RetryPolicy == nil || c.RetryPolicy.OnRateLimitInfo == nil {
		return
	}
	headers := lago.ParseRateLimitError(&lago.Error{}, response.Header)
	if headers.Limit == nil && headers.Remaining == nil && headers.Reset == nil {
		return
	}
	defer func() {
		if value := recover(); value != nil {
			log.Printf("lago: OnRateLimitInfo callback panicked: %v", value)
		}
	}()
	c.RetryPolicy.OnRateLimitInfo(&lago.RateLimitInfo{Limit: headers.Limit, Remaining: headers.Remaining, Reset: headers.Reset, Method: method, URL: requestURL})
}

func decodeJSON(data []byte, target any) error {
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()
	if err := decoder.Decode(target); err != nil {
		return err
	}
	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		if err != nil {
			return err
		}
		return fmt.Errorf("unexpected trailing JSON value")
	}
	return nil
}

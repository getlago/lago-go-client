package apiv2

import "fmt"

// String omits the signing secret from formatted model output.
func (key WebhookEndpointSigningKeyObject) String() string {
	return fmt.Sprintf("WebhookEndpointSigningKeyObject{LagoID:%q, SecretKey:[REDACTED], CreatedAt:%q}", key.LagoID, key.CreatedAt)
}
func (key WebhookEndpointSigningKeyObject) GoString() string { return key.String() }

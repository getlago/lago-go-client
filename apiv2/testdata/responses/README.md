# API response fixtures

These are handwritten examples of response bodies, checked against the serializers
in [lago-api at commit 1f28301](https://github.com/getlago/lago-api/tree/1f28301e6859024ef159b2d335276fac60451a63/app/serializers/v2).
They are not generated from OpenAPI and were not captured from a running server.
All identifiers and values are fake.

- `contract.json`: `ContractSerializer`, with no `billing_time` field.
- `current_usage.json`: `ContractUsageSerializer`, `RateCardUsageSerializer`, and
  `RateCardUsageSegmentSerializer`, with two price segments.
- `webhook_endpoints.json`: `WebhookEndpointSerializer`, with JWT and HMAC endpoints
  and entitlement events.
- `credit_purchase_invoice.json`: `InvoiceSerializer` and `FeeSerializer`, with a
  wallet credit purchase fee.

Keep these fixtures independent of `schema_samples.json`. Update them when the
API response changes, then check whether the client models also need to change.

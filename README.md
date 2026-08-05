# go-integration-package

Official Go SDK for the [CoinPay](https://coinpay.finance) merchant payment API. Zero third-party dependencies — built entirely on the Go standard library.

This is a sibling to CoinPay's `php-integration` (framework-agnostic PHP) and `laravel-integration` (Laravel) SDKs, implementing the same API contract idiomatically for Go.

## Installation

```sh
go get github.com/coinpay-finance/go-integration-package
```

Requires Go 1.21 or later.

## Usage

### Creating a client

```go
import coinpay "github.com/coinpay-finance/go-integration-package"

client := coinpay.NewClient("your-api-key")
```

Options are available for staging environments, custom `*http.Client`s, and timeouts:

```go
client := coinpay.NewClient(
    "your-api-key",
    coinpay.WithBaseURL("https://staging.coinpay.finance/api/v1/coin-pay"),
    coinpay.WithTimeout(15*time.Second),
    // coinpay.WithHTTPClient(myCustomHTTPClient), // takes precedence over WithTimeout
)
```

### Creating a payment

```go
ctx := context.Background()

resp, err := client.CreatePayment(ctx, coinpay.CreatePaymentRequest{
    Amount:      25.00,
    RedirectURL: "https://merchant.example.com/checkout/return",
    ClientRefID: "order-1042",
    // Optional fields:
    // PayerIdentity: "...",
    // Name:          "Jane Doe",
    // Description:   "Order #1042",
    // NationalCode:  "...",
})
if err != nil {
    var apiErr *coinpay.APIError
    if errors.As(err, &apiErr) {
        log.Printf("CoinPay rejected the payment: status=%d message=%q", apiErr.StatusCode, apiErr.Message)
    }
    return err
}

fmt.Println("redirect the payer to:", resp.URL)
fmt.Println("transaction id:", resp.TransactionID)
```

### Checking payment status

```go
status, err := client.GetPaymentStatus(ctx, resp.TransactionID)
if err != nil {
    var apiErr *coinpay.APIError
    if errors.As(err, &apiErr) {
        log.Printf("status check failed: status=%d message=%q", apiErr.StatusCode, apiErr.Message)
    }
    return err
}

fmt.Printf("status=%s amount=%v hash=%s network=%s\n",
    status.Status, status.Amount, status.TransactionHash, status.Network)
```

> **Note on `GetPaymentStatus`'s endpoint shape:** it calls `GET {baseURL}` — the bare base URL, with no `/payment` or other path segment, plus a `transaction_id` query parameter. That's unusual for a REST API (it's the same endpoint used to *create* a payment, minus the `/payment` segment), but it matches what CoinPay's other official SDKs do today, and there's no independent way to verify a "more correct" shape from this package alone. Worth confirming against CoinPay's API docs/team.

### Verifying inbound webhooks

CoinPay signs webhook requests two ways:

- **Current (primary): HMAC-SHA256.** Headers `X-Coinpay-Signature: v1=<hex-hmac-sha256>`, `X-Coinpay-Timestamp: <unix-seconds>`, `X-Coinpay-Delivery: <uuid>`. The signature covers `"{timestamp}.{deliveryID}.{rawBody}"`.
- **Legacy (deprecated but still supported):** a static shared-secret header, `SECRET`, compared directly against your configured webhook secret.

Prefer the HMAC scheme for new integrations; only fall back to the legacy comparator for webhooks you know are still signed the old way.

**Important:** `VerifySignature` needs the *raw, unmodified* request body bytes — exactly as received, before any JSON decoding. `http.Request.Body` can only be read once, so read it yourself first, verify the signature against those bytes, and only then decode JSON from a fresh reader over the same bytes:

```go
func webhookHandler(w http.ResponseWriter, r *http.Request) {
    rawBody, err := io.ReadAll(r.Body)
    if err != nil {
        http.Error(w, "failed to read body", http.StatusBadRequest)
        return
    }
    defer r.Body.Close()

    // HMAC-SHA256 (current, primary scheme):
    ok, err := coinpay.VerifySignature(
        rawBody,
        r.Header.Get("X-Coinpay-Timestamp"),
        r.Header.Get("X-Coinpay-Delivery"),
        r.Header.Get("X-Coinpay-Signature"),
        webhookSecret,
    )
    if err != nil || !ok {
        http.Error(w, "invalid signature", http.StatusUnauthorized)
        return
    }

    // Only decode JSON *after* verifying against the raw bytes.
    var payload coinpay.WebhookPayload
    if err := json.Unmarshal(rawBody, &payload); err != nil {
        http.Error(w, "invalid payload", http.StatusBadRequest)
        return
    }

    log.Printf("payment %s is now %s", payload.TransactionID, payload.Status)
    w.WriteHeader(http.StatusOK)
}
```

For a webhook still using the legacy static-secret scheme:

```go
if !coinpay.VerifyLegacySecret(r.Header.Get("SECRET"), webhookSecret) {
    http.Error(w, "invalid signature", http.StatusUnauthorized)
    return
}
```

`VerifySignature` rejects timestamps more than `coinpay.MaxWebhookClockSkew` (300 seconds) away from the current time, in either direction, to guard against replay attacks. Failures are reported via sentinel errors (`coinpay.ErrInvalidSignature`, `coinpay.ErrTimestampOutOfRange`, `coinpay.ErrMissingSecret`, `coinpay.ErrInvalidSignatureFormat`, `coinpay.ErrInvalidTimestamp`) that you can check with `errors.Is`.

## Error handling

Every method that talks to the API returns a `*coinpay.APIError` on failure — either a non-200 HTTP response, or a 200 response missing fields the SDK expects. Use `errors.As` to inspect it:

```go
var apiErr *coinpay.APIError
if errors.As(err, &apiErr) {
    fmt.Println(apiErr.StatusCode) // HTTP status code
    fmt.Println(apiErr.Message)    // API's "message" field, if present
}
```

## Testing

```sh
go vet ./...
go build ./...
go test ./...
```

All network calls in the test suite are made against local `httptest` servers — no live CoinPay credentials or network access are required.

## License

See the repository's license file (if present) or contact CoinPay for licensing terms.

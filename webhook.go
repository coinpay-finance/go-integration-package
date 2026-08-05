package coinpay

import (
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
)

// MaxWebhookClockSkew is the maximum allowed difference, in either
// direction, between a webhook's X-Coinpay-Timestamp and the current time
// before VerifySignature rejects the request.
const MaxWebhookClockSkew = 300 * time.Second

// signaturePrefix is the scheme tag CoinPay prefixes onto the
// X-Coinpay-Signature header value, e.g. "v1=<hex digest>".
const signaturePrefix = "v1="

// Sentinel errors returned by VerifySignature. Use errors.Is to check for
// a specific failure reason.
var (
	// ErrMissingSecret is returned when an empty webhook secret is supplied.
	ErrMissingSecret = errors.New("coinpay: webhook secret is empty")
	// ErrInvalidSignatureFormat is returned when the X-Coinpay-Signature
	// header value isn't in the expected "v1=<hex>" form.
	ErrInvalidSignatureFormat = errors.New("coinpay: webhook signature is not in the expected v1=<hex> format")
	// ErrInvalidTimestamp is returned when X-Coinpay-Timestamp isn't a
	// valid unix-seconds integer.
	ErrInvalidTimestamp = errors.New("coinpay: webhook timestamp is not a valid unix timestamp")
	// ErrTimestampOutOfRange is returned when the webhook's timestamp is
	// further than MaxWebhookClockSkew from the current time, in either
	// direction.
	ErrTimestampOutOfRange = errors.New("coinpay: webhook timestamp is outside the allowed clock skew")
	// ErrInvalidSignature is returned when the recomputed HMAC digest does
	// not match the provided signature.
	ErrInvalidSignature = errors.New("coinpay: webhook signature does not match")
)

// WebhookPayload is the JSON body CoinPay sends to a merchant's webhook
// endpoint for a payment status update. Unmarshal the raw request body
// into this struct after verifying its signature with VerifySignature.
type WebhookPayload struct {
	Status          string  `json:"status"`
	Reason          string  `json:"reason"`
	TransactionID   string  `json:"transaction_id"`
	Amount          float64 `json:"amount"`
	TransactionHash string  `json:"transaction_hash"`
}

// VerifySignature verifies a CoinPay webhook request using the current
// (primary) HMAC-SHA256 signing scheme.
//
// Parameters map directly to the webhook request's headers and raw body:
//
//   - rawBody must be the *exact*, unmodified request body bytes as
//     received, read before any JSON decoding. Decoding the body into a
//     struct and re-marshaling it (or otherwise reformatting it) before
//     calling VerifySignature will change the bytes and break the
//     signature check — see the package README for the standard
//     http.Request body-reading pattern.
//   - timestamp is the X-Coinpay-Timestamp header value (unix seconds).
//   - deliveryID is the X-Coinpay-Delivery header value (a UUID).
//   - providedSignature is the X-Coinpay-Signature header value, in the
//     form "v1=<hex-hmac-sha256-digest>".
//   - secret is the merchant's configured webhook signing secret.
//
// The digest covers the concatenation "{timestamp}.{deliveryID}.{rawBody}",
// i.e. hex(hmac_sha256(secret, timestamp + "." + deliveryID + "." + rawBody)).
//
// VerifySignature also rejects the request if timestamp is more than
// MaxWebhookClockSkew away from the current time, in either direction, to
// guard against replay attacks.
//
// It returns (true, nil) when the signature is valid and within the
// allowed clock skew. Otherwise it returns (false, err), where err is one
// of the sentinel errors in this package (checkable with errors.Is)
// describing why verification failed.
func VerifySignature(rawBody []byte, timestamp, deliveryID, providedSignature, secret string) (bool, error) {
	if secret == "" {
		return false, ErrMissingSecret
	}

	if !strings.HasPrefix(providedSignature, signaturePrefix) {
		return false, ErrInvalidSignatureFormat
	}
	providedHex := strings.TrimPrefix(providedSignature, signaturePrefix)
	providedMAC, err := hex.DecodeString(providedHex)
	if err != nil {
		return false, fmt.Errorf("%w: %v", ErrInvalidSignatureFormat, err)
	}

	ts, err := strconv.ParseInt(timestamp, 10, 64)
	if err != nil {
		return false, fmt.Errorf("%w: %v", ErrInvalidTimestamp, err)
	}
	webhookTime := time.Unix(ts, 0)
	skew := time.Since(webhookTime)
	if skew < 0 {
		skew = -skew
	}
	if skew > MaxWebhookClockSkew {
		return false, ErrTimestampOutOfRange
	}

	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(timestamp))
	mac.Write([]byte("."))
	mac.Write([]byte(deliveryID))
	mac.Write([]byte("."))
	mac.Write(rawBody)
	expectedMAC := mac.Sum(nil)

	if subtle.ConstantTimeCompare(expectedMAC, providedMAC) != 1 {
		return false, ErrInvalidSignature
	}

	return true, nil
}

// VerifyLegacySecret implements CoinPay's deprecated static-secret webhook
// verification scheme: the raw value of the SECRET header is compared
// directly against the merchant's configured webhook secret, using a
// constant-time comparison to avoid leaking information through a timing
// side-channel.
//
// Deprecated: prefer VerifySignature (HMAC-SHA256) for new integrations.
// This is provided only for merchants still receiving webhooks signed
// under the legacy scheme.
func VerifyLegacySecret(providedSecret, expectedSecret string) bool {
	if expectedSecret == "" || providedSecret == "" {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(providedSecret), []byte(expectedSecret)) == 1
}

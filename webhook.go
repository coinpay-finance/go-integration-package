package coinpay

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strconv"
	"strings"
	"time"
)

const WebhookTolerance = 5 * time.Minute

var (
	ErrWeakWebhookSecret = errors.New("coinpay: webhook secret must be at least 32 bytes")
	ErrWebhookSignature  = errors.New("coinpay: invalid webhook signature")
	ErrWebhookExpired    = errors.New("coinpay: webhook timestamp outside tolerance")
)

// VerifyWebhook checks CoinPay-Signature against the exact raw request body.
// Callers must also deduplicate CoinPay-Delivery values before processing.
func VerifyWebhook(secret, body []byte, header string, now time.Time) error {
	if len(secret) < 32 {
		return ErrWeakWebhookSecret
	}
	var timestamp string
	var signatures []string
	for _, part := range strings.Split(header, ",") {
		key, value, ok := strings.Cut(strings.TrimSpace(part), "=")
		if !ok {
			return ErrWebhookSignature
		}
		switch key {
		case "t":
			timestamp = value
		case "v1":
			signatures = append(signatures, value)
		}
	}
	if timestamp == "" || len(signatures) == 0 {
		return ErrWebhookSignature
	}
	seconds, err := strconv.ParseInt(timestamp, 10, 64)
	if err != nil {
		return ErrWebhookSignature
	}
	age := now.Sub(time.Unix(seconds, 0))
	if age > WebhookTolerance || age < -WebhookTolerance {
		return ErrWebhookExpired
	}
	mac := hmac.New(sha256.New, secret)
	mac.Write([]byte(timestamp))
	mac.Write([]byte("."))
	mac.Write(body)
	want := []byte(hex.EncodeToString(mac.Sum(nil)))
	for _, signature := range signatures {
		if hmac.Equal(want, []byte(signature)) {
			return nil
		}
	}
	return ErrWebhookSignature
}

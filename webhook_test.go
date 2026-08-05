package coinpay

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strconv"
	"testing"
	"time"
)

func computeSignature(t *testing.T, secret, timestamp, deliveryID string, body []byte) string {
	t.Helper()
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(timestamp))
	mac.Write([]byte("."))
	mac.Write([]byte(deliveryID))
	mac.Write([]byte("."))
	mac.Write(body)
	return signaturePrefix + hex.EncodeToString(mac.Sum(nil))
}

func TestVerifySignature_Valid(t *testing.T) {
	secret := "whsec_test_secret"
	deliveryID := "6c1f7f0e-3d3b-4b5a-9b1a-6f2e4c9a1234"
	body := []byte(`{"status":"success","transaction_id":"tx_123","amount":10.5}`)
	timestamp := strconv.FormatInt(time.Now().Unix(), 10)
	sig := computeSignature(t, secret, timestamp, deliveryID, body)

	ok, err := VerifySignature(body, timestamp, deliveryID, sig, secret)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if !ok {
		t.Fatal("expected signature to be valid")
	}
}

func TestVerifySignature_TamperedBody(t *testing.T) {
	secret := "whsec_test_secret"
	deliveryID := "6c1f7f0e-3d3b-4b5a-9b1a-6f2e4c9a1234"
	body := []byte(`{"status":"success","transaction_id":"tx_123","amount":10.5}`)
	timestamp := strconv.FormatInt(time.Now().Unix(), 10)
	sig := computeSignature(t, secret, timestamp, deliveryID, body)

	tampered := []byte(`{"status":"success","transaction_id":"tx_123","amount":999999}`)

	ok, err := VerifySignature(tampered, timestamp, deliveryID, sig, secret)
	if ok {
		t.Fatal("expected tampered body to fail verification")
	}
	if !errors.Is(err, ErrInvalidSignature) {
		t.Fatalf("expected ErrInvalidSignature, got %v", err)
	}
}

func TestVerifySignature_WrongSecret(t *testing.T) {
	deliveryID := "6c1f7f0e-3d3b-4b5a-9b1a-6f2e4c9a1234"
	body := []byte(`{"status":"success","transaction_id":"tx_123","amount":10.5}`)
	timestamp := strconv.FormatInt(time.Now().Unix(), 10)
	sig := computeSignature(t, "correct_secret", timestamp, deliveryID, body)

	ok, err := VerifySignature(body, timestamp, deliveryID, sig, "wrong_secret")
	if ok {
		t.Fatal("expected wrong secret to fail verification")
	}
	if !errors.Is(err, ErrInvalidSignature) {
		t.Fatalf("expected ErrInvalidSignature, got %v", err)
	}
}

func TestVerifySignature_ExpiredTimestamp(t *testing.T) {
	secret := "whsec_test_secret"
	deliveryID := "6c1f7f0e-3d3b-4b5a-9b1a-6f2e4c9a1234"
	body := []byte(`{"status":"success","transaction_id":"tx_123","amount":10.5}`)
	// 10 minutes in the past, beyond the 300s tolerance.
	timestamp := strconv.FormatInt(time.Now().Add(-10*time.Minute).Unix(), 10)
	sig := computeSignature(t, secret, timestamp, deliveryID, body)

	ok, err := VerifySignature(body, timestamp, deliveryID, sig, secret)
	if ok {
		t.Fatal("expected expired timestamp to fail verification")
	}
	if !errors.Is(err, ErrTimestampOutOfRange) {
		t.Fatalf("expected ErrTimestampOutOfRange, got %v", err)
	}
}

func TestVerifySignature_FutureTimestampBeyondTolerance(t *testing.T) {
	secret := "whsec_test_secret"
	deliveryID := "6c1f7f0e-3d3b-4b5a-9b1a-6f2e4c9a1234"
	body := []byte(`{"status":"success","transaction_id":"tx_123","amount":10.5}`)
	// 10 minutes in the future, beyond the 300s tolerance.
	timestamp := strconv.FormatInt(time.Now().Add(10*time.Minute).Unix(), 10)
	sig := computeSignature(t, secret, timestamp, deliveryID, body)

	ok, err := VerifySignature(body, timestamp, deliveryID, sig, secret)
	if ok {
		t.Fatal("expected future timestamp beyond tolerance to fail verification")
	}
	if !errors.Is(err, ErrTimestampOutOfRange) {
		t.Fatalf("expected ErrTimestampOutOfRange, got %v", err)
	}
}

func TestVerifySignature_WithinToleranceBoundary(t *testing.T) {
	secret := "whsec_test_secret"
	deliveryID := "6c1f7f0e-3d3b-4b5a-9b1a-6f2e4c9a1234"
	body := []byte(`{"status":"success","transaction_id":"tx_123","amount":10.5}`)
	// 4 minutes old — inside the 300s tolerance.
	timestamp := strconv.FormatInt(time.Now().Add(-4*time.Minute).Unix(), 10)
	sig := computeSignature(t, secret, timestamp, deliveryID, body)

	ok, err := VerifySignature(body, timestamp, deliveryID, sig, secret)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if !ok {
		t.Fatal("expected signature within tolerance to be valid")
	}
}

func TestVerifySignature_EmptySecret(t *testing.T) {
	body := []byte(`{}`)
	timestamp := strconv.FormatInt(time.Now().Unix(), 10)

	ok, err := VerifySignature(body, timestamp, "delivery-id", "v1=deadbeef", "")
	if ok {
		t.Fatal("expected empty secret to fail verification")
	}
	if !errors.Is(err, ErrMissingSecret) {
		t.Fatalf("expected ErrMissingSecret, got %v", err)
	}
}

func TestVerifySignature_MalformedSignatureFormat(t *testing.T) {
	body := []byte(`{}`)
	timestamp := strconv.FormatInt(time.Now().Unix(), 10)

	ok, err := VerifySignature(body, timestamp, "delivery-id", "not-a-valid-signature", "secret")
	if ok {
		t.Fatal("expected malformed signature to fail verification")
	}
	if !errors.Is(err, ErrInvalidSignatureFormat) {
		t.Fatalf("expected ErrInvalidSignatureFormat, got %v", err)
	}
}

func TestVerifySignature_InvalidTimestampFormat(t *testing.T) {
	secret := "whsec_test_secret"
	body := []byte(`{}`)
	sig := computeSignature(t, secret, "not-a-number", "delivery-id", body)

	ok, err := VerifySignature(body, "not-a-number", "delivery-id", sig, secret)
	if ok {
		t.Fatal("expected invalid timestamp to fail verification")
	}
	if !errors.Is(err, ErrInvalidTimestamp) {
		t.Fatalf("expected ErrInvalidTimestamp, got %v", err)
	}
}

func TestVerifyLegacySecret(t *testing.T) {
	tests := []struct {
		name     string
		provided string
		expected string
		want     bool
	}{
		{"matching secrets", "shared-secret", "shared-secret", true},
		{"mismatched secrets", "wrong-secret", "shared-secret", false},
		{"empty provided", "", "shared-secret", false},
		{"empty expected", "shared-secret", "", false},
		{"both empty", "", "", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := VerifyLegacySecret(tt.provided, tt.expected)
			if got != tt.want {
				t.Errorf("VerifyLegacySecret(%q, %q) = %v, want %v", tt.provided, tt.expected, got, tt.want)
			}
		})
	}
}

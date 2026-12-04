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

func TestVerifyWebhook(t *testing.T) {
	now := time.Unix(1_800_000_000, 0)
	secret := []byte("0123456789abcdef0123456789abcdef")
	body := []byte(`{"invoice_id":"inv_12345678901234567890"}`)
	ts := strconv.FormatInt(now.Unix(), 10)
	mac := hmac.New(sha256.New, secret)
	mac.Write([]byte(ts + "."))
	mac.Write(body)
	header := "t=" + ts + ",v1=" + hex.EncodeToString(mac.Sum(nil))
	if err := VerifyWebhook(secret, body, header, now); err != nil {
		t.Fatal(err)
	}
	if err := VerifyWebhook(secret, []byte("changed"), header, now); !errors.Is(err, ErrWebhookSignature) {
		t.Fatalf("changed body: %v", err)
	}
	if err := VerifyWebhook(secret, body, header, now.Add(6*time.Minute)); !errors.Is(err, ErrWebhookExpired) {
		t.Fatalf("expired timestamp: %v", err)
	}
}

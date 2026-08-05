package coinpay

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCreatePayment_Success(t *testing.T) {
	var gotMethod, gotPath, gotAuth, gotContentType, gotAccept string
	var gotBody CreatePaymentRequest

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		gotAuth = r.Header.Get("Authorization")
		gotContentType = r.Header.Get("Content-Type")
		gotAccept = r.Header.Get("Accept")

		if err := json.NewDecoder(r.Body).Decode(&gotBody); err != nil {
			t.Errorf("failed to decode request body: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"pending","url":"https://pay.coinpay.finance/checkout/abc123","transaction_id":"tx_abc123"}`))
	}))
	defer server.Close()

	client := NewClient("test-api-key", WithBaseURL(server.URL))

	req := CreatePaymentRequest{
		Amount:      42.5,
		RedirectURL: "https://merchant.example.com/return",
		ClientRefID: "order-1001",
		Name:        "Jane Doe",
	}

	resp, err := client.CreatePayment(context.Background(), req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if gotMethod != http.MethodPost {
		t.Errorf("method = %q, want %q", gotMethod, http.MethodPost)
	}
	if gotPath != "/payment" {
		t.Errorf("path = %q, want %q", gotPath, "/payment")
	}
	if gotAuth != "test-api-key" {
		t.Errorf("Authorization header = %q, want raw api key %q (no Bearer prefix)", gotAuth, "test-api-key")
	}
	if gotContentType != "application/json" {
		t.Errorf("Content-Type header = %q, want application/json", gotContentType)
	}
	if gotAccept != "application/json" {
		t.Errorf("Accept header = %q, want application/json", gotAccept)
	}
	if gotBody.Amount != 42.5 || gotBody.RedirectURL != req.RedirectURL || gotBody.ClientRefID != req.ClientRefID || gotBody.Name != "Jane Doe" {
		t.Errorf("request body decoded unexpectedly: %+v", gotBody)
	}

	if resp.URL != "https://pay.coinpay.finance/checkout/abc123" {
		t.Errorf("URL = %q, unexpected", resp.URL)
	}
	if resp.TransactionID != "tx_abc123" {
		t.Errorf("TransactionID = %q, unexpected", resp.TransactionID)
	}
	if resp.Status != "pending" {
		t.Errorf("Status = %q, unexpected", resp.Status)
	}
}

func TestCreatePayment_APIErrorStatus(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"message":"redirect_url is required"}`))
	}))
	defer server.Close()

	client := NewClient("test-api-key", WithBaseURL(server.URL))

	_, err := client.CreatePayment(context.Background(), CreatePaymentRequest{Amount: 10})
	if err == nil {
		t.Fatal("expected an error, got nil")
	}

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %T: %v", err, err)
	}
	if apiErr.StatusCode != http.StatusBadRequest {
		t.Errorf("StatusCode = %d, want %d", apiErr.StatusCode, http.StatusBadRequest)
	}
	if apiErr.Message != "redirect_url is required" {
		t.Errorf("Message = %q, unexpected", apiErr.Message)
	}
}

func TestCreatePayment_MissingExpectedFieldsOn200(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		// 200 status, but no "url" or "transaction_id" — should still be
		// treated as a failure.
		_, _ = w.Write([]byte(`{"status":"error","message":"something went wrong upstream"}`))
	}))
	defer server.Close()

	client := NewClient("test-api-key", WithBaseURL(server.URL))

	_, err := client.CreatePayment(context.Background(), CreatePaymentRequest{Amount: 10})
	if err == nil {
		t.Fatal("expected an error, got nil")
	}

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %T: %v", err, err)
	}
	if apiErr.StatusCode != http.StatusOK {
		t.Errorf("StatusCode = %d, want %d", apiErr.StatusCode, http.StatusOK)
	}
	if apiErr.Message != "something went wrong upstream" {
		t.Errorf("Message = %q, unexpected", apiErr.Message)
	}
}

func TestGetPaymentStatus_Success(t *testing.T) {
	var gotMethod, gotPath, gotQuery string

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		gotQuery = r.URL.Query().Get("transaction_id")

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"success","amount":42.5,"transaction_id":"tx_abc123","reason":"","transaction_hash":"0xdeadbeef","network":"ethereum"}`))
	}))
	defer server.Close()

	client := NewClient("test-api-key", WithBaseURL(server.URL))

	status, err := client.GetPaymentStatus(context.Background(), "tx_abc123")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if gotMethod != http.MethodGet {
		t.Errorf("method = %q, want %q", gotMethod, http.MethodGet)
	}
	// GetPaymentStatus intentionally hits the bare base URL (no "/payment"
	// or other path segment) — this test locks in that documented, if
	// unusual, contract.
	if gotPath != "" && gotPath != "/" {
		t.Errorf("path = %q, want empty/root (status check hits the bare base URL)", gotPath)
	}
	if gotQuery != "tx_abc123" {
		t.Errorf("transaction_id query param = %q, want %q", gotQuery, "tx_abc123")
	}

	if status.Status != "success" {
		t.Errorf("Status = %q, unexpected", status.Status)
	}
	if status.Amount != 42.5 {
		t.Errorf("Amount = %v, unexpected", status.Amount)
	}
	if status.TransactionID != "tx_abc123" {
		t.Errorf("TransactionID = %q, unexpected", status.TransactionID)
	}
	if status.TransactionHash != "0xdeadbeef" {
		t.Errorf("TransactionHash = %q, unexpected", status.TransactionHash)
	}
	if status.Network != "ethereum" {
		t.Errorf("Network = %q, unexpected", status.Network)
	}
}

func TestGetPaymentStatus_APIErrorStatus(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"message":"transaction not found"}`))
	}))
	defer server.Close()

	client := NewClient("test-api-key", WithBaseURL(server.URL))

	_, err := client.GetPaymentStatus(context.Background(), "does-not-exist")
	if err == nil {
		t.Fatal("expected an error, got nil")
	}

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %T: %v", err, err)
	}
	if apiErr.StatusCode != http.StatusNotFound {
		t.Errorf("StatusCode = %d, want %d", apiErr.StatusCode, http.StatusNotFound)
	}
	if apiErr.Message != "transaction not found" {
		t.Errorf("Message = %q, unexpected", apiErr.Message)
	}
}

func TestAPIError_ErrorString(t *testing.T) {
	withMessage := &APIError{StatusCode: 400, Message: "bad request"}
	if got := withMessage.Error(); got == "" {
		t.Error("expected non-empty error string")
	}

	withoutMessage := &APIError{StatusCode: 500}
	if got := withoutMessage.Error(); got == "" {
		t.Error("expected non-empty error string even without a message")
	}
}

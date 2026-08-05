package coinpay

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
)

// CreatePaymentRequest is the request body for Client.CreatePayment.
type CreatePaymentRequest struct {
	// Amount is the payment amount. Required.
	Amount float64 `json:"amount"`
	// RedirectURL is where CoinPay sends the payer back to after the
	// payment flow completes. Required.
	RedirectURL string `json:"redirect_url"`
	// ClientRefID is the merchant's own reference ID for this payment.
	// Required.
	ClientRefID string `json:"client_ref_id"`

	// PayerIdentity, Name, Description, and NationalCode are optional.
	PayerIdentity string `json:"payer_identity,omitempty"`
	Name          string `json:"name,omitempty"`
	Description   string `json:"description,omitempty"`
	NationalCode  string `json:"national_code,omitempty"`
}

// PaymentResponse is returned by Client.CreatePayment on success.
type PaymentResponse struct {
	Status        string `json:"status"`
	URL           string `json:"url"`
	TransactionID string `json:"transaction_id"`
}

// PaymentStatus is returned by Client.GetPaymentStatus.
type PaymentStatus struct {
	Status          string  `json:"status"`
	Amount          float64 `json:"amount"`
	TransactionID   string  `json:"transaction_id"`
	Reason          string  `json:"reason"`
	TransactionHash string  `json:"transaction_hash"`
	Network         string  `json:"network"`
}

// CreatePayment creates a new CoinPay payment and returns the checkout URL
// and transaction ID the payer should be redirected to / tracked with.
//
// On any failure — a non-200 HTTP status, or a 200 response missing the
// fields this SDK expects (url, transaction_id) — CreatePayment returns an
// *APIError, which callers can recover with errors.As to inspect the HTTP
// status code and the API's message field, if present.
func (c *Client) CreatePayment(ctx context.Context, reqBody CreatePaymentRequest) (*PaymentResponse, error) {
	encoded, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("coinpay: encode create payment request: %w", err)
	}

	httpReq, err := c.newRequest(ctx, http.MethodPost, c.baseURL+"/payment", bytes.NewReader(encoded))
	if err != nil {
		return nil, fmt.Errorf("coinpay: build create payment request: %w", err)
	}

	respBody, statusCode, err := c.do(httpReq)
	if err != nil {
		return nil, err
	}

	if statusCode != http.StatusOK {
		return nil, newAPIError(statusCode, respBody)
	}

	var out PaymentResponse
	if err := json.Unmarshal(respBody, &out); err != nil {
		return nil, newAPIError(statusCode, respBody)
	}

	if out.URL == "" || out.TransactionID == "" {
		// A 200 response that doesn't carry the fields we need is still a
		// failure as far as the caller is concerned.
		return nil, newAPIError(statusCode, respBody)
	}

	return &out, nil
}

// GetPaymentStatus checks the status of a previously created payment by
// its transaction ID.
//
// NOTE (unusual endpoint shape, worth confirming with the CoinPay team):
// this calls the bare API base URL with no additional path segment — e.g.
// GET https://platform.coinpay.finance/api/v1/coin-pay?transaction_id=...
// — rather than something like GET {baseURL}/payment/{id}/status. That is
// not a guess: it mirrors what CoinPay's other official SDKs
// (php-integration, laravel-integration) do today. It is unusual for a
// REST API (same endpoint as payment creation, minus the "/payment"
// segment) and there is no independent way from this package alone to
// verify a "more correct" shape, so it is implemented exactly as observed
// rather than changed to something that merely looks more idiomatic.
// Please confirm this against CoinPay's actual API docs/team.
func (c *Client) GetPaymentStatus(ctx context.Context, transactionID string) (*PaymentStatus, error) {
	reqURL, err := url.Parse(c.baseURL)
	if err != nil {
		return nil, fmt.Errorf("coinpay: parse base url: %w", err)
	}
	q := reqURL.Query()
	q.Set("transaction_id", transactionID)
	reqURL.RawQuery = q.Encode()

	httpReq, err := c.newRequest(ctx, http.MethodGet, reqURL.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("coinpay: build payment status request: %w", err)
	}

	respBody, statusCode, err := c.do(httpReq)
	if err != nil {
		return nil, err
	}

	if statusCode != http.StatusOK {
		return nil, newAPIError(statusCode, respBody)
	}

	var out PaymentStatus
	if err := json.Unmarshal(respBody, &out); err != nil {
		return nil, newAPIError(statusCode, respBody)
	}

	if out.TransactionID == "" && out.Status == "" {
		return nil, newAPIError(statusCode, respBody)
	}

	return &out, nil
}

// do executes an HTTP request and returns the response body bytes and
// status code. Network-level failures (e.g. the server being unreachable)
// are returned as plain wrapped errors rather than *APIError, since
// *APIError specifically represents a response the API actually sent.
func (c *Client) do(req *http.Request) ([]byte, int, error) {
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, 0, fmt.Errorf("coinpay: request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, resp.StatusCode, fmt.Errorf("coinpay: read response body: %w", err)
	}

	return body, resp.StatusCode, nil
}

// newAPIError builds an *APIError from a response's status code and raw
// body, populating Message from the body's "message" field when present.
func newAPIError(statusCode int, body []byte) *APIError {
	apiErr := &APIError{StatusCode: statusCode, Body: body}

	var parsed struct {
		Message string `json:"message"`
	}
	if err := json.Unmarshal(body, &parsed); err == nil {
		apiErr.Message = parsed.Message
	}

	return apiErr
}

// Package sdk is a small server-side client for the CoinPay merchant API.
// Amounts are decimal strings so callers never need floating-point money.
package coinpay

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type Client struct {
	base *url.URL
	key  string
	http *http.Client
}

type Problem struct {
	Status int    `json:"status"`
	Title  string `json:"title"`
	Detail string `json:"detail"`
}

func (p *Problem) Error() string { return fmt.Sprintf("coinpay: %d %s", p.Status, p.Title) }

type CreateInvoiceRequest struct {
	Asset         string `json:"asset,omitempty"`
	Amount        string `json:"amount,omitempty"`
	PriceCurrency string `json:"price_currency,omitempty"`
	PriceAmount   string `json:"price_amount,omitempty"`
	StoreID       string `json:"store_id,omitempty"`
	OrderID       string `json:"order_id"`
	Description   string `json:"description,omitempty"`
	SuccessURL    string `json:"success_url,omitempty"`
	CancelURL     string `json:"cancel_url,omitempty"`
	WebhookURL    string `json:"webhook_url,omitempty"`
	Payer         *Payer `json:"payer,omitempty"`
}

type Payer struct {
	Name         string `json:"name,omitempty"`
	Email        string `json:"email,omitempty"`
	Ref          string `json:"ref,omitempty"`
	NationalCode string `json:"national_code,omitempty"`
}

type Price struct {
	Currency string `json:"currency"`
	Amount   string `json:"amount"`
}

type Invoice struct {
	Price          *Price `json:"price,omitempty"`
	Payer          *Payer `json:"payer,omitempty"`
	ID             string `json:"id"`
	Status         string `json:"status"`
	Asset          string `json:"asset"`
	Amount         string `json:"amount"`
	AmountReceived string `json:"amount_received"`
	Address        string `json:"address"`
	Memo           string `json:"memo,omitempty"`
	OrderID        string `json:"order_id"`
	CheckoutURL    string `json:"checkout_url"`
	ExpiresAt      string `json:"expires_at"`
	CreatedAt      string `json:"created_at"`
}

type Asset struct {
	Code          string `json:"code"`
	Symbol        string `json:"symbol"`
	Name          string `json:"name"`
	Network       string `json:"network"`
	Decimals      int    `json:"decimals"`
	Confirmations int    `json:"confirmations"`
}

func New(baseURL, apiKey string) (*Client, error) {
	u, err := url.Parse(baseURL)
	if err != nil || u.Host == "" || (u.Scheme != "https" && u.Scheme != "http") || u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return nil, errors.New("coinpay: invalid API base URL")
	}
	if u.Scheme != "https" && u.Hostname() != "localhost" && u.Hostname() != "127.0.0.1" {
		return nil, errors.New("coinpay: HTTPS required outside localhost")
	}
	if strings.TrimSpace(apiKey) == "" {
		return nil, errors.New("coinpay: API key required")
	}
	u.Path = strings.TrimRight(u.Path, "/")
	return &Client{base: u, key: apiKey, http: &http.Client{Timeout: 10 * time.Second}}, nil
}

func (c *Client) request(ctx context.Context, method, path, idempotencyKey string, body any, out any) error {
	var reader io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return err
		}
		reader = bytes.NewReader(b)
	}
	u := *c.base
	u.Path += path
	req, err := http.NewRequestWithContext(ctx, method, u.String(), reader)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.key)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if idempotencyKey != "" {
		req.Header.Set("Idempotency-Key", idempotencyKey)
	}
	res, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	limited := io.LimitReader(res.Body, 2<<20)
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		p := &Problem{Status: res.StatusCode, Title: http.StatusText(res.StatusCode)}
		_ = json.NewDecoder(limited).Decode(p)
		p.Status = res.StatusCode
		return p
	}
	return json.NewDecoder(limited).Decode(out)
}

func (c *Client) CreateInvoice(ctx context.Context, input CreateInvoiceRequest, idempotencyKey string) (Invoice, error) {
	if input.OrderID == "" || len(idempotencyKey) < 8 || len(idempotencyKey) > 128 {
		return Invoice{}, errors.New("coinpay: order ID and 8-128 character idempotency key required")
	}
	var invoice Invoice
	err := c.request(ctx, http.MethodPost, "/v1/invoices", idempotencyKey, input, &invoice)
	return invoice, err
}

func (c *Client) GetInvoice(ctx context.Context, id string) (Invoice, error) {
	if !validInvoiceID(id) {
		return Invoice{}, errors.New("coinpay: invalid invoice ID")
	}
	var invoice Invoice
	err := c.request(ctx, http.MethodGet, "/v1/invoices/"+id, "", nil, &invoice)
	return invoice, err
}

func (c *Client) ListAssets(ctx context.Context) ([]Asset, error) {
	var result struct {
		Data []Asset `json:"data"`
	}
	err := c.request(ctx, http.MethodGet, "/v1/assets", "", nil, &result)
	return result.Data, err
}

func validInvoiceID(id string) bool {
	if !strings.HasPrefix(id, "inv_") || len(id) < 24 || len(id) > 44 {
		return false
	}
	for _, r := range id[4:] {
		if !('a' <= r && r <= 'z' || 'A' <= r && r <= 'Z' || '0' <= r && r <= '9') {
			return false
		}
	}
	return true
}

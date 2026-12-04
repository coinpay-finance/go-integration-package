package coinpay

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCreateInvoiceContract(t *testing.T) {
	const id = "inv_12345678901234567890"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/invoices" || r.Method != http.MethodPost || r.Header.Get("Authorization") != "Bearer cp_test_example" || r.Header.Get("Idempotency-Key") != "order-12345678" {
			t.Errorf("wrong request method, path or headers")
		}
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Error(err)
		}
		if body["amount"] != "0.00000001" || body["asset"] != "BTC" {
			t.Errorf("amount changed: %v", body)
		}
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"id":"` + id + `","status":"pending","asset":"BTC","amount":"0.00000001"}`))
	}))
	defer server.Close()
	client, err := New(server.URL, "cp_test_example")
	if err != nil {
		t.Fatal(err)
	}
	got, err := client.CreateInvoice(context.Background(), CreateInvoiceRequest{Asset: "BTC", Amount: "0.00000001", OrderID: "order-1"}, "order-12345678")
	if err != nil || got.Amount != "0.00000001" || got.ID != id {
		t.Fatalf("got %+v, %v", got, err)
	}
}

func TestGetInvoiceAndProblem(t *testing.T) {
	const id = "inv_12345678901234567890"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/invoices/"+id {
			t.Errorf("path = %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/problem+json")
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"status":404,"title":"Not Found","detail":"invoice not found"}`))
	}))
	defer server.Close()
	client, err := New(server.URL, "cp_test_example")
	if err != nil {
		t.Fatal(err)
	}
	_, err = client.GetInvoice(context.Background(), id)
	p, ok := err.(*Problem)
	if !ok || p.Status != 404 {
		t.Fatalf("problem = %v", err)
	}
	if _, err := client.GetInvoice(context.Background(), "../bad"); err == nil {
		t.Fatal("invalid ID accepted")
	}
}

func TestFiatInvoiceAndAssets(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/v1/invoices":
			var body map[string]any
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Error(err)
			}
			if body["price_currency"] != "USD" || body["price_amount"] != "12.50" {
				t.Errorf("fiat price changed: %v", body)
			}
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`{"id":"inv_12345678901234567890","status":"awaiting_selection","price":{"currency":"USD","amount":"12.50"}}`))
		case "/v1/assets":
			_, _ = w.Write([]byte(`{"data":[{"code":"BTC","network":"Bitcoin","decimals":8}],"fiat":[]}`))
		default:
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
	}))
	defer server.Close()
	client, err := New(server.URL, "cp_test_example")
	if err != nil {
		t.Fatal(err)
	}
	invoice, err := client.CreateInvoice(context.Background(), CreateInvoiceRequest{PriceCurrency: "USD", PriceAmount: "12.50", OrderID: "order-1"}, "order-12345678")
	if err != nil || invoice.Price == nil || invoice.Price.Amount != "12.50" {
		t.Fatalf("fiat invoice: %+v, %v", invoice, err)
	}
	assets, err := client.ListAssets(context.Background())
	if err != nil || len(assets) != 1 || assets[0].Code != "BTC" {
		t.Fatalf("assets: %+v, %v", assets, err)
	}
}

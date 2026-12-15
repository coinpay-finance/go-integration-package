# CoinPay Go SDK

Server-side Go client for the current [CoinPay merchant API](https://coinpay.finance). It has no third-party dependencies and uses decimal strings for money.

## Install

```sh
go get github.com/coinpay-finance/go-integration-package@latest
```

Requires Go 1.21 or later. Invoice creation and status use `/v1/invoices`.

## Create and read an invoice

```go
package main

import (
    "context"
    "log"
    "os"

    coinpay "github.com/coinpay-finance/go-integration-package"
)

func main() {
    client, err := coinpay.New(os.Getenv("COINPAY_API_BASE_URL"), os.Getenv("COINPAY_API_KEY"))
    if err != nil { log.Fatal(err) }
    invoice, err := client.CreateInvoice(context.Background(), coinpay.CreateInvoiceRequest{
        Asset: "BTC", Amount: "0.00000001", OrderID: "order-123",
        Payer: &coinpay.Payer{Ref: "customer-123", Email: "buyer@example.com"},
    }, "order-123-idempotency")
    if err != nil { log.Fatal(err) }
    current, err := client.GetInvoice(context.Background(), invoice.ID)
    if err != nil { log.Fatal(err) }
    log.Printf("invoice %s: %s", current.ID, current.Status)
}
```

`COINPAY_API_BASE_URL` is the API origin, such as `https://api.coinpay.finance`. The client sends the store API key as `Authorization: Bearer <key>`. Keep it on your server. Use a distinct, stable idempotency key for each order. Fiat-priced invoices use `PriceCurrency` and `PriceAmount` as decimal strings; optionally set `Asset`, or let the payer choose a coin.

Set `Payer.Ref` to your stable customer ID, or provide `Payer.Email` for a guest. Without either field, the invoice cannot be grouped in CoinPay's customer list. Do not use the order ID as a customer ID.

`ListAssets` returns enabled coins and networks. `GetInvoice` reads current status. API errors implement `*coinpay.Problem` with the HTTP status, title, and detail from the RFC 9457 response.

## Verify webhooks

Pass the raw request body and the `CoinPay-Signature` header to `VerifyWebhook(secret, body, header, time.Now())`. It validates the `t=<unix>,v1=<hex>` HMAC-SHA256 signature and rejects timestamps outside five minutes. Deduplicate deliveries with the `CoinPay-Delivery` header in durable storage before applying a payment event. Never use a browser redirect to mark an order paid.

## Contract and tests

The API source of truth is `contracts/openapi.yaml` in the CoinPay backend. Run `go test ./...` and `go vet ./...` in this repository. Contract tests use a local HTTP server; live payment behavior requires a configured test store and API.

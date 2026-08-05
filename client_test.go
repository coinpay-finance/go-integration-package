package coinpay

import (
	"net/http"
	"testing"
	"time"
)

func TestNewClient_Defaults(t *testing.T) {
	c := NewClient("api-key")

	if c.apiKey != "api-key" {
		t.Errorf("apiKey = %q, want %q", c.apiKey, "api-key")
	}
	if c.baseURL != DefaultBaseURL {
		t.Errorf("baseURL = %q, want %q", c.baseURL, DefaultBaseURL)
	}
	if c.httpClient == nil {
		t.Fatal("expected a default http.Client to be set")
	}
	if c.httpClient.Timeout != defaultTimeout {
		t.Errorf("timeout = %v, want %v", c.httpClient.Timeout, defaultTimeout)
	}
}

func TestNewClient_WithBaseURLTrimsTrailingSlash(t *testing.T) {
	c := NewClient("api-key", WithBaseURL("https://staging.coinpay.finance/api/v1/coin-pay/"))

	want := "https://staging.coinpay.finance/api/v1/coin-pay"
	if c.baseURL != want {
		t.Errorf("baseURL = %q, want %q", c.baseURL, want)
	}
}

func TestNewClient_WithTimeout(t *testing.T) {
	c := NewClient("api-key", WithTimeout(5*time.Second))

	if c.httpClient.Timeout != 5*time.Second {
		t.Errorf("timeout = %v, want %v", c.httpClient.Timeout, 5*time.Second)
	}
}

func TestNewClient_WithHTTPClientTakesPrecedenceOverTimeout(t *testing.T) {
	custom := &http.Client{Timeout: 99 * time.Second}
	c := NewClient("api-key", WithTimeout(5*time.Second), WithHTTPClient(custom))

	if c.httpClient != custom {
		t.Fatal("expected the custom http.Client to be used")
	}
	if c.httpClient.Timeout != 99*time.Second {
		t.Errorf("timeout = %v, want the custom client's own timeout of %v", c.httpClient.Timeout, 99*time.Second)
	}
}

func TestNewClient_EmptyBaseURLOptionIsIgnored(t *testing.T) {
	c := NewClient("api-key", WithBaseURL(""))

	if c.baseURL != DefaultBaseURL {
		t.Errorf("baseURL = %q, want default %q when WithBaseURL(\"\") is passed", c.baseURL, DefaultBaseURL)
	}
}

package coinpay

import "fmt"

// APIError represents a failure response from the CoinPay API: either a
// non-200 HTTP status, or a 200 response that is missing fields the SDK
// expects to be present on success.
//
// Callers can use errors.As to recover the status code and API-provided
// message programmatically, e.g.:
//
//	var apiErr *coinpay.APIError
//	if errors.As(err, &apiErr) {
//		log.Printf("coinpay request failed: status=%d message=%q", apiErr.StatusCode, apiErr.Message)
//	}
type APIError struct {
	// StatusCode is the HTTP status code returned by the API.
	StatusCode int
	// Message is the API's "message" field, when present in the response
	// body. It may be empty if the API did not return a parseable message
	// (e.g. an upstream proxy error, or a 200 response with an unexpected
	// shape).
	Message string
	// Body holds the raw response body, in case the caller needs to
	// inspect fields beyond Message.
	Body []byte
}

func (e *APIError) Error() string {
	if e.Message != "" {
		return fmt.Sprintf("coinpay: api error (status %d): %s", e.StatusCode, e.Message)
	}
	return fmt.Sprintf("coinpay: api error (status %d)", e.StatusCode)
}

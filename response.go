package paybeta

import (
	"encoding/json"
	"fmt"
	"net/http"
)

// Status is Paybeta's application-level result, independent of the HTTP status.
type Status string

const (
	StatusSuccessful Status = "successful"
	StatusFailed     Status = "failed"
	StatusPending    Status = "pending"
	StatusUnknown    Status = "unknown"
)

// APIResponse is the JSON envelope returned by Paybeta.
// A nil error does not imply a completed payment: inspect Status.
type APIResponse[T any] struct {
	Status  Status `json:"status"`
	Code    string `json:"code,omitempty"`
	Message string `json:"message"`
	Data    T      `json:"data"`
}

// Response retains HTTP metadata and the raw body, including error responses.
// HTTPResponse.Body has already been read and closed; use Body instead.
type Response struct {
	HTTPResponse *http.Response
	Body         []byte
}

func (response *Response) apiError() error {
	var envelope struct {
		Status  Status          `json:"status"`
		Code    string          `json:"code"`
		Message string          `json:"message"`
		Data    json.RawMessage `json:"data"`
	}
	_ = json.Unmarshal(response.Body, &envelope)
	code := response.HTTPResponse.StatusCode
	if code >= 200 && code < 300 && envelope.Status != StatusFailed {
		return nil
	}
	message := envelope.Message
	if message == "" && envelope.Status == StatusFailed {
		message = "request failed"
	}
	if message == "" {
		message = http.StatusText(code)
	}
	return &APIError{HTTPStatusCode: code, Status: envelope.Status, Code: envelope.Code, Message: message, Data: envelope.Data}
}

// APIError represents a non-2xx response or a response with status "failed".
// Use errors.As to inspect it. Data preserves provider-specific error details.
// Network, timeout, and JSON decoding errors are returned separately.
type APIError struct {
	HTTPStatusCode int
	Status         Status
	Code           string
	Message        string
	Data           json.RawMessage
}

func (err *APIError) Error() string {
	return fmt.Sprintf("paybeta: HTTP %d: %s", err.HTTPStatusCode, err.Message)
}

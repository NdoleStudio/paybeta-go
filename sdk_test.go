package paybeta

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"
)

func testClient(t *testing.T, method, path, body, response string) *Client {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != method || r.URL.RequestURI() != path {
			t.Errorf("request = %s %s, want %s %s", r.Method, r.URL.RequestURI(), method, path)
		}
		if r.Header.Get("P-API-KEY") != "test-api-key" {
			t.Error("API key header not set")
		}
		if r.Header.Get("Accept") != "application/json" || r.Header.Get("Content-Type") != "application/json" {
			t.Error("JSON headers not set")
		}
		actual, err := io.ReadAll(r.Body)
		if err != nil {
			t.Error(err)
		}
		if body == "" {
			if len(actual) != 0 {
				t.Errorf("unexpected request body: %s", actual)
			}
		} else {
			var got, want any
			if err := json.Unmarshal(actual, &got); err != nil {
				t.Errorf("decode request: %v", err)
			}
			if err := json.Unmarshal([]byte(body), &want); err != nil {
				t.Error(err)
			}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("body = %s, want %s", actual, body)
			}
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, response)
	}))
	t.Cleanup(server.Close)
	return New(WithAPIKey("test-api-key"), WithBaseURL(server.URL+"///"), WithHTTPClient(server.Client()))
}

func TestCableProviders(t *testing.T) {
	t.Parallel()
	body := `{"status":"successful","message":"Request processed successfully.","data":[{"name":"DStv","category":"cable","slug":"dstv","status":true,"logo":"https://example.com/dstv.jpg"}]}`
	client := testClient(t, "GET", "/v2/cable/providers", "", body)
	result, response, err := client.Cable.Providers(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	want := CableProvider{Name: "DStv", Category: "cable", Slug: "dstv", Status: true, Logo: "https://example.com/dstv.jpg"}
	if result.Status != StatusSuccessful || result.Message != "Request processed successfully." || !reflect.DeepEqual(result.Data, []CableProvider{want}) {
		t.Fatalf("unexpected providers: %+v", result)
	}
	if response.HTTPResponse.StatusCode != 200 || string(response.Body) != body {
		t.Fatalf("raw response not preserved: %+v", response)
	}
}

func TestCableBouquets(t *testing.T) {
	t.Parallel()
	client := testClient(t, "POST", "/v2/cable/bouquet", `{"service":"gotv"}`,
		`{"status":"successful","message":"Request processed successfully.","data":{"packages":[{"code":"GOHAN","description":"GOtv Smallie - monthly","price":"1900"}]}}`)
	result, _, err := client.Cable.Bouquets(context.Background(), "gotv")
	if err != nil {
		t.Fatal(err)
	}
	want := []CableBouquet{{Code: "GOHAN", Description: "GOtv Smallie - monthly", Price: "1900"}}
	if !reflect.DeepEqual(result.Data.Packages, want) {
		t.Fatalf("bouquets = %+v, want %+v", result.Data.Packages, want)
	}
}

func TestCableValidate(t *testing.T) {
	t.Parallel()
	client := testClient(t, "POST", "/v2/cable/validate", `{"service":"gotv","smartCardNumber":"0012345678"}`,
		`{"status":"successful","message":"Request processed successfully.","data":{"customerName":"JOHN DOE","smartCardNumber":"0012345678","service":"GOTV"}}`)
	result, _, err := client.Cable.Validate(context.Background(), CableValidateRequest{Service: "gotv", SmartCardNumber: "0012345678"})
	if err != nil {
		t.Fatal(err)
	}
	if result.Data.CustomerName != "JOHN DOE" || result.Data.SmartCardNumber != "0012345678" || result.Data.Service != "GOTV" {
		t.Fatalf("unexpected account: %+v", result.Data)
	}
}

func TestCablePurchase(t *testing.T) {
	t.Parallel()
	client := testClient(t, "POST", "/v2/cable/purchase",
		`{"service":"dstv","smartCardNumber":"1212121212","amount":201,"packageCode":"COMPLE36","customerName":"JOHN DOE","reference":"order-123"}`,
		`{"status":"successful","message":"Transaction successful","data":{"reference":"order-123","amount":201,"chargedAmount":197.99,"commission":3.02,"biller":"DStv Compact Plus","customerId":"1212121212","token":null,"unit":null,"bonusToken":null,"transactionDate":"2024-05-11 21:15:31","transactionId":"17154585319693132432"}}`)
	result, _, err := client.Cable.Purchase(context.Background(), CablePurchaseRequest{
		Service: "dstv", SmartCardNumber: "1212121212", Amount: 201,
		PackageCode: "COMPLE36", CustomerName: "JOHN DOE", Reference: "order-123",
	})
	if err != nil {
		t.Fatal(err)
	}
	data := result.Data
	if data.Reference != "order-123" || data.Amount.String() != "201" || data.ChargedAmount.String() != "197.99" || data.Commission.String() != "3.02" {
		t.Fatalf("unexpected payment amounts: %+v", data)
	}
	if data.Biller != "DStv Compact Plus" || data.CustomerID != "1212121212" || data.TransactionDate != "2024-05-11 21:15:31" || data.TransactionID != "17154585319693132432" {
		t.Fatalf("unexpected transaction: %+v", data)
	}
	if data.Token != nil || data.Unit != nil || data.BonusToken != nil {
		t.Fatalf("expected nullable fields: %+v", data)
	}
}

func TestWalletBalance(t *testing.T) {
	t.Parallel()
	client := testClient(t, "GET", "/v2/wallet/balance", "",
		`{"status":"successful","message":"Request processed successfully.","data":{"availableBalance":4212.45,"lienAmount":0}}`)
	result, _, err := client.Wallet.Balance(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if result.Data.AvailableBalance.String() != "4212.45" || result.Data.LienAmount.String() != "0" {
		t.Fatalf("unexpected balance: %+v", result.Data)
	}
}

func TestUnresolvedPaymentsAreNotFailures(t *testing.T) {
	t.Parallel()
	for _, status := range []string{"pending", "unknown"} {
		t.Run(status, func(t *testing.T) {
			client := testClient(t, "POST", "/v2/cable/purchase",
				`{"service":"dstv","smartCardNumber":"201000000000","amount":200,"packageCode":"COMPLE36","customerName":"JOHN DOE","reference":"pending-123"}`,
				`{"status":"`+status+`","message":"Processing","data":{"reference":"pending-123"}}`)
			result, _, err := client.Cable.Purchase(context.Background(), CablePurchaseRequest{
				Service: "dstv", SmartCardNumber: "201000000000", Amount: 200,
				PackageCode: "COMPLE36", CustomerName: "JOHN DOE", Reference: "pending-123",
			})
			if err != nil {
				t.Fatal(err)
			}
			if string(result.Status) != status || result.Data.Reference != "pending-123" {
				t.Fatalf("lost unresolved status: %+v", result)
			}
		})
	}
}

func TestAPIErrors(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name       string
		httpStatus int
		body       string
		status     Status
		message    string
	}{
		{"validation", 422, `{"status":"failed","message":"Invalid Smart Card Number","data":{"smartCardNumber":["Invalid"]}}`, StatusFailed, "Invalid Smart Card Number"},
		{"application failure", 200, `{"status":"failed","message":"Insufficient balance","data":[]}`, StatusFailed, "Insufficient balance"},
		{"failure without message", 200, `{"status":"failed","data":null}`, StatusFailed, "request failed"},
		{"gateway timeout", 504, "", "", "Gateway Timeout"},
		{"non JSON", 502, "<html>Bad gateway</html>", "", "Bad Gateway"},
		{"unauthorized", 401, `{"message":"Invalid API key"}`, "", "Invalid API key"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var calls atomic.Int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				calls.Add(1)
				w.WriteHeader(tc.httpStatus)
				_, _ = io.WriteString(w, tc.body)
			}))
			defer server.Close()
			client := New(WithBaseURL(server.URL))
			result, response, err := client.Cable.Purchase(context.Background(), CablePurchaseRequest{Reference: "once"})
			var apiError *APIError
			if !errors.As(err, &apiError) {
				t.Fatalf("error = %v, want *APIError", err)
			}
			if result != nil || response == nil || string(response.Body) != tc.body {
				t.Fatalf("result = %+v, response = %+v", result, response)
			}
			if apiError.HTTPStatusCode != tc.httpStatus || apiError.Status != tc.status || apiError.Message != tc.message || !strings.Contains(err.Error(), tc.message) {
				t.Fatalf("unexpected API error: %+v", apiError)
			}
			if tc.name == "validation" && string(apiError.Data) != `{"smartCardNumber":["Invalid"]}` {
				t.Fatalf("validation details not preserved: %s", apiError.Data)
			}
			if calls.Load() != 1 {
				t.Fatalf("purchase attempted %d times", calls.Load())
			}
		})
	}
}

func TestMalformedResponses(t *testing.T) {
	t.Parallel()
	for _, body := range []string{`<html>OK</html>`, `{"status":"successful","data":`, `null`, `{}`, `{"status":"successful","data":{"availableBalance":true}}`} {
		t.Run(body, func(t *testing.T) {
			client := testClient(t, "GET", "/v2/wallet/balance", "", body)
			result, response, err := client.Wallet.Balance(context.Background())
			if err == nil || result != nil || response == nil || string(response.Body) != body {
				t.Fatalf("result = %+v, response = %+v, err = %v", result, response, err)
			}
		})
	}
}

func TestCanceledRequest(t *testing.T) {
	t.Parallel()
	client := testClient(t, "GET", "/v2/wallet/balance", "", `{}`)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	result, response, err := client.Wallet.Balance(ctx)
	if !errors.Is(err, context.Canceled) || result != nil || response != nil {
		t.Fatalf("result = %+v, response = %+v, err = %v", result, response, err)
	}
}

func TestPaymentRedirectIsNotFollowed(t *testing.T) {
	t.Parallel()
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		http.Redirect(w, r, "/another-purchase", http.StatusTemporaryRedirect)
	}))
	defer server.Close()
	customHTTPClient := server.Client()
	client := New(WithBaseURL(server.URL), WithHTTPClient(customHTTPClient))
	_, response, err := client.Cable.Purchase(context.Background(), CablePurchaseRequest{Reference: "once"})
	var apiError *APIError
	if !errors.As(err, &apiError) || response == nil || response.HTTPResponse.StatusCode != 307 || calls.Load() != 1 {
		t.Fatalf("response = %+v, err = %v, attempts = %d", response, err, calls.Load())
	}
	if customHTTPClient.CheckRedirect != nil {
		t.Fatal("SDK mutated the supplied HTTP client")
	}
}

func TestInvalidBaseURL(t *testing.T) {
	t.Parallel()
	client := New(WithBaseURL("://invalid"))
	result, response, err := client.Wallet.Balance(context.Background())
	if err == nil || result != nil || response != nil {
		t.Fatalf("result = %+v, response = %+v, err = %v", result, response, err)
	}
}

func TestWalletWithoutAPIKey(t *testing.T) {
	t.Parallel()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, exists := r.Header["P-Api-Key"]; exists {
			t.Error("empty API key should not be sent")
		}
		_, _ = io.WriteString(w, `{"status":"successful","message":"OK","data":{"availableBalance":9007199254740993.01,"lienAmount":0.10}}`)
	}))
	defer server.Close()
	client := New(nil, WithBaseURL(""), WithHTTPClient(nil), WithBaseURL(server.URL))
	result, _, err := client.Wallet.Balance(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if result.Data.AvailableBalance.String() != "9007199254740993.01" || result.Data.LienAmount.String() != "0.10" {
		t.Fatalf("decimal precision lost: %+v", result.Data)
	}
}

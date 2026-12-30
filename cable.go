package paybeta

import "encoding/json"

// CableProvider is an available TV provider. Status indicates availability.
type CableProvider struct {
	Name     string `json:"name"`
	Category string `json:"category"`
	Slug     string `json:"slug"`
	Status   bool   `json:"status"`
	Logo     string `json:"logo"`
}

// CableBouquet is a provider package. Paybeta returns Price as a decimal string.
type CableBouquet struct {
	Code        string `json:"code"`
	Description string `json:"description"`
	Price       string `json:"price"`
}

// CableBouquets contains the packages returned by the bouquet endpoint.
type CableBouquets struct {
	Packages []CableBouquet `json:"packages"`
}

// CableValidateRequest identifies a subscriber. SmartCardNumber is a string to
// preserve leading zeros. Service is a provider slug, such as dstv or gotv.
type CableValidateRequest struct {
	Service         string `json:"service"`
	SmartCardNumber string `json:"smartCardNumber"`
}

// CableAccount contains validated subscriber details.
type CableAccount struct {
	CustomerName    string `json:"customerName"`
	SmartCardNumber string `json:"smartCardNumber"`
	Service         string `json:"service"`
}

// CablePurchaseRequest purchases a bouquet. Amount is in whole naira, not kobo.
// Supply a unique Reference and retain it to reconcile an unresolved payment.
type CablePurchaseRequest struct {
	Service         string `json:"service"`
	SmartCardNumber string `json:"smartCardNumber"`
	Amount          int64  `json:"amount"`
	PackageCode     string `json:"packageCode"`
	CustomerName    string `json:"customerName"`
	Reference       string `json:"reference"`
}

// CableTransaction is the result of a subscription payment. Decimal amounts
// retain their exact JSON representation. TransactionDate is kept in Paybeta's
// timezone-unspecified format rather than assuming a timezone.
type CableTransaction struct {
	Reference       string      `json:"reference"`
	Amount          json.Number `json:"amount"`
	ChargedAmount   json.Number `json:"chargedAmount"`
	Commission      json.Number `json:"commission"`
	Biller          string      `json:"biller"`
	CustomerID      string      `json:"customerId"`
	Token           *string     `json:"token"`
	Unit            *string     `json:"unit"`
	BonusToken      *string     `json:"bonusToken"`
	TransactionDate string      `json:"transactionDate"`
	TransactionID   string      `json:"transactionId"`
}

type (
	CableProvidersResponse = APIResponse[[]CableProvider]
	CableBouquetsResponse  = APIResponse[CableBouquets]
	CableValidateResponse  = APIResponse[CableAccount]
	CablePurchaseResponse  = APIResponse[CableTransaction]
)

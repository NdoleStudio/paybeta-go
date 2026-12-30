package paybeta_test

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"

	"github.com/NdoleStudio/paybeta-go"
)

func ExampleNew() {
	client := paybeta.New(
		paybeta.WithAPIKey(os.Getenv("PAYBETA_API_KEY")),
		paybeta.WithBaseURL(paybeta.SandboxBaseURL),
	)
	balance, _, err := client.Wallet.Balance(context.Background())
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(balance.Data.AvailableBalance.String())
}

func ExampleCableService_Providers() {
	client := paybeta.New(paybeta.WithAPIKey(os.Getenv("PAYBETA_API_KEY")))
	providers, _, err := client.Cable.Providers(context.Background())
	if err != nil {
		log.Fatal(err)
	}
	for _, provider := range providers.Data {
		fmt.Println(provider.Name, provider.Slug, provider.Status)
	}
}

func ExampleCableService_Bouquets() {
	client := paybeta.New(paybeta.WithAPIKey(os.Getenv("PAYBETA_API_KEY")))
	bouquets, _, err := client.Cable.Bouquets(context.Background(), "dstv")
	if err != nil {
		log.Fatal(err)
	}
	for _, bouquet := range bouquets.Data.Packages {
		fmt.Println(bouquet.Code, bouquet.Description, bouquet.Price)
	}
}

func ExampleCableService_Validate() {
	client := paybeta.New(
		paybeta.WithAPIKey(os.Getenv("PAYBETA_API_KEY")),
		paybeta.WithBaseURL(paybeta.SandboxBaseURL),
	)
	account, _, err := client.Cable.Validate(context.Background(), paybeta.CableValidateRequest{
		Service:         "dstv",
		SmartCardNumber: "1212121212",
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(account.Data.CustomerName)
}

func ExampleCableService_Purchase() {
	client := paybeta.New(
		paybeta.WithAPIKey(os.Getenv("PAYBETA_API_KEY")),
		paybeta.WithBaseURL(paybeta.SandboxBaseURL),
	)
	payment, _, err := client.Cable.Purchase(context.Background(), paybeta.CablePurchaseRequest{
		Service:         "dstv",
		SmartCardNumber: "1212121212",
		Amount:          200,
		PackageCode:     "COMPLE36",
		CustomerName:    "JOHN DOE",
		Reference:       "your-unique-order-reference",
	})
	if err != nil {
		log.Print(err) // Reconcile an unresolved purchase before submitting another.
		return
	}
	switch payment.Status {
	case paybeta.StatusSuccessful:
		fmt.Println(payment.Data.TransactionID)
	case paybeta.StatusPending, paybeta.StatusUnknown:
		log.Print("Payment unresolved; query this reference after at least two minutes.")
	default:
		log.Printf("Unrecognized payment status: %q; reconcile before retrying.", payment.Status)
	}
}

func ExampleTransactionService_Query() {
	client := paybeta.New(paybeta.WithAPIKey(os.Getenv("PAYBETA_API_KEY")))
	transaction, _, err := client.Transactions.Query(context.Background(), "your-unique-order-reference")
	if err != nil {
		var apiError *paybeta.APIError
		if errors.As(err, &apiError) {
			log.Printf("Query code %q: %s", apiError.Code, apiError.Message)
		}
		return
	}
	switch transaction.Code {
	case "00":
		fmt.Println(transaction.Data.TransactionID)
	case "01":
		log.Print("Still pending; wait at least two minutes before querying again.")
	default:
		log.Printf("Unresolved code %q; reconcile before another purchase.", transaction.Code)
	}
}

func ExampleAPIError() {
	client := paybeta.New(paybeta.WithAPIKey(os.Getenv("PAYBETA_API_KEY")))
	_, response, err := client.Wallet.Balance(context.Background())
	if err == nil {
		return
	}
	var apiError *paybeta.APIError
	if errors.As(err, &apiError) {
		log.Printf("HTTP %d: %s (%s)", apiError.HTTPStatusCode, apiError.Message, apiError.Status)
	}
	if response != nil {
		log.Printf("HTTP response status: %d", response.HTTPResponse.StatusCode)
	}
}

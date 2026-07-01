package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"

	"github.com/Aero-Arc/dss-clients/interuss"
)

const (
	defaultDSSURL   = "http://localhost:8082"
	defaultOAuthURL = "http://localhost:8085/token"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintf(os.Stderr, "usage: %s <subscription-id>\n", os.Args[0])
		os.Exit(2)
	}

	ctx := context.Background()

	client, err := interuss.NewClient(interuss.Config{
		BaseURL: defaultDSSURL,
		TokenSource: interuss.DummyOAuthTokenSource{
			TokenURL:         defaultOAuthURL,
			Scope:            interuss.ScopeUTMStrategicCoordination,
			IntendedAudience: "localhost",
			Issuer:           "localhost",
			Subject:          "check_scd",
		},
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "create DSS client: %v\n", err)
		os.Exit(1)
	}

	subscriptionID, err := interuss.SCDSubscriptionID(os.Args[1])
	if err != nil {
		fmt.Fprintf(os.Stderr, "subscription id: %v\n", err)
		os.Exit(1)
	}

	response, err := client.SCDv1.GetSubscriptionWithResponse(ctx, subscriptionID)
	if err != nil {
		fmt.Fprintf(os.Stderr, "get subscription: %v\n", err)
		os.Exit(1)
	}

	if response.StatusCode() != http.StatusOK {
		fmt.Fprintf(os.Stderr, "DSS returned %s: %s\n", response.Status(), string(response.Body))
		os.Exit(1)
	}

	out, err := json.MarshalIndent(response.JSON200, "", "  ")
	if err != nil {
		fmt.Fprintf(os.Stderr, "format response: %v\n", err)
		os.Exit(1)
	}

	fmt.Println(string(out))
}

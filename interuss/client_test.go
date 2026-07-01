package interuss

import (
	"net/http"
	"testing"

	"github.com/Aero-Arc/dss-clients/interuss/gen/auxv1"
	"github.com/Aero-Arc/dss-clients/interuss/gen/ridv1"
	"github.com/Aero-Arc/dss-clients/interuss/gen/ridv2"
	"github.com/Aero-Arc/dss-clients/interuss/gen/scdv1"
)

func TestNewClientUsesDefaultHTTPClientWhenConfigHTTPClientIsNil(t *testing.T) {
	client, err := NewClient(Config{
		BaseURL: "http://dss.example.com",
	})
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}

	if doer := client.AUXv1.ClientInterface.(*auxv1.Client).Client; doer == nil {
		t.Fatal("AUXv1 HTTP doer is nil")
	}
	if doer := client.RIDv1.ClientInterface.(*ridv1.Client).Client; doer == nil {
		t.Fatal("RIDv1 HTTP doer is nil")
	}
	if doer := client.RIDv2.ClientInterface.(*ridv2.Client).Client; doer == nil {
		t.Fatal("RIDv2 HTTP doer is nil")
	}
	if doer := client.SCDv1.ClientInterface.(*scdv1.DSSClient).Client; doer == nil {
		t.Fatal("SCDv1 HTTP doer is nil")
	}
}

func TestNewClientUsesConfiguredHTTPClient(t *testing.T) {
	httpClient := &http.Client{}

	client, err := NewClient(Config{
		BaseURL:    "http://dss.example.com",
		HTTPClient: httpClient,
	})
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}

	if doer := client.AUXv1.ClientInterface.(*auxv1.Client).Client; doer != httpClient {
		t.Fatal("AUXv1 HTTP doer does not use configured client")
	}
	if doer := client.RIDv1.ClientInterface.(*ridv1.Client).Client; doer != httpClient {
		t.Fatal("RIDv1 HTTP doer does not use configured client")
	}
	if doer := client.RIDv2.ClientInterface.(*ridv2.Client).Client; doer != httpClient {
		t.Fatal("RIDv2 HTTP doer does not use configured client")
	}
	if doer := client.SCDv1.ClientInterface.(*scdv1.DSSClient).Client; doer != httpClient {
		t.Fatal("SCDv1 HTTP doer does not use configured client")
	}
}

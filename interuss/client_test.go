package interuss

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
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

func TestNewSCDPeerUsesPeerBaseURLAndConfiguredHTTPClient(t *testing.T) {
	httpClient := &http.Client{}
	client, err := NewClient(Config{
		BaseURL:    "http://dss.example.com",
		HTTPClient: httpClient,
	})
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}

	peer, err := client.NewSCDPeer("https://peer.example.com")
	if err != nil {
		t.Fatalf("NewSCDPeer() error = %v", err)
	}

	generated := peer.ClientInterface.(*scdv1.DSSClient)
	if generated.Server != "https://peer.example.com/" {
		t.Fatalf("peer Server = %q, want %q", generated.Server, "https://peer.example.com/")
	}
	if generated.Client != httpClient {
		t.Fatal("peer HTTP doer does not use configured client")
	}
}

func TestGetOperationalIntentReturnsParsedIntent(t *testing.T) {
	const entityID = "9a60b1c8-289d-4d56-a946-68d3703109f5"
	const baseURL = "https://peer.example.com"
	httpClient := &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		if r.URL.Path != "/uss/v1/operational_intents/"+entityID {
			t.Errorf("request path = %q", r.URL.Path)
		}
		if version := r.URL.Query().Get("version"); version != "7" {
			t.Errorf("request version = %q, want 7", version)
		}
		body := `{
			"operational_intent": {
				"reference": {
					"id": "` + entityID + `",
					"manager": "uss1",
					"uss_availability": "Normal",
					"version": 7,
					"state": "Activated",
					"time_start": {"format": "RFC3339", "value": "2026-07-27T15:00:00Z"},
					"time_end": {"format": "RFC3339", "value": "2026-07-27T16:00:00Z"},
					"uss_base_url": "` + baseURL + `",
					"subscription_id": "637f9660-b883-4885-a8e1-b92f73b056af"
				},
				"details": {
					"volumes": [],
					"off_nominal_volumes": [],
					"priority": 0
				}
			}
		}`
		return jsonResponse(http.StatusOK, body), nil
	})}

	client, err := NewClient(Config{
		BaseURL:    "http://dss.example.com",
		HTTPClient: httpClient,
	})
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}
	reference := operationalIntentReference(t, entityID, baseURL)
	reference.Version = 7

	intent, err := client.GetOperationalIntent(context.Background(), reference)
	if err != nil {
		t.Fatalf("GetOperationalIntent() error = %v", err)
	}
	if intent.Reference.Manager != "uss1" {
		t.Fatalf("intent manager = %q, want uss1", intent.Reference.Manager)
	}
}

func TestGetOperationalIntentReturnsStatusError(t *testing.T) {
	const baseURL = "https://peer.example.com"
	httpClient := &http.Client{Transport: roundTripFunc(func(_ *http.Request) (*http.Response, error) {
		return jsonResponse(http.StatusNotFound, `{"message":"operation not found"}`), nil
	})}

	client, err := NewClient(Config{
		BaseURL:    "http://dss.example.com",
		HTTPClient: httpClient,
	})
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}
	reference := operationalIntentReference(
		t,
		"9a60b1c8-289d-4d56-a946-68d3703109f5",
		baseURL,
	)

	_, err = client.GetOperationalIntent(context.Background(), reference)
	var responseErr *SCDResponseError
	if !errors.As(err, &responseErr) {
		t.Fatalf("GetOperationalIntent() error = %v, want *SCDResponseError", err)
	}
	if responseErr.StatusCode != http.StatusNotFound {
		t.Fatalf("status code = %d, want %d", responseErr.StatusCode, http.StatusNotFound)
	}
}

func operationalIntentReference(
	t *testing.T,
	entityID string,
	baseURL string,
) scdv1.OperationalIntentReference {
	t.Helper()

	id, err := SCDEntityID(entityID)
	if err != nil {
		t.Fatalf("SCDEntityID() error = %v", err)
	}
	var ussBaseURL scdv1.OperationalIntentUssBaseURL
	if err := ussBaseURL.FromUssBaseURL(baseURL); err != nil {
		t.Fatalf("FromUssBaseURL() error = %v", err)
	}

	return scdv1.OperationalIntentReference{
		Id:         id,
		UssBaseUrl: ussBaseURL,
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(request *http.Request) (*http.Response, error) {
	return f(request)
}

func jsonResponse(statusCode int, body string) *http.Response {
	return &http.Response{
		StatusCode: statusCode,
		Status:     http.StatusText(statusCode),
		Header:     http.Header{"Content-Type": []string{"application/json"}},
		Body:       io.NopCloser(strings.NewReader(body)),
	}
}

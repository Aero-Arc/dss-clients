package interuss

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
)

// TokenSource provides bearer tokens for DSS requests.
type TokenSource interface {
	Token(ctx context.Context) (string, error)
}

// StaticTokenSource always returns the same bearer token.
type StaticTokenSource string

func (s StaticTokenSource) Token(context.Context) (string, error) {
	if s == "" {
		return "", fmt.Errorf("static token is empty")
	}
	return string(s), nil
}

// DummyOAuthTokenSource fetches tokens from the InterUSS dummy-oauth service.
type DummyOAuthTokenSource struct {
	TokenURL         string
	Scope            Scope
	IntendedAudience string
	Issuer           string
	Subject          string
	HTTPClient       *http.Client
}

func (s DummyOAuthTokenSource) Token(ctx context.Context) (string, error) {
	tokenURL := s.TokenURL
	if tokenURL == "" {
		tokenURL = "http://localhost:8085/token"
	}

	u, err := url.Parse(tokenURL)
	if err != nil {
		return "", err
	}

	query := u.Query()
	query.Set("grant_type", "client_credentials")
	query.Set("scope", s.Scope.String())
	query.Set("intended_audience", valueOrDefault(s.IntendedAudience, "localhost"))
	query.Set("issuer", valueOrDefault(s.Issuer, "localhost"))
	query.Set("sub", valueOrDefault(s.Subject, "dss_client"))
	u.RawQuery = query.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return "", err
	}

	httpClient := s.HTTPClient
	if httpClient == nil {
		httpClient = http.DefaultClient
	}

	resp, err := httpClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("dummy OAuth returned %s", resp.Status)
	}

	var body struct {
		AccessToken string `json:"access_token"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		return "", err
	}
	if body.AccessToken == "" {
		return "", fmt.Errorf("dummy OAuth response did not contain access_token")
	}

	return body.AccessToken, nil
}

func valueOrDefault(value, fallback string) string {
	if value == "" {
		return fallback
	}
	return value
}

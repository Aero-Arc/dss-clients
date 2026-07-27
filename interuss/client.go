package interuss

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"github.com/Aero-Arc/dss-clients/interuss/gen/auxv1"
	"github.com/Aero-Arc/dss-clients/interuss/gen/ridv1"
	"github.com/Aero-Arc/dss-clients/interuss/gen/ridv2"
	"github.com/Aero-Arc/dss-clients/interuss/gen/scdv1"
)

const DefaultBaseURL = "http://localhost:8082"

type Config struct {
	BaseURL     string
	TokenSource TokenSource
	HTTPClient  *http.Client
}

type Client struct {
	AUXv1 *auxv1.ClientWithResponses
	RIDv1 *ridv1.ClientWithResponses
	RIDv2 *ridv2.ClientWithResponses
	SCDv1 *scdv1.ClientWithResponses

	tokenSource TokenSource
	httpClient  *http.Client
}

// SCDResponseError describes a non-success response from an SCD endpoint.
type SCDResponseError struct {
	StatusCode int
	Status     string
	Body       []byte
}

func (e *SCDResponseError) Error() string {
	message := strings.TrimSpace(string(e.Body))
	if message == "" {
		return fmt.Sprintf("SCD request returned %s", e.Status)
	}
	return fmt.Sprintf("SCD request returned %s: %s", e.Status, message)
}

func NewClient(cfg Config) (*Client, error) {
	baseURL := cfg.BaseURL
	if baseURL == "" {
		baseURL = DefaultBaseURL
	}

	auxOptions := []auxv1.ClientOption{
		auxv1.WithRequestEditorFn(auxBearerToken(cfg.TokenSource)),
	}
	if cfg.HTTPClient != nil {
		auxOptions = append(auxOptions, auxv1.WithHTTPClient(cfg.HTTPClient))
	}
	auxClient, err := auxv1.NewClientWithResponses(baseURL, auxOptions...)
	if err != nil {
		return nil, fmt.Errorf("create AUX v1 client: %w", err)
	}

	ridV1Options := []ridv1.ClientOption{
		ridv1.WithRequestEditorFn(ridV1BearerToken(cfg.TokenSource)),
	}
	if cfg.HTTPClient != nil {
		ridV1Options = append(ridV1Options, ridv1.WithHTTPClient(cfg.HTTPClient))
	}
	ridV1Client, err := ridv1.NewClientWithResponses(baseURL, ridV1Options...)
	if err != nil {
		return nil, fmt.Errorf("create RID v1 client: %w", err)
	}

	ridV2Options := []ridv2.ClientOption{
		ridv2.WithRequestEditorFn(ridV2BearerToken(cfg.TokenSource)),
	}
	if cfg.HTTPClient != nil {
		ridV2Options = append(ridV2Options, ridv2.WithHTTPClient(cfg.HTTPClient))
	}
	ridV2Client, err := ridv2.NewClientWithResponses(baseURL, ridV2Options...)
	if err != nil {
		return nil, fmt.Errorf("create RID v2 client: %w", err)
	}

	scdOptions := []scdv1.ClientOption{
		scdv1.WithRequestEditorFn(scdBearerToken(cfg.TokenSource)),
	}
	if cfg.HTTPClient != nil {
		scdOptions = append(scdOptions, scdv1.WithHTTPClient(cfg.HTTPClient))
	}
	scdClient, err := scdv1.NewClientWithResponses(baseURL, scdOptions...)
	if err != nil {
		return nil, fmt.Errorf("create SCD v1 client: %w", err)
	}

	return &Client{
		AUXv1:       auxClient,
		RIDv1:       ridV1Client,
		RIDv2:       ridV2Client,
		SCDv1:       scdClient,
		tokenSource: cfg.TokenSource,
		httpClient:  cfg.HTTPClient,
	}, nil
}

// NewSCDPeer returns an SCD client targeting a peer USS. Use the
// OperationalIntentReference USS base URL returned by the DSS as baseURL.
func (c *Client) NewSCDPeer(baseURL string) (*scdv1.ClientWithResponses, error) {
	options := []scdv1.ClientOption{
		scdv1.WithRequestEditorFn(scdBearerToken(c.tokenSource)),
	}
	if c.httpClient != nil {
		options = append(options, scdv1.WithHTTPClient(c.httpClient))
	}

	peer, err := scdv1.NewClientWithResponses(baseURL, options...)
	if err != nil {
		return nil, fmt.Errorf("create SCD peer client: %w", err)
	}
	return peer, nil
}

// GetOperationalIntent retrieves the full operational intent, including its
// volumes, from the peer USS identified by a DSS operational intent reference.
func (c *Client) GetOperationalIntent(
	ctx context.Context,
	reference scdv1.OperationalIntentReference,
) (*scdv1.OperationalIntent, error) {
	baseURL, err := reference.UssBaseUrl.AsUssBaseURL()
	if err != nil {
		return nil, fmt.Errorf("read operational intent USS base URL: %w", err)
	}

	peer, err := c.NewSCDPeer(baseURL)
	if err != nil {
		return nil, err
	}

	response, err := peer.GetOperationalIntentDetailsWithResponse(
		ctx,
		reference.Id,
		&scdv1.GetOperationalIntentDetailsParams{Version: &reference.Version},
	)
	if err != nil {
		return nil, fmt.Errorf("get operational intent details: %w", err)
	}
	if response.StatusCode() != http.StatusOK {
		return nil, &SCDResponseError{
			StatusCode: response.StatusCode(),
			Status:     response.Status(),
			Body:       response.Body,
		}
	}
	if response.JSON200 == nil {
		return nil, fmt.Errorf("get operational intent details: response was 200 but had no JSON body")
	}

	return &response.JSON200.OperationalIntent, nil
}

func setBearerToken(ctx context.Context, req *http.Request, source TokenSource) error {
	if source == nil {
		return nil
	}

	token, err := source.Token(ctx)
	if err != nil {
		return err
	}

	req.Header.Set("Authorization", "Bearer "+token)
	return nil
}

func auxBearerToken(source TokenSource) auxv1.RequestEditorFn {
	return func(ctx context.Context, req *http.Request) error {
		return setBearerToken(ctx, req, source)
	}
}

func ridV1BearerToken(source TokenSource) ridv1.RequestEditorFn {
	return func(ctx context.Context, req *http.Request) error {
		return setBearerToken(ctx, req, source)
	}
}

func ridV2BearerToken(source TokenSource) ridv2.RequestEditorFn {
	return func(ctx context.Context, req *http.Request) error {
		return setBearerToken(ctx, req, source)
	}
}

func scdBearerToken(source TokenSource) scdv1.RequestEditorFn {
	return func(ctx context.Context, req *http.Request) error {
		return setBearerToken(ctx, req, source)
	}
}

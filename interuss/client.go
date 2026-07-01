package interuss

import (
	"context"
	"fmt"
	"net/http"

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
}

func NewClient(cfg Config) (*Client, error) {
	baseURL := cfg.BaseURL
	if baseURL == "" {
		baseURL = DefaultBaseURL
	}

	auxClient, err := auxv1.NewClientWithResponses(
		baseURL,
		auxv1.WithHTTPClient(cfg.HTTPClient),
		auxv1.WithRequestEditorFn(auxBearerToken(cfg.TokenSource)),
	)
	if err != nil {
		return nil, fmt.Errorf("create AUX v1 client: %w", err)
	}

	ridV1Client, err := ridv1.NewClientWithResponses(
		baseURL,
		ridv1.WithHTTPClient(cfg.HTTPClient),
		ridv1.WithRequestEditorFn(ridV1BearerToken(cfg.TokenSource)),
	)
	if err != nil {
		return nil, fmt.Errorf("create RID v1 client: %w", err)
	}

	ridV2Client, err := ridv2.NewClientWithResponses(
		baseURL,
		ridv2.WithHTTPClient(cfg.HTTPClient),
		ridv2.WithRequestEditorFn(ridV2BearerToken(cfg.TokenSource)),
	)
	if err != nil {
		return nil, fmt.Errorf("create RID v2 client: %w", err)
	}

	scdClient, err := scdv1.NewClientWithResponses(
		baseURL,
		scdv1.WithHTTPClient(cfg.HTTPClient),
		scdv1.WithRequestEditorFn(scdBearerToken(cfg.TokenSource)),
	)
	if err != nil {
		return nil, fmt.Errorf("create SCD v1 client: %w", err)
	}

	return &Client{
		AUXv1: auxClient,
		RIDv1: ridV1Client,
		RIDv2: ridV2Client,
		SCDv1: scdClient,
	}, nil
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

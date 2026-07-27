# InterUSS DSS Client

Package `interuss` is the hand-written wrapper around the generated InterUSS DSS
OpenAPI clients.

Use this package from application code instead of constructing the generated
clients directly. It centralizes:

- DSS base URL configuration
- bearer token injection
- dummy OAuth support for local InterUSS DSS development
- access to the generated AUX, RID, and SCD clients from one struct

The generated clients remain available under `interuss/gen/...` when you need
direct access to generated request/response types.

## Client Layout

`NewClient` returns a wrapper with one generated client per API surface:

```go
type Client struct {
	AUXv1 *auxv1.ClientWithResponses
	RIDv1 *ridv1.ClientWithResponses
	RIDv2 *ridv2.ClientWithResponses
	SCDv1 *scdv1.ClientWithResponses
}
```

Each field is an `oapi-codegen` `ClientWithResponses`, so calls return parsed
status-specific response structs like `GetSubscriptionClientResponse`.

## Local Dummy OAuth

When running the InterUSS DSS development stack, the DSS usually listens on
`localhost:8082` and dummy OAuth listens on `localhost:8085`.

```go
client, err := interuss.NewClient(interuss.Config{
	BaseURL: "http://localhost:8082",
		TokenSource: interuss.DummyOAuthTokenSource{
			TokenURL:         "http://localhost:8085/token",
			Scope:            interuss.ScopeUTMStrategicCoordination,
			IntendedAudience: "localhost",
			Issuer:           "localhost",
			Subject:          "check_scd",
	},
})
if err != nil {
	// handle error
}
```

The token source mirrors the InterUSS shell-script flow:

```text
GET /token?grant_type=client_credentials
  &scope=utm.strategic_coordination
  &intended_audience=localhost
  &issuer=localhost
  &sub=check_scd
```

The dummy OAuth fields map to token claims/configuration used by DSS auth:

```text
Scope             what the token is allowed to do
IntendedAudience  who the token is for; local DSS commonly expects localhost
Issuer            who minted the token; dummy OAuth commonly uses localhost
Subject           caller identity; DSS uses this as the USS/client identity
```

`Scope` is the only field here with spec-defined values. Use the typed scope
constant required by the endpoint you are calling; if one workflow needs more
than one scope, use `interuss.JoinScopes`.

Known scopes in the generated InterUSS DSS clients:

```text
SCD v1:
  interuss.ScopeUTMStrategicCoordination
  interuss.ScopeUTMConstraintManagement
  interuss.ScopeUTMConstraintProcessing
  interuss.ScopeUTMConformanceMonitoringSA
  interuss.ScopeUTMAvailabilityArbitration

RID v1:
  interuss.ScopeDSSReadIdentificationServiceAreas
  interuss.ScopeDSSWriteIdentificationServiceAreas

RID v2:
  interuss.ScopeRIDDisplayProvider
  interuss.ScopeRIDServiceProvider

AUX v1:
  interuss.ScopeDSSReadIdentificationServiceAreas
  interuss.ScopeDSSWriteIdentificationServiceAreas
  interuss.ScopeInterUSSPoolStatusRead
  interuss.ScopeInterUSSPoolStatusHeartbeatWrite
```

For example, `Scope: interuss.ScopeUTMStrategicCoordination` is appropriate for
normal SCD subscription/entity-reference calls. If needed, multiple scopes can
be requested like this:

```go
Scope: interuss.JoinScopes(
	interuss.ScopeUTMStrategicCoordination,
	interuss.ScopeUTMConstraintProcessing,
)
```

`IntendedAudience`, `Issuer`, and `Subject` are not fixed by the OpenAPI spec:

```text
IntendedAudience  must match what the DSS expects as the token audience; the
                  local InterUSS development DSS commonly uses localhost
Issuer            must match a trusted token issuer in the DSS auth config; the
                  dummy OAuth server defaults this to dummyoauth if omitted
Subject           caller identity string; the dummy OAuth server defaults this
                  to fake_uss if omitted
```

The `Subject` value matters for ownership checks: resources created or managed
by one subject may not be mutable by another subject. Use a stable subject per
logical USS/client, such as `check_scd`, `uss1`, or the service name using the
client.

Dummy OAuth accepts these values as request parameters because it is a local
development helper. Real OAuth/OIDC deployments usually derive issuer and
subject from configured clients and credentials rather than allowing callers to
choose them per request.

The wrapper attaches the returned token to generated DSS requests as:

```text
Authorization: Bearer <access_token>
```

## Static Tokens

If another part of your application already obtains OAuth tokens, pass the token
in with `StaticTokenSource`:

```go
client, err := interuss.NewClient(interuss.Config{
	BaseURL:     "https://dss.example.com",
	TokenSource: interuss.StaticTokenSource(accessToken),
})
```

For production use, prefer implementing `TokenSource` with refresh/caching
behavior instead of constructing a new static client for every token.

## Custom Token Sources

Any type can provide tokens by implementing:

```go
type TokenSource interface {
	Token(ctx context.Context) (string, error)
}
```

The wrapper asks the token source for a token before each request. If the token
source returns an error, the request is not sent and the generated client method
returns that error.

## Calling APIs

Example SCD subscription lookup:

```go
subscriptionID, err := interuss.SCDSubscriptionID("00000158-9aba-4026-bbef-bad6cde80000")
if err != nil {
	// handle invalid UUID
}

response, err := client.SCDv1.GetSubscriptionWithResponse(ctx, subscriptionID)
if err != nil {
	// request setup, auth, transport, or response parsing error
}

if response.JSON200 != nil {
	subscription := response.JSON200
	_ = subscription
}
```

For request/response shapes, import the generated package for the relevant API:

```go
import "github.com/Aero-Arc/dss-clients/interuss/gen/scdv1"
```

An operational intent query returns DSS references rather than detailed flight
volumes. The wrapper can use a reference to fetch the full intent directly from
the managing USS:

```go
operationalIntent, err := client.GetOperationalIntent(ctx, reference)
if err != nil {
	// handle request error
}

if operationalIntent.Details.Volumes != nil {
	for _, volume := range *operationalIntent.Details.Volumes {
		// inspect volume.Volume, volume.TimeStart, and volume.TimeEnd
	}
}
```

`GetOperationalIntent` hides the generated status-specific fields such as
`JSON200`. A non-success HTTP response is returned as `*interuss.SCDResponseError`,
which exposes `StatusCode`, `Status`, and the raw response `Body`. Use
`NewSCDPeer` directly when access to the full generated response is needed.

The generated APIs use wrapper types for UUID-shaped path parameters. Use these
helpers to construct those types from normal UUID strings:

```go
interuss.SCDSubscriptionID(value)
interuss.SCDEntityID(value)
interuss.RIDv1EntityUUID(value)
interuss.RIDv1SubscriptionUUID(value)
interuss.RIDv2EntityUUID(value)
interuss.RIDv2SubscriptionUUID(value)
```

For now, the wrapper only smooths over common path-ID types. More specialized
request body union fields should still be built with the generated package types
unless they become repeated app-level boilerplate.

The generated packages are intentionally namespaced under `interuss/gen` so this
repository can add other DSS implementations later without mixing their clients.

# DSS Clients

Generated Go clients for the InterUSS DSS OpenAPI interfaces used by AeroArc services.

The OpenAPI specs are sourced from a pinned `interuss/dss` Git submodule at
`upstream/dss`. This makes each client release reproducible: the generated code
can be traced back to the exact DSS commit recorded by the submodule pointer.

## Packages

The hand-written implementation wrapper lives in `interuss`. Prefer this package
in application code because it centralizes DSS base URL configuration and bearer
token injection.

The raw generated packages live under `interuss/gen/`:

```text
interuss/gen/scdv1  Strategic coordination DSS API
interuss/gen/ridv1  ASTM F3411-19 Remote ID DSS API
interuss/gen/ridv2  ASTM F3411-22 Remote ID DSS API
interuss/gen/auxv1  DSS auxiliary/configuration API
```

## Usage

For local InterUSS DSS development with dummy OAuth:

```go
client, err := interuss.NewClient(interuss.Config{
	BaseURL: "http://localhost:8082",
	TokenSource: interuss.DummyOAuthTokenSource{
		TokenURL:         "http://localhost:8085/token",
		Scope:            "utm.strategic_coordination",
		IntendedAudience: "localhost",
		Issuer:           "localhost",
		Subject:          "check_scd",
	},
})
if err != nil {
	// handle error
}

response, err := client.SCDv1.GetSubscriptionWithResponse(ctx, subscriptionID)
```

For non-dummy OAuth, provide another `interuss.TokenSource` implementation, or
use `interuss.StaticTokenSource` when the caller already has a bearer token.

## Regenerating

Generated code should not be edited manually. Update the DSS submodule and/or
the relevant `oapi-codegen` configuration, then regenerate. Most configurations
are in `interuss/gen/<package>/oapi-codegen.yaml`; the SCD configuration is in
`interuss/openapi/scdv1.yaml` because it generates both DSS and peer-USS APIs.

Initialize submodules after cloning:

```sh
make submodules
```

Install `oapi-codegen`:

```sh
go install github.com/oapi-codegen/oapi-codegen/v2/cmd/oapi-codegen@latest
```

Then regenerate the clients:

```sh
make generate
go mod tidy
go test ./...
```

If Go cannot write to the default build cache in a sandboxed environment, use:

```sh
GOCACHE=/tmp/go-build-cache-dss-clients go test ./...
```

## Generator Config Notes

Each package has its own `oapi-codegen` config. RID and AUX configs are stored
alongside their generated output in `interuss/gen/<package>/oapi-codegen.yaml`.
The SCD config is stored separately at `interuss/openapi/scdv1.yaml`.

All configs generate only:

```yaml
generate:
  models: true
  client: true
```

RID and AUX configs filter to DSS operations only:

```yaml
output-options:
  include-tags:
    - dss
```

The SCD OpenAPI document defines both DSS discovery endpoints and USS-to-USS
detail endpoints. Its config intentionally includes both groups:

```yaml
output-options:
  include-tags:
    - dss
    - p2p_utm
```

### Response Name Collisions

The DSS specs define schema names such as `GetSubscriptionResponse`. By default,
`oapi-codegen` also creates client response wrapper types using the operation
name plus `Response`, which collides with those schema names.

To avoid that, every config uses:

```yaml
output-options:
  response-type-suffix: ClientResponse
```

This keeps spec model names intact while naming generated client wrappers like
`GetSubscriptionClientResponse`.

### SCD `Client` Collision

The SCD spec contains an enum value named `Client`. `oapi-codegen` also uses
`Client` as the default generated HTTP client type name, so `interuss/gen/scdv1` uses:

```yaml
output-options:
  client-type-name: DSSClient
```

Use `scdv1.NewClient(...)` / `scdv1.NewClientWithResponses(...)` as generated,
but expect the underlying client type in that package to be `DSSClient`.

### AUX Auth Scope Support

The AUX spec causes `oapi-codegen` to emit an `AuthScopes` constant that depends
on an `authContextKey` type. Client-only generation does not emit that private
type, so `interuss/gen/auxv1/auth_context.go` provides it:

```go
package auxv1

type authContextKey string
```

Keep this file when regenerating. It is hand-written package support code, not
generated output.

## Updating Specs

The spec source files are read directly from the DSS submodule:

```text
upstream/dss/interfaces/astm-utm/Protocol/utm.yaml
upstream/dss/interfaces/rid/v1/remoteid/augmented.yaml
upstream/dss/interfaces/rid/v2/remoteid/updated.yaml
upstream/dss/interfaces/aux_/aux_.yaml
```

To update the client to a new DSS commit:

```sh
make bump-latest
```

`make bump-latest` updates `upstream/dss` to `origin/main`, refreshes nested
submodules inside that DSS checkout, regenerates clients, runs `go mod tidy`,
and runs tests. It intentionally avoids running the root `make submodules`
after checking out the requested DSS ref because that would reset `upstream/dss`
back to the commit currently recorded by this repository.

To use a specific DSS tag or commit instead of `origin/main`, pass `DSS_REF`:

```sh
make bump-latest DSS_REF=<commit-or-tag>
```

After regenerating, review the submodule pointer and generated diff before
tagging a release.

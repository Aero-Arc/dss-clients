# DSS Clients

Generated Go clients for the InterUSS DSS OpenAPI interfaces used by AeroArc services.

The OpenAPI specs are sourced from a pinned `interuss/dss` Git submodule at
`upstream/dss`. This makes each client release reproducible: the generated code
can be traced back to the exact DSS commit recorded by the submodule pointer.

## Packages

The generated packages live under `gen/`:

```text
gen/scdv1  Strategic coordination DSS API
gen/ridv1  ASTM F3411-19 Remote ID DSS API
gen/ridv2  ASTM F3411-22 Remote ID DSS API
gen/auxv1  DSS auxiliary/configuration API
```

## Regenerating

Generated code should not be edited manually. Update the DSS submodule and/or
`gen/*/oapi-codegen.yaml`, then regenerate.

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

Each package has its own `oapi-codegen` config in `gen/<package>/oapi-codegen.yaml`.
The configs intentionally generate only:

```yaml
generate:
  models: true
  client: true
```

The DSS specs also contain USS-facing endpoints in some files, so the configs
filter to DSS operations only:

```yaml
output-options:
  include-tags:
    - dss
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
`Client` as the default generated HTTP client type name, so `gen/scdv1` uses:

```yaml
output-options:
  client-type-name: DSSClient
```

Use `scdv1.NewClient(...)` / `scdv1.NewClientWithResponses(...)` as generated,
but expect the underlying client type in that package to be `DSSClient`.

### AUX Auth Scope Support

The AUX spec causes `oapi-codegen` to emit an `AuthScopes` constant that depends
on an `authContextKey` type. Client-only generation does not emit that private
type, so `gen/auxv1/auth_context.go` provides it:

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

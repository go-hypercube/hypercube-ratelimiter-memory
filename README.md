# hypercube-ratelimiter-memory

Implements Hypercube's `ratelimiter.Limiter` for memory with all five algorithms:
fixed window, exact sliding window, approximate sliding-window counter, token
bucket, and GCRA.

Construction: `New(policy) (each instance has independent state)`. Constructors return a limiter and error.
Use `Allow(ctx, key, cost)` for immediate weighted admission. A rejection is not
an error. Always supply operation deadlines for shared services. The caller owns
clients and databases. No background workers are started.

See [the contract and usage guide](../go-hypercube/ratelimiter/README.md) for
configuration, retry semantics, middleware, precision, and cleanup details.

Run `go test -race ./...` and `go vet ./...`. 

The local core module replacement is for development; pin a released core version
before publishing this module.

See [backend test commands](../go-hypercube/ratelimiter/README.md#running-the-backend-test-matrix) for the environment-variable setup. Use `-count=1` to force live checks. Unset variables skip the corresponding service; configured unreachable services fail.

## Testing with CI services

Keep this repository beside a `go-hypercube` checkout of `main`, as required by the local `go.mod` replacement. CI checks out both siblings for tests and lint.

Run ordinary tests without service variables:

```sh
go test -race -count=1 -timeout=5m -v ./...
make lint
```

This package needs no backend services.

Local CI compatibility: run `make ci-check` before pushing changes. See
[local CI checks](docs/local-ci.md) for prerequisites, full tests, and logs.

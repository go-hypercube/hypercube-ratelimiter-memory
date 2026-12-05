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

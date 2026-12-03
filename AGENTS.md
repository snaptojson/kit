# AGENTS.md

Context for an automated contributor. `README.md` is the map and `.golangci.yml` the gate.

## What this module is

The Go infrastructure the four services share, in one place instead of four drifting copies:
`fault` (the error vocabulary and the `Error` shape a handler returns), `hmac` (the
server-to-server signing contract) and `validate` (struct tags to a sentence a caller can act on).

## The invariants

1. **A package here knows nothing about a service.** No table, no route, no SKU, no credit, no
   configuration struct. A helper that needs to know what `core` is belongs in `core`.
2. **Pure.** No socket, no file, no database, no clock it did not receive. A test imports a
   package here as easily as a binary does.
3. **The shape is the contract.** `hmac.Canonical` is what four services sign; changing it
   breaks every peer at once. A change here is a coordinated release, not a local edit.
4. **A finding is fixed, not silenced.** No `//nolint` without the linter name and a reason on
   the same line.

## Verify

```bash
make lint    # golangci-lint with the hardened set
make test    # the package tests
```

Both must pass before a commit. A consumer pins a commit sha, so a broken `main` here is a
broken build in four repositories.

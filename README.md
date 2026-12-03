# kit

The Go infrastructure the snaptojson services share: the signing contract, the struct-tag
rule set, and the error vocabulary. One copy, imported by `core`, `heart`, `frontier` and
`paygate` instead of four drifting copies.

| Package | What it owns | Depends on |
| --- | --- | --- |
| `fault` | the sentinel vocabulary every service speaks, and the `Error` shape a handler returns | stdlib |
| `hmac` | the canonical string, the signature, and the body hash | stdlib |
| `validate` | struct tags to a sentence a caller can act on | `fault`, `validator/v10` |

The rule is the same one the services follow: a package here knows nothing about a service.
No table, no route, no SKU, no credit. If a helper needs to know what `core` is, it belongs in
`core`.

## What does not belong here

- **A service's configuration.** Each service's `Config` struct is its own shape. Only the
  mechanics of reading a document and an environment may move here, and only once two
  services want the identical mechanics.
- **A service's error codes.** `fault` holds the vocabulary (`not found`, `invalid input`,
  `conflict`); the HTTP code a caller reads (`order_not_found`) is the service's, because it
  is that service's contract.
- **Anything that opens a socket, a file or a database.** This module is pure: it is imported
  by a test as easily as by a binary.

## Using it

```go
import (
	"github.com/snaptojson/kit/fault"
	"github.com/snaptojson/kit/hmac"
	"github.com/snaptojson/kit/validate"
)
```

A service keeps its own package names by aliasing, so a call site does not change:

```go
// internal/common/errors.go
var ErrInvalid = fault.ErrInvalid
```

`errors.Is` compares identity, so the alias and the sentinel in `fault` are the same value: a
`validate.Struct` failure is still `errors.Is(err, ErrInvalid)` in the service that asked.

## Verify

```bash
make lint   # golangci-lint, the hardened set in .golangci.yml
make test   # the package tests
```

## Visibility

This repository is **public on purpose**, while the five services stay private. Go resolves
`github.com/snaptojson/kit` through the module proxy like any other dependency, so a fresh clone, a
CI run and a Docker build need no token and no `GOPRIVATE` for it. Making it private again would
force a credential into all four services' pipelines, and nothing here is a secret: there is no
key, no allow-list, no endpoint — only the shape of a signature and the shape of an error.

# Conventions

The rules this module follows, and the reason for each one. When a rule and the code disagree,
the code is the bug.

## Layering

There is none: three independent packages, each importable alone.

```
fault      the sentinels every service compares against, and the Error a handler returns
hmac       canonical string, signature, body hash
validate   struct tags to a caller-shaped failure
```

`validate` imports `fault` (its failure is `fault.ErrInvalid`). Nothing else imports anything
else, and no package imports a service.

## What a service may take from here

| It wants | It imports | It keeps |
| --- | --- | --- |
| to compare a failure | `fault` | its own sentinels for failures only it can produce |
| to answer a caller | `fault.Error`, `fault.NewError` | the HTTP code, the envelope, the log line |
| to sign or verify | `hmac` | which peers exist, and their secrets |
| to refuse a body | `validate` | the struct and its tags |

A service aliases what it does not want to rename:

```go
// internal/common/errors.go
var ErrInvalid = fault.ErrInvalid
```

`errors.Is` compares identity, so a failure wrapped by `validate` is still `ErrInvalid` in the
service that asked.

## Depguard

`.golangci.yml` allows `$gostd`, `github.com/snaptojson/kit` and `validator/v10`. A new
dependency is a deliberate edit to that list with the reason in the pull request, not a
`go get` that quietly widens what this module carries into four binaries.

## Size

`funlen` 60 lines / 40 statements, `cyclop` 12, `gocognit` 15, `maintidx` 20. A function over
that is two functions: the refactor is cheaper than the next reader.

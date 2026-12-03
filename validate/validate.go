// Package validate is the one rule set: struct tags, and the prose a caller can act on.
//
// The tag name comes from the wire, so a failure reads "credits is required" rather than
// "Credits is required": the caller never sees the Go field, only the JSON name it sent.
package validate

import (
	"errors"
	"fmt"
	"reflect"
	"strings"

	"github.com/go-playground/validator/v10"

	"github.com/snaptojson/kit/fault"
)

// rules is built once; a validator built per request would re-read every struct's tags.
var rules = func() *validator.Validate {
	v := validator.New(validator.WithRequiredStructEnabled())
	v.RegisterTagNameFunc(func(field reflect.StructField) string {
		for _, tag := range []string{"json", "query"} {
			name, ok := field.Tag.Lookup(tag)
			if !ok || name == "" || name == "-" {
				continue
			}
			if alias, _, found := strings.Cut(name, ","); found {
				return alias
			}
			return name
		}
		return field.Name
	})
	return v
}()

// Struct runs the tags on v and answers a caller-shaped error: a fault.ErrInvalid wrapping
// the first failure, described in the caller's own field names.
func Struct(v any) error {
	if err := rules.Struct(v); err != nil {
		return fmt.Errorf("%w: %s", fault.ErrInvalid, describe(err))
	}
	return nil
}

// describe turns the first field failure into prose a caller can act on. One sentence is
// enough: the caller fixes it and sends again.
func describe(err error) string {
	var failures validator.ValidationErrors
	if !errors.As(err, &failures) || len(failures) == 0 {
		return err.Error()
	}
	failure := failures[0]
	switch failure.Tag() {
	case "required":
		return fmt.Sprintf("%s is required", failure.Field())
	case "uuid":
		return fmt.Sprintf("%s must be a uuid", failure.Field())
	case "min", "gte":
		return fmt.Sprintf("%s must be at least %s", failure.Field(), failure.Param())
	case "max", "lte":
		return fmt.Sprintf("%s must be at most %s", failure.Field(), failure.Param())
	case "oneof":
		return fmt.Sprintf("%s must be one of %s", failure.Field(), strings.ReplaceAll(failure.Param(), " ", ", "))
	case "datetime":
		return fmt.Sprintf("%s must be an RFC3339 timestamp", failure.Field())
	default:
		return fmt.Sprintf("%s is invalid", failure.Field())
	}
}

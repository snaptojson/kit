package validate

import (
	"errors"
	"strings"
	"testing"
)

// jsonFixture is the same rules reached through json names, which is what a body carries.
type jsonFixture struct {
	Code   string `json:"product_code"           validate:"required"`
	Ref    string `json:"purchase_ref,omitempty" validate:"required"`
	Secret string `json:"-"                      validate:"required"`
	Plain  string `validate:"required"`
}

func TestStructNamesTheFieldTheWireNames(t *testing.T) {
	tests := map[string]struct {
		value jsonFixture
		want  string
	}{
		"a json name":  {jsonFixture{}, "product_code is required"},
		"a json alias": {jsonFixture{Code: "pack-1000"}, "purchase_ref is required"},
		"a skipped json tag": {
			// a field the wire does not carry is named the way Go spells it
			jsonFixture{Code: "pack-1000", Ref: "purchase-1"}, "Secret is required",
		},
		"a field with no tag": {
			jsonFixture{Code: "pack-1000", Ref: "purchase-1", Secret: "s"}, "Plain is required",
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			err := Struct(tt.value)
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("Struct() = %v, want %q", err, tt.want)
			}
		})
	}
}

// boundFixture reaches the two bounds a tag can express as a range.
type boundFixture struct {
	Floor int `query:"floor" validate:"min=1"`
	Ceil  int `query:"ceil"  validate:"lte=10"`
}

func TestStructDescribesTheOtherBounds(t *testing.T) {
	if err := Struct(boundFixture{Floor: 0, Ceil: 5}); err == nil ||
		!strings.Contains(err.Error(), "floor must be at least 1") {
		t.Fatalf("Struct() = %v, want the floor named", err)
	}
	if err := Struct(boundFixture{Floor: 1, Ceil: 11}); err == nil ||
		!strings.Contains(err.Error(), "ceil must be at most 10") {
		t.Fatalf("Struct() = %v, want the ceiling named", err)
	}
	if err := Struct(boundFixture{Floor: 1, Ceil: 10}); err != nil {
		t.Fatalf("Struct() = %v, want the bounds met", err)
	}
}

func TestDescribeKeepsAFailureItCannotShape(t *testing.T) {
	// a validator error that is not a fields failure is reported as it came, never swallowed
	if got := describe(errors.New("validator: panic recovered")); got != "validator: panic recovered" {
		t.Fatalf("describe() = %q", got)
	}
}

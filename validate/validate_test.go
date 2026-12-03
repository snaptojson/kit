package validate

import (
	"strings"
	"testing"
)

// ruleFixture is one field per rule the service relies on; failures read like sentences.
type ruleFixture struct {
	ID    string `query:"id"    validate:"required"`
	Ref   string `query:"ref"   validate:"omitempty,uuid"`
	State string `query:"state" validate:"omitempty,oneof=on off"`
	Size  int    `query:"size"  validate:"omitempty,max=10"`
	Email string `query:"email" validate:"omitempty,email"`
	At    string `query:"at"    validate:"omitempty,datetime=2006-01-02T15:04:05Z07:00"`
}

func TestStructDescribes(t *testing.T) {
	cases := map[string]struct {
		value ruleFixture
		want  string
	}{
		"required": {ruleFixture{}, "id is required"},
		"uuid":     {ruleFixture{ID: "x", Ref: "nope"}, "ref must be a uuid"},
		"oneof":    {ruleFixture{ID: "x", State: "maybe"}, "state must be one of on, off"},
		"max":      {ruleFixture{ID: "x", Size: 11}, "size must be at most 10"},
		"datetime": {ruleFixture{ID: "x", At: "yesterday"}, "at must be an RFC3339 timestamp"},
		"default":  {ruleFixture{ID: "x", Email: "nope"}, "email is invalid"},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			err := Struct(tc.value)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("err = %v, want %q", err, tc.want)
			}
		})
	}

	if err := Struct(ruleFixture{ID: "x"}); err != nil {
		t.Fatalf("a valid struct was refused: %v", err)
	}
}

package fault

import (
	"fmt"
	"testing"
)

func TestReasonStripsEveryPrefixItIsGiven(t *testing.T) {
	// A service wraps its own sentinel and passes the same list it compares against, so the
	// sentence a caller reads never carries "invalid input: " twice.
	wrapped := fmt.Errorf("%w: amount must be positive", ErrInvalid)
	if got := Reason(wrapped, ErrInvalid, ErrConflict); got != "amount must be positive" {
		t.Fatalf("Reason() = %q", got)
	}
	if got := Reason(wrapped); got != wrapped.Error() {
		t.Fatalf("Reason() with no sentinels = %q, want the whole message", got)
	}
}

func TestNewErrorCarriesWhatItWasGiven(t *testing.T) {
	e := NewError(404, "order_not_found", "no such order")
	if e.Status != 404 || e.Code != "order_not_found" || e.Message != "no such order" {
		t.Fatalf("NewError() = %+v", e)
	}
	if e.Canonical != "" {
		t.Fatal("a fresh response carries no canonical string")
	}
}

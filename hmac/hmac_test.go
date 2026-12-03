package hmac

import (
	"errors"
	"strings"
	"testing"
)

// emptyBodySHA256 is what a client signs for a request with no body.
const emptyBodySHA256 = "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"

func TestCanonicalShape(t *testing.T) {
	got := Canonical("1700000000", "post", "/v1/jobs", emptyBodySHA256)
	want := "1700000000\nPOST\n/v1/jobs\n" + emptyBodySHA256
	if got != want {
		t.Fatalf("canonical mismatch\n got: %q\nwant: %q", got, want)
	}
	if strings.Count(got, "\n") != 3 {
		t.Fatalf("canonical must have exactly three separators, got %q", got)
	}
}

func TestCanonicalHasNoQueryString(t *testing.T) {
	// the query string is deliberately not part of the canonical string
	withQuery := Canonical("1700000000", "GET", "/v1/jobs?limit=10", emptyBodySHA256)
	withoutQuery := Canonical("1700000000", "GET", "/v1/jobs", emptyBodySHA256)
	if withQuery == withoutQuery {
		t.Fatal("the canonical string is built from the path it is given verbatim")
	}
	if !strings.Contains(withoutQuery, "\n/v1/jobs\n") {
		t.Fatalf("path is not on its own line: %q", withoutQuery)
	}
}

func TestBodySHA256OfNothing(t *testing.T) {
	if got := BodySHA256(nil); got != emptyBodySHA256 {
		t.Fatalf("BodySHA256(nil) = %q, want %q", got, emptyBodySHA256)
	}
	if got := BodySHA256([]byte{}); got != emptyBodySHA256 {
		t.Fatalf("BodySHA256(empty) = %q, want %q", got, emptyBodySHA256)
	}
}

func TestBodySHA256TracksContent(t *testing.T) {
	a := BodySHA256([]byte(`{"a":1}`))
	b := BodySHA256([]byte(`{"a":1}`))
	c := BodySHA256([]byte(`{"a":2}`))

	if a != b {
		t.Fatalf("hash is not stable: %q vs %q", a, b)
	}
	if a == c {
		t.Fatal("different bodies must hash differently")
	}
	if len(a) != 64 {
		t.Fatalf("expected 64 hex chars, got %d", len(a))
	}
}

func TestSignVerifyRoundTrip(t *testing.T) {
	secret := []byte("test-secret")
	canonical := Canonical("1700000000", "POST", "/v1/jobs", emptyBodySHA256)

	sig := Sign(secret, canonical)
	if len(sig) != 64 {
		t.Fatalf("expected 64 hex chars, got %d", len(sig))
	}
	if err := Verify(secret, canonical, sig); err != nil {
		t.Fatalf("valid signature rejected: %v", err)
	}
}

func TestVerifyTrimsWhitespace(t *testing.T) {
	// header values picked up from a client can carry stray whitespace
	secret := []byte("test-secret")
	canonical := Canonical("1700000000", "POST", "/v1/jobs", emptyBodySHA256)
	sig := Sign(secret, canonical)

	if err := Verify(secret, canonical, "  "+sig+"\n"); err != nil {
		t.Fatalf("padded signature rejected: %v", err)
	}
}

func TestVerifyRejects(t *testing.T) {
	secret := []byte("test-secret")
	canonical := Canonical("1700000000", "POST", "/v1/jobs", emptyBodySHA256)
	sig := Sign(secret, canonical)

	cases := []struct {
		name      string
		secret    []byte
		canonical string
		sig       string
	}{
		{"wrong secret", []byte("other"), canonical, sig},
		{"tampered path", secret, Canonical("1700000000", "POST", "/v1/other", emptyBodySHA256), sig},
		{"tampered method", secret, Canonical("1700000000", "DELETE", "/v1/jobs", emptyBodySHA256), sig},
		{"tampered body", secret, Canonical("1700000000", "POST", "/v1/jobs", "deadbeef"), sig},
		{"tampered timestamp", secret, Canonical("1700000001", "POST", "/v1/jobs", emptyBodySHA256), sig},
		{"not hex", secret, canonical, "zzzz"},
		{"truncated", secret, canonical, sig[:20]},
		{"empty", secret, canonical, ""},
		{"only whitespace", secret, canonical, "   "},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := Verify(tc.secret, tc.canonical, tc.sig)
			if err == nil {
				t.Fatal("expected verification to fail")
			}
			// a malformed signature is a mismatch, never a distinct error
			if !errors.Is(err, ErrMismatch) {
				t.Fatalf("expected ErrMismatch, got %v", err)
			}
		})
	}
}

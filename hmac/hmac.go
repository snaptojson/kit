// Package hmac implements the server-to-server signing contract: one canonical string, one
// lowercase hex HMAC-SHA256 over it, compared in constant time.
//
// Every peer signs the same way, so the shape here is the contract: a service that builds a
// different canonical string is not speaking to its peers, however correct its own tests are.
package hmac

import (
	stdhmac "crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
)

var (
	// ErrMismatch means the MAC did not verify.
	ErrMismatch = errors.New("hmac: signature mismatch")
)

// Canonical builds the exact string a client signs: timestamp, method, path, body hash, each
// on its own line. The query string is not part of it.
func Canonical(timestamp, method, path, bodySHA256 string) string {
	return timestamp + "\n" + strings.ToUpper(method) + "\n" + path + "\n" + bodySHA256
}

// Sign returns the lowercase hex HMAC-SHA256 of canonical under secret.
func Sign(secret []byte, canonical string) string {
	mac := stdhmac.New(sha256.New, secret)
	mac.Write([]byte(canonical))
	return hex.EncodeToString(mac.Sum(nil))
}

// Verify compares a submitted hex signature against the expected one in constant time. A
// malformed signature is a mismatch, never an error.
func Verify(secret []byte, canonical, submitted string) error {
	got, err := hex.DecodeString(strings.TrimSpace(submitted))
	if err != nil || len(got) != sha256.Size {
		return ErrMismatch
	}
	want, err := hex.DecodeString(Sign(secret, canonical))
	if err != nil {
		return fmt.Errorf("hmac: internal signing error: %w", err)
	}
	if !stdhmac.Equal(got, want) {
		return ErrMismatch
	}
	return nil
}

// BodySHA256 hashes a request body for the canonical string.
func BodySHA256(body []byte) string {
	sum := sha256.Sum256(body)
	return hex.EncodeToString(sum[:])
}

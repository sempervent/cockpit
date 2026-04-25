package templates

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
)

// Fingerprint returns a stable hex digest of the canonical JSON of ir (after NormalizeIR).
func Fingerprint(ir *IR) (string, error) {
	b, err := MarshalCanonicalJSON(ir)
	if err != nil {
		return "", err
	}
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:]), nil
}

// FingerprintBytes hashes already-canonical JSON bytes.
func FingerprintBytes(canonicalJSON []byte) string {
	h := sha256.Sum256(canonicalJSON)
	return hex.EncodeToString(h[:])
}

// VerifyFingerprint checks that ir matches the expected digest.
func VerifyFingerprint(ir *IR, want string) error {
	got, err := Fingerprint(ir)
	if err != nil {
		return err
	}
	if got != want {
		return fmt.Errorf("fingerprint mismatch: got %s want %s", got, want)
	}
	return nil
}

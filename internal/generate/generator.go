// Package generate creates passwords, PINs, and passphrases using cryptographic randomness.
package generate

import (
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"math/big"
	"strings"
)

const maxLength = 4096

// Password draws from the selected classes, each of which must appear.
func Password(length int, cfg PasswordConfig) (string, string, error) {
	return generatePassword(length, cfg, rand.Reader)
}

// PIN draws a string of decimal digits, including possible leading zeros.
func PIN(length int) (string, error) {
	if err := validateLength(length, 6); err != nil {
		return "", err
	}
	pin := make([]byte, length)
	if err := fillFromCharset(rand.Reader, pin, Digits); err != nil {
		return "", err
	}
	return string(pin), nil
}

func validateLength(length, minimum int) error {
	if length <= 0 {
		return errors.New("length must be greater than 0")
	}
	if length < minimum {
		return fmt.Errorf("length must be >= %d", minimum)
	}
	if length > maxLength {
		return fmt.Errorf("length must be <= %d", maxLength)
	}
	return nil
}

func generatePassword(length int, cfg PasswordConfig, random io.Reader) (string, string, error) {
	if err := validateLength(length, 8); err != nil {
		return "", "", err
	}

	sets := selectedSets(cfg)
	if len(sets) == 0 {
		return "", "", errors.New("no characters available (check excludes)")
	}
	charset := strings.Join(sets, "")

	password := make([]byte, length)
	// Reject whole candidates so every password satisfying the class rules
	// has the same probability.
	for {
		if err := fillFromCharset(random, password, charset); err != nil {
			return "", "", err
		}
		if len(sets) == 1 || containsAllClasses(string(password), sets) {
			return string(password), charset, nil
		}
	}
}

func containsAllClasses(password string, sets []string) bool {
	for _, set := range sets {
		if !strings.ContainsAny(password, set) {
			return false
		}
	}
	return true
}

// fillFromCharset fills out with independent draws from a nonempty alphabet.
func fillFromCharset(random io.Reader, out []byte, charset string) error {
	bound := big.NewInt(int64(len(charset)))
	for i := range out {
		index, err := rand.Int(random, bound)
		if err != nil {
			return fmt.Errorf("select random character: %w", err)
		}
		out[i] = charset[index.Int64()]
	}

	return nil
}

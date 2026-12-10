// Package gofee generates passwords and PINs using cryptographic randomness.
package gofee

import (
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"strings"
)

// Generate returns a password of length bytes and the alphabet it was drawn from.
func Generate(length int, cfg PasswordConfig) (string, string, error) {
	return generate(length, cfg, rand.Reader)
}

// GenerateWithBeacon is like Generate, but mixes the public beacon value into
// the random stream. Password secrecy relies on the system random source.
func GenerateWithBeacon(length int, cfg PasswordConfig, beacon [64]byte) (string, string, error) {
	return generate(length, cfg, &beaconReader{value: beacon})
}

type beaconReader struct {
	value  [64]byte
	offset int
}

func (r *beaconReader) Read(p []byte) (int, error) {
	n, err := io.ReadFull(rand.Reader, p)

	// XOR with a public mask preserves uniformity when the local bytes are
	// independent of the mask.
	for i := range p[:n] {
		p[i] ^= r.value[r.offset]
		r.offset = (r.offset + 1) % len(r.value)
	}

	return n, err
}

func generate(length int, cfg PasswordConfig, random io.Reader) (string, string, error) {
	if length <= 0 {
		return "", "", errors.New("length must be greater than 0")
	}

	minLen := cfg.MinLength
	if cfg.Type == "pin" && cfg.MinPINLength > 0 {
		minLen = cfg.MinPINLength
	}
	if minLen > 0 && length < minLen {
		return "", "", fmt.Errorf("length must be >= %d", minLen)
	}
	if cfg.MaxLength > 0 && length > cfg.MaxLength {
		return "", "", fmt.Errorf("length must be <= %d", cfg.MaxLength)
	}

	sets := selectedSets(cfg)
	charset := strings.Join(sets, "")
	if charset == "" {
		return "", "", errors.New("no characters available (check excludes or type)")
	}

	requireClasses := cfg.RequireClasses && len(sets) > 1
	if requireClasses && length < len(sets) {
		return "", "", fmt.Errorf("length must be >= %d to include all selected character classes", len(sets))
	}

	password := make([]byte, length)
	filled := 0
	if requireClasses {
		for _, set := range sets {
			if err := fillFromCharset(random, password[filled:filled+1], set); err != nil {
				return "", "", err
			}
			filled++
		}
	}

	if err := fillFromCharset(random, password[filled:], charset); err != nil {
		return "", "", err
	}

	if requireClasses {
		// Shuffle so required classes do not occupy fixed positions.
		if err := secureShuffle(random, password); err != nil {
			return "", "", err
		}
	}

	return string(password), charset, nil
}

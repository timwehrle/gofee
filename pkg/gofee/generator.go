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
	return generateWithBeacon(length, cfg, beacon, rand.Reader)
}

func generateWithBeacon(length int, cfg PasswordConfig, beacon [64]byte, local io.Reader) (string, string, error) {
	return generate(length, cfg, &beaconReader{value: beacon, local: local})
}

type beaconReader struct {
	local  io.Reader
	value  [64]byte
	offset int
}

func (r *beaconReader) Read(p []byte) (int, error) {
	n, err := io.ReadFull(r.local, p)

	// XOR with a public mask preserves uniformity when the local bytes are
	// independent of the mask.
	for i := range p[:n] {
		p[i] ^= r.value[r.offset]
		r.offset = (r.offset + 1) % len(r.value)
	}

	return n, err
}

// Validate reports whether Generate can use cfg to produce a password of length bytes.
// It does not read randomness.
func (cfg PasswordConfig) Validate(length int) error {
	return cfg.validate(length, len(selectedSets(cfg)))
}

func (cfg PasswordConfig) validate(length, classCount int) error {
	if length <= 0 {
		return errors.New("length must be greater than 0")
	}

	minLen := cfg.MinLength
	if cfg.Type == "pin" && cfg.MinPINLength > 0 {
		minLen = cfg.MinPINLength
	}
	if minLen > 0 && length < minLen {
		return fmt.Errorf("length must be >= %d", minLen)
	}
	if cfg.MaxLength > 0 && length > cfg.MaxLength {
		return fmt.Errorf("length must be <= %d", cfg.MaxLength)
	}

	if classCount == 0 {
		return errors.New("no characters available (check excludes or type)")
	}
	if cfg.RequireClasses && length < classCount {
		return fmt.Errorf("length must be >= %d to include all selected character classes", classCount)
	}

	return nil
}

func generate(length int, cfg PasswordConfig, random io.Reader) (string, string, error) {
	sets := selectedSets(cfg)
	if err := cfg.validate(length, len(sets)); err != nil {
		return "", "", err
	}

	charset := strings.Join(sets, "")
	requireClasses := cfg.RequireClasses && len(sets) > 1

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

package gofee

import "strings"

// The alphabets contain only ASCII so the generator can sample by byte.
const (
	Lowers  = "abcdefghijklmnopqrstuvwxyz"
	Uppers  = "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	Digits  = "0123456789"
	Symbols = "!@#$%^&*()-_=+[]{}|;:,.<>?/~"
)

// PasswordConfig controls the character classes and length limits used by Generate.
type PasswordConfig struct {
	IncludeLowers  bool
	IncludeUppers  bool
	IncludeDigits  bool
	IncludeSymbols bool

	// Type "pin" or "memorable" overrides the Include fields.
	Type string

	RequireClasses bool

	// Nonpositive limits are disabled. A positive MinPINLength overrides
	// MinLength for PINs.
	MinPINLength int
	MinLength    int
	MaxLength    int
}

// BuildCharset returns the alphabet allowed by cfg.
func BuildCharset(cfg PasswordConfig) string {
	return strings.Join(selectedSets(cfg), "")
}

func selectedSets(cfg PasswordConfig) []string {
	switch cfg.Type {
	case "pin":
		return []string{Digits}
	case "memorable":
		return []string{Lowers, Uppers}
	default:
		sets := make([]string, 0, 4)
		if cfg.IncludeLowers {
			sets = append(sets, Lowers)
		}
		if cfg.IncludeUppers {
			sets = append(sets, Uppers)
		}
		if cfg.IncludeDigits {
			sets = append(sets, Digits)
		}
		if cfg.IncludeSymbols {
			sets = append(sets, Symbols)
		}

		return sets
	}
}

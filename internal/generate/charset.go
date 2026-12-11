package generate

// The alphabets contain only ASCII so the generator can sample by byte.
const (
	Lowers  = "abcdefghijklmnopqrstuvwxyz"
	Uppers  = "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	Digits  = "0123456789"
	Symbols = "!@#$%^&*()-_=+[]{}|;:,.<>?/~"
)

// PasswordConfig selects the character classes used by Password.
type PasswordConfig struct {
	IncludeLowers  bool
	IncludeUppers  bool
	IncludeDigits  bool
	IncludeSymbols bool
}

func selectedSets(cfg PasswordConfig) []string {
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

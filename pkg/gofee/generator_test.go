package gofee

import (
	"strings"
	"testing"
)

func TestGenerateOneCharacterPerRequiredClass(t *testing.T) {
	config := PasswordConfig{
		IncludeLowers:  true,
		IncludeUppers:  true,
		IncludeDigits:  true,
		IncludeSymbols: true,
		RequireClasses: true,
	}

	for _, test := range []struct {
		name     string
		generate func(int, PasswordConfig) (string, string, error)
	}{
		{name: "local", generate: Generate},
		{name: "beacon", generate: func(length int, cfg PasswordConfig) (string, string, error) {
			return GenerateWithBeacon(length, cfg, [64]byte{1, 2, 3})
		}},
	} {
		t.Run(test.name, func(t *testing.T) {
			password, charset, err := test.generate(4, config)
			if err != nil {
				t.Fatal(err)
			}
			if len(password) != 4 || charset != Lowers+Uppers+Digits+Symbols {
				t.Fatal("unexpected password length or character set")
			}

			for _, class := range []string{Lowers, Uppers, Digits, Symbols} {
				if !strings.ContainsAny(password, class) {
					t.Fatalf("password did not include a character from %q", class)
				}
			}
		})
	}
}

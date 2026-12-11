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

func TestGenerateWithBeaconMixesBytesBeforeSampling(t *testing.T) {
	config := PasswordConfig{Type: "pin"}
	for _, test := range []struct {
		name   string
		beacon [64]byte
		want   string
	}{
		{name: "zero mask", want: "123"},
		{name: "nonzero mask", beacon: [64]byte{4, 4, 4}, want: "567"},
	} {
		t.Run(test.name, func(t *testing.T) {
			local := strings.NewReader("\x01\x02\x03")
			password, _, err := generateWithBeacon(len(test.want), config, test.beacon, local)
			if err != nil {
				t.Fatal(err)
			}
			if password != test.want {
				t.Fatalf("got PIN %q, want %q", password, test.want)
			}
		})
	}
}

func TestGenerateRetriesPasswordMissingRequiredClass(t *testing.T) {
	config := PasswordConfig{
		IncludeLowers:  true,
		IncludeUppers:  true,
		RequireClasses: true,
	}

	// The first two indices draw "ab". The next two draw "aA".
	random := strings.NewReader("\x00\x01\x00\x1a")
	password, _, err := generate(2, config, random)
	if err != nil {
		t.Fatal(err)
	}
	if password != "aA" {
		t.Fatalf("got password %q, want %q", password, "aA")
	}
}

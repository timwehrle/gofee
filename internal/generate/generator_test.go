package generate

import (
	"strings"
	"testing"
)

func TestPasswordIncludesEverySelectedClass(t *testing.T) {
	config := PasswordConfig{
		IncludeLowers:  true,
		IncludeUppers:  true,
		IncludeDigits:  true,
		IncludeSymbols: true,
	}

	password, charset, err := Password(8, config)
	if err != nil {
		t.Fatal(err)
	}
	if len(password) != 8 || charset != Lowers+Uppers+Digits+Symbols {
		t.Fatal("unexpected password length or character set")
	}
	for _, class := range []string{Lowers, Uppers, Digits, Symbols} {
		if !strings.ContainsAny(password, class) {
			t.Fatalf("password did not include a character from %q", class)
		}
	}
}

func TestPasswordRetriesCandidateMissingRequiredClass(t *testing.T) {
	config := PasswordConfig{
		IncludeLowers: true,
		IncludeUppers: true,
	}

	// The first candidate has only lowercase letters. The second includes uppercase.
	random := strings.NewReader("\x00\x01\x02\x03\x04\x05\x06\x07" +
		"\x00\x01\x02\x03\x04\x05\x06\x1a")
	password, _, err := generatePassword(8, config, random)
	if err != nil {
		t.Fatal(err)
	}
	if password != "abcdefgA" {
		t.Fatalf("got password %q, want %q", password, "abcdefgA")
	}
}

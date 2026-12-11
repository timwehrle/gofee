package cli

import (
	"bytes"
	"regexp"
	"strings"
	"testing"

	"github.com/timwehrle/gofee/internal/generate"
)

func TestPasswordOutput(t *testing.T) {
	for _, test := range []struct {
		name            string
		flags           []string
		wantDiagnostics string
	}{
		{name: "default", wantDiagnostics: "Entropy upper bound: 129.84 bits\n"},
		{name: "quiet", flags: []string{"--quiet"}},
	} {
		t.Run(test.name, func(t *testing.T) {
			stdout, stderr, err := runCommand(t, test.flags...)
			if err != nil {
				t.Fatal(err)
			}
			password, newline := strings.CutSuffix(stdout, "\n")
			if !newline || len(password) != 20 || strings.Trim(password, generate.Lowers+generate.Uppers+generate.Digits+generate.Symbols) != "" {
				t.Fatal("stdout must contain exactly one 20-character password")
			}
			for _, class := range []string{generate.Lowers, generate.Uppers, generate.Digits, generate.Symbols} {
				if !strings.ContainsAny(password, class) {
					t.Fatal("password is missing a required class")
				}
			}
			if stderr != test.wantDiagnostics {
				t.Fatalf("unexpected diagnostics %q", stderr)
			}
		})
	}
}

func TestPINOutput(t *testing.T) {
	stdout, stderr, err := runCommand(t, "--type", "pin", "--length", "6")
	if err != nil {
		t.Fatal(err)
	}
	if !regexp.MustCompile(`\A[0-9]{6}\n\z`).MatchString(stdout) {
		t.Fatal("stdout must contain exactly one six-digit PIN")
	}
	if stderr != "Entropy: 19.93 bits\n" {
		t.Fatalf("unexpected diagnostics %q", stderr)
	}
}

func TestInvalidInputProducesNoSecret(t *testing.T) {
	for _, test := range []struct {
		name string
		args []string
		want string
	}{
		{name: "zero length", args: []string{"--length", "0"}, want: "length must be greater than 0"},
		{name: "short passphrase", args: []string{"--type", "memorable", "--length", "7"}, want: "passphrase length"},
		{name: "short PIN", args: []string{"--type", "pin", "--length", "5"}, want: "length must be >= 6"},
		{name: "long password", args: []string{"--length", "4097"}, want: "length must be <= 4096"},
		{name: "empty alphabet", args: []string{"-wuds"}, want: "no characters available"},
		{name: "unknown type", args: []string{"--type", "pni"}, want: "unknown password type"},
		{name: "positional argument", args: []string{"extra"}, want: "unknown command"},
		{name: "removed quantum flag", args: []string{"--quantum"}, want: "unknown flag"},
	} {
		t.Run(test.name, func(t *testing.T) {
			stdout, _, err := runCommand(t, test.args...)
			if err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("got error %v, want an error containing %q", err, test.want)
			}
			if stdout != "" {
				t.Fatal("invalid input produced stdout")
			}
		})
	}
}

func TestMemorablePassphrase(t *testing.T) {
	for _, test := range []struct {
		name      string
		flags     []string
		wordCount int
		entropy   string
	}{
		{name: "default length", wordCount: 8, entropy: "Entropy: 82.71 bits\n"},
		{name: "explicit length", flags: []string{"--length", "9"}, wordCount: 9, entropy: "Entropy: 93.05 bits\n"},
		{name: "quiet", flags: []string{"--quiet"}, wordCount: 8},
	} {
		t.Run(test.name, func(t *testing.T) {
			stdout, stderr, err := runCommand(t, append([]string{"--type", "memorable"}, test.flags...)...)
			if err != nil {
				t.Fatal(err)
			}
			phrase, newline := strings.CutSuffix(stdout, "\n")
			words := strings.Split(phrase, "-")
			if !newline || len(words) != test.wordCount {
				t.Fatalf("expected one line containing %d hyphen-separated words", test.wordCount)
			}
			for _, word := range words {
				if len(word) < 3 || len(word) > 5 || strings.Trim(word, generate.Lowers) != "" {
					t.Fatal("expected short lowercase words")
				}
			}
			if stderr != test.entropy {
				t.Fatalf("got diagnostics %q, want %q", stderr, test.entropy)
			}
		})
	}
}

func runCommand(t *testing.T, args ...string) (string, string, error) {
	t.Helper()
	var stdout, stderr bytes.Buffer
	root := newRootCommand()
	root.SetOut(&stdout)
	root.SetErr(&stderr)
	root.SetArgs(append([]string{}, args...))
	err := root.Execute()
	return stdout.String(), stderr.String(), err
}

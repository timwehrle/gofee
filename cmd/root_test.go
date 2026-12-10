package cmd

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/timwehrle/gofee/internal/curby"
)

func TestRootCommand(t *testing.T) {
	fetchError := errors.New("beacon unavailable")

	for _, test := range []struct {
		name      string
		args      []string
		wantFetch bool
		wantRound bool
		fetchErr  error
	}{
		{name: "offline PIN", args: []string{"--quiet", "--type", "pin", "--length", "6"}},
		{name: "quantum PIN", args: []string{"--quantum", "--type", "pin", "--length", "6"}, wantFetch: true, wantRound: true},
		{name: "quiet quantum PIN", args: []string{"--quantum", "--quiet", "--type", "pin", "--length", "6"}, wantFetch: true},
		{name: "quantum failure", args: []string{"--quantum"}, wantFetch: true, fetchErr: fetchError},
	} {
		t.Run(test.name, func(t *testing.T) {
			fetchCount := 0
			root := newRootCommand(func(context.Context) (curby.Pulse, error) {
				fetchCount++
				return curby.Pulse{Round: 42, Timestamp: time.Unix(0, 0), Value: [64]byte{1}}, test.fetchErr
			})

			var stdout, stderr bytes.Buffer
			root.SetOut(&stdout)
			root.SetErr(&stderr)
			root.SetArgs(test.args)

			err := root.Execute()

			if fetchCount > 1 || (fetchCount == 1) != test.wantFetch {
				t.Fatalf("unexpected beacon fetch count: %d", fetchCount)
			}
			if !errors.Is(err, test.fetchErr) {
				t.Fatalf("unexpected command error: %v", err)
			}
			if test.fetchErr != nil {
				if stdout.Len() != 0 {
					t.Fatal("command wrote to stdout after the beacon failed")
				}
				return
			}

			pin, newline := strings.CutSuffix(stdout.String(), "\n")
			if !newline || len(pin) != 6 || strings.Trim(pin, "0123456789") != "" {
				t.Fatal("stdout must contain exactly one six-digit PIN")
			}

			if test.wantRound {
				if !strings.Contains(stderr.String(), "CURBy quantum round 42 (1970-01-01T00:00:00Z)") ||
					!strings.Contains(stderr.String(), "Entropy upper bound:") {
					t.Fatalf("unexpected diagnostics: %q", stderr.String())
				}
			} else if stderr.Len() != 0 {
				t.Fatalf("quiet command wrote diagnostics: %q", stderr.String())
			}
		})
	}
}

func TestQuantumRejectsInvalidInputBeforeFetch(t *testing.T) {
	for _, test := range []struct {
		name string
		args []string
		want string
	}{
		{name: "zero length", args: []string{"--length", "0"}, want: "length must be greater than 0"},
		{name: "short PIN", args: []string{"--type", "pin", "--length", "5"}, want: "length must be >= 6"},
		{name: "long password", args: []string{"--length", "4097"}, want: "length must be <= 4096"},
		{name: "empty alphabet", args: []string{"-wuds"}, want: "no characters available"},
		{name: "unknown type", args: []string{"--type", "pni"}, want: "unknown password type"},
		{name: "positional argument", args: []string{"extra"}, want: "unknown command"},
	} {
		t.Run(test.name, func(t *testing.T) {
			fetched := false
			root := newRootCommand(func(context.Context) (curby.Pulse, error) {
				fetched = true
				return curby.Pulse{}, errors.New("unexpected beacon fetch")
			})
			var stdout, stderr bytes.Buffer
			root.SetOut(&stdout)
			root.SetErr(&stderr)
			root.SetArgs(append([]string{"--quantum"}, test.args...))

			err := root.Execute()
			if fetched {
				t.Fatal("invalid input triggered a beacon fetch")
			}
			if err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("got error %v, want an error containing %q", err, test.want)
			}
			if stdout.Len() != 0 {
				t.Fatal("invalid input produced stdout")
			}
		})
	}
}

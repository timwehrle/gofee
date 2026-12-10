package cmd

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/spf13/cobra"
	"github.com/timwehrle/gofee/internal/curby"
	"github.com/timwehrle/gofee/pkg/gofee"
)

const (
	defaultLength          = 20
	defaultPassphraseWords = 8
)

// GoReleaser and Homebrew set version at link time.
var version = "dev"

type options struct {
	length         int
	excludeLowers  bool
	excludeUppers  bool
	excludeDigits  bool
	excludeSymbols bool
	passwordType   string
	quiet          bool
	quantum        bool
}

func newRootCommand(fetchPulse func(context.Context) (curby.Pulse, error)) *cobra.Command {
	var opts options

	root := &cobra.Command{
		Use:          "gofee",
		Version:      version,
		Short:        "Generate passwords with a configurable character set.",
		Example:      "  gofee --length 20 --exclude-lowers\n  gofee --type pin --length 6\n  gofee --type memorable\n  gofee --quantum",
		SilenceUsage: true,
		Args:         cobra.NoArgs,
		RunE: func(command *cobra.Command, _ []string) error {
			return opts.run(command, fetchPulse)
		},
	}

	flags := root.Flags()
	flags.BoolVarP(&opts.excludeLowers, "exclude-lowers", "w", false, "exclude lowercase letters")
	flags.BoolVarP(&opts.excludeUppers, "exclude-uppers", "u", false, "exclude uppercase letters")
	flags.BoolVarP(&opts.excludeDigits, "exclude-digits", "d", false, "exclude digits")
	flags.BoolVarP(&opts.excludeSymbols, "exclude-symbols", "s", false, "exclude symbols")
	flags.IntVarP(&opts.length, "length", "l", defaultLength,
		fmt.Sprintf("password length in characters or passphrase length in words (default %d for memorable)", defaultPassphraseWords))
	flags.StringVarP(&opts.passwordType, "type", "t", "", "generation mode: pin or memorable (word passphrase)")
	flags.BoolVarP(&opts.quiet, "quiet", "q", false, "print only the password")
	flags.BoolVar(&opts.quantum, "quantum", false, "mix a public CURBy quantum result with local randomness")

	return root
}

func (opts options) run(command *cobra.Command, fetchPulse func(context.Context) (curby.Pulse, error)) error {
	switch opts.passwordType {
	case "", "pin", "memorable":
	default:
		return fmt.Errorf("unknown password type %q (want pin or memorable)", opts.passwordType)
	}

	config := gofee.PasswordConfig{
		IncludeLowers:  !opts.excludeLowers,
		IncludeUppers:  !opts.excludeUppers,
		IncludeDigits:  !opts.excludeDigits,
		IncludeSymbols: !opts.excludeSymbols,
		Type:           opts.passwordType,
		RequireClasses: true,
		MinPINLength:   6,
		MinLength:      8,
		MaxLength:      4096,
	}

	length := opts.length
	memorable := opts.passwordType == "memorable"
	entropyLabel := "Entropy upper bound"
	var entropy float64
	var err error
	if memorable {
		if !command.Flags().Changed("length") {
			length = defaultPassphraseWords
		}
		entropy, err = gofee.PassphraseEntropy(length)
		if err != nil {
			return err
		}
		entropyLabel = "Entropy"
	} else if err := config.Validate(length); err != nil {
		return err
	}

	var pulse curby.Pulse
	var beacon *[64]byte
	if opts.quantum {
		pulse, err = fetchPulse(command.Context())
		if err != nil {
			return err
		}
		beacon = &pulse.Value
	}

	var password, charset string
	switch {
	case memorable:
		password, err = gofee.GeneratePassphrase(length, beacon)
	case beacon != nil:
		password, charset, err = gofee.GenerateWithBeacon(length, config, *beacon)
	default:
		password, charset, err = gofee.Generate(length, config)
	}
	if err != nil {
		return err
	}

	if !opts.quiet {
		if !memorable {
			entropy, err = gofee.CalculateEntropy(len(charset), length)
			if err != nil {
				return fmt.Errorf("calculate entropy: %w", err)
			}
		}

		if opts.quantum {
			fmt.Fprintf(command.ErrOrStderr(), "CURBy quantum round %d (%s)\n", pulse.Round, pulse.Timestamp.UTC().Format(time.RFC3339))
		}
		fmt.Fprintf(command.ErrOrStderr(), "%s: %.2f bits\n", entropyLabel, entropy)
	}

	if _, err := fmt.Fprintln(command.OutOrStdout(), password); err != nil {
		return fmt.Errorf("write password: %w", err)
	}

	return nil
}

// Execute runs the CLI and exits with a nonzero status on error.
func Execute() {
	client := &http.Client{Timeout: 5 * time.Second}
	root := newRootCommand(func(ctx context.Context) (curby.Pulse, error) {
		return curby.Latest(ctx, client)
	})

	if err := root.Execute(); err != nil {
		os.Exit(1)
	}
}

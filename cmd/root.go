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
	defaultLength = 20

	MAJOR = 0
	MINOR = 1
	PATCH = 0
)

// GoReleaser sets version from the release tag at link time.
var version string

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
	displayVersion := version
	if displayVersion == "" {
		displayVersion = fmt.Sprintf("%d.%d.%d", MAJOR, MINOR, PATCH)
	}

	root := &cobra.Command{
		Use:          "gofee",
		Version:      displayVersion,
		Short:        "Generate passwords with a configurable character set.",
		Example:      "  gofee --length 20 --exclude-lowers\n  gofee --type pin --length 6\n  gofee --quantum",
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
	flags.IntVarP(&opts.length, "length", "l", defaultLength, "length of the password")
	flags.StringVarP(&opts.passwordType, "type", "t", "", "type of password to generate (pin, memorable)")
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

	var password, charset string
	var err error
	var pulse curby.Pulse
	if opts.quantum {
		if err := config.Validate(opts.length); err != nil {
			return err
		}

		pulse, err = fetchPulse(command.Context())
		if err != nil {
			return err
		}
		password, charset, err = gofee.GenerateWithBeacon(opts.length, config, pulse.Value)
	} else {
		password, charset, err = gofee.Generate(opts.length, config)
	}
	if err != nil {
		return err
	}

	if !opts.quiet {
		entropy, err := gofee.CalculateEntropy(len(charset), opts.length)
		if err != nil {
			return fmt.Errorf("calculate entropy: %w", err)
		}

		if opts.quantum {
			fmt.Fprintf(command.ErrOrStderr(), "CURBy quantum round %d (%s)\n", pulse.Round, pulse.Timestamp.UTC().Format(time.RFC3339))
		}
		fmt.Fprintf(command.ErrOrStderr(), "Entropy upper bound: %.2f bits\n", entropy)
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

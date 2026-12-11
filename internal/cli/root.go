package cli

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/timwehrle/gofee/internal/generate"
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
}

func newRootCommand() *cobra.Command {
	var opts options

	root := &cobra.Command{
		Use:          "gofee",
		Version:      version,
		Short:        "Generate passwords, PINs, and passphrases offline.",
		Example:      "  gofee --length 20 --exclude-lowers\n  gofee --type pin --length 6\n  gofee --type memorable",
		SilenceUsage: true,
		Args:         cobra.NoArgs,
		RunE: func(command *cobra.Command, _ []string) error {
			return opts.run(command)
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

	return root
}

func (opts options) run(command *cobra.Command) error {
	length := opts.length
	entropyLabel := "Entropy upper bound"
	var secret, alphabet string
	var err error

	switch opts.passwordType {
	case "":
		secret, alphabet, err = generate.Password(length, generate.PasswordConfig{
			IncludeLowers:  !opts.excludeLowers,
			IncludeUppers:  !opts.excludeUppers,
			IncludeDigits:  !opts.excludeDigits,
			IncludeSymbols: !opts.excludeSymbols,
		})
	case "pin":
		secret, err = generate.PIN(length)
		alphabet = generate.Digits
		entropyLabel = "Entropy"
	case "memorable":
		if !command.Flags().Changed("length") {
			length = defaultPassphraseWords
		}
		secret, err = generate.Passphrase(length)
		entropyLabel = "Entropy"
	default:
		return fmt.Errorf("unknown password type %q (want pin or memorable)", opts.passwordType)
	}
	if err != nil {
		return err
	}

	if !opts.quiet {
		var entropy float64
		if opts.passwordType == "memorable" {
			entropy, err = generate.PassphraseEntropy(length)
		} else {
			entropy, err = generate.CalculateEntropy(len(alphabet), length)
		}
		if err != nil {
			return fmt.Errorf("calculate entropy: %w", err)
		}
		fmt.Fprintf(command.ErrOrStderr(), "%s: %.2f bits\n", entropyLabel, entropy)
	}

	if _, err := fmt.Fprintln(command.OutOrStdout(), secret); err != nil {
		return fmt.Errorf("write generated secret: %w", err)
	}

	return nil
}

// Execute runs the CLI and exits with a nonzero status on error.
func Execute() {
	root := newRootCommand()

	if err := root.Execute(); err != nil {
		os.Exit(1)
	}
}

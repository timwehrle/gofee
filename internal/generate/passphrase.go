package generate

import (
	"crypto/rand"
	_ "embed"
	"fmt"
	"io"
	"math/big"
	"strings"
)

// EFF's short word list includes a dice-roll index before each word.
//
//go:embed eff_short_wordlist.txt
var effWordList string

var passphraseWords = func() []string {
	fields := strings.Fields(effWordList)
	words := make([]string, 0, len(fields)/2)
	for i := 1; i < len(fields); i += 2 {
		// Reserve hyphens for word boundaries.
		if !strings.Contains(fields[i], "-") {
			words = append(words, fields[i])
		}
	}

	return words
}()

const (
	minPassphraseWords = 8
	maxPassphraseWords = 64
)

// PassphraseEntropy returns the entropy in bits of a passphrase with wordCount words.
func PassphraseEntropy(wordCount int) (float64, error) {
	if wordCount < minPassphraseWords || wordCount > maxPassphraseWords {
		return 0, fmt.Errorf("passphrase length must be %d to %d words", minPassphraseWords, maxPassphraseWords)
	}

	return CalculateEntropy(len(passphraseWords), wordCount)
}

// Passphrase draws independent words from the EFF short word list and joins them with hyphens.
func Passphrase(wordCount int) (string, error) {
	return generatePassphrase(wordCount, rand.Reader)
}

func generatePassphrase(wordCount int, random io.Reader) (string, error) {
	if _, err := PassphraseEntropy(wordCount); err != nil {
		return "", err
	}

	words := make([]string, wordCount)
	bound := big.NewInt(int64(len(passphraseWords)))
	for i := range words {
		index, err := rand.Int(random, bound)
		if err != nil {
			return "", fmt.Errorf("select random word: %w", err)
		}
		words[i] = passphraseWords[index.Int64()]
	}

	return strings.Join(words, "-"), nil
}

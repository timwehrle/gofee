package generate

import (
	"bytes"
	"strings"
	"testing"
)

func TestPassphraseWordList(t *testing.T) {
	const wantCount = 1295
	if len(passphraseWords) != wantCount {
		t.Fatalf("got %d words, want %d", len(passphraseWords), wantCount)
	}

	seen := make(map[string]bool, wantCount)
	for _, word := range passphraseWords {
		if len(word) < 3 || len(word) > 5 || strings.Trim(word, "abcdefghijklmnopqrstuvwxyz") != "" {
			t.Fatalf("invalid passphrase word %q", word)
		}
		if seen[word] {
			t.Fatalf("duplicate word %q", word)
		}
		seen[word] = true
	}
}

func TestGeneratePassphraseSamplesWordsWithReplacement(t *testing.T) {
	random := bytes.NewReader([]byte{
		0x07, 0xff, // Outside the word list and rejected.
		0x00, 0x00,
		0x00, 0x01,
		0x00, 0x00,
		0x00, 0x02,
		0x00, 0x03,
		0x00, 0x04,
		0x00, 0x05,
		0x00, 0x06,
	})

	got, err := generatePassphrase(8, random)
	if err != nil {
		t.Fatal(err)
	}
	want := strings.Join([]string{
		passphraseWords[0],
		passphraseWords[1],
		passphraseWords[0],
		passphraseWords[2],
		passphraseWords[3],
		passphraseWords[4],
		passphraseWords[5],
		passphraseWords[6],
	}, "-")
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

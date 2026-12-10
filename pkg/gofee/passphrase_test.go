package gofee

import (
	"bytes"
	"strings"
	"testing"
)

func TestPassphraseWordList(t *testing.T) {
	const wantCount = 7776
	if len(passphraseWords) != wantCount {
		t.Fatalf("got %d words, want %d", len(passphraseWords), wantCount)
	}

	seen := make(map[string]bool, wantCount)
	for _, word := range passphraseWords {
		if seen[word] {
			t.Fatalf("duplicate word %q", word)
		}
		seen[word] = true
	}
}

func TestGeneratePassphraseSamplesWordsWithReplacement(t *testing.T) {
	random := bytes.NewReader([]byte{
		0x1f, 0xff, // Outside the word list and rejected.
		0x00, 0x00,
		0x00, 0x01,
		0x00, 0x00,
		0x00, 0x02,
		0x00, 0x03,
		0x00, 0x04,
	})

	got, err := generatePassphrase(6, random)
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
	}, " ")
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

package gofee

import (
	"crypto/rand"
	"fmt"
	"io"
	"math/big"
)

// fillFromCharset fills out with independent draws from a nonempty alphabet.
func fillFromCharset(random io.Reader, out []byte, charset string) error {
	bound := big.NewInt(int64(len(charset)))
	for i := range out {
		index, err := rand.Int(random, bound)
		if err != nil {
			return fmt.Errorf("select random character: %w", err)
		}
		out[i] = charset[index.Int64()]
	}

	return nil
}

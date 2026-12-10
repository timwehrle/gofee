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

func secureShuffle(random io.Reader, buf []byte) error {
	for i := len(buf) - 1; i > 0; i-- {
		n, err := rand.Int(random, big.NewInt(int64(i+1)))
		if err != nil {
			return fmt.Errorf("rng failure during shuffle: %w", err)
		}

		j := int(n.Int64())
		buf[i], buf[j] = buf[j], buf[i]
	}

	return nil
}

package generate

import (
	"errors"
	"math"
)

// CalculateEntropy returns the entropy in bits for independent, uniform
// draws from an alphabet of charsetSize characters.
func CalculateEntropy(charsetSize, passwordLength int) (float64, error) {
	if charsetSize <= 0 {
		return 0, errors.New("charset size must be greater than 0")
	}
	if passwordLength <= 0 {
		return 0, errors.New("password length must be greater than 0")
	}

	return float64(passwordLength) * math.Log2(float64(charsetSize)), nil
}

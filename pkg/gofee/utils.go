package gofee

// Contains reports whether set contains char.
func Contains(set string, char rune) bool {
	for _, c := range set {
		if c == char {
			return true
		}
	}

	return false
}

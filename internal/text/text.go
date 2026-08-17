package text

// Truncate returns the prefix of s containing at most n runes.
// It cuts on rune boundaries so the result is always valid UTF-8,
// even when n lands in the middle of a multi-byte rune (e.g. CJK text).
func Truncate(s string, n int) string {
	if n <= 0 {
		return ""
	}
	var count int
	for i := range s {
		if count == n {
			return s[:i]
		}
		count++
	}
	return s
}

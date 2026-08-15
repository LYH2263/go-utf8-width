
package text

import "unicode/utf8"

func Truncate(s string, n int) string {
	if n <= 0 {
		return ""
	}
	i := 0
	for pos := 0; pos < len(s); {
		_, size := utf8.DecodeRuneInString(s[pos:])
		if i+1 > n {
			return s[:pos]
		}
		pos += size
		i++
	}
	return s
}

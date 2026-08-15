
package text

import (
	"testing"
	"unicode/utf8"
)

func TestTruncateUTF8(t *testing.T) {
	out := Truncate("你好世界", 2)
	if !utf8.ValidString(out) {
		t.Fatalf("invalid utf8 %q", out)
	}
	if utf8.RuneCountInString(out) != 2 {
		t.Fatalf("got %q", out)
	}
}

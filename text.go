package persian

import "strings"

// Zero-width control characters that shape Persian words.
const (
	// ZWNJ is the zero-width non-joiner, U+200C. Persian uses it to separate
	// the parts of a compound word without letting them join visually, as in
	// "می‌روم".
	ZWNJ = "\u200C"
	// ZWJ is the zero-width joiner, U+200D. It forces a joining form where the
	// letters would otherwise stand apart.
	ZWJ = "\u200D"
)

// Reverse returns s with its runes in reverse order. Combining marks are moved
// along with the rest, so reversing decomposed text is not visually lossless.
func Reverse(s string) string {
	runes := []rune(s)
	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		runes[i], runes[j] = runes[j], runes[i]
	}
	return string(runes)
}

// CheckIsEnglish reports whether text is made up exclusively of ASCII letters.
// Digits, spaces and punctuation all make it report false; the empty string
// reports true.
func CheckIsEnglish(text string) bool {
	for _, r := range text {
		if (r < 'a' || r > 'z') && (r < 'A' || r > 'Z') {
			return false
		}
	}
	return true
}

// keepRunes returns the runes of text for which allow reports true, in order.
func keepRunes(text string, allow func(rune) bool) string {
	var b strings.Builder
	b.Grow(len(text))
	for _, r := range text {
		if allow(r) {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// replacerFor builds a [strings.Replacer] from an ordered table of pairs. When
// reverse is true the pairs are flipped, which is how the two directions of a
// keyboard layout are derived from a single table.
func replacerFor(pairs [][2]string, reverse bool) *strings.Replacer {
	flat := make([]string, 0, len(pairs)*2)
	for _, p := range pairs {
		if reverse {
			flat = append(flat, p[1], p[0])
		} else {
			flat = append(flat, p[0], p[1])
		}
	}
	return strings.NewReplacer(flat...)
}

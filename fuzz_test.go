package persian

import (
	"strings"
	"testing"
	"unicode/utf8"
)

var fuzzSeeds = []string{
	"",
	"سلام",
	"123salam456",
	"۱۲۳",
	"٠١٢٣٤٥٦٧٨٩",
	"علي\u200Cرضا",
	"مبلغ ۱۲۳۴۵۶۷ ریال",
	"sghl o,fd ?",
	"\x00\xff",
}

func addFuzzSeeds(f *testing.F) {
	f.Helper()
	for _, seed := range fuzzSeeds {
		f.Add(seed)
	}
}

// FuzzToEnglishDigits checks that no Persian or Arabic-Indic digit survives the
// conversion, and that nothing else about the string changes length in runes.
func FuzzToEnglishDigits(f *testing.F) {
	addFuzzSeeds(f)
	f.Fuzz(func(t *testing.T, in string) {
		out := ToEnglishDigits(in)

		if strings.ContainsAny(out, PersianDigits+ArabicDigits) {
			t.Fatalf("ToEnglishDigits(%q) = %q still contains non-ASCII digits", in, out)
		}
		if got, want := utf8.RuneCountInString(out), utf8.RuneCountInString(in); got != want {
			t.Fatalf("ToEnglishDigits(%q) changed the rune count: %d, want %d", in, got, want)
		}
	})
}

// FuzzDigitRoundTrip checks that converting to Persian digits and back is
// lossless for any input.
func FuzzDigitRoundTrip(f *testing.F) {
	addFuzzSeeds(f)
	f.Fuzz(func(t *testing.T, in string) {
		// Start from a string with no Persian or Arabic digits, so the round
		// trip is expected to be exact.
		base := ToEnglishDigits(in)
		if got := ToEnglishDigits(ToPersianDigits(base)); got != base {
			t.Fatalf("round trip of %q produced %q", base, got)
		}
	})
}

// FuzzOnlyNumbers checks that the filters only ever remove runes.
func FuzzOnlyNumbers(f *testing.F) {
	addFuzzSeeds(f)
	f.Fuzz(func(t *testing.T, in string) {
		for name, fn := range map[string]func(string) string{
			"OnlyEnglishNumbers": OnlyEnglishNumbers,
			"OnlyPersianNumbers": OnlyPersianNumbers,
			"OnlyNumbers":        OnlyNumbers,
			"OnlyPersianAlpha":   OnlyPersianAlpha,
		} {
			out := fn(in)
			if !isSubsequence(out, in) {
				t.Fatalf("%s(%q) = %q is not a subsequence of the input", name, in, out)
			}
		}
	})
}

// FuzzNormalize checks that normalizing twice is the same as normalizing once,
// which is what lets callers normalize at write time and at query time.
func FuzzNormalize(f *testing.F) {
	addFuzzSeeds(f)
	f.Fuzz(func(t *testing.T, in string) {
		once := Normalize(in)
		if twice := Normalize(once); twice != once {
			t.Fatalf("Normalize(%q) is not idempotent: %q then %q", in, once, twice)
		}
	})
}

// FuzzCurrency checks that formatting an amount never invents or loses digits.
func FuzzCurrency(f *testing.F) {
	addFuzzSeeds(f)
	f.Fuzz(func(t *testing.T, in string) {
		out := Currency(in)

		want := ToPersianDigits(OnlyNumbers(in))
		got := strings.ReplaceAll(out, ThousandsSeparator, "")
		if got != want {
			t.Fatalf("Currency(%q) = %q; digits %q, want %q", in, out, got, want)
		}
	})
}

// isSubsequence reports whether the runes of sub appear in s in the same order.
func isSubsequence(sub, s string) bool {
	rest := s
	for _, r := range sub {
		i := strings.IndexRune(rest, r)
		if i < 0 {
			return false
		}
		rest = rest[i+len(string(r)):]
	}
	return true
}

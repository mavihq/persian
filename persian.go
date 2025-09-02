package persian

import (
	"fmt"
	"math"
	"regexp"
	"strings"
)

// ToPersianDigits Converts all English digits in the string to Persian digits.
func ToPersianDigits(text string) string {
	return strings.NewReplacer(
		"0", "۰",
		"1", "۱",
		"2", "۲",
		"3", "۳",
		"4", "۴",
		"5", "۵",
		"6", "۶",
		"7", "۷",
		"8", "۸",
		"9", "۹",
	).Replace(text)
}

// ToPersianDigitsFromInt Converts integer value to string with Persian digits.
func ToPersianDigitsFromInt(value int) string {
	return ToPersianDigits(fmt.Sprintf("%d", value))
}

// ToEnglishDigits Converts all Persian digits in the string to English digits.
func ToEnglishDigits(text string) string {
	return strings.NewReplacer(
		"۰", "0",
		"۱", "1",
		"۲", "2",
		"۳", "3",
		"۴", "4",
		"۵", "5",
		"۶", "6",
		"۷", "7",
		"۸", "8",
		"۹", "9",
		// Arabic Number
		"٠", "0",
		"١", "1",
		"٢", "2",
		"٣", "3",
		"٤", "4",
		"٥", "5",
		"٦", "6",
		"٧", "7",
		"٨", "8",
		"٩", "9",
	).Replace(text)
}

// OnlyEnglishNumbers extracts only English digits from string.
func OnlyEnglishNumbers(text string) string {
	re := regexp.MustCompile("[^0-9.]")
	return re.ReplaceAllLiteralString(text, "")
}

// OnlyPersianNumbers extracts only Persian digits from string.
func OnlyPersianNumbers(text string) string {
	re := regexp.MustCompile("[^۰-۹.]")
	return re.ReplaceAllLiteralString(text, "")
}

// OnlyNumbers extracts only digits from string.
func OnlyNumbers(text string) string {
	re := regexp.MustCompile("[^۰-۹0-9.]")
	return re.ReplaceAllLiteralString(text, "")
}

// OnlyPersianAlpha extracts only persian alphabetes from string.
func OnlyPersianAlpha(text string) string {
	re := regexp.MustCompile("[^\u0600-\u06FF.]")
	return re.ReplaceAllLiteralString(text, "")
}

// SwitchToPersianKey converts English chars to their equivalent Persian char on keyboard.
func SwitchToPersianKey(text string) string {
	return strings.NewReplacer(
		"q", "ض",
		"w", "ص",
		"e", "ث",
		"r", "ق",
		"t", "ف",
		"y", "غ",
		"u", "ع",
		"i", "ه",
		"o", "خ",
		"p", "ح",
		"\\[", "ج",
		"\\]", "چ",
		"a", "ش",
		"s", "س",
		"d", "ی",
		"f", "ب",
		"g", "ل",
		"h", "ا",
		"j", "ت",
		"k", "ن",
		"l", "م",
		";", "ک",
		"'", "گ",
		"z", "ظ",
		"x", "ط",
		"c", "ز",
		"v", "ر",
		"b", "ذ",
		"n", "د",
		"m", "پ",
		",", "و",
		"?", "؟",
	).Replace(text)
}

// SwitchToEnglishKey converts Persian chars to their equivalent English char on keyboard.
func SwitchToEnglishKey(text string) string {
	return strings.NewReplacer(
		"ض", "q",
		"ص", "w",
		"ث", "e",
		"ق", "r",
		"ف", "t",
		"غ", "y",
		"ع", "u",
		"ه", "i",
		"خ", "o",
		"ح", "p",
		"ج", "\\[",
		"چ", "\\]",
		"ش", "a",
		"س", "s",
		"ی", "d",
		"ب", "f",
		"ل", "g",
		"ا", "h",
		"ت", "j",
		"ن", "k",
		"م", "l",
		"ک", ";",
		"گ", "'",
		"ظ", "z",
		"ط", "x",
		"ز", "c",
		"ر", "v",
		"ذ", "b",
		"د", "n",
		"پ", "m",
		"و", ",",
		"؟", "?",
	).Replace(text)
}

// FixArabic used for converting Arabic characters to Persian.
func FixArabic(text string) string {
	return strings.NewReplacer(
		"ي", "ی",
		"ك", "ک",
		"دِ", "د",
		"بِ", "ب",
		"زِ", "ز",
		"ذِ", "ذ",
		"ِشِ", "ش",
		"ِسِ", "س",
		"ى", "ی",
	).Replace(text)
}

// Normalize used for Normalize Persian for sort and equality check.
// TODO: Complete list according to Persian Collation
func Normalize(text string) string {
	return strings.NewReplacer(
		"ي", "ی",
		"ك", "ک",
		"دِ", "د",
		"بِ", "ب",
		"زِ", "ز",
		"ذِ", "ذ",
		"ِشِ", "ش",
		"ِسِ", "س",
		"‍", " ",
		"‌", " ",
		"ى", "ی",
		"ٱ", "ا",
		"آ", "ا",
		"ء", "ا",
		"ئ", "ی",
		"أ", "ا",
		"ة", "ه",
	).Replace(text)
}

// Reverse reverses the given string.
func Reverse(s string) string {
	runes := []rune(s)
	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		runes[i], runes[j] = runes[j], runes[i]
	}
	return string(runes)
}

// Currency formats number to Persian currency style.
func Currency(amount string) string {
	countThrees := 0
	out := ""
	_amount := []rune(OnlyNumbers(amount))
	for i := len(_amount) - 1; i >= 0; i-- {
		if countThrees == 3 {
			out += "،" + string(_amount[i])
			countThrees = 1
		} else {
			out += string(_amount[i])
			countThrees++
		}
	}
	return ToPersianDigits(Reverse(out))
}

// Toman formats number to Persian currency style with تومان postfix.
func Toman(amount string) string {
	return Currency(amount) + " تومان"
}

// Rial  formats number to Persian currency style with ﷼ postfix.
func Rial(amount string) string {
	return Currency(amount) + " ﷼"
}

func CheckIsEnglish(text string) bool {
	for _, r := range text {
		if (r < 'a' || r > 'z') && (r < 'A' || r > 'Z') {
			return false
		}
	}
	return true
}

// SortPersian can be passed to slices.SortStableFunc for correctly sorting persian strings, it also supports strings with multiple languages
func SortPersian(a, b string) int {
	var persianRuneOrder map[rune]int = map[rune]int{
		'ا': 1,
		'ب': 2,
		'پ': 3,
		'ت': 4,
		'ث': 5,
		'ج': 6,
		'چ': 7,
		'ح': 8,
		'خ': 9,
		'د': 10,
		'ذ': 11,
		'ر': 12,
		'ز': 13,
		'ژ': 14,
		'س': 15,
		'ش': 16,
		'ص': 17,
		'ض': 18,
		'ط': 19,
		'ظ': 20,
		'ع': 21,
		'غ': 22,
		'ف': 23,
		'ق': 24,
		'ک': 25,
		'گ': 26,
		'ل': 27,
		'م': 28,
		'ن': 29,
		'و': 30,
		'ه': 31,
		'ی': 32,
	}

	a = FixArabic(a)
	b = FixArabic(b)

	for i := 0; i < int(math.Min(float64(len(a)), float64(len(b)))); i++ {
		if a[i] == b[i] {
			continue
		}

		aRune, ok := persianRuneOrder[rune(a[i])]
		if !ok {
			aRune = int(a[i])
		}

		bRune, ok := persianRuneOrder[rune(b[i])]
		if !ok {
			bRune = int(a[i])
		}

		if aRune < bRune {
			return -1
		}
		return 1
	}

	return 1
}

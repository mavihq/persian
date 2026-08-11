package persian

// arabicToPersian folds Arabic characters onto the Persian character they are
// habitually mistaken for. The Arabic yeh and kaf are by far the most common:
// they are visually identical to the Persian ones in most fonts, so text
// copied from Arabic keyboards and older systems mixes them freely, and a
// naive string comparison then says "علي" != "علی".
var arabicToPersian = [][2]string{
	{"ي", "ی"}, // Arabic yeh          U+064A -> Persian yeh   U+06CC
	{"ى", "ی"}, // Arabic alef maksura U+0649 -> Persian yeh   U+06CC
	{"ك", "ک"}, // Arabic kaf          U+0643 -> Persian keheh U+06A9
	// Letters carrying a stray kasra.
	{"دِ", "د"},
	{"بِ", "ب"},
	{"زِ", "ز"},
	{"ذِ", "ذ"},
	{"ِشِ", "ش"},
	{"ِسِ", "س"},
}

// normalizeExtra is applied on top of [arabicToPersian] by [Normalize]. These
// rules lose information on purpose: they collapse characters that a reader
// treats as the same letter, so that sorting, searching and equality checks
// behave the way a Persian speaker expects.
var normalizeExtra = [][2]string{
	{ZWJ, " "},
	{ZWNJ, " "},
	{"ٱ", "ا"}, // alef wasla
	{"آ", "ا"}, // alef with madda
	{"أ", "ا"}, // alef with hamza above
	{"ء", "ا"}, // hamza
	{"ئ", "ی"}, // yeh with hamza above
	{"ة", "ه"}, // teh marbuta
}

var (
	fixArabicReplacer = replacerFor(arabicToPersian, false)
	normalizeReplacer = replacerFor(concatPairs(arabicToPersian, normalizeExtra), false)
)

func concatPairs(tables ...[][2]string) [][2]string {
	var all [][2]string
	for _, t := range tables {
		all = append(all, t...)
	}
	return all
}

// FixArabic replaces the Arabic characters in text with their Persian
// equivalents. It is a conservative, meaning-preserving cleanup: use it on
// anything you are about to store.
func FixArabic(text string) string {
	return fixArabicReplacer.Replace(text)
}

// Normalize prepares text for comparison, sorting and indexing. On top of
// everything [FixArabic] does, it folds the alef and hamza variants onto plain
// alef, teh marbuta onto heh, and turns zero-width joiners into spaces.
//
// The result is meant to be compared, not displayed: "می‌روم" normalizes to
// "می روم". Keep the original around for showing back to the user.
func Normalize(text string) string {
	return normalizeReplacer.Replace(text)
}

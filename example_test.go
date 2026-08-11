package persian_test

import (
	"fmt"
	"sort"

	"github.com/amiranmanesh/persian"
)

func ExampleToPersianDigits() {
	fmt.Println(persian.ToPersianDigits("123salam456"))
	// Output: ۱۲۳salam۴۵۶
}

func ExampleToPersianDigitsFromInt() {
	fmt.Println(persian.ToPersianDigitsFromInt(1402))
	// Output: ۱۴۰۲
}

func ExampleToEnglishDigits() {
	// Persian and Arabic-Indic digits are both accepted.
	fmt.Println(persian.ToEnglishDigits("۰۹۱۲٣٤٥٦٧٨٩"))
	// Output: 09123456789
}

func ExampleOnlyEnglishNumbers() {
	fmt.Println(persian.OnlyEnglishNumbers("شماره: 0912-345-6789"))
	// Output: 09123456789
}

func ExampleOnlyPersianAlpha() {
	fmt.Println(persian.OnlyPersianAlpha("123456شاهینshaahin"))
	// Output: شاهین
}

func ExampleCurrency() {
	fmt.Println(persian.Currency("1234567"))
	// Output: ۱،۲۳۴،۵۶۷
}

func ExampleToman() {
	fmt.Println(persian.Toman("1234567"))
	// Output: ۱،۲۳۴،۵۶۷ تومان
}

func ExampleRial() {
	fmt.Println(persian.Rial("1234567"))
	// Output: ۱،۲۳۴،۵۶۷ ﷼
}

func ExampleFixArabic() {
	// The Arabic yeh and kaf are replaced by their Persian counterparts.
	fmt.Println(persian.FixArabic("علي كريم"))
	// Output: علی کریم
}

func ExampleNormalize() {
	// Normalize is what makes two spellings of the same name compare equal.
	a := persian.Normalize("علي\u200Cرضا")
	b := persian.Normalize("علی رضا")
	fmt.Println(a == b)
	// Output: true
}

func ExampleSwitchToPersianKey() {
	fmt.Println(persian.SwitchToPersianKey("sghl o,fd ?"))
	// Output: سلام خوبی ؟
}

func ExampleSwitchToEnglishKey() {
	fmt.Println(persian.SwitchToEnglishKey("اثغ صاشفس عح ؟"))
	// Output: hey whats up ?
}

func ExampleFinglish() {
	fmt.Println(persian.Finglish("سلام"))
	// Output: salam
}

func ExampleReverse() {
	fmt.Println(persian.Reverse("سلام"))
	// Output: مالس
}

func ExampleCheckIsEnglish() {
	fmt.Println(persian.CheckIsEnglish("ali"), persian.CheckIsEnglish("علی"))
	// Output: true false
}

// Normalizing before sorting keeps names that differ only in their Arabic or
// Persian spelling next to each other.
func Example_sortingNames() {
	names := []string{"مريم", "احمد", "علي", "زهرا"}

	sort.Slice(names, func(i, j int) bool {
		return persian.Normalize(names[i]) < persian.Normalize(names[j])
	})

	fmt.Println(names)
	// Output: [احمد زهرا علي مريم]
}

package persian

import "testing"

func Test_toPersianDigits(t *testing.T) {
	str := "123salam456"
	if got, want := ToPersianDigits(str), "۱۲۳salam۴۵۶"; got != want {
		t.Errorf("ToPersianDigits(%q) = %q, want %q", str, got, want)
	}
}

func Test_toPersianDigitsFromInt(t *testing.T) {
	value := 123
	if got, want := ToPersianDigitsFromInt(value), "۱۲۳"; got != want {
		t.Errorf("ToPersianDigitsFromInt(%d) = %q, want %q", value, got, want)
	}
}

func Test_toEnglishDigits(t *testing.T) {
	str := "۱۲۳salam۴۵۶"
	if got, want := ToEnglishDigits(str), "123salam456"; got != want {
		t.Errorf("ToEnglishDigits(%q) = %q, want %q", str, got, want)
	}
}

func Test_onlyEnglishNumbers(t *testing.T) {
	value := "salam123hello456۱۲۳سلام۴۵۶"
	if got, want := OnlyEnglishNumbers(value), "123456"; got != want {
		t.Errorf("OnlyEnglishNumbers(%q) = %q, want %q", value, got, want)
	}
}

func Test_onlyPersianNumbers(t *testing.T) {
	value := "salam123hello456۱۲۳سلام۴۵۶"
	if got, want := OnlyPersianNumbers(value), "۱۲۳۴۵۶"; got != want {
		t.Errorf("OnlyPersianNumbers(%q) = %q, want %q", value, got, want)
	}
}

func Test_switchToPersianKey(t *testing.T) {
	value := "sghl o,fd ? o,fl llk,k"
	if got, want := SwitchToPersianKey(value), "سلام خوبی ؟ خوبم ممنون"; got != want {
		t.Errorf("SwitchToPersianKey(%q) = %q, want %q", value, got, want)
	}
}

func Test_switchToEnglishKey(t *testing.T) {
	value := "اثغ صاشفس عح ؟"
	if got, want := SwitchToEnglishKey(value), "hey whats up ?"; got != want {
		t.Errorf("SwitchToEnglishKey(%q) = %q, want %q", value, got, want)
	}
}

func Test_switchKeyBrackets(t *testing.T) {
	if got, want := SwitchToPersianKey("[]"), "جچ"; got != want {
		t.Errorf("SwitchToPersianKey(%q) = %q, want %q", "[]", got, want)
	}
	if got, want := SwitchToEnglishKey("جچ"), "[]"; got != want {
		t.Errorf("SwitchToEnglishKey(%q) = %q, want %q", "جچ", got, want)
	}
}

// Test_switchKeyRoundTrip checks that the layout table is a bijection, so a
// pair that does not invert cannot be added again.
func Test_switchKeyRoundTrip(t *testing.T) {
	for _, pair := range persianKeyboardLayout {
		english, persian := pair[0], pair[1]

		if got := SwitchToPersianKey(english); got != persian {
			t.Errorf("SwitchToPersianKey(%q) = %q, want %q", english, got, persian)
		}
		if got := SwitchToEnglishKey(persian); got != english {
			t.Errorf("SwitchToEnglishKey(%q) = %q, want %q", persian, got, english)
		}
	}
}

func Test_Currency(t *testing.T) {
	value := "123۴۵۶7"
	if got, want := Currency(value), "۱،۲۳۴،۵۶۷"; got != want {
		t.Errorf("Currency(%q) = %q, want %q", value, got, want)
	}
}

func Test_toman(t *testing.T) {
	value := "123۴۵۶7"
	if got, want := Toman(value), "۱،۲۳۴،۵۶۷ تومان"; got != want {
		t.Errorf("Toman(%q) = %q, want %q", value, got, want)
	}
}

func Test_rial(t *testing.T) {
	value := "123۴۵۶7"
	if got, want := Rial(value), "۱،۲۳۴،۵۶۷ ﷼"; got != want {
		t.Errorf("Rial(%q) = %q, want %q", value, got, want)
	}
}

func Test_fixArabic(t *testing.T) {
	value := "علي‌رضا"
	if got, want := FixArabic(value), "علی‌رضا"; got != want {
		t.Errorf("FixArabic(%q) = %q, want %q", value, got, want)
	}
}

func Test_checkIsEnglish(t *testing.T) {
	if got := CheckIsEnglish("علي"); got != false {
		t.Errorf("CheckIsEnglish(%q) = %v, want false", "علي", got)
	}
	if got := CheckIsEnglish("ali"); got != true {
		t.Errorf("CheckIsEnglish(%q) = %v, want true", "ali", got)
	}
}

func Test_onlyPersianAlpha(t *testing.T) {
	value := "123456شاهینshaahin"
	if got, want := OnlyPersianAlpha(value), "شاهین"; got != want {
		t.Errorf("OnlyPersianAlpha(%q) = %q, want %q", value, got, want)
	}
}

func Test_Normalize(t *testing.T) {
	value := "متن نا‌نرمال عربي و فارسی با عددهای ۱ و 1"
	want := "متن نا نرمال عربی و فارسی با عددهای ۱ و 1"
	if got := Normalize(value); got != want {
		t.Errorf("Normalize(%q) = %q, want %q", value, got, want)
	}
}

func Test_NormalizeStripsHarakat(t *testing.T) {
	cases := map[string]string{
		"سَلامِ گَرم": "سلام گرم", // fatha and kasra
		"سـلام":       "سلام",     // tatweel
		"بِِ":         "ب",        // a doubled mark
		"آب":          "اب",       // madda is a letter, not a mark
	}
	for value, want := range cases {
		if got := Normalize(value); got != want {
			t.Errorf("Normalize(%q) = %q, want %q", value, got, want)
		}
	}
}

// Test_NormalizeIsIdempotent guards the property callers rely on when they
// normalize once at write time and again at query time.
func Test_NormalizeIsIdempotent(t *testing.T) {
	values := []string{
		"متن نا‌نرمال عربي و فارسی",
		"سَلامِ گَرم",
		"بِِ",
		"آب أمير ٱحمد",
	}
	for _, value := range values {
		once := Normalize(value)
		if twice := Normalize(once); twice != once {
			t.Errorf("Normalize(%q) is not idempotent: %q then %q", value, once, twice)
		}
	}
}

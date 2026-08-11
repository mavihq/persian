<div align="center">

# persian

**ابزارهای کار با متن فارسی در Go — ارقام، یکسان‌سازی، مبلغ و چیدمان کیبورد.**

[![CI](https://github.com/amiranmanesh/persian/actions/workflows/ci.yml/badge.svg)](https://github.com/amiranmanesh/persian/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/amiranmanesh/persian.svg)](https://pkg.go.dev/github.com/amiranmanesh/persian)
[![Go Report Card](https://goreportcard.com/badge/github.com/amiranmanesh/persian)](https://goreportcard.com/report/github.com/amiranmanesh/persian)
[![Go version](https://img.shields.io/badge/go-%3E%3D1.22-00ADD8?logo=go&logoColor=white)](https://go.dev/dl/)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

[English](README.md)

</div>

---

<div dir="rtl">

متن فارسی معمولاً تمیز به دست برنامه نمی‌رسد. ارقام در سه بازهٔ یونیکد مختلف
می‌آیند، «ی» و «ک» همزادِ عربی دارند که در بیشتر فونت‌ها دقیقاً یکسان دیده
می‌شوند، نیم‌فاصله وسط کلمه‌ها پنهان می‌شود، و کاربر یک جمله را با چیدمان اشتباه
کیبورد تایپ می‌کند. هر کدام از این‌ها یک `==` سادهٔ درست را به باگ تبدیل می‌کند.

این پکیج مجموعهٔ کوچکی از توابع خالص است که هر کدام از این مشکل‌ها را حل می‌کند.

- **بدون وابستگی.** فقط کتابخانهٔ استاندارد.
- **بدون حالت.** هر تابع خروجی‌اش فقط به ورودی‌اش وابسته است و استفادهٔ همزمان
  از چند گوروتین امن است.
- **مبتنی بر rune.** هیچ‌جا رشته با ایندکس بایتی بریده نمی‌شود.
- **تست‌شده.** تست‌های جدولی، مثال‌های اجرایی، و fuzz برای نگه‌داشتن ثابت‌ها
  (خروجی `Normalize` idempotent است، فیلترها هیچ کاراکتری اضافه نمی‌کنند، و
  `Currency` رقمی از خودش نمی‌سازد).

## نصب

</div>

```sh
go get github.com/amiranmanesh/persian
```

<div dir="rtl">

نیازمند Go نسخهٔ ۱.۲۲ یا بالاتر.

## شروع سریع

</div>

```go
package main

import (
	"fmt"

	"github.com/amiranmanesh/persian"
)

func main() {
	// ارقام، از هر کدام از سه مجموعه که آمده باشند
	fmt.Println(persian.ToEnglishDigits("۰۹۱۲٣٤٥٦٧٨٩")) // 09123456789
	fmt.Println(persian.ToPersianDigitsFromInt(1402))    // ۱۴۰۲

	// مبلغ
	fmt.Println(persian.Toman("1234567")) // ۱،۲۳۴،۵۶۷ تومان

	// یک نام با دو املای مختلف، بعد از یکسان‌سازی برابر می‌شود
	fmt.Println(persian.Normalize("علي‌رضا") == persian.Normalize("علی رضا")) // true

	// تایپ‌شده با چیدمان اشتباه کیبورد
	fmt.Println(persian.SwitchToPersianKey("sghl")) // سلام
}
```

<div dir="rtl">

## خط فرمان

همان تبدیل‌ها به‌صورت یک فیلتر، برای تمیزکردن یک فایل یا بررسی یک رشته بدون
نوشتن برنامه.

</div>

```sh
go install github.com/amiranmanesh/persian/cmd/persian@latest
```

```sh
docker run --rm ghcr.io/amiranmanesh/persian normalize "علي كريم"
```

```console
$ persian normalize "مقالهٔ علي‌رضا"
مقاله علی رضا

$ persian currency -unit toman 1234567
۱،۲۳۴،۵۶۷ تومان

$ persian key-to-persian sghl o,fd
سلام خوبی

$ cat names.txt | persian normalize > keys.txt
```

<div dir="rtl">

ایمیج `FROM scratch` است — یک باینری استاتیک و هیچ چیز دیگر — و برای
`linux/amd64` و `linux/arm64` ساخته می‌شود. تگ‌هایش طبق قرارداد رجیستری `v`
ابتدایی را ندارند: `latest` و `1` و `1.4` و `1.4.0`.

فایل‌های اجرایی آمادهٔ Linux و macOS و Windows به هر
[ریلیز](https://github.com/amiranmanesh/persian/releases) پیوست شده‌اند، همراه
با `checksums.txt` برای بررسی درستی‌شان.
`persian --help` هر دوازده دستور را فهرست می‌کند. متن از آرگومان‌ها خوانده
می‌شود، و اگر آرگومانی نبود از ورودی استاندارد.

## توابع

مرجع کامل به همراه مثال‌های اجرایی: **[pkg.go.dev](https://pkg.go.dev/github.com/amiranmanesh/persian)**

### ارقام

| تابع | کار | مثال |
| --- | --- | --- |
| `ToPersianDigits` | رقم انگلیسی به فارسی | `"123salam456"` ← `"۱۲۳salam۴۵۶"` |
| `ToPersianDigitsFromInt` | قالب‌بندی عدد صحیح با ارقام فارسی | `1402` ← `"۱۴۰۲"` |
| `ToEnglishDigits` | رقم فارسی **و عربی** به انگلیسی | `"۱۲۳salam۴۵۶"` ← `"123salam456"` |
| `OnlyEnglishNumbers` | فقط رقم انگلیسی و `.` | `"شماره: 0912-345"` ← `"0912345"` |
| `OnlyPersianNumbers` | فقط رقم فارسی و `.` | `"salam۴۵۶"` ← `"۴۵۶"` |
| `OnlyNumbers` | هر دو مجموعهٔ رقم و `.` | `"a1ب۲"` ← `"1۲"` |
| `OnlyPersianAlpha` | فقط بازهٔ یونیکد عربی و `.` | `"123شاهینshaahin"` ← `"شاهین"` |

توجه کنید که `ToEnglishDigits` ارقام عربی `٠١٢٣٤٥٦٧٨٩` را هم مثل ارقام فارسی
`۰۱۲۳۴۵۶۷۸۹` می‌پذیرد. این‌ها کدپوینت‌های متفاوتی هستند که تقریباً یکسان دیده
می‌شوند و هر دو در ورودی فارسی پیدا می‌شوند.

### یکسان‌سازی

| تابع | کار | مثال |
| --- | --- | --- |
| `FixArabic` | حرف عربی به فارسی، حذف اِعراب | `"علي كريم"` ← `"علی کریم"` |
| `Normalize` | هر کاری که `FixArabic` می‌کند، به‌علاوهٔ یکسان‌سازی گونه‌های الف و همزه، تاء مربوطه، حذف همزهٔ ترکیبی، و تبدیل نیم‌فاصله به فاصله | `"مقالهٔ می‌روم"` ← `"مقاله می روم"` |

**کدام‌یک را می‌خواهید؟** `FixArabic` معنا را حفظ می‌کند؛ روی متنی اجرا کنید که
می‌خواهید ذخیره کنید. `Normalize` عمداً اطلاعات را از دست می‌دهد تا متن قابل
مقایسه، مرتب‌سازی و ایندکس شود؛ روی کلیدی اجرا کنید که با آن جست‌وجو می‌کنید و
اصلِ متن را برای نمایش نگه دارید.

`Normalize` مقاوم به تکرار (idempotent) است، پس یکسان‌سازی هنگام ذخیره و دوباره
هنگام جست‌وجو مشکلی ایجاد نمی‌کند.

</div>

```go
// اصل متن را ذخیره کن، شکل یکسان‌شده را ایندکس کن
type Article struct {
	Title       string // "مقالهٔ علي‌رضا"
	SearchTitle string // persian.Normalize(Title)
}
```

<div dir="rtl">

### مبلغ

| تابع | کار | مثال |
| --- | --- | --- |
| `Currency` | سه‌رقم سه‌رقم جداکردن، با ارقام فارسی | `"1234567"` ← `"۱،۲۳۴،۵۶۷"` |
| `Toman` | `Currency` به‌علاوهٔ واحد تومان | `"1234567"` ← `"۱،۲۳۴،۵۶۷ تومان"` |
| `Rial` | `Currency` به‌علاوهٔ نشان ریال | `"1234567"` ← `"۱،۲۳۴،۵۶۷ ﷼"` |

هر سه ابتدا هر چیزی جز رقم را دور می‌ریزند، پس `"1,234,567"` و `"1234567"` و
`"مبلغ ۱۲۳۴۵۶۷ ریال"` خروجی یکسانی می‌دهند.

### کیبورد و آوانویسی

| تابع | کار | مثال |
| --- | --- | --- |
| `SwitchToPersianKey` | خواندن متن انگار با چیدمان فارسی تایپ شده | `"sghl o,fd ?"` ← `"سلام خوبی ؟"` |
| `SwitchToEnglishKey` | عکس همان | `"اثغ صاشفس عح ؟"` ← `"hey whats up ?"` |
| `Finglish` | فینگلیش‌کردن متن فارسی | `"سلام"` ← `"salam"` |

`Finglish` یک تخمین است. فارسی بدون مصوت‌های کوتاه نوشته می‌شود، پس این مصوت‌ها
باید از روی جای هر حرف در کلمه حدس زده شوند و کلمه‌ای مثل «کرم» (kerm، karam،
kerem) یک جواب درست ندارد. برای اسلاگ و کمکِ جست‌وجو مناسب است، نه به‌عنوان یک
کدگذاری برگشت‌پذیر.

### توابع کمکی

| تابع | کار |
| --- | --- |
| `Reverse` | برعکس‌کردن رشته بر اساس rune |
| `CheckIsEnglish` | آیا متن فقط از حروف اَسکی تشکیل شده است |

### ثابت‌ها

`EnglishDigits` و `PersianDigits` و `ArabicDigits` سه مجموعهٔ رقم هستند.
`ZWNJ` و `ZWJ` همان نیم‌فاصله و اتصال‌دهندهٔ بی‌عرض‌اند. `ThousandsSeparator` و
`TomanSuffix` و `RialSuffix` چیزی هستند که توابع مبلغ به خروجی اضافه می‌کنند.

## کارایی

همهٔ جدول‌های جایگزینی و فیلترها یک‌بار هنگام بارگذاری پکیج ساخته می‌شوند، پس
هر فراخوانی فقط برای خروجی حافظه می‌گیرد. اندازه‌گیری روی یک لپ‌تاپ Apple M در
مقایسه با نسخهٔ ۱.۲:

| بنچمارک | نسخهٔ ۱.۲ | اکنون | |
| --- | --- | --- | --- |
| `ToPersianDigits` | ۱۰۰۳ ns، ۱۶ alloc | ۲۵۹ ns، ۲ alloc | **۳.۹ برابر سریع‌تر** |
| `OnlyNumbers` | ۲۴۵۰ ns، ۱۵ alloc | ۳۵۷ ns، ۱ alloc | **۶.۹ برابر سریع‌تر** |
| `Normalize` | ۱۷۹۶ ns، ۴۰ alloc | ۶۶۵ ns، ۴ alloc | **۲.۷ برابر سریع‌تر** |
| `Currency` | ۱۸۷۰ ns، ۴۶ alloc | ۱۸۴ ns، ۳ alloc | **۱۰ برابر سریع‌تر** |
| `Finglish` | ۲۱۱۵ ns، ۶۷ alloc | ۴۱۳ ns، ۱ alloc | **۵.۱ برابر سریع‌تر** |

خودتان با `make bench` اجرا کنید.

## توسعه

</div>

```sh
make check   # fmt و vet و lint و test — همان چیزی که CI اجرا می‌کند
make test    # go test -race -shuffle=on
make cover   # گزارش پوشش تست در مرورگر
make bench   # بنچمارک‌ها
make fuzz    # اجرای ۳۰ ثانیه‌ای هر هدف fuzz
make help    # فهرست همهٔ دستورها
```

<div dir="rtl">

## مشارکت

گزارش باگ همراه با متن فارسیِ دقیقی که اشتباه پردازش می‌شود، مفیدترین چیزی است
که می‌توانید بفرستید. [CONTRIBUTING.md](CONTRIBUTING.md) را ببینید.

## سرچشمه

این پکیج ادامهٔ [mavihq/persian](https://github.com/mavihq/persian) است که
`go.mod` ندارد و هیچ تگی که پروکسی ماژول Go ببیند رویش زده نشده. تنها چیزی که
عوض شده مسیر ایمپورت است؛ نام همهٔ توابع دست‌نخورده مانده و رفتارشان هم، جز دو
موردی که در [CHANGELOG](CHANGELOG.md) آمده، تغییری نکرده است.

## مجوز

[MIT](LICENSE) — حق نشر با نویسندگان و مشارکت‌کنندگان اصلی.

</div>

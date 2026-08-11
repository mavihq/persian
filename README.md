<div align="center">

# persian

**Persian (Farsi) text utilities for Go — digits, normalization, currency, keyboard layouts.**

[![CI](https://github.com/amiranmanesh/persian/actions/workflows/ci.yml/badge.svg)](https://github.com/amiranmanesh/persian/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/amiranmanesh/persian.svg)](https://pkg.go.dev/github.com/amiranmanesh/persian)
[![Go Report Card](https://goreportcard.com/badge/github.com/amiranmanesh/persian)](https://goreportcard.com/report/github.com/amiranmanesh/persian)
[![Go version](https://img.shields.io/badge/go-%3E%3D1.22-00ADD8?logo=go&logoColor=white)](https://go.dev/dl/)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

[فارسی](README.fa.md)

</div>

---

Persian text arrives from the real world in bad shape. The digits come in three
different Unicode ranges, the letters ی and ک have Arabic twins that look
identical, half-width joiners hide inside words, and users type whole sentences
with the wrong keyboard layout. Every one of those turns a simple `==` into a
bug.

This package is the small set of pure functions that fixes each of them.

- **No dependencies.** The standard library only.
- **No state.** Every function is a pure function of its input and safe for
  concurrent use.
- **Rune-correct.** Nothing here indexes into a string by byte.
- **Tested.** Table-driven tests, runnable examples and fuzz targets that hold
  the invariants (`Normalize` is idempotent, the filters never add a character,
  `Currency` never invents a digit).

## Install

```sh
go get github.com/amiranmanesh/persian
```

```go
import "github.com/amiranmanesh/persian"
```

Requires Go 1.22 or newer.

## Quick start

```go
package main

import (
	"fmt"

	"github.com/amiranmanesh/persian"
)

func main() {
	// Digits, in whichever of the three sets they arrived.
	fmt.Println(persian.ToEnglishDigits("۰۹۱۲٣٤٥٦٧٨٩")) // 09123456789
	fmt.Println(persian.ToPersianDigitsFromInt(1402))    // ۱۴۰۲

	// Money.
	fmt.Println(persian.Toman("1234567")) // ۱،۲۳۴،۵۶۷ تومان

	// The same name, spelled two ways, compares equal after normalizing.
	fmt.Println(persian.Normalize("علي‌رضا") == persian.Normalize("علی رضا")) // true

	// Typed with the wrong keyboard layout.
	fmt.Println(persian.SwitchToPersianKey("sghl")) // سلام
}
```

## Command line

The same transformations as a filter, for cleaning a file or checking a string
without writing a program.

```sh
go install github.com/amiranmanesh/persian/cmd/persian@latest
```

```sh
docker run --rm ghcr.io/amiranmanesh/persian normalize "علي كريم"
```

The image is `FROM scratch` — a static binary and nothing else — and is built
for `linux/amd64` and `linux/arm64`. Its tags follow the registry convention
and drop the leading `v`: `latest`, `1`, `1.4`, `1.4.0`.

Prebuilt binaries for Linux, macOS and Windows are attached to every
[release](https://github.com/amiranmanesh/persian/releases), with a
`checksums.txt` to verify them.

```console
$ persian normalize "مقالهٔ علي‌رضا"
مقاله علی رضا

$ persian currency -unit toman 1234567
۱،۲۳۴،۵۶۷ تومان

$ persian key-to-persian sghl o,fd
سلام خوبی

$ cat names.txt | persian normalize > keys.txt

$ persian is-english "$name" && echo "latin"   # exits 1 when it is not
```

`persian --help` lists all twelve commands. Text comes from the arguments, or
from standard input when there are none.

## API

Full reference with runnable examples: **[pkg.go.dev](https://pkg.go.dev/github.com/amiranmanesh/persian)**.

### Digits

| Function | Does | Example |
| --- | --- | --- |
| `ToPersianDigits(string) string` | ASCII digits to Persian | `"123salam456"` → `"۱۲۳salam۴۵۶"` |
| `ToPersianDigitsFromInt(int) string` | Format an integer in Persian digits | `1402` → `"۱۴۰۲"` |
| `ToEnglishDigits(string) string` | Persian **and** Arabic-Indic digits to ASCII | `"۱۲۳salam۴۵۶"` → `"123salam456"` |
| `OnlyEnglishNumbers(string) string` | Keep ASCII digits and `.` | `"شماره: 0912-345"` → `"0912345"` |
| `OnlyPersianNumbers(string) string` | Keep Persian digits and `.` | `"salam۴۵۶"` → `"۴۵۶"` |
| `OnlyNumbers(string) string` | Keep both digit sets and `.` | `"a1ب۲"` → `"1۲"` |
| `OnlyPersianAlpha(string) string` | Keep the Arabic Unicode block and `.` | `"123شاهینshaahin"` → `"شاهین"` |

Note that `ToEnglishDigits` accepts the Arabic-Indic digits `٠١٢٣٤٥٦٧٨٩` as well
as the Persian `۰۱۲۳۴۵۶۷۸۹`. They are different code points that look nearly
identical, and both end up in Persian input.

### Normalization

| Function | Does | Example |
| --- | --- | --- |
| `FixArabic(string) string` | Arabic letters to Persian, strips vocalization marks | `"علي كريم"` → `"علی کریم"` |
| `Normalize(string) string` | Everything `FixArabic` does, plus folds alef and hamza variants, teh marbuta, standalone hamza marks, and zero-width joiners | `"مقالهٔ می‌روم"` → `"مقاله می روم"` |

**Which one do you want?** `FixArabic` preserves meaning — run it on text you are
about to store. `Normalize` loses information on purpose so that text can be
compared, sorted and indexed — run it on the key you search by, and keep the
original for display.

`Normalize` is idempotent, so normalizing at write time and again at query time
is safe.

```go
// Store the original, index the normalized form.
type Article struct {
	Title       string // "مقالهٔ علي‌رضا"
	SearchTitle string // persian.Normalize(Title)
}
```

### Currency

| Function | Does | Example |
| --- | --- | --- |
| `Currency(string) string` | Group digits in threes, Persian digits | `"1234567"` → `"۱،۲۳۴،۵۶۷"` |
| `Toman(string) string` | `Currency` plus the Toman unit | `"1234567"` → `"۱،۲۳۴،۵۶۷ تومان"` |
| `Rial(string) string` | `Currency` plus the Rial sign | `"1234567"` → `"۱،۲۳۴،۵۶۷ ﷼"` |

All three discard anything that is not a digit first, so `"1,234,567"`,
`"1234567"` and `"مبلغ ۱۲۳۴۵۶۷ ریال"` all format the same way.

### Keyboard and transliteration

| Function | Does | Example |
| --- | --- | --- |
| `SwitchToPersianKey(string) string` | Re-read text as if typed on a Persian layout | `"sghl o,fd ?"` → `"سلام خوبی ؟"` |
| `SwitchToEnglishKey(string) string` | The inverse | `"اثغ صاشفس عح ؟"` → `"hey whats up ?"` |
| `Finglish(string) string` | Romanize Persian | `"سلام"` → `"salam"` |

`Finglish` is a heuristic. Persian is written without short vowels, so they have
to be guessed from each letter's position, and words like کرم (kerm, karam,
kerem) have no single right answer. Use it for slugs and search hints, not as a
reversible encoding.

### Text helpers

| Function | Does |
| --- | --- |
| `Reverse(string) string` | Reverse a string by runes |
| `CheckIsEnglish(string) bool` | Report whether the text is only ASCII letters |

### Constants

`EnglishDigits`, `PersianDigits`, `ArabicDigits` are the three digit sets.
`ZWNJ` and `ZWJ` are the zero-width joiners. `ThousandsSeparator`,
`TomanSuffix` and `RialSuffix` are what `Currency` and friends append.

## Performance

Every replacement table and filter is built once at package load, so calls
allocate only the result. Measured on an Apple M-series laptop against v1.2:

| Benchmark | v1.2 | now | |
| --- | --- | --- | --- |
| `ToPersianDigits` | 1003 ns, 16 allocs | 259 ns, 2 allocs | **3.9× faster** |
| `OnlyNumbers` | 2450 ns, 15 allocs | 357 ns, 1 alloc | **6.9× faster** |
| `Normalize` | 1796 ns, 40 allocs | 665 ns, 4 allocs | **2.7× faster** |
| `Currency` | 1870 ns, 46 allocs | 184 ns, 3 allocs | **10× faster** |
| `Finglish` | 2115 ns, 67 allocs | 413 ns, 1 alloc | **5.1× faster** |

Run them yourself with `make bench`.

## Development

```sh
make check   # fmt, vet, lint and test — what CI runs
make test    # go test -race -shuffle=on
make cover   # coverage report in the browser
make bench   # benchmarks
make fuzz    # every fuzz target for 30s
make help    # all targets
```

## Contributing

Bug reports with the exact Persian text that misbehaves are the most useful
thing you can send. See [CONTRIBUTING.md](CONTRIBUTING.md).

## Credits

This package continues [mavihq/persian](https://github.com/mavihq/persian),
which has no `go.mod` and no tagged release the Go module proxy can see. The
import path is the only thing that changed; every function keeps its name and,
apart from the two fixes listed in the [changelog](CHANGELOG.md), its behavior.

## License

[MIT](LICENSE). Copyright the original authors and contributors.

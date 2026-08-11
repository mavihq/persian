// Package persian provides utilities for working with Persian (Farsi) text in Go.
//
// It is a small, dependency-free toolbox covering the four problems that show
// up in almost every Persian-facing application:
//
//   - Digits: converting between ASCII, Persian and Arabic-Indic digits, and
//     extracting digits from mixed text. See [ToPersianDigits],
//     [ToEnglishDigits] and the Only* functions.
//   - Normalization: folding Arabic look-alike letters onto their Persian
//     counterparts so that text can be compared, sorted and indexed reliably.
//     See [FixArabic] and [Normalize].
//   - Money: grouping an amount into Persian thousands and adding the Toman or
//     Rial suffix. See [Currency], [Toman] and [Rial].
//   - Keyboard and transliteration: recovering text typed with the wrong
//     keyboard layout, and romanizing Persian words. See [SwitchToPersianKey],
//     [SwitchToEnglishKey] and [Finglish].
//
// Every function is a pure function of its input, holds no state and is safe
// for concurrent use.
//
// # A note on runes
//
// All functions operate on runes, never on bytes, so multi-byte Persian
// characters are handled correctly. Input that is not valid UTF-8 is not
// rejected: invalid bytes simply do not match any rule and are dropped by the
// filtering functions.
package persian

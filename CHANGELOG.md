# Changelog

All notable changes to this project are documented here. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and the project
follows [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [1.4.0]

### Added

- **A command-line tool**, `cmd/persian`, exposing every transformation as a
  filter. Text comes from the arguments or from standard input, so it works
  both as a one-off and in a pipeline.

  ```sh
  go install github.com/amiranmanesh/persian/cmd/persian@latest
  persian normalize "مقالهٔ علي‌رضا"          # مقاله علی رضا
  cat names.txt | persian normalize > keys.txt
  ```

  `is-english` exits 1 when the answer is no, so a shell can branch on it.

- **A container image** at `ghcr.io/amiranmanesh/persian`, built for
  `linux/amd64` and `linux/arm64` from `scratch` — a static binary and nothing
  else.

  ```sh
  docker run --rm ghcr.io/amiranmanesh/persian normalize "علي‌رضا"
  ```

- **Prebuilt binaries** for Linux, macOS and Windows on amd64 and arm64,
  attached to each release with a `checksums.txt`.

- CI now builds the container image and smoke-tests it on every pull request,
  so a broken Dockerfile fails before a tag makes it permanent.

The library itself is unchanged, and still has no dependencies: the CLI uses
only the standard library, so nothing new reaches anyone importing the package.

## [1.3.0]

The first release with a `go.mod`, and the first published under this import
path. Earlier tags on the upstream repository (`v1.0`, `v1.2`) are not valid
semantic versions, so the module proxy never picked them up and every consumer
was pinned to a pseudo-version. `v1.3.0` is the first version you can `go get`
by name.

### Added

- A `go.mod` declaring the module as `github.com/amiranmanesh/persian`. This
  package continues [mavihq/persian](https://github.com/mavihq/persian), which
  has no `go.mod`; update your imports to the new path.
- Runnable examples for every exported function, visible on pkg.go.dev.
- Fuzz targets for the invariants that matter: `Normalize` is idempotent, the
  `Only*` filters only ever remove runes, `ToEnglishDigits` leaves no non-ASCII
  digit behind, and `Currency` neither invents nor loses a digit.
- Benchmarks for the hot functions.
- Exported constants: `EnglishDigits`, `PersianDigits`, `ArabicDigits`, `ZWNJ`,
  `ZWJ`, `ThousandsSeparator`, `TomanSuffix`, `RialSuffix`.
- CI across Go 1.22 through 1.26 on Linux, macOS and Windows, plus linting,
  fuzzing and `govulncheck`.

### Changed

- **`SwitchToPersianKey` and `SwitchToEnglishKey` handle `[` and `]` correctly.**
  The layout table stored them as the two-character sequences `\[` and `\]`,
  left over from a regular-expression implementation, so `[` never became `ج`
  and `ج` came back as the literal `\[`. This is a bug fix, but it does change
  what those two functions return for text containing brackets.
- **`FixArabic` and `Normalize` strip all Arabic vocalization marks**, not just
  a kasra following one of six letters. They now remove the tanwin marks,
  fatha, damma, kasra, shadda, sukun, the superscript alef and the tatweel.
  Hamza and madda are deliberately left alone, because they change which letter
  is written.

  This makes `Normalize` idempotent, which it was not: `Normalize("بِِ")`
  returned `"بِ"`, and normalizing that again returned `"ب"`. Code that
  normalized once at write time and again at query time could fail to match its
  own records.
- **`Normalize` also drops the standalone madda and hamza marks**
  (`U+0653`..`U+0655`), so `"مقالهٔ من"` normalizes to `"مقاله من"` and matches
  a search for `"مقاله من"`. It already folded every precomposed form of those
  letters — `آ`, `أ`, `ٱ`, `ء`, `ئ` — so leaving the combining marks in place
  meant the ezafe kept a word from matching itself. `FixArabic` keeps them:
  they change which letter is written, and `FixArabic` preserves meaning.
- The package is split into `digits.go`, `normalize.go`, `currency.go`,
  `keyboard.go`, `finglish.go` and `text.go`, with a package overview in
  `doc.go`. No exported names moved.
- Every replacement table is built once at package load instead of on every
  call, and the rune filters no longer compile a regular expression per call.
  Measured against v1.2: `Currency` is about 10× faster, `OnlyNumbers` about
  7×, `Finglish` about 5×, `ToPersianDigits` about 4×, `Normalize` about 3×,
  each with an order of magnitude fewer allocations.
- Tests no longer depend on `testify`. The package and its tests use only the
  standard library.
- The minimum Go version is 1.22.

### Fixed

- `Currency` built its result with repeated string concatenation inside a loop
  over the reversed input, which was quadratic in the length of the amount.

## [1.2] — 2023-10-20

Released upstream as `mavihq/persian`, tagged `v1.2`. That is not a valid
semantic version, so the Go module proxy ignores it.

### Added

- `Finglish`, romanization of Persian text.
- Arabic-Indic digits are accepted by `ToEnglishDigits`.
- `Normalize`.
- `OnlyPersianAlpha` and `CheckIsEnglish`.

[Unreleased]: https://github.com/amiranmanesh/persian/compare/v1.4.0...HEAD
[1.4.0]: https://github.com/amiranmanesh/persian/releases/tag/v1.4.0
[1.3.0]: https://github.com/amiranmanesh/persian/releases/tag/v1.3.0
[1.2]: https://github.com/mavihq/persian/releases/tag/v1.2

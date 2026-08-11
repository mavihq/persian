# Contributing

Thanks for taking the time. This is a small package, so the bar is simple: a
change should make Persian text come out right, and it should not silently
change what an existing call returns.

## Reporting a bug

Paste the exact text. A Persian bug is nearly always about one specific
character, and a description of it ("the Arabic ya") loses the very information
needed to reproduce it. Include the input, what you got, what you expected, and
why the expected answer is the right one — a dictionary entry, a Unicode
character name or a rule of orthography all count.

## Setting up

```sh
git clone https://github.com/amiranmanesh/persian
cd persian
make check
```

`make check` runs formatting, `go vet`, the linter and the tests, which is
exactly what CI runs. There is nothing else to install: the package has no
dependencies, and the linter is fetched by `go run` on demand.

Useful targets:

```sh
make test     # go test -race -shuffle=on
make cover    # coverage report in the browser
make bench    # benchmarks
make fuzz     # every fuzz target for 30s
make docs     # browse the docs locally at http://localhost:6060
make help     # everything else
```

## Writing the change

**Test with real Persian.** Use a word someone would actually type, not
`"aaa"`. Tests are table-driven with named cases:

```go
tests := map[string]struct{ in, want string }{
	"arabic yeh": {"علي", "علی"},
}
```

**Escape the invisible characters.** ZWNJ and ZWJ inside a string literal are
impossible to review and easy to lose in a copy-paste. Write `"\u200C"` and `"\u200D"`,
or use the exported `ZWNJ` and `ZWJ` constants.

**Add an example when you add a function.** An `ExampleName` function in
`example_test.go` is compiled, run and checked against its `// Output:` comment,
and it shows up on pkg.go.dev. It is the documentation that cannot go stale.

**Think about the invariant.** If your change touches `Normalize`, the filters
or `Currency`, there is already a fuzz target asserting a property of it. Run
`make fuzz` before you push. If you add a function with a property worth
holding — idempotence, "never adds a character", "preserves the digits" — add a
target for it.

**Keep the doc comment honest.** It starts with the function name, says what
the function does, and says what it does *not* do when that is surprising.
`Finglish` being a guess and `Normalize` being lossy are the kind of thing that
belongs there.

## Compatibility

This package is imported by other people's code, and every function returns a
string that someone may be storing or comparing. Changing an output is a
breaking change even when the new output is more correct.

That does not mean such changes are unwelcome — the harakat handling in v1.3.0
was one — but they need to be deliberate:

- Say in the pull request exactly which inputs return something different.
- Add a test that pins the new behavior.
- Add a `### Changed` entry to `CHANGELOG.md` explaining what breaks and why the
  change is worth it.

Anything that changes an output lands in a minor release, never a patch.

## Commits and pull requests

Short imperative subject lines, ideally prefixed by what they touch:

```
fix: keyboard layout maps [ and ] to ج and چ
docs: explain when to use Normalize instead of FixArabic
```

One logical change per pull request. Fill in the template; the compatibility
section is the part that matters.

## Releasing

Maintainers only:

1. Move the `Unreleased` section of `CHANGELOG.md` under the new version, and
   update the link definitions at the bottom.
2. Tag with a full semantic version — `v1.4.0`, not `v1.4`. The Go module proxy
   ignores anything else, which is how the old `v1.0` and `v1.2` tags ended up
   invisible.
3. Push the tag. The release workflow runs the tests, creates the GitHub
   release and fetches the new version through `proxy.golang.org` so it appears
   on pkg.go.dev right away.

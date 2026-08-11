// Command persian applies the transformations of the persian package to text
// on the command line.
//
// Text comes from the arguments, or from standard input when there are none,
// so the tool works both as a one-off and as a filter in a pipeline:
//
//	persian normalize "علي كريم"
//	cat names.txt | persian normalize > keys.txt
//
// Every transformation is applied to the whole input at once. Line structure
// survives the transformations that work rune by rune; the filters
// (only-numbers, only-alpha) drop newlines along with everything else they do
// not keep.
package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"runtime/debug"
	"strings"

	"github.com/amiranmanesh/persian"
)

// version is stamped by the release build with -ldflags -X main.version=vX.Y.Z.
// Outside that build it comes from the module the binary was installed from.
var version = ""

type command struct {
	name    string
	args    string
	summary string

	// setup registers the command's flags and returns the transformation bound
	// to them. Commands without flags ignore the FlagSet.
	setup func(fs *flag.FlagSet) func(text string) string

	// predicate marks a command that answers yes or no: it prints "true" or
	// "false" and exits 0 or 1, so a shell can branch on it.
	predicate bool
}

func plain(fn func(string) string) func(*flag.FlagSet) func(string) string {
	return func(*flag.FlagSet) func(string) string { return fn }
}

var commands = []command{
	{
		name: "normalize", args: "[text]",
		summary: "fold text for comparison, sorting and indexing",
		setup:   plain(persian.Normalize),
	},
	{
		name: "fix-arabic", args: "[text]",
		summary: "replace Arabic characters with their Persian equivalents",
		setup:   plain(persian.FixArabic),
	},
	{
		name: "to-persian", args: "[text]",
		summary: "convert ASCII digits to Persian digits",
		setup:   plain(persian.ToPersianDigits),
	},
	{
		name: "to-english", args: "[text]",
		summary: "convert Persian and Arabic-Indic digits to ASCII",
		setup:   plain(persian.ToEnglishDigits),
	},
	{
		name: "digits", args: "[text]",
		summary: "keep only digits (-set en|fa|all)",
		setup: func(fs *flag.FlagSet) func(string) string {
			set := fs.String("set", "all", "which digits to keep: en, fa or all")
			return func(text string) string {
				switch *set {
				case "en":
					return persian.OnlyEnglishNumbers(text)
				case "fa":
					return persian.OnlyPersianNumbers(text)
				default:
					return persian.OnlyNumbers(text)
				}
			}
		},
	},
	{
		name: "alpha", args: "[text]",
		summary: "keep only Persian script",
		setup:   plain(persian.OnlyPersianAlpha),
	},
	{
		name: "currency", args: "[amount]",
		summary: "group an amount in threes (-unit toman|rial|none)",
		setup: func(fs *flag.FlagSet) func(string) string {
			unit := fs.String("unit", "none", "unit to append: toman, rial or none")
			return func(text string) string {
				switch *unit {
				case "toman":
					return persian.Toman(text)
				case "rial":
					return persian.Rial(text)
				default:
					return persian.Currency(text)
				}
			}
		},
	},
	{
		name: "key-to-persian", args: "[text]",
		summary: "re-read text typed on an English keyboard layout",
		setup:   plain(persian.SwitchToPersianKey),
	},
	{
		name: "key-to-english", args: "[text]",
		summary: "re-read text typed on a Persian keyboard layout",
		setup:   plain(persian.SwitchToEnglishKey),
	},
	{
		name: "finglish", args: "[text]",
		summary: "romanize Persian text",
		setup:   plain(persian.Finglish),
	},
	{
		name: "reverse", args: "[text]",
		summary: "reverse the text by runes",
		setup:   plain(persian.Reverse),
	},
	{
		name: "is-english", args: "[text]",
		summary: "report whether the text is only ASCII letters",
		setup: plain(func(text string) string {
			return fmt.Sprint(persian.CheckIsEnglish(text))
		}),
		predicate: true,
	},
}

func main() {
	code, err := run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr)
	if err != nil {
		fmt.Fprintf(os.Stderr, "persian: %v\n", err)
	}
	os.Exit(code)
}

func run(argv []string, stdin io.Reader, stdout, stderr io.Writer) (int, error) {
	if len(argv) == 0 {
		usage(stderr)
		return 2, nil
	}

	switch argv[0] {
	case "-h", "--help", "help":
		usage(stdout)
		return 0, nil
	case "-v", "--version", "version":
		fmt.Fprintln(stdout, buildVersion())
		return 0, nil
	}

	cmd, ok := lookup(argv[0])
	if !ok {
		usage(stderr)
		return 2, fmt.Errorf("unknown command %q", argv[0])
	}

	fs := flag.NewFlagSet("persian "+cmd.name, flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() {
		fmt.Fprintf(stderr, "Usage: persian %s %s\n\n%s\n", cmd.name, cmd.args, cmd.summary)
		fs.PrintDefaults()
	}
	transform := cmd.setup(fs)
	if err := fs.Parse(argv[1:]); err != nil {
		return 2, nil // flag has already reported the problem
	}

	text, fromStdin, err := input(fs.Args(), stdin)
	if err != nil {
		return 1, err
	}

	out := transform(text)
	if _, err := io.WriteString(stdout, out); err != nil {
		return 1, err
	}
	// Keep a filter's output byte-faithful when the input already ended in a
	// newline, and still leave the terminal on its own line when it did not.
	if !fromStdin || (out != "" && !strings.HasSuffix(out, "\n")) {
		if _, err := io.WriteString(stdout, "\n"); err != nil {
			return 1, err
		}
	}

	if cmd.predicate && out == "false" {
		return 1, nil
	}
	return 0, nil
}

// input returns the text to transform: the arguments joined by a space, or all
// of standard input when there are no arguments.
func input(args []string, stdin io.Reader) (text string, fromStdin bool, err error) {
	if len(args) > 0 {
		return strings.Join(args, " "), false, nil
	}
	b, err := io.ReadAll(stdin)
	if err != nil {
		return "", true, fmt.Errorf("reading standard input: %w", err)
	}
	return string(b), true, nil
}

func lookup(name string) (command, bool) {
	for _, c := range commands {
		if c.name == name {
			return c, true
		}
	}
	return command{}, false
}

func buildVersion() string {
	if version != "" {
		return version
	}
	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" {
		return info.Main.Version
	}
	return "devel"
}

func usage(w io.Writer) {
	fmt.Fprintf(w, `persian %s — Persian text utilities

Usage:
  persian <command> [flags] [text]
  <input> | persian <command> [flags]

Text comes from the arguments, or from standard input when there are none.

Commands:
`, buildVersion())

	width := 0
	for _, c := range commands {
		if n := len(c.name); n > width {
			width = n
		}
	}
	for _, c := range commands {
		fmt.Fprintf(w, "  %-*s  %s\n", width, c.name, c.summary)
	}

	fmt.Fprintf(w, `
Run "persian <command> -h" for a command's flags.

Examples:
  persian normalize "علي كريم"
  persian currency -unit toman 1234567
  persian key-to-persian sghl
  cat names.txt | persian normalize > keys.txt

Docs: https://pkg.go.dev/github.com/amiranmanesh/persian
`)
}

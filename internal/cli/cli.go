package cli

import (
	"flag"
	"fmt"
	"io"
	"maps"
	"regexp"
	"slices"

	"github.com/agentic-vibes/skill-checker/internal/checker"
	"github.com/agentic-vibes/skill-checker/internal/config"
	"github.com/agentic-vibes/skill-checker/internal/model"
	"github.com/agentic-vibes/skill-checker/internal/report"
)

var fingerprint = regexp.MustCompile(`^[a-f0-9]{8,64}$`)

const help = `skill-checker — offline Agent Skills validator
  skill-checker check [options] PATH...    SKILL.md, directory or collection
  skill-checker check --format json --fail-on warning skills/
  skill-checker check --config skill-checker.yaml --format github skills/
  skill-checker explain [options] FINGERPRINT [PATH...]    rescan, default .
  skill-checker rules list [--profile standard] [--verbose]
  skill-checker rules explain [--verbose] SPEC_NAME
  skill-checker --version | --help

Options before paths:
  --profile standard|claude-code|codex    default standard
  --config FILE                          explicit local policy
  --format agent|text|json|github         default agent (compact JSON)
  --fail-on error|warning                 default error
  --mode auto|skill                       require SKILL.md at root with skill
  --verbose                               include remediation details for agent output
Exit 0 below threshold, 1 threshold reached, 2 invalid input or incomplete scan.
`

func Run(args []string, out, errOut io.Writer) (code int) {
	defer func() {
		if recover() != nil {
			fmt.Fprintln(errOut, "Internal error. Scan incomplete.")
			code = 2
		}
	}()
	fail := func(msg string) int { fmt.Fprintln(errOut, msg); return 2 }
	if len(args) == 0 {
		return fail(help)
	}
	cmd := args[0]
	args = args[1:]
	switch cmd {
	case "--help", "-h":
		fmt.Fprint(out, help)
		return 0
	case "--version":
		fmt.Fprintln(out, "skill-checker", model.Version)
		return 0
	case "rules":
		if len(args) == 0 {
			return fail(help)
		}
		cmd = "rules " + args[0]
		args = args[1:]
	case "check", "explain":
	default:
		return fail("Unknown command. See --help.")
	}
	fs := flag.NewFlagSet(cmd, flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	file := fs.String("config", "", "")
	profile := fs.String("profile", "", "")
	var format, threshold, mode string
	var verbose bool
	fs.BoolVar(&verbose, "verbose", false, "")
	if cmd == "check" || cmd == "explain" {
		fs.StringVar(&mode, "mode", "auto", "")
	}
	if cmd == "check" {
		fs.StringVar(&format, "format", "agent", "")
		fs.StringVar(&threshold, "fail-on", "", "")
	}
	if e := fs.Parse(args); e == flag.ErrHelp {
		fmt.Fprint(out, help)
		return 0
	} else if e != nil {
		return fail("Invalid option. See --help.")
	}
	c, e := config.Load(*file, *profile, threshold)
	if e != nil {
		if e == config.ErrFingerprint {
			return fail(e.Error())
		}
		return fail("Invalid configuration, profile or threshold.")
	}
	if cmd == "explain" {
		if fs.NArg() == 0 || !fingerprint.MatchString(fs.Arg(0)) || mode != "auto" && mode != "skill" {
			return fail("Use explain [options] FINGERPRINT [PATH...] with 8 to 64 lowercase hex characters.")
		}
		paths := fs.Args()[1:]
		if len(paths) == 0 {
			paths = []string{"."}
		}
		r := checker.Inspect(c, *file, paths, mode == "skill", fs.Arg(0))
		if err := report.Explain(out, r, fs.Arg(0)); err != nil {
			return fail(err.Error())
		}
		return 0
	}
	if cmd != "check" {
		ids := slices.Sorted(maps.Keys(c.Registry))
		if cmd == "rules explain" && fs.NArg() == 1 {
			ids = fs.Args()
		} else if cmd != "rules list" || fs.NArg() != 0 {
			return fail(help)
		}
		for _, id := range ids {
			r, ok := c.Registry[id]
			if !ok {
				return fail("Unknown rule.")
			}
			if !verbose {
				fmt.Fprintf(out, "%s %s %s", report.Clean(r.ID), r.Severity, report.Clean(r.Message))
				if cmd == "rules explain" {
					fmt.Fprint(out, " ", report.Clean(r.Suggestion))
				}
				fmt.Fprintln(out)
				continue
			}
			fmt.Fprintf(out, "%s %s %s %s %s %s\n", report.Clean(r.ID), r.Category, r.Severity, report.Clean(r.Message), report.Clean(r.Suggestion), r.Source)
		}
		return 0
	}
	if fs.NArg() == 0 || format != "agent" && format != "json" && format != "github" && format != "text" || mode != "auto" && mode != "skill" {
		return fail(help)
	}
	var r model.Report
	if format == "agent" && verbose {
		r = checker.Inspect(c, *file, fs.Args(), mode == "skill", "")
	} else {
		r = checker.Check(c, *file, fs.Args(), mode == "skill")
	}
	if report.Write(out, r, format, verbose) != nil {
		return fail("Cannot write report.")
	}
	if !r.Complete {
		return fail(r.Reason)
	}
	if r.Summary.Errors > 0 || c.Fail == "warning" && r.Summary.Warnings > 0 {
		return 1
	}
	return 0
}

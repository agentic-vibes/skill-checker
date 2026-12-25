package rules

import (
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/agentic-vibes/skill-checker/internal/model"
)

var Secret = regexp.MustCompile(`(gh[pousr]_[a-zA-Z0-9_]{20,}|github_pat_[a-zA-Z0-9_]{20,}|AKIA[A-Z0-9]{16}|sk-[A-Za-z0-9_-]{20,}|xox[baprs]-[A-Za-z0-9-]{12,}|-----BEGIN [A-Z ]*PRIVATE KEY-----)`)

type Signal struct {
	ID      string
	Pattern *regexp.Regexp
}

const riskStart = `\b(rm\s+(?:(?:-f|--force)\s+)*(?:-[rfRF]*[rR][rfRF]*|--recursive)\s|(?:curl|wget)\b`
const riskEnd = `\|\s*(?:sudo\s+)?(?:ba)?sh\b|git reset --hard)`

var scriptRisk = Signal{"SEC_RISKY_COMMAND", regexp.MustCompile(riskStart + `[^|\n]*` + riskEnd)}

// A Markdown code span cannot supply the pipe for a different span.
var markdownRisk = Signal{"SEC_RISKY_COMMAND", regexp.MustCompile(riskStart + `[^|\n\x60]*` + riskEnd)}

var signals = []Signal{
	{"SEC_PRIVILEGE", regexp.MustCompile(`\b(?:sudo|doas)\s+`)},
	{"QUALITY_SCRIPT_PIN", regexp.MustCompile(`\b(?:npm (?:i|install)(?: -g| --global)?|pip3? install|uvx)\s+((?:@[\w.-]+/)?\w[\w.-]*)(?:@latest)?(?:\s|\x60|$)|\bnpx\s+(?:@[\w.-]+/)?[\w.-]+@latest\b|\b(?:read -p|npm init$|git add -p)`)},
}

func (s Signal) Check(line string, num int, emit model.Emit) {
	if loc := s.Pattern.FindStringIndex(line); loc != nil {
		detail := ""
		if s.ID == "SEC_RISKY_COMMAND" {
			switch {
			case strings.HasPrefix(line[loc[0]:], "rm"):
				detail = "Check the target of recursive removal."
			case strings.HasPrefix(line[loc[0]:], "git"):
				detail = "A hard reset can discard local changes."
			default:
				detail = "Check whether downloaded content reaches a shell."
			}
		}
		emit(s.ID, num, utf8.RuneCountInString(line[:loc[0]])+1, detail)
	}
}

// Distinguish dynamic execution from substitutions used as data, such
// as ref=$(git rev-parse HEAD), and from shell arithmetic.
const invocationStart = `(?:^|[\s(>])(!\x60(?:\x60\x60|[^\x60\s]))`
const invocationEnd = `|\b((?:(?:ba|z|k)?sh\s+-c|(?:node|ruby)\s+-e|python3?\s+-c)\s+["']?\$\([^(])`

var invocation = regexp.MustCompile(invocationStart + `|(?:^|[^\w.-])(eval[ \t]+\S)` + invocationEnd)

// In Markdown "eval" also describes evaluations and names CLI subcommands.
// Require command position or an argument with explicit shell syntax.
var markdownInvocation = regexp.MustCompile(invocationStart +
	`|(?:^|[;&|]|\$\()[ \t]*(eval[ \t]+\S)|(?:^|[\s(\x60])(eval[ \t]+["'$\x60])` + invocationEnd)
var substitution = regexp.MustCompile(`(?:^|[;&|]\s+|\x60)\s*("?\$\([^(.…<\s][^()]*\)"?)`)
var comparison = regexp.MustCompile(`^\s*(?:[!=]=?|-[glne][et]\b|=~)`)

func dynamicCommand(line string, continued bool, pattern *regexp.Regexp) int {
	if match := pattern.FindStringSubmatchIndex(line); match != nil {
		for i := 2; i < len(match); i += 2 {
			if match[i] >= 0 {
				return match[i]
			}
		}
	}
	offset := 0
	inTest := false
	for _, m := range substitution.FindAllStringSubmatchIndex(line, -1) {
		segment := line[offset:m[2]]
		offset = m[2]
		open, close := strings.LastIndex(segment, "[["), strings.LastIndex(segment, "]]")
		if open != close {
			inTest = open > close
		}
		if inTest || continued && m[0] == 0 {
			continue
		}
		// Comparison operands and fragments of multiline quoted strings
		// are data, even at the start of a physical line.
		value := line[m[2]:m[3]]
		if pattern == markdownInvocation && strings.Contains(value, "`") {
			continue
		}
		if strings.HasPrefix(value, `"`) != strings.HasSuffix(value, `"`) || comparison.MatchString(line[m[3]:]) {
			continue
		}
		return m[2]
	}
	return -1
}

const mktemp = `\$\(mktemp -d(?: -t [\w.-]*X{3,})?\)`

var tempAssignment = regexp.MustCompile(`^(?:local )?([a-zA-Z_]\w*)=(?:"` + mktemp + `"|` + mktemp + `)(?:\s*\|\|\s*(?:return|exit)(?:\s+\d+)?)?$`)
var testCall = regexp.MustCompile(`^(?:assert\w*|expect\w*|verdict)\s+'[^']*'\s*\\$`)
var testPayload = regexp.MustCompile(`^'\{[^']*\}'(?:\s+[\w.-]+)*$`)

// Strip only complete inline examples with a literal placeholder. A real
// command elsewhere on the line must retain its original severity.
var placeholder = regexp.MustCompile(`\x60(?:(?:curl|wget)(?: -[a-zA-Z]+)? … \| (?:ba)?sh|node -e "\$\(curl …\)")\x60`)

func maskExamples(line string, num int, emit model.Emit) string {
	if !strings.Contains(line, "…") {
		return line
	}
	first := placeholder.FindStringIndex(line)
	if first == nil {
		return line
	}
	emit("SEC_COMMAND_EXAMPLE", num, utf8.RuneCountInString(line[:first[0]])+2, "")
	// Preserve the diagnostic column of a real command on the same line.
	return placeholder.ReplaceAllStringFunc(line, func(s string) string {
		return strings.Repeat(" ", utf8.RuneCountInString(s))
	})
}

var prohibition = regexp.MustCompile("(?i)^(?:[-*] )?(?:never|do not) (?:run|use) \x60[^\x60]+\x60[.!]?$")

// Only recognize an isolated trap immediately after the matching creation.
// A second operand, intervening command or reassignment keeps the warning.
func cleanup(line, name string) bool {
	if name == "" {
		return false
	}
	cmd, ok := strings.CutSuffix(line, " EXIT")
	if !ok {
		cmd, ok = strings.CutSuffix(line, " RETURN")
	}
	if !ok {
		return false
	}
	for _, prefix := range []string{"rm -rf ", "rm -rf -- "} {
		if cmd == "trap \""+prefix+"'$"+name+"'\"" || cmd == "trap '"+prefix+"\"$"+name+"\"'" {
			return true
		}
	}
	return false
}

func Signals(s string, emit model.Emit) {
	scanSignals(s, false, false, emit)
}

func MarkdownSignals(s string, emit model.Emit) {
	scanSignals(s, false, true, emit)
}

func ShellSignals(s string, emit model.Emit) {
	scanSignals(s, true, false, emit)
}

func scanSignals(s string, shell, markdown bool, emit model.Emit) {
	var temp string
	num := 0
	continued := false
	testArgument := false
	var evidence map[int]shellLine
	if shell {
		evidence = shellEvidence(s)
	}
	risk := scriptRisk
	pattern := invocation
	if markdown {
		risk = markdownRisk
		pattern = markdownInvocation
	}
	credentials := Signal{"SEC_SECRET_PATTERN", Secret}
	for line := range strings.SplitSeq(s, "\n") {
		num++
		credentials.Check(line, num, emit)
		trim := strings.TrimSpace(line)
		dataArgument := testArgument && testPayload.MatchString(trim)
		testArgument = shell && !continued && testCall.MatchString(trim)
		ctx := evidence[num]
		selfTest := ctx.test
		dataArgument = dataArgument || ctx.data
		if shell && strings.HasPrefix(trim, "#") {
			continue
		}
		isCleanup := ctx.cleanup || shell && !continued && cleanup(trim, temp)
		if shell && trim != "" {
			temp = ""
			if m := tempAssignment.FindStringSubmatch(trim); m != nil && !continued {
				temp = m[1]
			}
		}
		advisory := markdown && prohibition.MatchString(trim)
		if markdown && !advisory {
			line = maskExamples(line, num, emit)
		}
		report := emit
		if advisory || isCleanup || dataArgument || selfTest || ctx.reclaim {
			report = func(id string, line, col int, detail string) {
				if ctx.reclaim && id == "SEC_RISKY_COMMAND" {
					id = "SEC_LOCK_RECLAIM"
					detail = ""
				}
				if dataArgument && id == "SEC_RISKY_COMMAND" {
					id = "SEC_TEST_DATA"
				}
				if selfTest && (id == "SEC_DYNAMIC_COMMAND" || id == "SEC_RISKY_COMMAND" && !isCleanup) {
					detail = strings.TrimSpace(detail + " Inside a self-test function.")
				}
				if isCleanup && id == "SEC_RISKY_COMMAND" {
					id = "SEC_TEMP_CLEANUP"
				}
				if advisory && (id == "SEC_RISKY_COMMAND" || id == "SEC_DYNAMIC_COMMAND") {
					id = "SEC_COMMAND_EXAMPLE"
				}
				emit(id, line, col, detail)
			}
		}
		if i := dynamicCommand(line, continued, pattern); i >= 0 {
			report("SEC_DYNAMIC_COMMAND", num, utf8.RuneCountInString(line[:i])+1, "")
		}
		continued = strings.HasSuffix(strings.TrimSuffix(line, "\r"), "\\")
		risk.Check(line, num, report)
		for _, r := range signals {
			r.Check(line, num, report)
		}
	}
}

func Tokens(s string) int { return (utf8.RuneCountInString(s) + 3) / 4 }

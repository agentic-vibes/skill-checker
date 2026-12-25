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

var signals = []Signal{
	{"SEC_RISKY_COMMAND", regexp.MustCompile(`\b(rm\s+-[rfRF]*[rR][rfRF]*\s|(?:curl|wget)\b[^|\n]*\|\s*(?:sudo\s+)?(?:ba)?sh\b|git reset --hard)`)},
	{"SEC_PRIVILEGE", regexp.MustCompile(`\b(?:sudo|doas)\s+`)},
	{"QUALITY_SCRIPT_PIN", regexp.MustCompile(`\b(?:npm (?:i|install)(?: -g| --global)?|pip3? install|uvx)\s+((?:@[\w.-]+/)?\w[\w.-]*)(?:@latest)?(?:\s|$)|\bnpx\s+(?:@[\w.-]+/)?[\w.-]+@latest\b|\b(?:read -p|npm init$|git add -p)`)},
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
var invocation = regexp.MustCompile(
	`(?:^|[\s(>])(!\x60(?:\x60\x60|[^\x60\s]))` +
		`|\b(eval[ \t]+\S)` +
		`|\b((?:(?:ba|z|k)?sh\s+-c|(?:node|ruby)\s+-e|python3?\s+-c)\s+["']?\$\([^(])`)
var substitution = regexp.MustCompile(`(?:^|[;&|]\s+|\x60)\s*("?\$\([^(.…<\s][^()]*\)"?)`)
var comparison = regexp.MustCompile(`^\s*(?:[!=]=?|-[glne][et]\b|=~)`)

func dynamicCommand(line string, continued bool) int {
	if match := invocation.FindStringSubmatchIndex(line); match != nil {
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
		if strings.HasPrefix(value, `"`) != strings.HasSuffix(value, `"`) || comparison.MatchString(line[m[3]:]) {
			continue
		}
		return m[2]
	}
	return -1
}

func Signals(s string, emit model.Emit) {
	scanSignals(s, false, emit)
}

func ShellSignals(s string, emit model.Emit) {
	scanSignals(s, true, emit)
}

func scanSignals(s string, shell bool, emit model.Emit) {
	num := 0
	continued := false
	credentials := Signal{"SEC_SECRET_PATTERN", Secret}
	for line := range strings.SplitSeq(s, "\n") {
		num++
		credentials.Check(line, num, emit)
		if shell && strings.HasPrefix(strings.TrimSpace(line), "#") {
			continue
		}
		if i := dynamicCommand(line, continued); i >= 0 {
			emit("SEC_DYNAMIC_COMMAND", num, utf8.RuneCountInString(line[:i])+1, "")
		}
		continued = strings.HasSuffix(strings.TrimSuffix(line, "\r"), "\\")
		for _, r := range signals {
			r.Check(line, num, emit)
		}
	}
}

func Tokens(s string) int { return (utf8.RuneCountInString(s) + 3) / 4 }

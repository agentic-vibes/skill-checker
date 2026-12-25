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
	{"SEC_SECRET_PATTERN", Secret},
	{"SEC_DYNAMIC_COMMAND", regexp.MustCompile("!`|!```|\\$\\(|\\beval[ \\t]")},
	{"SEC_RISKY_COMMAND", regexp.MustCompile(`\b(rm\s+-[rfRF]*[rR][rfRF]*\s|(?:curl|wget)\b[^|\n]*\|\s*(?:sudo\s+)?(?:ba)?sh\b|git reset --hard)`)},
	{"SEC_PRIVILEGE", regexp.MustCompile(`\b(?:sudo|doas)\s+`)},
	{"QUALITY_SCRIPT_PIN", regexp.MustCompile(`\b(?:npm (?:i|install)|npx|pip3? install|uvx)\s+((?:@[\w.-]+/)?[\w.-]+)(?:@latest)?(?:\s|$)|\b(?:read -p|npm init$|git add -p)`)},
}

func (s Signal) Check(line string, num int, emit model.Emit) {
	if loc := s.Pattern.FindStringIndex(line); loc != nil {
		emit(s.ID, num, utf8.RuneCountInString(line[:loc[0]])+1, "")
	}
}

func Signals(s string, emit model.Emit) {
	num := 0
	for line := range strings.SplitSeq(s, "\n") {
		num++
		for _, r := range signals {
			r.Check(line, num, emit)
		}
	}
}

func Tokens(s string) int { return (utf8.RuneCountInString(s) + 3) / 4 }

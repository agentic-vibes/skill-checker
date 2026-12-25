package rules

import (
	"strings"

	"github.com/agentic-vibes/skill-checker/internal/model"
)

const (
	spec   = "https://agentskills.io/specification"
	ref    = "https://github.com/agentskills/agentskills/tree/83021e2be457a9b6679148719c1f6074f0ad975e/skills-ref"
	best   = "https://agentskills.io/skill-creation/best-practices"
	trust  = "https://agentskills.io/client-implementation/adding-skills-support"
	script = "https://agentskills.io/skill-creation/using-scripts"
	claude = "https://code.claude.com/docs/en/skills"
	codex  = "https://developers.openai.com/codex/skills"
)

type Registry map[string]model.Rule

func New(profile string) Registry {
	r := Registry{}
	add := func(id, category, level, source, message, tip string) {
		r[id] = model.Rule{ID: id, Category: category, Severity: level, Source: source, Message: message, Suggestion: tip}
	}
	for field, tip := range map[string]string{
		"FILE":          "Use exactly SKILL.md.",
		"FRONTMATTER":   "Start with a YAML mapping between standalone --- lines. Use unique text keys and no anchors or tags.",
		"NAME":          "Match the directory using 1–64 lowercase letters or numbers with single internal hyphens.",
		"DESCRIPTION":   "Supply 1–1024 characters of nonblank text.",
		"LICENSE":       "Use a text value.",
		"COMPATIBILITY": "Describe requirements in 1–500 characters.",
		"METADATA":      "Use a mapping of text keys to text values. Quote numbers.",
		"ALLOWED_TOOLS": "List experimental tool names in a space-separated string.",
		"EXTRA_FIELD":   "Remove the extension or choose a compatible profile.",
	} {
		src := spec
		if field == "EXTRA_FIELD" {
			src = ref
		}
		add("SPEC_"+field, "spec", "error", src, "Missing or invalid "+strings.ToLower(strings.ReplaceAll(field, "_", " "))+".", tip)
	}
	add("LAYOUT_ENTRY", "quality", "warning", spec, "Resource directory without a skill entry point.", "Add SKILL.md if this is a skill or exclude a shared container from discovery.")
	add("LAYOUT_RESOURCE", "quality", "error", spec, "Invalid resource directory.", "Use a lowercase directory for scripts, references or assets.")
	add("LAYOUT_NESTED", "quality", "warning", best, "Nested skill hidden by an enclosing skill.", "Move the nested skill to a sibling directory or keep examples outside discovery.")
	add("PORTABILITY_NAME", "compatibility", "warning", ref, "Non-ASCII name.", "Verify support on target clients.")
	add("CATALOG_DUPLICATE_NAME", "compatibility", "error", trust, "Duplicate name in catalog.", "Give each skill a distinct name.")
	add("CATALOG_SHADOW", "compatibility", "warning", trust, "Name shadows another scope.", "Check scope precedence.")
	add("CATALOG_DUPLICATE_DESCRIPTION", "quality", "warning", best, "Repeated description.", "Distinguish activation contexts.")
	add("REF_MISSING", "quality", "error", spec+"#file-references", "Missing local resource.", "Correct the path or supply the file.")
	add("REF_EXTERNAL", "quality", "info", best, "Existing file outside the selected input.", "Include the shared file when distributing the skill.")
	add("REF_ESCAPE", "security", "error", trust, "Unsafe path or symbolic link.", "Use a regular file inside the authorized root.")
	add("REF_DYNAMIC", "quality", "info", best, "Dynamic path cannot be resolved.", "Verify expansions manually.")
	add("RESOURCE_ORPHAN", "quality", "info", best, "No static path from instructions.", "Check indirect usage or link the resource.")
	add("REF_CYCLE", "quality", "warning", best, "Circular resource reference.", "Break the reference loop.")
	add("REF_DEPTH", "quality", "warning", best, "Deep reference chain.", "Link directly from instructions.")
	for key, pair := range map[string][2]string{
		"BODY_EMPTY":          {"No instructions.", "Describe how to perform the task."},
		"BODY_LINES":          {"Long instruction body.", "Move details into references."},
		"BODY_TOKENS":         {"High estimated context cost.", "Load details on demand."},
		"DESCRIPTION_TRIGGER": {"Generic description.", "Describe the task and activation context."},
		"MARKDOWN_FENCE":      {"Unclosed code fence.", "Add a matching closing fence."},
		"SCRIPT_PIN":          {"Possibly unpinned or interactive command.", "Pin dependencies and use noninteractive options."},
	} {
		src := best
		if key == "SCRIPT_PIN" {
			src = script
		}
		add("QUALITY_"+key, "quality", "warning", src, pair[0], pair[1])
	}
	add("SEC_LOCK_RECLAIM", "security", "warning", trust, "Lock removed after a retry threshold without an apparent ownership check.", "Verify that the holder is stale or stop waiting without removing the lock.")
	add("SEC_TEST_DATA", "security", "info", trust, "Command in quoted test data.", "Check that the test treats the input as data.")
	add("SEC_TEMP_CLEANUP", "security", "info", trust, "Temporary directory cleanup trap.", "Verify the target at trap execution.")
	add("SEC_COMMAND_EXAMPLE", "security", "info", trust, "Command in a documentation example or prohibition.", "Keep the example separate from executable steps.")
	for k, msg := range map[string]string{"SECRET_PATTERN": "Potential credential [REDACTED].", "DYNAMIC_COMMAND": "Dynamic command expression.", "RISKY_COMMAND": "Potentially destructive command or remote execution.", "PRIVILEGE": "Elevated privileges requested."} {
		tip := "Review intent and restrict execution privileges."
		if k == "SECRET_PATTERN" {
			tip = "Remove and rotate any genuine credential."
		}
		add("SEC_"+k, "security", "warning", trust, msg, tip)
	}
	if profile == "claude-code" {
		add("CLAUDE_FIELD", "compatibility", "error", claude, "Invalid Claude Code extension.", "Check field type and supported values.")
		add("CLAUDE_EXTENSION", "compatibility", "info", claude, "Claude Code specific feature.", "Check portability to other clients.")
	}
	if profile == "codex" {
		add("CODEX_MANIFEST", "compatibility", "error", codex, "Invalid agents/openai.yaml.", "Check interface, policy and tool declarations.")
	}
	return r
}

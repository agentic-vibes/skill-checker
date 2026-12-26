use super::*;
pub const PROFILES: &[&str] = &[
    "standard",
    "claude-code",
    "codex",
    "cursor",
    "opencode",
    "github-copilot",
    "antigravity",
];

pub fn extension(profile: &str, key: &str, v: &spec::Node) -> Option<bool> {
    Some(match (profile, key) {
        ("github-copilot" | "cursor" | "opencode", "disable-model-invocation")
        | ("github-copilot", "user-invocable")
        | ("antigravity", "disable-slash-command") => v.boolean,
        ("cursor", "paths") | ("github-copilot", "allowed-tools") => {
            v.text() || v.list(spec::Node::text)
        }
        ("cursor", "icon") => v.text(),
        ("cursor", "color") => matches!(
            v.value.as_str(),
            "default"
                | "green"
                | "cyan"
                | "blue"
                | "purple"
                | "magenta"
                | "orange"
                | "yellow"
                | "red"
                | "brand"
        ),
        _ => return None,
    })
}

pub fn tools(value: &str, claude: bool) -> Option<&'static str> {
    if rx!(r"(?:^|[\s,])Bash(?:\(\*\))?(?:$|[\s,])").is_match(value) {
        return Some("SEC_BASH");
    }
    if rx!(r"(?:^|[\s,])(?:\*|[\w]+\(\*\)|mcp__\w+__\*)(?:$|[\s,])").is_match(value) {
        return Some("SEC_BROAD_TOOLS");
    }
    if claude
        && rx!(r"\([^)]*\)")
            .replace_all(value, "")
            .split([',', ' '])
            .filter(|t| !t.is_empty())
            .any(|t| {
                !t.starts_with("mcp__")
                    && !matches!(
                        t,
                        "Bash"
                            | "Read"
                            | "Write"
                            | "Edit"
                            | "Glob"
                            | "Grep"
                            | "Agent"
                            | "Task"
                            | "Skill"
                            | "TodoWrite"
                            | "WebFetch"
                            | "WebSearch"
                            | "AskUserQuestion"
                            | "NotebookEdit"
                            | "PowerShell"
                            | "TaskCreate"
                            | "TaskUpdate"
                            | "TaskList"
                            | "TaskGet"
                            | "ToolSearch"
                            | "ExitPlanMode"
                            | "EnterPlanMode"
                            | "TaskOutput"
                            | "TaskStop"
                            | "EnterWorktree"
                            | "ExitWorktree"
                            | "SendMessage"
                    )
            })
    {
        return Some("CLAUDE_TOOL");
    }
    None
}
pub fn hint(s: &str) -> bool {
    s.len() <= 120
        && !s.contains('\n')
        && rx!(r"^(?:[^\[\]<>]|\[[^\[\]]+\]|<[^<>]+>)+$").is_match(s)
}
pub fn model(s: &str) -> bool {
    rx!(r"^(?:inherit|default|opusplan|best|(?:haiku|opus|sonnet|claude-[a-zA-Z0-9._-]+)(?:\[1m\])?)$").is_match(s)
}

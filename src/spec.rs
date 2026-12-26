use super::*;
use unicode_normalization::UnicodeNormalization;
use yaml_rust2::{
    parser::{Event, Parser},
    scanner::TScalarStyle,
};

#[derive(Default)]
pub struct Node {
    line: usize,
    col: usize,
    pub value: String,
    string: bool,
    pub boolean: bool,
    map: bool,
    seq: bool,
    items: Vec<Node>,
}
impl Node {
    fn pairs(&self) -> impl Iterator<Item = (&Node, &Node)> {
        self.items
            .as_chunks::<2>()
            .0
            .iter()
            .filter(|_| self.map)
            .map(|p| (&p[0], &p[1]))
    }
    fn get(&self, key: &str) -> Option<&Node> {
        self.pairs().find(|(k, _)| k.value == key).map(|(_, v)| v)
    }
    pub fn text(&self) -> bool {
        self.string && !self.value.trim().is_empty()
    }
    pub fn list(&self, check: impl Fn(&Node) -> bool) -> bool {
        self.seq && !self.items.is_empty() && self.items.iter().all(check)
    }
    fn invalid_entry(&self) -> Option<&Node> {
        if !self.map {
            return Some(self);
        }
        self.pairs().find(|(_, v)| !v.string).map(|(k, _)| k)
    }
    fn hooks(&self) -> bool {
        self.map
            && !self.items.is_empty()
            && self.pairs().all(|(_, events)| {
                events.list(|event| {
                    event.get("hooks").is_some_and(|hooks| {
                        hooks.list(|h| {
                            h.get("type").is_some_and(|t| {
                                t.text()
                                    && (t.value != "command"
                                        || h.get("command").is_some_and(Node::text))
                            })
                        })
                    })
                })
            })
    }
}
// Consume marked events, rejecting aliases, explicit tags and anchors before
// any expansion. Positions belong to keys and values separately.
pub fn mapping(s: &str) -> Option<Node> {
    if s.len() > 65536 {
        return None;
    }
    let mut parser = Parser::new_from_str(s);
    let source_lines: Vec<_> = s.lines().collect();
    let mut stack: Vec<Node> = vec![];
    let mut root = None;
    loop {
        let (e, m) = parser.next_token().ok()?;
        let mut n = Node {
            line: m.line(),
            col: m.col() + 1,
            ..Default::default()
        };
        match e {
            Event::StreamStart | Event::DocumentStart | Event::DocumentEnd => continue,
            Event::StreamEnd => return root.filter(|r: &Node| r.map),
            Event::MappingStart(0, None) | Event::SequenceStart(0, None) => {
                if stack.len() >= 20 {
                    return None;
                }
                n.map = matches!(e, Event::MappingStart(..));
                n.seq = !n.map;
                stack.push(n);
                continue;
            }
            Event::MappingEnd | Event::SequenceEnd => {
                n = stack.pop()?;
                if n.map {
                    let mut seen = HashSet::new();
                    if n.pairs().any(|(k, _)| !k.string || !seen.insert(&k.value)) {
                        return None;
                    }
                }
            }
            Event::Scalar(v, style, 0, None) => {
                // YAML block scalars are reported at the indicator, not their first text line.
                if matches!(style, TScalarStyle::Literal | TScalarStyle::Folded) {
                    for i in (0..n.line.saturating_sub(1)).rev() {
                        let line = source_lines.get(i)?;
                        if line.trim().is_empty() {
                            continue;
                        }
                        if let Some(marker) = rx!(r"[|>][+0-9-]*\s*(?:#.*)?$").find(line) {
                            n.line = i + 1;
                            n.col = line[..marker.start()].chars().count() + 1;
                        }
                        break;
                    }
                }
                let plain = style == TScalarStyle::Plain;
                n.boolean = plain
                    && matches!(
                        v.as_str(),
                        "true" | "True" | "TRUE" | "false" | "False" | "FALSE"
                    );
                n.string=!plain||(!n.boolean&&!matches!(v.as_str(),""|"null"|"Null"|"NULL"|"~"|"<<"|".nan"|".NaN"|".inf"|"-.inf"|"+.inf")&&!rx!(r"^(?:[-+]?(?:0[xX][a-fA-F0-9_]+|0[oO][0-7_]+|0[bB][01_]+|(?:[0-9][0-9_]*\.?[0-9_]*|\.[0-9]+)(?:[eE][-+]?[0-9]+)?)|[0-9]{4}-[0-9]{1,2}-[0-9]{1,2}(?:[ Tt].*)?)$").is_match(&v));
                n.value = v;
            }
            _ => return None,
        }
        if let Some(top) = stack.last_mut() {
            top.items.push(n)
        } else if root.replace(n).is_some() {
            return None;
        }
    }
}
pub struct Document<'a> {
    pub manual: bool,
    pub header: &'a str,
    pub body: &'a str,
    pub start: usize,
    pub name: String,
    pub desc: String,
    pub issues: Vec<Issue>,
    pub evidence: HashMap<String, String>,
}
pub fn document<'a>(s: &'a str, folder: &str, profile: &str) -> Document<'a> {
    let mut d = Document {
        manual: false,
        header: "",
        body: s,
        start: 1,
        name: String::new(),
        desc: String::new(),
        issues: vec![],
        evidence: HashMap::new(),
    };
    let mut meta = None;
    if let Some(rest) = s.strip_prefix("---\n") {
        let mut off = 4;
        for (i, line) in rest.split_inclusive('\n').enumerate() {
            if line.trim_end_matches('\n') == "---" {
                meta = mapping(&s[4..off]);
                let end = off + line.len();
                d.header = &s[..end];
                d.body = &s[end..];
                d.start = i + 3;
                break;
            }
            off += line.len();
        }
    }
    let Some(meta) = meta else {
        d.issues.push(issue("SPEC_FRONTMATTER", 0, 0, ""));
        return d;
    };
    let fork = meta.get("context").is_some_and(|v| v.value == "fork");
    let manual = matches!(
        profile,
        "claude-code" | "cursor" | "github-copilot" | "opencode"
    ) && meta
        .get("disable-model-invocation")
        .is_some_and(|v| v.boolean && v.value.eq_ignore_ascii_case("true"));
    d.manual = if profile == "opencode" {
        meta.get("metadata")
            .and_then(|n| n.get("opencode/autoinvoke"))
            .map_or(manual, |n| n.value.eq_ignore_ascii_case("false"))
    } else {
        manual
    };
    for (key, id, msg) in [
        ("name", "SPEC_NAME", "Missing name."),
        (
            "description",
            "SPEC_DESCRIPTION",
            "Missing or non-text description.",
        ),
    ] {
        if key == "name" && matches!(profile, "antigravity" | "opencode") && meta.get(key).is_none()
        {
            d.name = folder.into();
            continue;
        }
        if meta.get(key).is_none() {
            d.issues.push(issue(id, 0, 0, ""));
            d.evidence.insert(id.into(), msg.into());
        }
    }
    for (k, v) in meta.pairs() {
        let key = k.value.as_str();
        let val = v.value.as_str();
        let len = val.chars().count();
        if key == "name" && !val.is_ascii() {
            d.issues
                .push(issue("PORTABILITY_NAME", v.line + 1, v.col, ""))
        }
        if let Some(ok) = hosts::extension(profile, key, v) {
            if !ok {
                d.issues.push(issue("HOST_FIELD", k.line + 1, k.col, ""));
                continue;
            }
            if key != "allowed-tools" {
                continue;
            }
        }
        if key == "allowed-tools" {
            for tool in std::iter::once(v).chain(&v.items).filter(|n| n.text()) {
                if let Some(id) = hosts::tools(&tool.value, profile == "claude-code") {
                    d.issues.push(issue(id, tool.line + 1, tool.col, ""))
                }
            }
            if profile == "github-copilot" {
                continue;
            }
        }
        if key == "name"
            && matches!(
                val,
                "helper" | "misc" | "utils" | "tool" | "stuff" | "my-skill"
            )
        {
            d.issues
                .push(issue("QUALITY_VAGUE_NAME", v.line + 1, v.col, ""))
        }
        if profile == "claude-code" {
            let action = rx!(
                r"(?i)^\s*(?:[-*] |\d+\. )?(?:review|check|find|write|create|run|summarize|analyze|research|return|generate|list|report|inspect|search|build|fix|read|explain|compare)\b"
            );
            let advisory = match key {
                "agent" if v.text() && !fork => Some("CLAUDE_AGENT_CONTEXT"),
                "context" if fork && !d.body.lines().any(|l| action.is_match(l)) => {
                    Some("CLAUDE_FORK_TASK")
                }
                "name" if matches!(val, "synced" | "anthropic-skills") => Some("CLAUDE_RESERVED"),
                "description" if rx!(r"(?i)^(i |we |you )").is_match(val) => Some("CLAUDE_STYLE"),
                "argument-hint" if v.text() && !hosts::hint(val) => Some("CLAUDE_HINT"),
                _ => None,
            };
            if let Some(id) = advisory {
                d.issues.push(issue(id, v.line + 1, v.col, ""));
                if !matches!(key, "name" | "description") {
                    continue;
                }
            }

            let valid = match key {
                "disable-model-invocation" | "user-invocable" => Some(v.boolean),
                "argument-hint" | "agent" => Some(v.text()),
                "model" => Some(hosts::model(val)),
                "effort" => Some(matches!(val, "low" | "medium" | "high" | "xhigh" | "max")),
                "shell" => Some(matches!(val, "bash" | "powershell")),
                "context" => Some(val == "fork"),
                "hooks" => Some(v.hooks()),
                "allowed-tools" if v.seq || val.contains(',') => {
                    Some(v.text() || v.list(Node::text))
                }
                _ => None,
            };
            if let Some(ok) = valid {
                d.issues.push(issue(
                    if ok {
                        "CLAUDE_EXTENSION"
                    } else {
                        "CLAUDE_FIELD"
                    },
                    k.line + 1,
                    k.col,
                    key,
                ));
                continue;
            }
        }
        let valid = match key {
            "name" => {
                d.evidence.insert(
                    "SPEC_NAME".into(),
                    if v.string && !val.is_empty() && val.len() <= 128 {
                        val.into()
                    } else {
                        "Invalid name or type.".into()
                    },
                );
                if v.text() {
                    d.name = val.nfkc().collect()
                }
                let n = &d.name;
                !n.is_empty()
                    && n.chars().count() <= 64
                    && !n.starts_with('-')
                    && !n.ends_with('-')
                    && !n.contains("--")
                    && n.to_lowercase() == *n
                    && rx!(r"^[\pL\pN-]+$").is_match(n)
                    && n.chars().eq(folder.nfkc())
            }
            "description" => {
                d.evidence.insert(
                    "SPEC_DESCRIPTION".into(),
                    if v.string {
                        format!("Description length: {len} characters.")
                    } else {
                        "Missing or non-text description.".into()
                    },
                );
                if v.text() {
                    d.desc = val
                        .split_whitespace()
                        .collect::<Vec<_>>()
                        .join(" ")
                        .to_lowercase();
                    if matches!(
                        d.desc.as_str(),
                        "test"
                            | "todo"
                            | "example"
                            | "helper"
                            | "a skill"
                            | "use when needed"
                            | "does stuff"
                            | "use this skill"
                            | "helps with tasks"
                            | "..."
                    ) {
                        d.issues
                            .push(issue("QUALITY_DESCRIPTION_TRIGGER", v.line + 1, v.col, ""))
                    }
                }
                v.text() && len <= 1024
            }
            "compatibility" => v.text() && len <= 500,
            "license" => v.string,
            "allowed-tools" => v.text() && !val.contains([',', '\n', '\t']),
            "metadata" => {
                if profile == "opencode" && v.map {
                    for (field, item) in v.pairs() {
                        if field.value == "opencode/autoinvoke" {
                            if !item.boolean && !matches!(item.value.as_str(), "true" | "false") {
                                d.issues
                                    .push(issue("HOST_FIELD", field.line + 1, field.col, ""))
                            }
                        } else if !item.string {
                            d.issues
                                .push(issue("SPEC_METADATA", field.line + 1, field.col, ""))
                        }
                    }
                } else if let Some(b) = v.invalid_entry() {
                    d.issues.push(issue("SPEC_METADATA", b.line + 1, b.col, ""))
                }
                continue;
            }
            _ => {
                d.issues.push(issue(
                    if profile == "codex" {
                        "CODEX_FRONTMATTER"
                    } else {
                        "SPEC_EXTRA_FIELD"
                    },
                    k.line + 1,
                    k.col,
                    if profile == "codex" { "" } else { key },
                ));
                continue;
            }
        };
        if !valid {
            d.issues.push(issue(
                &format!("SPEC_{}", key.to_uppercase().replace('-', "_")),
                v.line + 1,
                v.col,
                "",
            ))
        }
    }
    d
}
pub fn codex(s: &str, issues: &mut Vec<Issue>) -> (Vec<Link>, bool) {
    let mut links = vec![];
    let Some(root) = mapping(s) else {
        issues.push(issue("CODEX_MANIFEST", 0, 0, ""));
        return (links, false);
    };
    let mut ignored = vec![];
    let mut invalid = |n: &Node| issues.push(issue("CODEX_MANIFEST", n.line, n.col, ""));
    for (key, v) in root.pairs() {
        if !matches!(key.value.as_str(), "interface" | "policy" | "dependencies") {
            ignored.push(issue("CODEX_IGNORED", key.line, key.col, ""));
            continue;
        }
        if !v.map {
            invalid(v);
            continue;
        }
        for (k, _) in v.pairs() {
            if matches!(key.value.as_str(), "policy" | "dependencies")
                && k.value
                    != if key.value == "policy" {
                        "allow_implicit_invocation"
                    } else {
                        "tools"
                    }
            {
                ignored.push(issue("CODEX_IGNORED", k.line, k.col, ""))
            }
        }
        match key.value.as_str() {
            "interface" => {
                for (k, n) in v.pairs() {
                    if !matches!(
                        k.value.as_str(),
                        "display_name"
                            | "short_description"
                            | "icon_small"
                            | "icon_large"
                            | "brand_color"
                            | "default_prompt"
                    ) {
                        ignored.push(issue("CODEX_IGNORED", k.line, k.col, ""))
                    } else if !n.text() {
                        invalid(n)
                    } else if matches!(k.value.as_str(), "icon_small" | "icon_large") {
                        links.push(Link::new(&n.value, n.line))
                    }
                }
            }
            "policy" => {
                if let Some(n) = v.get("allow_implicit_invocation")
                    && !n.boolean
                {
                    invalid(n)
                }
            }
            "dependencies" => {
                if let Some(t) = v.get("tools").filter(|n| n.seq) {
                    for tool in &t.items {
                        for (k, _) in tool.pairs() {
                            if !matches!(
                                k.value.as_str(),
                                "type" | "value" | "description" | "transport" | "url"
                            ) {
                                ignored.push(issue("CODEX_IGNORED", k.line, k.col, ""))
                            }
                        }
                        if !tool.get("type").is_some_and(Node::text)
                            || !tool.get("value").is_some_and(Node::text)
                            || tool.invalid_entry().is_some()
                        {
                            invalid(tool)
                        }
                    }
                } else {
                    invalid(v)
                }
            }
            _ => invalid(v),
        }
    }
    issues.extend(ignored);
    let manual = root
        .get("policy")
        .and_then(|n| n.get("allow_implicit_invocation"))
        .is_some_and(|v| v.boolean && v.value.eq_ignore_ascii_case("false"));
    (links, manual)
}

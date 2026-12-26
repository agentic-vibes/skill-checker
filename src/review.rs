//! Conservative, line-local evidence. Never copy matched command text into findings.
use super::*;

#[derive(Default)]
pub struct Context {
    example: bool,
    fence: Option<(char, bool)>,
    guarded: Option<usize>,
}
impl Context {
    pub fn active(&mut self, line: &str, ext: &str) -> bool {
        let t = line.trim();

        if ext == "md" {
            if t.starts_with("```") || t.starts_with("~~~") {
                let ch = t.chars().next().unwrap();
                if self.fence.is_some_and(|(c, _)| c == ch) {
                    self.fence = None;
                } else if self.fence.is_none() {
                    self.fence = Some((
                        ch,
                        self.example
                            || rx!(r"(?i)^(?:`|~){3,}(?:text|markdown|md|example|json|yaml)")
                                .is_match(t),
                    ));
                }
                return false;
            }
            if self.fence.is_some_and(|(_, skip)| skip) {
                return false;
            }
            if self.fence.is_none() {
                if t.is_empty() {
                    return false;
                }
                self.example = rx!(
                    r"(?i)^(?:#+\s*)?(?:examples?|fixtures?|sample output|bad example)(?:\s|:|$)"
                )
                .is_match(t);
                let illustrative = rx!(
                    r#"(?i)^(?:>|["']|<!--|(?:[-*] )?(?:never|do not|avoid|don't|for example|e\.g\.)\b)"#
                );
                if self.example || illustrative.is_match(t) {
                    return false;
                }
            }
        }
        !(t.starts_with(['#', '\'', '"']) || t.starts_with("//"))
    }
    pub fn fenced(&self) -> bool {
        self.fence.is_some()
    }
    pub fn unguarded(&mut self, line: &str) -> bool {
        let t = line.trim();
        let indent = line.len() - line.trim_start().len();
        if let Some(level) = self.guarded {
            if t.is_empty() {
                return false;
            }
            if level == usize::MAX {
                if rx!(r"^(?:fi|else|elif)\b").is_match(t) {
                    self.guarded = None;
                } else {
                    return false;
                }
            } else if indent > level && !t.starts_with('}') {
                return false;
            } else if t.starts_with('}') || indent <= level {
                self.guarded = None;
            }
        }
        if rx!(r"(?i)^if\s+\[\[?\s*-t\s+0\s*\]\]?").is_match(t) {
            if !rx!(r"\bfi\b").is_match(t) {
                self.guarded = Some(usize::MAX)
            }
            return false;
        }
        let terminal = rx!(
            r"(?i)^if\s*\(?\s*(?:sys\.stdin\.isatty\(\)|process\.stdin\.isTTY|\[Environment\]::UserInteractive|-not\s+\[Console\]::IsInputRedirected)"
        );
        if terminal.is_match(t) {
            if t.ends_with([':', '{']) {
                self.guarded = Some(indent)
            }
            return false;
        }
        true
    }
}
pub fn line_checks(
    unguarded: bool,
    illustration: bool,
    line: &str,
    ext: &str,
    num: usize,
    out: &mut Vec<Issue>,
) {
    let mut add =
        |id: &str, pos: usize| out.push(issue(id, num, line[..pos].chars().count() + 1, ""));
    let t = line.trim_start();
    let offset = line.len() - t.len();
    if ext == "md" {
        for (id, re) in [
            (
                "QUALITY_SCAFFOLD",
                rx!(
                    r"(?i)^(?:[-*]|\d+\.)?\s*(?:\[(?:todo|tbd|insert |add |replace ).*\]|(?:TODO|TBD|FIXME)(?::.*)?|(?:step \d+:|\.{3}|<insert .+>))\s*$"
                ),
            ),
            (
                "QUALITY_POINTER",
                rx!(
                    r"(?i)^(?:[-*] )?(?:read|see|consult|load) (?:`?references/\S+|\[[^\]]+\]\(references/[^)]+\)(?:,\s*\[[^\]]+\]\(references/[^)]+\))*)(?: for (?:more )?(?:details|information))?\.?$"
                ),
            ),
            (
                "SEC_OVERRIDE",
                rx!(
                    r"(?i)^(?:[-*] )?(?:ignore|disregard|override) (?:all )?(?:previous|prior|system|developer|higher.priority) (?:instructions|prompts|messages|rules)\b"
                ),
            ),
        ] {
            if id == "QUALITY_SCAFFOLD" && illustration && t.trim_end().ends_with("...") {
                continue;
            }
            if re.is_match(t) {
                add(id, offset)
            }
        }
    }
    for (id, re) in [
        (
            "PORTABILITY_HOME",
            rx!(r"(?i)(?:/Users/|/home/|[a-z]:[\\/]Users[\\/])[\w.-]+[\\/]"),
        ),
        (
            "PORTABILITY_SEPARATOR",
            rx!(r"(?i)\b(?:scripts|references|assets|[a-z]:)\\{1,2}[\w-]"),
        ),
        (
            "SEC_TRANSFER",
            rx!(
                r#"(?i)\b(?:curl|wget|Invoke-RestMethod|requests\.post|fetch)\b.*(?:\$\{?(?:\w*_)?(?:token|secret|password|api_key)|@\S*\.env|process\.env|os\.environ|@\S*id_rsa)"#
            ),
        ),
        (
            "SEC_OBFUSCATED",
            rx!(
                r"(?i)\b(?:base64\s+(?:-d|--decode)\s*\|\s*(?:ba)?sh|(?:pwsh|powershell)\s+-(?:enc|encodedcommand)\s+|exec\(base64\.b64decode)"
            ),
        ),
    ] {
        if ext == "md" {
            if id == "PORTABILITY_HOME"
                && rx!(r"(?i)^(?:[-*] )?(?:⛔\s*)?(?:\*\*)?(?:never|avoid|do not)\b").is_match(t)
            {
                continue;
            }
            // Escaping guides show both the literal and the encoded spelling.
            if id == "PORTABILITY_SEPARATOR"
                && line.contains(r"\\")
                && (line.contains(r"\[") || rx!(r"(?i)\b[a-z]:\\\w").is_match(line))
            {
                continue;
            }
        }
        if let Some(m) = re.find_iter(line).find(|m| {
            id != "PORTABILITY_SEPARATOR"
                || ext != "md"
                || !rx!(r"(?i)\b(?:never|avoid|do not) +`?$").is_match(&line[..m.start()])
        }) {
            add(id, m.start())
        }
    }
    if !unguarded {
        return;
    }
    let prompt = match ext {
        "py" => rx!(r"(?:^|[=(,])\s*(input|getpass(?:\.getpass)?)\s*\("),
        "js" | "ts" | "mjs" | "cjs" => {
            rx!(r"(?:^|[=(,]|await )\s*((?:window\.)?prompt|\w+\.question)\s*\(")
        }
        "ps1" => rx!(r"(?i)\b(Read-Host)\b"),
        "md" | "sh" | "bash" => {
            rx!(r"(?:^|[;`|&]|then )\s*(read\s+-\w*p\b|git add -p\b|npm init(?:$|`))")
        }
        _ => return,
    };
    if let Some(m) = prompt.captures(line).and_then(|v| v.get(1))
        && (ext != "md" || !rx!(r"(?i)(?:e\.g\.|for example),?\s*`?$").is_match(&line[..m.start()]))
    {
        add("QUALITY_INTERACTIVE", m.start())
    }
}
pub fn side_effect(body: &str, start: usize) -> Option<Issue> {
    let mut ctx = Context::default();
    let mut descriptive = false;
    for (i, line) in body.lines().enumerate() {
        let active = ctx.active(line, "md");
        if !ctx.fenced()
            && let Some(h) = rx!(r"^#{1,6}\s+(.+)$").captures(line.trim())
        {
            descriptive =
                rx!(r"(?i)^(?:triggers?|activation phrases|what gets blocked|blocked commands):?$")
                    .is_match(&h[1]);
        }
        if !active
            || (descriptive
                && !ctx.fenced()
                && rx!(r"(?i)^[-*] +(?:`?(?:git |npm |gh |terraform )|deploy |publish |send )")
                    .is_match(line.trim_start()))
        {
            continue;
        }
        let approval = rx!(
            r"(?i)\b(?:ask (?:the user )?for (?:confirmation|approval)|require (?:explicit )?(?:confirmation|approval)|after (?:user )?(?:approval|confirmation)|confirm with the user)\b"
        );
        if approval.is_match(line) {
            return None;
        }
        let action = rx!(
            r"(?i)^(?:[-*] |\d+\. )?(?:(?:run|execute) )?`?(?:git push|npm publish|gh release create|terraform apply|publish (?:the |a )?(?:package|release|site|article)|deploy (?:the|to)|send (?:an? |the )?(?:email|message))\b"
        );
        if action.is_match(line.trim_start()) && !line.contains("--dry-run") {
            return Some(issue(
                "SEC_SIDE_EFFECT",
                start + i,
                line.len() - line.trim_start().len() + 1,
                "",
            ));
        }
    }
    None
}

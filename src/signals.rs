use super::*;
use patterns::*;
fn dynamic(line: &str, continued: bool, md: bool) -> Option<usize> {
    let pattern = if md { md_invocation() } else { invocation() };
    if let Some(m) = pattern.captures(line) {
        return m.iter().skip(1).flatten().next().map(|x| x.start());
    }
    let mut off = 0;
    let mut in_test = false;
    for m in substitution().captures_iter(line) {
        let v = m.get(1)?;
        let segment = &line[off..v.start()];
        off = v.start();
        let (open, close) = (segment.rfind("[["), segment.rfind("]]"));
        if open != close {
            in_test = open > close
        }
        if in_test
            || continued && m.get(0)?.start() == 0
            || md && v.as_str().contains('`')
            || v.as_str().starts_with('"') != v.as_str().ends_with('"')
            || comparison().is_match(&line[v.end()..])
        {
            continue;
        }
        return Some(off);
    }
    None
}
fn cleanup(line: &str, name: &str) -> bool {
    if name.is_empty() {
        return false;
    }
    let Some(cmd) = line
        .strip_suffix(" EXIT")
        .or_else(|| line.strip_suffix(" RETURN"))
    else {
        return false;
    };
    ["rm -rf ", "rm -rf -- "].iter().any(|prefix| {
        cmd == format!("trap \"{prefix}'${name}'\"") || cmd == format!("trap '{prefix}\"${name}\"'")
    })
}
pub fn scan(s: &str, ext: &str) -> Vec<Issue> {
    inspect(s, ext, false, None).issues
}

#[derive(Default)]
pub struct Evidence {
    pub issues: Vec<Issue>,
    pub wrappers: HashSet<String>,
    pub deferred: Vec<Issue>,
}

pub fn inspect(
    s: &str,
    ext: &str,
    template: bool,
    inherited: Option<&HashSet<String>>,
) -> Evidence {
    let mut evidence = Evidence::default();
    let Evidence {
        issues: out,
        wrappers,
        deferred,
    } = &mut evidence;
    let js = matches!(ext, "js" | "mjs" | "cjs" | "ts");
    let mut printing = false;
    let md = ext == "md";
    let bash = matches!(ext, "sh" | "bash");
    let mut context = review::Context::default();
    let ctx = if bash {
        shell::evidence(s)
    } else {
        HashMap::new()
    };
    let risky = if md { md_risk() } else { risk() };
    let (mut temp, mut continued, mut argument, mut example) = ("", false, false, false);
    for (i, line) in s.split('\n').enumerate() {
        if out.len() + deferred.len() > 100_000 {
            break;
        }
        let num = i + 1;
        if let Some(m) = secret().find(line) {
            out.push(issue(
                "SEC_SECRET_PATTERN",
                num,
                line[..m.start()].chars().count() + 1,
                "",
            ))
        }
        let trim = line.trim();
        let c = ctx.get(&i).copied().unwrap_or_default();
        let data = c.data || argument && test_payload().is_match(trim);
        argument = bash && !continued && test_call().is_match(trim);
        if bash && trim.starts_with('#') {
            continue;
        }
        let cleanup = c.cleanup || bash && !continued && cleanup(trim, temp);
        if bash && !trim.is_empty() {
            temp = if continued {
                ""
            } else {
                temp_assignment()
                    .captures(trim)
                    .and_then(|m| m.get(1))
                    .map_or("", |x| x.as_str())
            }
        }
        let advisory =
            md && (prohibition().is_match(trim) || example && trim == "git reset --hard HEAD~1");
        example = md && example_comment().is_match(trim);
        let masked;
        let line = if md
            && !advisory
            && line.contains('…')
            && let Some(m) = placeholder().find(line)
        {
            out.push(issue(
                "SEC_COMMAND_EXAMPLE",
                num,
                line[..m.start()].chars().count() + 2,
                "",
            ));
            masked = placeholder()
                .replace_all(line, |m: &regex::Captures| " ".repeat(m[0].chars().count()));
            &*masked
        } else {
            line
        };
        let active = context.active(line, ext) && !c.help && !c.test && !data;
        if active
            && matches!(
                ext,
                "md" | "sh" | "bash" | "py" | "js" | "ts" | "mjs" | "cjs" | "ps1"
            )
        {
            review::line_checks(
                context.unguarded(line),
                template || context.fenced(),
                line,
                ext,
                num,
                out,
            );
        }
        if md && active && wrappers.len() < 16 {
            // A document can explicitly define a runner as shorthand for a bundled script.
            let definition = rx!(
                r"(?i)\bevery\s+`(npx (?:@[\w.-]+/)?[\w.-]+) [^`]+`[^`]*\bmeans\s+`node (?:\S+/)?scripts/[\w./-]+\.(?:mjs|js|cjs)\b"
            );
            if let Some(m) = definition.captures(line) {
                wrappers.insert(m[1].to_owned());
            }
        }
        let mut emit = |mut id: &str, pos: usize, msg: &str| {
            let mut detail = msg.to_string();
            if c.help {
                id = "SEC_COMMAND_EXAMPLE";
                detail.clear()
            }
            if id == "SEC_RISKY_COMMAND" {
                if c.trap {
                    id = "SEC_TRAP_QUOTING";
                    detail.clear()
                } else if c.reclaim {
                    id = "SEC_LOCK_RECLAIM";
                    detail.clear()
                } else if data {
                    id = "SEC_TEST_DATA"
                } else if cleanup {
                    id = "SEC_TEMP_CLEANUP"
                }
            }
            if matches!(id, "SEC_DYNAMIC_COMMAND" | "SEC_RISKY_COMMAND") {
                if c.test {
                    detail = format!("{detail} Inside a self-test function.")
                        .trim()
                        .into()
                }
                if advisory {
                    id = "SEC_COMMAND_EXAMPLE"
                }
            }
            out.push(issue(id, num, line[..pos].chars().count() + 1, &detail))
        };
        if let Some(pos) = dynamic(line, continued, md) {
            emit("SEC_DYNAMIC_COMMAND", pos, "")
        }
        continued = line.trim_end_matches('\r').ends_with('\\');
        if let Some(m) = risky.find(line) {
            let tip = if m.as_str().starts_with("rm") {
                "Check the target of recursive removal."
            } else if m.as_str().starts_with("git") {
                "A hard reset can discard local changes."
            } else {
                "Check whether downloaded content reaches a shell."
            };
            emit("SEC_RISKY_COMMAND", m.start(), tip)
        }
        if let Some(m) = privilege().find(line) {
            emit("SEC_PRIVILEGE", m.start(), "")
        }
        // A multiline console message can show a command without invoking it.
        let mut literal_end = 0;
        if js {
            let text = if printing {
                Some(line)
            } else {
                trim.strip_prefix("console.log(`")
            };
            if let Some(text) = text {
                let end = text.find('`').into_iter().chain(text.find("${")).min();
                printing = end.is_none();
                literal_end = line.len() - text.len() + end.unwrap_or(text.len());
            }
        }
        if active || c.help {
            let mut pending = false;
            for m in pin().find_iter(line).filter(|m| m.start() >= literal_end) {
                let cmd = m.as_str().trim_end_matches([' ', '\t', '`', ';']);
                if wrappers.contains(cmd) {
                    continue;
                }
                if inherited.is_some_and(|names| names.contains(cmd)) {
                    if !pending {
                        deferred.push(issue(
                            "QUALITY_SCRIPT_PIN",
                            num,
                            line[..m.start()].chars().count() + 1,
                            "",
                        ));
                        pending = true;
                    }
                    continue;
                }
                emit("QUALITY_SCRIPT_PIN", m.start(), "");
                break;
            }
        }
    }
    evidence
}

use super::*;
use pulldown_cmark::{Event, LinkType, Parser, Tag};

pub fn runtime_name(name: &str) -> &str {
    match name {
        "python3" => "python",
        "pwsh" => "powershell",
        n => n,
    }
}

pub fn runtimes(s: &str) -> HashSet<String> {
    let requirement =
        rx!(r"(?i)^(?:compatibility:|.*\b(?:requires?|prerequisites|requirements|install)\b)");
    let mut declared = HashSet::new();
    for line in s.lines() {
        let all = requirement.is_match(line);
        for m in rx!(r"(?i)\b(python3?|node|bash|sh|ruby|php|pwsh|powershell)\b(?:\.js)?(\s+v?\d+(?:\.\d+)*\+?)?").captures_iter(line) {
            if all || m.get(2).is_some() {
                declared.insert(runtime_name(&m[1].to_ascii_lowercase()).to_owned());
            }
        }
    }
    declared
}

pub fn markdown(s: &str, start: usize, c: &Config, issues: &mut Vec<Issue>) -> Vec<Link> {
    let declared = runtimes(s);
    let mut links = vec![];
    let mut context = review::Context::default();
    let mut marker = "";
    let mut opening = 0;
    let mut offsets = vec![];
    let mut off = 0;
    for (i, line) in s.split_inclusive('\n').enumerate() {
        offsets.push(off);
        off += line.len();
        let l = line.trim_end_matches(['\n', '\r']);
        let n = start + i;
        let active = context.active(l, "md");
        if let Some(m) = rx!(r"^ {0,3}(`{3,}|~{3,})(.*)$").captures(l) {
            let fence = m.get(1).unwrap().as_str();
            if marker.is_empty() && (!fence.starts_with('`') || !m[2].contains('`')) {
                marker = fence;
                opening = n
            } else if fence.starts_with(marker) && m[2].trim().is_empty() {
                marker = ""
            }
            continue;
        }
        let resources = rx!(
            r#"(^|[ \t`'"]|<this skill's directory>/)((?:\./)?(scripts|references|assets)[/\\][^\s`'"()]+)"#
        );
        for m in resources.captures_iter(l) {
            let before = &l[..m.get(2).unwrap().start()];
            let invocation = rx!(
                r#"(?i)(?:^|[ `])(?:run|execute|through|via|bash|sh|node|python3?|ruby|php|pwsh|powershell) +[`'"]?$"#
            );
            let explicit = &m[3] == "scripts"
                && (before.trim().is_empty() || !marker.is_empty() || invocation.is_match(before));
            let command = before.trim_end_matches(['`', '\'', '"']);
            let runtime = rx!(r"(?i)(?:^|[ `])(python3?|node|ruby|php|pwsh|powershell|bash|sh) +$")
                .captures(command)
                .map(|v| v[1].to_lowercase())
                .filter(|name| {
                    active
                        && !declared.contains(runtime_name(name))
                        && !(&m[3] == "references" && m[2].ends_with(".md"))
                });
            let direct = active
                && &m[3] == "scripts"
                && m[2].starts_with("./")
                && !m[2]
                    .trim_end_matches(['.', ',', ';', ':'])
                    .to_ascii_lowercase()
                    .ends_with(".ps1")
                && (command.trim().is_empty()
                    || rx!(r"(?i)(?:^| )(?:run|execute) +$").is_match(command));
            links.push(Link {
                direct,
                runtime,
                relative: true,
                mention: !explicit,
                ..Link::new(m[2].trim_end_matches(['.', ',', ';', ':']), n)
            });
        }
        if marker.is_empty() {
            for m in rx!(r"`([A-Za-z0-9_-]+\.md)`").captures_iter(l) {
                links.push(Link {
                    mention: true,
                    ..Link::new(&m[1], n)
                })
            }
        }
        for prefix in c.aliases.keys().rev() {
            let mut rest = l;
            while let Some((a, z)) = rest.split_once(prefix) {
                rest = z;
                if !a.is_empty() && !a.ends_with(|ch| " \t`(>[\"'*".contains(ch)) {
                    continue;
                }
                let tail = z.split(|ch| " \t`)]\"',;|".contains(ch)).next().unwrap();
                if !tail.is_empty() {
                    links.push(Link::new(
                        &format!("{}{}", prefix, tail.trim_end_matches(['.', ':'])),
                        n,
                    ))
                }
            }
        }
    }
    if !marker.is_empty() {
        issues.push(issue("QUALITY_MARKDOWN_FENCE", opening, 0, ""))
    }
    for (e, range) in Parser::new(s).into_offset_iter() {
        if let Event::Start(
            Tag::Link {
                link_type,
                dest_url,
                ..
            }
            | Tag::Image {
                link_type,
                dest_url,
                ..
            },
        ) = e
        {
            let line = if matches!(link_type, LinkType::Autolink | LinkType::Email)
                || s[range.start..].starts_with("[]")
                || s[range.start..].starts_with("![]")
            {
                0
            } else {
                start
                    + offsets
                        .partition_point(|p| *p <= range.start)
                        .saturating_sub(1)
            };
            links.push(Link::new(&dest_url, line))
        }
    }
    links
}
pub fn imports(data: &str, ext: &str) -> Vec<Link> {
    let python_j_q = rx!(
        r##"["']jq["'].*["']-L["']\s*,\s*str\((?:HERE|SCRIPT_DIR|Path\(__file__\)\.resolve\(\)\.parent)\)"##
    );
    let python_import =
        rx!(r##"^(?:from\s+\.?([A-Za-z_]\w*)\s+import\s+|import\s+([A-Za-z_]\w*)(?:\s|,|$))"##);
    let php_import =
        rx!(r##"\b__DIR__\s*\.\s*['"]/([a-zA-Z0-9_./-]+\.(?:php(?:\.fixture)?|py|sh|jq))['"]"##);
    let jq_module = rx!(r##"\b(?:include|import)\s+"([a-zA-Z0-9_./+-]+)"\s*(?:;|as\s)"##);
    let shell_path = rx!(
        r##""(?:\$\{?([A-Za-z_]\w*)\}?|\$\(dirname "\$\{BASH_SOURCE\[0\]\}"\)|\$\(cd "\$\(dirname "\$\{BASH_SOURCE\[0\]\}"\)" && pwd\))/([a-zA-Z0-9_./-]+\.(?:sh|py|php|jq))""##
    );
    let js_import = rx!(
        r##"^(?:(?:import|export)\s+(?:[^;'"]+\s+from\s+)?|(?:[^\s;]+\s+[\w$]+\s*=\s*)?require\(\s*)['"](\.\.?/[a-zA-Z0-9_./-]+\.(?:js|ts|mjs|cjs))['"]"##
    );
    let shell_dir =
        rx!(r##"^([A-Za-z_]\w*)="\$\(cd "\$\(dirname "\$\{BASH_SOURCE\[0\]\}"\)" && pwd\)"$"##);
    let mut links = vec![];
    let mut dir = "";
    for (i, l) in data.lines().enumerate() {
        let line = l.trim();
        if line.is_empty() || line.starts_with('#') || line.starts_with("//") {
            continue;
        }
        let mut add = |p: &str| {
            links.push(Link {
                mention: true,
                import: true,
                ..Link::new(p, i + 1)
            })
        };
        let jq = match ext {
            "py" => {
                if let Some(m) = python_import.captures(line) {
                    add(&format!("{}.py", m.get(1).or(m.get(2)).unwrap().as_str()))
                }
                line.contains("-L") && python_j_q.is_match(line)
            }
            "php" => {
                for m in php_import.captures_iter(line) {
                    add(&m[1])
                }
                false
            }
            "js" | "ts" | "mjs" | "cjs" => {
                if let Some(m) = js_import.captures(line) {
                    add(&m[1])
                }
                false
            }
            "sh" => {
                if let Some(m) = shell_dir.captures(line) {
                    dir = m.get(1).unwrap().as_str()
                } else if line.strip_prefix(dir).is_some_and(|s| s.starts_with('=')) {
                    dir = ""
                }
                for m in shell_path.captures_iter(line) {
                    if m.get(1).is_none_or(|v| v.as_str() == dir) {
                        add(&m[2])
                    }
                }
                !dir.is_empty() && line.contains("jq ") && line.contains(&format!("-L \"${dir}\""))
            }
            "jq" => true,
            _ => break,
        };
        if jq {
            for m in jq_module.captures_iter(line) {
                add(&format!("{}.jq", &m[1]))
            }
        }
    }
    links
}

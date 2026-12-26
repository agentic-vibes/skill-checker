use super::*;
use scan::{Kind, Scan};
pub fn clean(s: &str) -> String {
    let mut value = patterns::secret()
        .replace_all(s, "[REDACTED]")
        .replace("##[", "# #[");
    while value.contains("::") {
        value = value.replace("::", ": :")
    }
    rx!(r"[\p{Cc}\p{Cf}\p{Zl}\p{Zp}]")
        .replace_all(&value, " ")
        .into_owned()
}
pub fn advice(c: &Config, f: &Finding) -> Value {
    let r = &f.rule;
    let id = r.id.as_str();
    let mut actual = r.message.as_str();
    let mut expected = r.suggestion.clone();
    let mut fix = r.suggestion.as_str();
    let mut confidence = if matches!(r.category.as_str(), "spec" | "project") {
        "high"
    } else {
        "medium"
    };
    let mut verification =
        "Repeat the same check and confirm the finding is resolved without new findings.";
    match id {
        "REF_MISSING" => {
            actual = f.target.split('#').next().unwrap();
            expected = "An existing local resource inside the scan root.".into();
            fix = "Correct the reference or supply the missing resource. Check whether it is generated."
        }
        "REF_EXTERNAL" => {
            actual = &f.detail;
            expected =
                "The shared resource must remain available when the skill is installed.".into();
            confidence = "high"
        }
        "REF_ESCAPE" => {
            expected = "A regular file inside the authorized root, without symbolic links.".into();
            fix = "Check the link base. Use a project-relative file or an explicit web URL for a remote page."
        }
        "REF_DYNAMIC" | "RESOURCE_ORPHAN" => {
            confidence = "low";
            expected = "A statically verifiable local reference.".into()
        }
        "REF_DEPTH" => expected = format!("Markdown reachable in at most {} links.", c.max(id, 3)),
        "REF_CYCLE" => expected = "No circular document references.".into(),
        "QUALITY_BODY_LINES" | "QUALITY_BODY_TOKENS" => {
            let (limit, unit) = if id == "QUALITY_BODY_LINES" {
                (500, "lines")
            } else {
                (5000, "estimated tokens")
            };
            actual = &f.detail;
            confidence = "high";
            expected = format!("Fewer than {} {unit}.", c.max(id, limit))
        }
        "SPEC_DESCRIPTION" => expected = "Nonblank text of at most 1024 Unicode characters.".into(),
        "SPEC_EXTRA_FIELD" => {
            actual = &f.detail;
            expected = format!("A supported frontmatter field for profile {}.", c.profile)
        }
        "SPEC_FILE" | "LAYOUT_ENTRY" => {
            expected = "A regular file named SKILL.md at the skill root.".into()
        }
        "LAYOUT_NESTED" => {
            expected = "Independent skill directories with no enclosing skill.".into();
            confidence = "high"
        }
        "LAYOUT_RESOURCE" => {
            expected = format!("A directory named {}/.", base(&f.path).to_lowercase());
            confidence = "high"
        }
        "QUALITY_SCRIPT_PIN" => expected = "Pinned dependencies and noninteractive steps.".into(),
        "SEC_TRAP_QUOTING" => {
            expected =
                "Cleanup treats the path as one argument even when it contains an apostrophe."
                    .into();
            verification = "Repeat cleanup in a disposable directory containing an apostrophe. Check exit status and remaining files."
        }
        "SEC_LOCK_RECLAIM" => {
            expected =
                "A live holder retains exclusive access even when acquisition is delayed.".into();
            verification = "Test two writers with the first paused beyond the retry threshold. Confirm the second cannot enter while the first holds the lock."
        }
        "SEC_RISKY_COMMAND" => {
            expected =
                "Explicitly scoped destructive operations and reviewed code before execution."
                    .into()
        }
        "SEC_DYNAMIC_COMMAND" => expected = "A known command with reviewed arguments.".into(),
        "SEC_PRIVILEGE" => expected = "The minimum privileges needed for this operation.".into(),
        "SEC_SECRET_PATTERN" => {
            expected = "No embedded credentials.".into();
            verification =
                "Verify removal without printing credentials. Review rotation separately."
        }
        "SEC_TEST_DATA" | "SEC_TEMP_CLEANUP" | "SEC_COMMAND_EXAMPLE" | "CLAUDE_EXTENSION" => {
            verification = "Review the context before changing an intentional construct."
        }
        _ => (),
    }
    let mut a = json!({"rule":clean(id),"severity":r.severity,"status":f.status,"file":clean(&f.path),"line":f.line,"column":f.column,"fingerprint":f.fingerprint});
    if !f.reason.is_empty() {
        a["suppressionReason"] = json!(clean(&f.reason))
    }
    a.as_object_mut().unwrap().extend(json!({"actual":clean(actual),"expected":clean(&expected),"candidates":[],"relatedTests":[],"fix":clean(fix),"confidence":confidence,"verification":verification,"category":r.category,"source":clean(&r.source)}).as_object().unwrap().clone());
    a
}
type Index = HashMap<String, Vec<String>>;
fn index(
    s: &mut Scan,
    dir: &str,
    depth: usize,
    files: &mut Index,
    tests: &mut Index,
) -> Result<(), ()> {
    for (n, k) in s.entries(dir, depth)? {
        let p = join(dir, &n);
        if n == ".git" || n.to_lowercase().starts_with(".env") || s.c.skip(&p) {
            continue;
        }
        if k == Kind::Directory {
            index(s, &p, depth + 1, files, tests)?;
            continue;
        }
        if k != Kind::File {
            continue;
        }
        if let Some(list) = files.get_mut(&n)
            && list.len() < 5
            && s.stat(&p) == Kind::File
        {
            list.push(s.display(&p))
        }
        if !rx!(r"(?i)(?:^|/)(?:(?:tests?|specs?|__tests__)/.*|(?:test_.*|.*(?:test|[._-]spec)))\.(?:php|py|go|rs|js|ts|jsx|tsx|mjs|cjs|java|rb|sh|cs|ps1)$").is_match(&p){continue}
        for (i, line) in s.read(&p)?.lines().enumerate() {
            for token in rx!(r"[\pL\pN_./-]+").find_iter(line) {
                if let Some(list) = tests.get_mut(token.as_str())
                    && list.len() < 5
                {
                    let loc = format!("{}:{}", s.display(&p), i + 1);
                    if list.last() != Some(&loc) {
                        list.push(loc)
                    }
                }
            }
        }
    }
    Ok(())
}
fn reference(c: &Config, from: &str, to: &str) -> String {
    for (k, v) in c.aliases.iter().rev() {
        if let Some(t) = to.strip_prefix(&format!("{}/", join(".", v))) {
            return format!("{k}{t}");
        }
    }
    let mut a = parent(from).split('/').filter(|s| *s != ".").peekable();
    let mut b = to.split('/').peekable();
    while a.peek().is_some() && a.peek() == b.peek() {
        a.next();
        b.next();
    }
    a.map(|_| "..").chain(b).collect::<Vec<_>>().join("/")
}
pub fn enrich(s: &mut Scan, findings: &mut [Finding]) -> Result<(), ()> {
    let mut files = Index::new();
    let mut tests = Index::new();
    let filename = |raw: &str| {
        base(
            &percent_encoding::percent_decode_str(raw)
                .decode_utf8_lossy()
                .replace('\\', "/"),
        )
        .to_owned()
    };
    for f in findings.iter().filter(|f| !f.advice.is_null()) {
        tests.entry(f.path.clone()).or_default();
        if f.rule.id == "REF_MISSING" {
            let raw = f.target.split('#').next().unwrap();
            files.entry(filename(raw)).or_default();
            tests.entry(raw.into()).or_default();
        }
    }
    if tests.is_empty() {
        return Ok(());
    }
    index(s, ".", 0, &mut files, &mut tests)?;
    for f in findings.iter_mut().filter(|f| !f.advice.is_null()) {
        let a = &mut f.advice;
        let mut related = &tests[&f.path];
        if f.rule.id == "REF_MISSING" {
            let raw = f.target.split('#').next().unwrap();
            let candidates = &files[&filename(raw)];
            a["candidates"] = json!(candidates.iter().map(|x| clean(x)).collect::<Vec<_>>());
            if !tests[raw].is_empty() {
                related = &tests[raw]
            }
            match candidates.as_slice() {
                [] => (),
                [to] => {
                    let target = reference(s.c, &f.path, to);
                    a["fix"] = json!(clean(&format!(
                        "Verify the candidate and update the reference. Suggested Markdown target: {}.",
                        quote_v1(&target)
                    )));
                    if !tests[raw].is_empty() {
                        a["confidence"] = json!("high")
                    }
                }
                _ => {
                    a["fix"] = json!(
                        "Compare the matching filenames and verify the intended resource before updating the reference."
                    );
                    a["confidence"] = json!("low")
                }
            }
        }
        if !related.is_empty() {
            a["relatedTests"] = json!(related.iter().map(|x| clean(x)).collect::<Vec<_>>());
            a["verification"] = json!(format!(
                "{} Review and run the related tests.",
                a["verification"].as_str().unwrap()
            ))
        }
    }
    Ok(())
}
fn rank(s: &str) -> u8 {
    match s {
        "error" => 0,
        "warning" => 1,
        _ => 2,
    }
}
fn agent(r: Report, verbose: bool) -> Value {
    let mut result = json!({"complete":r.complete});
    if !r.complete {
        result["reason"] = json!(clean(&r.reason))
    }
    result["summary"] = json!(r.summary);
    if verbose {
        let mut details: Vec<_> = r.findings.into_iter().map(|f| f.advice).collect();
        details.sort_by_key(|v| rank(v["severity"].as_str().unwrap()));
        result["findings"] = json!(details);
        return result;
    }
    if r.findings.is_empty() {
        return result;
    }
    let mut columns = vec!["line", "column", "fingerprint"];
    if r.summary.suppressed > 0 {
        columns.push("suppressionReason?")
    }
    result["columns"] = json!(columns);
    let mut counts = HashMap::new();
    for f in &r.findings {
        *counts.entry(&f.fingerprint[..8]).or_insert(0usize) += 1
    }
    let mut groups = Vec::new();
    let mut by_rule = HashMap::new();
    let mut by_message = HashMap::new();
    for f in &r.findings {
        let id = &f.rule.id;
        let g=*by_rule.entry((id,&f.status)).or_insert_with(||{
 groups.push(json!({"rule":id,"severity":f.rule.severity,"status":f.status,"matches":[],"fix":clean(&f.rule.suggestion)}));groups.len()-1});
        let matches = groups[g]["matches"].as_array_mut().unwrap();
        let i = *by_message.entry((g, &f.rule.message)).or_insert_with(|| {
            matches.push(json!({"message":f.rule.message,"files":{}}));
            matches.len() - 1
        });
        let fp = &f.fingerprint[..8];
        let mut row = json!([
            f.line,
            f.column,
            if counts[fp] == 1 { fp } else { &f.fingerprint }
        ]);
        if !f.reason.is_empty() {
            row.as_array_mut().unwrap().push(json!(f.reason))
        }
        matches[i]["files"]
            .as_object_mut()
            .unwrap()
            .entry(&f.path)
            .or_insert_with(|| json!([]))
            .as_array_mut()
            .unwrap()
            .push(row);
    }
    groups.sort_by_key(|g| rank(g["severity"].as_str().unwrap()));
    result["groups"] = Value::Array(groups);
    result
}
fn encode(v: &impl Serialize) -> Result<(), String> {
    let encoded = serde_json::to_string(v).map_err(|_| "Cannot write report.")?;
    println!(
        "{}",
        encoded
            .replace('&', "\\u0026")
            .replace('<', "\\u003c")
            .replace('>', "\\u003e")
            .replace('\u{2028}', "\\u2028")
            .replace('\u{2029}', "\\u2029")
    );
    Ok(())
}
pub fn write(
    mut r: Report,
    format: &str,
    verbose: bool,
    selector: Option<&str>,
) -> Result<(), String> {
    if let Some(prefix) = selector {
        if !r.complete {
            return Err(format!("incomplete scan: {}", clean(&r.reason)));
        }
        let mut matches = r
            .findings
            .iter()
            .filter(|f| f.fingerprint.starts_with(prefix));
        let f = matches
            .next()
            .ok_or("finding not found. Repeat check with the same paths, profile and config")?;
        if matches.next().is_some() {
            return Err(
                "ambiguous fingerprint. Use the full fingerprint from check --verbose".into(),
            );
        }
        return encode(&f.advice);
    }
    for f in &mut r.findings {
        f.path = clean(&f.path);
        f.rule.message = clean(&f.rule.message);
        f.rule.id = clean(&f.rule.id);
        f.reason = clean(&f.reason)
    }
    if format == "agent" {
        return encode(&agent(r, verbose));
    }
    if format == "json" {
        for (p, mut m) in std::mem::take(&mut r.skill_metrics) {
            let mut key = clean(&p);
            let mut i = 2;
            while r.skill_metrics.contains_key(&key) {
                key = format!("{} ({i})", clean(&p));
                i += 1
            }
            m.deepest_example = clean(&m.deepest_example);
            r.skill_metrics.insert(key, m);
        }
        return encode(&r);
    }
    for f in r.findings {
        let rule = f.rule;
        let id = rule.id;
        let mut loc = f.path.clone();
        let mut pos = String::new();
        if f.line > 0 {
            loc += &format!(":{}", f.line);
            pos += &format!(",line={}", f.line);
            if f.column > 0 {
                loc += &format!(":{}", f.column);
                pos += &format!(",col={}", f.column)
            }
        }
        if !f.reason.is_empty() {
            println!("suppressed {loc} {id} ({})", f.reason);
            continue;
        }
        let mut msg = format!("{} {}", rule.message, rule.suggestion);
        if verbose {
            msg += &format!(" [{} {} {}]", rule.category, f.status, rule.source)
        }
        if format == "github" {
            let prop = |s: &str| {
                s.replace('%', "%25")
                    .replace(':', "%3A")
                    .replace(',', "%2C")
            };
            let level = if rule.severity == "info" {
                "notice"
            } else {
                &rule.severity
            };
            println!(
                "::{level} file={},title={}{pos}::{}",
                prop(&f.path),
                prop(&id),
                msg.replace('%', "%25")
            )
        } else {
            println!("{loc} {} {id} {msg}", rule.severity)
        }
    }
    if !r.complete {
        println!("Incomplete: {}", r.reason)
    }
    let a = r.summary;
    let m = r.metrics;
    println!(
        "{} skills, {} errors, {} warnings, {} info, {} suppressed | estimated tokens: {} metadata, {} body, {} resources, {} total",
        a.skills,
        a.errors,
        a.warnings,
        a.info,
        a.suppressed,
        m.metadata_tokens,
        m.body_tokens,
        m.resource_tokens,
        m.total_tokens
    );
    Ok(())
}

#[cfg(test)]
mod tests {
    use super::*;
    #[test]
    fn duplicate_short_id_and_locations() {
        let mut r = Report {
            complete: true,
            ..Default::default()
        };
        let empty = agent(
            Report {
                complete: true,
                ..Default::default()
            },
            false,
        );
        assert!(empty.get("groups").is_none() && empty.get("columns").is_none());
        for (i, msg) in ["first", "first", "second"].iter().enumerate() {
            let mut f = Finding {
                rule: Rule {
                    id: "REF_MISSING".into(),
                    severity: "error".into(),
                    message: msg.to_string(),
                    ..Default::default()
                },
                status: "checked".into(),
                path: "x.md".into(),
                line: if i == 1 { 9 } else { 7 },
                column: 3,
                fingerprint: format!("1234abcd{i:056x}"),
                ..Default::default()
            };
            if i == 1 {
                f.reason = "generated".into();
                r.summary.suppressed += 1
            }
            r.findings.push(f);
        }
        let v = agent(r, false);
        let matches = &v["groups"][0]["matches"];
        assert_eq!(matches.as_array().unwrap().len(), 2);
        let rows = &matches[0]["files"]["x.md"];
        assert_eq!(rows[0][2].as_str().unwrap().len(), 64);
        assert_eq!(rows[1][3], "generated");
        assert_eq!(rows[0][0], 7);
        assert_eq!(rows[0][1], 3)
    }
    #[test]
    fn ambiguous_explanation() {
        let mut r = Report {
            complete: true,
            ..Default::default()
        };
        for n in 0..2 {
            r.findings.push(Finding {
                fingerprint: format!("abcd1234{n:056x}"),
                ..Default::default()
            })
        }
        assert!(
            write(r, "agent", false, Some("abcd1234"))
                .unwrap_err()
                .contains("ambiguous")
        );
        let token = format!("ghp_{}", "x".repeat(36));
        assert_eq!(
            clean(&format!(":::error::\x1b{token}")),
            ": : :error: : [REDACTED]"
        );
    }
}

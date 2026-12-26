use serde::Deserialize;
use serde_json::Value;
use sha2::{Digest, Sha256};
use std::{collections::BTreeMap, fs, path::Path, process::Command};

fn write(root: &Path, path: &str, data: &str) {
    assert!(
        path.split('/')
            .all(|part| !matches!(part, ".." | "") && !part.contains([':', '\\']))
    );
    let p = root.join(path);
    fs::create_dir_all(p.parent().unwrap()).unwrap();
    fs::write(p, data).unwrap();
}
fn run(root: &Path, args: &[&str], code: i32) -> String {
    let r = Command::new(env!("CARGO_BIN_EXE_skill-checker"))
        .current_dir(root)
        .args(args)
        .output()
        .unwrap();
    assert_eq!(
        r.status.code(),
        Some(code),
        "{args:?} {}",
        String::from_utf8_lossy(&r.stderr)
    );
    assert_eq!(r.stderr.is_empty(), code != 2, "{args:?}");
    String::from_utf8(r.stdout).unwrap()
}
fn json(s: &str) -> Value {
    serde_json::from_str(s).unwrap()
}
#[derive(Deserialize)]
struct Case {
    args: Vec<String>,
    files: BTreeMap<String, Value>,
    code: i32,
    digest: String,
    stderr: String,
    rules: Vec<String>,
}

// Go beta.8 snapshots with reviewed changes listed in distribution-review.md.
// Normalize only toolVersion. Executable bits are available on Unix.
#[test]
fn go_compatibility() {
    let mut count = 0;
    for (i, line) in include_str!("compatibility.jsonl").lines().enumerate() {
        let case: Case = serde_json::from_str(line).unwrap();
        let tmp = tempfile::tempdir().unwrap();
        for (p, v) in case.files {
            let data = if let Some(s) = v.as_str() {
                s.to_owned()
            } else {
                format!(
                    "{}{}{}",
                    v[0].as_str().unwrap(),
                    v[1].as_str()
                        .unwrap()
                        .repeat(v[2].as_u64().unwrap() as usize),
                    v[3].as_str().unwrap()
                )
            };
            write(tmp.path(), &p, &data)
        }
        let r = Command::new(env!("CARGO_BIN_EXE_skill-checker"))
            .current_dir(tmp.path())
            .args(&case.args)
            .output()
            .unwrap();
        assert_eq!(
            r.status.code(),
            Some(case.code),
            "case {}: {:?}",
            i + 1,
            case.args
        );
        assert_eq!(r.stderr, case.stderr.as_bytes(), "case {}", i + 1);
        let output = String::from_utf8(r.stdout).unwrap().replacen(
            &format!("\"toolVersion\":\"{}\"", env!("CARGO_PKG_VERSION")),
            "\"toolVersion\":\"0.1.0-beta.8\"",
            1,
        );
        let digest: String = Sha256::digest(output.as_bytes())
            .iter()
            .map(|b| format!("{b:02x}"))
            .collect();
        assert_eq!(
            digest,
            if !cfg!(unix) && i == 43 {
                "19a024b5751db0c632dd324e2dc98b26431c08f5999361b4904cef9f178dd7c0"
            } else {
                &case.digest
            },
            "case {} expected {:?}, got {output}",
            i + 1,
            case.rules
        );
        count += 1
    }
    assert_eq!(count, 160)
}
const HEADER: &str =
    "---\nname: good\ndescription: Check database migrations before rollout.\n---\n";
#[test]
fn levels_and_overrides() {
    let d = tempfile::tempdir().unwrap();
    let root = d.path();
    write(root, "good/SKILL.md", &format!("{HEADER}[run](run.sh)"));
    write(
        root,
        "good/run.sh",
        r#"trap "rm -rf '$tmp'" EXIT
eval "$cmd"
npm install -g example"#,
    );
    write(root, "policy.yaml", "version: 1\nlevel: 2\n");
    for (level, code, errors) in [
        ("0", 0, 0),
        ("1", 1, 1),
        ("2", 1, 2),
        ("3", 1, 3),
        ("", 1, 2),
        ("4", 2, 0),
        ("-1", 2, 0),
    ] {
        let mut args = vec!["check", "--format", "json", "--config", "policy.yaml"];
        if !level.is_empty() {
            args.extend(["--level", level])
        }
        args.push("good");
        let text = run(root, &args, code);
        if code != 2 {
            let r = json(&text);
            assert_eq!(r["summary"]["errors"], errors);
            assert_eq!(r["summary"]["warnings"], 3 - errors);
            assert_eq!(r["findings"][0]["id"], "SEC_TRAP_QUOTING");
            assert_eq!(r["findings"][0]["line"], 1)
        }
    }
    write(
        root,
        "policy.yaml",
        "version: 1\nlevel: 3\nrules: {SEC_TRAP_QUOTING: {severity: info}}",
    );
    assert!(
        run(
            root,
            &[
                "rules",
                "explain",
                "--config",
                "policy.yaml",
                "SEC_TRAP_QUOTING"
            ],
            0
        )
        .contains(" info ")
    );
}
#[test]
fn explain_and_repair() {
    let d = tempfile::tempdir().unwrap();
    let root = d.path();
    write(
        root,
        "policy.yaml",
        "version: 1\nreference-aliases: {'<commands>/': commands/}\n",
    );
    write(root, "commands/_shared/run.sh", "# sample");
    write(root, "tests/use.php", "example\nscripts/run.sh");
    write(
        root,
        "skills/good/SKILL.md",
        &format!("{HEADER}Run `scripts/run.sh`."),
    );
    let short = json(&run(
        root,
        &["check", "--config", "policy.yaml", "skills"],
        1,
    ));
    let fp = short["groups"][0]["matches"][0]["files"]["skills/good/SKILL.md"][0][2]
        .as_str()
        .unwrap();
    assert_eq!(fp.len(), 8);
    let full = json(&run(
        root,
        &["check", "--verbose", "--config", "policy.yaml", "skills"],
        1,
    ));
    let f = &full["findings"][0];
    assert_eq!(f["confidence"], "high");
    assert_eq!(f["line"], 5);
    assert_eq!(f["relatedTests"][0], "tests/use.php:2");
    assert_eq!(f["candidates"][0], "commands/_shared/run.sh");
    assert!(f["fix"].as_str().unwrap().contains("<commands>/_shared"));
    for key in [fp, f["fingerprint"].as_str().unwrap()] {
        assert_eq!(
            &json(&run(
                root,
                &["explain", "--config", "policy.yaml", key, "skills"],
                0
            )),
            f
        )
    }
    write(
        root,
        "skills/good/SKILL.md",
        &format!("{HEADER}Run `<commands>/_shared/run.sh`."),
    );
    run(root, &["check", "--config", "policy.yaml", "skills"], 0);
    assert!(
        run(
            root,
            &["explain", "--config", "policy.yaml", fp, "skills"],
            2
        )
        .is_empty()
    );
}
#[test]
fn command_contract_and_untrusted_output() {
    let d = tempfile::tempdir().unwrap();
    let root = d.path();
    for args in [
        "",
        "check --bad",
        "check --profile typo .",
        "check",
        "check --format wrong .",
        "check --format json missing",
        "rules",
        "rules other",
        "rules explain BAD",
        "fix",
    ] {
        run(root, &args.split_whitespace().collect::<Vec<_>>(), 2);
    }
    for args in [
        "--version",
        "--help",
        "check --help",
        "rules list",
        "rules list --verbose",
        "rules explain SPEC_NAME",
    ] {
        assert!(!run(root, &args.split_whitespace().collect::<Vec<_>>(), 0).is_empty())
    }
    let token = format!("ghp_{}", "Z".repeat(36));
    let data = format!("{HEADER}{token}\n[doc](bad%0A%3A%3Aerror%3A%3A{token}.md)");
    write(root, "good/SKILL.md", &data);
    for format in ["agent", "text", "json", "github"] {
        let args = ["check", "--format", format, "good"];
        let out = run(root, &args, 1);
        assert!(
            !out.contains(&token)
                && !out.contains("::error::")
                && !out.contains(root.to_str().unwrap())
        );
        assert_eq!(out, run(root, &args, 1));
        if format == "agent" {
            assert_eq!(json(&out)["groups"][0]["rule"], "REF_ESCAPE");
            assert_eq!(out, run(root, &["check", "good"], 1))
        }
    }
    assert_eq!(
        fs::read_to_string(root.join("good/SKILL.md")).unwrap(),
        data
    )
}
#[test]
fn suppression_identity_and_shadow() {
    let d = tempfile::tempdir().unwrap();
    let root = d.path();
    for scope in ["one", "two"] {
        write(
            root,
            &format!("{scope}/good/SKILL.md"),
            &format!("{HEADER}[missing](absent.md)"),
        )
    }
    write(root, "policy.yaml", "version: 1");
    let args = [
        "check",
        "--config",
        "policy.yaml",
        "--format",
        "json",
        "one",
        "two",
    ];
    let r = json(&run(root, &args, 1));
    assert!(
        r["findings"]
            .as_array()
            .unwrap()
            .iter()
            .any(|f| f["id"] == "CATALOG_SHADOW")
    );
    let fp = r["findings"][0]["fingerprint"].as_str().unwrap();
    write(
        root,
        "policy.yaml",
        &format!(
            "version: 1\nsuppress:\n  - {{id: REF_MISSING, path: one/good/SKILL.md, line: 5, reason: generated, fingerprint: {fp}}}"
        ),
    );
    assert_eq!(json(&run(root, &args, 1))["summary"]["suppressed"], 1);
    write(
        root,
        "one/good/SKILL.md",
        &format!("{HEADER}[missing](changed.md)"),
    );
    assert_eq!(json(&run(root, &args, 1))["summary"]["suppressed"], 0)
}
#[test]
fn boundaries() {
    let d = tempfile::tempdir().unwrap();
    let root = d.path();
    write(
        root,
        "good/SKILL.md",
        &format!("{HEADER}[env](.env) [escape](%2e%2e/%2e%2e/key.md)"),
    );
    for limits in ["files: 1", "bytes: 2"] {
        write(
            root,
            "policy.yaml",
            &format!("version: 1\nlimits: {{{limits}}}"),
        );
        assert_eq!(
            json(&run(root, &["check", "--config", "policy.yaml", "."], 2))["complete"],
            false
        )
    }
    #[cfg(unix)]
    {
        std::os::unix::fs::symlink(root, root.join("good/loop")).unwrap();
        let r = json(&run(root, &["check", "good"], 2));
        assert_eq!(r["groups"][0]["rule"], "REF_ESCAPE");
    }
}

#[test]
fn red_green() {
    for (name, rule, line, count) in [
        ("code-review-github", "REF_MISSING", 5, 1),
        ("api-guide", "SPEC_DESCRIPTION", 3, 1),
        ("agents-sdk", "QUALITY_SCRIPT_PIN", 5, 1),
        ("create-branch", "SPEC_EXTRA_FIELD", 4, 1),
        ("openai-docs", "REF_ESCAPE", 5, 1),
        ("writing-skills", "REF_MISSING", 5, 2),
        ("composition-patterns", "SPEC_NAME", 2, 1),
    ] {
        let d = tempfile::tempdir().unwrap();
        let root = d.path();
        if name == "code-review-github" {
            write(
                root,
                "commands/_shared/code-review-github/post-inline-review.sh",
                "# fixture only\n",
            )
        }
        for (state, n) in [("red", count), ("green", 0)] {
            let body =
                fs::read_to_string(format!("testdata/regressions/{name}/{state}.md")).unwrap();
            let p = format!("skills/{name}/SKILL.md");
            write(root, &p, &body);
            for format in ["json", "agent"] {
                let v = json(&run(
                    root,
                    &["check", "--fail-on", "warning", "--format", format, "."],
                    if n > 0 { 1 } else { 0 },
                ));
                assert_eq!(
                    v["summary"][if rule == "QUALITY_SCRIPT_PIN" {
                        "warnings"
                    } else {
                        "errors"
                    }],
                    n,
                    "{name}"
                );
                if format == "json" {
                    let hits = v["findings"].as_array().unwrap();
                    assert_eq!(hits.len(), n);
                    for f in hits {
                        assert_eq!(f["id"], rule);
                        assert_eq!(f["line"], line);
                        assert!(f["path"].as_str().unwrap().ends_with(&p))
                    }
                }
            }
        }
    }
}
#[test]
fn evidence_scope_and_limits() {
    let d = tempfile::tempdir().unwrap();
    let root = d.path();
    write(root, "good/SKILL.md", &format!("{HEADER}[run](run.sh)"));
    write(root, "policy.yaml", "version: 1");
    #[cfg(unix)]
    {
        let outer = tempfile::tempdir().unwrap();
        write(outer.path(), "run.sh", "private");
        write(outer.path(), "checks_test.go", "run.sh");
        std::os::unix::fs::symlink(outer.path(), root.join("tests")).unwrap();
        std::os::unix::fs::symlink(outer.path().join("run.sh"), root.join("run.sh")).unwrap();
    }
    let args = ["check", "--config", "policy.yaml", "--verbose", "good"];
    let f = json(&run(root, &args, 1));
    assert_eq!(f["findings"][0]["candidates"], serde_json::json!([]));
    assert_eq!(f["findings"][0]["relatedTests"], serde_json::json!([]));
    for dir in ["a", "b", "c", "d", "e", "f"] {
        write(root, &format!("{dir}/run.sh"), "# example")
    }
    let f = json(&run(root, &args, 1));
    assert_eq!(
        f["findings"][0]["candidates"],
        serde_json::json!(["a/run.sh", "b/run.sh", "c/run.sh", "d/run.sh", "e/run.sh"])
    );
    assert_eq!(f["findings"][0]["confidence"], "low");
    write(root, "policy.yaml", "version: 1\nlimits: {files: 5}");
    assert_eq!(json(&run(root, &args, 2))["complete"], false);
    write(
        root,
        "good/SKILL.md",
        &format!("{}Review.", HEADER.replace("good", "other")),
    );
    let v = json(&run(
        &root.join("good"),
        &["check", "--format", "json", "."],
        1,
    ));
    let f = json(&run(
        &root.join("good"),
        &["explain", v["findings"][0]["fingerprint"].as_str().unwrap()],
        0,
    ));
    assert_eq!(f["actual"], "other");
}
#[test]
fn instruction_chain() {
    let d = tempfile::tempdir().unwrap();
    let root = d.path();
    write(root, "good/SKILL.md", &format!("{HEADER}[run](../run.inc)"));
    write(root, "run.inc", "A dynamic entry.");
    write(root, "agent.md", "[again](run.inc)");
    write(root, "folder.inc/child", "");
    for (path, id) in [
        ("agent.md", "REF_CYCLE"),
        ("missing.md", "REF_MISSING"),
        ("folder.inc", "REF_MISSING"),
        ("link.md", "REF_ESCAPE"),
    ] {
        if path == "link.md" {
            #[cfg(unix)]
            std::os::unix::fs::symlink(root.join("agent.md"), root.join(path)).unwrap();
            #[cfg(not(unix))]
            continue;
        }
        write(
            root,
            "policy.yaml",
            &format!("version: 1\ninstruction-links:\n  run.inc: [{path}]\n"),
        );
        let r = json(&run(
            root,
            &[
                "check",
                "--config",
                "policy.yaml",
                "--format",
                "json",
                "good",
            ],
            if id == "REF_CYCLE" { 0 } else { 1 },
        ));
        assert!(
            r["findings"]
                .as_array()
                .unwrap()
                .iter()
                .any(|f| f["id"] == id)
        );
    }
}

#[test]
fn unicode_fingerprints_match_go() {
    let tmp = tempfile::tempdir().unwrap();
    for (name, expected) in [
        (
            "pr\u{30c}iklad",
            "7f291c6ceb74a1f2525dfe7364cdda97283722d4d72c3989b21d81670806f9df",
        ),
        (
            "pre\u{a0}fix",
            "810083723e94864c653e4dedb1b58429cd44cb7ce4a5f4288d67ba39f0c2bf91",
        ),
        (
            "emoji🕵️",
            "71cc9638023c29f7ef80eb71fbd50543ba18a90c34562770f8df4dff622122d8",
        ),
    ] {
        write(
            tmp.path(),
            &format!("{name}/SKILL.md"),
            "---\nname: bad\ndescription: Check files when asked.\n---\nRun checks.\n",
        );
        let out = json(&run(tmp.path(), &["check", "--format", "json", name], 1));
        assert_eq!(out["findings"][0]["fingerprint"], expected);
    }
}

use super::*;
use std::fs;
use std::hint::black_box;
use std::time::{Duration, Instant};

#[test]
fn shell_context() {
    for line in include_str!("../tests/shell.jsonl").lines() {
        let (name, src, id, test): (String, String, String, bool) =
            serde_json::from_str(line).unwrap();
        let hits = signals::scan(&src, "sh");
        assert_eq!(hits.len(), 1, "{name}: {hits:?}");
        assert_eq!(hits[0].0, id, "{name}");
        assert_eq!(hits[0].3.contains("self-test"), test, "{name}");
    }
    for (label, id) in [
        ("Example only (destructive)", "SEC_COMMAND_EXAMPLE"),
        ("Run before deploying", "SEC_RISKY_COMMAND"),
    ] {
        let hits = signals::scan(
            &format!("```bash\n# {label}\ngit reset --hard HEAD~1\n```"),
            "md",
        );
        assert_eq!(hits[0].0, id)
    }
}
#[test]
fn yaml_and_hosts() {
    for s in [
        "a: &a [*a]",
        "a: 1\na: 2",
        "a: !run test",
        "a: b\n---\nb: c",
        &format!("a: {}{}", "[".repeat(200), "]".repeat(200)),
        &"x".repeat(65537),
    ] {
        assert!(spec::mapping(s).is_none(), "{s}")
    }
    for (k, ok) in [
        ("allowed-tools: [Read, Write]", true),
        ("allowed-tools: [1]", false),
        ("allowed-tools: []", false),
        (
            "hooks: {PreToolUse: [{hooks: [{type: command, command: example}]}]}",
            true,
        ),
        ("hooks: {PreToolUse: [{hooks: [{type: command}]}]}", false),
        ("hooks: {PreToolUse: [{}]}", false),
        ("hooks: {PreToolUse: false}", false),
        ("hooks: {}", false),
    ] {
        let s = format!("---\nname: good\ndescription: foo\n{k}\n---\n");
        assert_eq!(
            spec::document(&s, "good", "claude-code").issues[0].0,
            if ok {
                "CLAUDE_EXTENSION"
            } else {
                "CLAUDE_FIELD"
            }
        );
    }
    for s in [
        "[",
        "interface: {icon_small: true}",
        "policy: 0",
        "dependencies: {}",
        "dependencies: {tools: [wrong]}",
        "policy: {allow_implicit_invocation: 1}",
    ] {
        let mut issues = vec![];
        spec::codex(s, &mut issues);
        assert_eq!(issues[0].0, "CODEX_MANIFEST")
    }
    for (name, desc, extra, expected) in [
        ("-no", "ok", "", "SPEC_NAME"),
        ("a--b", "ok", "", "SPEC_NAME"),
        ("no-", "ok", "", "SPEC_NAME"),
        ("good", &"a".repeat(1025), "", "SPEC_DESCRIPTION"),
        (
            "good",
            "okay",
            &format!("compatibility: {}", "a".repeat(501)),
            "SPEC_COMPATIBILITY",
        ),
        ("good", "okay", "metadata: {version: '1'}", ""),
        ("ｇood", "okay", "", "PORTABILITY_NAME"),
        ("český", "okay", "", "PORTABILITY_NAME"),
        ("good", "foo---bar", "", ""),
        ("good", "foo", "metadata: {x: 1}", "SPEC_METADATA"),
        ("good", "foo", "name: bad", "SPEC_FRONTMATTER"),
    ] {
        let s = format!("---\nname: {name}\ndescription: {desc}\n{extra}\n---\n");
        let d = spec::document(&s, if name == "ｇood" { "good" } else { name }, "standard");
        assert_eq!(
            d.issues.iter().map(|x| x.0.as_str()).collect::<String>(),
            expected
        )
    }
}
#[test]
fn invalid_policy() {
    let d = tempfile::tempdir().unwrap();
    let file = d.path().join("config.yaml");
    let check = |s: &str| {
        fs::write(&file, format!("version: 1\n{s}")).unwrap();
        assert!(
            Config::load(file.to_str().unwrap(), &HashMap::new()).is_err(),
            "{s}"
        )
    };
    for item in [
        "unknown: true",
        "version: 2",
        "profile: unknown",
        "fail-on: never",
        "limits: {depth: 0}",
        "exclude: ['[']",
        "rules: {DELETED: {max: 2}}",
        "rules: {SPEC_FILE: {severity: warning}}",
        "rules: {REF_ESCAPE: {max: 1}}",
        "custom-rules: [{id: SPEC_NAME}]",
        "reference-aliases: {'@x/': ../outside}",
        "suppress: [{id: REF_MISSING, path: file}]",
        "rules: {REF_ESCAPE: {severity: typo}}",
        "custom-rules: [{id: TEST, command: touch}]",
        "level: 4",
        "level: -1",
    ] {
        check(item)
    }
    for target in [
        "../outside.md",
        "*.inc",
        "run.sh",
        "/abs.md",
        "a/../b.inc",
        "a%2fb.md",
        "./guide.md",
        "guide.md#section",
        "~user/doc.md",
        "a`b.md",
    ] {
        check(&format!(
            "instruction-links:\n  good/SKILL.md: ['{target}']"
        ))
    }
}
#[test]
fn module_hints() {
    for (ext, s, want) in [
        (
            "sh",
            r#"DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
jq -L "$DIR" 'include "stats"; .'"#,
            "stats.jq",
        ),
        ("sh", r#"jq -L "$UNKNOWN" 'include "stats"; .'"#, ""),
        (
            "py",
            r#"run("jq", "-L", str(OTHER), 'include "stats"; .')"#,
            "",
        ),
        ("jq", "import \"util\" as x;", "util.jq"),
        ("jq", "# include \"unused\";", ""),
    ] {
        let links = parse::imports(s, ext);
        assert!(links.iter().all(|l| l.import));
        assert_eq!(
            links.iter().map(|l| l.target.as_str()).collect::<String>(),
            want
        )
    }
}
#[test]
fn threaded_scans_and_advice() {
    let tmp = tempfile::tempdir().unwrap();
    let dir = tmp.path().join("good");
    fs::create_dir(&dir).unwrap();
    fs::write(
        dir.join("SKILL.md"),
        "---\nname: good\ndescription: Demo.\n---\n[a](a.md) [b](b.md)",
    )
    .unwrap();
    let paths = [dir.to_string_lossy().to_string()];
    let c = Config::load("", &HashMap::new()).unwrap();
    let run = |sel| scan::analyze(&c, "", &paths, false, sel);
    let expected = serde_json::to_value(run(None)).unwrap();
    std::thread::scope(|scope| {
        for _ in 0..4 {
            scope.spawn(|| {
                let report = run(Some(""));
                assert_eq!(report.findings.len(), 2);
                assert!(report.findings.iter().all(|f| !f.advice.is_null()));
                assert_eq!(serde_json::to_value(report).unwrap(), expected);
            });
        }
    });
}
#[test]
fn fuzz_document_and_path() {
    let c = Config::load("", &HashMap::new()).unwrap();
    let seeds = [
        "---\nname: example\n---\n[a](a.md)",
        "---\r\nx: &x [*x]\r\n---",
        "../x",
        "%2fetc",
        "a\\b",
        "file://x",
        "a.md",
    ];
    let mut x = 1u64;
    let start = Instant::now();
    let budget = Duration::from_secs(
        std::env::var("FUZZ_SECONDS")
            .ok()
            .and_then(|v| v.parse().ok())
            .unwrap_or_default(),
    );
    let mut i = 0;
    let d = tempfile::tempdir().unwrap();
    let root = d.path().join("good");
    fs::create_dir(&root).unwrap();
    let paths = [root.to_string_lossy().into_owned()];
    while i < seeds.len() * 8 || start.elapsed() < budget {
        let mut bytes = seeds[i % seeds.len()].as_bytes().to_vec();
        if i >= seeds.len() {
            for _ in 0..(i % 12 + 1) {
                x ^= x << 13;
                x ^= x >> 7;
                x ^= x << 17;
                bytes.insert(x as usize % (bytes.len() + 1), x as u8)
            }
        }
        let text = String::from_utf8_lossy(&bytes);
        let doc = spec::document(&text, "example", "standard");
        parse::markdown(doc.body, doc.start, &c, &mut vec![]);
        fs::write(
            root.join("SKILL.md"),
            format!("---\nname: good\ndescription: Review changes.\n---\n[link]({text})"),
        )
        .unwrap();
        for f in scan::analyze(&c, "", &paths, false, None).findings {
            assert!(!Path::new(&f.path).is_absolute() && !f.path.contains(&paths[0]))
        }
        i += 1;
    }
}

#[test]
#[ignore = "performance measurement"]
fn benchmark_shell_context() {
    use std::fmt::Write;
    for n in [10, 500] {
        let mut src = String::from("self_test() { f0; }\n");
        for i in 0..n {
            writeln!(
                src,
                "f{i}() {{\n local tmp\n tmp=$(mktemp -d)\n f{}\n rm -rf -- \"$tmp\"\n}}",
                i + 1
            )
            .unwrap()
        }
        measure(&format!("shell/{n}"), || {
            assert_eq!(signals::scan(black_box(&src), "sh").len(), n)
        });
    }
}
#[test]
#[ignore = "performance measurement"]
fn benchmark_catalog() {
    let tmp = tempfile::tempdir().unwrap();
    for i in 0..1000 {
        let n = format!("skill-{i:04}");
        let dir = tmp.path().join(&n);
        fs::create_dir(&dir).unwrap();
        fs::write(dir.join("SKILL.md"),format!("---\nname: {n}\ndescription: Check database migrations before rollout.\n---\nReview the migration.\n{n}")).unwrap()
    }
    let paths = [tmp.path().to_string_lossy().into_owned()];
    let c = Config::load("", &HashMap::new()).unwrap();
    measure("catalog/1000", || {
        let r = scan::analyze(&c, "", &paths, false, None);
        assert!(r.complete && r.summary.skills == 1000)
    });
}
fn measure(name: &str, mut run: impl FnMut()) {
    run();
    let start = Instant::now();
    let mut n = 0;
    while n < 3 || start.elapsed() < Duration::from_secs(1) {
        run();
        n += 1;
    }
    println!(
        "{name}: {n} iterations, {:?}/iteration",
        start.elapsed() / n
    )
}

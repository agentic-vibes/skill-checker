#![forbid(unsafe_code)]
use serde::{Deserialize, Serialize};
use serde_json::{Value, json};
use sha2::{Digest, Sha256};
use std::{
    collections::{BTreeMap, HashMap, HashSet, VecDeque},
    io::{Read, Write},
    path::Path,
};

macro_rules! rx {
    ($pattern:expr) => {{
        static R: std::sync::LazyLock<regex::Regex> =
            std::sync::LazyLock::new(|| regex::Regex::new($pattern).unwrap());
        &*R
    }};
}
mod catalog;
mod config;
mod dependencies;
mod graph;
mod hosts;
mod parse;
mod patterns;
mod report;
mod review;
mod scan;
mod shell;
mod signals;
mod spec;
use config::Config;
use report::clean;
const VERSION: &str = env!("CARGO_PKG_VERSION");
const HELP: &str = include_str!("help.txt");
#[derive(Default, Serialize, Deserialize, Clone)]
struct Rule {
    id: String,
    category: String,
    severity: String,
    message: String,
    suggestion: String,
    source: String,
}
fn zero(n: &usize) -> bool {
    *n == 0
}
#[derive(Default, Serialize)]
struct Finding {
    #[serde(flatten)]
    rule: Rule,
    path: String,
    #[serde(skip_serializing_if = "zero")]
    line: usize,
    #[serde(skip_serializing_if = "zero")]
    column: usize,
    status: String,
    fingerprint: String,
    #[serde(rename = "suppressionReason", skip_serializing_if = "String::is_empty")]
    reason: String,
    #[serde(skip)]
    detail: String,
    #[serde(skip)]
    target: String,
    #[serde(skip)]
    advice: Value,
}
#[derive(Default, Serialize)]
struct Summary {
    skills: usize,
    errors: usize,
    warnings: usize,
    info: usize,
    suppressed: usize,
}
#[derive(Default, Serialize)]
#[serde(rename_all = "camelCase")]
struct Metrics {
    #[serde(skip_serializing_if = "zero")]
    deep_resources: usize,
    #[serde(skip_serializing_if = "zero")]
    deepest_depth: usize,
    #[serde(skip_serializing_if = "String::is_empty")]
    deepest_example: String,
    method: &'static str,
    metadata_tokens: usize,
    body_tokens: usize,
    resource_tokens: usize,
    total_tokens: usize,
    body_lines: usize,
    remote_links: usize,
}
impl Metrics {
    fn new() -> Self {
        Self {
            method: "estimated: ceil(unicode-code-points/4)",
            ..Self::default()
        }
    }
}
#[derive(Default, Serialize)]
#[serde(rename_all = "camelCase")]
struct Report {
    #[serde(skip)]
    graph: dependencies::Graph,
    schema_version: u8,
    tool_version: &'static str,
    profiles: Vec<String>,
    complete: bool,
    #[serde(skip_serializing_if = "String::is_empty")]
    reason: String,
    summary: Summary,
    findings: Vec<Finding>,
    metrics: Metrics,
    skill_metrics: BTreeMap<String, Metrics>,
}
#[derive(Default, Clone)]
struct Link {
    target: String,
    line: usize,
    direct: bool,
    runtime: Option<String>,
    policy: bool,
    import: bool,
    mention: bool,
    relative: bool,
}
impl Link {
    fn new(target: &str, line: usize) -> Self {
        Self {
            target: target.into(),
            line,
            ..Self::default()
        }
    }
}
type Issue = (String, usize, usize, String);
fn issue(id: &str, l: usize, c: usize, d: &str) -> Issue {
    (id.into(), l, c, d.into())
}
fn base(p: &str) -> &str {
    p.rsplit('/').next().unwrap_or(p)
}
fn parent(p: &str) -> &str {
    p.rsplit_once('/').map_or(".", |t| t.0)
}
fn join(root: &str, p: &str) -> String {
    let mut v = vec![];
    for x in root.split('/').chain(p.split('/')) {
        match x {
            "" | "." => (),
            ".." if v.last().is_some_and(|s| *s != "..") => {
                v.pop();
            }
            _ => v.push(x),
        }
    }
    if v.is_empty() {
        ".".into()
    } else {
        v.join("/")
    }
}
fn tokens(s: &str) -> usize {
    s.chars().count().div_ceil(4)
}
fn digest(s: &str) -> String {
    Sha256::digest(s.as_bytes())
        .iter()
        .map(|b| format!("{b:02x}"))
        .collect()
}
fn run(input_args: Vec<std::ffi::OsString>) -> Result<u8, String> {
    let mut args = input_args
        .into_iter()
        .skip(1)
        .map(|v| v.into_string().expect("invalid argument encoding"))
        .peekable();
    let mut cmd = args.next().ok_or(HELP)?;
    match cmd.as_str() {
        "update" => {
            let check = match (args.next().as_deref(), args.next()) {
                (None, None) => false,
                (Some("--check"), None) => true,
                (Some("--help" | "-h"), None) => {
                    println!(
                        "Usage: skill-checker update [--check]\nInstall the latest stable GitHub release. Use --check to check availability only."
                    );
                    return Ok(0);
                }
                _ => return Err("Usage: skill-checker update [--check]".into()),
            };
            return Ok(agentic_vibes_update::run(
                env!("CARGO_PKG_NAME"),
                VERSION,
                check,
            ));
        }
        "--version" => {
            println!("skill-checker {VERSION}");
            return Ok(0);
        }
        "--help" | "-h" => {
            print!("{HELP}");
            return Ok(0);
        }
        "rules" => cmd = format!("rules {}", args.next().ok_or(HELP)?),
        "graph" | "check" | "explain" => (),
        _ => return Err("Unknown command. See --help.".into()),
    }
    let mut opts = HashMap::new();
    let mut verbose = false;
    let bad = "Invalid option. See --help.";
    while args.peek().is_some_and(|a| a.starts_with('-') && a != "-") {
        let a = args.next().unwrap();
        if a == "--" {
            break;
        }
        let (k, v) = a
            .trim_start_matches('-')
            .split_once('=')
            .map_or((a.trim_start_matches('-'), None), |(k, v)| (k, Some(v)));
        match k {
            "h" | "help" => {
                print!("{HELP}");
                return Ok(0);
            }
            "verbose" => {
                verbose = match v.unwrap_or("true") {
                    "1" | "t" | "T" | "true" | "True" | "TRUE" => true,
                    "0" | "f" | "F" | "false" | "False" | "FALSE" => false,
                    _ => return Err(bad.into()),
                };
                continue;
            }
            "changed" | "format" if cmd == "graph" => (),
            "level" | "config" | "profile" => (),
            "mode" if matches!(cmd.as_str(), "check" | "explain") => (),
            "format" | "fail-on" if cmd == "check" => (),
            _ => return Err(bad.into()),
        }
        opts.insert(
            k.to_owned(),
            v.map(String::from).or_else(|| args.next()).ok_or(bad)?,
        );
    }
    let mut paths: Vec<_> = args.collect();
    let file = opts.get("config").map_or("", String::as_str);
    let mut c = Config::load(file, &opts)?;
    if cmd == "graph" {
        let format = opts.get("format").map_or("json", String::as_str);
        if paths.len() != 1
            || !matches!(format, "json" | "mermaid" | "dot")
            || format != "json" && opts.contains_key("changed")
        {
            return Err(HELP.into());
        }
        c.graph = true;
        let r = scan::analyze(&c, file, &paths, false, None);
        if !r.complete {
            return Err(r.reason);
        }
        r.graph.write(format, opts.get("changed"))?;
        return Ok(0);
    }
    if cmd.starts_with("rules ") {
        let ids = match cmd.as_str() {
            "rules list" if paths.is_empty() => c.registry.keys().cloned().collect(),
            "rules explain" if paths.len() == 1 => paths,
            _ => return Err(HELP.into()),
        };
        for id in ids {
            let r = c.registry.get(&id).ok_or("Unknown rule.")?;
            if verbose {
                println!(
                    "{} {} {} {} {} {}",
                    clean(&id),
                    r.category,
                    r.severity,
                    clean(&r.message),
                    clean(&r.suggestion),
                    clean(&r.source)
                )
            } else {
                println!(
                    "{} {} {}{}",
                    clean(&id),
                    r.severity,
                    clean(&r.message),
                    if cmd == "rules explain" {
                        format!(" {}", clean(&r.suggestion))
                    } else {
                        String::new()
                    }
                )
            }
        }
        return Ok(0);
    }
    let mode = opts.get("mode").map_or("auto", String::as_str);
    let format = opts.get("format").map_or("agent", String::as_str);
    let mut selector = None;
    if cmd == "explain" {
        if !matches!(mode, "auto" | "skill")
            || !paths
                .first()
                .is_some_and(|x| rx!("^[a-f0-9]{8,64}$").is_match(x))
        {
            return Err("Use explain [options] FINGERPRINT [PATH...] with 8 to 64 lowercase hex characters.".into());
        }
        selector = Some(paths.remove(0));
        if paths.is_empty() {
            paths.push(".".into())
        }
    } else if !matches!(mode, "auto" | "skill")
        || paths.is_empty()
        || !matches!(format, "json" | "text" | "github" | "agent")
    {
        return Err(HELP.into());
    }
    let detailed = verbose && format == "agent";
    let r = scan::analyze(
        &c,
        file,
        &paths,
        mode == "skill",
        selector.as_deref().or(detailed.then_some("")),
    );
    let code = if r.summary.errors > 0 || c.fail == "warning" && r.summary.warnings > 0 {
        1
    } else {
        0
    };
    let reason = r.reason.clone();
    report::write(r, format, verbose, selector.as_deref())?;
    if !reason.is_empty() {
        return Err(reason);
    }
    Ok(if cmd == "explain" { 0 } else { code })
}
mod local_profile;
fn main() -> std::process::ExitCode {
    local_profile::run(entry)
}
fn entry(input_args: Vec<std::ffi::OsString>) -> std::process::ExitCode {
    std::panic::set_hook(Box::new(|_| {}));
    match std::panic::catch_unwind(|| run(input_args)) {
        Ok(Ok(n)) => n.into(),
        result => {
            let msg = result
                .ok()
                .and_then(Result::err)
                .unwrap_or_else(|| "Internal error. Scan incomplete.".into());
            let _ = writeln!(std::io::stderr(), "{msg}");
            2.into()
        }
    }
}

#[cfg(test)]
mod tests;

// Fingerprint v1 and repair hints use Go's %q string representation.
// Rust Debug additionally escapes combining marks and variation selectors.
fn quote_v1(input: &str) -> String {
    use std::fmt::Write as _;
    let mut out = String::with_capacity(input.len() + 2);
    out.push('"');
    let mut pos = 0;
    for m in rx!(r#"["\\\p{C}\p{Z}&&[^ ]]"#).find_iter(input) {
        out.push_str(&input[pos..m.start()]);
        pos = m.end();
        match m.as_str().chars().next().unwrap() {
            '"' => out.push_str("\\\""),
            '\\' => out.push_str("\\\\"),
            '\x07' => out.push_str("\\a"),
            '\x08' => out.push_str("\\b"),
            '\x0c' => out.push_str("\\f"),
            '\n' => out.push_str("\\n"),
            '\r' => out.push_str("\\r"),
            '\t' => out.push_str("\\t"),
            '\x0b' => out.push_str("\\v"),
            c if c.is_ascii() => write!(out, "\\x{:02x}", c as u32).unwrap(),
            c if c as u32 <= 0xffff => write!(out, "\\u{:04x}", c as u32).unwrap(),
            c => write!(out, "\\U{:08x}", c as u32).unwrap(),
        }
    }
    out.push_str(&input[pos..]);
    out.push('"');
    out
}

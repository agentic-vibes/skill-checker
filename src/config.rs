use super::*;
use globset::{GlobBuilder, GlobSet, GlobSetBuilder};
#[derive(Deserialize)]
#[serde(default, deny_unknown_fields)]
pub struct Limits {
    pub depth: usize,
    pub files: usize,
    pub bytes: usize,
}
impl Default for Limits {
    fn default() -> Self {
        Self {
            depth: 32,
            files: 20000,
            bytes: 2 << 20,
        }
    }
}
#[derive(Deserialize, Default)]
#[serde(default, deny_unknown_fields)]
struct Override {
    severity: String,
    max: Option<usize>,
}
#[derive(Deserialize)]
#[serde(deny_unknown_fields)]
pub struct Custom {
    pub id: String,
    target: String,
    #[serde(rename = "match")]
    pub kind: String,
    pub pattern: String,
    severity: String,
    message: String,
}
#[derive(Deserialize)]
#[serde(deny_unknown_fields)]
pub struct Exception {
    #[serde(default)]
    pub fingerprint: String,
    pub id: String,
    pub path: String,
    #[serde(default)]
    pub line: usize,
    pub reason: String,
}
#[derive(Deserialize)]
#[serde(default, deny_unknown_fields, rename_all = "kebab-case")]
pub struct Config {
    #[serde(skip)]
    pub graph: bool,
    version: usize,
    level: usize,
    pub follow_skills: bool,
    pub profile: String,
    #[serde(rename = "fail-on")]
    pub fail: String,
    #[serde(rename = "instruction-links")]
    pub instructions: BTreeMap<String, Vec<String>>,
    #[serde(rename = "reference-aliases")]
    pub aliases: BTreeMap<String, String>,
    exclude: Vec<String>,
    pub limits: Limits,
    rules: BTreeMap<String, Override>,
    #[serde(rename = "custom-rules")]
    pub custom: Vec<Custom>,
    pub suppress: Vec<Exception>,
    #[serde(skip)]
    pub registry: BTreeMap<String, Rule>,
    #[serde(skip)]
    skip: GlobSet,
}
impl Default for Config {
    fn default() -> Self {
        Self {
            graph: false,
            version: 0,
            level: 0,
            follow_skills: true,
            profile: "standard".into(),
            fail: "error".into(),
            instructions: BTreeMap::new(),
            aliases: BTreeMap::new(),
            exclude: ["**/.git/**", "**/node_modules/**", "**/vendor/**"]
                .map(String::from)
                .to_vec(),
            limits: Limits::default(),
            rules: BTreeMap::new(),
            custom: vec![],
            suppress: vec![],
            registry: BTreeMap::new(),
            skip: GlobSet::empty(),
        }
    }
}
pub fn local(p: &str) -> bool {
    !p.is_empty()
        && !p.starts_with('/')
        && !p.contains(['\\', ':', '\0'])
        && !matches!(join(".", p).split('/').next(), Some(".."))
}
fn doc(p: &str) -> bool {
    local(p)
        && join(".", p) == p
        && !p.starts_with('~')
        && !p.contains(|c| "#%?*[]{}$<>`…\r\n".contains(c))
        && [".inc", ".md", ".markdown"].iter().any(|e| p.ends_with(e))
}
fn severity(s: &str) -> bool {
    matches!(s, "error" | "warning" | "info")
}
impl Config {
    pub fn max(&self, id: &str, default: usize) -> usize {
        self.rules.get(id).and_then(|v| v.max).unwrap_or(default)
    }
    pub fn skip(&self, p: &str) -> bool {
        self.skip.is_match(p) || self.skip.is_match(format!("{p}/"))
    }
    pub fn load(file: &str, opts: &HashMap<String, String>) -> Result<Self, String> {
        let bad = "Invalid configuration, profile, level or threshold.";
        let mut c = Self::default();
        if !file.is_empty() {
            let path = Path::new(file);
            if !path.symlink_metadata().is_ok_and(|m| m.is_file())
                || path
                    .file_name()
                    .unwrap_or_default()
                    .to_string_lossy()
                    .to_lowercase()
                    .starts_with(".env")
            {
                return Err(bad.into());
            }
            let mut s = String::new();
            std::fs::File::open(path)
                .and_then(|f| f.take(65537).read_to_string(&mut s))
                .map_err(|_| bad)?;
            spec::mapping(&s).ok_or(bad)?;
            c = serde_yaml::from_str(&s).map_err(|_| bad)?;
            if c.version != 1 {
                return Err(bad.into());
            }
        }
        if c.level > 3 {
            return Err(bad.into());
        }
        for (k, v) in opts {
            if !v.is_empty() {
                match k.as_str() {
                    "level" => {
                        if !matches!(v.as_str(), "0" | "1" | "2" | "3") {
                            return Err(bad.into());
                        }
                        c.level = v.parse().unwrap()
                    }
                    "profile" => c.profile = v.clone(),
                    "fail-on" => c.fail = v.clone(),
                    _ => (),
                }
            }
        }
        let l = &c.limits;
        if !hosts::PROFILES.contains(&c.profile.as_str())
            || !matches!(c.fail.as_str(), "warning" | "error")
            || !(1..=128).contains(&l.depth)
            || !(1..=100000).contains(&l.files)
            || !(1..=8388608).contains(&l.bytes)
            || c.exclude.len() > 128
            || c.aliases.len() > 64
            || c.custom.len() > 128
        {
            return Err(bad.into());
        }
        let mut set = GlobSetBuilder::new();
        for g in &c.exclude {
            if g.is_empty() || g.len() > 512 || g.contains(['{', '}']) {
                return Err(bad.into());
            }
            set.add(
                GlobBuilder::new(g)
                    .literal_separator(true)
                    .build()
                    .map_err(|_| bad)?,
            );
        }
        c.skip = set.build().map_err(|_| bad)?;
        for (k, v) in &c.aliases {
            if k.len() < 2
                || !k.ends_with('/')
                || !local(k)
                || !local(v)
                || k.contains([' ', '\n', '\t'])
            {
                return Err(bad.into());
            }
        }
        if c.instructions.values().map(Vec::len).sum::<usize>() > 256
            || c.instructions
                .iter()
                .any(|(s, t)| !doc(s) || t.is_empty() || !t.iter().all(|p| doc(p)))
        {
            return Err(bad.into());
        }
        c.registry = serde_json::from_str(include_str!("rules.json")).unwrap();
        for r in &c.custom {
            if !rx!("^[A-Z][A-Z0-9_]{2,63}$").is_match(&r.id)
                || c.registry.contains_key(&r.id)
                || r.id.starts_with("SPEC_")
                || r.target != "body"
                || !matches!(r.kind.as_str(), "required" | "forbidden")
                || r.pattern.is_empty()
                || !severity(&r.severity)
                || r.message.is_empty()
            {
                return Err(bad.into());
            }
            c.registry.insert(
                r.id.clone(),
                Rule {
                    id: r.id.clone(),
                    category: "project".into(),
                    severity: r.severity.clone(),
                    message: r.message.clone(),
                    source: "project config".into(),
                    suggestion: format!("Check the {} body literal in project policy.", r.kind),
                },
            );
        }
        c.registry.retain(|id, _| match id.as_str() {
            id if id.starts_with("CLAUDE_") => c.profile == "claude-code",
            "HOST_FIELD" => matches!(
                c.profile.as_str(),
                "github-copilot" | "opencode" | "cursor" | "antigravity"
            ),
            id if id.starts_with("CODEX_") => c.profile == "codex",
            _ => true,
        });
        for (id, o) in &c.rules {
            let r = c.registry.get_mut(id).ok_or(bad)?;
            if o.severity.is_empty() && o.max.is_none()
                || o.max.is_some_and(|n| {
                    n == 0
                        || !matches!(
                            id.as_str(),
                            "QUALITY_BODY_LINES"
                                | "QUALITY_BODY_TOKENS"
                                | "REF_DEPTH"
                                | "QUALITY_METADATA_TOKENS"
                                | "QUALITY_REFERENCE_TOKENS"
                                | "QUALITY_RESOURCE_TOKENS"
                                | "QUALITY_CATALOG_TOKENS"
                                | "CODEX_CATALOG"
                        )
                })
            {
                return Err(bad.into());
            }
            if !o.severity.is_empty() {
                if !severity(&o.severity) || r.category == "spec" && o.severity != "error" {
                    return Err(bad.into());
                }
                r.severity = o.severity.clone()
            }
        }
        let mut seen = HashSet::new();
        for x in &c.suppress {
            if !rx!("^[0-9a-f]{64}$").is_match(&x.fingerprint) || !seen.insert(&x.fingerprint) {
                return Err("each suppression requires a unique fingerprint. Remove suppress and run check --format json to obtain it".into());
            }
            if !c.registry.contains_key(&x.id) || !local(&x.path) || x.reason.trim().is_empty() {
                return Err(bad.into());
            }
        }
        for (id, r) in &mut c.registry {
            if r.severity == "warning"
                && !c.rules.get(id).is_some_and(|o| !o.severity.is_empty())
                && (c.level >= 3
                    || c.level >= 2 && r.category == "security"
                    || c.level >= 1
                        && matches!(id.as_str(), "SEC_TRAP_QUOTING" | "SEC_LOCK_RECLAIM"))
            {
                r.severity = "error".into()
            }
        }
        Ok(c)
    }
}

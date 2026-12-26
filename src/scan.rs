use super::*;
use cap_std::{ambient_authority, fs::Dir};
use std::io::ErrorKind;

#[derive(Default)]
struct Catalog {
    report: Report,
    index: catalog::Index,
    names: HashMap<String, (usize, String)>,
    descriptions: HashMap<String, String>,
    emitted: HashSet<String>,
    budgets: HashSet<&'static str>,
    entries: usize,
    reads: usize,
    bytes: usize,
    work: usize,
}
#[derive(PartialEq, Eq, Clone, Copy)]
pub enum Kind {
    File,
    Directory,
    Unsafe,
    Missing,
    Error,
}
type Entries = Vec<(String, Kind)>;
pub struct Scan<'a> {
    pub c: &'a Config,
    catalog: &'a mut Catalog,
    root: Dir,
    root_name: String,
    scope: usize,
    prefix: String,
    pub input: String,
    pub direct: HashSet<String>,
    pub deferred_pins: HashMap<String, Vec<Issue>>,
    pub shebangs: HashMap<String, bool>,
    pub edges: BTreeMap<String, Vec<(String, usize)>>,
    pub reached: HashSet<String>,
    pub depths: BTreeMap<String, Vec<(String, usize, usize)>>,
    pub resources: HashMap<String, (usize, std::rc::Rc<Vec<Link>>)>,
    pub sources: HashMap<String, String>,
    orphans: Vec<String>,
    pub selector: Option<&'a str>,
}
pub fn analyze(
    c: &Config,
    file: &str,
    paths: &[String],
    single: bool,
    selector: Option<&str>,
) -> Report {
    let mut cat = Catalog {
        report: Report {
            schema_version: 1,
            tool_version: VERSION,
            profiles: vec![c.profile.clone()],
            complete: true,
            metrics: Metrics::new(),
            ..Default::default()
        },
        ..Default::default()
    };
    for (i, p) in paths.iter().enumerate() {
        if let Err(msg) = cat.input(c, file, p, single, i, selector) {
            cat.fail(msg)
        }
    }
    if cat.report.summary.skills == 0 {
        cat.fail("No skills found. Expected SKILL.md.")
    }
    let mut r = cat.report;
    r.findings.sort_by(|a, b| {
        (
            &a.path,
            a.line,
            a.column,
            &a.rule.id,
            &a.rule.message,
            &a.fingerprint,
        )
            .cmp(&(
                &b.path,
                b.line,
                b.column,
                &b.rule.id,
                &b.rule.message,
                &b.fingerprint,
            ))
    });
    for f in &r.findings {
        if !f.reason.is_empty() {
            r.summary.suppressed += 1;
            continue;
        }
        match f.rule.severity.as_str() {
            "error" => r.summary.errors += 1,
            "warning" => r.summary.warnings += 1,
            _ => r.summary.info += 1,
        }
    }
    r
}
impl Catalog {
    fn fail(&mut self, reason: &str) {
        if self.report.complete {
            self.report.complete = false;
            self.report.reason = reason.into()
        }
    }
    fn input(
        &mut self,
        c: &Config,
        file: &str,
        p: &str,
        mut single: bool,
        scope: usize,
        selector: Option<&str>,
    ) -> Result<(), &'static str> {
        let absolute = |s: &str| std::path::absolute(s).map_err(|_| "Invalid input path.");
        let path = absolute(p)?;
        let root = if file.is_empty() {
            if path
                .symlink_metadata()
                .map_err(|_| "Input missing or unreadable. Expected SKILL.md or directory.")?
                .is_dir()
            {
                path.clone()
            } else {
                path.parent().ok_or("Invalid root.")?.to_owned()
            }
        } else {
            absolute(file)?.parent().ok_or("Invalid root.")?.to_owned()
        };
        let relative = path
            .strip_prefix(&root)
            .map_err(|_| "Input outside config root.")?
            .to_string_lossy()
            .replace(std::path::MAIN_SEPARATOR, "/");
        let rel = join(".", &relative);
        if !config::local(&rel) {
            return Err("Input outside config root.");
        }
        let root_name = root
            .file_name()
            .unwrap_or_default()
            .to_string_lossy()
            .to_string();
        let dir =
            Dir::open_ambient_dir(root, ambient_authority()).map_err(|_| "Cannot open root.")?;
        let count = self.report.summary.skills;
        let start = self.report.findings.len();
        let mut s = Scan {
            c,
            catalog: self,
            root: dir,
            prefix: if file.is_empty() {
                root_name.clone()
            } else {
                String::new()
            },
            root_name,
            scope,
            input: rel.clone(),
            selector,
            direct: HashSet::new(),
            deferred_pins: HashMap::new(),
            shebangs: HashMap::new(),
            edges: BTreeMap::new(),
            reached: HashSet::new(),
            depths: BTreeMap::new(),
            resources: HashMap::new(),
            sources: HashMap::new(),
            orphans: vec![],
        };
        match s.stat(&rel) {
            Kind::Directory => (),
            Kind::File => {
                if !base(&rel).eq_ignore_ascii_case("SKILL.md") {
                    return Err("Expected SKILL.md as file input.");
                }
                s.input = parent(&rel).into();
                single = true
            }
            _ => return Err("Input outside policy or unreadable."),
        }
        if s.discover(&s.input.clone(), 0, single).is_err() {
            s.fail("Directory unreadable or discovery limit exceeded.")
        }
        let tokens = s.catalog.report.metrics.metadata_tokens;
        let chars = s.catalog.index.codex_chars;
        for (id, amount, exceeded) in [
            (
                "QUALITY_CATALOG_TOKENS",
                tokens,
                tokens >= c.max("QUALITY_CATALOG_TOKENS", usize::MAX),
            ),
            (
                "CODEX_CATALOG",
                chars,
                c.profile == "codex" && chars > c.max("CODEX_CATALOG", 8000),
            ),
        ] {
            if exceeded && s.catalog.budgets.insert(id) {
                s.emit(".", id, 0, 0, &format!("Estimated {amount}."), "")
            }
        }
        s.finish_graph();
        if c.graph {
            s.catalog.report.graph.finish(&s.sources)
        }
        for p in std::mem::take(&mut s.orphans) {
            if !s.reached.contains(&p) {
                s.emit(&p, "RESOURCE_ORPHAN", 0, 0, "", "")
            }
        }
        if selector.is_some() && s.catalog.report.complete {
            let mut findings = s.catalog.report.findings.split_off(start);
            if report::enrich(&mut s, &mut findings).is_err() {
                s.fail("Cannot complete local evidence search within scan limits.")
            }
            s.catalog.report.findings.extend(findings);
        }
        if count == self.report.summary.skills {
            return Err("No skills found in input. Expected SKILL.md.");
        }
        Ok(())
    }
}
fn reserved(name: &str) -> bool {
    matches!(
        name.to_lowercase().as_str(),
        "scripts" | "references" | "assets"
    )
}
impl Scan<'_> {
    pub fn dependency(&mut self, skill: &str, from: &str, target: Option<&str>, line: usize) {
        if self.c.graph && !self.catalog.report.graph.record(skill, from, target, line) {
            self.fail("Graph storage limit reached or sensitive path detected.")
        }
    }
    #[cfg(unix)]
    pub fn executable(&mut self, p: &str) -> bool {
        use cap_std::fs::PermissionsExt;
        match self.root.symlink_metadata(p) {
            Ok(m) => m.permissions().mode() & 0o111 != 0,
            Err(_) => {
                self.fail("Cannot check executable permissions.");
                true
            }
        }
    }
    pub fn fail(&mut self, msg: &str) {
        self.catalog.fail(msg)
    }
    pub fn budget(&mut self) -> bool {
        self.catalog.work += 1;
        if self.catalog.work > 2000000 {
            self.fail("Link limit exceeded.");
            return false;
        }
        true
    }
    pub fn display(&self, p: &str) -> String {
        join(&self.prefix, p)
    }
    pub fn stat(&self, p: &str) -> Kind {
        if !config::local(p) {
            return Kind::Unsafe;
        }
        let mut kind = Kind::Directory;
        let mut offset = 0;
        for part in p.split('/') {
            if part.to_ascii_lowercase().starts_with(".env") {
                return Kind::Unsafe;
            }
            offset += part.len();
            let path = &p[..offset];
            offset += 1;
            kind = match self.root.symlink_metadata(path) {
                Ok(m) if m.is_dir() => Kind::Directory,
                Ok(m) if m.is_file() => Kind::File,
                Ok(_) => return Kind::Unsafe,
                Err(e) if e.kind() == ErrorKind::NotFound => return Kind::Missing,
                Err(_) => return Kind::Error,
            }
        }
        kind
    }
    pub fn read(&mut self, p: &str) -> Result<String, ()> {
        if self.stat(p) != Kind::File || self.catalog.reads >= self.c.limits.files {
            return Err(());
        }
        self.catalog.reads += 1;
        let file = self.root.open(p).map_err(|_| ())?;
        let max = self.c.limits.bytes.min((128 << 20) - self.catalog.bytes);
        if file.metadata().map_err(|_| ())?.len() > max as u64 {
            return Err(());
        }
        let mut s = String::new();
        file.take(max as u64 + 1)
            .read_to_string(&mut s)
            .map_err(|_| ())?;
        if s.len() > max {
            return Err(());
        }
        self.catalog.bytes += s.len();
        Ok(s)
    }
    pub fn entries(&mut self, p: &str, depth: usize) -> Result<Entries, ()> {
        if depth > self.c.limits.depth || self.stat(p) != Kind::Directory {
            return Err(());
        }
        let mut list = vec![];
        for item in self.root.read_dir(p).map_err(|_| ())? {
            self.catalog.entries += 1;
            if self.catalog.entries > self.c.limits.files {
                return Err(());
            }
            let entry = item.map_err(|_| ())?;
            let ft = entry.file_type().map_err(|_| ())?;
            let kind = if ft.is_dir() {
                Kind::Directory
            } else if ft.is_symlink() {
                Kind::Unsafe
            } else if ft.is_file() {
                Kind::File
            } else {
                Kind::Error
            };
            list.push((entry.file_name().into_string().map_err(|_| ())?, kind))
        }
        list.sort_by(|a, b| a.0.cmp(&b.0));
        Ok(list)
    }
    pub fn emit(
        &mut self,
        p: &str,
        id: &str,
        line: usize,
        column: usize,
        detail: &str,
        target: &str,
    ) {
        if self.catalog.report.findings.len() >= 100000 {
            self.fail("Finding limit exceeded.");
            return;
        }
        let path = self.display(p);
        let hash = self
            .sources
            .get(p)
            .map(String::as_str)
            .unwrap_or("0000000000000000000000000000000000000000000000000000000000000000");
        let fingerprint = digest(&format!(
            "v1 {} {} {line} {column} {} {} {hash}",
            quote_v1(id),
            quote_v1(&path),
            quote_v1(detail),
            quote_v1(target)
        ));
        if !self.catalog.emitted.insert(fingerprint.clone()) {
            return;
        }
        let mut rule = self.c.registry[id].clone();
        if !detail.is_empty() {
            rule.message.push(' ');
            rule.message.push_str(detail)
        }
        let status = if matches!(id, "REF_DYNAMIC" | "REF_ESCAPE") {
            "not_checked"
        } else {
            "checked"
        }
        .into();
        let reason = self
            .c
            .suppress
            .iter()
            .find(|x| {
                x.id == id && x.path == path && x.line == line && x.fingerprint == fingerprint
            })
            .map(|x| x.reason.clone())
            .unwrap_or_default();
        let mut f = Finding {
            rule,
            path,
            line,
            column,
            status,
            fingerprint,
            reason,
            ..Default::default()
        };
        if self
            .selector
            .is_some_and(|sel| f.fingerprint.starts_with(sel))
        {
            f.detail = detail.into();
            f.target = target.into();
            f.advice = report::advice(self.c, &f)
        }
        self.catalog.report.findings.push(f);
    }
    pub fn issues(&mut self, p: &str, list: Vec<Issue>) {
        for (id, l, c, d) in list {
            self.emit(p, &id, l, c, &d, "")
        }
    }
    pub fn unsafe_file(&mut self, p: &str) {
        self.emit(p, "REF_ESCAPE", 0, 0, "", "");
        self.fail("Unsafe input or symbolic link skipped.")
    }
    fn folder(&self, dir: &str) -> String {
        if dir == "." {
            self.root_name.clone()
        } else {
            base(dir).into()
        }
    }
    fn discover(&mut self, dir: &str, depth: usize, single: bool) -> Result<(), ()> {
        let list = self.entries(dir, depth)?;
        let entry = list
            .iter()
            .filter(|(n, _)| n.eq_ignore_ascii_case("SKILL.md"))
            .max_by_key(|(n, _)| n == "SKILL.md");
        if single || entry.is_some() {
            let p = join(dir, entry.map_or("SKILL.md", |x| x.0.as_str()));
            self.skill(&p, &list);
            return Ok(());
        }
        let count = self.catalog.report.summary.skills;
        let missing = |s: &mut Self| {
            if !s.folder(dir).starts_with(['.', '_'])
                && let Some((name, _)) = list
                    .iter()
                    .find(|(n, k)| *k == Kind::Directory && reserved(n) && !s.c.skip(&join(dir, n)))
            {
                s.emit(
                    &join(dir, "SKILL.md"),
                    "LAYOUT_ENTRY",
                    0,
                    0,
                    &format!("Found {name}/."),
                    "",
                )
            }
        };
        if depth != 0 {
            missing(self)
        }
        for (n, k) in &list {
            let p = join(dir, n);
            if self.c.skip(&p) || n.to_lowercase().starts_with(".env") {
                continue;
            }
            match k {
                Kind::Directory => self.discover(&p, depth + 1, false)?,
                Kind::Unsafe => self.unsafe_file(&p),
                _ => (),
            }
        }
        if depth == 0 && count == self.catalog.report.summary.skills {
            missing(self)
        }
        Ok(())
    }
    fn layout(&mut self, dir: &str, list: &Entries, depth: usize, resource: bool) {
        for (n, k) in list {
            let p = join(dir, n);
            if self.c.skip(&p) || n.to_lowercase().starts_with(".env") {
                continue;
            }
            if *k == Kind::Unsafe {
                self.unsafe_file(&p);
                continue;
            }
            if depth > 0 && n.eq_ignore_ascii_case("SKILL.md") {
                self.emit(&p, "LAYOUT_NESTED", 0, 0, "", "");
                continue;
            }
            if depth == 0
                && self.c.profile == "codex"
                && *k == Kind::File
                && matches!(
                    n.to_ascii_lowercase().as_str(),
                    "readme.md"
                        | "changelog.md"
                        | "installation.md"
                        | "quick_reference.md"
                        | "install.md"
                        | "installation_guide.md"
                )
            {
                self.emit(&p, "CODEX_AUXILIARY", 0, 0, "", "")
            }
            let special = depth == 0 && reserved(n);
            if special && (*k != Kind::Directory || n.to_lowercase() != *n) {
                self.emit(
                    &p,
                    "LAYOUT_RESOURCE",
                    0,
                    0,
                    &format!("Expected {}/.", n.to_lowercase()),
                    "",
                )
            }
            if *k == Kind::Directory {
                if let Ok(children) = self.entries(&p, depth + 1) {
                    self.layout(&p, &children, depth + 1, resource || special)
                } else {
                    self.fail("Skill directory unreadable or limit reached.")
                }
            } else if resource {
                self.orphans.push(p)
            }
        }
    }
    fn skill(&mut self, p: &str, list: &Entries) {
        let dir = parent(p);
        for (n, k) in list
            .iter()
            .filter(|(n, _)| n.eq_ignore_ascii_case("SKILL.md"))
        {
            if n != base(p) {
                self.emit(
                    &join(dir, n),
                    "SPEC_FILE",
                    0,
                    0,
                    "Duplicate skill entry.",
                    "",
                )
            } else if *k == Kind::Directory {
                self.emit(p, "SPEC_FILE", 0, 0, "SKILL.md is a directory.", "");
                return;
            }
        }
        if base(p) != "SKILL.md" {
            self.emit(p, "SPEC_FILE", 0, 0, "", "")
        }
        let Ok(data) = self.read(p) else {
            match self.stat(p) {
                Kind::Missing => self.emit(p, "SPEC_FILE", 0, 0, "", ""),
                Kind::Unsafe => self.unsafe_file(p),
                _ => (),
            }
            self.fail("Missing or unreadable SKILL.md, invalid UTF-8 or scan limit exceeded.");
            return;
        };
        let norm = data.replace("\r\n", "\n");
        self.sources.insert(p.into(), digest(&norm));
        self.catalog.report.summary.skills += 1;
        let folder = self.folder(dir);
        let d = spec::document(&norm, &folder, &self.c.profile);
        if d.header.len() > 65544 {
            self.fail("Frontmatter exceeds 64 KiB.")
        }
        let first = self.catalog.report.findings.len();
        let path = self.display(p);
        let matches = self.catalog.index.compare(path.clone(), &d);
        self.issues(p, matches);
        self.issues(p, d.issues);
        for f in &mut self.catalog.report.findings[first..] {
            if !f.advice.is_null()
                && let Some(actual) = d.evidence.get(&f.rule.id)
            {
                f.advice["actual"] = json!(clean(actual));
                if f.rule.id == "SPEC_NAME" {
                    f.advice["expected"] =
                        json!(clean(&format!("A valid skill name matching {folder}.")));
                }
            }
        }
        if !d.name.is_empty()
            && let Some((prev, other)) = self
                .catalog
                .names
                .insert(d.name, (self.scope, path.clone()))
        {
            self.emit(
                p,
                if prev == self.scope {
                    "CATALOG_DUPLICATE_NAME"
                } else {
                    "CATALOG_SHADOW"
                },
                0,
                0,
                &format!("Also see {}.", clean(&other)),
                "",
            )
        }
        if !d.desc.is_empty()
            && let Some(other) = self.catalog.descriptions.insert(d.desc, path)
        {
            self.emit(
                p,
                "CATALOG_DUPLICATE_DESCRIPTION",
                0,
                0,
                &format!("Also see {}.", clean(&other)),
                "",
            )
        }
        let signals::Evidence {
            mut issues,
            wrappers,
            ..
        } = signals::inspect(&data, "md", false, None);
        for r in &self.c.custom {
            if d.body.contains(&r.pattern) != (r.kind == "required") {
                issues.push(issue(&r.id, 0, 0, ""))
            }
        }
        if d.body.trim().is_empty() {
            issues.push(issue("QUALITY_BODY_EMPTY", 0, 0, ""))
        }
        let mut m = Metrics {
            metadata_tokens: tokens(d.header),
            body_tokens: tokens(d.body),
            body_lines: d.body.lines().count(),
            ..Metrics::new()
        };
        for (id, n, max) in [
            ("QUALITY_METADATA_TOKENS", m.metadata_tokens, usize::MAX),
            ("QUALITY_BODY_LINES", m.body_lines, 500),
            ("QUALITY_BODY_TOKENS", m.body_tokens, 5000),
        ] {
            if n >= self.c.max(id, max) {
                issues.push(issue(id, 0, 0, &format!("Measured {n}.")))
            }
        }
        let links = parse::markdown(d.body, d.start, self.c, &mut issues);
        self.issues(p, issues);
        let manifest_guard = self.walk(p, links, &mut m, &norm, &wrappers);
        if !manifest_guard
            && !d.manual
            && let Some(hit) = review::side_effect(d.body, d.start)
        {
            self.issues(p, vec![hit])
        }
        if m.resource_tokens >= self.c.max("QUALITY_RESOURCE_TOKENS", usize::MAX) {
            self.emit(
                p,
                "QUALITY_RESOURCE_TOKENS",
                0,
                0,
                &format!("Estimated {}.", m.resource_tokens),
                "",
            )
        }
        self.layout(dir, list, 0, false);
        m.total_tokens = m.metadata_tokens + m.body_tokens + m.resource_tokens;
        let mut key = self.display(p);
        let r = &mut self.catalog.report;
        if r.skill_metrics.contains_key(&key) {
            key = format!("scope-{}/{key}", self.scope + 1)
        }
        let a = &mut r.metrics;
        a.metadata_tokens += m.metadata_tokens;
        a.body_tokens += m.body_tokens;
        a.total_tokens += m.total_tokens;
        a.resource_tokens += m.resource_tokens;
        a.body_lines += m.body_lines;
        a.remote_links += m.remote_links;
        r.skill_metrics.insert(key, m);
    }
}

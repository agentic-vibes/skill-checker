use super::*;
use percent_encoding::percent_decode_str;
use scan::{Kind, Scan};
use std::rc::Rc;
impl Scan<'_> {
    fn resolve(
        &mut self,
        from: &str,
        dir: &str,
        link: &Link,
        m: &mut Metrics,
    ) -> Option<(String, bool)> {
        let raw = link.target.split('#').next()?;
        if raw.is_empty() {
            return None;
        }
        macro_rules! reject {
            ($id:expr,$msg:expr) => {{
                self.emit(from, $id, link.line, 0, $msg, &link.target);
                return None;
            }};
        }
        if rx!("(?i)^(https?://|mailto:)").is_match(raw) {
            if self.c.profile == "codex" && base(from) == "openai.yaml" {
                reject!("CODEX_MANIFEST", "Icons must be local.")
            }
            m.remote_links += 1;
            return None;
        }
        if raw.match_indices('%').any(|(i, _)| {
            !raw.as_bytes()
                .get(i + 1..i + 3)
                .is_some_and(|s| s.iter().all(u8::is_ascii_hexdigit))
        }) {
            reject!("REF_DYNAMIC", "")
        }
        let decoded = percent_decode_str(raw)
            .decode_utf8_lossy()
            .replace('\\', "/");
        if decoded.starts_with('/') || rx!(r"^[a-zA-Z][a-zA-Z0-9+.\-]*:").is_match(&decoded) {
            reject!("REF_ESCAPE", "")
        }
        let mut target = decoded.as_str();
        let mut mapped = link.policy;
        let mut root = if mapped { "." } else { dir };
        if !link.import && !mapped {
            for (k, v) in self.c.aliases.iter().rev() {
                if let Some(rest) = target.strip_prefix(k) {
                    root = v;
                    target = rest;
                    mapped = true;
                    break;
                }
            }
        }
        if target.contains(|c| "`${}*?[]<>…".contains(c))
            || target.starts_with('~')
            || target.ends_with("_URL")
        {
            reject!("REF_DYNAMIC", "")
        }
        if link.relative && !mapped {
            let mut d = dir;
            loop {
                if matches!(
                    self.stat(&join(d, "SKILL.md")),
                    Kind::File | Kind::Directory
                ) {
                    root = d;
                    break;
                }
                if d == "." {
                    break;
                }
                d = parent(d)
            }
        }
        let mut p = join(root, target);
        if !config::local(&p) {
            reject!("REF_ESCAPE", "")
        }
        let sibling = link.mention && !link.relative && !link.import;
        if sibling
            && (base(dir) != "references" || p == from || target.eq_ignore_ascii_case("SKILL.md"))
        {
            return None;
        }
        if !self.resources.contains_key(&p) {
            let mut k = self.stat(&p);
            if k == Kind::Missing
                && link.relative
                && !mapped
                && root != dir
                && target.starts_with("./scripts/")
                && !target.split('/').any(|s| s == "..")
            {
                let alt = join(dir, target);
                let other = self.stat(&alt);
                if other != Kind::Missing {
                    k = other;
                    p = alt
                }
            }
            match k {
                Kind::Unsafe => reject!("REF_ESCAPE", ""),
                Kind::Missing => {
                    if raw == "URL" && !mapped && !link.relative && base(from) != "openai.yaml" {
                        reject!("REF_DYNAMIC", "")
                    }
                    if link.mention {
                        return None;
                    }
                    reject!("REF_MISSING", &p)
                }
                Kind::Error => {
                    self.fail("Cannot inspect reference.");
                    return None;
                }
                Kind::Directory => {
                    if link.policy {
                        reject!("REF_MISSING", &p)
                    }
                    return None;
                }
                Kind::File => (),
            }
        }
        if self.input != "."
            && !mapped
            && !link.import
            && !link.mention
            && from.starts_with(&format!("{}/", self.input))
            && !p.starts_with(&format!("{}/", self.input))
        {
            self.emit(from, "REF_EXTERNAL", link.line, 0, &p, &link.target)
        }
        if !self.c.follow_skills && base(&p).eq_ignore_ascii_case("SKILL.md") {
            return None;
        }
        Some((p, !link.import && !sibling))
    }
    // Breadth first per skill. Cache parsing across consumers of a shared guide.
    pub fn walk(&mut self, start: &str, links: Vec<Link>, m: &mut Metrics) {
        let mut seen = HashSet::from([start.to_owned()]);
        let mut q = VecDeque::from([(
            start.to_owned(),
            parent(start).to_owned(),
            Rc::new(links),
            1usize,
        )]);
        if self.c.profile == "codex" {
            let p = join(parent(start), "agents/openai.yaml");
            match self.stat(&p) {
                Kind::Missing => (),
                Kind::Unsafe => self.unsafe_file(&p),
                _ => {
                    if let Ok(data) = self.read(&p) {
                        self.sources
                            .insert(p.clone(), digest(&data.replace("\r\n", "\n")));
                        m.resource_tokens += tokens(&data);
                        let mut issues = signals::scan(&data, "yaml");
                        let links = spec::codex(&data, &mut issues);
                        self.issues(&p, issues);
                        q.push_back((p, parent(start).into(), Rc::new(links), 1))
                    } else {
                        self.fail("Cannot read Codex manifest.")
                    }
                }
            }
        }
        let mut example = String::new();
        while let Some((from, dir, links, depth)) = q.pop_front() {
            let fresh = !self.edges.contains_key(&from);
            self.edges.entry(from.clone()).or_default();
            let extra = self
                .c
                .instructions
                .get(&from)
                .into_iter()
                .flatten()
                .map(|target| Link {
                    target: target.clone(),
                    policy: true,
                    ..Default::default()
                })
                .collect::<Vec<_>>();
            for link in links.iter().chain(&extra) {
                if !self.budget() {
                    return;
                }
                let Some((p, edge)) = self.resolve(&from, &dir, link, m) else {
                    continue;
                };
                self.reached.insert(p.clone());
                if edge && fresh {
                    self.edges
                        .get_mut(&from)
                        .unwrap()
                        .push((p.clone(), link.line))
                }
                if !seen.insert(p.clone()) {
                    continue;
                }
                let ext = base(&p)
                    .rsplit_once('.')
                    .map_or(String::new(), |(_, e)| e.to_lowercase());
                let md = matches!(ext.as_str(), "md" | "markdown" | "inc");
                if md && depth > self.c.max("REF_DEPTH", 3) {
                    m.deep_resources += 1;
                    if depth > m.deepest_depth {
                        m.deepest_depth = depth;
                        example = p.clone()
                    }
                }
                if depth > self.c.limits.depth {
                    self.fail("Reference depth limit reached.");
                    continue;
                }
                if !md
                    && !matches!(
                        ext.as_str(),
                        "txt"
                            | "py"
                            | "js"
                            | "mjs"
                            | "cjs"
                            | "ts"
                            | "sh"
                            | "yaml"
                            | "yml"
                            | "json"
                            | "rb"
                            | "go"
                            | "php"
                            | "jq"
                    )
                {
                    continue;
                }
                if !self.resources.contains_key(&p) {
                    let Ok(data) = self.read(&p) else {
                        self.fail("Cannot read reference or scan limit reached.");
                        continue;
                    };
                    self.sources
                        .insert(p.clone(), digest(&data.replace("\r\n", "\n")));
                    let mut issues = signals::scan(&data, if md { "md" } else { &ext });
                    let out = if md {
                        parse::markdown(&data, 1, self.c, &mut issues)
                    } else {
                        parse::imports(&data, &ext)
                    };
                    self.issues(&p, issues);
                    self.resources
                        .insert(p.clone(), (tokens(&data), Rc::new(out)));
                }
                let (cost, out) = &self.resources[&p];
                m.resource_tokens += cost;
                if !out.is_empty() || self.c.instructions.contains_key(&p) {
                    q.push_back((p.clone(), parent(&p).into(), out.clone(), depth + 1))
                }
            }
        }
        if !example.is_empty() {
            m.deepest_example = self.display(&example);
            self.depths.entry(example).or_default().push((
                start.into(),
                m.deep_resources,
                m.deepest_depth,
            ))
        }
    }
    pub fn finish_graph(&mut self) {
        let max = self.c.max("REF_DEPTH", 3);
        for (p, group) in std::mem::take(&mut self.depths) {
            let (first, count, depth) = &group[0];
            if group.len() == 1 {
                self.emit(first,"REF_DEPTH",0,0,&format!("{count} resources beyond {max} links. Shortest path to {p} takes {depth} links."),"")
            } else {
                let longest = group.iter().map(|x| x.2).max().unwrap();
                // Preserve the v1 fingerprint serialization for existing exceptions.
                let samples = group
                    .iter()
                    .map(|(s, c, d)| {
                        format!(
                            "checker.depthSample{{skill:{}, count:{c}, depth:{d}}}",
                            quote_v1(s)
                        )
                    })
                    .collect::<Vec<_>>()
                    .join(", ");
                self.emit(&p,"REF_DEPTH",0,0,&format!("Shared Markdown example for {} skills beyond {max} links. Up to {longest} links on the shortest route. First skill: {first}.",group.len()),&format!("[]checker.depthSample{{{samples}}}"))
            }
        }
        for (p, line, msg) in cycles(&self.edges) {
            self.emit(&p, "REF_CYCLE", line, 0, &msg, "")
        }
    }
}
// Iterative SCC traversal keeps the first DFS edge representative deterministic.
fn cycles(edges: &BTreeMap<String, Vec<(String, usize)>>) -> Vec<(String, usize, String)> {
    let mut back: HashMap<&str, Vec<&str>> = HashMap::new();
    for (p, out) in edges {
        for (t, _) in out {
            back.entry(t).or_default().push(p)
        }
    }
    let mut seen = HashSet::new();
    let mut order = vec![];
    for p in edges.keys() {
        let mut stack = vec![(p.as_str(), false)];
        while let Some((node, finish)) = stack.pop() {
            if finish {
                order.push(node);
                continue;
            }
            if !seen.insert(node) {
                continue;
            }
            stack.push((node, true));
            if let Some(out) = edges.get(node) {
                stack.extend(out.iter().rev().map(|(t, _)| (t.as_str(), false)))
            }
        }
    }
    let mut issues = vec![];
    for p in order.into_iter().rev() {
        if !seen.contains(p) {
            continue;
        }
        let mut group = HashSet::new();
        let mut stack = vec![p];
        while let Some(node) = stack.pop() {
            if seen.remove(node) {
                group.insert(node);
                if let Some(prev) = back.get(node) {
                    stack.extend(prev)
                }
            }
        }
        if let Some((t, l)) = edges
            .get(p)
            .and_then(|v| v.iter().find(|(t, _)| group.contains(t.as_str())))
        {
            issues.push((
                p.to_owned(),
                *l,
                format!("Group size: {}. This link leads to {t}.", group.len()),
            ))
        }
    }
    issues
}

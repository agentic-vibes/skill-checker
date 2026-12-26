use super::*;
use std::collections::BTreeSet;

#[derive(Default, Serialize)]
pub struct Graph {
    pub skills: BTreeMap<String, Reach>,
    edges: BTreeSet<(String, String)>,
    affected: BTreeMap<String, BTreeSet<String>>,
    shared: BTreeSet<String>,
    duplicates: Vec<BTreeSet<String>>,
    #[serde(skip)]
    bytes: usize,
}
#[derive(Default, Serialize)]
pub struct Reach {
    direct: BTreeSet<String>,
    transitive: BTreeSet<String>,
    external: BTreeSet<String>,
    unresolved: BTreeSet<String>,
}
impl Graph {
    pub fn record(&mut self, skill: &str, from: &str, target: Option<&str>, line: usize) -> bool {
        self.bytes += skill.len() * 4 + from.len() * 2 + target.map_or(0, str::len) * 5 + 512;
        if self.bytes > 64 << 20 {
            return false;
        }
        if [skill, from, target.unwrap_or_default()]
            .iter()
            .any(|p| patterns::secret().is_match(p))
        {
            return false;
        }
        let reach = self.skills.entry(skill.into()).or_default();
        let Some(p) = target else {
            reach.unresolved.insert(format!("{from}:{line}"));
            return true;
        };
        if from != p || line != 0 {
            self.edges.insert((from.into(), p.into()));
        }
        if p == skill {
            return true;
        }
        if from == skill {
            reach.direct.insert(p.into());
            reach.transitive.remove(p);
        } else if !reach.direct.contains(p) {
            reach.transitive.insert(p.into());
        }
        if parent(skill) != "." && !p.starts_with(&format!("{}/", parent(skill))) {
            reach.external.insert(p.into());
        }
        let users = self.affected.entry(p.into()).or_default();
        users.insert(skill.into());
        if users.len() > 1 {
            self.shared.insert(p.into());
        }
        true
    }
    pub fn finish(&mut self, sources: &HashMap<String, String>) {
        let mut groups: BTreeMap<&str, BTreeSet<String>> = BTreeMap::new();
        for p in self.affected.keys() {
            if let Some(hash) = sources.get(p)
                && !self.skills.contains_key(p)
            {
                groups.entry(hash).or_default().insert(p.clone());
            }
        }
        self.duplicates = groups.into_values().filter(|v| v.len() > 1).collect();
        self.duplicates.sort();
        for p in self.skills.keys() {
            self.affected
                .entry(p.clone())
                .or_default()
                .insert(p.clone());
        }
    }
    pub fn write(&self, format: &str, changed: Option<&String>) -> Result<(), String> {
        if let Some(p) = changed {
            if !config::local(p) {
                return Err("Expected root-relative changed path.".into());
            }
            return report::encode(
                &self
                    .affected
                    .get(&join(".", p))
                    .cloned()
                    .unwrap_or_default(),
            );
        }
        if format == "json" {
            return report::encode(self);
        }
        let dot = format == "dot";
        println!(
            "{}",
            if dot {
                "digraph skills {"
            } else {
                "flowchart LR"
            }
        );
        let ids: BTreeMap<_, _> = self
            .affected
            .keys()
            .enumerate()
            .map(|(i, p)| (p, i))
            .collect();
        for (path, i) in &ids {
            let label = rx!(r"[^\pL\pN ./_-]").replace_all(path, "_");
            if dot {
                println!("  n{i} [label=\"{label}\"];")
            } else {
                println!("  n{i}[\"{label}\"]")
            }
        }
        for (a, b) in &self.edges {
            if dot {
                println!("  n{} -> n{};", ids[a], ids[b])
            } else {
                println!("  n{} --> n{}", ids[a], ids[b])
            }
        }
        if dot {
            println!("}}")
        }
        Ok(())
    }
}

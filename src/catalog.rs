use super::*;
use std::collections::{BTreeSet, VecDeque};

#[derive(Default)]
pub struct Index {
    names: HashMap<String, (String, String)>,
    triggers: HashMap<String, (String, String)>,
    recent: VecDeque<Sample>,
    pub codex_chars: usize,
}
struct Sample {
    path: String,
    desc: String,
    trigger: String,
    summary: BTreeSet<String>,
    body: BTreeSet<String>,
}
fn words(text: &str) -> BTreeSet<String> {
    text.split(|c: char| !c.is_alphanumeric())
        .filter(|w| !w.is_empty() && w.len() <= 64)
        .take(128)
        .map(str::to_lowercase)
        .collect()
}
fn similar(a: &BTreeSet<String>, b: &BTreeSet<String>, min: usize) -> bool {
    if a.len().min(b.len()) < min {
        return false;
    }
    let common = a.intersection(b).count();
    common * 5 >= (a.len() + b.len() - common) * 4
}
impl Index {
    pub fn compare(&mut self, path: String, d: &spec::Document) -> Vec<Issue> {
        let mut hits = vec![];
        let mut found = |id: &str, other: &str| {
            hits.push(issue(id, 0, 0, &format!("Also see {}.", clean(other))))
        };
        self.codex_chars += path.chars().count() + d.name.chars().count();
        let name: String = d
            .name
            .chars()
            .filter(|c| c.is_alphanumeric())
            .flat_map(char::to_lowercase)
            .collect();
        if !name.is_empty() {
            let (original, other) = self
                .names
                .entry(name)
                .or_insert_with(|| (d.name.clone(), path.clone()));
            if original != &d.name {
                found("CATALOG_NORMALIZED_NAME", other)
            }
        }
        let trigger = rx!(r"\b(?:when|whenever|for) ([^.,;:!?]+)")
            .captures(&d.desc)
            .map(|m| m[1].trim().to_owned())
            .unwrap_or_default();
        if trigger.split_whitespace().count() >= 3 {
            let (desc, other) = self
                .triggers
                .entry(trigger.clone())
                .or_insert_with(|| (d.desc.clone(), path.clone()));
            if desc != &d.desc {
                found("CATALOG_TRIGGER", other)
            }
        }
        let sample = Sample {
            path,
            summary: words(&d.desc),
            desc: d.desc.clone(),
            trigger,
            body: words(d.body),
        };
        let related = |old: &&Sample| {
            sample.trigger.is_empty() || old.trigger.is_empty() || old.trigger == sample.trigger
        };
        if let Some(old) = self
            .recent
            .iter()
            .filter(related)
            .find(|s| s.desc != sample.desc && similar(&sample.summary, &s.summary, 6))
        {
            found("CATALOG_SIMILAR_DESCRIPTION", &old.path)
        }
        if let Some(old) = self
            .recent
            .iter()
            .filter(related)
            .find(|s| similar(&sample.body, &s.body, 12))
        {
            found("CATALOG_SIMILAR_BODY", &old.path)
        }
        if self.recent.len() == 32 {
            self.recent.pop_front();
        }
        self.recent.push_back(sample);
        hits
    }
}

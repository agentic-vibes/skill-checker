//! Structural context for the line scanner. No shell is started.
use super::*;
use patterns::*;
use tree_sitter::Node;
#[derive(Clone, Copy, Default)]
pub struct Context {
    pub test: bool,
    pub cleanup: bool,
    pub reclaim: bool,
    pub help: bool,
    pub trap: bool,
    pub data: bool,
}
type Lines = HashMap<usize, Context>;
fn text<'s>(n: Node, s: &'s str) -> &'s str {
    s.get(n.byte_range()).unwrap_or_default()
}
fn field<'s>(n: Node, key: &str, s: &'s str) -> &'s str {
    n.child_by_field_name(key).map_or("", |v| text(v, s))
}
fn children(n: Node) -> Vec<Node> {
    n.named_children(&mut n.walk())
        .filter(|v| v.kind() != "comment")
        .collect()
}
fn args<'s>(n: Node, s: &'s str) -> Vec<&'s str> {
    n.children_by_field_name("argument", &mut n.walk())
        .map(|v| text(v, s))
        .collect()
}
fn unwrap_redirect(n: Node) -> Node {
    if n.kind() == "redirected_statement" {
        n.child_by_field_name("body").unwrap_or(n)
    } else {
        n
    }
}

// Named calls reachable from a non-test entry point veto inherited test context.
fn helpers<'s>(
    calls: &HashMap<&'s str, Vec<&'s str>>,
    defs: &HashMap<&'s str, usize>,
) -> HashSet<&'s str> {
    let incoming: HashSet<_> = calls.values().flatten().copied().collect();
    let mut tests = vec![];
    let mut production = vec![""];
    for (&name, &count) in defs {
        if test_function().is_match(name) {
            tests.push(name)
        } else if count > 1 || !incoming.contains(name) {
            production.push(name)
        }
    }
    let reach = |mut work: Vec<&'s str>, live: bool| {
        let mut visited = HashSet::new();
        while let Some(name) = work.pop() {
            if live && test_function().is_match(name) || !visited.insert(name) {
                continue;
            }
            if let Some(next) = calls.get(name) {
                work.extend(next.iter().filter(|n| defs.contains_key(*n)).copied())
            }
        }
        visited
    };
    let mut only = reach(tests, false);
    for name in reach(production, true) {
        only.remove(name);
    }
    only
}

fn temporary_paths(block: Node, s: &str, lines: &[&str], out: &mut Lines) {
    let mut temps = HashSet::new();
    for mut n in children(block) {
        if n.kind() == "list"
            && n.child(1).is_some_and(|x| x.kind() == "||")
            && n.named_child(1)
                .is_some_and(|x| matches!(field(x, "name", s), "exit" | "return"))
        {
            n = n.named_child(0).unwrap_or(n)
        }
        if n.kind() == "variable_assignment" && !text(n, s).contains("+=") {
            let value = field(n, "value", s);
            let alias = quoted_variable()
                .captures(value)
                .is_some_and(|m| temps.contains(&m[1]));
            let v = value
                .strip_prefix('"')
                .and_then(|v| v.strip_suffix('"'))
                .unwrap_or(value);
            if temp_source().is_match(v) || alias {
                temps.insert(field(n, "name", s));
                continue;
            }
        }
        if n.kind() == "command" {
            let i = n.start_position().row;
            match field(n, "name", s) {
                "echo" | ":"
                    if args(n, s)
                        .iter()
                        .all(|arg| !arg.contains(['$', '`', '"', '\''])) =>
                {
                    continue;
                }
                "rm" if text(n, s) == lines[i].trim()
                    && removal()
                        .captures(text(n, s))
                        .is_some_and(|m| temps.contains(&m[1])) =>
                {
                    out.entry(i).or_default().cleanup = true
                }
                _ => (),
            }
        }
        temps.clear();
    }
}
fn locks(n: Node, s: &str, out: &mut Lines) {
    let Some(mut cond) = n.child_by_field_name("condition") else {
        return;
    };
    if text(n, s).starts_with("while") {
        if cond.kind() != "negated_command" {
            return;
        }
        cond = cond.named_child(0).unwrap_or(cond)
    }
    cond = unwrap_redirect(cond);
    if field(cond, "name", s) != "mkdir" {
        return;
    }
    let Some(&lock) = args(cond, s).last() else {
        return;
    };
    let Some(body) = n.child_by_field_name("body") else {
        return;
    };
    for stmt in children(body) {
        let action = match stmt.kind() {
            "command" => stmt,
            "list" | "if_statement" => {
                let parts = children(stmt);
                let [guard, action] = parts.as_slice() else {
                    continue;
                };
                let guard = if guard.kind() == "negated_command" {
                    guard.named_child(0).unwrap_or(*guard)
                } else {
                    *guard
                };
                if matches!(
                    field(*action, "name", s),
                    "continue" | "exit" | "return" | "break"
                ) && rx!("owner|holder|stale").is_match(field(guard, "name", s))
                    && args(guard, s).contains(&lock)
                {
                    break;
                }
                if stmt.kind() == "list" && !stmt.child(1).is_some_and(|x| x.kind() == "&&")
                    || !timeout_test().is_match(text(parts[0], s))
                {
                    continue;
                }
                *action
            }
            _ => continue,
        };
        let a = args(action, s);
        if field(action, "name", s) == "rm"
            && a.len() >= 2
            && a.last() == Some(&lock)
            && risk().is_match(text(action, s))
        {
            out.entry(action.start_position().row).or_default().reclaim = true
        }
    }
}
fn literal_context(n: Node, s: &str) -> bool {
    let mut next = n.parent();
    while let Some(p) = next {
        match p.kind() {
            "pipeline" | "process_substitution" => return false,
            "command" if field(p, "name", s) != "report" => return false,
            "variable_assignment" => return false,
            _ => (),
        }
        next = p.parent()
    }
    true
}
fn help(n: Node, s: &str, out: &mut Lines) {
    if !literal_context(n, s) || field(n, "body", s) != "cat" {
        return;
    }
    let mut doc = None;
    for r in n.children_by_field_name("redirect", &mut n.walk()) {
        if r.kind() == "heredoc_redirect"
            && doc.is_none()
            && r.named_child(0)
                .is_some_and(|v| text(v, s).starts_with('\''))
            && !text(r, s).lines().next().unwrap_or("").contains('|')
        {
            doc = Some(r)
        } else if !matches!(text(r, s), ">&2" | "1>&2") {
            return;
        }
    }
    if let Some(doc) = doc {
        for i in doc.start_position().row + 1..doc.end_position().row {
            out.entry(i).or_default().help = true
        }
    }
}
fn guarded_cleanup(line: &str, name: &str) -> bool {
    let v = format!("\"${name}\"");
    let line = line
        .strip_prefix(&format!("[[ -n {v} ]] && "))
        .or_else(|| line.strip_prefix(&format!("[[ -z {v} ]] || ")))
        .unwrap_or(line);
    line == format!("rm -rf {v}") || line == format!("rm -rf -- {v}")
}
pub fn evidence(s: &str) -> Lines {
    let mut out = Lines::new();
    if s.len() > 1 << 20 {
        return out;
    }
    let lines: Vec<_> = s.split('\n').collect();
    if lines.len() > 65536 || lines.iter().any(|l| l.len() > 16384) {
        return out;
    }
    let mut parser = tree_sitter::Parser::new();
    if parser
        .set_language(&tree_sitter_bash::LANGUAGE.into())
        .is_err()
    {
        return out;
    }
    let Some(tree) = parser.parse(s, None) else {
        return out;
    };
    let root = tree.root_node();
    // A broken top-level statement invalidates context for the script. Nested
    // recovery alone also occurs for valid Bash such as base-10 arithmetic.
    if root.has_error()
        && root.children(&mut root.walk()).any(|n| {
            n.is_missing()
                || (n.is_error() && !n.children(&mut n.walk()).any(|child| child.has_error()))
        })
    {
        return out;
    }
    let mut stack = vec![(root, "", 0)];
    let mut calls: HashMap<&str, Vec<&str>> = HashMap::new();
    let mut defs = HashMap::new();
    let mut writes = HashMap::new();
    let mut commands = vec![];
    temporary_paths(root, s, &lines, &mut out);
    while let Some((n, mut owner, depth)) = stack.pop() {
        if depth > 256 {
            return Lines::new();
        }
        match n.kind() {
            "function_definition" => {
                owner = field(n, "name", s);
                *defs.entry(owner).or_insert(0) += 1;
                if let Some(block) = n.child_by_field_name("body") {
                    temporary_paths(block, s, &lines, &mut out)
                }
            }
            "variable_assignment" => {
                if !matches!(field(n, "value", s), "" | "''" | "\"\"") {
                    *writes.entry(field(n, "name", s)).or_insert(0usize) += 1
                }
                commands.push((n, owner));
            }
            "while_statement" => locks(n, s, &mut out),
            "redirected_statement" => help(n, s, &mut out),
            "command" => {
                let name = field(n, "name", s);
                if !name.is_empty() {
                    calls.entry(owner).or_default().push(name)
                }
                commands.push((n, owner))
            }
            _ => (),
        }
        for child in n.named_children(&mut n.walk()) {
            stack.push((child, owner, depth + 1))
        }
    }
    let tests = helpers(&calls, &defs);
    let mut traps = HashMap::new();
    let mut sites = vec![];
    for (n, owner) in commands.into_iter().rev() {
        // A command can start with one or more assignment nodes on the preceding line.
        let i = n
            .child_by_field_name("name")
            .unwrap_or(n)
            .start_position()
            .row;
        let line = lines[i].trim();
        let test = tests.contains(owner)
            || std::iter::successors(n.parent(), |a| a.parent())
                .any(|p| p.kind() == "function_definition" && tests.contains(field(p, "name", s)));
        if test {
            out.entry(i).or_default().test = true
        }
        if n.kind() == "variable_assignment" {
            if test
                && text(n, s) == line
                && field(n, "value", s).starts_with('"')
                && escaped_example()
                    .find(line)
                    .is_some_and(|v| risk().is_match(v.as_str()))
                && risk().find_iter(line).take(2).count() == 1
                && n.child_by_field_name("value").is_some_and(|v| {
                    children(v).iter().all(|x| {
                        matches!(
                            x.kind(),
                            "string_content" | "simple_expansion" | "expansion"
                        ) && (x.kind() == "string_content" || !text(*x, s).contains("$("))
                    })
                })
            {
                out.entry(i).or_default().data = true
            }
            continue;
        }
        let cmd = field(n, "name", s);
        if cmd == "trap" {
            let a = args(n, s);
            if a.len() >= 2 {
                let arg = a[usize::from(a[0] == "--")];
                if arg.starts_with('"')
                    && arg.ends_with('"')
                    && !arg.contains('\n')
                    && risk().is_match(arg)
                    && rx!(r"(?:^|[^\\])\$[a-zA-Z_{0-9]").is_match(arg)
                {
                    out.entry(i).or_default().trap = true
                }
                if a.len() == 2 && i > 0 && matches!(a[1], "EXIT" | "RETURN") {
                    let prev = lines[i - 1].trim();
                    if !prev.starts_with("local ")
                        && let Some(m) = temp_assignment().captures(prev)
                    {
                        traps.insert(a[0], m[1].to_owned());
                    }
                }
            }
        }
        if cmd == "rm"
            && !owner.is_empty()
            && let Some(arg) = args(n, s).last()
            && let Some(m) = quoted_variable().captures(arg)
            && guarded_cleanup(line, &m[1])
        {
            sites.push((owner, m[1].to_owned(), i))
        }
        if test
            && (matches!(cmd, "printf" | "echo" | "report" | "finding" | "jq")
                || cmd.starts_with("assert")
                || cmd.starts_with("expect"))
            && literal_context(n, s)
        {
            for arg in n.children_by_field_name("argument", &mut n.walk()) {
                let parts = if arg.kind() == "concatenation" {
                    children(arg)
                } else {
                    vec![arg]
                };
                for part in parts {
                    let row = part.start_position().row;
                    if part.kind() == "raw_string"
                        && row == part.end_position().row
                        && risk().is_match(text(part, s))
                        && risk().find_iter(lines[row]).take(2).count() == 1
                    {
                        out.entry(row).or_default().data = true
                    }
                }
            }
        }
    }
    for (owner, name, i) in sites {
        if defs.get(owner) == Some(&1)
            && writes.get(name.as_str()) == Some(&1)
            && traps.get(owner) == Some(&name)
        {
            out.entry(i).or_default().cleanup = true
        }
    }
    out
}

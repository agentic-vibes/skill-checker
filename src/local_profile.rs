//! Optional user-level CLI defaults and bounded operational events.
//! This adapter never reads configuration from the project being inspected.
use serde_json::Value;
use std::{
    ffi::OsString,
    fs::OpenOptions,
    io::{self, Read, Write},
    path::{Path, PathBuf},
    process::{ExitCode, Termination},
    sync::OnceLock,
    time::{Instant, SystemTime},
};

const ID: &str = "skill-checker";

fn open(path: &Path, append: bool) -> io::Result<std::fs::File> {
    if path.parent().is_none_or(Path::is_symlink) || path.is_symlink() {
        return Err(io::ErrorKind::PermissionDenied.into());
    }
    let mut options = OpenOptions::new();
    #[cfg(unix)]
    {
        use std::os::unix::fs::OpenOptionsExt;
        options
            .mode(0o600)
            .custom_flags(libc::O_NOFOLLOW | libc::O_NONBLOCK);
    }
    let file = options
        .read(!append)
        .append(append)
        .create(append)
        .open(path)?;
    let meta = file.metadata()?;
    #[cfg(unix)]
    {
        use std::os::unix::fs::MetadataExt;
        if meta.nlink() != 1 || meta.mode() & 0o022 != 0 {
            return Err(io::ErrorKind::PermissionDenied.into());
        }
    }
    if !meta.is_file() {
        return Err(io::ErrorKind::InvalidData.into());
    }
    Ok(file)
}

fn read(path: &Path) -> Option<Value> {
    let mut bytes = Vec::new();
    open(path, false)
        .ok()?
        .take(4097)
        .read_to_end(&mut bytes)
        .ok()?;
    if bytes.len() > 4096 {
        return None;
    }
    serde_json::from_slice(&bytes).ok()
}

fn project_dir() -> Option<PathBuf> {
    std::env::current_dir().ok()
}

fn connection() -> Option<(PathBuf, PathBuf)> {
    use sha2::{Digest, Sha256};
    let home = std::env::home_dir().filter(|p| p.is_absolute())?;
    // Only operator-registered projects can select a profile. No project file
    // controls these paths. Prefer the closest registered ancestor.
    let registry = home.join(".config/agentic-vibes/projects");
    if registry.is_dir() && !registry.is_symlink() {
        let here = project_dir()?.canonicalize().ok()?;
        for root in here.ancestors() {
            let key = format!("{:x}", Sha256::digest(root.to_str()?.as_bytes()));
            let dir = registry.join(key);
            if !dir.exists() {
                continue;
            }
            if dir.is_symlink()
                || read(&dir.join("spec.json"))?["root"].as_str()? != root.to_str()?
            {
                return None;
            }
            return Some((
                dir.join("profiles").join(format!("{ID}.json")),
                dir.join("logs").join(format!("{ID}.events")),
            ));
        }
    }
    let config = read(&home.join(".config/agentic-vibes/components.json"))?;
    let directory = |name: &str| {
        let path = PathBuf::from(config.get(name)?.as_str()?);
        (path.is_absolute() && !path.is_symlink()).then_some(path)
    };
    Some((
        directory("profiles")?.join(format!("{ID}.json")),
        directory("logs")?.join(format!("{ID}.events")),
    ))
}

fn position(args: &[OsString]) -> Option<usize> {
    let options = args.split(|s| s == "--").next()?;
    if options
        .iter()
        .any(|a| matches!(a.to_str(), Some("-h" | "--help" | "--version" | "-V")))
    {
        return None;
    }
    (options.first()? == "check").then_some(1)
}

fn defaults(args: &mut Vec<OsString>, pos: usize, v: &Value) -> Option<usize> {
    let map = v.as_object()?;
    if map.len() != 2
        || !(matches!(
            v["profile"].as_str(),
            Some(
                "standard"
                    | "claude-code"
                    | "codex"
                    | "github-copilot"
                    | "cursor"
                    | "opencode"
                    | "antigravity"
            )
        ) && v["level"].as_u64().is_some_and(|n| (0..=3).contains(&n)))
    {
        return None;
    }
    let mut inserted = Vec::new();
    for key in ["profile", "level"] {
        let flag = format!("--{key}");
        if args
            .iter()
            .take_while(|a| *a != "--")
            .filter_map(|a| a.to_str())
            .any(|arg| {
                let name = arg.split('=').next().unwrap_or_default();
                name == flag || name.strip_prefix('-') == Some(key)
            })
        {
            continue;
        }
        inserted.push(OsString::from(flag));
        let value = map.get(key)?;
        inserted.push(OsString::from(
            value
                .as_str()
                .map_or_else(|| value.to_string(), str::to_owned),
        ));
    }
    let count = inserted.len() / 2;
    args.splice(pos..pos, inserted);
    Some(count)
}

struct Run {
    log: PathBuf,
    start: Instant,
}
static ACTIVE: OnceLock<Run> = OnceLock::new();
impl Run {
    fn event(&self, message: &str) -> io::Result<()> {
        let mut output = open(&self.log, true)?;
        output.try_lock().map_err(io::Error::from)?;
        if output.metadata()?.len() >= 1_048_576 {
            output.set_len(0)?
        }
        let now = chrono::DateTime::<chrono::Utc>::from(SystemTime::now());
        let line = format!(
            "{} · #{} · {message}\n",
            now.format("%F %T UTC"),
            std::process::id()
        );
        output.write_all(line.as_bytes())
    }
}

fn finish(code: ExitCode) {
    if let Some(run) = ACTIVE.get() {
        let n = (0..=u8::MAX)
            .find(|n| ExitCode::from(*n) == code)
            .unwrap_or(1);
        let _ = run.event(&format!(
            "Konec · kód {n} · {} ms",
            run.start.elapsed().as_millis()
        ));
    }
}

pub fn run<T: Termination>(entry: impl FnOnce(Vec<OsString>) -> T) -> ExitCode {
    let mut args: Vec<_> = std::env::args_os().collect();
    if let Some((file, log)) = connection() {
        let state = match position(args.get(1..).unwrap_or_default()) {
            None => "bez profilu".to_owned(),
            Some(pos) => match read(&file).and_then(|v| defaults(&mut args, pos + 1, &v)) {
                Some(0) => "vlastní parametry CLI".into(),
                Some(n) => format!("profil · převzato parametrů {n}"),
                None if !file.exists() => "profil neuložen".into(),
                None => "neplatný nebo nedostupný profil".into(),
            },
        };
        let run = ACTIVE.get_or_init(|| Run {
            log,
            start: Instant::now(),
        });
        let _ = run.event(&format!("Start · {state}"));
    }
    let code = entry(args).report();
    finish(code);
    code
}

#[cfg(test)]
mod tests {
    use super::*;
    #[test]
    fn only_supply_missing_valid_defaults() {
        let mut args: Vec<OsString> = "check".split_whitespace().map(Into::into).collect();
        let pos = position(&args).unwrap();
        let v = serde_json::json!({"profile":"standard","level":3});
        let original = args.clone();
        let mut invalid = v.clone();
        invalid["profile"] = Value::from("--exec");
        assert_eq!(defaults(&mut args, pos, &invalid), None);
        assert_eq!(args, original);
        assert_eq!(defaults(&mut args, pos, &v), Some(2));
        assert_eq!(defaults(&mut args, pos, &v), Some(0));
        assert_eq!(position(&["other".into()]), None);
        args.push("--help".into());
        assert_eq!(position(&args), None);
    }
}

//! Release tooling only. The analyzer never starts processes or writes files.
use flate2::{Compression, write::GzEncoder};
use sha2::{Digest, Sha256};
use std::{
    env, fs,
    io::{Cursor, Write},
    path::PathBuf,
    process::Command,
};

type Result<T> = std::result::Result<T, Box<dyn std::error::Error>>;
const TARGETS: [(&str, &str); 6] = [
    ("darwin_amd64", "x86_64-apple-darwin"),
    ("darwin_arm64", "aarch64-apple-darwin"),
    ("linux_amd64", "x86_64-unknown-linux-gnu"),
    ("linux_arm64", "aarch64-unknown-linux-gnu"),
    ("windows_amd64", "x86_64-pc-windows-msvc"),
    ("windows_arm64", "aarch64-pc-windows-msvc"),
];
fn pack(exe: &str, bytes: &[u8]) -> Result<Vec<u8>> {
    let license = concat!(
        include_str!("../../LICENSE"),
        "\n",
        include_str!("../../THIRD_PARTY_NOTICES")
    );
    let entries = [(exe, bytes, 0o755), ("LICENSE", license.as_bytes(), 0o644)];
    if exe.ends_with(".exe") {
        let mut z = zip::ZipWriter::new(Cursor::new(Vec::new()));
        for (name, content, mode) in entries {
            z.start_file(
                name,
                zip::write::SimpleFileOptions::default()
                    .last_modified_time(zip::DateTime::default())
                    .unix_permissions(mode),
            )?;
            z.write_all(content)?;
        }
        return Ok(z.finish()?.into_inner());
    }
    let mut tar = tar::Builder::new(GzEncoder::new(Vec::new(), Compression::default()));
    for (name, content, mode) in entries {
        let mut h = tar::Header::new_gnu();
        h.set_size(content.len() as u64);
        h.set_mode(mode);
        h.set_mtime(0);
        h.set_cksum();
        tar.append_data(&mut h, name, content)?;
    }
    Ok(tar.into_inner()?.finish()?)
}
fn main() -> Result<()> {
    let mut args = env::args().skip(1);
    let mut out = PathBuf::from("dist");
    let mut native = false;
    let mut assemble = false;
    let mut only = None;
    while let Some(arg) = args.next() {
        match arg.as_str() {
            "--out" => out = args.next().ok_or("missing output path")?.into(),
            "--native" => native = true,
            "--assemble" => assemble = true,
            "--target" => only = Some(args.next().ok_or("missing target")?),
            _ => return Err("Use [--native | --target TRIPLE | --assemble] [--out DIR]".into()),
        }
    }
    if [native, assemble, only.is_some()]
        .into_iter()
        .filter(|x| *x)
        .count()
        > 1
    {
        return Err("conflicting modes".into());
    }
    let version = include_str!("../../Cargo.toml")
        .lines()
        .find_map(|s| s.strip_prefix("version = "))
        .ok_or("missing package version")?
        .trim_matches('"');
    let mut pins = String::new();
    let mut sums = String::new();
    fs::create_dir_all(&out)?;
    let host = format!(
        "{}_{}",
        if cfg!(target_os = "macos") {
            "darwin"
        } else {
            env::consts::OS
        },
        match env::consts::ARCH {
            "x86_64" => "amd64",
            "aarch64" => "arm64",
            _ => "unknown",
        }
    );
    for (key, triple) in TARGETS {
        if native && key != host || only.as_deref().is_some_and(|v| v != triple) {
            continue;
        }
        let windows = key.starts_with("windows");
        let (exe, ext) = if windows {
            ("skill-checker.exe", "zip")
        } else {
            ("skill-checker", "tar.gz")
        };
        let file = format!("skill-checker_{version}_{key}.{ext}");
        let path = out.join(&file);
        if !assemble {
            let mut build = Command::new("cargo");
            build.args([
                if env::var_os("SKILL_CHECKER_ZIG").is_some() {
                    "zigbuild"
                } else {
                    "build"
                },
                "--locked",
                "--release",
                "--bin",
                "skill-checker",
                "--target-dir",
                "target",
            ]);
            let mut target = PathBuf::from("target");
            if !native {
                build.args(["--target", triple]);
                target.push(triple)
            }
            if !build.status()?.success() {
                return Err(format!("build failed for {key}").into());
            }
            let bytes = fs::read(target.join("release").join(exe))?;
            fs::write(&path, pack(exe, &bytes)?)?;
        }
        let hash: String = Sha256::digest(fs::read(&path)?)
            .iter()
            .map(|b| format!("{b:02x}"))
            .collect();
        sums.push_str(&format!("{hash}  {file}\n"));
        pins.push_str(&format!("    {key}) expected={hash} ;;\n"));
        println!("{file}");
    }
    if sums.is_empty() {
        return Err("unsupported platform".into());
    }
    if only.is_none() {
        fs::write(
            out.join("install-skill-checker.sh"),
            installer(version, &pins)?,
        )?;
    }
    fs::write(out.join("SHA256SUMS"), sums)?;
    Ok(())
}
// Keep the checked-in installer usable by itself. Regenerate the release pins
// only after the actual archives are available, including for native tests.
fn installer(version: &str, pins: &str) -> Result<String> {
    let source = include_str!("../../scripts/install-skill-checker.sh").replace("\r\n", "\n");
    let (header, tail) = source
        .split_once("\nversion=")
        .ok_or("missing installer version")?;
    let (_, tail) = tail.split_once("\ntag=").ok_or("missing installer tag")?;
    let (_, tail) = tail.split_once('\n').ok_or("missing installer body")?;
    let marker = r#"case "${os}_$arch" in"#;
    let (body, tail) = tail.split_once(marker).ok_or("missing installer pins")?;
    let (_, footer) = tail
        .split_once("\nesac")
        .ok_or("missing end of installer pins")?;
    Ok(format!(
        "{header}\nversion={version}\ntag=$version\n{body}{marker}\n{pins}esac{footer}"
    ))
}

#[cfg(test)]
mod tests {
    use super::*;
    #[test]
    fn project_installer_replaces_old_pins() {
        let text = installer("1.2.3", "    linux_amd64) expected=abc ;;\n").unwrap();
        assert!(text.contains("\nversion=1.2.3\ntag=$version\n"));
        assert!(text.contains("linux_amd64) expected=abc ;;\nesac"));
        assert_eq!(text.matches(") expected=").count(), 1);
        assert!(text.contains("Archive SHA-256 mismatch."));
    }

    #[test]
    fn stable_archives() {
        for exe in ["skill-checker.exe", "skill-checker"] {
            let data = pack(exe, b"example").unwrap();
            assert_eq!(data, pack(exe, b"example").unwrap());
            let names = if exe.ends_with(".exe") {
                let z = zip::ZipArchive::new(Cursor::new(data)).unwrap();
                z.file_names().map(str::to_owned).collect::<Vec<_>>()
            } else {
                let mut t = tar::Archive::new(flate2::read::GzDecoder::new(&data[..]));
                t.entries()
                    .unwrap()
                    .map(|e| e.unwrap().path().unwrap().to_string_lossy().to_string())
                    .collect()
            };
            assert_eq!(names, [exe, "LICENSE"]);
        }
    }
}

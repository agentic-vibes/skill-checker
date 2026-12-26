//! Explicit updates only. No project configuration, credentials or repository data.
#![forbid(unsafe_code)]
use anyhow::{Context, Result, bail, ensure};
use semver::Version;
use serde::Deserialize;
use sha2::{Digest, Sha256};
use std::{
    env::{
        self,
        consts::{ARCH, OS},
    },
    io::Write,
    time::Duration,
};

const METADATA: u64 = 2 * 1024 * 1024;
const MAX_SIZE: u64 = 128 * 1024 * 1024;

#[derive(Deserialize)]
struct Release {
    tag_name: String,
    draft: bool,
    prerelease: bool,
    assets: Vec<Asset>,
}
#[derive(Deserialize)]
struct Asset {
    name: String,
}

fn filenames(tool: &str, version: &Version, os: &str, arch: &str) -> Result<(String, String)> {
    let suffix = if os == "windows" { ".exe" } else { "" };
    let name = match tool {
        "ai-instruction-checker" => format!("{tool}-{version}-{os}-{arch}{suffix}"),
        "ai-agent-memory" => format!("{tool}-{version}-{os}-{arch}.zip"),
        "skill-checker" => {
            let platform = if os == "macos" { "darwin" } else { os };
            let cpu = match arch {
                "aarch64" => "arm64",
                "x86_64" => "amd64",
                _ => bail!("unsupported CPU"),
            };
            let ext = if os == "windows" { "zip" } else { "tar.gz" };
            return Ok((
                format!("{tool}_{version}_{platform}_{cpu}.{ext}"),
                "SHA256SUMS".into(),
            ));
        }
        _ => bail!("unsupported tool"),
    };
    Ok((name.clone(), format!("{name}.sha256")))
}

fn verify(name: &str, sums: &[u8], data: &[u8]) -> Result<()> {
    let mut entries = std::str::from_utf8(sums)?.lines().filter_map(|line| {
        let mut fields = line.split_whitespace();
        let hash = fields.next()?;
        (fields.next()? == name && fields.next().is_none()).then_some(hash)
    });
    let expected = entries.next().context("missing SHA-256 entry")?;
    ensure!(
        entries.next().is_none()
            && expected.eq_ignore_ascii_case(&format!("{:x}", Sha256::digest(data))),
        "invalid SHA-256 for {name}"
    );
    Ok(())
}

#[cfg(feature = "archives")]
fn unpack(name: &str, binary: &str, data: &[u8]) -> Result<Vec<u8>> {
    use std::io::{Cursor, Read};
    fn read_binary(reader: impl Read) -> Result<Vec<u8>> {
        let mut bytes = vec![];
        reader.take(MAX_SIZE + 1).read_to_end(&mut bytes)?;
        ensure!(bytes.len() as u64 <= MAX_SIZE, "oversized executable");
        Ok(bytes)
    }
    if name.ends_with(".zip") {
        let mut zip = zip::ZipArchive::new(Cursor::new(data))?;
        let file = zip.by_name(binary)?;
        ensure!(file.is_file() && !file.is_symlink(), "invalid ZIP entry");
        return read_binary(file);
    }
    let stream = flate2::read::GzDecoder::new(data).take(MAX_SIZE + METADATA);
    for entry in tar::Archive::new(stream).entries()? {
        let file = entry?;
        if file.path_bytes() == binary.as_bytes() {
            ensure!(file.header().entry_type().is_file(), "invalid tar entry");
            return read_binary(file);
        }
    }
    bail!("missing executable")
}

fn install(data: &[u8]) -> Result<()> {
    let exe = env::current_exe()?.canonicalize()?;
    let mut staged =
        tempfile::NamedTempFile::new_in(exe.parent().context("unknown installation directory")?)?;
    staged.write_all(data)?;
    staged.as_file().sync_all()?;
    #[cfg(unix)]
    {
        staged
            .as_file()
            .set_permissions(exe.metadata()?.permissions())?;
        staged.persist(exe)?;
    }
    #[cfg(windows)]
    {
        // self-replace moves the original before copying the new file.
        // Keep a backup copy until the replacement has been committed.
        let backup = tempfile::tempdir_in(exe.parent().context("missing installation directory")?)?;
        let original = backup.path().join("original.exe");
        std::fs::copy(&exe, &original)?;
        if let Err(error) = self_replace::self_replace(staged.path()) {
            if !exe.exists() && std::fs::rename(&original, &exe).is_err() {
                let saved = backup.keep();
                bail!("replacement failed; original saved in {}", saved.display());
            }
            return Err(error.into());
        }
    }
    #[cfg(not(any(unix, windows)))]
    bail!("unsupported operating system");
    Ok(())
}

fn update(
    tool: &str,
    current: &str,
    check: bool,
    mut fetch: impl FnMut(&str, u64) -> Result<Vec<u8>>,
    replace: impl FnOnce(&[u8]) -> Result<()>,
) -> Result<String> {
    let repo = format!("agentic-vibes/{tool}");
    let metadata = fetch(
        &format!("https://api.github.com/repos/{repo}/releases/latest"),
        METADATA,
    )
    .context("cannot read latest stable GitHub release")?;
    let release: Release = serde_json::from_slice(&metadata)?;
    let latest = Version::parse(&release.tag_name)?;
    ensure!(
        !release.draft && !release.prerelease && latest.pre.is_empty() && latest.build.is_empty(),
        "expected a stable release"
    );
    if !latest.cmp_precedence(&Version::parse(current)?).is_gt() {
        return Ok(format!(
            "{tool} {current}: no newer stable release (latest {latest})"
        ));
    }
    let (name, sums) = filenames(tool, &latest, OS, ARCH)?;
    for file in [&name, &sums] {
        ensure!(
            release.assets.iter().any(|a| a.name == *file),
            "release {latest} is missing {file}"
        );
    }
    if check {
        return Ok(format!(
            "{tool} {current} -> {latest} available. Run {tool} update"
        ));
    }
    let base = format!("https://github.com/{repo}/releases/download/{latest}");
    let hashes = fetch(&format!("{base}/{sums}"), METADATA).context("cannot download checksums")?;
    let data =
        fetch(&format!("{base}/{name}"), MAX_SIZE).context("cannot download release asset")?;
    verify(&name, &hashes, &data)?;
    #[cfg(feature = "archives")]
    let data = if name.ends_with(".zip") || name.ends_with(".tar.gz") {
        unpack(&name, &format!("{tool}{}", env::consts::EXE_SUFFIX), &data)?
    } else {
        data
    };
    #[cfg(not(feature = "archives"))]
    ensure!(tool == "ai-instruction-checker", "archive support disabled");
    ensure!(!data.is_empty(), "empty executable");
    replace(&data).context("cannot replace executable; check installation permissions")?;
    Ok(format!("Updated {tool} {current} -> {latest}"))
}

pub fn run(tool: &str, current: &str, check: bool) -> u8 {
    // Keep ring for cross-builds without a CMake dependency.
    #[allow(deprecated)]
    let tls = ureq::tls::TlsConfig::builder()
        .unversioned_rustls_crypto_provider(rustls::crypto::ring::default_provider().into())
        .build();
    let agent = ureq::Agent::config_builder()
        .tls_config(tls)
        .https_only(true)
        .user_agent(format!("{tool}/{current}"))
        .timeout_global(Some(Duration::from_secs(120)))
        .build()
        .new_agent();
    let fetch = |url: &str, limit| {
        let mut response = agent.get(url).call().map_err(|e| match e {
            ureq::Error::StatusCode(code) => anyhow::anyhow!("GitHub HTTP {code}"),
            _ => anyhow::anyhow!("HTTPS request failed"),
        })?;
        Ok(response
            .body_mut()
            .with_config()
            .limit(limit)
            .read_to_vec()?)
    };
    match update(tool, current, check, fetch, install) {
        Ok(msg) => {
            println!("{msg}");
            0
        }
        Err(err) => {
            eprintln!("Update failed: {err:#}");
            2
        }
    }
}

#[cfg(test)]
mod tests;

use super::*;
use serde_json::json;

const TOOL: &str = "ai-instruction-checker";

fn release() -> serde_json::Value {
    let (name, sums) = filenames(TOOL, &Version::new(1, 10, 0), OS, ARCH).unwrap();
    json!({"tag_name":"1.10.0","draft":false,"prerelease":false,"assets":[{"name":name},{"name":sums}]})
}

#[test]
fn metadata_only() {
    for (current, check, available) in [
        ("1.9.0", true, true),
        ("1.10.0-beta.1", true, true),
        ("1.10.0", false, false),
        ("2.0.0", false, false),
    ] {
        let msg = update(TOOL,current,check,|url,_| {
            assert_eq!(url,"https://api.github.com/repos/agentic-vibes/ai-instruction-checker/releases/latest");
            Ok(release().to_string().into_bytes())
        }, |_|panic!()).unwrap();
        assert_eq!(msg.contains("available"), available);
    }
}

#[test]
fn reject_invalid_metadata() {
    for (key, value) in [
        ("draft", json!(true)),
        ("prerelease", json!(true)),
        ("tag_name", json!("2.0.0-beta.1")),
        ("tag_name", json!("../other")),
        ("assets", json!([])),
    ] {
        let mut metadata = release();
        metadata[key] = value;
        assert!(
            update(
                TOOL,
                "1.0.0",
                false,
                |url, _| {
                    assert!(url.ends_with("/latest"));
                    Ok(metadata.to_string().into_bytes())
                },
                |_| panic!()
            )
            .is_err()
        );
    }
}

#[test]
fn install_only_verified_asset() {
    let name = filenames(TOOL, &Version::new(1, 10, 0), OS, ARCH)
        .unwrap()
        .0;
    for valid in [false, true] {
        let mut installed = false;
        let result = update(
            TOOL,
            "1.9.0",
            false,
            |url, _| {
                if url.ends_with("/latest") {
                    return Ok(release().to_string().into_bytes());
                }
                let base = format!(
                    "https://github.com/agentic-vibes/{TOOL}/releases/download/1.10.0/{name}"
                );
                if url == format!("{base}.sha256") {
                    return Ok(format!("{:x}  {name}\n", Sha256::digest(b"binary")).into_bytes());
                }
                assert_eq!(url, base);
                Ok(if valid {
                    b"binary".to_vec()
                } else {
                    b"bad".to_vec()
                })
            },
            |bytes| {
                assert_eq!(bytes, b"binary");
                installed = true;
                Ok(())
            },
        );
        assert_eq!(result.is_ok(), valid);
        assert_eq!(installed, valid);
    }
}

#[test]
fn select_exact_unique_checksum() {
    let digest = format!("{:x}", Sha256::digest(b"ok"));
    let sums = format!("{digest}  other\n{digest}  app\n");
    verify("app", sums.as_bytes(), b"ok").unwrap();
    assert!(verify("app", sums.repeat(2).as_bytes(), b"ok").is_err());
    assert!(verify("ap", sums.as_bytes(), b"ok").is_err());
}

#[test]
fn release_layouts() {
    for (tool, os, arch, expected) in [
        (
            TOOL,
            "windows",
            "x86_64",
            "ai-instruction-checker-1.0.0-windows-x86_64.exe",
        ),
        (
            "ai-agent-memory",
            "macos",
            "aarch64",
            "ai-agent-memory-1.0.0-macos-aarch64.zip",
        ),
        (
            "skill-checker",
            "macos",
            "aarch64",
            "skill-checker_1.0.0_darwin_arm64.tar.gz",
        ),
        (
            "skill-checker",
            "linux",
            "x86_64",
            "skill-checker_1.0.0_linux_amd64.tar.gz",
        ),
        (
            "skill-checker",
            "windows",
            "aarch64",
            "skill-checker_1.0.0_windows_arm64.zip",
        ),
    ] {
        assert_eq!(
            filenames(tool, &Version::new(1, 0, 0), os, arch).unwrap().0,
            expected
        );
    }
}

#[cfg(feature = "archives")]
#[test]
fn only_extract_named_binary() {
    use flate2::{Compression, write::GzEncoder};
    let mut tar = tar::Builder::new(GzEncoder::new(vec![], Compression::fast()));
    let mut header = tar::Header::new_gnu();
    header.set_size(2);
    tar.append_data(&mut header, "app", &b"ok"[..]).unwrap();
    let tar = tar.into_inner().unwrap().finish().unwrap();
    let mut zip = zip::ZipWriter::new(std::io::Cursor::new(vec![]));
    zip.start_file("app", zip::write::SimpleFileOptions::default())
        .unwrap();
    zip.write_all(b"ok").unwrap();
    let zip = zip.finish().unwrap().into_inner();
    for (name, data) in [("app.zip", zip), ("app.tar.gz", tar)] {
        assert_eq!(unpack(name, "app", &data).unwrap(), b"ok");
        assert!(unpack(name, "other", &data).is_err());
    }
}

#[test]
fn replace_disposable_executable() {
    use std::{fs, process::Command};
    let exe = env::current_exe().unwrap();
    let filename = format!("disposable-update-test{}", env::consts::EXE_SUFFIX);
    if exe.file_name().unwrap() == filename.as_str() {
        // Only the child process replaces itself. Reuse this signed test binary
        // so the test stays offline and works with macOS code signing.
        install(&fs::read(&exe).unwrap()).unwrap();
        return;
    }
    let dir = tempfile::tempdir().unwrap();
    let copy = dir.path().join(filename);
    fs::copy(&exe, &copy).unwrap();
    assert!(
        Command::new(&copy)
            .args(["--exact", "tests::replace_disposable_executable"])
            .status()
            .unwrap()
            .success()
    );
    assert!(
        Command::new(copy)
            .arg("--list")
            .output()
            .unwrap()
            .status
            .success()
    );
}

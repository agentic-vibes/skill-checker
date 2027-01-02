#[test]
#[cfg(unix)]
fn absolute_binary_reads_profile_without_path() {
    use std::{fs, process::Command};
    let home = std::env::temp_dir().join(format!("skill-checker-profile-{}", std::process::id()));
    fs::create_dir(&home).unwrap();
    let config = home.join(".config/agentic-vibes");
    fs::create_dir_all(&config).unwrap();
    fs::write(
        config.join("components.json"),
        serde_json::json!({"profiles":home,"logs":home}).to_string(),
    )
    .unwrap();
    fs::write(
        home.join("skill-checker.json"),
        serde_json::json!({"profile":"standard","level":3}).to_string(),
    )
    .unwrap();
    let output = Command::new(env!("CARGO_BIN_EXE_skill-checker"))
        .current_dir(&home)
        .env("HOME", &home)
        .env_remove("PATH")
        .args(["check", "--invalid-for-profile-test"])
        .output()
        .unwrap();
    let log = fs::read_to_string(home.join("skill-checker.events")).unwrap();

    use sha2::{Digest, Sha256};
    let project = home.join("project");
    fs::create_dir_all(project.join("nested")).unwrap();
    let root = project.canonicalize().unwrap();
    let key: String = Sha256::digest(root.to_str().unwrap().as_bytes())
        .iter()
        .map(|b| format!("{b:02x}"))
        .collect();
    let dir = config.join("projects").join(key);
    fs::create_dir_all(dir.join("profiles")).unwrap();
    fs::create_dir_all(dir.join("logs")).unwrap();
    fs::write(
        dir.join("spec.json"),
        serde_json::json!({"root":root}).to_string(),
    )
    .unwrap();
    fs::copy(
        home.join("skill-checker.json"),
        dir.join("profiles/skill-checker.json"),
    )
    .unwrap();
    let nested = Command::new(env!("CARGO_BIN_EXE_skill-checker"))
        .current_dir(project.join("nested"))
        .env("HOME", &home)
        .env_remove("PATH")
        .args(["check", "--invalid-for-profile-test"])
        .output()
        .unwrap();
    assert_eq!(output.status.code(), nested.status.code());
    assert!(
        fs::read_to_string(dir.join("logs/skill-checker.events"))
            .unwrap()
            .contains("převzato parametrů")
    );
    assert_eq!(
        fs::read_to_string(home.join("skill-checker.events")).unwrap(),
        log
    );
    fs::remove_dir_all(&home).unwrap();
    assert!(!output.status.success());
    assert!(log.contains("parametrů 2"), "{log}");
    assert!(
        log.contains(&format!("kód {} ·", output.status.code().unwrap())),
        "{log}"
    );
    assert!(!log.contains("invalid-for-profile-test"));
}

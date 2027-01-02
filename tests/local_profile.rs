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
    fs::remove_dir_all(&home).unwrap();
    assert!(!output.status.success());
    assert!(log.contains("parametrů 2"), "{log}");
    assert!(
        log.contains(&format!("kód {} ·", output.status.code().unwrap())),
        "{log}"
    );
    assert!(!log.contains("invalid-for-profile-test"));
}

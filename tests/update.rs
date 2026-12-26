use std::process::Command;

#[test]
fn update_help_and_invalid_arguments_are_offline() {
    let dir = tempfile::tempdir().unwrap();
    let run = |arg: &str| {
        Command::new(env!("CARGO_BIN_EXE_skill-checker"))
            .args(["update", arg])
            .current_dir(dir.path())
            .output()
            .unwrap()
    };
    let help = run("--help");
    assert!(help.status.success());
    assert!(String::from_utf8_lossy(&help.stdout).contains("--check"));
    assert_eq!(run("--invalid").status.code(), Some(2));
    assert_eq!(dir.path().read_dir().unwrap().count(), 0);
}

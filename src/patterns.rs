pub fn comparison() -> &'static regex::Regex {
    rx!(r###"^\s*(?:[!=]=?|-[glne][et]\b|=~)"###)
}
pub fn escaped_example() -> &'static regex::Regex {
    rx!(r###"\\\x60[^\x60]*\\\x60"###)
}
pub fn example_comment() -> &'static regex::Regex {
    rx!(r###"(?i)^#\s*(?:example only\b|.*\(destructive\)\s*$)"###)
}
pub fn invocation() -> &'static regex::Regex {
    rx!(
        r###"(?:^|[\s(>])(!\x60(?:\x60\x60|[^\x60\s]))|(?:^|[^\w.-])(eval[ \t]+\S)|\b((?:(?:ba|z|k)?sh\s+-c|(?:node|ruby)\s+-e|python3?\s+-c)\s+["']?\$\([^(])"###
    )
}
pub fn md_invocation() -> &'static regex::Regex {
    rx!(
        r###"(?:^|[\s(>])(!\x60(?:\x60\x60|[^\x60\s]))|(?:^|[;&|]|\$\()[ \t]*(eval[ \t]+\S)|(?:^|[\s(\x60])(eval[ \t]+["'$\x60])|\b((?:(?:ba|z|k)?sh\s+-c|(?:node|ruby)\s+-e|python3?\s+-c)\s+["']?\$\([^(])"###
    )
}
pub fn md_risk() -> &'static regex::Regex {
    rx!(
        r###"\b(rm\s+(?:(?:-f|--force)\s+)*(?:-[rfRF]*[rR][rfRF]*|--recursive)\s|(?:curl|wget)\b[^|\n\x60]*\|\s*(?:sudo\s+)?(?:ba)?sh\b|git reset --hard)"###
    )
}
pub fn pin() -> &'static regex::Regex {
    rx!(
        r###"\b(?:npm (?:i|install)(?: -g| --global)?|pip3? install|uvx)\s+((?:@[\w.-]+/)?\w[\w.-]*)(?:@latest)?(?:\s|\x60|$)|\bnpx\s+(?:@[\w.-]+/)?[\w.-]+@latest\b|\b(?:read -p|npm init$|git add -p)"###
    )
}
pub fn placeholder() -> &'static regex::Regex {
    rx!(r###"\x60(?:(?:curl|wget)(?: -[a-zA-Z]+)? … \| (?:ba)?sh|node -e "\$\(curl …\)")\x60"###)
}
pub fn privilege() -> &'static regex::Regex {
    rx!(r###"\b(?:sudo|doas)\s+"###)
}
pub fn prohibition() -> &'static regex::Regex {
    rx!(r###"(?i)^(?:[-*] )?(?:never|do not) (?:run|use) `[^`]+`[.!]?$"###)
}
pub fn quoted_variable() -> &'static regex::Regex {
    rx!(r###"^"\$([a-zA-Z_]\w*)"$"###)
}
pub fn removal() -> &'static regex::Regex {
    rx!(r###"^rm -rf (?:-- )?"\$([a-zA-Z_]\w*)"$"###)
}
pub fn risk() -> &'static regex::Regex {
    rx!(
        r###"\b(rm\s+(?:(?:-f|--force)\s+)*(?:-[rfRF]*[rR][rfRF]*|--recursive)\s|(?:curl|wget)\b[^|\n]*\|\s*(?:sudo\s+)?(?:ba)?sh\b|git reset --hard)"###
    )
}
pub fn secret() -> &'static regex::Regex {
    rx!(
        r###"(gh[pousr]_[a-zA-Z0-9_]{20,}|github_pat_[a-zA-Z0-9_]{20,}|AKIA[A-Z0-9]{16}|sk-[A-Za-z0-9_-]{20,}|xox[baprs]-[A-Za-z0-9-]{12,}|-----BEGIN [A-Z ]*PRIVATE KEY-----)"###
    )
}
pub fn substitution() -> &'static regex::Regex {
    rx!(r###"(?:^|[;&|]\s+|\x60)\s*("?\$\([^(.…<\s][^()]*\)"?)"###)
}
pub fn temp_assignment() -> &'static regex::Regex {
    rx!(
        r###"^(?:local )?([a-zA-Z_]\w*)=(?:"\$\(mktemp -d(?: -t [\w.-]*X{3,})?\)"|\$\(mktemp -d(?: -t [\w.-]*X{3,})?\))(?:\s*\|\|\s*(?:return|exit)(?:\s+\d+)?)?$"###
    )
}
pub fn temp_source() -> &'static regex::Regex {
    rx!(r###"^\$\(mktemp(?: -d)?(?: -t [\w.-]*X{3,}| "[\w./$\x7b\x7d:-]*X{3,}")?\)$"###)
}
pub fn test_call() -> &'static regex::Regex {
    rx!(r###"^(?:assert\w*|expect\w*|verdict)\s+'[^']*'\s*\\$"###)
}
pub fn test_function() -> &'static regex::Regex {
    rx!(r###"(^|_)(self_?test|tests?|fixtures?)(_|$)"###)
}
pub fn test_payload() -> &'static regex::Regex {
    rx!(r###"^'\{[^']*\}'(?:\s+[\w.-]+)*$"###)
}
pub fn timeout_test() -> &'static regex::Regex {
    rx!(r###"^(?:\[\[?|\(\()\s*"?\$?[a-zA-Z_]\w*"?\s*(?:-gt|-ge|>=?)\s*\d+\s*(?:\]\]?|\)\))$"###)
}

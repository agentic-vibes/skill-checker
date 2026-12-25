"""Development only. Run in a venv containing the pinned skills-ref checkout."""
import pathlib
import subprocess
import sys
import tempfile

from skills_ref.validator import validate

cases = [
    ("canonical", "good", "SKILL.md", "", "Review migrations", 0, 0),
    ("normalized", "ｇood", "SKILL.md", "", "Review migrations", 0, 0),
    ("uppercase", "GOOD", "SKILL.md", "", "Review migrations", 1, 1),
    ("extra", "good", "SKILL.md", "other: x", "Review migrations", 1, 1),
    ("case", "good", "skill.md", "", "Review migrations", 0, 1),
    ("number", "good", "SKILL.md", "metadata:\n  version: 1", "Review migrations", 0, 1),
    ("quoted", "good", "SKILL.md", "metadata:\n  version: '1'", "Review migrations", 0, 0),
    ("delimiter", "good", "SKILL.md", "", "'left---right'", 1, 0),
]
for label, name, filename, extra, desc, reference, expected in cases:
    with tempfile.TemporaryDirectory() as root:
        path = pathlib.Path(root) / "good"
        path.mkdir()
        (path / filename).write_text(
            f"---\nname: {name}\ndescription: {desc}\n{extra}\n---\nReview.\n",
            encoding="utf-8",
        )
        actual = int(bool(validate(path)))
        result = subprocess.run([sys.argv[1], "check", path], capture_output=True)
        print(label, actual, result.returncode)
        assert (actual, result.returncode) == (reference, expected)

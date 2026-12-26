"""Score offline public entry points. Supply a directory of numbered SKILL.md copies."""
import hashlib
import json
from pathlib import Path
import subprocess
import sys
import tempfile


def score(binary, directory):
    tp = fp = fn = tn = 0
    for rank, name, positive, sha in json.loads(
        Path("tests/public-labels.json").read_text()
    ):
        data = (directory / str(rank)).read_bytes()
        if hashlib.sha256(data).hexdigest() != sha:
            raise ValueError(f"Wrong revision or line endings at rank {rank}")
        with tempfile.TemporaryDirectory() as tmp:
            skill = Path(tmp) / name
            skill.mkdir()
            (skill / "SKILL.md").write_bytes(data)
            result = subprocess.run(
                [binary, "check", "--format", "json", skill], capture_output=True
            )
            if result.returncode not in (0, 1):
                raise ValueError(f"Incomplete scan at rank {rank}")
            report = json.loads(result.stdout)
            if not report["complete"] or report["summary"]["skills"] != 1:
                raise ValueError(f"Bad report at rank {rank}")
            hit = any(f["id"] == "QUALITY_SCRIPT_PIN" for f in report["findings"])
            tp += positive and hit
            fp += not positive and hit
            fn += positive and not hit
            tn += not positive and not hit
            if positive != hit:
                print(rank, name, "FP" if hit else "FN")
    print(f"{tp=} {fp=} {fn=} {tn=} precision={tp/(tp+fp):.1%} recall={tp/(tp+fn):.1%}")


if __name__ == "__main__":
    for executable in sys.argv[2:]:
        print(executable)
        score(executable, Path(sys.argv[1]))

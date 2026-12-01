"""Validate the OpenSpec proposals affected by a pull request."""
import json
import os
from pathlib import Path, PurePosixPath
import subprocess
import sys


def changed_proposals(diff):
    fields = iter(diff.split(b"\0")[:-1])
    proposals = set()
    for status in fields:
        path_count = 2 if status.startswith((b"R", b"C")) else 1
        for _ in range(path_count):
            parts = PurePosixPath(os.fsdecode(next(fields))).parts
            if parts[:2] != ("openspec", "changes") or len(parts) < 4:
                continue
            if parts[2] == "archive":
                if len(parts) >= 5:
                    proposals.add(f"archive/{parts[3]}")
            else:
                proposals.add(parts[2])
    return proposals


def validate_proposal(root, proposal):
    command = ["openspec", "validate", "--strict", "--no-interactive"]
    if not proposal.startswith("archive/"):
        return subprocess.run([*command, "--type", "change", "--", proposal], cwd=root).returncode

    # OpenSpec 2.2 reports archives in bulk, even when given a positional ID.
    result = subprocess.run([*command, "--archived", "--json"], cwd=root, stdout=subprocess.PIPE)
    try:
        items = json.loads(result.stdout)["items"]
        item = next(item for item in items if item["id"] == proposal.split("/", 1)[1])
    except (ValueError, KeyError, StopIteration):
        print(f"No OpenSpec validation result for {proposal}", file=sys.stderr)
        return 1
    print(json.dumps(item, ensure_ascii=True))
    return 0 if item["valid"] else 1


def validate_changed(root, proposals, validate=validate_proposal):
    failed = False
    for proposal in sorted(proposals):
        if (root / "openspec" / "changes" / proposal).is_dir():
            failed |= validate(root, proposal) != 0
    return int(failed)


def main(base, head):
    diff = subprocess.check_output([
        "git", "diff", "--find-renames", "--name-status", "-z",
        f"{base}...{head}", "--", "openspec/changes/",
    ])
    return validate_changed(Path.cwd(), changed_proposals(diff))


if __name__ == "__main__":
    sys.exit(main(*sys.argv[1:]))

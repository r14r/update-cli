#!/usr/bin/env python3
"""Check or safely create the project VERSION and update-cli.yaml files."""

import argparse
import pathlib
import re
import sys

SEMVER = re.compile(r"v?[0-9]+\.[0-9]+\.[0-9]+")
SAFE_SLUG = re.compile(r"[^a-z0-9-]+")


def check(root: pathlib.Path, fix: bool = False) -> int:
    root = root.resolve()
    version = root / "VERSION"
    manifest = root / "update-cli.yaml"
    failures = 0

    if not version.is_file():
        if fix and not version.exists():
            candidate = None
            for source in (root / "current" / "VERSION", root / "src" / "VERSION"):
                if source.is_file():
                    value = source.read_text(encoding="utf-8").strip()
                    if SEMVER.fullmatch(value):
                        candidate = value.lstrip("v")
                        break
            value = candidate or "0.0.0"
            version.write_text(value + "\n", encoding="utf-8")
            print(f"FIX VERSION: created {version} ({value})")
        else:
            print(f"ERROR: VERSION missing or not a regular file: {version}", file=sys.stderr)
            failures += 1
    if version.is_file():
        value = version.read_text(encoding="utf-8").strip()
        if not SEMVER.fullmatch(value):
            print(f"ERROR: invalid VERSION {value!r} in {version}; refusing to overwrite", file=sys.stderr)
            failures += 1
        else:
            print(f"OK VERSION: {value}")

    if not manifest.is_file():
        if fix and not manifest.exists():
            slug = SAFE_SLUG.sub("-", root.name.lower()).strip("-") or "project"
            # Deliberately minimal: do not invent commands, deploy targets, or
            # credentials. The owner can configure tasks and update sources later.
            body = (
                "schemaVersion: 2\n"
                "project:\n"
                f"  name: {slug}\n"
                f"  slug: {slug}\n"
                "  type: generic\n"
            )
            manifest.write_text(body, encoding="utf-8")
            print(f"FIX update-cli.yaml: created {manifest}")
        else:
            print(f"ERROR: update-cli.yaml missing or not a regular file: {manifest}", file=sys.stderr)
            failures += 1
    if manifest.is_file():
        content = manifest.read_text(encoding="utf-8")
        if not re.search(r"(?m)^schemaVersion:\\s*2\\s*$", content):
            print(f"ERROR: update-cli.yaml missing schemaVersion: 2: {manifest}; refusing to overwrite", file=sys.stderr)
            failures += 1
        else:
            print(f"OK update-cli.yaml: {manifest}")
    return 1 if failures else 0


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--root", type=pathlib.Path, default=pathlib.Path.cwd())
    parser.add_argument("--fix", action="store_true")
    args, _ = parser.parse_known_args()
    return check(args.root, args.fix)


if __name__ == "__main__":
    sys.exit(main())

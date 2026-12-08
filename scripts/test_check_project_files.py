#!/usr/bin/env python3
"""Regression tests for the root-file diagnostics used by just recipes."""

import contextlib
import importlib.util
import io
import pathlib
import tempfile
import unittest

SCRIPT = pathlib.Path(__file__).with_name("check_project_files.py")
spec = importlib.util.spec_from_file_location("check_project_files", SCRIPT)
checker = importlib.util.module_from_spec(spec)
spec.loader.exec_module(checker)


def run_check(root: pathlib.Path, *, fix: bool = False):
    """Capture diagnostic output while keeping assertions on both streams."""
    stdout = io.StringIO()
    stderr = io.StringIO()
    with contextlib.redirect_stdout(stdout), contextlib.redirect_stderr(stderr):
        status = checker.check(root, fix=fix)
    return status, stdout.getvalue(), stderr.getvalue()


class CheckProjectFilesTest(unittest.TestCase):
    def test_missing_files_fail_without_mutation(self):
        with tempfile.TemporaryDirectory() as temp:
            root = pathlib.Path(temp)
            status, stdout, stderr = run_check(root)
            self.assertEqual(status, 1)
            self.assertEqual(stdout, "")
            self.assertIn("ERROR: VERSION missing", stderr)
            self.assertIn("ERROR: update-cli.yaml missing", stderr)
            self.assertFalse((root / "VERSION").exists())
            self.assertFalse((root / "update-cli.yaml").exists())

    def test_fix_creates_valid_starter_files(self):
        with tempfile.TemporaryDirectory(prefix="my-project-") as temp:
            root = pathlib.Path(temp)
            status, stdout, stderr = run_check(root, fix=True)
            self.assertEqual(status, 0)
            self.assertEqual(stderr, "")
            self.assertIn("FIX VERSION: created", stdout)
            self.assertIn("FIX update-cli.yaml: created", stdout)
            self.assertEqual((root / "VERSION").read_text(), "0.0.0\n")
            self.assertIn("schemaVersion: 2", (root / "update-cli.yaml").read_text())
            status, stdout, stderr = run_check(root)
            self.assertEqual(status, 0)
            self.assertEqual(stderr, "")
            self.assertIn("OK VERSION", stdout)
            self.assertIn("OK update-cli.yaml", stdout)

    def test_fix_uses_existing_current_version(self):
        with tempfile.TemporaryDirectory() as temp:
            root = pathlib.Path(temp)
            (root / "current").mkdir()
            (root / "current" / "VERSION").write_text("2.7.4\n")
            status, stdout, stderr = run_check(root, fix=True)
            self.assertEqual(status, 0)
            self.assertEqual(stderr, "")
            self.assertIn("(2.7.4)", stdout)
            self.assertEqual((root / "VERSION").read_text(), "2.7.4\n")

    def test_invalid_existing_files_are_never_overwritten(self):
        with tempfile.TemporaryDirectory() as temp:
            root = pathlib.Path(temp)
            (root / "VERSION").write_text("invalid\n")
            (root / "update-cli.yaml").write_text("not a manifest\n")
            status, stdout, stderr = run_check(root, fix=True)
            self.assertEqual(status, 1)
            self.assertEqual(stdout, "")
            self.assertIn("ERROR: invalid VERSION", stderr)
            self.assertIn("ERROR: update-cli.yaml missing schemaVersion", stderr)
            self.assertEqual((root / "VERSION").read_text(), "invalid\n")
            self.assertEqual((root / "update-cli.yaml").read_text(), "not a manifest\n")


if __name__ == "__main__":
    unittest.main()

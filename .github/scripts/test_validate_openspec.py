import importlib.util
import unittest
from pathlib import Path


class ChangedProposals(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        path = Path(__file__).with_name("validate_openspec.py")
        spec = importlib.util.spec_from_file_location("validate_openspec", path)
        cls.validator = importlib.util.module_from_spec(spec)
        spec.loader.exec_module(cls.validator)

    def test_rename_from_active_to_archive_and_delete(self):
        diff = (
            b"R100\0openspec/changes/old/tasks.md\0"
            b"openspec/changes/archive/2026-12-01-old/tasks.md\0"
            b"D\0openspec/changes/other/design.md\0"
            b"M\0README.md\0"
        )
        self.assertEqual(
            self.validator.changed_proposals(diff),
            {"old", "archive/2026-12-01-old", "other"},
        )

    def test_validation_continues_after_failure(self):
        calls = []

        def record(root, proposal):
            calls.append(proposal)
            return 1 if proposal == "bad" else 0

        import tempfile

        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            for name in ("bad", "good"):
                (root / "openspec" / "changes" / name).mkdir(parents=True)
            self.assertEqual(
                self.validator.validate_changed(root, {"good", "removed", "bad"}, record),
                1,
            )
        self.assertEqual(calls, ["bad", "good"])


if __name__ == "__main__":
    unittest.main()

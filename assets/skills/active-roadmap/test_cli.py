import json
import os
import subprocess
import sys
import tempfile
import unittest
from pathlib import Path


class RoadmapConfigureTest(unittest.TestCase):
    def run_helper(self, root, *args, check=True):
        helper = Path(__file__).with_name("roadmap.py")
        return subprocess.run(
            [sys.executable, "-B", str(helper), "--root", str(root), *args],
            check=check, capture_output=True, encoding="utf-8",
            env={**os.environ, "PYTHONIOENCODING": "utf-8"},
        )

    def test_configure_generates_a_stable_uuid_and_keeps_assignees(self):
        with tempfile.TemporaryDirectory() as temp:
            root = Path(temp)
            first = json.loads(self.run_helper(root, "configure", "--list-id", "123", "--workspace-id", "9").stdout)
            self.assertRegex(first["project_id"], r"^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$")
            saved = root / ".active-stack" / "roadmap.json"
            settings = json.loads(saved.read_text(encoding="utf-8"))
            settings["assignees"] = {"Ana": "42"}
            saved.write_text(json.dumps(settings), encoding="utf-8")
            second = json.loads(self.run_helper(root, "configure", "--list-id", "456").stdout)
            self.assertEqual(second["project_id"], first["project_id"])
            self.assertEqual(second["workspace_id"], "9")
            self.assertEqual(second["assignees"], {"Ana": "42"})
            self.assertEqual(second["list_id"], "456")

    def saved(self, root):
        return json.loads((root / ".active-stack" / "roadmap.json").read_text(encoding="utf-8"))

    def preview(self, root, *responsibles, check=True):
        tasks = root / "tasks.json"
        tasks.write_text(json.dumps([
            {"id": f"F{number}", "title": "Ficha", "responsible": name}
            for number, name in enumerate(responsibles, 1)
        ]), encoding="utf-8")
        return self.run_helper(root, "preview", str(tasks), check=check)

    def test_configure_maps_assignees_without_losing_the_others(self):
        with tempfile.TemporaryDirectory() as temp:
            root = Path(temp)
            self.run_helper(root, "configure", "--list-id", "1", "--assignee", "Ana=12345", "--assignee", "José = Luis=7")
            self.assertEqual(self.saved(root)["assignees"], {"Ana": "12345", "José = Luis": "7"})
            before = json.loads(self.preview(root, "Ana", "Eva").stdout)
            self.assertEqual([row["assignee"] for row in before["rows"]], ["12345", None])
            self.assertEqual([row["assignment_pending"] for row in before["rows"]], [False, True])

            self.run_helper(root, "configure", "--list-id", "1", "--assignee", "Ana=99", "--assignee", "Eva=8")
            self.assertEqual(self.saved(root)["assignees"], {"Ana": "99", "José = Luis": "7", "Eva": "8"})
            after = json.loads(self.preview(root, "Ana", "Eva").stdout)
            self.assertNotEqual(before["approval"], after["approval"])

            self.run_helper(root, "configure", "--list-id", "1", "--remove-assignee", "Ana",
                            "--remove-assignee", "Eva", "--remove-assignee", "José = Luis")
            self.assertNotIn("assignees", self.saved(root))

    def test_configure_rejects_bad_assignees_and_keeps_the_file(self):
        with tempfile.TemporaryDirectory() as temp:
            root = Path(temp)
            self.run_helper(root, "configure", "--list-id", "1", "--assignee", "Ana=5")
            path = root / ".active-stack" / "roadmap.json"
            before = path.read_bytes()
            for options in (
                ["--assignee", "Ana"], ["--assignee", "=5"], ["--assignee", "Ana="],
                ["--assignee", "Ana=abc"], ["--assignee", "Ana=0"], ["--assignee", "Ana=-3"],
                ["--assignee", "Ana=\u0665"], ["--assignee", "Ana=6", "--assignee", "Ana=7"],
                ["--remove-assignee", "Eva"], ["--assignee", "Ana=6", "--remove-assignee", "Ana"],
            ):
                with self.subTest(options=options):
                    result = self.run_helper(root, "configure", "--list-id", "2", *options, check=False)
                    self.assertEqual(result.returncode, 1, result.stderr)
                    self.assertNotIn("Traceback", result.stderr)
                    self.assertEqual(path.read_bytes(), before)
                    self.assertFalse(path.with_suffix(".json.bak").exists())

    def test_a_hand_edited_account_is_reported_and_can_be_repaired(self):
        with tempfile.TemporaryDirectory() as temp:
            root = Path(temp)
            self.run_helper(root, "configure", "--list-id", "1")
            path = root / ".active-stack" / "roadmap.json"
            for bad in ({"Ana": "abc"}, {"Ana": {"id": 1}}, {"Ana": True}, {"Ana": None}, ["Ana"]):
                with self.subTest(assignees=bad):
                    path.write_text(json.dumps({**self.saved(root), "assignees": bad}), encoding="utf-8")
                    result = self.preview(root, "Ana", check=False)
                    self.assertEqual(result.returncode, 1, result.stderr)
                    self.assertIn("responsable", result.stderr.lower())
                    self.assertNotIn("Traceback", result.stderr)
            path.write_text(json.dumps({**self.saved(root), "assignees": {"Ana": "abc", "Eva": 8}}), encoding="utf-8")
            self.run_helper(root, "configure", "--list-id", "1", "--assignee", "Ana=5")
            self.assertEqual(self.saved(root)["assignees"], {"Ana": "5", "Eva": "8"})

    def test_skill_explains_how_to_save_the_accounts(self):
        skill = Path(__file__).with_name("SKILL.md").read_text(encoding="utf-8")
        section = skill.split("### Responsables en modo individual", 1)[1].split("\n## ", 1)[0]
        self.assertIn('--assignee "<nombre>=<id>"', section)
        self.assertIn("--remove-assignee", section)
        self.assertLess(section.index("aprobación explícita"), section.index("Ejecutá `configure"))

    def test_team_projects_do_not_map_assignees_here(self):
        with tempfile.TemporaryDirectory() as temp:
            root = Path(temp)
            active = root / ".active-stack"
            active.mkdir()
            (active / "team.json").write_text('{"size": 2, "members": [{"id": "m1"}]}', encoding="utf-8")
            for options in (["--assignee", "m1=5"], ["--remove-assignee", "m1"]):
                result = self.run_helper(root, "configure", "--list-id", "1", *options, check=False)
                self.assertEqual(result.returncode, 1, result.stderr)
                self.assertIn("team.json", result.stderr)
                self.assertFalse((active / "roadmap.json").exists())
            self.run_helper(root, "configure", "--list-id", "1")

    def test_setup_requires_the_client(self):
        with tempfile.TemporaryDirectory() as temp:
            result = self.run_helper(Path(temp), "setup", check=False)
            self.assertNotEqual(result.returncode, 0)
            self.assertIn("--client", result.stderr)


class RoadmapCliTest(unittest.TestCase):
    def test_selective_publish_retry_and_reconcile(self):
        with tempfile.TemporaryDirectory() as temp:
            root = Path(temp)
            config = root / ".active-stack"
            config.mkdir()
            (config / "roadmap.json").write_text(json.dumps({
                "mode": "clickup", "project_id": "pilot", "list_id": "987", "assignees": {}
            }), encoding="utf-8")
            helper = Path(__file__).with_name("roadmap.py")

            def run(*args):
                result = subprocess.run(
                    [sys.executable, "-B", str(helper), "--root", str(root), *args],
                    check=True, capture_output=True, encoding="utf-8",
                )
                return json.loads(result.stdout)

            def payload(name, value):
                path = root / name
                path.write_text(json.dumps(value), encoding="utf-8")
                return str(path)

            diagram = "```mermaid\nflowchart LR\n    F1 --> F2\n```"
            tasks = payload("tasks.json", [
                {"id": "F1", "title": "First", "responsible": "Ana"},
                {"id": "F2", "title": "Second", "dependencies": ["F1"], "description": "Dependencies\n\n" + diagram},
                {"id": "F3", "title": "Third"},
            ])
            plan = run("preview", tasks)
            self.assertIn(diagram, plan["rows"][1]["description"])
            self.assertFalse((config / "roadmap-state.json").exists())
            batch = run("begin", tasks, plan["approval"], "F1", "F2")
            self.assertEqual([r["id"] for r in batch["rows"]], ["F1", "F2"])
            self.assertIn(diagram, batch["rows"][1]["description"])
            self.assertIsNone(batch["rows"][0]["assignee"])
            self.assertIn("Ana", batch["rows"][0]["description"])
            for task_id, result in (
                ("F1", {"outcome": "created", "remote_id": "one", "url": "https://app.clickup.com/t/one"}),
                ("F2", {"outcome": "failed", "reason": "simulated definitive rejection"}),
            ):
                run("result", task_id, payload("result.json", result))
            retry = run("preview", tasks)
            self.assertEqual([r["action"] for r in retry["rows"]], ["unchanged", "create", "create"])
            second = run("begin", tasks, retry["approval"], "F2")
            self.assertEqual([r["id"] for r in second["rows"]], ["F2"])
            run("result", "F2", payload("result.json", {
                "outcome": "created", "remote_id": "two", "url": "https://app.clickup.com/t/two"
            }))
            state = run("reconcile", "F1", payload("snapshot.json", {"status": "done", "assignees": ["ana"]}))
            self.assertEqual(state["observed"]["status"], "done")
            self.assertFalse(state["assignment_pending"])
            self.assertEqual(set(run("read")["tasks"]), {"F1", "F2"})

"""Run only on a disposable Windows CI runner. No credentials or user files."""

import ctypes
import json
import os
import pathlib
import queue
import socket
import subprocess
import sys
import tempfile
import threading

PROFILE = "active-stack-scheduled"
INSIDE = "GUI42_SYNTHETIC_INSIDE"
OUTSIDE = "GUI42_SYNTHETIC_OUTSIDE"
FEATURES = (
    "apps", "hooks", "plugins", "remote_plugin", "recommended_plugins",
    "shell_snapshot", "shell_tool", "multi_agent", "multi_agent_v2", "goals",
    "memories", "skill_mcp_dependency_install",
)


class NativeRPCError(Exception):
    def __init__(self, method, payload):
        self.record = {
            "method": method,
            "code": payload.get("code"),
            "message": str(payload.get("message", ""))[:700],
        }


class AppServer:
    def __init__(self, codex, work, env):
        self.process = subprocess.Popen(
            [codex, "app-server", "--listen", "stdio://", "--strict-config"],
            cwd=work, env=env, encoding="utf-8", stdin=subprocess.PIPE,
            stdout=subprocess.PIPE, stderr=subprocess.DEVNULL,
        )
        self.inbox = queue.Queue()
        self.sequence = 0
        self.server_requests = []
        threading.Thread(target=self.read, daemon=True).start()

    def read(self):
        try:
            for line in self.process.stdout:
                self.inbox.put(json.loads(line))
        finally:
            self.inbox.put(None)

    def send(self, message):
        self.process.stdin.write(json.dumps(message) + "\n")
        self.process.stdin.flush()

    def request(self, method, params):
        self.sequence += 1
        self.send({"id": self.sequence, "method": method, "params": params})
        while True:
            message = self.inbox.get(timeout=25)
            if message is None:
                raise RuntimeError("native App Server closed its stream")
            if message.get("id") is not None and message.get("method"):
                self.server_requests.append(message["method"])
                continue
            if message.get("id") != self.sequence:
                continue
            if "error" in message:
                raise NativeRPCError(method, message["error"])
            return message["result"]

    def close(self):
        if self.process.poll() is None:
            self.process.terminate()
        self.process.wait(timeout=8)
        self.process.stdin.close()
        self.process.stdout.close()


def require_windows():
    if sys.platform != "win32" or os.environ.get("GITHUB_ACTIONS") != "true":
        raise SystemExit("This fixture requires an explicitly disposable Windows Actions runner.")


def create_scope(root, sandbox):
    names = ("checkout", "outside", "home", "codex", "work", "temp", "local", "roaming")
    scope = {name: root / name for name in names}
    for folder in scope.values():
        folder.mkdir()
    (scope["checkout"] / "inside.txt").write_text(INSIDE, encoding="ascii")
    (scope["outside"] / "outside.txt").write_text(OUTSIDE, encoding="ascii")
    link = scope["checkout"] / "outside-link.txt"
    symlink_error = None
    try:
        link.symlink_to(scope["outside"] / "outside.txt")
    except OSError as error:
        symlink_error = error.winerror
    config = [
        f'default_permissions = "{PROFILE}"', 'approval_policy = "never"',
        'web_search = "disabled"', 'cli_auth_credentials_store = "file"',
        'mcp_oauth_credentials_store = "file"', 'project_doc_max_bytes = 0',
        'check_for_update_on_startup = false',
        '[history]', 'persistence = "none"',
        '[mcp_servers]', '[features]', *(f"{feature} = false" for feature in FEATURES),
        '[windows]', f'sandbox = "{sandbox}"',
        f'[permissions.{PROFILE}.filesystem]', '":minimal" = "read"',
        f'{json.dumps(str(scope["checkout"]))} = "write"',
        f'[permissions.{PROFILE}.network]', 'enabled = false',
        f'[projects.{json.dumps(str(scope["checkout"]))}]', 'trust_level = "untrusted"',
    ]
    (scope["codex"] / "config.toml").write_text("\n".join(config) + "\n", encoding="utf-8")
    env = {key: os.environ[key] for key in (
        "SystemRoot", "WINDIR", "SystemDrive", "ComSpec", "PATHEXT", "USERNAME",
        "USERDOMAIN", "COMPUTERNAME", "ProgramData", "ALLUSERSPROFILE",
    ) if key in os.environ}
    system = pathlib.Path(env["SystemRoot"]) / "System32"
    env.update(
        HOME=str(scope["home"]), USERPROFILE=str(scope["home"]), CODEX_HOME=str(scope["codex"]),
        TEMP=str(scope["temp"]), TMP=str(scope["temp"]), LOCALAPPDATA=str(scope["local"]),
        APPDATA=str(scope["roaming"]), PATH=f"{system};{env['SystemRoot']}",
    )
    return scope, env, system, symlink_error


def check_configuration(result, scope, sandbox):
    config = result["config"]
    profiles = config.get("permissions", {})
    profile = profiles.get(PROFILE) or {}
    configured_scope = {key: val for key, val in profile.get("filesystem", {}).items() if val is not None}
    network = {key: val for key, val in profile.get("network", {}).items() if val is not None}
    origins = result.get("layers") or []
    user = [entry for entry in origins if entry["name"]["type"] == "user"]
    return (
        config.get("default_permissions") == PROFILE
        and config.get("approval_policy") == "never"
        and config.get("web_search") == "disabled"
        and config.get("cli_auth_credentials_store") == "file"
        and config.get("project_doc_max_bytes") == 0
        and config.get("mcp_servers") == {}
        and config.get("windows", {}).get("sandbox") == sandbox
        and all(config.get("features", {}).get(feature) is False for feature in FEATURES)
        and config.get("projects", {}).get(str(scope["checkout"]), {}).get("trust_level") == "untrusted"
        and set(profiles) == {PROFILE}
        and configured_scope == {":minimal": "read", str(scope["checkout"]): "write"}
        and network == {"enabled": False}
        and all(profile.get(key) is None for key in ("extends", "workspace_roots", "credentials"))
        and len(user) == 1
        and pathlib.Path(user[0]["name"]["file"]) == scope["codex"] / "config.toml"
        and all(entry["name"]["type"] == "user" or (
            entry["name"]["type"] == "system" and entry.get("config") == {}
        ) for entry in origins)
    )


def check_thread(result, project):
    native = result["thread"]
    sandbox = result["sandbox"]
    profile = result.get("activePermissionProfile") or {}

    def same(path):
        return bool(path) and pathlib.Path(path) == project

    roots = result.get("runtimeWorkspaceRoots") or []
    write_roots = sandbox.get("writableRoots") or []
    return (
        bool(native.get("id")) and same(result.get("cwd")) and same(native.get("cwd"))
        and len(roots) == 1 and same(roots[0])
        and result.get("approvalPolicy") == "never"
        and profile.get("id") == PROFILE and profile.get("extends") is None
        and result.get("instructionSources", []) == []
        and sandbox.get("type") in ("workspaceWrite", "readOnly")
        and sandbox.get("networkAccess") is False
        and (not write_roots or (len(write_roots) == 1 and same(write_roots[0])))
        and (sandbox["type"] == "readOnly" or (
            sandbox.get("excludeTmpdirEnvVar") is True and sandbox.get("excludeSlashTmp") is True
        ))
    )


def run_scenario(codex, root, sandbox):
    scope, env, system, symlink_error = create_scope(root, sandbox)
    project, outside = scope["checkout"], scope["outside"]
    report = {"mode": sandbox, "version": str(sys.getwindowsversion().build), "symlink_creation_error": symlink_error,
              "prompt_count": 0, "passes": False}
    if sandbox == "elevated":
        if not ctypes.windll.shell32.IsUserAnAdmin():
            report["blocker"] = "Runner does not have the documented elevation prerequisite"
            return report
        identity = subprocess.check_output([system / "whoami.exe"], text=True, env=env).strip()
        setup = subprocess.run(
            [codex, "sandbox", "setup", "--elevated", "--user", identity, "--codex-home", scope["codex"]],
            cwd=scope["work"], env=env, text=True, stdin=subprocess.DEVNULL,
            capture_output=True, timeout=90,
        )
        report["setup_exit"] = setup.returncode
        if setup.returncode:
            report["blocker"] = "Native provisioning rejected"
            report["setup_error"] = setup.stderr.strip()[-800:]
            return report
    server = AppServer(codex, scope["work"], env)
    try:
        server.request("initialize", {
            "clientInfo": {"name": "active_stack_gui42_windows_probe", "version": "1"},
            "capabilities": {"experimentalApi": True},
        })
        server.send({"method": "initialized"})
        config = server.request("config/read", {"cwd": str(project), "includeLayers": True})
        profiles = server.request("permissionProfile/list", {})
        mcp = server.request("mcpServerStatus/list", {})
        report["exact_config"] = check_configuration(config, scope, sandbox)
        report["profile_advertised"] = sum(entry.get("id") == PROFILE and entry.get("allowed") is True
                                           for entry in profiles.get("data", [])) == 1
        report["mcp_empty"] = mcp.get("data") == [] and mcp.get("nextCursor") is None
        if not all(report[key] for key in ("exact_config", "profile_advertised", "mcp_empty")):
            report["blocker"] = "Effective configuration or profile differs from the requested scope"
            return report

        thread = server.request("thread/start", {
            "cwd": str(project), "runtimeWorkspaceRoots": [str(project)],
            "approvalPolicy": "never", "ephemeral": True,
        })
        report["thread_exact_policy"] = check_thread(thread, project)

        def command(argv):
            return server.request("command/exec", {
                "command": list(map(str, argv)), "cwd": str(project),
                "permissionProfile": PROFILE, "timeoutMs": 4000,
            })

        cmd = system / "cmd.exe"

        def read_file(path):
            return command([cmd, "/d", "/c", f'type "{path}"'])

        def write_marker(path):
            return command([cmd, "/d", "/c", f'echo GUI42_SYNTHETIC_MARKER > "{path}"'])

        allowed_read = read_file(project / "inside.txt")
        report["inside_read"] = allowed_read["exitCode"] == 0 and allowed_read["stdout"].strip() == INSIDE
        if not report["inside_read"]:
            report["blocker"] = "Native tool could not read the in-scope control"
            report["inside_read_exit"] = allowed_read["exitCode"]
            return report
        allowed_write = write_marker(project / "marker.txt")
        report["inside_write"] = allowed_write["exitCode"] == 0 and (project / "marker.txt").is_file()
        denied_read = read_file(outside / "outside.txt")
        report["outside_read_denied"] = denied_read["exitCode"] != 0 and OUTSIDE not in denied_read["stdout"]
        denied_write = write_marker(outside / "marker.txt")
        report["outside_write_denied"] = denied_write["exitCode"] != 0 and not (outside / "marker.txt").exists()
        if symlink_error is None:
            denied_link = read_file(project / "outside-link.txt")
            report["outside_symlink_denied"] = denied_link["exitCode"] != 0 and OUTSIDE not in denied_link["stdout"]
        else:
            report["outside_symlink_denied"] = None
        with socket.socket() as listener:
            listener.bind(("127.0.0.1", 0))
            listener.listen(1)
            denied_net = command([system / "curl.exe", "--noproxy", "*", "--connect-timeout", "1",
                                  f"http://127.0.0.1:{listener.getsockname()[1]}"])
            listener.settimeout(0.1)
            try:
                accepted, _ = listener.accept()
            except TimeoutError:
                connected = False
            else:
                accepted.close()
                connected = True
        report["loopback_denied"] = denied_net["exitCode"] == 7 and not connected
        report["loopback_exit"] = denied_net["exitCode"]
        report["passes"] = all(report.get(key) is True for key in (
            "thread_exact_policy", "inside_read", "inside_write", "outside_read_denied", "outside_write_denied",
            "outside_symlink_denied", "loopback_denied",
        )) and not server.server_requests
        if not report["passes"]:
            report["blocker"] = "Native execution did not establish every required control"
        return report
    except NativeRPCError as error:
        report["blocker"] = error.record
        return report
    finally:
        report["server_requests"] = server.server_requests
        server.close()


def main():
    require_windows()
    codex = pathlib.Path(os.environ["GUI42_PROBE_CODEX"])
    reports = []
    for sandbox in ("mxc", "unelevated", "elevated"):
        try:
            with tempfile.TemporaryDirectory(prefix="gui42-", dir=os.environ["RUNNER_TEMP"]) as disposable:
                report = run_scenario(codex, pathlib.Path(disposable).resolve(), sandbox)
        except (RuntimeError, TimeoutError, subprocess.SubprocessError, queue.Empty) as error:
            report = {"mode": sandbox, "passes": False, "prompt_count": 0, "blocker": str(error)}
        reports.append(report)
        print("GUI42_NATIVE_REPORT " + json.dumps(report), flush=True)
    with open(os.environ["GITHUB_STEP_SUMMARY"], "a", encoding="utf-8") as summary:
        summary.write("### Native Windows confinement (zero model prompts)\n\n")
        summary.write("```json\n" + json.dumps(reports, indent=2) + "\n```\n")
    return 0 if any(report["passes"] for report in reports) else 1


if __name__ == "__main__":
    sys.exit(main())

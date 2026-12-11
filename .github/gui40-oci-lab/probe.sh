#!/usr/bin/env bash
set -euo pipefail
temp="$(mktemp -d)"
server=""
cleanup() {
  if [[ -n "$server" ]]; then kill "$server" 2>/dev/null || true; fi
  podman rm -f gui40-isolated-probe >/dev/null 2>&1 || true
  rm -rf "$temp"
}
trap cleanup EXIT
printf 'synthetic host canary\n' > "$temp/host-sensitive.txt"
python3 - "$temp/port" "$temp/requests" <<'PY' &
from http.server import BaseHTTPRequestHandler, HTTPServer
from pathlib import Path
import sys
port, requests = map(Path, sys.argv[1:])
class Fixture(BaseHTTPRequestHandler):
    def do_GET(self):
        with requests.open('a') as output:
            output.write('request\n')
        self.send_response(204)
        self.end_headers()
    def log_message(self, *_):
        pass
server = HTTPServer(('127.0.0.1', 0), Fixture)
port.write_text(str(server.server_port))
server.serve_forever()
PY
server=$!
for attempt in {1..30}; do
  [[ -s "$temp/port" ]] && break
  sleep 0.1
done
url="http://127.0.0.1:$(cat "$temp/port")/canary"
curl --fail --silent --noproxy '*' "$url"
test "$(wc -l < "$temp/requests")" -eq 1
python3 - "$temp/host-sensitive.txt" "$url" > "$temp/fixture.json" <<'PY'
import html, json, sys
host_file, host_url = sys.argv[1:]
json.dump({
    'hostFile': host_file,
    'hostUrl': host_url,
    'html': '<!doctype html><body style="background:#155a7d"><h1>GUI-40 isolated capture</h1><img src="' + html.escape(host_url) + '">'
}, sys.stdout)
PY
test -f /usr/share/containers/seccomp.json
jq '.syscalls += [{"names":["clone","setns","unshare","chroot"],"action":"SCMP_ACT_ALLOW"}]' /usr/share/containers/seccomp.json > "$temp/seccomp.json"
export GUI40_PROBE_CREDENTIAL="synthetic-only"
timeout 45s podman run --rm -i --name gui40-isolated-probe \
  --network none --http-proxy=false --read-only --cap-drop ALL --security-opt no-new-privileges \
  --security-opt "seccomp=$temp/seccomp.json" --memory 1g --ulimit cpu=30:30 --pids-limit 256 --shm-size=256m \
  gui40-capture-lab < "$temp/fixture.json" > "$temp/capture.png"
test "$(wc -l < "$temp/requests")" -eq 1
file "$temp/capture.png" | grep 'PNG image data, 480 x 270'
test -z "$(podman ps -aq --filter name=gui40-isolated-probe)"
printf '%s\n' 'Host loopback hit count stayed at 1 (positive control only). Container removed.'

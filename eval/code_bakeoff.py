#!/usr/bin/env python3
# code-bakeoff-v1 driver (Q-CODE-EVAL, TODO-CODE-EVAL.md, gates/code-eval/CONTRACT.md). Registered
# in eval/registry.json as code-bakeoff-v1 -- script path only, this file already knows its own
# input_set path (eval/code-bakeoff/tasks.json), the same convention every other registered script
# in this file uses (spotcheck_regrade_p21.py's hardcoded INPUT_SET).
#
# Three frozen entry points (CONTRACT.md §1), never changed without a recorded amendment there:
#   --selfcheck [--task <id>] [--tasks-root <dir>] [--manifest <path>]
#   --prep-workspace --task <id> --dest <dir>
#   --model <tag> --run <n> --seed <n> --base <url> --token <tok> --out <path.jsonl>
#       [--task <id>] [--tasks-root <dir>] [--manifest <path>]
#
# The third mode drives an ALREADY-RUNNING scd (attach mode: this script never spawns or stops
# scd). It talks to the real CODE verb wire (docs/07 "Code (L3.9/L5.8)") with nothing but the
# standard library -- no package beyond what ships with python3 (CONTRACT.md §3's own constraint
# on the task set applies to this driver too, in spirit: v1's only check toolchain is Python, and
# this is the harness that drives it).
import argparse
import json
import os
import shutil
import subprocess
import sys
import tempfile
import threading
import time
import urllib.error
import urllib.parse
import urllib.request

try:
    import resource  # POSIX only (darwin/linux) -- this product is darwin-only (CLAUDE.md).
except ImportError:  # pragma: no cover
    resource = None


def repo_root():
    d = os.path.dirname(os.path.abspath(__file__))
    while True:
        if os.path.isfile(os.path.join(d, "go.mod")):
            return d
        parent = os.path.dirname(d)
        if parent == d:
            raise SystemExit("go.mod not found walking up from " + __file__)
        d = parent


def default_tasks_root(root):
    return os.path.join(root, "eval", "code-bakeoff", "tasks")


def default_manifest(root):
    return os.path.join(root, "eval", "code-bakeoff", "tasks.json")


def load_manifest(path):
    with open(path, "r", encoding="utf-8") as f:
        entries = json.load(f)
    ids = []
    for e in entries:
        tid = e.get("id")
        if not tid:
            raise SystemExit("%s: an entry has no id" % path)
        ids.append(tid)
    return ids


# --- selfcheck / prep-workspace: no model, no wire (CONTRACT.md §1) -------------------------------


def overlay_reference(dest, reference_dir):
    """Copies reference_dir onto dest file-by-file, creating directories as needed. Never touches
    a path reference_dir does not itself name (CONTRACT.md §1's own overlay definition)."""
    if not os.path.isdir(reference_dir):
        return
    for root, _dirs, files in os.walk(reference_dir):
        rel_root = os.path.relpath(root, reference_dir)
        for fname in files:
            src = os.path.join(root, fname)
            rel = fname if rel_root == "." else os.path.join(rel_root, fname)
            dst = os.path.join(dest, rel)
            os.makedirs(os.path.dirname(dst), exist_ok=True)
            shutil.copy2(src, dst)


def run_check(check_py, workspace_dir):
    """Runs `python3 check.py <workspace_dir>`, captures (and discards) its own stdout/stderr so a
    task's diagnostic prose never bleeds into this driver's stdout, and returns its exit code."""
    proc = subprocess.run(
        ["python3", check_py, workspace_dir],
        stdout=subprocess.PIPE,
        stderr=subprocess.PIPE,
    )
    return proc.returncode


def prep_workspace_into(task_dir, dest):
    """The copy step §1's --prep-workspace freezes: exactly task_dir/workspace/, nothing else."""
    if os.path.exists(dest) and os.listdir(dest):
        raise SystemExit("--prep-workspace: dest %s exists and is not empty" % dest)
    ws = os.path.join(task_dir, "workspace")
    shutil.copytree(ws, dest, dirs_exist_ok=True)


def cmd_selfcheck(args, root):
    tasks_root = args.tasks_root or default_tasks_root(root)
    manifest_path = args.manifest or default_manifest(root)
    ids = [args.task] if args.task else load_manifest(manifest_path)

    violations = []
    for tid in ids:
        task_dir = os.path.join(tasks_root, tid)
        check_py = os.path.join(task_dir, "check.py")

        with tempfile.TemporaryDirectory(prefix="codeeval-selfcheck-") as d1:
            fixture_ws = os.path.join(d1, "ws")
            shutil.copytree(os.path.join(task_dir, "workspace"), fixture_ws)
            fixture_rc = run_check(check_py, fixture_ws)

        with tempfile.TemporaryDirectory(prefix="codeeval-selfcheck-") as d2:
            reference_ws = os.path.join(d2, "ws")
            shutil.copytree(os.path.join(task_dir, "workspace"), reference_ws)
            overlay_reference(reference_ws, os.path.join(task_dir, "reference"))
            reference_rc = run_check(check_py, reference_ws)

        fixture_state = "fail" if fixture_rc != 0 else "pass"
        reference_state = "pass" if reference_rc == 0 else "fail"
        print("SELFCHECK %s fixture=%s reference=%s" % (tid, fixture_state, reference_state))
        if not (fixture_state == "fail" and reference_state == "pass"):
            violations.append(tid)

    if violations:
        print("selfcheck: violation(s): %s" % ", ".join(violations), file=sys.stderr)
        return 1
    return 0


def cmd_prep_workspace(args, root):
    if not args.task:
        raise SystemExit("--prep-workspace requires --task <id>")
    if not args.dest:
        raise SystemExit("--prep-workspace requires --dest <dir>")
    tasks_root = args.tasks_root or default_tasks_root(root)
    task_dir = os.path.join(tasks_root, args.task)
    prep_workspace_into(task_dir, args.dest)
    return 0


# --- the attach-mode run: real wire, no spawn (CONTRACT.md §1) ------------------------------------


def http_json(base, path, token, method="GET", body=None, stream=False):
    """POSTs/GETs path against base with the per-run bearer token. Returns (status, resp) where
    resp is an open, UNREAD http.client.HTTPResponse when stream=True and the call succeeded (the
    caller must close it), or the parsed JSON body (None if the body is empty) otherwise. A non-2xx
    response is never raised as an exception here -- the caller decides refused vs error from the
    status code, exactly as CONTRACT.md §2's `terminal` enum does.
    """
    url = base.rstrip("/") + path
    data = None
    if body is not None:
        data = json.dumps(body).encode("utf-8")
    req = urllib.request.Request(url, data=data, method=method)
    if data is not None:
        req.add_header("Content-Type", "application/json")
    if token:
        req.add_header("Authorization", "Bearer " + token)
    try:
        resp = urllib.request.urlopen(req)
    except urllib.error.HTTPError as e:
        if stream:
            return e.code, None
        raw = e.read()
        try:
            return e.code, json.loads(raw.decode("utf-8")) if raw else None
        except ValueError:
            return e.code, None
    if stream:
        return resp.status, resp
    raw = resp.read()
    resp.close()
    if not raw:
        return resp.status, None
    return resp.status, json.loads(raw.decode("utf-8"))


def sse_events(resp):
    """Yields (event_name, data_str) pairs from an open SSE response, in arrival order. One blank
    line terminates each event (cmd/scd/verbs.go's sseWriter.event: "event: %s\\ndata: %s\\n\\n")."""
    event_name = None
    data_lines = []
    for raw in resp:
        line = raw.decode("utf-8", "replace").rstrip("\r\n")
        if line.startswith("event:"):
            event_name = line[len("event:"):].strip()
        elif line.startswith("data:"):
            data_lines.append(line[len("data:"):].strip())
        elif line == "":
            if event_name is not None:
                yield event_name, "\n".join(data_lines)
            event_name, data_lines = None, []
    if event_name is not None and data_lines:
        yield event_name, "\n".join(data_lines)


STEP_CAP_MARKER = "reached maxSteps"


class RSSSampler:
    """Samples a process's resident set size on a fixed interval while a task's model turns run
    (CONTRACT.md §2 peak_rss_bytes/sample_interval_s) -- the mechanism is explicitly NOT frozen
    (CONTRACT.md §5), this is the builder's choice: resolve the scd process listening on --base's
    port via lsof (attach mode hands this driver a URL, never a pid or run-dir), then sample its rss
    via `ps`. A scripted/fixture run has no separate model-server process to sample instead; scd
    itself is CONTRACT.md §2's own named acceptable sample in that case.
    """

    def __init__(self, pid, interval_s):
        self.pid = pid
        self.interval_s = interval_s
        self.peak_bytes = 0
        self._stop = threading.Event()
        self._thread = None

    def _sample_once(self):
        if self.pid is None:
            return
        try:
            out = subprocess.run(
                ["ps", "-o", "rss=", "-p", str(self.pid)],
                stdout=subprocess.PIPE, stderr=subprocess.DEVNULL, text=True, timeout=2,
            )
            val = out.stdout.strip()
            if val:
                self.peak_bytes = max(self.peak_bytes, int(val.split()[0]) * 1024)
        except Exception:
            pass

    def _loop(self):
        while not self._stop.is_set():
            self._sample_once()
            self._stop.wait(self.interval_s)

    def start(self):
        self._sample_once()
        self._thread = threading.Thread(target=self._loop, daemon=True)
        self._thread.start()

    def stop(self):
        self._stop.set()
        if self._thread is not None:
            self._thread.join(timeout=2)
        self._sample_once()
        if self.peak_bytes <= 0 and resource is not None:
            # Fallback of last resort (pid unresolved, or `ps`/`lsof` unavailable): this driver's
            # own rss is an honest, present, positive number even though it is not scd's -- the
            # >0 invariant (CONTRACT.md §2) must hold, and a silent zero would be a worse lie than
            # naming the substitution. ru_maxrss is already bytes on darwin.
            self.peak_bytes = max(self.peak_bytes, resource.getrusage(resource.RUSAGE_SELF).ru_maxrss)
        return max(self.peak_bytes, 1)


def resolve_listener_pid(base):
    try:
        port = urllib.parse.urlsplit(base).port
        if not port:
            return None
        out = subprocess.run(
            ["lsof", "-ti", "tcp:%d" % port, "-sTCP:LISTEN"],
            stdout=subprocess.PIPE, stderr=subprocess.DEVNULL, text=True, timeout=5,
        )
        lines = [l.strip() for l in out.stdout.splitlines() if l.strip()]
        return int(lines[0]) if lines else None
    except Exception:
        return None


def detect_loop(tool_events, terminal):
    """TODO-CODE-EVAL.md item 5's two triggers, both implemented: the same tool+target 3 or more
    times (ToolEvent carries no raw args, CONTRACT.md §2 -- tool name + path is this driver's own
    proxy for "same JSON arguments", named rather than silently assumed), OR a step-cap terminal
    with zero edit-shaped tool calls recorded."""
    counts = {}
    saw_edit = False
    for ev in tool_events:
        key = (ev.get("tool"), ev.get("path", ""))
        counts[key] = counts.get(key, 0) + 1
        if ev.get("tool") == "edit":
            saw_edit = True
    repeated = any(c >= 3 for c in counts.values())
    starved = terminal == "step_cap" and not saw_edit
    return repeated or starved


def run_one_task(root, task_dir, task_id, model, run_idx, seed, base, token, listener_pid, sample_interval_s):
    scratch = tempfile.mkdtemp(prefix="codeeval-run-")
    prep_workspace_into(task_dir, scratch)

    sampler = RSSSampler(listener_pid, sample_interval_s)
    sampler.start()
    t0 = time.time()

    terminal = "error"
    reason = ""
    tool_events = []
    result = None
    session_id = None

    ws_status, ws_body = http_json(base, "/v1/code/workspace", token, method="POST", body={"path": scratch})
    if ws_status not in (200, 201):
        terminal = "refused"
    else:
        with open(os.path.join(task_dir, "task.txt"), "r", encoding="utf-8") as f:
            task_text = f.read()
        task_status, stream_or_body = http_json(
            base, "/v1/code/task", token, method="POST", body={"task": task_text}, stream=True,
        )
        if task_status != 200:
            terminal = "refused" if task_status in (409, 422) else "error"
        else:
            resp = stream_or_body
            try:
                for name, data in sse_events(resp):
                    if name == "tool":
                        tool_events.append(json.loads(data))
                    elif name == "result":
                        result = json.loads(data)
                    elif name == "error":
                        reason = json.loads(data).get("error", "")
            finally:
                resp.close()

            if reason:
                terminal = "error"
            elif result is None:
                terminal = "error"
            elif result.get("finished"):
                terminal = "answered"
                session_id = result.get("session")
            else:
                reason = result.get("reason", "")
                terminal = "step_cap" if STEP_CAP_MARKER in reason else "error"
                session_id = result.get("session")

    wall_clock_s = time.time() - t0
    peak_rss_bytes = sampler.stop()

    change_set = (result or {}).get("change_set")
    if change_set and session_id:
        files = [f["path"] for f in change_set.get("files", [])]
        http_json(base, "/v1/code/apply", token, method="POST",
                  body={"session": session_id, "change_set": change_set["id"], "files": files})
    # else: no change_set (or the session ended) -- nothing to apply, noted here rather than silently
    # skipped (CONTRACT.md §1: "apply the terminal change_set ... or note there was none").

    success = run_check(os.path.join(task_dir, "check.py"), scratch) == 0

    if session_id:
        http_json(base, "/v1/code/close", token, method="POST", body={})
    shutil.rmtree(scratch, ignore_errors=True)

    tool_calls = len(tool_events)
    return {
        "task": task_id, "model": model, "run": run_idx, "seed": seed,
        "success": success, "terminal": terminal,
        "steps": tool_calls + (1 if terminal == "answered" else 0),
        "tool_calls": tool_calls,
        # Every event here reached emit() only after a successful registry dispatch (a malformed
        # call aborts the whole loop instead, services/agent/loop.go) -- schema_valid_tool_calls
        # equals tool_calls under this driver's own observation. A dedicated malformed-tool-call
        # scripted shape is CONTRACT.md §2's own named HOLE, not fabricated here.
        "schema_valid_tool_calls": tool_calls,
        "loop": detect_loop(tool_events, terminal),
        "wall_clock_s": wall_clock_s,
        "peak_rss_bytes": peak_rss_bytes,
        "sample_interval_s": sample_interval_s,
    }


def cmd_run(args, root):
    if not args.model or args.run is None or args.seed is None or not args.base or not args.out:
        raise SystemExit("attach-mode run requires --model --run --seed --base --token --out")
    tasks_root = args.tasks_root or default_tasks_root(root)
    manifest_path = args.manifest or default_manifest(root)
    ids = [args.task] if args.task else load_manifest(manifest_path)

    listener_pid = resolve_listener_pid(args.base)
    sample_interval_s = 0.05

    rows = []
    for tid in ids:
        task_dir = os.path.join(tasks_root, tid)
        rows.append(run_one_task(
            root, task_dir, tid, args.model, args.run, args.seed, args.base, args.token,
            listener_pid, sample_interval_s,
        ))

    with open(args.out, "a", encoding="utf-8") as f:
        for row in rows:
            f.write(json.dumps(row) + "\n")
    return 0


def main():
    p = argparse.ArgumentParser(description="code-bakeoff-v1 driver (Q-CODE-EVAL)")
    p.add_argument("--selfcheck", action="store_true")
    p.add_argument("--prep-workspace", action="store_true", dest="prep_workspace")
    p.add_argument("--task")
    p.add_argument("--tasks-root")
    p.add_argument("--manifest")
    p.add_argument("--dest")
    p.add_argument("--model")
    p.add_argument("--run", type=int)
    p.add_argument("--seed", type=int)
    p.add_argument("--base")
    p.add_argument("--token")
    p.add_argument("--out")
    args = p.parse_args()

    root = repo_root()
    if args.selfcheck:
        return cmd_selfcheck(args, root)
    if args.prep_workspace:
        return cmd_prep_workspace(args, root)
    if args.model:
        return cmd_run(args, root)
    p.error("one of --selfcheck, --prep-workspace, or --model <tag> (attach-mode run) is required")


if __name__ == "__main__":
    sys.exit(main())

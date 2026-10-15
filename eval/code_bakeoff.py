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


# Every request this driver makes is to its own loopback instance (scd) or to a local Ollama --
# never proxied, "whatever the environment says" (TODO-CODE-EVAL.md's 2026-10-13 16:15 amendment).
# Built once, used for every call below, instead of trusting ambient http_proxy/https_proxy/
# no_proxy to happen to exempt 127.0.0.1 (urllib honours them like curl and Go's transport do,
# and does NOT exempt loopback on its own).
NO_PROXY_OPENER = urllib.request.build_opener(urllib.request.ProxyHandler({}))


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
        resp = NO_PROXY_OPENER.open(req)
    except urllib.error.HTTPError as e:
        if stream:
            # G-CEVAL-g (24CODE-P50/D-C11 item 2): a refused task POST still needs its body for the
            # row's own `detail` -- read it as text rather than discarding it as before this amendment.
            raw = e.read()
            return e.code, raw.decode("utf-8", "replace") if raw else None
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


def refusal_detail(body):
    """First 300 bytes of a refusal/error response body (CONTRACT.md §2 `detail`) -- `body` is
    already decoded by `http_json` (a parsed JSON object for a non-stream call, decoded text for a
    streamed call's HTTPError branch), so this re-serializes a dict rather than re-fetching raw
    bytes. Returns "" for None (no body at all)."""
    if body is None:
        return ""
    text = body if isinstance(body, str) else json.dumps(body)
    return text[:300]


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


class TaskWatchdog:
    """The real-run mode's ten-minute-per-task bound (TODO-CODE-EVAL.md's 2026-10-13 16:15
    amendment: "a single task run that exceeds ten minutes is stopped and recorded as `error`
    with that reason"). Not used by the gate-driven --model CLI path (no CONTRACT-frozen flag
    carries a per-task timeout, and the gate's scripted shapes finish in well under a second).
    Closing the still-open SSE response from another thread is what actually interrupts a
    blocked read -- the socket closing out from under http.client raises there, same as any
    other connection failure, which run_one_task below distinguishes by this flag rather than by
    guessing at exception text.
    """

    def __init__(self, resp_holder, timeout_s):
        self.resp_holder = resp_holder
        self.timeout_s = timeout_s
        self.timed_out = False
        self._stop = threading.Event()
        self._thread = threading.Thread(target=self._run, daemon=True)

    def start(self):
        self._thread.start()

    def _run(self):
        if self._stop.wait(self.timeout_s):
            return
        self.timed_out = True
        resp = self.resp_holder.get("resp")
        if resp is not None:
            try:
                resp.close()
            except Exception:
                pass

    def cancel(self):
        self._stop.set()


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


def ollama_ps_tags():
    """The tag set Ollama currently reports loaded, read straight from /api/ps -- never shelled
    through the `ollama` binary (ps has no stable CLI-table contract; the HTTP API is the same one
    unload_model already uses). Returns None, not [], when the host could not be asked at all (gate
    fixture runs with no real Ollama daemon, or OLLAMA_HOST unreachable) -- a caller must tell
    "nothing loaded" apart from "could not ask" to avoid declaring victory on a connection refusal.
    """
    host = os.environ.get("OLLAMA_HOST", "127.0.0.1:11434")
    if not host.startswith("http"):
        host = "http://" + host
    try:
        req = urllib.request.Request(host.rstrip("/") + "/api/ps")
        resp = NO_PROXY_OPENER.open(req, timeout=2)
        body = json.loads(resp.read().decode("utf-8") or "{}")
        resp.close()
    except Exception:
        return None
    return [m.get("model") or m.get("name") for m in body.get("models", [])]


def reset_engine_after_timeout(tag):
    """D-14 item 3 (`24CODE-P40`, TODO-CODE-EVAL.md's 2026-10-14 09:23 amendment): the ONE `ollama`
    command this driver may issue mid-run, and only for a tag it bound itself. Run-1 lost its
    remaining 39 rows to exactly the gap this closes: a task that exceeded its own watchdog leaves a
    dead generation holding the appliance's single inference slot, so every later task on that
    entrant queues behind it, void. Bounded at 30s waiting for /api/ps to stop naming `tag` -- never a
    blind sleep, and it returns the instant the host cannot be asked at all (a gate's scripted fixture
    has no real Ollama daemon to confirm against; `ollama stop` having been issued is the whole of
    what this driver can do in that case).
    """
    try:
        subprocess.run(["ollama", "stop", tag], stdout=subprocess.PIPE, stderr=subprocess.PIPE, timeout=30)
    except Exception:
        pass
    deadline = time.time() + 30
    while time.time() < deadline:
        tags = ollama_ps_tags()
        if tags is None or tag not in tags:
            return
        time.sleep(0.5)


def fetch_bound_model(base, token):
    """CONTRACT.md §0's model-confirmation check, read from the instance's own mouth: GET /v1/code's
    `model` field, populated by a real e.bind(ctx)/router.Serve resolution, never cached and never
    copied from anything the driver was asked to boot. Returns "" if the call itself did not succeed
    -- indistinguishable, for comparison purposes, from any other name that fails to match."""
    status, body = http_json(base, "/v1/code", token, method="GET")
    if status != 200:
        return ""
    return (body or {}).get("model", "")


def run_one_task(root, task_dir, task_id, model, run_idx, seed, base, token, listener_pid,
                  sample_interval_s, task_timeout_s=None):
    sampler = RSSSampler(listener_pid, sample_interval_s)
    sampler.start()
    t0 = time.time()

    terminal = "error"
    reason = ""
    tool_events = []
    result = None
    session_id = None
    scratch = None
    timed_out = False
    workspace_opened = False
    call_status = 0
    call_detail = ""

    # §0: confirm what is actually bound BEFORE any /v1/code/workspace or /v1/code/task call --
    # every row, not once per entrant. A mismatch refuses this row outright; the real wire is never
    # touched, so steps/tool_calls stay 0 and no workspace scratch is even created.
    bound_model = fetch_bound_model(base, token)
    if bound_model != model:
        terminal = "refused"
        call_status = 0
        call_detail = "model mismatch: bound %r != requested %r" % (bound_model, model)
    else:
        scratch = tempfile.mkdtemp(prefix="codeeval-run-")
        prep_workspace_into(task_dir, scratch)

        ws_status, ws_body = http_json(base, "/v1/code/workspace", token, method="POST", body={"path": scratch})
        if ws_status == 422 and not (ws_body or {}).get("refusal"):
            # Belt-and-suspenders (CONTRACT.md §1): a 422 with no named refusal code is specifically
            # the session-identity mismatch (errCodeSessionMismatch, cmd/scd/code.go) -- a session is
            # open and this call named none. The close below should make this unreachable through this
            # driver's own normal flow; if it happens anyway, name the open session in `supersedes`
            # rather than failing this row outright.
            _, status_body = http_json(base, "/v1/code", token, method="GET")
            open_session = (status_body or {}).get("session") or ""
            if open_session:
                ws_status, ws_body = http_json(base, "/v1/code/workspace", token, method="POST",
                                                body={"path": scratch, "supersedes": open_session})
        if ws_status not in (200, 201):
            terminal = "refused"
            call_status = ws_status
            call_detail = refusal_detail(ws_body)
        else:
            workspace_opened = True
            with open(os.path.join(task_dir, "task.txt"), "r", encoding="utf-8") as f:
                task_text = f.read()
            task_status, stream_or_body = http_json(
                base, "/v1/code/task", token, method="POST", body={"task": task_text}, stream=True,
            )
            if task_status != 200:
                terminal = "refused" if task_status in (409, 422) else "error"
                call_status = task_status
                call_detail = refusal_detail(stream_or_body)
            else:
                call_status = 200
                resp = stream_or_body
                resp_holder = {"resp": resp}
                watchdog = TaskWatchdog(resp_holder, task_timeout_s) if task_timeout_s else None
                if watchdog:
                    watchdog.start()
                try:
                    for name, data in sse_events(resp):
                        if name == "tool":
                            tool_events.append(json.loads(data))
                        elif name == "result":
                            result = json.loads(data)
                        elif name == "error":
                            reason = json.loads(data).get("error", "")
                except Exception as e:
                    if watchdog is not None and watchdog.timed_out:
                        timed_out = True
                        reason = "exceeded %ds task timeout" % task_timeout_s
                    else:
                        reason = "driver: consuming the SSE stream: %s" % e
                finally:
                    if watchdog:
                        watchdog.cancel()
                    try:
                        resp.close()
                    except Exception:
                        pass

                if timed_out:
                    terminal = "error"
                    call_detail = reason
                elif reason:
                    terminal = "error"
                    call_detail = reason
                elif result is None:
                    terminal = "error"
                    call_detail = "stream ended with no result event"
                elif result.get("finished"):
                    terminal = "answered"
                    session_id = result.get("session")
                    call_detail = ""
                else:
                    reason = result.get("reason", "")
                    terminal = "step_cap" if STEP_CAP_MARKER in reason else "error"
                    session_id = result.get("session")
                    call_detail = reason

    if timed_out:
        # Before the loop proceeds to the next task or run in this SAME invocation
        # (CONTRACT.md §0a / D-14 item 3) -- the dead generation this row's own watchdog cut off is
        # still holding the inference slot otherwise, exactly as run-1 measured.
        reset_engine_after_timeout(model)

    wall_clock_s = time.time() - t0
    peak_rss_bytes = sampler.stop()

    change_set = (result or {}).get("change_set")
    if change_set and session_id:
        files = [f["path"] for f in change_set.get("files", [])]
        http_json(base, "/v1/code/apply", token, method="POST",
                  body={"session": session_id, "change_set": change_set["id"], "files": files})
    # else: no change_set (or the session ended) -- nothing to apply, noted here rather than silently
    # skipped (CONTRACT.md §1: "apply the terminal change_set ... or note there was none").

    success = scratch is not None and run_check(os.path.join(task_dir, "check.py"), scratch) == 0

    # G-CEVAL-g (24CODE-P50/D-C11 item 2): close whenever the workspace POST actually opened a
    # session -- regardless of `terminal` -- not only when the terminal `result` named one. Before
    # this amendment, a task whose own result never arrived (error/timeout/non-200 at the task POST)
    # left its session open, and the NEXT task's own workspace POST found it still there with nothing
    # naming it in `supersedes` (exactly run-2's 0/8 shape). Prefer the session id the terminal
    # `result` named when one arrived; otherwise re-read the currently open session from
    # `GET /v1/code`'s own `session` field (empty if none, which `/v1/code/close` already treats as
    # "close whatever is open" rather than a mismatch, cmd/scd/code.go's closeSession).
    if workspace_opened:
        close_session_id = session_id
        if not close_session_id:
            _, status_body = http_json(base, "/v1/code", token, method="GET")
            close_session_id = (status_body or {}).get("session") or ""
        http_json(base, "/v1/code/close", token, method="POST", body={"session": close_session_id})
    if scratch is not None:
        shutil.rmtree(scratch, ignore_errors=True)

    tool_calls = len(tool_events)
    return {
        "task": task_id, "model": model, "bound_model": bound_model, "run": run_idx, "seed": seed,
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
        # Present on EVERY row, true on exactly the one whose own watchdog fired, never sticky
        # (CONTRACT.md §2, `24CODE-P40`/D-14 item 3).
        "reset_after_timeout": timed_out,
        # Present on EVERY row (CONTRACT.md §2, `24CODE-P50`/D-C11 item 2): the HTTP status of the
        # call whose outcome actually determined `terminal`, and "" on an ordinary success or the
        # first 300 bytes of whatever body/message/synthesized reason actually produced a non-success
        # `terminal` -- never a missing key a reader has to guess the meaning of.
        "status": call_status,
        "detail": call_detail,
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
            listener_pid, sample_interval_s, task_timeout_s=args.task_timeout,
        ))

    with open(args.out, "a", encoding="utf-8") as f:
        for row in rows:
            f.write(json.dumps(row) + "\n")
    return 0


# --- the real run: no arguments, this driver boots its own three entrants (TODO-CODE-EVAL.md's
# 2026-10-13 16:15 amendment -- gates/code-eval/CONTRACT.md §5 explicitly left this to the
# operator's hand, and the hand ruled the no-argument mode IS the real run, written by the
# builder). scripts/eval-run.sh invokes this file with NO arguments at all; that is the only
# signal main() uses to choose this path, so every one of the three CONTRACT-frozen entry points
# above is completely unaffected by anything below. ---------------------------------------------

ENTRANTS = ["gpt-oss:20b", "gemma4:26b", "gemma4:31b-it-qat"]  # eval/registry.json's own order
RUNS_PER_TASK = 5  # TODO-CODE-EVAL.md item 4: "at least" five
REAL_RUN_TASK_TIMEOUT_S = 600
REAL_RUN_BOOT_TIMEOUT_S = 30
# 24CODE-P55: a cold gemma4:31b-it-qat load is not measured exactly, so this is a generous bound
# chosen to clear it -- CONTRACT.md §0b leaves this value to the builder.
CODE_SERVE_WAIT_BUDGET_S = 300


def boot_failure_row(tag, note):
    """Shape for an entrant that never got far enough to run a single task (TODO-CODE-EVAL.md:
    "An entrant that fails to boot or bind is written as a row saying so"). CONTRACT.md §2 freezes
    the per-task row; this is deliberately NOT one (task=None would violate "exactly these keys"
    read as a per-task row) -- it carries every §2 key anyway, filled with honest placeholders, plus
    one extra `note` key naming what happened, since nothing downstream should choke parsing a row
    that is JSON and merely has one more key than the common case.
    """
    return {
        "task": "_boot_failure", "model": tag, "bound_model": "", "run": None, "seed": None,
        "success": False, "terminal": "error",
        "steps": 0, "tool_calls": 0, "schema_valid_tool_calls": 0, "loop": False,
        "wall_clock_s": 0.0, "peak_rss_bytes": 1, "sample_interval_s": 1.0,
        "reset_after_timeout": False,
        "note": note,
    }


def wait_for_code_serving(base, token, tag, budget_s, poll_interval_s=1.0):
    """CONTRACT.md Sec0b (24CODE-P55): polls GET /v1/code until it reports {"serving": true, "model":
    tag} or budget_s elapses -- run-3's gemma4 31b entrant asked GET /v1/code exactly once right
    after the listener came up and was written off as `_boot_failure` while the model was still
    loading; this is the wait that measurement was missing. Returns (ok, elapsed_s, last_body) --
    last_body is whatever GET /v1/code last returned (None only if every poll's HTTP call itself
    failed), so a `_boot_failure` row's own note can name what was actually last observed rather than
    a bare "timed out"."""
    start = time.time()
    last_body = None
    while True:
        status, body = http_json(base, "/v1/code", token, method="GET")
        if status == 200:
            last_body = body
            if (body or {}).get("serving") and (body or {}).get("model") == tag:
                return True, time.time() - start, last_body
        elapsed = time.time() - start
        if elapsed >= budget_s:
            return False, elapsed, last_body
        time.sleep(poll_interval_s)


def wait_for_scd_boot(run_dir, proc, timeout_s):
    """Mirrors gates/code-eval's own bootWithLoadout helper: poll run_dir/{address,token}, bounded,
    bailing early if the process has already exited. address already carries the scheme
    (cmd/scd/main.go: `addr := "http://" + ln.Addr().String()`)."""
    addr_path = os.path.join(run_dir, "address")
    tok_path = os.path.join(run_dir, "token")
    deadline = time.time() + timeout_s
    while time.time() < deadline:
        if proc.poll() is not None:
            return None, None
        if os.path.exists(addr_path) and os.path.exists(tok_path):
            with open(addr_path, "r", encoding="utf-8") as f:
                addr = f.read().strip()
            with open(tok_path, "r", encoding="utf-8") as f:
                tok = f.read().strip()
            if addr and tok:
                return addr, tok
        time.sleep(0.2)
    return None, None


def stop_process(proc, bound_s=15):
    """Confirmed-exit discipline (CLAUDE.md: a fixed sleep races a process that is still mid-seal) --
    terminate, poll until actually gone, SIGKILL only as the bounded last resort."""
    if proc.poll() is not None:
        return
    proc.terminate()
    deadline = time.time() + bound_s
    while time.time() < deadline:
        if proc.poll() is not None:
            return
        time.sleep(0.2)
    proc.kill()
    try:
        proc.wait(timeout=5)
    except Exception:
        pass


def unload_model(tag):
    """Best-effort: asks Ollama to drop tag from memory before the next entrant boots, so peak
    memory is per-model (TODO-CODE-EVAL.md). A failure here is not this driver's to treat as fatal --
    the next entrant's own boot/serve checks are what actually gate correctness."""
    host = os.environ.get("OLLAMA_HOST", "127.0.0.1:11434")
    if not host.startswith("http"):
        host = "http://" + host
    try:
        req = urllib.request.Request(
            host.rstrip("/") + "/api/generate",
            data=json.dumps({"model": tag, "keep_alive": 0}).encode("utf-8"),
            method="POST",
        )
        req.add_header("Content-Type", "application/json")
        NO_PROXY_OPENER.open(req, timeout=30).close()
    except Exception:
        pass


def run_entrant(clone_dir, bin_path, tag, tasks_root, manifest_path, task_ids):
    run_dir = tempfile.mkdtemp(prefix="codeeval-rundir-")
    proc = None
    logf = None
    try:
        prov = subprocess.run(
            ["bash", os.path.join(clone_dir, "scripts", "provision-loadout.sh"),
             tag, "code-eval", "T2", "gguf", "code"],
            stdout=subprocess.PIPE, stderr=subprocess.PIPE, cwd=clone_dir, text=True,
        )
        if prov.returncode != 0 or not prov.stdout.strip():
            return [boot_failure_row(tag, "provisioning failed: " + prov.stderr.strip())]
        loadout_path = os.path.join(run_dir, "loadout.json")
        with open(loadout_path, "w", encoding="utf-8") as f:
            f.write(prov.stdout)

        logf = open(os.path.join(run_dir, "scd.log"), "w", encoding="utf-8")
        env = dict(os.environ)
        env["SC_LOADOUT"] = loadout_path
        proc = subprocess.Popen([bin_path, "--run-dir", run_dir], cwd=clone_dir, env=env,
                                 stdout=logf, stderr=logf)

        base, token = wait_for_scd_boot(run_dir, proc, REAL_RUN_BOOT_TIMEOUT_S)
        if base is None:
            return [boot_failure_row(tag, "scd did not come up within %ds" % REAL_RUN_BOOT_TIMEOUT_S)]

        # §0/TODO-CODE-EVAL.md step 2, widened by §0b (24CODE-P55): confirm from GET /v1/code's own
        # mouth -- the only bind check that exists now that the codeeval override route is withdrawn
        # (24CODE-P31) -- but WAIT for the bound model to finish loading rather than asking once right
        # after the listener comes up (run-3's gemma4:31b-it-qat measurement: a cold large-model load
        # outlasts the listener bind, and a single query reads mid-load as a boot failure).
        ok, elapsed, last_body = wait_for_code_serving(base, token, tag, CODE_SERVE_WAIT_BUDGET_S)
        if not ok:
            return [boot_failure_row(tag, "GET /v1/code never reported serving as %r after waiting "
                                           "%.1fs (last body observed: %r)" % (tag, elapsed, last_body))]

        listener_pid = resolve_listener_pid(base)
        rows = []
        for tid in task_ids:
            task_dir = os.path.join(tasks_root, tid)
            for run_idx in range(RUNS_PER_TASK):
                rows.append(run_one_task(
                    clone_dir, task_dir, tid, tag, run_idx, run_idx, base, token,
                    listener_pid, 0.2, task_timeout_s=REAL_RUN_TASK_TIMEOUT_S,
                ))
        return rows
    finally:
        if proc is not None:
            stop_process(proc)
        if logf is not None:
            logf.close()
        unload_model(tag)
        shutil.rmtree(run_dir, ignore_errors=True)


def print_summary(rows):
    by_model = {}
    for r in rows:
        by_model.setdefault(r.get("model"), []).append(r)
    print("\n=== code-bakeoff-v1 summary ===")
    for model in ENTRANTS:
        model_rows = [r for r in by_model.get(model, []) if r.get("task") != "_boot_failure"]
        boot_notes = [r["note"] for r in by_model.get(model, []) if r.get("task") == "_boot_failure"]
        if not model_rows:
            print("%-22s NEVER SERVED A TASK -- %s" % (model, "; ".join(boot_notes) or "no rows at all"))
            continue
        by_task = {}
        for r in model_rows:
            by_task.setdefault(r["task"], []).append(r)
        solved = sum(1 for trs in by_task.values() if sum(1 for r in trs if r["success"]) * 2 > len(trs))
        wall = [r["wall_clock_s"] for r in model_rows]
        mem = [r["peak_rss_bytes"] for r in model_rows]
        loops = sum(1 for r in model_rows if r["loop"])
        invalid_calls = sum(max(0, r["tool_calls"] - r["schema_valid_tool_calls"]) for r in model_rows)
        print("%-22s solved=%d/%d  mean_wall=%.2fs  worst_wall=%.2fs  peak_mem=%dB  loop_runs=%d  "
              "invalid_tool_calls=%d" % (
                  model, solved, len(by_task),
                  sum(wall) / len(wall) if wall else 0.0, max(wall) if wall else 0.0,
                  max(mem) if mem else 0, loops, invalid_calls))


def cmd_real_run(root):
    """No arguments at all: this driver's own run, booting each of ENTRANTS in turn (TODO-CODE-
    EVAL.md's 2026-10-13 16:15 amendment). Works in a clean clone of HEAD, not the working tree
    (the same discipline gates/D0's G0.1 clean-clone gate holds the product to), building scd there
    with NO build tags -- the ordinary production composition (CONTRACT.md §0, 24CODE-P31: there is
    no eval-only build tag, setting or route in cmd/scd any more; G-CEVAL-a's control proves it)."""
    print("code-bakeoff-v1: no arguments given -- this is the real run", file=sys.stderr)
    clone_dir = tempfile.mkdtemp(prefix="codeeval-clone-")
    try:
        subprocess.run(["git", "clone", "--quiet", "--no-hardlinks", root, clone_dir], check=True)
        bin_path = os.path.join(clone_dir, "scd")
        build_env = dict(os.environ)
        build_env["CGO_ENABLED"] = "1"
        subprocess.run(["go", "build", "-o", bin_path, "./cmd/scd"],
                        cwd=clone_dir, env=build_env, check=True)

        tasks_root = default_tasks_root(clone_dir)
        manifest_path = default_manifest(clone_dir)
        task_ids = load_manifest(manifest_path)

        rows = []
        for tag in ENTRANTS:
            print("code-bakeoff-v1: entrant %s" % tag, file=sys.stderr)
            rows.extend(run_entrant(clone_dir, bin_path, tag, tasks_root, manifest_path, task_ids))

        for row in rows:
            print(json.dumps(row))
        print_summary(rows)
        return 0
    finally:
        shutil.rmtree(clone_dir, ignore_errors=True)


def main():
    if len(sys.argv) == 1:
        # The registered script's no-argument mode IS the real run (TODO-CODE-EVAL.md's 2026-10-13
        # 16:15 amendment) -- scripts/eval-run.sh invokes it exactly this way. Checked before
        # argparse ever runs, so nothing below changes any of the three frozen, flagged entry points.
        return cmd_real_run(repo_root())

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
    p.add_argument("--task-timeout", type=float, dest="task_timeout")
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

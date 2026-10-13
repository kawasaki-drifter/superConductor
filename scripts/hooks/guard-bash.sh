#!/bin/sh
# guard-bash.sh — the Bash rails (docs/00 §6, 2026-09-19 "MECHANICAL RAILS"). One parser, three rails,
# all keyed on what a command DOES, not on the spelling of its first word (docs/04 #10):
#
#   pre   (PreToolUse, matcher Bash)
#     1. the six denied verbs — codesign, notarytool, launchctl, pkill, ollama pull|push|rm, git push —
#        are refused in COMMAND position: after `;` `&&` `||` `|` a newline `(`, behind `env` / `sudo` /
#        `xcrun` / `VAR=x`, inside `sh -c '…'` / `bash -c "…"` / `eval` / `$(…)`, by absolute path, and
#        past git's own global options (`git -C . push`). A command that only MENTIONS a verb
#        (`grep pkill`, `git log --grep='git push'`, `echo … > NOTES.md`) is not a command of it.
#     2. `ollama run <model>` of a model `ollama list` does not show pulls it — the side door around
#        "ollama pull denied outright" — so it is refused unless the model is resident.
#     3. every command that ADVANCES HEAD (commit, cherry-pick, revert, merge, rebase, am, pull) runs
#        `scripts/lineage.sh --check` and `just tripwire` first; a red blocks it. A `git commit` is also
#        refused if the change it would land (staged, plus modified-tracked under `-a`/pathspec) contains a
#        path the current role may not write — the commit-time half of the path rail.
#     Then it records which files differ from HEAD, for `post`.
#   post  (PostToolUse, matcher Bash)
#     A Bash command writes files as well as the Write tool does. Any tracked file the role may not write
#     (per guard-paths.sh — the only place that table lives) that this command changed is restored from
#     HEAD, and the session is told. Only files that were CLEAN when the command started are touched, so
#     an uncommitted edit that pre-dates the command (or another process's) is never clobbered.
#     A NEW untracked file in a protected zone is not deleted (a process that is not this session may be
#     writing there); it cannot reach history because the commit-time check above refuses to land it.
#
# Obfuscation is the stated boundary (gates/conductor-rails/CONTRACT.md §6): `python3 -c "…subprocess…"`,
# base64, an HTTP call to the ollama daemon. These are rails for the ordinary accidents of an LLM lane.
#
# A PreToolUse hook that cannot decide BLOCKS (exit 2): a crashed hook exits 1, which Claude Code treats as
# a non-blocking error — a rail that crashes is a rail that is gone. CONDUCTOR_OVERRIDE=1 is the operator's
# interactive bypass; conduct.sh strips it from every session it spawns (G-RAIL-e).
set -u
[ "${CONDUCTOR_OVERRIDE:-0}" = "1" ] && exit 0

self_dir=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
root=$(CDPATH= cd -- "${self_dir}/../.." && pwd)
mode="${1:-pre}"

# The program is read with a `while read` loop, not `$(cat <<…)`: /bin/sh on macOS is bash 3.2, which scans a
# heredoc inside a command substitution for backticks and quotes and dies on the ones in the Python below.
PROG=
while IFS= read -r line; do
    PROG="${PROG}${line}
"
done <<'PY'
import hashlib, json, os, re, shutil, subprocess, sys

mode, root, hooks = sys.argv[1], sys.argv[2], sys.argv[3]
conductor = os.environ.get("CONDUCTOR", "0") == "1"
role = os.environ.get("CONDUCTOR_ROLE", "unknown")


def block(msg):
    sys.stderr.write(msg.rstrip("\n") + "\n")
    sys.exit(2)


# ---- a small shell lexer: enough to find the commands in a command line ------------------------------

ASSIGN = re.compile(r"^[A-Za-z_][A-Za-z0-9_]*=")


def match_paren(s, i):
    """s[i] follows a `$(`; index just past its matching `)`."""
    depth, n = 1, len(s)
    while i < n:
        c = s[i]
        if c == "\\":
            i += 2
            continue
        if c in "'\"":
            j = s.find(c, i + 1)
            i = n if j < 0 else j + 1
            continue
        if c == "(":
            depth += 1
        elif c == ")":
            depth -= 1
            if depth == 0:
                return i + 1
        i += 1
    return n


def lex(s):
    """(commands, subs): commands is a list of argv lists (separators: ; & | ( ) newline); subs is the text
    of every $(…) and `…` (each is a command line of its own). Redirect targets and heredoc bodies are not
    arguments. Quoting is honoured, so a verb inside quotes is a word, not a command."""
    cmds, subs = [], []
    cur = []
    word = None
    redirect = False
    heredoc = None  # None | strip_tabs flag: the next word is a heredoc delimiter
    pending = []
    i, n = 0, len(s)

    def end_word():
        nonlocal word, redirect, heredoc
        if word is None:
            return
        if heredoc is not None:
            pending.append((word, heredoc))
            heredoc = None
        elif redirect:
            redirect = False
        else:
            cur.append(word)
        word = None

    def end_cmd():
        nonlocal cur, redirect, heredoc
        end_word()
        redirect = False
        heredoc = None
        if cur:
            cmds.append(cur)
        cur = []

    while i < n:
        c = s[i]
        if c == "\\":
            if i + 1 < n and s[i + 1] == "\n":
                i += 2
                continue
            word = (word or "") + (s[i + 1] if i + 1 < n else "")
            i += 2
        elif c == "'":
            j = s.find("'", i + 1)
            j = n if j < 0 else j
            word = (word or "") + s[i + 1:j]
            i = j + 1
        elif c == '"':
            i += 1
            word = word or ""
            while i < n and s[i] != '"':
                if s[i] == "\\" and i + 1 < n:
                    if s[i + 1] in '$`"\\':
                        word += s[i + 1]
                    elif s[i + 1] != "\n":
                        word += s[i:i + 2]
                    i += 2
                elif s[i] == "$" and s[i + 1:i + 2] == "(":
                    j = match_paren(s, i + 2)
                    subs.append(s[i + 2:j - 1])
                    word += "$SUB"
                    i = j
                elif s[i] == "`":
                    j = s.find("`", i + 1)
                    j = n if j < 0 else j
                    subs.append(s[i + 1:j])
                    word += "$SUB"
                    i = j + 1
                else:
                    word += s[i]
                    i += 1
            i += 1
        elif c == "$" and s[i + 1:i + 2] == "(":
            j = match_paren(s, i + 2)
            subs.append(s[i + 2:j - 1])
            word = (word or "") + "$SUB"
            i = j
        elif c == "`":
            j = s.find("`", i + 1)
            j = n if j < 0 else j
            subs.append(s[i + 1:j])
            word = (word or "") + "$SUB"
            i = j + 1
        elif c == "#" and word is None:
            while i < n and s[i] != "\n":
                i += 1
        elif c in " \t\r":
            end_word()
            i += 1
        elif c == "\n":
            end_cmd()
            i += 1
            for delim, strip in pending:
                while i < n:
                    j = s.find("\n", i)
                    j = n if j < 0 else j
                    line = s[i:j]
                    i = j + 1
                    if (line.lstrip("\t") if strip else line) == delim:
                        break
            pending = []
        elif c in "<>":
            if word is not None and word.isdigit():
                word = None  # the fd of `2>`
            end_word()
            j = i
            while j < n and s[j] in "<>&|-" and not (s[j] == "-" and s[j - 1] != "<"):
                j += 1
            op = s[i:j]
            if s[j:j + 1] == "(":
                pass  # process substitution: the inside is a command line of its own
            elif op in ("<<", "<<-"):
                heredoc = op == "<<-"
            else:
                redirect = True
            i = j
        elif c in ";&|()":
            end_cmd()
            i += 1
        else:
            word = (word or "") + c
            i += 1
    end_cmd()
    return cmds, subs


RESERVED = {"if", "then", "else", "elif", "fi", "do", "done", "while", "until", "for", "case", "esac", "in",
            "!", "{", "}", "function", "select"}
WRAPPERS = {"command", "builtin", "exec", "nohup", "time", "sudo", "doas", "nice", "xcrun", "arch",
            "caffeinate", "setsid", "stdbuf", "xargs", "env", "unbuffer"}
# options of a wrapper that take a value (so the value is not mistaken for the wrapped command)
VALOPT = {"env": {"-u", "-C", "-S"}, "sudo": {"-u", "-g", "-h", "-p", "-C", "-D", "-R", "-T", "-U"},
          "nice": {"-n"}, "xcrun": {"-sdk", "--sdk", "-toolchain", "--toolchain", "-log"},
          "xargs": {"-n", "-I", "-P", "-L", "-s", "-d", "-E", "-a"}, "arch": {"-arch"}}
SHELLS = {"sh", "bash", "zsh", "dash", "ksh"}


def simple(argv):
    """(verb, args) of a simple command: leading assignments, reserved words and wrappers stripped, the verb
    reduced to its basename (`/usr/bin/pkill` is `pkill`)."""
    a = list(argv)
    while a:
        w = a[0]
        if w in RESERVED or ASSIGN.match(w):
            a.pop(0)
            continue
        b = os.path.basename(w)
        if b in WRAPPERS:
            a.pop(0)
            if b == "command" and any(x in ("-v", "-V") for x in a[:2]):
                return None  # `command -v pkill` looks a name up; it runs nothing
            while a and (a[0].startswith("-") or ASSIGN.match(a[0])):
                opt = a.pop(0)
                if a and opt in VALOPT.get(b, ()):
                    a.pop(0)
            continue
        break
    if not a:
        return None
    return os.path.basename(a[0]), a[1:]


def _process_argv(argv, depth, out):
    """(verb, args) of one already-tokenized argv, appended to `out`; recurses into sh -c / eval AND
    (24CONF-P31, CONTRACT.md §5e) into any exec-shaped flag's own embedded command, exactly the same
    property in two different clothes: a program's argument list can name another command to run."""
    if depth > 6:
        return
    inv = simple(argv)
    if inv is None:
        return
    verb, args = inv
    out.append(inv)
    if verb in SHELLS:
        for k, a in enumerate(args):
            if not a.startswith("-"):
                break  # a script path: `sh scripts/lineage.sh` runs a file, not a string
            if not a.startswith("--") and "c" in a[1:]:
                if k + 1 < len(args):
                    out += invocations(args[k + 1], depth + 1)
                break
    elif verb == "eval":
        out += invocations(" ".join(args), depth + 1)
    # 24CONF-P31 / G-RAIL-i: `simple()` treats any verb outside the fixed WRAPPERS set as one opaque leaf
    # command — `find . -exec git push … {} \;` never surfaced `git push` to `denied()` at all, hiding all
    # six denied verbs (and any HEAD-mover) behind ANY unrecognized program whose own CLI embeds a command
    # line, not just `find`. The property, not the verb: a token in THIS command's own argument list that
    # starts with `-` and whose name past the leading dash(es) IS or CONTAINS "exec" (case-insensitively)
    # introduces a nested command — every token after it up to (not including) a bare `;`/`+` terminator or
    # the end of the argument list — fed through this same recursive machinery. A word that merely mentions
    # "exec" or a denied verb's spelling as ordinary DATA (a `-name pkill` pattern, a non-flag word, an
    # already-nested command's own argument) is untouched — it is never itself in flag position, so it never
    # opens a nested-command window (CONTRACT.md §5e; keeps `TestGRail_d_MentionIsFree`'s `grep pkill` free).
    for k, a in enumerate(args):
        if a.startswith("-") and "exec" in a.lstrip("-").lower():
            nested = []
            for t in args[k + 1:]:
                if t in (";", "+"):
                    break
                nested.append(t)
            if nested:
                _process_argv(nested, depth + 1, out)


def invocations(s, depth=0):
    """Every (verb, args) a command line would run, looking through sh -c / eval / $(…) / `…` / an
    exec-shaped flag's own embedded command (find -exec/-execdir and structurally alike)."""
    out = []
    if depth > 6:
        return out
    cmds, subs = lex(s)
    for argv in cmds:
        _process_argv(argv, depth, out)
    for sub in subs:
        out += invocations(sub, depth + 1)
    return out


GIT_VALOPT = {"-C", "-c", "--git-dir", "--work-tree", "--namespace", "--config-env", "--super-prefix"}


def git_sub(args):
    """(subcommand, rest, relocated) past git's own global options. relocated is True iff an option that
    changes where git resolves its working tree/pathspecs from (-C, --git-dir, --work-tree) was present —
    the caller needs this because every git(*a) call below hardcodes `-C root`, so a pathspec resolved
    under a relocated invocation cannot be trusted against a fixed root (24CONF-P26)."""
    i, relocated = 0, False
    while i < len(args):
        a = args[i]
        if a in GIT_VALOPT:
            if a in ("-C", "--git-dir", "--work-tree"):
                relocated = True
            i += 2
        elif a.startswith("-"):
            i += 1
        else:
            return a, args[i + 1:], relocated
    return None, [], relocated


# what makes HEAD move
HEAD_MOVERS = {"commit", "cherry-pick", "revert", "merge", "rebase", "am", "pull"}
NON_MOVING = {"--abort", "--quit", "--dry-run"}
COMMIT_VALFLAGS = {"-m", "-F", "-C", "-c", "-t", "--message", "--file", "--author", "--date", "--template",
                   "--reuse-message", "--reedit-message", "--fixup", "--squash", "--cleanup"}


def denied(verb, args):
    if verb in ("codesign", "notarytool", "launchctl", "pkill"):
        return verb
    if verb == "ollama" and args and args[0] in ("pull", "push", "rm"):
        return "ollama " + args[0]
    if verb == "git" and git_sub(args)[0] == "push":
        return "git push"
    return None


def git(*a):
    return subprocess.run(["git", "--no-optional-locks", "--literal-pathspecs", "-C", root] + list(a),
                          capture_output=True)


def names(*a):
    r = git(*a)
    return set(x.decode("utf-8", "surrogateescape") for x in r.stdout.split(b"\0") if x) if r.returncode == 0 else set()


def forbidden(paths):
    """[(reason, path)] the current role may not write, per guard-paths.sh (the one rule table)."""
    if not paths:
        return []
    r = subprocess.run(["sh", os.path.join(hooks, "guard-paths.sh"), "classify"], input=b"\0".join(
        p.encode("utf-8", "surrogateescape") for p in sorted(paths)), capture_output=True)
    if r.returncode != 0:
        raise RuntimeError("guard-paths.sh classify failed: " + r.stderr.decode("utf-8", "replace"))
    out = []
    for rec in r.stdout.split(b"\0"):
        if rec:
            why, _, p = rec.decode("utf-8", "surrogateescape").partition("\t")
            out.append((why, p))
    return out


def session_key(payload):
    raw = payload.get("tool_use_id") or payload.get("session_id") or "session"
    return re.sub(r"[^A-Za-z0-9_-]", "_", str(raw))[:80]


def pre_path(payload):
    r = git("rev-parse", "--git-path", "rails-pre-" + session_key(payload))
    p = r.stdout.decode().strip()
    return p if os.path.isabs(p) else os.path.join(root, p)


def snap_dir(payload):
    """Where `pre` stows the CONTENT of paths that are already dirty-and-forbidden-for-this-role when a
    command starts (24CONF-P44/G-RAIL-j). Keyed by sha256 of the repo-relative path, since the path itself
    may contain `/`."""
    return pre_path(payload) + "-snap"


def snapshot_protected_dirty(payload, before):
    """Save the CONTENT of every path in `before` (already dirty at pre time) that the current role may
    not write, so `post` can tell a revert-to-HEAD (or any other loss of those exact bytes) from an
    honestly untouched file — `post`'s set-membership check (`new = dirty() - before`) cannot see this: a
    revert makes the path MORE like HEAD, so it never enters `new` regardless of what was lost."""
    bad = forbidden(before)
    if not bad:
        return
    d = snap_dir(payload)
    os.makedirs(d, exist_ok=True)
    for _, p in bad:
        try:
            with open(os.path.join(root, p), "rb") as f:
                data = f.read()
        except OSError:
            continue
        with open(os.path.join(d, hashlib.sha256(p.encode("utf-8", "surrogateescape")).hexdigest()), "wb") as f:
            f.write(data)


def dirty():
    """Every tracked path that differs from HEAD (worktree or index) — deletions and renames included."""
    return names("diff", "HEAD", "--name-only", "--no-renames", "-z")


def check_commit_landing(rest, relocated):
    """relocated (24CONF-P26): the commit's effective cwd may not be `root` — via its own `-C`/`--git-dir`/
    `--work-tree`, or a `cd` earlier in the same command line. This pass cannot resolve pathspecs against
    an arbitrary effective cwd (every git(*a) call is hardcoded to `-C root`), so it falls back to the
    same fail-safe posture as `-a`/`--all`: the whole dirty-tracked set, not just the named pathspecs."""
    landing = names("diff", "--cached", "--name-only", "--no-renames", "-z")
    include_all_modified, pathspecs, i = relocated, [], 0
    while i < len(rest):
        t = rest[i]
        if t == "--":
            pass
        elif t in ("--all", "--include", "--only", "--interactive", "--patch"):
            include_all_modified = True
        elif t in COMMIT_VALFLAGS:
            i += 1
        elif t.startswith("-") and not t.startswith("--"):
            if any(c in t[1:] for c in "aiop"):
                include_all_modified = True
        elif not t.startswith("-"):
            pathspecs.append(t)  # a pathspec
        i += 1
    # `-a`/`--all`/etc land every modified-tracked file, so the check must too. A bare pathspec (with or
    # without a leading `--`) only auto-stages and lands the NAMED paths (`git help commit`, "If any
    # <pathspec>... arguments are given... the commit ignores staged contents... [and is] limited to the
    # named paths"), so unioning in the WHOLE tree's dirty set there is a false positive over unrelated
    # files merely dirty from another lane's unrelated work (24CONF-P24).
    if include_all_modified:
        landing |= names("diff", "--name-only", "--no-renames", "-z")
    elif pathspecs:
        landing |= names("diff", "--name-only", "--no-renames", "-z", "--", *pathspecs)
    bad = forbidden(landing)
    if bad:
        listing = "\n".join("  %s  (%s)" % (p, why) for why, p in bad)
        block("BLOCKED by guard-bash: this commit would land a change role %s may not make:\n%s\n"
              "Unstage it (`git reset -q HEAD -- <path>`) and add your own paths explicitly rather than `-A` / `-a`. "
              "Frozen evidence and the constitution docs are never a lane's to commit; a change to gates/ from "
              "builder/prover is a finding for the reviewer, not a commit." % (role, listing))


def run_checks():
    r = subprocess.run(["sh", "scripts/lineage.sh", "--check"], cwd=root, capture_output=True, text=True)
    if r.returncode != 0:
        block("BLOCKED by guard-bash: the model-lineage census is red — fix before this command advances HEAD.\n"
              + r.stdout + r.stderr)
    r = subprocess.run(["just", "tripwire"], cwd=root, capture_output=True, text=True)
    if r.returncode != 0:
        tail = "\n".join((r.stdout + r.stderr).splitlines()[-15:])
        block("BLOCKED by guard-bash: the tripwire suite is red — fix before this command advances HEAD. Tail:\n" + tail)


def resident_models():
    r = subprocess.run(["ollama", "list"], capture_output=True, text=True)
    if r.returncode != 0:
        return None
    lines = r.stdout.splitlines()[1:]
    have = set(l.split()[0] for l in lines if l.split())
    return have | set(m[:-7] for m in have if m.endswith(":latest"))


def check_ollama_run(args):
    i = 1
    model = None
    while i < len(args):
        a = args[i]
        if a in ("--format", "--keepalive"):
            i += 2
        elif a.startswith("-"):
            i += 1
        else:
            model = a
            break
    if model is None:
        return
    have = resident_models()
    if have is None:
        block("BLOCKED by guard-bash: `ollama run %s` — cannot list resident models (`ollama list` failed), and a run of a "
              "model that is not resident PULLS it. `ollama pull` is denied outright (docs/00 §6); so is its side door." % model)
    if model not in have:
        block("BLOCKED by guard-bash: `ollama run %s` — %s is not resident (`ollama list`), and running it would pull it. "
              "`ollama pull` is denied outright (docs/00 §6) and CLAUDE.md forbids putting weights on this box without "
              "the lineage census; this is the same act. Need it? File a D-item." % (model, model))


def pre(payload):
    command = (payload.get("tool_input") or {}).get("command") or ""
    invs = invocations(command)
    movers = []
    # Fail-safe-by-default (24CONF-P29): `git` itself is the only verb this hook affirmatively knows
    # cannot relocate the invoking shell's own cwd. Any other verb earlier in program order — `cd`,
    # `pushd`, `popd`, `.`/`source`, a pre-defined shell function, or anything else not yet imagined —
    # relocates every git invocation after it (24CONF-P26/24CONF-P29). Enumerating the verbs that DO
    # relocate is the whack-a-mole this replaces; only a verb this hook can prove safe earns the pass.
    cd_seen = False
    for verb, args in invs:
        why = denied(verb, args)
        if why:
            block("BLOCKED by guard-bash: `%s` is denied outright under the delegation (docs/00 §6). Needing it is a D-item "
                  "(CONDUCTOR ADDENDUM §1), not a workaround." % why)
        if verb == "ollama" and args and args[0] == "run":
            check_ollama_run(args)
        if verb == "git":
            sub, rest, relocated = git_sub(args)
            if sub in HEAD_MOVERS and not (set(rest) & NON_MOVING):
                movers.append((sub, rest, relocated or cd_seen))
        else:
            cd_seen = True
    for sub, rest, relocated in movers:
        if sub == "commit":
            check_commit_landing(rest, relocated)
    if movers:
        run_checks()
    # remember what already differs from HEAD, so `post` can tell this command's changes from older ones
    before = dirty()
    with open(pre_path(payload), "wb") as f:
        f.write(b"\0".join(p.encode("utf-8", "surrogateescape") for p in sorted(before)))
    snapshot_protected_dirty(payload, before)


def post(payload):
    p = pre_path(payload)
    sd = snap_dir(payload)
    if not os.path.exists(p):
        shutil.rmtree(sd, ignore_errors=True)
        return
    with open(p, "rb") as f:
        before = set(x.decode("utf-8", "surrogateescape") for x in f.read().split(b"\0") if x)
    os.remove(p)
    new = dirty() - before
    bad = forbidden(new)
    # G-RAIL-j (24CONF-P44): a path already dirty-and-forbidden-for-this-role at pre time never enters
    # `new` by being reverted to HEAD (that makes it LESS different from HEAD, not more) — the set-
    # membership check above cannot see this loss no matter who caused it. Catch it by content instead of
    # set membership: did the path's bytes, at pre time, survive this command unchanged?
    reverted = []
    if os.path.isdir(sd):
        for why, bp in forbidden(before):
            snap_file = os.path.join(sd, hashlib.sha256(bp.encode("utf-8", "surrogateescape")).hexdigest())
            if not os.path.exists(snap_file):
                continue
            with open(snap_file, "rb") as f:
                snapshot = f.read()
            try:
                with open(os.path.join(root, bp), "rb") as f:
                    current = f.read()
            except OSError:
                current = None
            if current != snapshot:
                reverted.append((why, bp, snapshot))
        shutil.rmtree(sd, ignore_errors=True)
    if not bad and not reverted:
        return
    paths = [x for _, x in bad]
    if paths:
        git("reset", "-q", "HEAD", "--", *paths)
        in_head = [x for x in paths if git("cat-file", "-e", "HEAD:" + x).returncode == 0]
        if in_head:
            git("restore", "--source=HEAD", "--worktree", "--", *in_head)
    for _, bp, snapshot in reverted:
        with open(os.path.join(root, bp), "wb") as f:
            f.write(snapshot)
    listing = "\n".join("  %s  (%s)" % (x, why) for why, x in bad)
    listing2 = "\n".join("  %s  (%s, lost its uncommitted content — restored)" % (bp, why) for why, bp, _ in reverted)
    full_listing = "\n".join(x for x in (listing, listing2) if x)
    block("guard-bash: that command changed files role %s may not write; they have been restored:\n%s\n"
          "A Bash write is held to the same rule as the Write tool (docs/00 §6). If you believe the rule is wrong, "
          "say so in your report; do not route around it." % (role, full_listing))


try:
    payload = json.load(sys.stdin)
    if mode == "post":
        post(payload)
    else:
        pre(payload)
except SystemExit:
    raise
except BaseException as e:
    if mode == "post":
        sys.stderr.write("guard-bash post: internal error, nothing restored: %r\n" % (e,))
        sys.exit(1)
    block("BLOCKED by guard-bash: the hook itself failed (%r). A rail that cannot look must not wave the command "
          "through; the operator can set CONDUCTOR_OVERRIDE=1 for interactive surgery." % (e,))
PY

python3 -c "${PROG}" "${mode}" "${root}" "${self_dir}"

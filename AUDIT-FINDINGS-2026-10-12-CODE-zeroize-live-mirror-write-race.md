# AUDIT-FINDINGS-2026-10-12-CODE-zeroize-live-mirror-write-race — prover pass, `surface/code` tree

**Role:** prover (out-of-loop falsifier). **Scope:** `Q-L3.9`/`gates/code`, the only units this tree's
queue admits (`ops/conductor/ADDENDUM.md` §0). **Pass:** sixth prover pass on this tree (`PROVER PASS 1`
`11033066b`, `PASS 3` `d178bfc77`, `PASS 4` `3bb472833`, `PASS 5` `396df0855` precede this one). Everything
accepted since `PASS 5` was read before falsifying it; HEAD at the time of this pass: `52e44b1dd` (b24,
`G-CODEt/v/w/x/y` builder-greened, reviewer's mutant pass for them `BLOCKED`/uncommitted in `REVIEW-CODE-
r27.md` — not yet accepted, read anyway because it is the newest claim on this surface).

## What was falsified this pass

D-6 (`cmd/scd/code.go`'s `actMu`) now wraps `apply`, `revert`, `openWorkspace` and `closeSession` for their
**entire** bodies, closing the session-identity races `24CODE-P4`/`24CODE-P12`/`24CODE-P14` measured. Read
against that fix directly (not trusted): confirmed `Mirror.Close()` (the only thing that invalidates a
mirror read) is reachable **only** via `Sessions.Close`, called **only** from `openWorkspace`/
`closeSession`, both of which now hold `actMu` for their whole body exactly like `apply`/`revert` — so the
specific race `24CODE-P9`'s "race half" named (a concurrent session supersession invalidating a mirror
read mid-`apply`/`revert`) is closed as a side effect, consistent with `gates/L3.9/CONTRACT.md §Holes`
item 6's own anticipation. That is a real, measured improvement, not claimed here as a finding.

Per this role's "where two functions are each correct, probe them together" heuristic, the next seam
checked was `actMu` against **every other actor that can touch `codeRoot()`**, not just the four `actMu`
already covers. `cmd/scd/main.go:1009` (`b20`, `7e0130386`, `24CODE-P3` item 3) added
`knowledge.CodeMirrorHalf(codeRoot(*runDir))` to the live `/v1/operator/zeroize` shred composition, and
`gates/code/CONTRACT.md` G-CODEr/G-CODEs (lines 184–192) gate that the mirror root is swept at boot and
reached by zeroize — **but line 187 says outright: "Both gates are deliberately DETERMINISTIC, no race
needed" — content is planted, THEN zeroize fires, sequentially.** Neither gate, nor any entry in `§Decisions
/ Holes` (H-code-a through H-code-l), nor `24CODE-P17`, names the concurrent case: an agent task's
`editHandler` tool calls `Mirror.WriteFile` directly (no `actMu`, the exact gap `24CODE-P17`'s own text
names as "the last window of the `24CODE-P4` family... open in `streamTask`"), and `/v1/operator/zeroize`'s
`cryptoshred.Shred(knowledge.CodeMirrorHalf(...))` call takes **no lock at all** — neither `actMu` nor
`Mirror.mu` — before walking and destroying `codeRoot()`.

## Where

- `cmd/scd/main.go:1009` — `shredHalves = append(shredHalves, knowledge.CodeMirrorHalf(codeRoot(*runDir)))`,
  inside `handleOperatorZeroize`'s composition. No call to `codeEngine.actMu`, no reference to any
  in-flight session, anywhere on this path.
- `services/knowledge/staging_shred.go:1231-1238` (`CodeMirrorHalf`) — `Destroy` is `ShredOwnedRoot(dir)`
  (a `filepath`-driven walk-then-overwrite-then-remove over the directory tree), `Gone` is
  `stagingPlaintextGone(dir, applianceOwned)` (a **second**, independent walk, run once, immediately after
  `Destroy` returns — `core/cryptoshred/cryptoshred.go:207-234`). Neither walk takes `services/codeagent.
  Mirror.mu`, because neither function has a `*Mirror` handle to lock — `ShredOwnedRoot` operates on a bare
  path.
- `services/codeagent/mirror.go:81-92` (`Mirror.WriteFile`) — takes only `m.mu` (unrelated to `actMu`, and
  unrelated to anything `cryptoshred.Shred` touches); writes `os.WriteFile(p, data, 0o644)` directly into
  the same tree `ShredOwnedRoot`/`stagingPlaintextGone` are concurrently walking.
- `services/codeagent/tools.go:209` (`editHandler`) — the production call site that invokes
  `Mirror.WriteFile` during a live agent task turn (`streamTask`), with no `actMu` (confirmed again this
  pass, matching `24CODE-P17`'s own text) and therefore nothing at all serializing it against zeroize
  either.

## The effect measured, not argued

`cryptoshred.Shred`'s own extensive doc comment states its entire reason for existing: *"'Destroy returned
nil' is precisely the evidence this package exists to stop accepting"* — it re-observes with an independent
`Gone` specifically so a half cannot claim success on the strength of its own attempt. That defense assumes
the tree is not being written to by something `Gone`'s single walk can race. It can be:

A disposable Go test (`cmd/scd/zzz_prover_zeroize_race_test.go`, written this pass, run via `go test`,
**deleted before filing — `gates/` and all product code are byte-identical to HEAD, confirmed by `git
status`/`git diff HEAD -- cmd/ services/` both clean after cleanup**) built the production shapes directly,
with no synchronization trickery and no attacker model:

1. A real `codeagent.Workspace` + `codeagent.NewMirror` under a `codeRoot()`-shaped temp directory, exactly
   as `openWorkspace` builds one.
2. A goroutine looping `mirror.WriteFile("session_edit.py", []byte(fmt.Sprintf("LIVE-EDIT-%d", n)))` with no
   delay — standing in for an agent task actively editing a file, the ordinary and intended use of
   `editHandler`, not a contrived input.
3. After a 150-microsecond head start (enough for the writer to be genuinely running, not a contrived
   zero-delay same-instant collision), the main goroutine calls
   `cryptoshred.Shred(knowledge.CodeMirrorHalf(codeRootDir))` — **the identical call `main.go:1009`'s
   composition makes**, nothing substituted.
4. The writer is stopped only after `Shred` returns, then the file is read back directly.

**Result over 500 trials: 60/500 (12%) returned `Shred() == nil`** (the exact condition `handleOperator
Zeroize` maps to `200 {"zeroized":true}`, no survivor named) **while `session_edit.py` under the mirror root
still read live, fresh content** (e.g. trial 6: `Shred()==nil` but the file reads `"LIVE-EDIT-24"`). Sample
output:

```
trial 6:  Shred()==nil but .../mirror-3153921358/session_edit.py still reads "LIVE-EDIT-24"
trial 14: Shred()==nil but .../mirror-1892238674/session_edit.py still reads "LIVE-EDIT-21"
trial 18: Shred()==nil but .../mirror-1057606052/session_edit.py still reads "LIVE-EDIT-14"
RESULT: 60/500 trials
```

This is not a narrow or contrived window — 150 microseconds of head start against a tight write loop hits
12% of the time, with no attempt to win the race by timing it precisely. The ordinary shape that reaches it
in production is exactly as mundane as the 24CODE-P12/P14 family: an operator (or an automated shutdown
sequence) fires `/v1/operator/zeroize` while a code task is genuinely still running — no attacker model,
the single most ordinary "I want to shut this down now" action.

## Why the gate and G-CODEs's own mutant-readiness missed it

`G-CODEs` (`gates/code/g_code_zeroize_test.go`) plants content, **then** fires zeroize — by its own CONTRACT
text (line 187), "deliberately DETERMINISTIC, no race needed." It certifies that an **already-written,
quiescent** mirror is destroyed; it says nothing about a mirror still being written to. `stagingPlaintextGone`
(`Gone`) is an independent re-walk of the filesystem — a genuinely good defense against `Destroy` lying about
its own success — but it is a **single point-in-time observation**, and nothing stops a write from landing in
the (non-zero, measured) interval before, during, or immediately after that one walk. `actMu` — D-6's own
fix for the session-identity races — was never extended to cover zeroize, because zeroize is not one of the
four functions D-6 names (`cmd/scd/code.go:74-80`'s own doc comment: "openWorkspace and closeSession hold it
for their whole body too" — zeroize is not in that list and has no reason to be, since it lives in a
different file (`main.go`) and was wired as a bare path-level `cryptoshred.Half`, never handed a `*codeEngine`
or a `*Mirror` to lock in the first place).

## Reachability / blast radius

HIGH, same grade as `24CODE-P12`/`24CODE-P14`/`24CODE-P17`(a): no attacker model, the ordinary "shut the box
down now" action taken while a code task is mid-flight. Unlike `24CODE-P9`'s race half (carried OPEN but
"not newly gateable" per `24CODE-P15`'s own reasoning about this tree's authorization to extend `gates/L3.9`),
this is a **live, operator-facing, confirm-boundary promise being broken**: `docs/00 §3`'s "one zeroize
renders the whole workspace unrecoverable" is false exactly the way `CENSUS-TRACKB-SEAL-S1` found it false
for the compute root and the staging root before this — except this time the fix that closed it for those
two roots (a hardened `Destroy` + an independent `Gone`) is present and still insufficient, because neither
half is told to wait for, or exclude, the one concurrent writer that matters. **Important scope note: this
is NOT fixed by `24CODE-P17`'s own planned fix** (giving `streamTask` the same `actMu` lock `openWorkspace`/
`closeSession` already take) — even a fully `actMu`-protected `streamTask` would still race zeroize, because
zeroize itself never acquires `actMu` or any lock at all. The fix has to reach the zeroize call site, not
just the agent-task call site.

## Cleared this pass (recorded per this role's own discipline)

- The deterministic half of `24CODE-P9` (confirmed fixed, `113f73cad`/`G-L39-C6h`, unrelated to this
  finding) and its race half (confirmed still correctly carried OPEN, now closed in practice for
  `apply`/`revert`'s own reads by D-6 as a side effect — not independently re-measured this pass since
  `24CODE-P15`'s own reasoning already covers why it is not newly gateable within this tree's authorization;
  noted here only because the D-6 read was necessary to scope this finding correctly).
- `apply`/`revert`'s own writes (to the **workspace**, not the mirror) are not implicated in this finding —
  `codeRoot()` only ever receives `Mirror.WriteFile` content (the agent's staged edits), never the operator's
  real workspace files, which live outside `codeRoot()` entirely and are not a zeroize target by design.

## Tripwires (this pass)

`sh scripts/citations.sh --check` → `violations=0` (`cited=414 resolving=409`). `sh scripts/lineage.sh
--check` → `violations=0` (`files=420 json-bindings=9`). `CGO_ENABLED=1 go test -tags gate -count=1 -run
TestG09 ./gates/D0/` → `ok`. `just tripwire` → ran foreground to completion, 91-line complete transcript,
`TRIPWIRE: deterministic subset GREEN — every line above printed its own OBSERVED count`. Same standing
LIVE/unbuilt set (sandbox-denies-network, provenance-never-launders, the zeroize-RUNTIME-trigger LIVE gate
itself, both provision-* LIVE gates, both opaccess LIVE gates) named unreachable-by-prover in this sandboxed
session, not assumed clear — unchanged from every prior pass on this tree.

## Probe classes run this pass

(1) Read `gates/code/CONTRACT.md` end to end (`§Decisions/Holes` H-code-a through -l, the change log, the
G-CODEr/G-CODEs rows) specifically hunting for whether the concurrent case was already named anywhere before
treating it as new — it was not. (2) Direct execution of the real, unmodified, already-accepted production
functions (`codeagent.NewWorkspace`, `codeagent.NewMirror`, `Mirror.WriteFile`, `knowledge.CodeMirrorHalf`,
`cryptoshred.Shred`) wired exactly as `main.go:1009` wires them, in a disposable scratch `_test.go` deleted
before filing — not reasoned about from the diff. (3) 500-trial sweep with a realistic (not adversarially
tuned) timing offset, reporting the hit count and five representative samples rather than the full trial log.
(4) Checked that the already-fixed D-6 `actMu` genuinely closes `24CODE-P9`'s race half for the four
functions it covers, to correctly scope this finding as the NEXT seam rather than a restatement of a carried
one. (5) Re-ran all four integrity tripwires foreground to completion.

**Not run, gap named rather than silently dropped:** did not attempt to reproduce this against the real
`//go:build gate && livegate` `scd` binary + HTTP `/v1/operator/zeroize` round-trip the way `G-CODEs` itself
does (this role's probe used the package-level functions directly, the same methodology `PASS 4`/`PASS 5`
used for the session-identity races) — the in-process measurement already demonstrates the mechanism
unambiguously (two independent, lock-free filesystem walks racing a lock-free writer on the same paths), and
a slower HTTP-level repro would add confidence at the cost of this pass's budget without changing what the
fix needs to be. Did not probe whether the SAME gap exists for `knowledge.ComputeHalf`/`StagingHalf` against
their own live writers (`sandbox`-run jobs) — out of this tree's scope (`Q-L3.9`/`Q-L5.8`/`Q-CODE-EVAL` only,
per the addendum §0) and not this tree's code to fix or gate even if so; named here only as a question for
whoever owns those roots, not filed.

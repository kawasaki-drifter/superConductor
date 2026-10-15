# AUDIT-FINDINGS — 2026-10-12 — CODE — `services/codeagent` Apply/Files bypasses Mirror's generation lock (24CODE-P9)

**Role:** prover, pass 3 on `surface/code` (prior passes: PASS 1 `24CODE-P4`, PASS 2 `24CODE-P5`).
**Scope:** units accepted or built since PASS 1 (`11033066b`) through `HEAD` (`c124b2c05`):
`24CODE-P4`'s own gate/fix (`d583a4a9c`/`a81389614`/`c3bf215f5`/`86efc0ac5`), `24CODE-P3` item 2
(ChangeSet.ID, `611423516`/`518696b13`/`bc5b5d78e`), `24CODE-P3` item 1 (the five missing routes,
`1530efb4e`/`4bd78cebc`), `24CODE-P5` (Revert tamper-after-apply, gated `100a173f3`, built
`a79ee8218`). Also re-checked the four standing tripwires and re-ran the integrity checks (§ below).

## Where

- `services/codeagent/changeset.go:77-123` — `ChangeSet.Files(m *Mirror)`: for every path in `cs.noted`
  (ALL of it, not filtered to any caller-supplied subset), if the op is not `OpDelete`, calls
  `confine(m.root, rel)` then a bare `os.ReadFile(p)` — never through `Mirror.WriteFile`/`Remove`, never
  taking `m.mu`, never checking `m.closed`.
- `services/codeagent/changeset.go:205-275` — `Apply(ws, cs, m, paths)`: line 206 calls `cs.Files(m)`
  UNCONDITIONALLY, over the full noted set, before the per-`paths` loop even starts; line 263 does a
  SECOND independent `os.ReadFile(mirrorPath)` for whichever path the loop is currently applying — same
  bypass, same lack of any lock.
- `services/codeagent/mirror.go:72-137` — `WriteFile`/`Remove`/`Close`, the only three functions
  `G-L39-C13d`'s `mu`/`closed` fields actually guard (confirmed by reading the whole file: no other
  method touches `m.mu`).
- `cmd/scd/code.go:581-605` (`apply`) and `cmd/scd/code.go:607-636` (`revert`): both call
  `e.checkSession(reqSession)`, which locks/unlocks `e.mu` and returns a snapshot of
  `session`/`ws`/`e.applies[...]`, then call `codeagent.Apply`/`codeagent.Revert` with that snapshot
  entirely OUTSIDE any lock — the identical "snapshot under the lock, then unprotected work" shape
  `24CODE-P4` named in `streamTask`, now present in two MORE functions that `24CODE-P3` item 1 wired
  live onto HTTP since PASS 1.
- `services/codeagent/tools.go:208-234` (`editHandler`): `m.Remove(op.Path)` then
  `cs.Note(m, op.Op, op.Path)` as two separate, unsynchronized calls — a second, narrower door onto the
  identical inconsistency, needing no session teardown at all.

## The property claimed

`gates/L3.9/CONTRACT.md`'s `Apply` doc (lines 452-460): "Apply writes cs's selected files … ONE FILE AT
A TIME: for each, Apply reads ws's CURRENT bytes at path and refuses … checked BEFORE anything is
written, and **independently per file, so one stale file does not block the rest**." Separately,
`mirror.go:18-22`'s own comment names the exact property `G-L39-C13d` was supposed to establish: "`mu`/
`closed` are the generation state `24CODE-P4` found missing … `WriteFile`, `Remove` and `Close` all take
`mu`, so whichever actually runs first is the one that decides the mirror's end state."

## The effect measured

Two probes, both run against the real, unmodified package, in a disposable `.scratch-prover-code/`
test tree (never under `gates/`, deleted before this file was written — nothing survives in the repo
from this pass's probing except this file and its `OPEN-FINDINGS.md` row).

**Probe 1 — deterministic, no race, 100% reproducible (`TestApplyRefusalBlastRadiusExceedsRequestedPaths`).**
Two files, `healthy.txt` and `unrelated.txt`, both edited in the mirror and `Note`d `OpModify`.
`unrelated.txt`'s mirror file is then removed directly (standing in for the end-state a concurrent
`Mirror.Close`/`Remove` leaves, isolated from timing so the mechanism is unambiguous). Calling
`codeagent.Apply(ws, cs, mirror, []string{"healthy.txt"})` — i.e. the operator asking to apply ONLY the
healthy file — returns:

```
applyErr = codeagent: Apply: codeagent: Files("unrelated.txt"): open .../unrelated.txt: no such file or directory
rec       = ApplyRecord{Applied:[] Refused:[] before:map[] after:map[]}
```

`healthy.txt` on disk is confirmed unchanged (`"ORIGINAL"`, never written). The wire layer
(`cmd/scd/code.go`'s `apply`) would surface this as a bare HTTP 422 with no `Applied`/`Refused`
breakdown, naming a file the client never mentioned in its request.

**Probe 2 — race, attempted, NOT reproduced at the sample sizes run (recorded honestly per charter §2,
not claimed as cleared).** Goal: show the WORSE shape — a multi-file apply where file #1 is already
atomically written to the real workspace before file #2's second, in-loop mirror read (line 263, as
opposed to the up-front `Files(m)` call at line 206) fails, discarding the whole `ApplyRecord` and
leaving an un-tracked, un-revertable write on disk. Ran `codeagent.Apply` racing an unsynchronized
`mirror.Close()` with zero delay (2000 trials, 5 files/trial: 1 trial showed ANY edited content land on
disk against a since-superseded, less precise check — not reproduced on a cleaner re-run of 20000
trials at the same shape: 0/20000) and with a swept busy-wait head start on the `Close` side (500
trials × up to ~2.45M spin iterations, 60 files/trial: 0/500). In every trial that showed real content
on disk, it was zero; `applyErr` was non-nil in 100% of trials either way — meaning `Mirror.Close()`
(a directory listing plus `RemoveAll` per entry) is, on this host, consistently fast enough relative to
`cs.Files(m)`'s per-file read+hash+diff-render that the up-front call (Probe 1's mechanism) is what
fails nearly every time, not the deeper in-loop read. **This does not mean the deeper window is safe —
only that this pass's in-process, unsynchronized-goroutine technique could not land it**; the two reads
at lines 206 and 263 are independent and arbitrarily far apart within one `Apply` call by construction,
and a slower filesystem, a larger file, or genuine two-process concurrency (rather than two goroutines
on one host) could plausibly separate them further. Recorded as NOT REPRODUCED, not CLEARED.

## Why the gate/mutant missed it

`G-L39-C13d` (accepted `c3bf215f5`/`86efc0ac5`, "0/2000 resurrections … under -race") certifies exactly
three call sites: `Mirror.WriteFile`, `Mirror.Remove`, `Mirror.Close`, all three gated by the SAME
`m.mu`/`m.closed` pair the amendment added to `Mirror` itself. `changeset.go`'s `Files`/`Apply` were
never built on `Mirror`'s own methods for reading content — they reach into `m.root` directly via
`confine(m.root, rel)` + a bare `os.ReadFile`, a parallel access path that existed before `G-L39-C13d`
and was not brought under its lock when the amendment landed, because the amendment's own CONTRACT text
(`gates/L3.9/CONTRACT.md:722-794`) and `gates/code/CONTRACT.md`'s `H-code-f` both scope the fix and its
residual explicitly to `streamTask`/`WriteFile`/`Close` — neither document's text, nor PASS 1's own
finding, ever names `changeset.go`. A gate written from "does a handle captured before Close resurrect
content through `WriteFile`" cannot land on a bug that lives in a completely different function reading
the same directory a different way. `gates/code`'s new `G-CODEk`/`G-CODEl` subtests for the just-landed
apply/revert routes (uncommitted as of this pass — `git status` shows them as untracked gate files in
progress) drive one single, uncontended HTTP call each, per `REPORT-CODE-b10.md`'s own stated harness
shape — the identical "no second actor" gap PASS 1 named against `gates/code` C9-C12, now recurring on
the two routes PASS 1 could not have examined because they did not exist yet.

## Reachability / blast radius

Two independent doors, neither needing attacker effort:

1. **Session teardown mid-apply.** `apply`'s and `revert`'s wiring (`cmd/scd/code.go`) snapshot
   `ws`/`mirror`/`changes` under `e.mu` via `checkSession`, then call into `codeagent.Apply`/`Revert`
   with NO lock held. A concurrent `POST /v1/code/workspace` (open a different folder) or
   `POST /v1/code/close` racing an in-flight `apply`/`revert` reaches `Mirror.Close()` exactly as
   `24CODE-P4` already established — this is the SAME session-race family, surfacing on the two newest
   routes.
2. **Concurrent delete-edit vs. apply, no teardown needed.** `editHandler`'s `m.Remove` then
   `cs.Note(..., OpDelete, ...)` are unsynchronized; a `POST /v1/code/apply` racing a `POST
   /v1/code/task` whose agent turn deletes a file can observe the gap where the mirror file is
   physically gone but `cs.noted[path]` still reads its PRIOR, non-delete op.

Neither door corrupts data — Probe 1 shows the failure is a clean, total, zero-write abort. The
consequence is availability, and it does not self-heal: `Files(m)` recomputes over the FULL noted set
on every call, so once one noted path is left inconsistent, EVERY subsequent `/v1/code/apply` call for
the rest of that session's life fails in full — including requests naming only unrelated, healthy
files — with an error naming a path the caller never mentioned. The only recovery is closing and
reopening the workspace, discarding the whole change-set.

## Cleared this pass

- `Apply`'s per-path staleness/outside-root/not-in-change-set checks, once `Files(m)` itself succeeds,
  are sound and mutually independent (consistent with `G-L39-C6a-c`'s own gating).
- `Revert`'s `24CODE-P5` byte-tamper check (`G-L39-C6g`) re-verified unaffected by this finding — it
  operates on `ws`, never re-reads the mirror at all.
- `ChangeSet.ID`'s determinism (`G-L39-C6f`) unaffected — not probed further this pass beyond
  confirming it shares `Files(m)`'s same up-front read and thus the same failure mode as Probe 1 (an
  `ID` request would fail identically, same root cause, not a new one).

## Shape of the fix (property, not code)

Every actual filesystem access to `m.root` — not just the three methods presently named `WriteFile`/
`Remove`/`Close` — must go through the same generation gate (`m.mu` held, `m.closed` checked) before
touching disk, so a reader racing a `Close` gets the same deterministic ordering `G-L39-C13d` already
gives writers. Separately (an independent property, not a substitute for the first): `Apply`'s own
up-front validation should bound itself to the dependency closure of the REQUESTED `paths`, not the
session's entire noted set, so one inconsistent sibling cannot refuse a request that never named it —
this is what would make the CONTRACT's "independently per file" claim actually true.

## Standing tripwires, this pass

- `sh scripts/citations.sh --check` → `violations=0` (`cited=403 resolving=398`).
- `sh scripts/lineage.sh --check` → `violations=0` (`files=418 json-bindings=9`).
- `CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/` → `ok`.
- `just tripwire` (foreground, to completion) → `TRIPWIRE: deterministic subset GREEN — every line
  above printed its own OBSERVED count.` Same standing LIVE/unbuilt set named unreachable-by-prover as
  every prior pass in this tree (sandbox-denies-network, provenance-never-launders,
  zeroize-RUNTIME-trigger, the three provision-* tripwires, both opaccess tripwires) — not re-proven
  this pass, named not assumed clear.

## Probe classes run this pass

(1) Orientation — compared the last prover-pass commit (`11033066b`) against `HEAD` to enumerate every
unit accepted since, read each one's own commit/CONTRACT/report text rather than trusting titles. (2)
Direct execution of the real, unmodified `services/codeagent.Apply`/`Files`/`Mirror` against a
deterministic single-shot fault injection (one file's mirror entry removed), isolating the mechanism
from timing. (3) Unsynchronized-goroutine race attempts at two different scales (5 files × 2000/20000
trials; 60 files × 500 trials with a swept busy-wait offset) to try to reach the WORSE (data-loss-
adjacent) shape of the same bug — recorded as not-reproduced, not as cleared. (4) Read-through of
`editHandler`/`tools.go` to confirm ordinary single-threaded tool use (one `edit` call deleting a path)
keeps `Note` and mirror content consistent, so the inconsistent state Probe 1 exploits is NOT reachable
from a single, non-concurrent agent turn — only from the two concurrent-request doors named above. (5)
Re-ran all four standing integrity checks plus `just tripwire` in the foreground to completion.

## Not run, gap visible, standing

Did not attempt true two-process concurrency (two separate `go test` binaries, or an actual HTTP
server under load) to widen Probe 2's window — in-process goroutine racing on one host was the
technique available this pass, and it did not land the worse shape; a future pass with more budget
should try the HTTP surface directly (two real `curl`s against a running `scd` with a large multi-file
change-set) rather than the package-level unit this pass used. Did not re-verify `24CODE-P6`/`24CODE-P7`/
`24CODE-P8` (ledger-hygiene/process findings, not this pass's differential use of budget — reviewer-lane
rows, not re-opened). `gates/L5.8` remains entirely untouched/ungated, same standing gap every pass in
this tree has named.

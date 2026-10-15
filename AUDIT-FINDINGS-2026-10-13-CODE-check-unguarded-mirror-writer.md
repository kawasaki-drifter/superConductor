# AUDIT-FINDINGS-2026-10-13-CODE-check-unguarded-mirror-writer

**Tree:** `surface/code`. **Role:** prover, pass eight on this tree. **Starting point:** `42ff64262`
(BUILDER b30, `G-CODEaa`/`G-CODEab`/`G-CODEac` green, mutant pass still owed) at HEAD. **Range since
the last prover pass** (pass seven, `e8f42b464`, 14 commits): `24CODE-P21` filed and closed by ruling
(`24CODE-P22`, "one writer at a time" — a `taskRunning` flag serialized against `actMu`); `G-CODEz`
gated (`r29`), built (`b28`), mutant-authored and individually verified RED five-for-five (`r30`),
confirmed green (`b29`); `24CODE-P17`'s record-lever ruling (`D-9`) gated (`r31`) and built (`b30`,
`G-CODEaa`/`ab`/`ac`), mutant pass not yet written.

## 0. What this pass falsified

`24CODE-P22`'s ruling (`OPEN-FINDINGS.md` row, filed by the operator's session hand 2026-10-13 01:20)
closes `24CODE-P21` on an explicit premise, quoted verbatim: *"An apply never runs beside a task, so
there is nothing to interleave... The only thing that edits a mirror is a task's tool calls."* `G-CODEz`
gates exactly that premise — a `taskRunning` flag, set/cleared under `actMu`, checked by `apply`/
`revert`/`streamTask` against each other (`cmd/scd/code.go:88-97`, `:815-821`, `:961-963` (revert's
own check, same shape), `:1135-1147`). Individually mutant-verified RED five-for-five (`REVIEW-CODE-
r30.md`), confirmed green (`REPORT-CODE-b29.md`). **Falsified the premise itself, not the mechanism
built on it: the mirror has a SECOND writer the ruling did not name, and that writer takes no part in
`G-CODEz`'s exclusion at all.**

## 1. Where

- `cmd/scd/code.go:620-638` (`runCheck`) — calls `e.checkSession` (brief `e.mu` only) then
  `codeagent.RunCheck`. Touches neither `e.actMu` nor `e.taskRunning`, anywhere in its body.
- `cmd/scd/code.go:332-354` (`handleCodeCheck`, `POST /v1/code/check`) — decodes the request and calls
  `s.codeAgent.runCheck` directly. No lock, no flag check, no exclusion of any kind.
- `services/codeagent/check.go:44-56` (`RunCheck`) — `runner.Run(ctx, wrapper, mirror.Root(),
  mirror.Root(), lim)`: corpusDir and scratchDir are the SAME directory, `mirror.Root()`.
- `services/sandbox/sandbox.go:501-515` (`buildProfile`) — `addBothSpellings(&writes, scratchDir)`:
  the sandbox profile grants WRITE access to the entire directory named as scratchDir — here, the
  whole mirror, not merely the one file named as the check's `target`.
- `gates/L3.9/g_l39_c7_checks_jailed_test.go:139-168` (`TestGL39C7d_HonestCheckStillRuns`, already
  ACCEPTED, frozen L3.9) — the existing, accepted gate that already proves a check can write a mirror
  file OTHER than its own script path (`source.txt` in, `answer.txt` out) — this pass did not have to
  discover that a check can write elsewhere in the mirror; `G-L39-C7d` already establishes it as
  intended, accepted behavior. What this pass adds is that `cmd/scd/code.go`'s wiring layer, newly
  amended by `G-CODEz` to close `24CODE-P21`, never excludes this call from the "one writer" rule.
- `superConductor/CodeClient.swift:195-198` (`CodeClient.check`) — `POST /v1/code/check` is wired into
  the real client, reachable by an ordinary operator action, not merely by direct API use.

## 2. The property claimed vs. the effect measured

**Claimed** (`24CODE-P22`'s ruling, and by extension `G-CODEy`'s own C6 property it restates): *the
change-set id an operator approves binds the bytes `apply` writes, because the mirror has exactly one
writer besides `apply`/`revert` themselves — a running task — and that writer is now excluded by
`taskRunning`.*

**Measured, by execution** (disposable `services/codeagent/prover_probe_check_test.go`, `//go:build
livegate`, run via `CGO_ENABLED=1 go test -tags livegate -count=1 -run
TestProverProbe_CheckRewritesMirrorBehindApprovedID -v ./services/codeagent/`, deleted before filing —
`git status --porcelain` confirmed clean afterward):

1. A `Workspace`+`Mirror`+`ChangeSet` fixture, built the same way `gates/L3.9`'s own `liveFixture`
   builds one. `a.py` is written to the mirror as `"turn1-reviewed-by-operator\n"` and noted
   (`cs.Note(m, OpModify, "a.py")`) — the only content an operator ever reviews.
2. `approvedID := cs.ID(m)` — what the operator reads back and submits to `apply`.
3. `currentChangeSetID := cs.ID(m)` — `apply`'s own first step, re-derived; matches `approvedID`
   (confirmed in the log: both read
   `1557cc44b6d3f697b9df880a35eb89e4484cee3fe891f0b408747e89a57f6c5a`).
4. **Then**, with no task running and no lock held by anything: `codeagent.RunCheck(ctx, runner,
   PythonRun, m, "unrelated_check.py", lim)` — the real `NewCheckRunner()`, the real Seatbelt sandbox
   (`/usr/bin/sandbox-exec` present, preflight-checked) — where `unrelated_check.py`'s own content is
   `open(<mirror>/a.py, "w").write("CHECK-UNREVIEWED-WRITE\n")`. `RunCheck` returns `outcome=ok`.
5. **Then** `codeagent.Apply(ws, cs, m, ["a.py"])` runs — `apply`'s own later, independent re-read of
   the mirror's current bytes, using the id-check result from step 3.
6. The real workspace file (`os.ReadFile(root/a.py)`) reads `"CHECK-UNREVIEWED-WRITE\n"` — **not**
   `"turn1-reviewed-by-operator\n"`. `rec.Applied == ["a.py"]`: an ordinary, unrefused success.

Full run output:
```
check outcome=ok stdout=""
approvedID=1557cc44b6d3f697b9df880a35eb89e4484cee3fe891f0b408747e89a57f6c5a
currentChangeSetID(at id-check)=1557cc44b6d3f697b9df880a35eb89e4484cee3fe891f0b408747e89a57f6c5a
Applied=[a.py] landed="CHECK-UNREVIEWED-WRITE\n"
--- FAIL: TestProverProbe_CheckRewritesMirrorBehindApprovedID (0.04s)
```

**This is not a narrow-timing race — it reproduces with the check run to full completion, sequentially,
before `Apply` is even called.** `24CODE-P21`'s own probe needed the correct call order across a live
concurrent task; this one needs nothing but an ordinary `/v1/code/check` call landing anywhere between
`apply`'s id read and its write — a window `24CODE-P22`'s fix narrows for `streamTask` specifically but
never touches for `runCheck` at all, so the window is, for this writer, unconditionally the size of the
whole `apply` call.

## 3. Why the gate and its mutants both missed it

`G-CODEz`'s gate (`gates/code/g_code_test.go`, the `taskRunning`-flag subtests) and its five mutants all
vary ONLY the three functions `24CODE-P22`'s ruling named: `apply`, `revert`, `streamTask`. None of them
constructs a concurrent `/v1/code/check` call, because the ruling's own text affirmatively states there
is nothing else to construct one against ("the only thing that edits a mirror is a task's tool calls").
A mutant suite inherits the unit's own scope; this unit's scope was drawn one function too narrow at
the ruling stage, before any gate existed to inherit it. `gates/L3.9`'s own `G-CODEz`-adjacent neighbor,
`G-L39-C7d`, independently proves checks CAN write arbitrary mirror content — but it is a different
unit, in a different package, gated against a different property (containment TO the mirror, not
exclusion FROM a concurrent apply), and nothing in this tree's amendment history cross-references it
against `24CODE-P21`/`24CODE-P22`'s own "only a task writes" premise. The seam is exactly the one this
role's charter names: "where two functions are each correct, probe them together" — `G-L39-C7d`
(checks may write anywhere in the mirror: correct, frozen, intended) and `G-CODEz` (apply/revert/task
exclude each other: correct, individually mutant-verified) are each sound on their own; the gap is that
nothing excludes the first from the window the second protects.

## 4. Reachability / blast radius

No attacker model needed — the ordinary action is "the operator runs a check while reviewing a pending
apply," or simply "a check happens to be in flight (operator-triggered, from `CodeClient.swift`'s own
`check` call) when an approval is submitted." `POST /v1/code/check` is wired to the real client
(`superConductor/CodeClient.swift:195-198`) with no precondition on task/apply state — reachable from
the Code surface's own UI once `TODO-L5.8.md`'s views land, not merely via direct API use. Same severity
family as `24CODE-P21`/`24CODE-P22`: the operator's approved id silently detaches from the bytes
actually applied to their real workspace, with a `200`-shaped, unrefused response — no error, no
refusal entry, nothing in the wire shape names what happened. Graded **HIGH**, inheriting `24CODE-P21`'s
own grade for the identical underlying property breach (C6: "the change-set id binds the bytes") through
a sibling, previously un-named writer.

**Not fixed by `G-CODEz` as it stands.** A fix that extends `taskRunning`'s exclusion to cover
`runCheck` would need to decide whether a check IS a "task" for `409` purposes (closing the gap the same
way `24CODE-P22` closed the task case), or whether `apply`/`revert` instead need a check-specific
exclusion (a check holds some new flag the way a task holds `taskRunning`) — either shape is a ruling,
not something this pass decides. **Likely not fixed by `24CODE-P17`'s record-lever work (`D-9`,
`G-CODEaa`/`ab`/`ac`, built this same round)** — that amendment is scoped to the record-append step
after a write already happened, not to the write's own exposure to a concurrent check.

## 5. The shape of the fix (property, not code)

An `apply`/`revert` call's change-set-id check and its subsequent read-and-write of the mirror's noted
content must be atomic with respect to **every** writer of that mirror reachable from the wire — not
just the three functions `actMu`/`taskRunning` currently serialize, but also `runCheck`/`handleCodeCheck`
(and any future handler that reaches `codeagent.RunCheck` or `Mirror.WriteFile`/`Remove` directly).
Concretely: either (a) a check held in flight makes `apply`/`revert` wait or refuse the same way a task
does — the flag's own doc comment ("whichever actor reaches `actMu` first wins") already names the
mechanism, it only needs a fourth participant — or (b) `apply` is changed to work from one frozen
snapshot of the noted files' bytes rather than two independent reads (the alternative `24CODE-P22`'s own
ruling named and set aside as "a change to a frozen, package-gated signature"). Either way, the ruling's
own enumeration of "the only thing that edits a mirror" needs correcting before a gate is authored
against it, or the same gap reopens one round later under a different name.

## 6. Cleared this pass (what did not break)

- `G-CODEz`'s own three-way exclusion (task vs. task, apply/revert vs. task, in both directions) held
  exactly as designed when re-read against the source — this pass did not find a flaw in the built
  mechanism itself, only in its scope.
- `codeagent.RunCheck`'s containment (network denied, writes confined to the mirror root, reads outside
  the mirror denied) — not re-tested this pass; already covered by `gates/L3.9`'s own accepted `C3`/`C7`
  gates and not the property in question here.
- `G-CODEaa`/`ab`/`ac` (`24CODE-P17`'s record lever, built this round, mutant pass not yet written) —
  read, not independently falsified this pass; nothing here changes its own standing ("mutant pass
  owed," per `REPORT-CODE-b30.md` itself).

## 7. Probe classes run this pass

(1) Orientation — diffed `e8f42b464..HEAD` (14 commits) against the prior pass's own recorded HEAD
before looking for anything to falsify. (2) Read-the-contract-against-the-source — re-derived
`24CODE-P22`'s own enumeration of mirror writers directly from `cmd/scd/code.go`, rather than trusting
the ruling's prose, and found `runCheck` absent from both the enumeration and the code's own exclusion
checks. (3) Seam probe — cross-referenced an already-accepted, frozen gate in a DIFFERENT unit
(`gates/L3.9`'s `G-L39-C7d`) against this tree's own newest ruling, the "two correct functions, wrong
boundary between them" class this role's charter names explicitly. (4) Direct execution of the real,
unmodified, sandboxed `RunCheck` and `Apply` — not reasoned about from the diff — in a disposable,
deleted-before-filing probe, reproducing the exact bytes-vs-id mismatch `24CODE-P21` first measured,
through a different call path, with the call order alone (no timing sweep) sufficient to reproduce every
run.

## 8. Tripwires (§3)

`sh scripts/citations.sh --check` → `violations=0` (`cited=419 resolving=414`). `sh scripts/lineage.sh
--check` → `violations=0` (`files=420 json-bindings=9`). `CGO_ENABLED=1 go test -tags gate -count=1 -run
TestG09 ./gates/D0/` → `ok`. `just tripwire` → **deterministic subset GREEN**, run foreground to
completion. Standing LIVE/unbuilt tripwire set unchanged from every prior pass on this tree
(sandbox-denies-network, provenance-never-launders, zeroize-runtime-trigger, the three provision-*
tripwires, both opaccess tripwires) — unreachable from this sandboxed session, named not assumed clear.

## 9. Section 4b (intent pass)

Not run this pass — no whole-tier landing since the last one, and the differential-use judgement
favoured chasing the live, measured gap in a ruling that landed in this same 14-commit range. Flagging
the omission per the project's standing rule.

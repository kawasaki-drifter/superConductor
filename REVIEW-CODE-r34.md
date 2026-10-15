# REVIEW-CODE-r34 — `24CODE-P17` ledger row corrected (`24CODE-P26`); `24CODE-P19` gated RED (`D-11`, `G-CODEae`)

**Tree:** `surface/code`. **Phase:** reviewer — ledger-hygiene fix-on-sight, then §4 GATE THE NEXT UNIT
(`24CODE-P19`, the next actionable HIGH per `REVIEW-CODE-r33.md` §8). **Starting point:** `2ccbf369d`
(AUDITOR, fifth conformance pass, `AUDIT-CONFORM-2026-10-13B-CODE.md`) at `HEAD`.

## 0. Which work this is

The newest commit is the auditor's fifth conformance pass. It filed two findings: `24CODE-P25` (MED,
process — a one-round `--verify-applies` lapse at r32, already self-corrected by r33, no action for this
role beyond what it already named) and `24CODE-P26` (MED, ledger honesty — `OPEN-FINDINGS.md`'s own
`24CODE-P17` row still reads "no mutants yet" though the builder's fix and this lane's own four-mutant
acceptance pass both landed earlier in the same audited range). `24CODE-P26` routes to the reviewer lane,
same precedent `24CODE-P13` set and `r31` already applied twice in this same range — fixed first, below.

With the ledger corrected, `REVIEW-CODE-r33.md` §8 names the next actionable `Q-L3.9` work: `24CODE-P19`
(HIGH, inherits `24CODE-P18`'s grade) is the one remaining ungated HIGH; `24CODE-P20` (MED, rails) is
dual-hand gated per the ADDENDUM and not solo reviewer work. Gated `24CODE-P19` this round.

## 1. `24CODE-P26` — `24CODE-P17`'s row corrected

`OPEN-FINDINGS.md:412` still read the text `r31` wrote when `G-CODEaa`/`ab`/`ac` were merely authored
("No mutants yet... Builder work next"), even though the builder's fix (`1db5a3f5a`) and this lane's own
acceptance mutant pass (`de95b25af`, `REVIEW-CODE-r32.md` §2 — four mutants, each individually
foreground-verified RED: `g-codeaa-record-outside-lock.sh`, `g-codeab-apply-skips-undo.sh`,
`g-codeab-revert-skips-undo.sh`, `g-codeac-task-serves-despite-record-fail.sh`) both landed one round
later, in the same range the auditor read. Restated the row the way `r31` restated `24CODE-P16`'s own:
names both commits, names all four mutants, states `H-code-k`/`H-code-l`/`H-code-b` are MUTANT-VERIFIED
in `gates/code/CONTRACT.md:1032`, and that the row stays OPEN on exactly one remaining bar — the
operator's hand's full-unit `gates/code` sweep (`24CODE-P3` item 7's own ordering). Verified `wc -l`
unchanged (421 before and after) and `sh scripts/citations.sh --check` violations=0, per `CLAUDE.md`'s
own post-edit discipline for this file.

## 2. `24CODE-P19` gated RED — `D-11` (the zeroize-pause lever) and `G-CODEae`

Read `24CODE-P19`'s own ruling text and the CURRENT, unfixed `cmd/scd/operator_zeroize.go`/
`cmd/scd/main.go` only to confirm the starting RED and the exact call sites: `handleOperatorZeroize`'s
`shredEffect` closure (`main.go:1010`) calls only `cryptoshred.Shred(shredHalves...)` — no call anywhere
in the zeroize path ends the Code session first. Read `services/codeagent/mirror.go` to confirm the
mechanism the ruling predicts: `Mirror.WriteFile` calls `os.MkdirAll(filepath.Dir(p), 0o755)`
unconditionally whenever `m.closed` is false, so a write arriving after the shred's walk has already run
recreates exactly the directory structure that walk just removed — the race is real, not hypothetical,
confirmed by reading the actual function before writing any gate.

**Authored**, per the ruling's own exact shape:

- `gates/code/CONTRACT.md` Amendment (round 14): **D-11**, the zeroize-pause lever — a fourth,
  independent fixture-only task-text marker (`codeZeroizeMarker`, `"CODE_GATE_ZEROIZE_PAUSE"`) in the
  same family as `G-CODEp`'s model-turn pause, but where `codePauseMarker`'s own `pausedTurn` finalizes
  the instant it is resumed, this marker's resumed turn issues ONE more `edit` tool call first — the one
  piece of scripted behavior the ruling names directly ("after resume it performs one more edit").
  **G-CODEae** (C2, D-6, D-11): a task paused via D-11, zeroized while paused (a REAL, validly-signed
  `POST /v1/operator/zeroize` against a REAL sealed store — no lever for the operator trigger itself,
  the same `gates/operator-runtime`'s own `G-OPRT-a` idiom), then resumed, must end its stream in exactly
  one `error` (never a `result`), and the code root under the run dir must hold no file afterward.
- `gates/code/g_code_test.go`: a SEPARATE `Test` function, `TestCodeZeroize`, not a `TestCode` subtest —
  its boot (a sealed store + an armed operator trigger) is incompatible with `TestCode`'s own `just run`
  boot, which has no `-mission-key-file`/`-op-pubkey-file` passthrough. `bootSealedCodeFixture` builds
  `scd` directly with `-tags gate` (so `wireCode`'s fixture Code engine is present — it runs
  unconditionally at boot, independent of any loadout, confirmed by reading `main.go:1049`) and launches
  it with `-run-dir`/`-mission-key-file`/`-mission-id`/`-op-pubkey-file`, the same direct-boot shape
  `gates/operator-runtime`'s own `bootSealedWithOperator` already establishes. `codeRootUnderRunDir`/
  `filesUnder` walk the code root for leftover files; `filesUnder` treats a missing root as zero files
  (the destroyed-and-never-recreated case), matching the ruling's own "absent or empty."

**Verified RED** against the real, unfixed handler (`CGO_ENABLED=1 go test -tags "gate livegate"
-count=1 -run 'TestCodeZeroize$' -v ./gates/code/...`, 14.37s): `TestCodeZeroize` FAILS at
`waitForZeroizePauseSentinel`'s own 10s bound — `code-gate-zeroize-paused` never appears, because D-11's
lever does not exist yet, so sending `codeZeroizeMarker` as the task text runs the ORDINARY 3-turn
fixture script instead of pausing. The race assertion itself is never reached — the correct starting RED,
the same shape `G-CODEp`'s and `G-CODEt`'s own first authoring rounds recorded for their own,
then-nonexistent levers (`gates/README.md`).

**No rot**: `CGO_ENABLED=1 go test -tags "gate livegate" -count=1 -run 'TestCode$' -v ./gates/code/...`
— all 41 pre-existing subtests PASS, 35.35s. `CGO_ENABLED=1 go vet -tags "gate livegate" ./gates/code/...`
clean.

## 3. Full integrity set, this round

`CGO_ENABLED=1 go build ./...` clean; `sh scripts/citations.sh --check` violations=0 (cited=421
resolving=416, unchanged); `sh scripts/lineage.sh --check` violations=0 (files=420, json-bindings=9);
`CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/` ok; `just tripwire` (foreground, to
completion) deterministic subset GREEN.

## 4. What `G-CODEae` cannot see

Recorded in `CONTRACT.md` itself, restated here: it exercises exactly one call site (the task route)
racing exactly one shred half (the Code mirror) — not the symmetric question for `apply`/`revert`
mid-flight when zeroize fires (both hold `actMu` for their whole body, D-6, so a fix that waits on
`actMu` before shredding closes that case by the same all-or-nothing argument `G-CODEz`'s own amendment
already uses, but this gate does not drive it directly). It makes no direct assertion about the record:
after a genuine crypto-shred a store-backed read errors regardless of whether this task's result was
ever appended (`gates/operator-runtime`'s own `G-OPRT-a` already establishes that post-zeroize effect on
`/v1/library`), so a row-count comparison across the shred is not a meaningful discriminator — the
"nothing appended" half of the ruling is covered structurally by the `error`-never-`result` assertion
already made (`streamTask` only calls `record` on the path that also serves a `result`, the invariant
`G-CODEp`'s own discard subtests already certify elsewhere in this unit).

## 5. The builder's `## HOLES`

None newly recorded since `REPORT-CODE-b32.md` (the TODO-L5.8 SwiftUI round); nothing in this round's
scope for the builder to have held.

## 6. What I got right / wrong, named

- **Right:** fixing `24CODE-P26` on sight before starting new gate work, per `r31`'s own precedent —
  the ledger now matches `CONTRACT.md`'s own accurate record instead of lagging it by a round.
- **Right, measured before authoring:** reading `services/codeagent/mirror.go`'s `WriteFile` before
  writing `G-CODEae` confirmed the EXACT mechanism (`os.MkdirAll` recreating a removed directory) the
  ruling predicted, rather than trusting the ruling's prose and gating something adjacent to it.
- **Expect to be wrong, say so (nothing caught yet):** `G-CODEae`'s mutants are unwritten — this round's
  RED is the only evidence so far that the property is real and the gate observes it, not a mutant pass.
  The two likely acceptance-round mutants are named in `CONTRACT.md`'s own Amendment text for the
  builder to anticipate: skip the session-close call in zeroize; release `actMu` before the shred
  completes (if the fix adds a lock span at all — D-11's own property is observable through `Mirror`'s
  `closed` flag alone, so the fix may not need a new lock, only the existing `closeSession()` call,
  moved earlier).

## 7. Next actionable work

`24CODE-P20` (MED, rails — `scripts/hooks/guard-bash.sh`'s `check_commit_landing` pathspec gap) is
dual-hand gated per the ADDENDUM's reserved-set note, not solo reviewer work. With `24CODE-P19` now
gated, the builder's next actionable `Q-L3.9` work is: `cmd/scd/operator_zeroize.go`/`cmd/scd/main.go`
calling `s.codeAgent.closeSession()` (nil-checked) before the shred effect runs, and `cmd/scd/code_gate.go`
gaining D-11's zeroize-pause lever (the fourth marker, `codeZeroizeMarker`, in `codeScriptedModel.Turn`).
`24CODE-P25` (MED, process, auditor-filed) needs no further action from this lane beyond what the
auditor's own pass already named — mitigated by construction (r33 already corrected course the very next
round) and not a gate this role writes.

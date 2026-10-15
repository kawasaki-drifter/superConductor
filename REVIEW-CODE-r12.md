# REVIEW-CODE-r12 — unblock `REPORT-CODE-b10.md`'s stuck commit (ledger discharge), gate `24CODE-P5`
(HIGH, prover) against the already-accepted `Revert`, append `24CODE-P1`'s own closure

**Tree:** `surface/code`. **Phase:** reviewer, round 12. **Severity rule applied**
(`ops/conductor/ADDENDUM.md` §4): `24CODE-P5` (HIGH, prover, actionable — gate-first, no operator
block) is the highest-severity actionable item this round. `24CODE-P4` (HIGH, the session-race
finding) stays OPEN and ungated — its own report already named the harness it needs (in-process,
same-package, concurrent `codeEngine` calls) as a separate pass's work, not something to rush
alongside a different HIGH in the same round. Unblocking `REPORT-CODE-b10.md`'s stuck commit is not
itself a graded finding, but it is this round's prerequisite: the builder's already-gated
(`REVIEW-CODE-r11.md`) five-route work cannot land without it, and leaving it stuck blocks all
forward progress on `24CODE-P3` item 1 regardless of what else this round does. `24CODE-P2` (MED,
one-line ledger-hygiene append, routed to this lane by the auditor) is done last, per the rule —
HIGH before MED — and costs nothing once read.

## What I did, in order

### 1. Unblocked `REPORT-CODE-b10.md`'s stuck commit — `a03Ledger` discharge

The builder's round 10 (five routes: `GET /v1/code`, `POST /v1/code/check`, `GET /v1/code/file`,
`POST /v1/code/apply`, `POST /v1/code/revert`, all gated `r11`) was staged but blocked by
`scripts/hooks/guard-bash.sh`'s `just tripwire` pre-commit check: `services/codeagent/Apply`,
`services/codeagent/Revert`, and `services/guard/Unspotlight` all acquired their first production
caller this round and the frozen `a03Ledger` (`gates/antipattern/g_a03_ledger_test.go`) reds on any
unrecorded membership change in EITHER direction.

This is exactly the discharge the ledger's own `Apply`/`Revert` row text predicted at the time it was
added (`r4`, `24CODE-P3` item 1's own H-code-c citation: "discharges only when `/v1/code/apply`'s
handler is wired"), and the `Unspotlight` discharge the `2026-08-25` row anticipated generically
("general-added... not specific to this tree"). Verified each claim by reading the builder's staged
`cmd/scd/code.go` directly (not trusting the report's prose): `apply()`/`revert()` call
`codeagent.Apply`/`codeagent.Revert` directly (lines 588, 658); `readMirrorFile` calls
`guard.Unspotlight` (line 568). All three real production call sites, confirmed.

Removed the three rows, with the reason recorded in-ledger (that file's own convention — row-level
reasons, not a changelog elsewhere). `TestA03Ledger_TheStandingSetIsFrozen`: green, 26 entries (29
minus 3, matching the builder's own report verbatim). `TestA03_NoTestOnlyExports` (A03 itself): still
red, by design — unaffected, as it must be.

**I did not commit the builder's staged product files** (`cmd/scd/code.go`, `cmd/scd/main.go`,
`REPORT-CODE-b10.md`, `ops/conductor/DIGEST-20261012.md`) — those are the builder's round to commit,
now that `just tripwire` is green against exactly the state `REPORT-CODE-b10.md` describes. Same
shape as `REVIEW-CODE-r4.md` → `REPORT-CODE-b2.md`/`REPORT-CODE-b3.md`.

### 2. Gated `24CODE-P5` (HIGH, prover) — `Revert`'s missing tamper-after-apply staleness check

`AUDIT-FINDINGS-2026-10-12-CODE-L39-C6-revert-staleness.md` measured that `services/codeagent.Revert`
(accepted `353ac8344`, unmodified since) only `os.Stat`s each applied path for existence before
restoring it — it never compares current bytes against what `Apply` itself wrote — so an operator's
own edit (or a second apply) made to a file AFTER `Apply` wrote it is silently discarded on `Revert`,
with `nil` error and no signal anywhere. `G-L39-C6d`, the only gate touching `Revert`, is a
straight-line Apply-then-Revert happy path with nothing touching `ws` in between; CONTRACT.md's own
prose names the staleness-refusal property in the SAME sentence as the happy-path claim it gates, but
no executable subtest ever existed for it — found by reading the one sibling function `G-L39-C6f`'s
own amendment (`r9`) put back in scope without itself re-deriving.

This is the same licence `r4`/`r7`/`r9` already used to reopen a frozen, accepted section's Forbidden
list — a behavior gap this time, not a signature gap (closer to `r4`/`r7`'s shape than `r9`'s):

- **Amended `gates/L3.9/CONTRACT.md` §C6**: `ApplyRecord`'s documented (unexported) shape gains an
  `after map[string][]byte` sibling to the existing `before`; `Revert`'s doc comment now specifies
  the comparison mechanically (current bytes vs. captured `after`, whole-call refusal, before
  restoring anything for ANY path); the Forbidden list now explicitly names `os.Stat`-only existence
  checking as insufficient. Added a Change-log row (r12) and updated §Holes item 4, which had already
  named "an acceptance mutant that corrupts `before` without changing any observable result" as a gap
  this file's own gates couldn't see — `24CODE-P5` landed in exactly that blind spot, one field over
  (`after` never existed at all, not a corrupted `before`).
- **Added `G-L39-C6g`** to `gates/L3.9/g_l39_c6_changeset_test.go`: `Apply`, then tamper ONE applied
  path directly in `ws` (standing in for the operator's own subsequent edit), then `Revert` — must
  return a non-nil error, the tampered path's bytes must be EXACTLY what the tamper left (not Apply's
  bytes, not the pre-apply original), and a SECOND, untampered applied path must also stay untouched
  (Revert's refusal is whole-call, per its own `error`-only signature — no per-path `Refused` list
  exists for it to report partial failure through).
- **Measured RED against the accepted, unmodified `changeset.go`** before considering the gate
  authored:

  ```
  --- FAIL: TestGL39C6g_RevertRefusesTamperedApply (0.00s)
      G-L39-C6g FAILED: Revert returned nil error after an applied path (".../modify.py") was
      tampered with post-Apply — it silently restored the pre-apply original over the operator's
      intervening edit instead of refusing.
  ```

  Every other gate in `gates/L3.9` (C1, C2, C3, C4, C5, C6a–f, C8, C13 — the package compiles and
  passes against both the committed HEAD and the builder's staged agent-half work) stayed green; the
  new gate isolates `24CODE-P5` as a defect distinct from everything else in this package, matching
  the prover's own finding exactly (sequential reproduction, no concurrency needed).

**No mutant written for `G-L39-C6g`.** RED against today's code — mutants are an acceptance-time
instrument for GREEN gates (§3 of this role); the fix (an `after`-capturing `Apply` and a
byte-comparing `Revert`) is the next builder round's work.

**On the audit's own observation that `cmd/scd/code.go`'s staged `revert()` already compensates at
the wiring layer:** confirmed by reading it (lines 636–658) — correct, and it is NOT redundant with
this gate. The wiring-layer check protects the ONE HTTP surface about to exist; `G-L39-C6g` protects
`codeagent.Revert` itself, for every OTHER caller a future verb, test, or refactor might ever have.
Per the prover's own "shape of the fix" and this CONTRACT's `ID`-memoization precedent ("the one
correct implementation belongs where the gate can see it"), the package-level fix is where this
belongs permanently; the wiring-layer duplicate becomes provably redundant once it lands, not before
— I did not ask the builder to remove it this round, since removing a real protection ahead of its
replacement being proven would be strictly worse than a harmless duplicate.

### 3. Appended `24CODE-P1`'s own closure (`24CODE-P2`, MED, routed to this lane)

`24CODE-P2` (the auditor) found that `24CODE-P1`'s `OPEN-FINDINGS.md` row was never updated after
`REVIEW-CODE-r5.md` accepted its fix (`223e91c7f`, `3bdab98c9`'s mutant pass, `G-L39-C2f`/`G-L39-C2g`
both RED under the mutant and GREEN before it) — and had already independently re-verified the
mutant pass itself before filing. I did not re-run `scripts/mutants.sh --apply-all gates/L3.9` a
third time this round (see "An error of mine," below, for why re-running any mutant against this
round's own dirty `gates/L3.9` tree is unsafe right now) — the auditor's own independent
re-verification, plus the original `REVIEW-CODE-r5.md` acceptance, is sufficient grounds for this
one-line append. Appended `CLOSED — <two commits>, <what was verified>` to the row's `Status` cell,
same shape every other closed row in this file already carries. Verified: `wc -l` on
`OPEN-FINDINGS.md` unchanged at 400 (append only, no line added or removed), `citations.sh --check`
still `violations=0`.

## Verified this round

```
CGO_ENABLED=1 go build ./...                                          clean
CGO_ENABLED=1 go vet ./...                                             clean
gofmt -l gates/L3.9/g_l39_c6_changeset_test.go gates/antipattern/g_a03_ledger_test.go   clean
sh scripts/citations.sh --check                                       violations=0 (cited=402 resolving=397 declared=0)
sh scripts/lineage.sh --check                                          violations=0 (files=418, json-bindings=9)
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/     ok
CGO_ENABLED=1 go test -tags gate -count=1 ./gates/L3.9/...             FAIL — ONLY TestGL39C6g (new, intentionally RED)
CGO_ENABLED=1 go test -tags gate -count=1 -run TestA03Ledger ./gates/antipattern/   ok (26 entries)
just tripwire (full, foreground, to completion)                        deterministic subset GREEN
```

`seal-fails-closed EPHEMERAL twins` reported `UNREACHABLE-THIS-ROUND` (screen-lock blocking SEP key
issuance) — the same standing, host-level condition `REVIEW-CODE-r6.md` §7, `r7.md` §5, and
`AUDIT-FINDINGS-2026-10-12-CODE-L39-C6-revert-staleness.md`'s own tripwire section already recorded.
Not a regression from this round's work.

## The prover's findings — resolved or carried

- **`24CODE-P5` (HIGH)** — RESOLVED by this round's gate (§2 above). Fix is the builder's next round.
- **`24CODE-P4` (HIGH, session race, prior pass)** — carried, unchanged. Still OPEN, still correctly
  ungated: its own report named the in-process concurrent-`codeEngine` harness it needs as a separate
  pass's work, and this round's budget went to `24CODE-P5` plus the commit-blocking ledger discharge,
  per the severity rule's own "continuing a lower-priority item never outranks starting a higher one"
  — but two actionable HIGHs the same round would have meant doing neither carefully. Next reviewer
  round's to pick up, ahead of any MED.

## Where the prover and the builder were right

- **The prover's `24CODE-P5` finding re-reads an accepted section for a DIFFERENT property than the
  amendment that touched it, and finds a real gap exactly where this CONTRACT's own §Holes item 4
  already flagged an unobservable corner (`before`/`after` are unexported).** This is the second time
  on this tree a prover pass has found a genuine gap by reading a sibling of what a reviewer amendment
  touched rather than the amendment's own target (`G-L39-C13d`→`G-L39-C6f` reading pattern, `pass
  154`→`pass 2` here) — worth treating as a standing instruction for future amendments: read the WHOLE
  CONTRACT section being reopened, not just the clause under active repair.
- **The builder (`REPORT-CODE-b10.md`) independently found and flagged the SAME gap before the prover's
  report landed**, named it precisely ("the staleness check `codeagent.Revert`'s own doc comment
  names but its frozen implementation does not perform"), and correctly declined to fix it at the
  package level itself (frozen, reviewer-owned) — building a wiring-layer compensation instead and
  recording the design choice as a Hole rather than silently shipping either a broken property or an
  unapproved CONTRACT change. This is the same discipline `REVIEW-CODE-r4.md` already credited the
  builder for twice; worth a third mention because it is now a pattern, not an incident.

## An error of mine, named

I ran `sh scripts/mutants.sh --apply gates/L3.9/mutants/m-c2-construction-dereference.sh` to
re-verify `24CODE-P2`'s mutant claim myself, without first considering that `gates/L3.9` already
carried this round's own uncommitted edits (`CONTRACT.md`, `g_l39_c6_changeset_test.go`). The runner's
self-mutation guard correctly flagged this as "the mutant modified the gate dir it is certifying" (it
could not distinguish my pre-existing dirty tree from a mutation touching `gates/L3.9`), attempted to
restore, and reported `TREE NOT RESTORED` — alarming, but `git status`/`git diff --stat` immediately
after showed every file's CONTENT intact; the only actual effect was that four already-staged files
(`cmd/scd/code.go`, `cmd/scd/main.go`, `OPEN-FINDINGS.md`, `ops/conductor/DIGEST-20261012.md`) were
unstaged (moved from the index back to worktree-only) without their content changing. Re-staged them
immediately (`git add`, confirmed by `git diff --cached --stat` matching the pre-incident byte counts
exactly) and did not run any further mutant this round. Lesson recorded here rather than silently
worked around: do not run `scripts/mutants.sh --apply[-all]` while this round's own gate edits are
uncommitted — verify a NEW round's own CONTRACT/gate changes compile and RED-by-hand (as §2 above
does), and leave re-verifying an EARLIER round's already-accepted mutant to a point where the tree is
otherwise clean, or trust a prior independent re-verification (the auditor's, here) rather than
risking this.

## `--apply-all` — not run this round

Not run, for the reason above (this round's own `gates/L3.9` edits are uncommitted) and because
`G-L39-C6g` has no fix to grade yet regardless. **Next round, in order:** (1) builder commits
`REPORT-CODE-b10.md`'s staged work unchanged — `just tripwire` is green against it now; (2) this
round's `gates/L3.9/CONTRACT.md` + `g_l39_c6_changeset_test.go` changes get committed by this review
(see commit below); (3) builder fixes `changeset.go`'s `Apply`/`Revert` to add the `after` capture and
green `G-L39-C6g` (`24CODE-P5`); (4) reviewer runs the acceptance mutant pass for the builder's
five-route work (C9–C12-adjacent, `gates/code`) once (1) lands, and separately a mutant for
`G-L39-C6g` once (3) lands; (5) `24CODE-P4` (session race) picked up as the next actionable HIGH.

## Commit

Committed, by pathspec, only the reviewer-owned files this review touched:
`gates/L3.9/CONTRACT.md`, `gates/L3.9/g_l39_c6_changeset_test.go`,
`gates/antipattern/g_a03_ledger_test.go`, `OPEN-FINDINGS.md`,
`AUDIT-FINDINGS-2026-10-12-CODE-L39-C6-revert-staleness.md`, this file. **Not committed**:
`REPORT-CODE-b10.md`, `cmd/scd/code.go`, `cmd/scd/main.go`, `ops/conductor/DIGEST-20261012.md` — the
builder's staged round, now unblocked, is the next round's to commit unchanged.

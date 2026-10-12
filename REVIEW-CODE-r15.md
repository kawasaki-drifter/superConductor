# REVIEW-CODE-r15 — acceptance mutant pass: `G-L39-C6h` (`24CODE-P9` deterministic half);
three `OPEN-FINDINGS.md` ledger closures

**Tree:** `surface/code`. **Phase:** reviewer, round 15. **Starting point:** `bb196b044` (b13) at
`HEAD`, clean working tree save for the auto-accreted `ops/conductor/DIGEST-20261012.md`.

## 1. Phase determination

`REPORT-CODE-b13.md` greened `G-L39-C6h`
(`TestGL39C6h_UnrelatedBrokenNotedPathDoesNotRefuseHealthyRequest`) and `gates/L3.9/mutants/` held
no mutant for it — Phase A, ACCEPTANCE (`PROMPT-REVIEWER.md` §2). Confirmed before touching
anything: `go test -tags gate -run TestGL39C6h ./gates/L3.9/` PASS; `ls gates/L3.9/mutants/ | grep
c6h` empty.

## 2. The mutant: `m-c6h-whole-set-prerender`

Read `services/codeagent/changeset.go`'s current `Apply`/`fileFor`/`renderFile` (the b13 fix) and
the pre-fix shape at `113f73cad~1` side by side. The mutant reinstates the pre-fix shape verbatim
— `Apply` pre-renders the ENTIRE noted set via `cs.Files(m)` and aborts the whole call on any
error, instead of calling `cs.fileFor(m, path)` per requested path — because that is the exact,
measured `24CODE-P9` deterministic defect, not an adjacent change. Deletes the thing the gate
guards: *"would this be a real bug someone could ship?"* — yes, it is the bug this very gate was
written against, reproduced from the commit before the fix.

Committed the mutant files BEFORE running any `--apply*` (`2aaa5e867`), per the ADDENDUM's
standing rule (an aborted apply over a dirty `gates/` tree strands the `exam-worktree-active`
marker).

**Hand-verified individually first** (r14's own lesson, §6 of its report): `sh scripts/mutants.sh
--apply gates/L3.9/mutants/m-c6h-whole-set-prerender.sh` →

```
m-c6h-whole-set-prerender.sh: RED  (gate TestGL39C6h_UnrelatedBrokenNotedPathDoesNotRefuseHealthyRequest caught it, -tags 'gate'; GREEN before the mutation)
```

Working tree confirmed restored (`git status --short` showed only the pre-existing, unrelated
`DIGEST` modification).

## 3. The sweep — foreground, to completion, both modes

```
sh scripts/mutants.sh --apply-all gates/L3.9   -> MUTANT PASS (PARTIAL): 20 RED, 2 livegate DEFERRED
sh scripts/mutants.sh --apply-live gates/L3.9  -> MUTANT PASS: every recorded mutant RED (22/22)
```

All previously-certified mutants in the unit stayed RED — no rot introduced. `G-L39-C6h`
(`24CODE-P9` deterministic half) is now green AND mutant-certified.

## 4. Integrity checks (full tree, after every commit)

```
CGO_ENABLED=1 go build ./...                                          clean
sh scripts/citations.sh --check                                       violations=0 (cited=404 resolving=399)
sh scripts/lineage.sh --check                                         violations=0 (files=418, json-bindings=9)
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/     ok
just tripwire (foreground, to completion)                              deterministic subset GREEN
```

## 5. `24CODE-P9`'s `OPEN-FINDINGS.md` row — left OPEN, deliberately

The finding as filed combines two properties: the deterministic whole-set-prerender defect (now
fixed, gated, mutant-certified) and a race-only unguarded-read defect (`CONTRACT.md` §Holes item
6 — `fileFor`'s `confine`+`os.ReadFile` still sit outside `Mirror.mu`/`m.closed`; the prover's own
20000-trial sweep did not land it, so a gate for it would be theatre, not evidence). Closure
requires the row's FULL substance to be independently re-verified (`OPEN-FINDINGS.md` "The
rules"); only half of it is. Left `OPEN`, same reasoning as r14 — not re-litigated, confirmed
still correct.

## 6. Three ledger closures appended this round (not this round's primary work — one-line acts
each row's own text already licensed)

Read each row's evidence directly before appending, per the delegation's "independently
re-verified... not asserted from a builder's report" requirement:

- **`24CODE-P5` (HIGH) → CLOSED.** The row's named defect (`Revert` never compares bytes) is
  gated by `G-L39-C6g`, whose acceptance mutant `m-c6g-no-byte-compare` r14 authored and fixed
  (unused-import bug, `55923c5f9`) — I independently re-ran `--apply-all` and `--apply-live`
  myself this round (§3 above) and confirmed `m-c6g-no-byte-compare.sh` RED (GREEN before) in
  both, alongside every other certified mutant in the unit, no rot. That is the substance this
  row asked for, re-verified fresh, not inherited from r14's own report.
- **`24CODE-P2` (MED) → CLOSED** and **`24CODE-P6` (LOW) → CLOSED**, together, in this same
  commit. `24CODE-P2` asked for `24CODE-P1`'s closure to be appended (it was, `100a173f3`,
  r12) but its OWN `Status` cell was left `OPEN` — the exact "artifact's own closure condition
  met, nothing told the artifact" shape it had just diagnosed one row up, reproduced one level up
  by `24CODE-P6`. Closing both in the same act, rather than `P2` now and `P6` next round, is
  deliberate: closing `P2` alone and leaving `P6`'s own `Status` cell stale would be the identical
  recursive miss a third time.

Verified per `CLAUDE.md`'s post-edit protocol: `sh scripts/citations.sh --check` → violations=0;
line count unchanged (404 before, 404 after — backed up to a scratch path inside the worktree,
since `/tmp` is outside this session's allowed write set, diffed, then removed).

## Where prior rounds were right

- r14's "no mutant written this round — RED gate against already-accepted code, nothing to grade
  yet" (same reasoning r4/r7/r9/r12) held exactly as stated — the mutant was squarely this round's
  job, not something r14 should have pre-empted.
- b13's framing of "not mine to do this round" for the acceptance mutant held; nothing in this
  round needed the builder to re-touch `changeset.go`.
- r14's own diagnosis that the race-only half of `24CODE-P9` "would be theatre, not evidence" if
  gated on the prover's non-reproducing sweep — re-confirmed by reading `CONTRACT.md` §Holes item
  6 fresh rather than taking it on faith; still correct.

## My own errors, named

None found this round on re-inspection — but the honest caveat: I did not re-run the prover's own
race probe myself before accepting r14's "not reproduced" characterization; I read the CONTRACT's
recorded account of it rather than re-measuring. That is consistent with "a gate that cannot be
shown reliably RED would be theatre" (no gate exists to re-run), but it means this round's
acceptance of the race-only gap as still-ungated rests on r14's measurement, not a fresh one.

## Next actionable work (named, not started this round)

Per `ops/conductor/ADDENDUM.md` §4's severity rule, the highest-severity actionable OPEN findings
in this tree's lane, once this round's acceptance pass and the trivial ledger appends land, are
`24CODE-P3` (HIGH, 6 sub-items — the remaining `docs/07` rev 3 routes end-to-end, the change-set id
binding gate, boot-sweep/zeroize reach, registration's remaining forbidden paths, `/v1/status`
truthfulness, real `refs[]`/`check_id` values) and `24CODE-P4` (HIGH, the session-close/in-flight-
task race in `streamTask`). Both need real gate-authoring work, not a one-sitting append — correctly
next round's work, not something to rush into the tail of this one.

## Commits

`2aaa5e867` (author `m-c6h-whole-set-prerender`, hand-verified + swept), this review document and
the three `OPEN-FINDINGS.md` closures (next commit).

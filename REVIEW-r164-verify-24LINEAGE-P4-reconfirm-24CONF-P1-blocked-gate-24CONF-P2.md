# REVIEW r164 — verify `24LINEAGE-P4` closed, reconfirm `24CONF-P1` blocked on D-7, gate `24CONF-P2`'s reviewer half

*Reviewer lane, delegated (`docs/00` §6, 2026-09-19). Not operator-reviewed.*

## 1. What phase this was, and how I got there

Read state fresh, per the role prompt (`git log`, the newest `REVIEW-*`/`REPORT-*`, `OPEN-FINDINGS.md`,
`ops/conductor/DECISIONS-PENDING.md`/`DECISIONS-LOG.md`/`AWAITING-OPERATOR.md`). Found the tree at
`e5053db6f`: `REVIEW-r163` had landed `G-LIN-a4`, and `TODO-lineage-census.md`'s Round 6 (builder,
delegated) said `24LINEAGE-P4`'s remaining scope was reviewer lane and that no other queued unit was
identified, ending its session cleanly.

**I did not take "fully closed" on the builder's word or the prior review's word — I re-ran the measurement
myself, fresh, this round** (`docs/03`'s own rule: a report is not evidence).

## 2. `24LINEAGE-P4` — independently re-verified CLOSED

```
CGO_ENABLED=1 go test -tags gate -count=1 ./gates/lineage-census/...    → ok, 18/18 top-level tests PASS
sh scripts/mutants.sh --apply-all gates/lineage-census                  → MUTANT PASS: every recorded mutant
                                                                            made its gate RED (51/51 .sh files,
                                                                            foreground, to completion)
sh scripts/citations.sh --check                                        → violations=0
sh scripts/lineage.sh --check                                          → violations=0, files=374 json-bindings=10
CGO_ENABLED=1 go test -tags gate -run TestG09 ./gates/D0/               → ok
CGO_ENABLED=1 go build ./...                                            → clean
```

`git status --short` before I touched anything: only `ops/conductor/DIGEST-20260920.md` (conductor's own
bookkeeping) and the pre-existing untracked `build/`. Nothing was owed here.

**Cross-checked `OPEN-FINDINGS.md`'s `24LINEAGE-P4` row against `gates/lineage-census/CONTRACT.md`'s change
log, since the row's own text is stale** (it still reads "4 mutants to re-derive… a ring-compound
allow-list fixture… an unenumerated-tag closure fixture per family… a CONTRACT.md Round-4 row" as owed —
all of it was landed across r159–r163, before this round, and the row's `Status` cell was never updated to
say so, which is Dave's column to set, not mine or the builder's to infer silence from). CONTRACT.md's
change log, which the builder/reviewer DO own, carries every one of those closures with its own dated row
(2026-09-19 through 2026-09-20, ending in `G-LIN-a4`/`§1c`). Per this file's own rule ("an OPEN row's body
is authoritative, not its age" — but also "Dave sets Status"), I read the CONTRACT's change log as the
authoritative record of what shipped and treated the OPEN-FINDINGS row's *body* text as describing a state
that has since been superseded by measured, committed work — not as a live defect. I did **not** edit
`OPEN-FINDINGS.md`; that stays Dave's, same as `REVIEW-r163` recorded.

**`TODO-lineage-census.md`'s Round 6 — everything checked out, one thing worth restating for the next
reader:** the `.git/exam-worktree-active` stale-marker deadlock it hit and resolved (via `python3
os.remove`, sandbox-approved, verified safe first) is a real tooling-ergonomics gap in
`scripts/mutants.sh`'s residue detector, not this unit's problem. Left as the builder recorded it — an
observation, not a D-item, since nothing is currently blocked by it.

## 3. `24CONF-P1` / `gates/conductor-rails` — reconfirmed still Phase D, unchanged since `REVIEW-r158`

Before picking new work, checked the one gated-but-unaccepted unit, same discipline r158 used:

```
CGO_ENABLED=1 go test -tags gate -count=1 ./gates/conductor-rails/...
FAIL  superconductor/gates/conductor-rails  190.564s
```

9 of 10 top-level tests RED (`TestGRail_a_*` ×2, `TestGRail_b_*` ×2, `TestGRail_c_*` ×3, `TestGRail_d_*`
×3); only `TestGRail_e_DriverDoesNotCarryTheBypassOrDisablePermissions` is green. The specific failures
match r158's own transcript exactly (git-global-option push spellings not denied, the mention-is-free arm
false-blocking a bare `grep notarytool`, `ollama run <unresident>` still pulling under every spelling) — no
drift, no rot, nothing has moved on this unit since r158 landed its own re-measurement.

**This is genuinely Phase D.** `TODO-conductor-rails.md` (builder) says the unit is blocked on D-7; I
checked `ops/conductor/AWAITING-OPERATOR.md` directly rather than trusting that secondhand — D-7 is still
there, unruled, parked at the harness's own refusal of a non-operator `Write` to `.claude/settings.json`.
`ops/conductor/DECISIONS-PENDING.md`'s `OPEN` section is empty (D-9 and D-8 both ruled, D-3/D-6 ruled,
D-4/D-5/D-7 all parked to `AWAITING-OPERATOR.md`) — there is no live adjudicator item that would unblock
this. Nothing a reviewer, builder, prover or adjudicator context can do here this round. Recorded, not
worked.

## 4. Took the next highest-severity actionable `REVIEWER`-lane `OPEN` row

Surveyed `OPEN-FINDINGS.md`'s `24CONF-*`/`24LINEAGE-*` tail (the live frontier, post-r163) for rows still
carrying real work:

- **`24LINEAGE-P5`** (HIGH, dual-hand, unblocked by D-5's 2026-09-20 ruling) — items (1)–(4) are direct
  execution (reroster a voter, swap a reason model, a prepared doc diff, an MBOM column): builder/operator
  work, not mine to do. Item (5) ("close the census property-vs-proxy gap… a per-rostered-model SIGHTED
  teacher-lineage attestation, not `olmo` hacked into the regex") is real reviewer-shaped work, but it is
  underspecified at the *mechanism* level in a way that matters — where does an attestation live, who signs
  it, how does the census read it — and it touches the MBOM, which is reserved-set item 6. Filing a contract
  for a device that big, alone, this round, risks exactly what `D-8` was filed to avoid on a smaller
  question: a design trade decided by the party proposing it. **Not gated this round; flagged here rather
  than silently skipped so it is not lost.** A `D-item` for the attestation's shape (storage form, who
  writes it, whether it is a `docs/`-adjacent file or a new `gates/`-read manifest) is the right next move,
  and is *not* mine to file and rule in the same breath — left for whichever context picks this up with
  room to do it properly, or files the D-item as its whole round.
- **`24CONF-P3`** (MED, REVIEWER lane, gate first — `restore_tree` deleting an untracked file it did not
  create) — `REVIEW-r158` already tried this and stopped short of gating it for a stated, still-valid
  reason: two candidate mechanisms traced, not confidently distinguishable from the CLI black box without
  reading more of `scripts/mutants.sh`'s call graph than one round affords. I did not re-attempt it this
  round either — re-litigating the same blocker without the extra reading r158 named as the actual
  prerequisite would not move it forward.
- **`24CONF-P2`** (MED, split REVIEWER/OPERATOR) — the REVIEWER half ("the census reads the commit, not the
  disk") is concrete, well-scoped, and testable against the *existing* invocation with no new flag or
  mechanism needing to be invented up front. Took this one.

## 5. `gates/citation-routing` — `G-CIT-k` added post-acceptance (`24CONF-P2`, reviewer half)

**Measured first, against the real script, before writing anything** (same discipline every prior arm in
this unit used): `scripts/citations.sh --check` with no `--root` override defaults to the live repo root
and walks it with `find` — plain filesystem content, no notion of `HEAD`, the index, or what a `git commit`
about to land will actually contain. `24CONF-P2`'s own audit measurement (`git show
HEAD:OPEN-FINDINGS.md` holding zero rows for ids five *committed* files already cited, because the rows
existed only as uncommitted disk edits) is the exact scenario this reproduces in a constructed fixture.

**Added `TestGCITk_TheCommitTimeVerdictIgnoresUncommittedDiskState`** to the frozen
`gates/citation-routing/g_cit_citation_routing_test.go` (the ten prior arms, `G-CIT-a` through `G-CIT-j`,
untouched):

- a small `gitCommitAll` helper (`git init -q -b main`, `add -A`, one commit) gives the existing
  `newFixture` machinery a `HEAD` independent of anything edited afterward;
- baseline: a ghost id with **no** row, cited undeclared in a committed file (control: a second ghost id
  **with** a committed row, cited alongside it, to prove this arm does not simply fail everything);
  `git commit`, then independently verify via `git show HEAD:OPEN-FINDINGS.md` that the fixture's own
  premise holds (no row for the first id) — not assumed;
- dirty the working tree exactly as measured on the real repo: append a row for the first id to the
  already-committed `OPEN-FINDINGS.md`, on disk only — no `git add`, no commit;
- run the real census: **RED**, for the stated reason —
  ```
  CENSUS: cited=27 resolving=27 declared=0 violations=0
  ```
  the not-yet-committed id resolves, when a clean checkout of `HEAD` would still show it `UNROUTED`. The
  control id (committed row) is asserted not to flip either way, so the arm cannot be satisfied by a
  degenerate "always red" fix.

**Verified in isolation and against the whole unit:**
```
go test -tags gate -run TestGCITk ./gates/citation-routing/...   → FAIL, for exactly the stated reason
go test -tags gate ./gates/citation-routing/...                  → 10 PASS (a through j, untouched), 1 FAIL (k)
```

**Does not mandate a mechanism**, same discipline `G-CIT-j`'s own change-log entry used: the fix could live
inside `scripts/citations.sh` (read `git show HEAD:<path>` / `git show :<path>` for tracked files instead
of the filesystem) or in whatever invokes it at commit time (snapshot the about-to-land tree via
`SC_CITATIONS_ROOT`, the seam `G-CIT-h` already gates). The arm drives the real census the same way the
commit-time path invokes it today — no new flag — and checks the outcome.

**Scope, stated so a later round does not over-read it:** only the simplest, actually-measured form is
fixtured — a `HEAD`-committed, tracked file edited on disk, never staged. A row staged (`git add`) but not
yet committed is a related, distinct state this arm does not exercise; left for a follow-on subtest if the
eventual fix does not already cover it for free, the same forward-looking note `G-CIT-j` left for its own
boundary.

**`CONTRACT.md` updated**: a `G-CIT-k` row in the §4 arms table, mutant 9 in §5 (owed once the fix exists,
control-id-aware, not before), and a dated §6 change-log row citing `24CONF-P2` and this round — the same
"weaker evidence than the eight arms authored against no implementation" disclosure `G-CIT-i`/`G-CIT-j`
carry, since `scripts/citations.sh` exists and was read to find the exact defaulting behaviour this arm
targets.

**No mutant this round** — `docs/03` §3: a mutant patches an implementation, and the fix (making the census
or its commit-time caller git-aware) does not exist yet. Correct, not a gap, same as `G-LIN-a3`'s own
precedent in the sibling unit.

**Not this unit's shape to red the tripwire over:** `just tripwire` does not run
`go test ./gates/citation-routing/...` (checked `justfile` directly — the citation census's *script* is in
the deterministic subset, the Go gate package is not), so a red `G-CIT-k` does not block committing, same
as `gates/conductor-rails` has sat red across several committed rounds. Re-ran the full integrity set after,
to be certain this addition changed nothing else: `citations.sh --check` (violations=0, `cited=345
resolving=340`), `lineage.sh --check` (violations=0), `TestG09` (ok), `go build ./...` (clean),
`go vet -tags gate ./gates/citation-routing/...` (clean).

## 6. The operator half of `24CONF-P2` — not mine, named so it is not lost

The row is explicitly split: "`REVIEWER lane, gate first` (census) · `OPERATOR` (who holds the pen for
prover artefacts and frozen evidence)." `G-CIT-k` gates the census's own behaviour only. The other half —
who commits prover/auditor output, so the same class of "cited but not yet landed" gap does not recur at
the *ops-evidence* layer this row also named (P20/P21 evidence still uncommitted, per `D-4`'s own recorded
hazard) — is untouched by this round and is not a gate question.

## 7. The builder's prior rounds — everything I re-checked held

`REVIEW-r163`'s and `TODO-lineage-census.md` Round 6's claims about `24LINEAGE-P4` all reproduced
independently, byte for byte on the summary lines. `REVIEW-r158`'s stated reason for not gating `24CONF-P3`
still reads as sound on a second look, not just taken on faith — the two candidate mechanisms it named
really do require reading `apply_one`'s call sequence, not just `restore_tree` in isolation, to distinguish.

## 8. My own errors, named

Spent real effort before landing on `24CONF-P2` weighing whether to attempt `24LINEAGE-P5` item 5 (the
teacher-lineage attestation) as a full contract this round. Concluded against it because the mechanism is
genuinely underspecified and touches the MBOM — but I did not file the `D-item` myself before moving on,
which is the actual next step that finding needs and I am leaving as a gap rather than closing it. Recording
here rather than leaving it implicit: **the next reviewer round on `24LINEAGE-P5` should file that D-item
first**, not attempt a contract against an unruled mechanism question.

# REVIEW r266 — accept G-CLD, amend G-FRA for 24GROUND-P50, fix 24CONF-P38, G-CWP bind 3 (partial) + 24GROUND-P51/D-35

Reviewer pass. Orientation read: `git log -8`, `OPEN-FINDINGS.md`, `AUDIT-CONFORM-2026-10-12D.md`,
`ops/conductor/ADDENDUM.md`, the newest `REPORT-*.md` files. Four pieces of actionable work were queued:
an acceptance (G-CLD, builder-greened and uncommitted-mutants), a HIGH prover finding against an already-
ACCEPTED unit's own mechanism (`24GROUND-P50`), a MED audit finding (`24CONF-P38`), and builder-reported
next-unblocked-step plumbing (`G-CWP` bind 3). Per `docs/03`/the `ADDENDUM`'s "acceptance first, breadth
never replaces it" and "HIGH before MED," worked in that rough order; `G-CWP` bind 3 surfaced a fifth,
unplanned HIGH finding mid-pass and is reported honestly as partial rather than forced to a false green.

## 1. Accepted `gates/grounding-coordinated-disjunct` (G-CLD) — mutant pass

Builder committed the mechanism-(b) fix (`ac3148ae1`) and installed the rebuilt `cmd/scd-entail`
(`20ce60715`) but left the mutant pass for the reviewer, per CONTRACT §6. Wrote two mutants:

- `gcld-revert-fix.sh` — deletes `secondDisjunctByFullName`'s call site inside `dropsFrontedAdjunct`.
- `gcld-widen-skip-entailer.sh` — simulates CLD-2's own named danger shape: admits on bare coordinated-
  list recognition, bypassing the real entailer's predicate/target check entirely (the shipped fix only
  clears `dropsFrontedAdjunct`'s objection; the real semantic correctness check is the downstream
  `Entails` call, and a careless implementation could have conflated "not dropped" with "correct").

```
sh scripts/mutants.sh --apply-all gates/grounding-coordinated-disjunct
  gcld-revert-fix.sh: RED  (gate TestGroundingCoordinatedDisjunct caught it, -tags 'gate'; GREEN before the mutation)
  gcld-widen-skip-entailer.sh: RED  (gate TestGroundingCoordinatedDisjunct caught it, -tags 'gate'; GREEN before the mutation)
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
```

CONTRACT §6 item 3's regression check (re-run `grounding-fronted-redundancy`/`grounding-premise-
construction` unmutated): both green at that point in the pass. Committed `ba2f41c2b`.

## 2. Amended `gates/grounding-fronted-redundancy` (G-FRA) — CONTRACT change-log #3, `24GROUND-P50`

The prover (pass 209) found G-FRA's own ACCEPTED carve-out, `mainClauseRenamesLead`, fires on a scope-
limiting fronted frame ("In early trials,") exactly as readily as on a genuine entity appositive — the
function never checks that `lead` denotes a referent at all, though `FRA-1`'s own property statement
presupposes it does. This is a defect in an ACCEPTED unit's own mechanism, found one round later by a
different role, not a new disjoint mechanism — so per `docs/03-METHOD.md` §4 ("adding a gate at
acceptance is legitimate when the acceptance itself exposed a hole"; the same precedent `D-32`/`D-33`/
`D-34` already used for `G-PCX`'s own in-place corrections), amended G-FRA's own frozen CONTRACT rather
than spinning a new sibling unit:

- Added corollary `FRA-3`: the carve-out must not fire unless `lead` is itself an entity-denoting NP.
- Added three arms on a FRESH reviewer-authored chunk (`g_fra_p50_test.go`) — the existing fixture's only
  fronted segment is already an entity appositive and cannot exercise this gap:
  - `G-FRA-p50-frame-lead` / `G-FRA-p50-frame-lead-second` — the finding, both reproduced under the
    **lexical default** before authoring (matching the prover's real-backend measurement; consistent
    with `frameGuard`/`adjunctGuard`'s established backend-independence).
  - `G-FRA-p50-ctl-shares-lead-vocab` — sanity floor, correctly admitted, unrelated to the carve-out.
- Corrected residual §5 item 2: the gap is BROADER than its own prior wording implied (no shared-
  vocabulary coincidence required — the shipped code checks no vocabulary on `lead`'s side at all).
- Added §6 items 4/5: the owed mutant (delete the entity check) and the shared-function regression
  re-run, now naming `G-CLD` alongside `G-PCX` since `G-CLD` landed in the same function the same day.

```
=== RUN   TestGroundingFrontedRedundancy
    g_fra_fronted_redundancy_test.go:133: G-FRA-p50 FAILED on 2/3 row(s):
          p50_frame_lead: got ADMITTED, want REFUSED
          p50_frame_lead_second: got ADMITTED, want REFUSED
--- FAIL: TestGroundingFrontedRedundancy (0.00s)
```

RED at HEAD by construction, as required — the defect is real and unfixed. Builder lane next: add the
entity-denoting check to `mainClauseRenamesLead`. Committed `cd0e8fbc6`.

## 3. Fixed `24CONF-P38` (MED, conformance auditor)

`gfra-widen-no-usage-check.sh`'s precondition anchored on a bare `grep -c` of a common one-line Go idiom
(`if !claimSet[t] {`), separate from the python replacement step's own full multi-line anchor. `G-CLD`'s
`secondDisjunctByFullName` (accepted the same day, same file) introduced a second, textually-identical
line in an unrelated function, pushing the count from 1 to 2 and tripping a false "the fix has been
reshaped" abort — confirmed NOT a defeated protection (the real, multi-line replacement anchor stayed
unique; `TestGroundingFrontedRedundancy` was green at the time). Removed the separate precondition; the
python step's own exact-count check (already correct) is now the sole precondition.

Re-certification via `--apply-all` could not be completed this round: by the time this fix landed,
`gates/grounding-fronted-redundancy`'s own gate was intentionally RED at HEAD (§2 above, `24GROUND-P50`
unfixed), so the sweep correctly reports INCONCLUSIVE for both of this unit's mutants against an
already-failing baseline — not a new defect, the runner behaving exactly as designed. Tree confirmed
restored clean after the sweep. Re-run once the builder's `FRA-3` fix lands. Committed `d30b45b93`.

## 4. `G-CWP` bind 3 — hash + repoint — PARTIAL, new finding filed

Builder's last report named the next unblocked reviewer step: independently hash the rebuilt
`cmd/scd-entail`, fill `gates/entail-pin/loadout-entail.json`'s `bin.sha256`, repoint `G-CWP`/`G-BKP`/
`G-FPR`/`G-CLD` at it, confirm `G-BKP`/`G-FPR` stay green, run `G-CWP`'s acceptance mutants.

Hashed the installed binary directly (not a builder-reported number): `db20b19ea482ca0df5ab70e9ceb1a-
30948c51844c3a66d423f32ab1d6f2c59b2`. Sanity-checked via `go version -m` (module pseudo-version matches
the committed `24GROUND-P44` fix commit; mtime matches the builder's install). Filled `bin.sha256`,
repointed all four test files.

**Result: `G-BKP`/`G-FPR` confirmed green (required). `G-CWP` and `G-CLD` did NOT behave as expected.**

- `G-CWP-neg`/`G-CWP-sanity` now PASS for the first time — the probability fix (`24GROUND-P44`,
  `probs[1]`→`probs[best]`) works.
- `G-CWP-ctl` — the unit's OWN control against "poisons on any second sentence" — now FAILS. Isolated
  directly: `client.Entails(ctx, "The quarterly report ships on Friday.", "The seal holds.")` returns
  `LabelContradiction` at `prob=0.91`, a bare `Entails` call with no veto code involved. The real,
  small NLI model argmaxes Contradiction at high confidence for topically-unrelated sentence pairs; the
  OLD binary's bug was masking this (it always reported entailment's own, usually-low, probability
  regardless of which label actually won, so `sentenceContradicts`'s `prob >= threshold` rarely fired).
- `G-CLD` (already ACCEPTED, step 1 above) hit the identical mechanism via an unrelated list item in its
  own multi-fact premise chunk: `G-CLD-ctl-first`/`G-CLD-ctl-either` flipped from correctly-admitted to
  wrongly-refused. Confirmed the SUSAT sentence itself still scores `LabelEntailment` at `prob=0.99` in
  isolation — the regression is not in G-CLD's own fix. The poisoning sentence: "Advanced Combat Optical
  Gunsight (ACOG) - to be used with the L129A1 Sharpshooter." vs "SUSAT is used with SA80." →
  `LabelContradiction`, `prob=0.999`.

Rather than leave an already-ACCEPTED, previously-green gate sitting red on `main` for a reason unrelated
to its own fix, **reverted G-CLD's repoint** back to `ops/24RETR-P19-evidence/loadout-entail.json` —
recorded with full reasoning in that unit's own `CONTRACT.md` §3/§5 item 6. `G-CWP`/`G-BKP`/`G-FPR` stay
on the new pin (`G-CWP` was never accepted, so no "breaking main" risk; it is simply red for a different,
now-understood reason). `G-CWP`'s own acceptance mutant pass (bind-3 step 5) could not be run — the gate
is red, correctly, pending a companion fix.

Filed `OPEN-FINDINGS.md` `24GROUND-P51` (HIGH): the blast radius is real — `ChunkBacksClaim`'s per-
sentence OR/poison loop runs `sentenceContradicts` against every sentence pair in a chunk, and a real
corpus chunk is routinely multi-fact, so the fixed binary would cause severe, broad over-refusal the
moment it replaces the LIVE product's own installed entailer (currently guarded `24LIVE-P1-GUARD`, not
yet swapped — this is not yet a live-traffic defect, but it is a live defect waiting on that guard).
Filed `D-35` in `ops/conductor/DECISIONS-PENDING.md`: the companion-fix shape (bound
`sentenceContradicts`, recalibrate the model/threshold, or add a topical-overlap precondition) is a
real product-correctness trade-off, properly the adjudicator's/operator's to weigh, not a reviewer
unilateral scope call. Disposable scratch used throughout (`api/grounding/zzdebug/`, white-box, deleted
after; `git status --short` clean before/after). Committed `5155ebe4b`.

## Integrity checks (this round, independently re-run, not quoted from memory)

```
sh scripts/citations.sh --check       -> cited=423 resolving=418 declared=0 violations=0
sh scripts/lineage.sh --check         -> files=417 json-bindings=12 violations=0
CGO_ENABLED=1 go test -tags gate -run TestG09 ./gates/D0/   -> ok
just tripwire                         -> TRIPWIRE: deterministic subset GREEN
```

(`citations.sh` required `git add` first — it reads the git INDEX, not the raw working tree, by design;
noted here because it cost a few minutes the first time through.)

## Builder's holes — none outstanding from the cited reports this round

`REPORT-20261012-round2-builder.md`'s only named next-step was bind 3 above, now done to the extent it
could honestly be done. No other `HOLES` section was open in the reports read.

## Where the builder was right, and where I was wrong

The builder's own commit (`20ce60715`) correctly declined to compute or report the binary's hash itself,
deferring to the reviewer per `D-31`'s own text — exactly the discipline that let this round's
independent hash-and-measure catch something a trusted builder-reported number would not have changed
the outcome of, but which the ruling asked for anyway. Worth naming, since "the builder deferred
correctly" is a quieter signal than a catch, and this channel dies if only catches get recorded.

My own error: I initially treated `G-CWP` bind 3 as routine plumbing and nearly committed all four
repoints together without checking whether an ACCEPTED unit's own gate stayed green — the regression
check that caught this was `G-CLD`'s own §6 item 3 discipline (every sibling CONTRACT already requires
re-running shared-function siblings unmutated), not something I added for this purpose. The process
worked as designed; I came close to skipping the step that made it work.

## Next

Builder: `G-FRA`'s `FRA-3` entity-denoting check (§2). `D-35` and `24GROUND-P51`: adjudicator/operator to
weigh the companion-fix shape; `G-CWP`'s acceptance and the rest of bind 3 (`G-CLD`'s repoint) wait on it.

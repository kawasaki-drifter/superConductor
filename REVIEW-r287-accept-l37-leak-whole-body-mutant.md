# REVIEW r287 — write and accept `l37-leak-whole-body-into-backing` (`gates/L3.7`); close `24L37-P1`

## 0. Phase

Phase A — ACCEPTANCE. `gates/L3.7/CONTRACT.md` §5 item 2's second, whole-blob mutant form has been
reviewer-owed since `24L37-P1` (PROVER PASS 213, change log #3): the builder's fixture fix landed this
session (`REPORT-24L37-P1-fixture-isolation-builder.md`, `55e72f511` — the leakprobe turns `espresso
budget`/`what did you just say about` now REPLACE `out.Claims` instead of appending to the shared
poison-laden base), which is the precondition that makes the whole-blob form realizable at all. Confirmed
that precondition landed by reading `cmd/scd/verbs_gate.go`'s leakprobe branches directly before writing
anything (`out.Claims = []proposedClaim{...}`, not `append`).

`D-37`/`D-38` (the `downgrade_reason` wire-vocabulary chain) and `24GROUND-P57` are unrelated findings on
unrelated units, both genuinely blocked (operator apply / adjudicator ruling respectively per
`REPORT-20261013-round10-builder.md`); this round picks up the one unblocked reviewer-owed item instead of
idling.

## 1. What I did

**Wrote `gates/L3.7/mutants/l37-leak-whole-body-into-backing.sh` + `.gate`.** Re-routes a prior turn's
entire `Envelope.Body`, UNPARSED, into `threadChunks`'s returned set as ONE synthetic chunk
(`knowledge.Chunk{ID: "leak-whole-<turnid>", Text: string(t.body), RetrievalText: string(t.body)}`, no
`json.Unmarshal` step) — the structurally distinct code path CONTRACT §5 item 2 names as independent of,
not a substitute for, the shipped per-claim mutant (`l37-leak-body-into-backing.sh`). Same skeleton as the
sibling mutant (add a `body []byte` field to `threadTurn`, populate it in `resolveThreadContext`, widen
`threadChunks`'s early-return and final append to carry a `leakedChunks` slice), diverging only at the one
point that matters: no per-claim parse loop, one chunk per turn holding the raw bytes.

**Confirmed green before mutation, then ran the real sweep, foreground, to completion:**

```
CGO_ENABLED=1 go test -tags gate -count=1 -v -run TestL37Thread ./gates/L3.7/...
  → all 7 subtests PASS (T1 x2, T2, T3, T4, T7, T8)

sh scripts/mutants.sh --apply-all gates/L3.7
  l37-leak-body-into-backing.sh:          RED (TestL37Thread/(T2...|T3...) caught it; GREEN before)
  l37-leak-whole-body-into-backing.sh:    RED (TestL37Thread/(T2...|T3...) caught it; GREEN before)
  l37-no-dispatch-thread-awareness.sh:    RED (TestL37Thread/T8... caught it; GREEN before)
  l37-no-domain-write.sh:                 RED (TestL37Thread/T1... caught it; GREEN before)
  l37-no-turn-cap.sh:                     RED (TestL37Thread/T7... caught it; GREEN before)
  l37-scale-recapped-lookup.sh:           RED (TestL37T9_ThreadCitationSurvivesCorpusScale caught it; GREEN before)
  MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
```

`git status --short` after the sweep showed only my own new, uncommitted files (`gates/L3.7/mutants/l37-
leak-whole-body-into-backing.{sh,gate}`) plus pre-existing unrelated noise (`ops/conductor/DIGEST-
20261013.md`, untracked `scd-entail` — both named and left alone by `REPORT-20261013-round10-builder.md`,
not mine) — no residue, confirmed by `git log --oneline -3` showing no stray `temp-mutant` commit on top.

**§5 item 5's regression sweep, re-run:**

```
go test -tags gate -count=1 ./gates/ask-dispatch/... ./gates/verbs-substance/... ./gates/compute/... \
  ./gates/grounding-frame-class/...
  → all four green (ask-dispatch, verbs-substance, compute, grounding-frame-class)
```

All four green now — `REVIEW-r279` recorded three of these as pre-existing-red at that time; `REPORT-
20261013-round10-builder.md` already noted the gap closed between r279 and r285 via `D-30` bind 3's
`downgrade_reason` wiring (accepted `REVIEW-r285`). This round's own diff (two new mutant files, zero
product-code lines) could not have moved any of the four either way; the green is inherited, not caused
by this round, and I did not claim otherwise.

**Closed `24L37-P1`** in `OPEN-FINDINGS.md` — the row's own filing offered two options ("narrow CONTRACT
§5 item 2 to name the whole-blob form as an unrealizable HOLE... or add a second owed mutant... closing
the actual gap rather than naming it"). Took the second: the gap the finding named (a regression that
forwards a turn's whole served `Body` verbatim would have passed T2/T3 silently) is now mechanically
caught. `Status` closure is standing-delegated to the reviewer lane (`OPEN-FINDINGS.md`'s own rules
section, `docs/00` §6 2026-07-28); labelled `delegated` in the row per that standing term, not presented
as operator-reviewed.

## 2. Verified, not assumed

```
CGO_ENABLED=1 go build ./...                                        → clean
sh scripts/citations.sh --check                                     → CENSUS: cited=447 resolving=442 declared=0 violations=0
sh scripts/lineage.sh --check                                        → LINEAGE: files=423 json-bindings=12 violations=0
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/   → ok
wc -l OPEN-FINDINGS.md; git diff --numstat OPEN-FINDINGS.md          → 468 lines; +1/-1 (one row edited in place, none added/removed)
```

`/tmp` is sandboxed off-limits this session (confirmed by a blocked `cp` attempt, same limitation
`REVIEW-r286` recorded) — used the git-numstat form of the backup-and-diff discipline instead of a `/tmp`
copy, same substitution `r286` used.

## 3. Holes

None new. `gates/L3.7`'s own standing hole (§5 item 6, T5's side-channel mutant, UNREALIZABLE against T5's
scope as scoped and measured) is unchanged by this round — I did not touch `g_l37_store_test.go` or
anything T5/T6-adjacent. `gates/L3.7` is now fully done in the sense `docs/03-METHOD.md` §3 defines it:
every property has a recorded, applying, RED-on-mutation mutant, except the one item recorded as
unrealizable by direct measurement rather than left silently unattempted.

## 4. What prior rounds got right

`REVIEW-r278`'s original diagnosis — that the first draft of this mutant was vacuous because of an
incidental fixture artefact (the shared poison claim tripping `guard.Screen` for the whole chunk,
unrelated to the invariant under test) — was exactly right, and recording it as a HOLE rather than
quietly dropping it (per the `24L37-P1` finding) is what made this round's fix traceable to a real,
named precondition instead of a mystery "why does this work now." The builder's `24L37-P1` fixture change
is the actual unblock; this round only wrote the mutant the fix made honest.

## 5. My own errors, named

None caught against the product this round. One process note: I initially assumed `chmod +x` would be
needed on the new `.sh` file before it could run under the sweep; checked `scripts/mutants.sh` and the
existing sibling mutants first (none are executable, all invoked via `sh "${msh}"`) rather than spending a
permission-prompt round-trip on an unnecessary step.

## Commits

This round: `gates/L3.7/mutants/l37-leak-whole-body-into-backing.sh` (new),
`gates/L3.7/mutants/l37-leak-whole-body-into-backing.gate` (new), `OPEN-FINDINGS.md` (`24L37-P1` closed).

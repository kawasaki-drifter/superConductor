# REVIEW-CODE-r52 — `24CODE-P38` item (3) corrected; items (1)/(2) independently re-verified

**Tree:** `surface/code`. **Phase:** reviewer, round 52. **Starting point:** `7d4f87647` (REVIEWER
r51, items (1) and (2) of `24CODE-P38` repaired and committed, picked up from `REPORT-CODE-b50.md`'s
uncommitted edit) at `HEAD` when this round began.

## 1. Which work this is

`24CODE-P38` (filed by the operator's hand from the full sweep at `1f031f85a`,
`SWEEP-CODE-20261014-0320.md`) names four repair items. r51 committed items (1) and (2) but left no
`REVIEW-*.md` documenting individual verification of the seven mutants it touched. Item (3) — the one
VACUOUS mutant, `g-codeai-close-identity-before-actmu` — was explicitly left to this role: "the
reviewer determines which" (gate gap vs. wrong mutant). This round does both: verifies r51's seven
repairs myself rather than trusting the bare commit-message claim, and resolves item (3) by direct
re-measurement rather than by reading either prior report.

## 2. Item (3) — r50's own round-20 report was measured backwards

`gates/code/CONTRACT.md`'s Amendment round 20 (r50, `6199283ec`) claimed: the close-side mutant
(`g-codeai-close-identity-before-actmu.sh`) measured **3/3 RED**; its sibling, the openWorkspace-side
version tried first and then deleted, measured **3/3 VACUOUS**. The operator's full sweep at
`1f031f85a` found the close-side mutant **VACUOUS** instead — the direct opposite of r50's own claim
for that file, unchanged since r50 wrote it.

**Re-measured rather than trusted either report:**

```
sh scripts/mutants.sh --apply gates/code/mutants/g-codeai-close-identity-before-actmu.sh   GREEN (×3, this round)
                                                                                             + GREEN (the sweep's own trial)
                                                                                             = 4/4 GREEN
```

Round 20's own trace logic (written into both mutant files' comments) says exactly one of the two
directional mutants should be observable — never both vacuous, since the race has a winner. If the
close-side one is genuinely vacuous, the sibling must be RED. I restored the deleted sibling
(`git show 8d3c91f1a:...` into the tree, committed as its own step — `f8498126f` — rather than left
dirty before any `mutants.sh` call, per the ADDENDUM §0 pre-flight) and re-measured it fresh:

```
sh scripts/mutants.sh --apply gates/code/mutants/g-codeai-openworkspace-identity-before-actmu.sh   RED (×2)
```

**Conclusion: round 20's two empirical claims were each the opposite of what this round measures.**
`closeSession` consistently wins `GCODEai_e`'s `actMu` reacquisition race in this environment, not
`openWorkspace` as round 20 concluded — so a stale-decision mutation on `closeSession`'s check
(the winning side) is unobservable by construction, and the identical mutation on `openWorkspace`'s
check (the losing side) is observable. I have no mechanism for WHY `closeSession` wins the
reacquisition rather than `openWorkspace` — named as an open question about this fixture's scheduling,
the same honest gap round 20 itself left open in the opposite direction, not papered over.

**Action taken (`a17d09762`):** `g-codeai-close-identity-before-actmu.{sh,gate}` deleted again
(confirmed vacuous, would false-fail the next full sweep); `g-codeai-openworkspace-identity-before-
actmu.{sh,gate}` kept (confirmed RED) — this is round 20's *original* first attempt, mistakenly
deleted there on a measurement this round cannot reproduce. `gates/code/CONTRACT.md` gained a round-21
entry recording the correction in full, including r50's own wrong claims, by name. `OPEN-FINDINGS.md`
`24CODE-P38` item (3) is marked resolved in its own body text (append-only, no Status-cell edit): the
mutant was wrong — round 20 had the right file and the wrong file swapped — not a gate gap; no new
subtest is needed. `G-CODEai` stays DONE on the corrected four-mutant set.

## 3. Items (1) and (2) — independently re-verified, not just re-read

r51's commit message says "verified, not re-authored" but left no report. Given §2's finding — a
prior round's own stated verification result was wrong, twice, on the same unit — I did not extend
that same unchecked trust to r51's claim. Verified all seven individually, foreground, this round:

```
sh scripts/mutants.sh --apply gates/code/mutants/g-codem-app-root-not-forbidden.sh        RED
sh scripts/mutants.sh --apply gates/code/mutants/g-codem-refusal-code-dropped.sh          RED
sh scripts/mutants.sh --apply gates/code/mutants/g-codem-store-root-not-forbidden.sh      RED
sh scripts/mutants.sh --apply gates/code/mutants/g-codeu-empty-check-id.sh                RED
sh scripts/mutants.sh --apply gates/code/mutants/g-codeu-wrong-digest.sh                  RED
sh scripts/mutants.sh --apply gates/code/mutants/g-codeag-closesession-skips-wait.sh      RED
sh scripts/mutants.sh --apply gates/code/mutants/g-codeah-closer-reads-outside-actmu.sh   RED
```

All seven RED, GREEN-before-mutation on each, tree confirmed clean after each. Items (1) and (2) are
genuinely done, not just claimed done.

## 4. Verification run this round

```
CGO_ENABLED=1 go build ./...                                                clean
git status --porcelain -- gates cmd services api core scripts superConductor   clean (pre-flight, each time before mutants.sh)
sh scripts/citations.sh --check        violations=0 (cited=435, resolving=430) — line count 433, unchanged
sh scripts/lineage.sh --check          violations=0 (files=452, json-bindings=9)
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/   ok (5.87s)
just tripwire (foreground, to completion)   deterministic subset GREEN
```

Per the ADDENDUM's standing order for this tree (2026-10-13 01:15), I did not run `--apply-live`,
`--apply-all` or `--verify-applies` over `gates/code` — the full sweep stays the operator's hand's.

## 5. Sweep citation — still pending, named not invented

The newest `ops/conductor/SWEEP-CODE-*.md` (`SWEEP-CODE-20261014-0320.md`) was run against `1f031f85a`,
which predates r51's repairs, this round's restoration/correction, and item (3)'s resolution. Per the
ADDENDUM §0: **full sweep pending — operator's hand.** `24CODE-P38` items (1)–(3) are now genuinely
done and individually verified; item (4) (the re-sweep itself) and `24CODE-P33`/`P35`'s closure both
wait on that sweep citing a commit that contains this round's work.

## 6. What r50 and r51 were right about

r51's actual repairs (the five widened `.gate` anchors, the two re-anchored `.sh` mutants) were all
correct on independent re-verification — only the *reporting* gap (no REVIEW file) was missing, not
the work. r50's four other `G-CODEai` mutants (`close-skips-identity`, `openworkspace-tolerates-
absent-supersedes`, `openworkspace-skips-no-session-check`) were not re-measured this round since
nothing in `24CODE-P38` named them and nothing here casts doubt on them specifically — they are
unrelated code paths from the one that measured backwards.

## 7. My own errors — none this round, but naming the standing one

No new mutant or gate of mine failed this round. The error corrected here (§2) was a prior round's
(r50's), inherited as this unit's exam; per this role's own rule ("the record is worth more than your
dignity"), it is named by round and commit above rather than quietly fixed with no trace.

## 8. Next actionable work

- **The operator's hand:** the `gates/code` full sweep, against a commit at or after `a17d09762`.
  Once it cites a clean PASS, `24CODE-P33`/`P35` close and the bake-off run (`Q-CODE-EVAL`) is no
  longer waiting on either.
- Otherwise, `Q-L3.9` has no further gated work visible this round; `24CODE-P36`/`P37` (the zeroize/
  `openWorkspace` race ruling, D-C5) await the builder's fix to `shredEffect`'s lock span before any
  further reviewer gate work there. If the next round finds no new gated `Q-L3.9` work and no new
  `TODO-L5.8.md` round, that is this tree's own "no new work" state, per the addendum's exception —
  build `TODO-L5.8.md` instead of ending with nothing done.

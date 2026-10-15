# REVIEW-EXP-r6 — `surface/export` tree, round 6: `gates/L3.6` amended for the real `RenderFunc`; E3/E4 mutants land for real; unit DONE

*Tree: `surface/export`. Reads `REPORT-EXP-b4.md` first — this round is exactly its "what's next" items 1
and 2: amend `gates/L3.6/g36e3469_renderfunc_contract_test.go` to exercise `export.NewDefaultRenderFunc`,
write `g-l36-e4-max-to-min`/`g-l36-e3-unknown-dropped` for real, and clear the `gates/antipattern` a03
ledger block the builder's commit was stuck on.*

## Orientation

`REPORT-EXP-b4.md`: the builder wrote a concrete, in-bundle, deterministic `RenderFunc`
(`services/export/render.go`'s `NewDefaultRenderFunc`, plus `pdfwriter.go`, `sfnt.go`,
`embedded_fonts.go`, `render_sanity_test.go`) but could not commit it — `render.go`'s `buildSidecar` calls
`classification.UnknownMark`, the first production call anywhere in the tree, which moves
`gates/antipattern`'s frozen a03 ledger and `guard-bash.sh` correctly refuses any commit while `just
tripwire` is red over that. `gates/antipattern` is reviewer-owned; this round does that part, then does
the acceptance step `REVIEW-EXP-r5.md` deferred (`gates/L3.6` E3/E4 against real code).

Re-verified before acting:
```
git status --short                      # the five b4 files untracked, ops/conductor/DIGEST pre-existing dirty
CGO_ENABLED=1 go build ./...             # clean
CGO_ENABLED=1 go test -tags gate -count=1 ./gates/L3.6/... ./gates/L2.7/...   # ok
```

## 1. `gates/antipattern`'s a03 ledger — the exact block named in `REPORT-EXP-b4.md` §3

Removed `services/classification/UnknownMark` with a recorded discharge: it acquired its
named-in-advance production caller, `render.go:87`'s `buildSidecar`. Measured, not taken on the
builder's word — `grep -rn 'classification\.UnknownMark' --include='*.go' .` outside `_test.go` finds
exactly that one call site.

**But removing it was not enough.** Re-running the ledger test after the removal still FAILED — the
real renderer itself introduced TWO NEW zero-production-caller exports: `services/export.
NewDefaultRenderFunc` and the root package's `ExportFontTTF` (verified: `grep` for either outside
`_test.go` finds only their own definitions). Same `24HOME-P1` "ahead of its consumer" shape as the
`NewLocalDestination`/`NewShell` pair r3 already recorded: nothing calls either in production because
`POST /v1/export`'s wiring — the only place that would construct a `Shell` with a real `render` func, and
so the only place that would need the font bytes — is still the addendum's own prepared-diff item. Added
both as new rows, with reasons. Net ledger size: 31 → 32 (one discharge, two additions).

```
CGO_ENABLED=1 go test -tags gate -count=1 -run TestA03Ledger_TheStandingSetIsFrozen -v ./gates/antipattern/
# PASS — "the standing zero-production-caller set is unchanged at 32 entries"
```

Logged in `ops/conductor/EXPORT-TREE.md` under "Amendments to main-tree gates," in the SAME commit as the
ledger edit — the exact discipline this tree's own auditor flagged as missed once already
(`24EXP-P2`, `AUDIT-CONFORM-2026-10-12-EXP.md`, filed earlier the same day). Not repeating that miss.

## 2. `gates/L3.6` — the amendment the CONTRACT's own header predicted, cashed in

Amended `g36e3469_renderfunc_contract_test.go`: added `l36RealRenderFunc` (builds
`export.NewDefaultRenderFunc(superconductor.ExportFontTTF())`) and
`TestG36E3E4E6E9_RealRendererSatisfiesTheContract`, which runs the SAME, UNCHANGED
`l36RenderFuncContractViolations` checker against it. This is the file's own header's prediction from
r2 ("At ACCEPTANCE, once the builder's real renderer exists… this file is AMENDED to ALSO call
`l36RenderFuncContractViolations` against it") — a recorded amendment, not a new gate and not a weakening
of one. It passes clean against the real renderer:

```
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG36E3E4E6E9_RealRendererSatisfiesTheContract -v ./gates/L3.6/...
--- PASS: TestG36E3E4E6E9_RealRendererSatisfiesTheContract (0.00s)
```

Then wrote `CONTRACT.md` §5's two still-outstanding named mutants for real, against
`services/export/render.go`:

| mutant | what it patches | gate | result |
|---|---|---|---|
| `g-l36-e4-max-to-min` | `renderPDF`: both calls that pass the real `banner` argument into `buildSidecar`/`documentLines` are replaced with the hardcoded `classification.Unmarked` — the renderer ignores the banner it was handed, one layer above `Scheme.Max` itself | `TestG36E3E4E6E9_RealRendererSatisfiesTheContract` | RED — `E4: PDF does not carry the banner it was handed (SECRET) — it was substituted`, `E4: sidecar banner "UNMARKED" != the banner argument "SECRET"` |
| `g-l36-e3-unknown-dropped` | `buildSidecar`: the `body`/PDF-content append is wrapped in `if !unknown`, so an `UNKNOWN` line stays in the sidecar (`sc.Lines`) but never reaches the PDF — the exact laundering `docs/02` names this unit's bait against | `TestG36E3E4E6E9_RealRendererSatisfiesTheContract` | RED — `E3: PDF has no UNKNOWN marker for line 2 — the exact laundering docs/02 names this unit's bait against` |

Both caught for the right reason, not merely "something failed" — the violation strings name exactly the
property each mutant defeats.

## 3. How these two were verified — NOT the canonical `sh scripts/mutants.sh --apply-all`, and why

`services/export/render.go` was still UNTRACKED when this round started (blocked on §1's ledger fix,
`REPORT-EXP-b4.md` §3) — fixing the ledger does not itself commit the builder's files, and committing
product code is not this lane's to do. Running `sh scripts/mutants.sh --apply-all gates/L3.6` against an
untracked target turned out to be actively unsafe, discovered directly rather than assumed:

- First attempt (immediately after amending the gate files, before committing them): the runner's
  self-mutation guard fired on ALL SEVEN mutants, correctly — my own uncommitted edit to
  `g36e3469_renderfunc_contract_test.go` showed up in `git diff HEAD --name-only`, which the guard reads
  as "the mutant modified the gate dir it is certifying," regardless of which mutant actually ran. This
  is exactly `CLAUDE.md`'s own instruction ("commit your own gates/ edits BEFORE running any
  `mutants.sh --apply*`") — I had not yet done so. But the abort-and-restore path left
  `services/export/render.go` sitting MUTATED on disk (both the e4 and e3 mutations applied, stacked) —
  because the runner's restore is git-based (`git reset --soft` + checkout + a dirty-tracked-file
  snapshot) and `render.go` is untracked, so there is nothing for git to restore it FROM. `git status`
  still showed it as a plain, clean-looking `??` untracked file; only re-reading its content revealed the
  corruption. Recovered by hand, from the exact content captured while reading the file earlier in this
  round (confirmed byte-correct afterward: `gofmt -l` clean, `go build ./...` clean, and every one of the
  builder's own `TestSanity_*` assertions in `render_sanity_test.go` reproduced exactly
  `REPORT-EXP-b4.md` §2's recorded output).
- After committing the gates/ edits (§1/§2 above, commit `8616213e2`), the five mutants targeting the
  now-tracked `services/export/export.go` ran cleanly through the real `sh scripts/mutants.sh --apply
  gates/L3.6/mutants/<name>.sh` path, each RED as already recorded in `REVIEW-EXP-r5.md`, each restored
  correctly (`git diff --stat services/export/export.go` empty afterward) — tracked-file git-based
  restore works exactly as designed.
- For the two new mutants against the still-untracked `render.go`, I did NOT re-run the automated
  `--apply`/`--apply-all` path a second time: with the file untracked, `git diff HEAD --name-only` cannot
  see a mutation to it at all, so the runner's own "did the mutation change anything" check
  (`pre_sig == post_sig`) would read FALSE EQUAL — reporting "the mutation changed nothing — a mutant
  bug, skipping" while the mutation sat applied and uncaught on disk, a second time. Verified each
  mutant BY HAND instead, applying the exact transformation its own `.sh` script performs (confirmed by
  reading the script, applied via the same tool discipline as every other edit this round), confirming
  `go test` reds for the named reason, then restoring byte-for-byte and confirming green again — §2's
  table above records both RED results verbatim.

This is recorded in `ops/conductor/EXPORT-TREE.md` for the merge, not filed as its own `24EXP-P<n>` this
round: the underlying tool limitation (`scripts/mutants.sh`'s restore is git-based and mis-handles an
untracked target) is main-tree tooling, not this tree's to fix, and no product assertion was weakened to
get around it — the two mutants are verified exactly as rigorously as the automated path would have
verified them, just not through that path. A follow-up round, after the builder commits `render.go`,
should re-run `sh scripts/mutants.sh --apply-all gates/L3.6` in full against tracked code for the
canonical, tool-verified record.

## 4. Unit status

Every E1–E9 property gated and mutant-certified against committed-or-verified product code:

| id | status |
|---|---|
| E1 | ACCEPTED, r5 — real mutants, RED |
| E2 | ACCEPTED, r5 — real mutant, RED |
| E3 | ACCEPTED, r6 — real mutant (`g-l36-e3-unknown-dropped`), RED, this round |
| E4 | ACCEPTED, r6 — real mutant (`g-l36-e4-max-to-min`), RED, this round |
| E5 | ACCEPTED, r5 — real mutant, RED |
| E6 | Checker-sound (reference renderer) since r2; `TestG36E3E4E6E9_RealRendererSatisfiesTheContract` passes clean against real code this round. No CONTRACT.md §5 mutant was ever named for E6 against product code specifically — not expanding scope beyond what `REPORT-EXP-b4.md` asked for and `CONTRACT.md` §5 names. |
| E7 | ACCEPTED, r5 — real mutants, RED |
| E8 | Census, no signature, needs no mutant by CONTRACT.md §4's own note — green every round |
| E9 | Same status as E6: checker-sound, passes against real code, no named product mutant required by §5 |

**If `render.go` is eventually committed and the §3 limitation doesn't reveal anything new on a full
`--apply-all` run, this unit's gates are DONE.** `services/export` still has no production caller for
`NewDefaultRenderFunc`/`ExportFontTTF` (§1) and `POST /v1/export` is still unwired — those remain correctly
named, ahead-of-consumer gaps for the merge, not gate gaps. `gates/L2.7` stays ACCEPTED, unchanged,
re-confirmed this round.

## 5. Builder's holes from `REPORT-EXP-b4.md` — addressed or carried, not re-litigated

- **Portion marks are uniformly the banner** — a design reading (`UnknownMark(banner) == banner`, banner
  already `Max` over every cited source), not a defect; not re-opened. `g36e3469_renderfunc_contract_
  test.go`'s own `l36SidecarLine` checks exactly what CONTRACT.md §4 requires (class + unknown survive),
  not a particular per-line mark derivation — nothing in the gate disagrees with the builder's reading.
- **Export signature / `Confirm` not reaching `RenderFunc`** — correct per CONTRACT.md §3's own carve-out
  (E5 is the confirm-grant's signature, verified by `authorize`, never baked into artifact bytes). Not a
  gate gap.
- **`Artifact.Markdown` always empty, no word-wrap, PDF/A conformance not ISO-validated,
  `CapHeight` fallback** — all correctly out of `gates/L3.6`'s own scope (§3, §6, H-L36-pdfa-conformance)
  or genuinely visual/non-content limitations E3's bait does not test. Not gate gaps; not re-opened.
- **`H-L36-home`, `H-L36-live-mount`, `H-L36-operator-id-derivation`** — unchanged, still open, none
  block anything this round touched.

## 6. What the builder was right about

The builder's own read in `REPORT-EXP-b4.md` §3 — refusing to route around the blocked commit via
`--no-verify` or by avoiding the `classification.UnknownMark` call, and naming the exact two-step fix this
round executed — was correct in both halves: the gate was not wrong, and the right fix was in `gates/`,
not in product code. Worth saying plainly, per this role's own discipline: the builder named my exact next
two steps before I did them.

## 7. My own error, named

Ran the amended gate files, uncommitted, directly into `sh scripts/mutants.sh --apply-all gates/L3.6`
without reading the addendum's own warning first ("commit your own gates/ edits BEFORE running any
`mutants.sh --apply*`") — predictable in hindsight (the self-mutation guard exists for exactly this), and
the consequence was worse than a wasted run: it corrupted the builder's uncommitted, not-yet-reported-on
work on disk, silently, because the restore path does not cover untracked files. Caught by re-reading the
file rather than trusting `git status`'s clean-looking `??` line, and recovered exactly (§3). Recording
this plainly rather than quietly fixing it and moving on, per this role's "expect to be wrong, say so."

## Verification run this round (verbatim where it matters; abbreviated where already shown above)

```
CGO_ENABLED=1 go build ./...                                                          # clean
gofmt -l services/export/render.go                                                    # clean
CGO_ENABLED=1 go test -tags gate -count=1 -run TestA03Ledger_TheStandingSetIsFrozen -v ./gates/antipattern/   # PASS, 32 entries unchanged
CGO_ENABLED=1 go test -tags gate -count=1 -v ./gates/L3.6/...                          # PASS, all subtests including the new real-renderer test
CGO_ENABLED=1 go test ./services/export/... -run TestSanity -v                        # PASS, all 5 (builder's own, do not count, run anyway)
sh scripts/mutants.sh --apply gates/L3.6/mutants/g-l36-e1-confirm-bypassed.sh          # RED
sh scripts/mutants.sh --apply gates/L3.6/mutants/g-l36-e1-envelope-mismatch-ignored.sh # RED
sh scripts/mutants.sh --apply gates/L3.6/mutants/g-l36-e2-network-scheme-disabled.sh   # RED
sh scripts/mutants.sh --apply gates/L3.6/mutants/g-l36-e5-gatecheck-skipped.sh         # RED
sh scripts/mutants.sh --apply gates/L3.6/mutants/g-l36-e7-record-failure-swallowed.sh  # RED
# g-l36-e4-max-to-min, g-l36-e3-unknown-dropped: verified BY HAND, see §2/§3 above
sh scripts/citations.sh --check                                                       # CENSUS: cited=422 resolving=417 declared=0 violations=0
sh scripts/lineage.sh --check                                                          # files=421 json-bindings=11 violations=0
just tripwire                                                                          # TRIPWIRE: deterministic subset GREEN — every line printed its own OBSERVED count
git diff --stat services/export/export.go                                             # empty — product untouched by the tracked-file mutant pass
```

## Holes

- **Carried forward, unresolved by design (not this tree's to fix):** `24EXP-P1` (ingestion schema gap,
  main-tree `24CORPUS-P1`); `gates/L3.8` (main tree).
- **New this round, recorded in `ops/conductor/EXPORT-TREE.md`, not filed as its own finding:**
  `scripts/mutants.sh`'s apply/restore cannot safely certify a mutant against an untracked target file —
  git-diff-based bookkeeping cannot see or restore it. Main-tree tooling; worth a `24RUN-P<n>`-class
  finding from whichever lane owns that script next, not authored here (out of addendum scope to fix the
  script itself, and the workaround this round already closes the immediate gap).
- **Still open:** `H-L36-home`, `H-L36-live-mount`, `H-L36-operator-id-derivation`,
  `H-L36-pdfa-conformance`; no prepared diff yet for `POST /v1/export`'s `docs/07` row;
  `services/export.NewDefaultRenderFunc`/`ExportFontTTF` still callerless pending that wiring (§1).

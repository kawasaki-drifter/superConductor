# REPORT-EXP-b5 — `surface/export` tree, builder round 5: commit the real `RenderFunc`; canonical mutant pass; queue empty

*Tree: `surface/export`. Reads `REVIEW-EXP-r6.md` first — this round is exactly its §4 conditional
("If `render.go` is eventually committed and the §3 limitation doesn't reveal anything new on a full
`--apply-all` run, this unit's gates are DONE") and `REPORT-EXP-b4.md` §4 item 3 ("once the ledger is
clear, commit exactly these five files… and re-run `just tripwire`").*

## 1. What this round did

1. Re-verified the five untracked files from round 4 (`embedded_fonts.go`, `services/export/sfnt.go`,
   `services/export/pdfwriter.go`, `services/export/render.go`, `services/export/render_sanity_test.go`)
   build clean and pass their own sanity tests, unchanged from `REPORT-EXP-b4.md`'s description.
2. `gofmt -l` flagged `services/export/sfnt.go` (a comment-alignment / struct-field-split nit only —
   verified with `gofmt -d` before touching anything: an extra space before an inline comment, and one
   single-line `struct{}` split across lines). Ran `gofmt -w` on exactly that file. No behaviour changed
   (`go build ./...` and `go test ./services/export/... -run TestSanity` identical before/after).
3. Re-ran, before committing: `CGO_ENABLED=1 go build ./...` (clean), `go test -tags gate -count=1 -v
   ./gates/L3.6/...` (PASS, including `TestG36E3E4E6E9_RealRendererSatisfiesTheContract`), `go test
   ./services/export/... -run TestSanity -v` (PASS, all 5), `TestA03Ledger_TheStandingSetIsFrozen` (PASS,
   32 entries, unchanged from `8616213e2`), `just tripwire` (deterministic subset GREEN), `sh
   scripts/citations.sh --check` (violations=0), `sh scripts/lineage.sh --check` (violations=0).
4. Committed exactly the five files plus `REPORT-EXP-b4.md` (`ebd5ad833`) — nothing else staged;
   `ops/conductor/DIGEST-20261012.md` and `AUDIT-CONFORM-2026-10-12-EXP.md` left untouched (not this
   lane's to commit, per the addendum's "stage only your own lane's paths").
5. **The follow-up both `REVIEW-EXP-r6.md` §3 and `ops/conductor/EXPORT-TREE.md`'s "Known gaps" section
   asked for**: with `render.go` now tracked, re-ran the canonical automated path in full —

   ```
   sh scripts/mutants.sh --apply-all gates/L3.6
   ```

   All seven recorded mutants RED, each GREEN before its mutation, through the automated git-diff-based
   apply/restore path this time (no hand-verification needed, unlike r6's workaround):

   ```
   g-l36-e1-confirm-bypassed.sh: RED
   g-l36-e1-envelope-mismatch-ignored.sh: RED
   g-l36-e2-network-scheme-disabled.sh: RED
   g-l36-e3-unknown-dropped.sh: RED
   g-l36-e4-max-to-min.sh: RED
   g-l36-e5-gatecheck-skipped.sh: RED
   g-l36-e7-record-failure-swallowed.sh: RED
   MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
   ```

   `git status --short` / `git diff --stat` immediately after: clean except the pre-existing
   `DIGEST-20261012.md` and the auditor's untracked file — the restore left no residue, confirming r6's
   diagnosis that the earlier corruption was specifically an untracked-target problem, not a general
   runner defect.

## 2. Verification run this round (verbatim where it matters)

```
CGO_ENABLED=1 go build ./...                                                          # clean
gofmt -l services/export/*.go embedded_fonts.go                                       # clean (after gofmt -w sfnt.go)
CGO_ENABLED=1 go test -tags gate -count=1 -v ./gates/L3.6/...                          # PASS, all subtests
CGO_ENABLED=1 go test ./services/export/... -run TestSanity -v                        # PASS, all 5
CGO_ENABLED=1 go test -tags gate -count=1 -run TestA03Ledger_TheStandingSetIsFrozen -v ./gates/antipattern/  # PASS, 32 entries
just tripwire                                                                          # GREEN, deterministic subset
sh scripts/citations.sh --check                                                        # cited=422 resolving=417 declared=0 violations=0
sh scripts/lineage.sh --check                                                           # files=421 json-bindings=11 violations=0
git add embedded_fonts.go services/export/{sfnt,pdfwriter,render,render_sanity_test}.go REPORT-EXP-b4.md
git commit  # ebd5ad833
sh scripts/mutants.sh --apply-all gates/L3.6                                          # 7/7 RED, clean restore
```

## 3. Unit status — per `REVIEW-EXP-r6.md` §4's own conditional, now satisfied

`render.go` is committed, and the canonical `--apply-all` run against tracked code revealed nothing new
beyond what r6 already certified by hand. **`gates/L3.6` (E1–E9) is DONE** by the acceptance criterion
`REVIEW-EXP-r6.md` itself named: every property gated and mutant-certified against committed product
code (E6/E9/E8 as already noted there — checker-sound / census, no product mutant required by
`CONTRACT.md` §5). `gates/L2.7` stays ACCEPTED, unchanged, re-confirmed by this round's `go test -tags
gate ./gates/L2.7/...` run (passing, see §1.3).

This is my own read, not a certification — per `CLAUDE.md` §3, "you cannot declare a unit done"; the
reviewer's word is what makes it official. I'm reporting the measurement, not the verdict.

## 4. The tree's queue is now empty of builder-gated work

`ops/conductor/ADDENDUM.md` §0: "the queue in this tree is exactly `Q-L2.7` → `Q-L3.6`... If this tree's
queue is blocked or empty, write the one-line report and stop; do not go looking for other work." Both
units' gates are green and mutant-certified. There is no third gated unit in this tree. Specifically NOT
picked up, and why:

- **`POST /v1/export` wiring** — `gates/L3.6/CONTRACT.md` §3 explicitly: "Wiring `POST /v1/export` itself…
  is a prepared diff, not this contract's to restate." No gate exists for the wired route. Per `CLAUDE.md`
  §2 ("If no un-built unit is gated, stop and say so. Do not start an ungated unit"), I am not building it
  — doing so would be a unit built ahead of its own gate, the exact inversion the gates-first discipline
  exists to prevent.
- **`docs/07`'s wire row** — addendum §0: write it as a prepared diff under `ops/conductor/prepared-diffs/`,
  never an edit to `docs/07`. No `EXP-…` prepared diff exists yet (`ls ops/conductor/prepared-diffs/ | grep
  -i exp` — empty). Authoring one is in scope for whichever lane picks up the wiring step, not mine to
  invent unprompted while no gate asks for it.
- **`24EXP-P1`** (ingestion schema gap) — explicitly main-tree's (`24CORPUS-P1`), not this tree's.
- **`gates/L3.8`** — explicitly main tree, not this tree's queue.

I did not go looking for other work outside this tree's queue (`BUILD-QUEUE.md` TREE SCOPE, addendum §0).

## Holes (carried, unchanged — recorded, not decided)

- `H-L36-home`, `H-L36-live-mount`, `H-L36-operator-id-derivation`, `H-L36-pdfa-conformance` — unchanged
  from `REPORT-EXP-b4.md`/`REVIEW-EXP-r6.md`.
- `services/export.NewDefaultRenderFunc` / root `ExportFontTTF` remain callerless in production (a03
  ledger, 32 entries) until `POST /v1/export`'s wiring lands — correctly ahead-of-consumer, not a defect.
- No prepared diff yet for `POST /v1/export`'s `docs/07` row (§4 above).
- `24EXP-P1` / `gates/L3.8` — main tree's, carried unchanged.

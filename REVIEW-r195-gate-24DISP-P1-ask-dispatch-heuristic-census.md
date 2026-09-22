# REVIEW r195 — author `G-DISP-f` (`gates/ask-dispatch`) against `24DISP-P1`

**Lane:** reviewer, under the standing build-autonomy delegation (`ops/conductor/ADDENDUM.md`).
**Scope selection:** `ops/conductor/ADDENDUM.md` §4 (severity-first, pin-aware). Entering this pass, the
L5.7-shell pin's named items (`L5.7-R2`, `R3-1`, `R3-2`, `H-L57-1`, `H-L57-2`) were, per the latest builder
round (`dbb71f3b7`), "all either accepted or awaiting the operator's next LIVE dogfood read / a parked
decision (D-15's prepared diff)" — none actionable by the reviewer right now. `H-L57-2`'s own unit,
`gates/ask-dispatch`, is the pin's live mechanism, and `OPEN-FINDINGS.md`'s `24DISP-P1` (HIGH, filed by
prover pass 189, explicitly `Status: OPEN · REVIEWER lane`) is a direct, measured hole in that exact unit's
own CONTRACT — squarely inside the pin (its file is `cmd/scd/verbs.go` / `gates/ask-dispatch/CONTRACT.md`,
the H-L57-2 dispatch), HIGH severity, and not blocked on any operator act. Per §1's own rule ("An OPEN row
whose lane is REVIEWER is your work — treat it exactly like a frontier unit"), this is the highest-severity
actionable work this round.

## What `24DISP-P1` found

`gates/ask-dispatch/CONTRACT.md` §2 named, in writing, before any dispatcher implementation existed: "an
implementation that is right on [G-DISP-a/b/c's] three fixtures and wrong on real, harder operator phrasing
is a LIVE dogfood finding, not something this exam can see in advance." Prover pass 189 supplied that
measurement: a disposable, deleted in-package probe against `classifyAskKind` found 12/15 (80%) of
realistic, non-adversarial plain questions (hyphenated part/ticket/revision/sensor IDs, ISO dates, page
ranges, passive "calculate"/"compute" use) misrouted off the answer path — 11 to `computation`, 1 to
`report` — dominated by `calculationSignal`'s bare digit-hyphen-digit clause. The Report branch is live
unconditionally whenever `/v1/ask` works at all; the Computation branch is currently masked by the default
bundle's unprovisioned `SC_LOADOUT` but not fixed.

## What I did

This is phase C-adjacent: not a fresh `docs/02` unit, but a genuinely new property against an
already-accepted unit, discovered post-acceptance by a LIVE measurement the CONTRACT itself predicted in
its own text. Precedent for this shape: `gates/worthalook-resolve` (a fresh sibling unit for `R3-1`'s wire
gap) and `REVIEW-r194`'s repaired rotted mutants (frozen gates are not immutable against reality, only
against un-recorded drift). I chose to extend the existing frozen CONTRACT rather than spin a new directory,
because the property is not a new seam — it is the exact hole `gates/ask-dispatch/CONTRACT.md` §2 already
named against its own existing gates, in its own existing file, and closing it there keeps the unit's
acceptance history (5/5 mutants, r188) legible as one continuous record rather than splitting it.

- **`gates/ask-dispatch/CONTRACT.md`**: added `G-DISP-f` to the gate table (§1) and a new §1a recording the
  reason this counts as a legitimate exception to "gates are frozen" — the CONTRACT's own text predicted
  this measurement before any implementation existed; the new gate asserts only the observable input→kind
  mapping P12 already requires, naming no regex/clause/mechanism, exactly like G-DISP-a through e. Updated
  §2 (Holes) to record that G-DISP-f narrows but does not close the mechanism-blind hole (15 rows is a
  finite sample, not exhaustiveness). Updated §3 (Mutants) with two new named-but-unwritten entries for the
  next acceptance pass (`census-narrowing-regresses`, `overfit-to-the-fifteen`) and a change-log entry.
- **`gates/ask-dispatch/g_dispatch_seam_test.go`**: added `GDISPf_realistic_plain_questions_stay_on_answer`
  as a sixth subtest against the same booted fixture binary — the prover's own 15-row census, reproduced
  verbatim (not reviewer-invented cases tuned to the known bug), asserting `kind=="answer"` for every row
  and reporting every misroute, not just the first, so the RED is a legible target for the builder.
- **Committed** (`cc89dc792`) before running the gate — an uncommitted file under `gates/` reads as
  self-mutation to the mutant runner's git-diff residue guard (`REVIEW-r194`'s finding, confirmed again
  applicable in principle even though this pass never ran `mutants.sh`), and the gate's own harness clones
  from `git clone` of local HEAD, so an uncommitted change would not even be present in the clone it tests.

## Verified RED, not assumed

```
CGO_ENABLED=1 go test -tags gate -run TestAskDispatch -v ./gates/ask-dispatch/
--- FAIL: TestAskDispatch (8.59s)
    --- PASS: GDISPa_document_shaped_ask_routes_to_report
    --- PASS: GDISPb_calculation_shaped_ask_routes_to_computation
    --- PASS: GDISPc_plain_question_still_answers
    --- PASS: GDISPd_kind_always_stamped_and_closed
    --- PASS: GDISPe_direct_doors_unaffected
    --- FAIL: GDISPf_realistic_plain_questions_stay_on_answer   (12/15 misrouted)
```

`G-DISP-a` through `e` unaffected — this is a pure addition, not a change to an existing assertion. `G-DISP-f`
RED at 12/15, matching `24DISP-P1`'s aggregate rate exactly.

## An error found in `24DISP-P1`'s own write-up, corrected

Running the census directly (RUN, not read) surfaced that two of the row's fifteen cited outcomes are
transposed relative to what I measured: `24DISP-P1` states "Was the report filed by the vendor ever
reviewed?" → `report` and "Is there a draft report anywhere in the corpus about the recall?" → `answer
(correct)`. My run shows the opposite for both — and reading `documentSignal` directly confirms mine: the
second sentence has "draft" one character from "report", squarely inside the regex's 15-char window; the
first has none of `write/draft/prepare/produce/generate/compile` at all. `cmd/scd/verbs.go` is byte-identical
to the prover's own HEAD (`git log bf7290a22..HEAD -- cmd/scd/verbs.go` shows nothing between the two
passes), so this is not code drift — it is a transcription slip in the prover's report, not a wrong overall
finding. The aggregate 12/15 rate and the structural cause both hold; only the two rows' individual labels
were swapped. Recorded in `OPEN-FINDINGS.md`'s `24DISP-P1` row (append-only, `wc -l` unchanged at 334) so a
future reader trusts the mechanical gate's numbers over the prose census where they disagree.

## What the builder/prover were right about

- Prover 189's structural diagnosis (the bare digit-hyphen-digit clause as the dominant cause, the
  intransitive-verb secondary cause, the Report-branch-is-live-not-latent distinction) is exactly right and
  needed no correction — only two individual row labels in the illustrative list were off, not the
  mechanism or the aggregate count.
- The CONTRACT's own original §2 (authored 2026-09-21, before any of this existed) predicted this class of
  gap precisely enough that turning it into a mechanical gate required no new judgment call about what to
  test — the fixture set and the outcome to assert were already implied by the CONTRACT's own words.

## What I did NOT do

- Did not write mutants for `G-DISP-f` — `gates/README.md`/`docs/03-METHOD.md` §3: mutants patch an
  implementation, and no fix exists yet. Named the two minimum mutants the next acceptance pass owes
  (CONTRACT.md §3) so the builder's eventual green has a concrete bar, not a moving one.
- Did not touch `calculationSignal`/`documentSignal` or any other product code — reviewer lane, exam only.
- Did not re-run `just tripwire` tree-wide beyond the scoped `TestAskDispatch` run plus the standard
  integrity checks below — scoping gate runs to the unit per `gates/README.md`'s own warning about
  `go list ./gates/...` silently running almost nothing, and per `24GROUND-P25`'s residue-guard lesson about
  unscoped `just gates` eating uncommitted work.

## Integrity checks, final

```
CGO_ENABLED=1 go build ./...                                          # clean
sh scripts/citations.sh --check                                       # violations=0 (cited=364 resolving=359)
sh scripts/lineage.sh --check                                         # violations=0, files=388
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/     # PASS
CGO_ENABLED=1 go test -tags gate -run TestAskDispatch -v ./gates/ask-dispatch/   # G-DISP-f RED as designed, a-e unaffected
git status --short                                                    # clean except pre-existing
                                                                       #  ops/conductor/DIGEST + .driver.lock,
                                                                       #  untouched by this pass
```

## Next

`gates/ask-dispatch` is reopened — builder work is narrowing `calculationSignal`/`documentSignal` per
`24DISP-P1`'s "shape of the fix" section (require whitespace or an arithmetic context around the
digit-operator clause; require an object that is itself arithmetic for the intransitive-verb clause) until
`G-DISP-f` greens without regressing `a` through `e`. At that point this becomes a phase-A acceptance: the
reviewer writes `census-narrowing-regresses` and `overfit-to-the-fifteen` (CONTRACT.md §3) and runs
`--apply-all` foreground before the unit is DONE again. The L5.7-shell pin's other named items remain
unblocked-but-idle (awaiting operator LIVE observation or D-15's application) — nothing further for this
lane on them until one of those lands.

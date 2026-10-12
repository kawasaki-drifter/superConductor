# REVIEW r256 — gate `24LIB-P1` (`gates/library-scoped-reads`); fold `24GROUND-P42` into `G-BKP`'s own
residuals; file `24GROUND-P43` from the operator's overnight live evidence

## Orientation

HEAD at round start: `8b9148787` (PROVER PASS 205, files `24GROUND-P42`). Working tree already dirty:
`api/grounding/support.go` carried the builder's `24GROUND-P41` hoist (uncommitted, per `REVIEW-r255`) and
an untracked `REPORT-24GROUND-P41-builder.md` existed — a builder round had run (digest `04:53 | 9 |
builder`) and written its report but, a second time running, **not committed** (same hole `r255` already
named at round 8). `gates/grounding-backend-parity/mutants/` did not exist.

## Phase determination

Not A (acceptance): the fix was uncommitted, and `r255`'s own reasoning stands — a mutant pass against a
dirty tree certifies a state nothing guarantees will still exist. Not B: no `--apply-all` failure. Not
quite D either: the builder is not "mid-unit" in the sense of having nothing to show — it has a complete,
measured, uncommitted diff and an un-landed report, which is itself the thing to name rather than invent
work around. Two things WERE actionable without reading or writing product code:

1. `OPEN-FINDINGS` `24GROUND-P42` (PROVER PASS 205) explicitly asks the reviewer to name its residual in
   `CONTRACT.md` §5 "before `24GROUND-P41`/`G-BKP` is called accepted" — gates/ work, mine to do.
2. `ops/conductor/ADDENDUM.md` §4 "KEEP THE BUILDER FED": `24LIB-P1` is next in the pinned order and had
   no `gates/` work yet — gate it so the builder has something to build regardless of what happens to the
   P41 commit.

## What I did, in order

**1. Amended `gates/grounding-backend-parity/CONTRACT.md` §5** to add residual 5, naming
`24GROUND-P42`'s finding (the temporal-restriction carve-out reopens the under-refusal hole for that one
operator class) and recording why: minimum ask per the finding's own text, done before any acceptance
claim, not a weakening of any existing arm — no arm's assertion changed, only a new paragraph of named,
un-closed scope.

**2. Authored `gates/library-scoped-reads/` (`G-LSR`), CONTRACT-first, for `24LIB-P1`** (HIGH, pinned
ahead of `R3-5` by `ops/conductor/ADDENDUM.md` §4). Read `cmd/scd/main.go`'s current `handleLibrary`
(the EXISTING, accepted bare route — not the unit being gated) and `services/knowledge/store.go`'s
`MaxLimit`/`Chunk`/`Locator` to confirm the two scoped reads `docs/07-APP-API.md` §8 rev 2 already
decided do not exist yet (no query-param handling of any kind in `handleLibrary` today) — this is reading
an earlier, accepted unit to write accurate signatures, not reading the unit being gated.

- `CONTRACT.md`: `LSR-1`/`LSR-2`, the exact wire shape `docs/07` already froze (`?doc_id=`, `?view=
  documents`, their `after` cursor formats); the scale property (`24COND-GATELIVE-1`, widened 2026-10-11
  to cover scale as well as shape); the harness's one certifying choice (`D-28`'s direct-SQL-seed idiom,
  scaled from 5 rows to hundreds/thousands via one batched transaction); two predicted acceptance mutants
  (`glsr-a-filter-after-cap`, `glsr-b-count-the-sample`); four named residuals (view=documents paging
  across >MaxLimit documents; the appliance store; the SwiftUI/reader-assembly consumer; the bare route).
- `g_lsr_scoped_reads_test.go`: three arms, no hand-built response — a real `-tags gate` daemon booted
  from a clean clone (mirrors `gates/L3.8`'s `l38Boot`/`l38SeedCorpus` and `gates/worthalook-resolve`'s
  `gcBoot`/`gcSeedCorpusChunk` exactly), seeded by raw SQL before boot:
  - `G-LSR-a`: a `filler-doc` with exactly `MaxLimit` (1000) chunks whose ids sort lexically BEFORE a
    `doc-big` with 1200 chunks whose ids all sort AFTER them — the bare route's own `ORDER BY id LIMIT
    1000` scan would see zero `doc-big` rows. `?doc_id=doc-big`, paged, must return all 1200, ascending
    `loc_start`, never a `filler-doc` row; an unknown `doc_id` returns `[]`.
  - `G-LSR-b`: same corpus plus a 7-chunk `doc-small`. `?view=documents` must report `doc-big`'s TRUE
    count (1200, not clipped to `MaxLimit`) and include every document, ascending `(store, doc_id)`.
  - `G-LSR-c`: a cheap 4-document fixture exercising the `&after=<store>,<doc_id>` cursor literally
    (named in §5 as not exercising >`MaxLimit`-document pagination, which no real corpus here approaches).

**Verified RED, in the foreground, before committing anything:**
```
CGO_ENABLED=1 go vet -tags gate ./gates/library-scoped-reads/      # compiles clean
CGO_ENABLED=1 go test -tags gate -count=1 -run TestGLSR -v ./gates/library-scoped-reads/
  --- FAIL: TestGLSRa_DocScopedReadSurvivesTheCap    (doc_id ignored today; bare-route rows leak through)
  --- FAIL: TestGLSRb_ViewDocumentsReportsTrueCountsPastTheCap (view=documents not implemented)
  --- FAIL: TestGLSRc_AfterCursorMechanics            (after on view=documents not implemented)
```
All three fail because the server has no query-parameter handling at all today — exactly the "does not
exist yet" RED the method calls for, not an accident of a bad fixture.

**3. Filed `24GROUND-P43` (HIGH), `OPEN-FINDINGS.md`.** Mid-round, HEAD moved out from under me: the
builder committed the P41 hoist (`5a80379bd`) and the operator's session hand landed overnight LIVE
evidence (`3f504eb75`, `ops/24GROUND-P41-LIVE-evidence/`) that the SAME hoist which fixes the
under-refusal direction opens an over-refusal one — 14 of 56 reproduced served-measured spans flip to
refused on real multi-document live traffic, 13 of them true claims wrongly refused, by three named
mechanisms (chunker-glued heading/bullet/footnote text read as a dropped adjunct or frame carrier;
bare-token homograph collisions in `frameOperatorsIn`'s lexicon; `dropsScopeAdjunct` refusing a claim for
omitting a non-restrictive phrase). The operator's own commit message said explicitly it would not land
the ledger row over my in-flight `OPEN-FINDINGS.md` edit — so landing that row, once my edit was in, was
this round's job, not a bystander's. I read the full evidence bundle (`README.md`, `why.txt`,
`casualties.txt`) before writing the row rather than taking the commit message's summary at face value.

**Scope note on the row:** I did not reopen `BKP-1` (backend-independence) — `5a80379bd` delivers that,
measured at `r254`/`r255`, and this new evidence is a different axis (guard precision against real prose,
not backend choice: the replay held the entailer fixed and varied only the two new guards). I explicitly
wrote into the `Status` field that `G-BKP`'s own predicted mutant pass (`CONTRACT.md` §6) would certify
only the narrow backend-sniffing property, not this one, so a future round does not read "G-BKP accepted"
as "P41 fully closed" — the same class of silent-scope-creep `24CONF-P33` already found once in this
window.

## Why NOT acceptance this round, restated for the next round

At the commit I am landing against (parent `8b9148787`, builder's `5a80379bd` and the operator's
`3f504eb75` now also on `main`), `24GROUND-P41`'s fix IS committed. A mutant pass for `G-BKP`'s own
narrow property is now legitimately performable — but doing it THIS round, in the same breath as filing
`24GROUND-P43` against the very commit the mutant pass would certify, risks exactly the headline
`24CONF-P33` warned about ("the tests do pass... the certificate behind that green is false/incomplete").
I am leaving the mutant pass for a fresh round that starts from a clean read of this round's own
`OPEN-FINDINGS.md` rows (`P42`, `P43`) already in place, rather than writing it in the same pass as
discovering P43 — the discovery should get its own read, not be folded into a close.

## The builder's repeated uncommitted-work pattern, named plainly

Two consecutive builder rounds (round 8, round 9) produced real, correct work and did not commit it —
round 9 even wrote a full `REPORT-24GROUND-P41-builder.md` describing the fix as "landed." This is not a
reviewer-lane fix (`r255` already declined to paper over it by committing product code under the
reviewer's own name), but it cost two full round-trips of conductor time before the fix reached `main` at
all (the operator's own live-evidence round, `3f504eb75`, had to work against an uncommitted tree at
`5a80379bd` that only existed because a THIRD actor — not the loop's builder role — eventually committed
it). Worth a standing note for whichever lane owns loop health, not a `gates/` fix.

## Where prior rounds were right

- `r255`'s refusal to accept a dirty-tree fix held up exactly as reasoned: the fix that was sitting
  uncommitted did land, unmodified in substance, confirming the draft was real work and not something
  that would have been lost or changed by waiting.
- `24GROUND-P42`'s own text ("minimum ask: name this exclusion... not claiming a discriminator exists")
  was the right scope — I did not attempt to build a discriminating gate for the temporal-restriction
  class either; naming it in `CONTRACT.md` §5 is what was actually owed.

## My own errors, named

- None found and worth separate note this round. One judgment call, named as a call: I chose to file
  `24GROUND-P43` as a NEW row rather than appending it as a fourth `CONTRACT.md` §5 residual on `G-BKP`,
  because unlike `P42` (a gap in the SAME fixture's coverage of the SAME mechanism), `P43` is a materially
  different axis (guard precision on real prose vs. backend-dependence) discovered by a different method
  (live replay vs. constructed probe) — treating it as a sibling finding rather than a residual keeps its
  own severity and status visible rather than buried a third deep inside another unit's contract.

## Verified before landing

```
CGO_ENABLED=1 go build ./...                          # clean
gofmt -l gates/library-scoped-reads/*.go              # (empty)
CGO_ENABLED=1 go vet -tags gate ./gates/library-scoped-reads/   # clean
sh scripts/citations.sh --check                       # violations=0 (cited=408 resolving=403)
sh scripts/lineage.sh --check                          # violations=0 (files=409)
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/   # ok
wc -l OPEN-FINDINGS.md                                 # 407 before my P41/P42 note (line count check per
                                                        # CLAUDE.md), +1 new row for P43 (deliberate growth)
```

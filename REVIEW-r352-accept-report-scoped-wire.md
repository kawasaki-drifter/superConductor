# REVIEW r352 — accept `gates/report-scoped-wire` (24REPORT-P1 wire integration)

## Phase

ACCEPTANCE (§2 case A): `RSW-1`…`RSW-6` green at `ec9a634b6` (builder's `REPORT-report-scoped-wire-
builder.md`), `gates/report-scoped-wire/mutants/` empty. Mutant pass, now run, per `CONTRACT.md` §6's
own five named obligations.

## Mutants written and verified

Each tested individually first (`sh scripts/mutants.sh --apply <file>`), then together:

1. **`g-rsw-1-drop-scoped-branch.sh`** (CONTRACT §6 item 1) — deletes `retrieveKnown`'s
   `case len(docIDs) > 0:` arm entirely, so a scoped request falls through to the unscoped
   `e.retrieve` branch. `RSW-2`/`RSW-4` (the wrongly-scoped arm) go RED: the scope is silently
   dropped and the out-of-scope document's claim wrongly keeps admitting. `RSW-1`/`RSW-3` stay green
   (the unscoped corpus still contains the known chunk, so the correctly-scoped arm's own admission is
   unaffected by this particular mutation — exactly why item 2 exists as a separate mutant).
2. **`g-rsw-2-swap-scoped-unscoped.sh`** (CONTRACT §6 item 2) — swaps the two case arms' own retrieval
   calls (scoped request calls `e.retrieve` unscoped; unscoped request calls `e.retrieveScoped` with its
   own empty `docIDs`). `RSW-1`/`RSW-3` go RED: a correctly-scoped request's known chunk now has to
   compete, unfiltered, against the rest of the fixture corpus for the rerank/trim cut, and measurably
   loses the admission the unmutated code guarantees by explicit document filtering.
3. **`g-rsw-3-drop-unknown-id-check.sh`** (CONTRACT §6 item 3) — disables `scopeError`'s `if
   !known[id]` unknown-id refusal (`if false && !known[id]`, keeping `id` referenced so the mutation is
   a single-condition change, not a reshape). `RSW-5` goes RED on both verbs: a `documents` value naming
   no fixture document is no longer refused before the stream opens.
4. **Item 4 (`RSW-7`'s nil-seam guard) — certified structurally, not by a fixture mutant**, exactly as
   `CONTRACT.md` §5 residual 4 anticipated and the builder's own report named. Read, not assumed:
   `scopeError`'s `e.retrieveScoped == nil` / `e.knownDocIDs == nil` branches (`verbs.go:857-863`) are the
   ONLY place a request naming a non-empty `documents` could reach `retrieveKnown`'s `len(docIDs) > 0`
   arm with a nil `e.retrieveScoped` — and the gate's own fixture binary (`cmd/scd/verbs_gate.go`) always
   wires both `fixtureRetrieveScoped` and `fixtureDistinctDocIDs` once built, so no fixture request can
   ever observe this branch deleted: deleting it would compile and run cleanly under `-tags gate`,
   producing zero test failures — not because the defect is safe, but because the harness that would
   need to drive it (a build with the seam deliberately left nil) does not exist and building one would
   itself be product code, which the reviewer does not write. The guard is one line
   (`if e.retrieveScoped == nil { return 500, ... }`), reachable only when `len(docIDs) > 0` (the `len ==
   0` case returns `0, ""` immediately above it), and its deletion's only live consequence is
   `retrieveKnown` calling a nil function value — a panic, not a silent pass-through, under every build
   this repo ships (production always wires both seams together, per `CONTRACT.md` §2). I read this as
   adequate certification of a genuinely unreachable-by-fixture property, not as a loophole: the panic-on-
   nil-call argument is the same shape this CONTRACT's own §5 residual 4 pre-authorised.
5. **Sibling regression** (item 5) — re-run after the mutant files were committed:
   ```
   go test -tags gate -p 1 -parallel 1 \
     ./gates/ask-dispatch/... ./gates/verb-injection/... ./gates/L3.7/... \
     ./gates/verbs-substance/... ./gates/report-scoped-retrieval/...
   ```
   all `ok`.

## Mutant pass — verbatim

```
sh scripts/mutants.sh --apply-all gates/report-scoped-wire
```
```
g-rsw-1-drop-scoped-branch.sh: RED
g-rsw-2-swap-scoped-unscoped.sh: RED
g-rsw-3-drop-unknown-id-check.sh: RED
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
```

`git status --porcelain` clean after the sweep.

Integrity: `CGO_ENABLED=1 go build ./...` clean; `sh scripts/citations.sh --check` → `violations=0`;
`sh scripts/lineage.sh --check` → `violations=0`; `TestG09` → `ok`; `just tripwire` → deterministic subset
GREEN.

Commits: `3a79ed2a7` (mutant files).

## The builder's HOLES

All four named in `REPORT-report-scoped-wire-builder.md` are accepted as residuals, not gaps in this
round's own scope:
1. Self-knowledge store scoping — named, deliberately deferred (CONTRACT §1/§5 residual 1).
2. `template`/`24REPORT-P2` and per-section composition/`24REPORT-P3` — untouched, correctly out of scope.
3. The `400` status code choice — CONTRACT §5 residual 3's own named default, no correction needed.
4. `RSW-7`'s structural-only certification — addressed above (item 4).

The builder's own observation that `scopeError`'s two 500 branches are currently indistinguishable to
the caller is correct and, as the builder says, not something this CONTRACT asked for a finer
distinction on. No action.

## Anything the builder was right about

The recommended fixture shape from `G-RSR`'s own CONTRACT §5 residual 1 (`plainRetrieve` then a Go-side
`DocID` filter) was implemented verbatim and worked cleanly against the mutant sweep without needing a
reviewer correction — the residual-recording discipline from the prior unit paid off exactly as intended.

## My own error, named

My first attempt at `g-rsw-2`'s mutation script used a multi-line `grep -qF` literal (embedding a raw
newline inside a single-quoted shell argument) to verify the swap applied — it failed to apply cleanly
under `sh` (not because the `perl` substitution was wrong, confirmed independently via `python3 -re`, but
because the verification step's own multi-line string literal did not behave as I assumed under `sh`'s
quoting). Rewrote the verification using `grep -A1` plus a `case` pattern match instead of a multi-line
literal — simpler, and it is what the fix should have been from the start rather than fighting shell
quoting.

## Disposition

`gates/report-scoped-wire` ACCEPTED. `24REPORT-P1`'s wire-integration residual is now closed; the row
stays OPEN for `24REPORT-P2`/`P3` (template, per-section composition), which this unit does not touch.

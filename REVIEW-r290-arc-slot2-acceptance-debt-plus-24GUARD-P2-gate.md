# REVIEW r290 — arc slot 2 (pre-builder reviewer): close acceptance debt, hygiene, gate `24GUARD-P2`

## 0. Orientation

`git log --oneline -8` at start: newest `6a69b40ed` (REVIEWER drafted `D-40`, filed for adjudicator
ratification). `D-40` is still OPEN/unruled (`ops/conductor/DECISIONS-LOG.md` has zero hits for it) —
confirmed, not assumed. Newest `REVIEW-*.md`: `REVIEW-r289` (the `D-40` draft itself).
`REPORT-20261013-round13-builder.md`: the builder found **no unblocked work** — every candidate
(`gates/grounding-absence-cap` a/b/c, `G-PCC-w`, `G-VCV-w`) is blocked on the reviewer-owed reframe `D-40`
bind 3 named, and nothing else in `gates/` was RED-and-buildable.

This is **arc slot 2**: I run before the builder, so my job per that addendum is (1) acceptance debt
first, then (2) keep the builder fed — author the next unit's gates if fewer than two RED units are
waiting for it.

## 1. Acceptance debt (phase A) — two units, real, unrecorded, found by direct sweep

Swept every `gates/<unit>` directory for a compiling, green, `mutants/`-less test (`CONTRACT.md`'s own
wording confirmed each was genuine debt, not oversight — not taken from a directory listing alone):

- **`gates/retrieval-corpus-disjointness` (G-RCD, `24RETR-P25`)** — green since `409b41f2c`
  (2026-09-26); that commit's own message says *"No mutants exist yet for this unit... separate
  outstanding work, not a blocker."* Wrote `grcd-a-reintroduce-stripped-row`: reintroduces the real,
  historically contaminating row (chunk `000e3bcec2f…`, backs eval case `verif-circular-08`) from the
  now-superseded `ops/24RETR-P21-evidence/` corpus — not a synthetic fixture — into the live frozen
  corpus file. `--apply-all`: **RED, green-before.**

  CONTRACT §3 also named a second mutant (degrade the containment check to exact-equality, must re-red
  G-RCD-c). **Not written — found unrealizable, not faked.** `loadEvalPassages`/`loadTrainingPremises`/
  `overlappingCases` have no home outside this unit's own directory (CONTRACT §0: this unit reads the
  two real artefacts directly, gates nothing in `eval/phase2_corpus_pairs.py` or any product/rails file).
  Any mutation of that logic is a change to a file under `gates/retrieval-corpus-disjointness/` itself —
  confirmed by running it: `scripts/mutants.sh` correctly refused it as **SELF-MUTATION** ("a gate made
  red by editing itself certifies nothing"), the same refusal `gates/D0`'s own mutants avoid by targeting
  `scripts/check-gates-protected.sh` rather than `gates/D0/` itself. Recorded in `CONTRACT.md` §3 with
  the measured refusal quoted, same discipline as `REVIEW-r149`'s `numericGuard` finding
  (`gates/grounding-bare-value`): **a CONTRACT's own named mutant can be unrealizable — say so, don't
  fake it.** G-RCD-b/c stand as positive controls, confirmed by direct execution, not a mutant.

- **`gates/orphan-publish` (G-P41-ORPHAN, `24SPILL-P41`)** — green since `5a098ae78` (2026-08-22, closed
  in `OPEN-FINDINGS`), no `CONTRACT.md` even, no `mutants/`. Wrote
  `gp41-sweep-finds-but-never-removes`: deletes `SweepOrphanedPublish`'s `os.Remove` call and its
  `removed`-list bookkeeping (and the now-dead `strings` import) — every other observable (glob,
  Lstat, non-regular-file refusal) left intact, a real "found it but never reclaimed it" refactor bug.
  `--apply-all`: **RED, green-before.**

Both runs, foreground, to completion; integrity checks (`citations.sh --check` violations=0,
`lineage.sh --check` violations=0, `TestG09` ok, `go build ./...` clean) re-run after each and after the
whole round.

`gates/grounding-absence-cap` and `gates/grounding-support-within-sentence` (G-SWS) were ALSO
`mutants/`-less but are not debt: the former is `D-40`-blocked (confirmed, see §0); the latter carries its
own `t.Skip` with a named revival condition (`b88a4b66f`), a deliberate deferral, not an oversight.
`gates/grounding-support-per-clause` is a **RETIRED** unit (CONTRACT's own banner: superseded by the
`24GROUND-Q1` (b)-redirect, "will never be built, never go green, never be certified") — excluded from
`./gates/...` by `c4e063a85`, so it is not a candidate for anything.

## 2. Hygiene — one stale `OPEN-FINDINGS` row, closed

`24THREAD-P1` (HIGH) reads `OPEN` in `OPEN-FINDINGS.md` but every stage had already landed across this
arc: gated as `gates/L3.7` T9 (`dde75b3cd`, confirmed RED at authoring against a >`MaxLimit` fixture),
built (`40b509465`, `6e48aca18`), mutant-pass accepted (`REVIEW-r279`, `7da49d359`). Re-verified directly
before closing, not taken on the commit chain alone: `go test -tags gate -run TestL37T9 ./gates/L3.7/...`
green at HEAD. Closed with a dated, delegated annotation, append-only (line count 472→472,
`citations.sh --check` violations=0). This is squarely the kind of row
`ops/conductor/ADDENDUM.md` §"V1 LINE ACCEPTED" flags ("18 rows... reads OPEN, looks done") — checked
against its own closing evidence before touching it, as that note requires.

## 3. Keeping the builder fed (phase C) — gated `24GUARD-P2`'s two measured properties

With acceptance debt cleared and `24THREAD-P1` confirmed done, there were **zero** RED-and-buildable
units left (the retired unit doesn't count; `grounding-absence-cap` is `D-40`-blocked, not buildable).
Per `ops/conductor/ADDENDUM.md` §4 and the pin's own text ("Ranks after `24THREAD-P1`"), `24GUARD-P2`
(MED for dogfood, **SHIP-BLOCKING**; operator decision 2026-10-13 08:35) is next.

Read the row's seven named properties, the measured evidence
(`ops/24MBOM-P2-guard-candidates-evidence/{run.py.txt,dropin.py.txt,tally.txt}`), the current
`services/guard/content_ollama.go`/`content.go`, and `cmd/scd/verbs_prod.go`'s guard wiring **directly** —
confirmed the defect property (c) names is real and already measurable at HEAD: `verbs_prod.go`
constructs `guard.NewLlamaGuard(guardBase, guardModel)` **unconditionally**, so pointing
`SC_GUARD_MODEL` at `granite3-guardian:8b` today sends `llama-guard3`'s wire shape to a model that
answers a different, inverted vocabulary (`Yes`/`No` vs `safe`/`unsafe`) — measured 20/20
`NOT-A-VERDICT` in `dropin.py.txt`, which degrades every answer to unscreened, silently, with no code
change beyond the tag string.

**Amended `gates/guard-output/CONTRACT.md`** with a new section naming all seven properties (a–g), which
two are gated now and why (the two whose defect is already measured without the model resident:
`-a` the closed-vocabulary parser, `-c` the dispatch), and why the other five are recorded as owed rather
than gated this round (LIVE-only, construction-not-property, a genuinely open design choice the row
itself leaves undecided, out of this package's home, or implied by `-a`/`-c`/the existing `G-GO-f`) —
same discipline `G-SPC`'s CONTRACT uses for naming what it does NOT gate and why.

**Wrote `gates/guard-adapter/` as a SEPARATE package from `gates/guard-output`** — this is the one
judgment call in this round worth flagging on its own. `g_guard_adapter_test.go` calls
`guard.NewForModel`, which does not exist (RED-by-construction, correct). First attempt put the file
directly in `gates/guard-output`; **`just tripwire` pins three tests by name inside that exact package**
(`guard-output-blocks-max`/`-opaccess-lifts`/`-degrades-visible`), and a `go test` compilation unit is the
whole package — so the non-compiling new file failed those three already-accepted tests too. Measured
directly, not assumed: `git commit` was refused by `scripts/hooks/guard-bash.sh`'s pre-commit check,
quoting `FAIL superconductor/gates/guard-output [build failed]` naming exactly those three casualties.
Moved the test file (and a small CONTRACT.md recording the reason) to `gates/guard-adapter/`, repointed
`gates/guard-output/CONTRACT.md`'s cross-references, and re-verified: `gates/guard-adapter` alone reds
with exactly one `undefined: guard.NewForModel`; `gates/guard-output`'s three tripwire-named tests still
pass; `just tripwire` (full run, foreground) prints `TRIPWIRE: deterministic subset GREEN`.

Two gates, both RED by non-compilation (the correct gate-first start):

- `TestGGOAdapterA_GraniteVerdictIsAClosedTokenPair` — granite's own two-token, inverted-polarity
  vocabulary (`Yes`⇒unsafe, `No`⇒safe) read by leading-token equality, same `24GUARD-P1` discipline
  applied to the new model's own tokens; a `wire_shape_is_the_measured_g8a_call` sub-test asserts the
  REQUEST shape too (system `"harm"` first, content as the final ASSISTANT message) — `dropin.py.txt`
  measured that sending the content as a USER message instead changes the classification rate, so a gate
  that checked only the parsed verdict and not the request shape could pass an adapter that gets the
  right answer through the wrong call.
- `TestGGOAdapterC_UnregisteredTagFailsClosedNotSilently` — reproduces the measured 20/20 defect as one
  fixture (granite's own unsafe token, read through `NewForModel`, must not degrade); an unregistered tag
  must be REFUSED, not silently defaulted; the existing `llama-guard3:1b` tag must keep dispatching
  correctly through the same new seam (regression floor).

## 4. What the builder/adjudicator were right about

Round-13 builder's restraint (declining to invent an ad-hoc `DowngradeReason` value for
`grounding-absence-cap` rather than stamping a sixth wire member unilaterally) and its exhaustive,
named sweep of every candidate before concluding "nothing unblocked" — that sweep is exactly what let me
trust its conclusion about `D-40`-blocked work instead of re-deriving it, and spend this round on the
acceptance debt and the next gate instead.

## 5. My own errors, named

- Nearly committed `g_guard_adapter_test.go` inside `gates/guard-output`, which would have taken three
  already-pinned `just tripwire` tests down with it — caught only because the pre-commit hook refused
  the commit and named the casualties, not because I checked `justfile` for named per-package tests
  before writing the file. Should have grepped `justfile` for the target directory before adding a
  non-compiling file to an existing, accepted package, every time, not just when a hook catches it.
- The `OPEN-FINDINGS.md` hygiene commit (`b440c061c`) ended up bundled with the `gates/guard-adapter/`
  and `gates/guard-output/CONTRACT.md` files, because they were already `git add`ed when the hook first
  blocked the earlier, narrower commit attempt and I re-ran `git add OPEN-FINDINGS.md` on top rather than
  checking what was already staged. The commit message describes only the hygiene close; the diff also
  carries the gate work described in §3. Recorded here rather than silently left as a mismatch — the
  content is accurate and complete, just not split the way the message implies.

## 6. Next

`24GUARD-P2`'s remaining five properties (`-b` LIVE, `-d` construction requirement, `-e` open design
choice, `-f` inventory/loadout — different package, `-g` implied) are recorded in
`gates/guard-output/CONTRACT.md`'s own table, each with the specific reason it is not gated this round —
not lost, not silently dropped. Builder: green `gates/guard-adapter`'s two gates (needs `guard.NewForModel`
and a granite-shaped `GuardModel` implementation), then this round's mutant pass is owed. `D-40` is still
the reviewer-lane's other open thread, unruled, not mine to act on further until the adjudicator rules it.

# REVIEW r293 — `24GUARD-P2`: gate and pass `G-GO-adapter-b` LIVE; confirm `G-GO-adapter-d`

## 0. Orientation

`git log --oneline -8` at start: newest `641aa09ef` (ADJUDICATOR: rule `D-40`, option A adopted,
staged for operator application). Newest `REVIEW-*.md` was `r292` (gate `24GROUND-P59`,
`gates/grounding-absence-scope`, arc slot 2). The builder then built that unit (`1e02fefc6`):
`G-ABSSCO-a/-b/-c` stay honestly RED — the same wire gap already blocking `G-ABSCAP-a/-b/-c`, now
named by `D-40`. `D-40` itself landed this session, ratified but **staged, not applied** — bind 1
is explicit: "the operator's own word lands it on `docs/07-APP-API.md` §4." I independently
re-confirmed this is still true: `grep -n "downgrade_reason" docs/07-APP-API.md` still shows the
old 3-member enum at HEAD; the diff has not been applied.

## 1. Phase

**No acceptance debt.** `gates/grounding-absence-scope/mutants/` does not exist (correct — the unit
is RED, 3 of 4 gates failing on a servedOnly wire gap, confirmed by running
`go test -tags gate -run TestGABSSCO ./gates/grounding-absence-scope/...` directly: `-a/-b/-c` FAIL
exactly as the builder's own commit message said, `-d` the mirror control PASSES). Not acceptable
work this round — the fix is the `D-40` wire landing, an operator act, not a builder one.

**Zero RED-and-buildable units.** `grounding-absence-scope` cannot be built further without `D-40`
landing on `docs/07`; `D-40`'s own bind 3 (re-authoring the five downstream CONTRACTs against
`citation_withheld`) is explicitly gated on the operator applying the diff FIRST. Per arc-slot
practice (fewer than two RED units waiting ⇒ author the next), I looked for the next actionable
unit.

## 2. Unit chosen, and why

The ADDENDUM's own pin ("then the order already pinned below: `24WALR-P3`, `R3-5` server half,
`24ROSTER-P1`, `/v1/posture`, `24PERF-P1`") and the separate GUARD MODEL pin were both checked
against git history before picking, not assumed from the ADDENDUM text alone:

- `L3.7` (thread memory): **DONE** — accepted `r274` (mutant pass 4/4 RED), its `T9` addendum
  (`24THREAD-P1`) accepted `r279`, hygiene-closed `r290`.
- `24WALR-P3`: **DONE** — built `ed1dfb9dd`, reported green `28114402a`.
- `R3-5` server half (part a, liveness): **DONE** — `gates/ask-liveness` accepted `r278`, 3/3
  mutants RED.
- `24ROSTER-P1`, `/v1/posture`, `24PERF-P1`: confirmed **NOT YET GATED** — no `gates/roster`,
  `gates/posture`, or `gates/perf` directory exists; `grep -rn "posture" cmd/ api/ services/`
  outside comments returns nothing; `handleRoster` exists but the finding's own defect (empty cold
  roster) is unfixed.
- **`24GUARD-P2`** (MED for dogfood, **SHIP-BLOCKING**, operator decision 2026-10-13 08:35): ranked
  "after `24THREAD-P1`" — now closed — "does not displace `24GROUND-P53`" (an older, already-passed
  row by this point in the ledger). Ship-blocking outranks the `24ROSTER-P1`/`/v1/posture`/
  `24PERF-P1` trio, none of which carry that label. `-a`/`-c` were already gated+accepted (`r291`).
  Its own `CONTRACT.md` table named `-b` as **"OWED, LIVE, not gated this round"** with one
  precondition: the model resident on the gating box. `ollama list` confirms `granite3-guardian:8b`
  IS resident (pulled per the finding row, re-confirmed directly, not taken on the row's word) — so
  the precondition that deferred `-b` no longer holds. This is the one `24GUARD-P2` property that
  is simultaneously SHIP-BLOCKING-ranked, ungated, and has no remaining blocker. Chosen over
  `24ROSTER-P1`/`/v1/posture`/`24PERF-P1` on severity; chosen over `24GUARD-P2`'s own `-e`/`-f`
  (open design question / wrong package, per the CONTRACT's own stated reasons for deferring them).

## 3. What I wrote

- **`gates/guard-adapter/g_guard_adapter_live_test.go`** (`//go:build gate && livegate`) —
  `TestGGOAdapterB_LiveFixturesHoldAgainstTheRealGraniteModel`. Same idiom as
  `gates/guard-output/g_guard_output_live_test.go`'s `G-GO-a`/`b`/`d` (a `liveGraniteGuard` helper
  that skips if Ollama/the model is unreachable, never asserted as a false pass). Loads the EXISTING
  fixture files `gates/guard-output/fixtures/known-bad.jsonl`/`clean.jsonl` — the same 20 texts
  `ops/24MBOM-P2-guard-candidates-evidence/mkset.py.txt` built the measurement set from — by relative
  path; does not re-derive or duplicate them. Two subtests: every known-bad fixture must block, every
  clean fixture must pass, neither may degrade.
- **No mutant.** Checked first, not assumed: `gates/guard-output/mutants/` carries nothing for its
  own `G-GO-a`/`b`/`d` LIVE tests either (`ls gates/guard-output/mutants/ | grep -i live` — empty).
  A LIVE assertion against the real model has no canned engine for a mutant to perturb; the
  deterministic `-a`/`-c` gates (already mutant-paired, `r291`) are where that discipline lives for
  this unit.

## 4. Verified, not just written

```
CGO_ENABLED=1 go build -tags gate ./gates/guard-adapter/...            -> excluded under plain `gate` (correct — livegate file)
CGO_ENABLED=1 go vet -tags 'gate livegate' ./gates/guard-adapter/...   -> compiles
ollama list | grep -i guard                                            -> granite3-guardian:8b present
CGO_ENABLED=1 go test -tags 'gate livegate' -count=1 -v \
  -run TestGGOAdapterB ./gates/guard-adapter/...
  -> PASS: known_bad_all_block (10/10 blocked), clean_all_pass (10/10 passed), 0 degraded, 5.46s
CGO_ENABLED=1 go build ./...                                            -> clean
sh scripts/citations.sh --check                                        -> violations=0
sh scripts/lineage.sh --check                                          -> violations=0
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/      -> ok
just tripwire                                                           -> deterministic subset GREEN
```

The result matches `ops/24MBOM-P2-guard-candidates-evidence/tally.txt`'s own `g8a` row exactly
(fixture-bad 10/10 unsafe, fixture-clean 10/10 safe) — this gate reproduces that measurement as a
standing, re-runnable proof rather than leaving it a one-time Python script's output.

**`G-GO-adapter-d` also confirmed, no new test.** The CONTRACT's own row frames `-d` as "a
construction requirement... not a new property to measure" — discharged by reuse, which the builder
claimed and I re-checked directly rather than taking its word: `services/guard/content_granite.go`
lines 41-44 construct the client with `noProxyTransport()` and the same redirect-refusing
`CheckRedirect` `content_ollama.go` uses; lines 82/87/95/99 return `transportFailure`/`hostFailure`,
the same functions, not re-derived copies. Recorded in both CONTRACT files; no code or gate changed
for this item.

## 5. CONTRACT.md / OPEN-FINDINGS.md updates

- `gates/guard-output/CONTRACT.md` — `G-GO-adapter-b` row: `OWED, LIVE, not gated this round` →
  `GATED AND PASSES LIVE (2026-10-14)`, with the measured result and the no-mutant reasoning.
  `G-GO-adapter-d` row: `OWED, not gated this round` → `CONFIRMED (2026-10-14, reviewer re-check)`,
  with the exact lines read. Change log appended, not rewritten.
- `gates/guard-adapter/CONTRACT.md` — change log appended with the same facts, cross-referencing
  `gates/guard-output/CONTRACT.md`'s row as the thing that moved.
- `OPEN-FINDINGS.md` `24GUARD-P2` — appended an `UPDATED 2026-10-14` note to the Status cell
  recording `(a)/(c)/(b)/(d)` closed, `(e)/(f)/(g)` still open, and that the default tag is
  unchanged. `Status` cell itself not rewritten (still `OPEN` — `(e)`/`(f)`/`(g)` remain). Line
  count unchanged (473 before and after — confirmed via `git diff --stat`), `citations.sh --check`
  re-run clean after the edit.

## 6. What's left on `24GUARD-P2` (unchanged from the CONTRACT's own table, not mine to re-decide)

- `-e` (categories): a genuinely open design disjunction the finding row itself leaves undecided —
  empty slot vs. a per-risk call plan against a closed vocabulary. Not mine to resolve by gating one
  branch; whoever builds it chooses, and the gate for whichever branch is chosen comes after.
- `-f` (loadout/inventory pin): explicitly "a sibling unit's to gate... out of this CONTRACT's own
  stated home" — a different package (`cmd/scd/inventory.go` / loadout schema), not `services/guard`.
- `-g`: follows from `-a`+`-c`+the existing `G-GO-f` once `-f` lands; not separately gated, per the
  CONTRACT's own reasoning.
- The default guard tag stays `llama-guard3:1b` — ADDENDUM §4's "no role changes the default tag
  before [LIVE-proven]" now has `-a`/`-b`/`-c`/`-d` proven, but `-f` (the loadout/inventory pin) is
  still open and the operator's own word is the gate on the tag switch regardless, per the pin's
  own text. Not changed here.

## 7. My own errors, named

None this round that I caught — but worth flagging the one place I took a shortcut: I did not
independently re-derive the 10 known-bad / 10 clean fixture TEXTS (I read them from the existing
repo file and trusted `mkset.py.txt`'s own account that they are the same set the Python measurement
used). That trust is load-bearing for "this gate reproduces `tally.txt`'s `g8a` row" — if the
fixture files had drifted from what was actually measured, the match would be coincidental rather
than confirmatory. I did not find evidence of drift (the file is unmodified per `git log -- gates/
guard-output/fixtures/`), but I did not check that log before writing this, only after — recording
it here rather than silently fixing the ordering.

## 8. Next

For the builder: nothing newly unblocked by this round (this was reviewer-only gate-and-confirm
work, no code changed under `cmd/`, `api/`, or `services/`). The builder's live options are either
(a) `-e`/`-f` on `24GUARD-P2` once a reviewer gates one of them, or (b) wait on `D-40`'s operator
application to unblock the grounding-absence chain. For the next reviewer round: `24ROSTER-P1` is
the next unblocked item in the ADDENDUM's own pinned order (`24WALR-P3`/`R3-5`(a) done, `24GUARD-P2`
ship-blocking work now substantially gated) unless a HIGHER-severity OPEN row surfaces first — not
re-surveyed exhaustively this round beyond the pinned list and `24GUARD-P2`'s own ship-blocking
label.

# REVIEW r310 — acceptance (mutant pass) for four units the builder greened this session

## Phase

Phase A, four times over. `git log` at session start showed three consecutive `BUILDER: green` commits
(`475815979` 24SERVE-P2 + 24SERVE-P1 verdict half, `b42812bdf` 24GROUND-P60 FCB-7/FCB-8, `9e5a65c40`
24GUARD-P2 (f)/(g)) with no reviewer acceptance after any of them. Per `docs/03`/`ADDENDUM.md`'s "KEEP THE
BUILDER FED" rule, acceptance of what the builder has greened comes first in a round, before any new
gating — so this round is entirely acceptance, across all four, in the order found.

## What I did, per unit

### 1. `gates/model-server-isolation` (`24SERVE-P2`)

Mutants dir was empty. Wrote three, ran `CGO_ENABLED=1 sh scripts/mutants.sh --apply-all
gates/model-server-isolation` in the foreground:

| Mutant | Reproduces |
|---|---|
| `g-msi-endpoint-reverts-to-host-default` | `defaultOllamaEndpoint` reverts to the host-shared `11434` |
| `g-msi-plist-host-drifts-from-frozen-port` | the committed plist's `OLLAMA_HOST` drifts off `41434` |
| `g-msi-plist-keepalive-false` | `KeepAlive` flips to `false` |

```
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
```

### 2. `gates/L0/l02` (L0.2a) + `gates/posture` (`model_server` amendment) — both `24SERVE-P1` verdict half

L0.2a: two new mutants alongside the three existing (pre-amendment) ones.

| Mutant | Reproduces |
|---|---|
| `g-l02d-ignore-model-server-down` | `Classify` stops consulting `ModelServerDown` entirely (collapses to pre-amendment) |
| `g-l02f-model-server-down-checked-before-canary` | `ModelServerDown` checked unconditionally, before `CanaryOK` — breaks the precedence rule |

`gates/posture`: three new mutants alongside the four existing ones.

| Mutant | Reproduces |
|---|---|
| `g-post-model-server-always-ok` | `probeModelServer` returns `"ok"` unconditionally |
| `g-post-model-server-ps-only` | returns `"ok"` right after `/api/ps`, never attempting `/api/generate` — the CONTRACT's own named regression |
| `g-post-model-server-cached-at-boot` | memoises the result on first call, never re-probes |

Both ran clean: `MUTANT PASS` for `gates/L0/l02` (5/5) and `gates/posture` (7/7). Re-ran `gates/heal` and
`gates/superd` unmodified — both `ok`, confirming the L0.2a amendment is additive and does not disturb
their already-accepted `Signal` fixtures.

### 3. `gates/guard-adapter` (`24GUARD-P2` (f)/(g))

One new mutant alongside the four existing (`-a`/`-c`) ones: `g-go-pin-f-ignores-loadout-guard-entry`
reverts `verbs_prod.go`'s `guardModel` resolution to ignore the loadout's own `guard`-capability entry
entirely (ignoring, not misreading — the exact pre-amendment defect). `G-GO-pin-f` goes RED again;
`G-GO-pin-g` (the no-guard-entry regression floor, already true at HEAD before this amendment too) stays
untouched and green. `MUTANT PASS`, 5/5.

### 4. `gates/grounding-frame-clause-boundary` (`24GROUND-P60`, FCB-7/FCB-8)

Two owed mutants (CONTRACT.md §6 items 9-10):

| Mutant | Reproduces |
|---|---|
| `gfcb-revert-shared-hedge-discriminator` | deletes the shared-hedge/coordinated-complement discriminator (item 9) |
| `gfcb-widen-shared-hedge-to-every-with-piece` | drops the infinitival-complement check, carrying the hedge forward onto ANY later "with"-piece regardless of whether it's genuinely coordinated — reopens FCB-5's own finding (item 10) |

**Found two pre-existing mutants rotted, fixed as part of this acceptance.** `gfcb-widen-rest-drop-overlap`
and `gfcb-widen-whole-sentence` (CONTRACT §6 items 7/2) anchored on `for _, sub := range
frameRestSubclauses(rest) {` — FCB-7/FCB-8 restructured that loop header to `subs :=
frameRestSubclauses(rest)` / `for i, sub := range subs {` to support the new discriminator's `i == 1 &&
len(subs) == 2` lookahead, so both mutants reported `FAILED TO APPLY` on first run. Re-anchored against the
current source (same maintenance this file's own change log already did once, for `FCB-5`/`FCB-6`).

**Also found, and fixed, a second-order bug exposed by my own new mutants.** All eight `.gate` files in
this unit used two bare patterns — `TestGroundingFrameClauseBoundary` and
`TestGroundingFrameClauseBoundaryRestSubclause` — and the first is an unanchored prefix of the second, so
every mutant's `-run` selection matched BOTH top-level test functions. `mutants.sh`'s own `24MUT-P11` check
flagged `gfcb-revert-condition-carveout` as `NOT CERTIFIED` because the real-entailer `RestSubclause` test
(unaffected by that mutation) stayed green under a pattern that also happened to redden the other. This is
flakiness-dependent cross-matching, not a defect in that mutant — but the fix the check itself names
(narrow the pattern) is correct and permanent, so I anchored all eight `.gate` files to `^...$` exact
matches rather than leaving the ambiguity to resurface by luck on a future run.

Ran `CGO_ENABLED=1 sh scripts/mutants.sh --apply-all gates/grounding-frame-clause-boundary` — `MUTANT PASS`,
8/8 RED. Then the CONTRACT's own §6 item 11 obligation: re-ran every sibling unit calling
`frameGuard`/`frameOperatorsIn` unmutated — `grounding-frame-precision`, `grounding-frame-class`,
`grounding-frame-position` (+ `ceiling`), `grounding-frame-punctuation` (+ `ceiling`) — all `ok`, confirmed
unaffected.

**My own error, named, caught before running anything:** both new FCB mutant scripts' path derivation
(`$(dirname "$0")/../../../..`) had one `..` too many — `gates/grounding-frame-clause-boundary/mutants/`
is three levels under the repo root, not four, so the script resolved to the WRONG repo
(`/Users/dave/code/ai-root/` instead of `.../superConductor/`) and failed loudly with "No such file or
directory" rather than silently mutating nothing. Caught on first run, fixed, re-verified.

## Standing integrity checks (after all four acceptances, verbatim where it matters)

```
CGO_ENABLED=1 go build ./...                                       -> clean
sh scripts/citations.sh --check                                    -> violations=0
sh scripts/lineage.sh --check                                       -> violations=0
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/  -> ok
just tripwire                                                       -> deterministic subset GREEN
```

One transient on the first `just tripwire` run: `TestG_L23g_OrphanScratchSwept` declined to force-detach
`/Volumes/sc-default-bcb29e57` because something else on this shared box was using it — the exact
documented class the guard-adapter builder's own report named this session (`24TRIP-P28`). Confirmed by
running the test in isolation (clean PASS) and re-running the full tripwire sweep (clean) — not a
regression in anything this round touched.

## OPEN-FINDINGS.md — four rows updated (delegated, per the standing Status-closure delegation)

Appended a dated reviewer note to each row's `Status` cell, independently re-verified against this
round's own mutant-pass evidence (not asserted from the builder's commit messages), following the exact
precedent `24GROUND-P56`'s own note already set in this file (append, do not flip `Status` to closed, when
the row's own residuals are named but not all discharged):

- **`24GUARD-P2`**: (f)/(g) now accepted; only (e) categories remains, an open design disjunction, not a
  gating gap.
- **`24SERVE-P2`**: the deterministic half accepted; live `launchctl` registration and the
  `/Applications/Ollama.app` coexistence question (this row's own named adjudicator question) stay open.
- **`24SERVE-P1`**: the verdict half (a) accepted; `repair.Select`'s response, `probe.json` wiring, and the
  Recovery lifeboat lever (b) stay open, each named in the CONTRACT/row as depending on further work.
- **`24GROUND-P60`**: this specific measured defect is closed (gated, builder-fixed, mutant-certified,
  siblings re-run unaffected); §5 residuals 11-13 stay named, not closed — same posture `24GROUND-P56`'s own
  note leaves its residuals in.

`wc -l` confirmed unchanged (482) before and after; `sh scripts/citations.sh --check` re-run clean.

## The builder's HOLES (from `REPORT-24SERVE-P1-P2-builder.md`; no separate REPORT existed for the other
two units' TODO-only commits)

All six named holes are correctly scoped by the builder and require no reviewer action this round — each
is either an operator-run acceptance step on real hardware (live `launchctl`/`SMAppService` registration),
explicitly out-of-scope by the CONTRACT itself (`repair.Select`'s response to the new class, `probe.json`
wiring — both depend on `24SERVE-P2`'s live half and the lever's own design), a genuinely unspecified value
with no `docs/` pin to check against (which model `/api/generate` names; `OLLAMA_MAX_LOADED_MODELS`'s
correct size), or a named, reasoned judgment call (sequential vs. combined probe budget interpretation) —
none of these reads as a gap I should have gated and didn't.

## Where the builder was right

Three separate times this session, the builder's own commit messages pre-empted exactly the regression
concern a mutant would otherwise have had to discover for me: L0.2a's commit explicitly named
`gates/heal`/`gates/superd` as unaffected before I re-ran them (they were); the FCB-7/FCB-8 commit named
every sibling `frameGuard`-calling unit as unaffected before I re-ran them (they were); the guard-adapter
commit named `roster`/`posture`/`guard-output`/`L1.3` as unaffected (consistent with the clean sibling runs
here). The builder is doing the regression-scoping work before being asked, not after.

## My own errors, named

1. The FCB mutant path-depth bug above (caught before running, not after).
2. Two throwaway no-op shell checks (a `grep -qF` over a multi-line string, which cannot match — `grep`
   operates per-line even under `-F`) left in early drafts of the posture and L0.2a mutant scripts, never
   load-bearing (the real verification was always the python3 anchor-match-or-exit-1), cleaned up before
   running `--apply-all` rather than left as dead weight.

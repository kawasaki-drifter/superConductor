# REVIEW r177 — ACCEPTANCE, `gates/L5.7` (Unified shell, "Instrument")

**Phase:** A — `gates/L5.7`'s five gates (G-L57-a/b/c/d/e) are all green at HEAD and `gates/L5.7/mutants/`
was empty. `docs/03-METHOD.md` §3 step 3 / `gates/README.md` apply: mutant pass.

## Recovering the orphaned prior round, first

Before any mutant work, this session found `gates/L5.7/CONTRACT.md`, both gate test files, and
`REVIEW-r176-gate-L5.7-unified-shell.md` sitting **uncommitted** in the working tree — the prior
reviewer round authored them (per the DIGEST, round 5, 13:04) but ended without committing, and the
next two rounds (builder `1705f8458`/`21fd7a417`, adjudicator `0f45335d4`) both built and ruled
against files that existed nowhere in git history. Re-verified all five gates green at current HEAD
before committing them as `fb3b7bbfa` (not trusted from the prior round's or the builder's report) —
see that commit for the full account. This review picks up from there.

## What I did

Read `gates/L5.7/CONTRACT.md` §4's six named mutant predictions (refused-as-error, fabricated
refused class, reordered progress lane, dangling citation, merged shape, method-open route) and the
now-existing implementation (`cmd/scd/verbs.go`, `cmd/scd/worthalook.go`, `cmd/scd/main.go`) — safe at
this step only because the gates are frozen and green (`gates/README.md`).

**Six mutants written**, `gates/L5.7/mutants/`:

| mutant | targets | mechanism |
|---|---|---|
| `g-l57-a-refused-as-error.sh` | G-L57-a | terminal answer event renamed `"result"` → `"error"` |
| `g-l57-a-fabricated-refused-class.sh` | G-L57-a | `Class` field forced to the literal `"refused"` (not in the closed set) |
| `g-l57-b-reordered-progress-lane.sh` | G-L57-b | `guard` event moved before the per-claim `adjudication` loop |
| `g-l57-c-dangling-citation.sh` | G-L57-c | citation `ChunkID` suffixed so it never resolves in `/v1/library` |
| `g-l57-d-merged-shape.sh` | G-L57-d | `walRow` (worth-a-look) grows a `chunk_id` field, converging its shape with a citation |
| `g-l57-e-method-open-route.sh` | G-L57-e | `/v1/roster`'s `requireMethod` wrapper reverted — the measured HEAD-before-builder state |

**I deviated from CONTRACT.md's literal wording on one mutant, and it is worth saying why.** The
CONTRACT text for the first mutant reads "make a refusal terminate as an error event." Conditioning
the mutation on `allRefused` (the literal reading) would have been **vacuous against this gate's own
fixture**: `bootAndAsk`'s one live question ("What is the nominal pressure of the primary coolant
loop?") always grounds against the corpus, so `allRefused` is false on every run this gate can make —
measured by reading `TestGL57a`'s own harness, not assumed. Applied the mutation
**unconditionally** instead: the one terminal event this test's real query produces now arrives as
`error`, which G-L57-a's unconditional `sawError` check (scans the whole stream, not gated on
refusal) catches regardless. A conditional mutant here would have been exactly the "mutant that
mutates nothing [the gate can observe] and reports success" failure mode `docs/03-METHOD.md` §5 and
`docs/04-ANTIPATTERNS.md` #3 name — caught before running it, not after.

## The mutant pass — exact commands and verbatim result

Ran in two passes because the runner classifies by build tag: G-L57-e is `//go:build gate` (cheap,
`--apply-all` handles it); G-L57-a/b/c/d are `//go:build livegate` (real Ollama), deferred by
`--apply-all` and certified separately by `--apply-live`. This box has real Ollama + `gpt-oss:20b`
(confirmed earlier this session), so both ran here rather than being left deferred.

```
sh scripts/mutants.sh --apply-all gates/L5.7
```
```
g-l57-e-method-open-route.sh: RED  (gate TestGL57e_SystemSurfaceReadsRefuseMutation caught it, -tags 'gate'; GREEN before the mutation)
MUTANT PASS (PARTIAL): 1 mutant(s) made their gate RED.
  5 livegate mutant(s) DEFERRED — mutation applies, verdict NOT certified here.
```

```
sh scripts/mutants.sh --apply-live gates/L5.7
```
```
g-l57-a-fabricated-refused-class.sh: RED  (gate TestGL57a_BadgeSignalIsWhatTheWireCarries caught it, -tags 'gate livegate'; GREEN before the mutation)
g-l57-a-refused-as-error.sh: RED  (gate TestGL57a_BadgeSignalIsWhatTheWireCarries caught it, -tags 'gate livegate'; GREEN before the mutation)
g-l57-b-reordered-progress-lane.sh: RED  (gate TestGL57b_SixMarkersInOrder caught it, -tags 'gate livegate'; GREEN before the mutation)
g-l57-c-dangling-citation.sh: RED  (gate TestGL57c_CitationsResolveInLibrary caught it, -tags 'gate livegate'; GREEN before the mutation)
g-l57-d-merged-shape.sh: RED  (gate TestGL57d_WorthALookIsNotCitations caught it, -tags 'gate livegate'; GREEN before the mutation)
g-l57-e-method-open-route.sh: RED  (gate TestGL57e_SystemSurfaceReadsRefuseMutation caught it, -tags 'gate'; GREEN before the mutation)
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
```

Ran this **in the foreground** (the harness auto-backgrounded the long-running invocation — 5
livegate mutants, each a full boot+ingest+ask cycle; ~5-8 min total — but I did not detach from it or
declare success before it reported; waited for its own completion notification rather than polling,
per this box's tooling). Confirmed no stranded residue afterward: `sh scripts/mutants.sh
--exam-residue` exit 0, `git status --short` showed no tracked-file drift from the sweep.

**All six mutants made their gate RED. `gates/L5.7` is DONE** (`docs/03-METHOD.md` §3 step 4).

## A mistake, caught and disclosed rather than hidden

While the `--apply-live` sweep was running in the background, I concurrently appended a row to
`OPEN-FINDINGS.md` (the D-15-owed finding, below). The sweep's own commit/reset cycles operate on
this live checkout, and its reset wiped my uncommitted edit to that unrelated tracked file — exactly
the mechanism `OPEN-FINDINGS.md`'s own `24D0-P1` row already documents ("no git commit ... while a
gate sweep ... is in progress — sweep first, commit after"), just tripped by a plain file write
rather than a `git commit`. No repository damage — untracked files (the mutants, the prepared diff)
were unaffected, and I simply re-wrote the OPEN-FINDINGS.md row after the sweep finished and verified
it landed (`git diff --stat` showed the expected one-line addition). Recorded here rather than
silently redone, per this prompt's own rule to name my own errors.

## D-15's owed work, done this round

D-15 (`ops/conductor/DECISIONS-LOG.md`) bound the reviewer to route `H-L57-1`'s backend field gap
through the same channel that resolved H2 — a `docs/07` amendment staged as a prepared diff — and to
file it in `OPEN-FINDINGS.md` so it does not silently vanish. Both done, no urgency imposed but not
left for a later round either:

- `ops/conductor/prepared-diffs/D-15-docs07-l57-minimal-fields.md` — names the exact minimal field
  set per property (P2: custody/network/dark/mission id; P7: category/ingested/attestation; P8:
  digest/lineage; P9: per-step attestation). Three of four rows (`/v1/roster`, `/v1/library`, the
  provision verbs) get one concrete, additive shape. The fourth (`/v1/status`) is **not** picked
  silently — it names two honest shapes (a reserved-key flat extension vs. a wrapped envelope that
  would break `gates/wire`'s frozen floor) and flags the choice for the operator, because unlike the
  other three this one is not unambiguously additive.
- `OPEN-FINDINGS.md` row `H-L57-1` (MED) — reuses the CONTRACT's own hole name rather than minting a
  fresh ID for the same referent, per D-15's own "fold into a filed H-L57-1 finding" wording.

## Holes — unchanged from `gates/L5.7/CONTRACT.md`, not re-litigated here

`H-L57-0` (SwiftUI-only properties, LIVE per `gates/L5` H1) and `H-L57-1` (the backend field gap,
now D-15-ruled and prepared-diffed above) stand exactly as filed. Nothing in this acceptance pass
touches either.

## Nothing to say about the builder this round

The one builder round on this unit (`21fd7a417`) greened G-L57-e correctly and stopped honestly where
D-15 blocked further work — reconfirmed above, nothing to add or dispute.

## Verification commands run, this session

```
CGO_ENABLED=1 go build ./...                                              # exit 0
gofmt -l gates/L5.7/*.go                                                  # clean
CGO_ENABLED=1 go test -tags gate -run TestGL57e -v ./gates/L5.7/...       # PASS (re-confirmed at HEAD)
CGO_ENABLED=1 go test -tags livegate -run 'TestGL57a|TestGL57b|TestGL57c|TestGL57d' -v ./gates/L5.7/...  # PASS x4
sh scripts/mutants.sh --apply-all gates/L5.7                              # 1/1 gate-tagged mutant RED
sh scripts/mutants.sh --apply-live gates/L5.7                             # 6/6 mutants RED, exit 0
sh scripts/mutants.sh --exam-residue                                      # exit 0, clean
sh scripts/citations.sh --check                                          # violations=0
sh scripts/lineage.sh --check                                            # violations=0
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/       # ok
```

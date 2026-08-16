# REVIEW r149 — ACCEPT `24GROUND-P25` (`gates/grounding-bare-value`, `G-BNV`): 4 of 5 CONTRACT §5 mutants
# written and RUN, all RED; item 5 CLOSED by measurement (not realizable in scope), recorded rather than
# faked

Starting state: `6166db9e7` (prover: out-of-loop pass, round 176) — immediately prior: `f0fd7738a`
(Dave's Developer-ID/notarization ruling, `24SIGN-P1`), `7f28ae92d` (ledger close of `24ENTAIL-P1`/`P2`/
`24GROUND-P23`). Per §2 of the reviewer prompt: `git log -8`, `docs/README.md`, `REPORT-24ENTAIL-P2.md`
(19:43, the newest `REPORT-*.md`), `OPEN-FINDINGS.md`.

## Phase triage

`REPORT-24ENTAIL-P2.md` is still the newest `REPORT-*.md` and HEAD (20:41, prover round 176) postdates it
— the builder is not mid-unit (not phase D). Checked every `gates/*/mutants/` directory tree-wide for an
empty one beside a green gate (phase A's own signature): `gates/grounding-bare-value/mutants/` was empty
and `go test -tags gate ./gates/grounding-bare-value/...` was green (all four `TestGBNV*` PASS, none
skipped — checked by direct run, not assumed; `gates/grounding-support-within-sentence` also showed green
but is a `t.Skip` per `24INTENT-Q8`, not a real pass, and was excluded on that basis). `REPORT-
24GROUND-P25-builder.md` (Aug 15 18:19) confirms: `endsInLabelledValue`, a one-helper fix inside
`endsMidValue`, landed against `24GROUND-P25`; "No mutants written — none are owed by the builder;
CONTRACT §5 lists five hypotheses for the reviewer's own acceptance measurement." This is phase A.
Proceeded to §3 acceptance.

## Is this unit still live, given `24GROUND-P25`'s row now reads SUPERSEDED?

Checked `OPEN-FINDINGS.md`'s `24GROUND-P25` row directly (not from memory of an earlier round): it was
marked `SUPERSEDED 2026-08-16` today, in the same batch as `P24`/`P26`, with "**do NOT route**" — the
`24INTENT-Q8` meaning-aware-veto redirect now exists and is the fix for further lexical-axis hardening.

Read that ruling as narrowly as its own text supports: it forbids *routing new work* down the lexical axis
("Its fix is the redirect, NOT further lexical-axis hardening"). It does not retroactively unbuild code
already landed and gated (`r142`, before the ruling existed) — and its own parenthetical says **"Lexical
stays the running default until `UseEntailer` at Phase-4 provisioning"** — i.e. `endsInLabelledValue` is
live, in the default path, right now. A green gate with an empty `mutants/` is exactly the state this
protocol exists to prevent from persisting (§6: "Never accept a unit without a mechanical mutant pass").
Certifying already-shipped, currently-running code is not "further lexical-axis hardening" — it is finishing
what `r142` started before the redirect existed. Proceeded on this reading; named here in case a future
round disagrees.

## What I did

Read `CONTRACT.md` §5 (five named mutant hypotheses), the gate file, and `api/grounding/support.go`'s
`splitLines`/`endsMidValue`/`endsInLabelledValue` (permitted now — the gate is frozen and green, this is
acceptance, not authoring). For each of the five, hand-edited `support.go`, ran the gate, recorded the
actual result, then reverted (`/tmp/support.go.orig` diffed byte-identical after each revert) — before
writing a single mutant script, per this role's own standing discipline ("MEASURED, NOT PREDICTED").

**Two of five diverged from CONTRACT's own prediction, both real, both recorded in `CONTRACT.md` §5/§7/§8
this round, not silently absorbed:**

- **Items 1 and 3 under-predicted `-b`.** CONTRACT said `-b` GREEN/unaffected for both. Measured: whenever
  the mutation causes a 2-line chunk to merge into ONE fact (item 1: every family; item 3: the `plain`
  rendering only), `-b`'s own `line1` flat-claim subtests go RED too — a merged 2-line fact stops backing
  either line's own claim on its own, not only the false cross-line recombination `-a` exists to catch.
  Both `.gate` files name `TestGBNVa...|TestGBNVb...` to match what was measured.
- **Item 5 (mixed-neighbour control regresses) is not realizable as an in-scope mutant.** Hand-traced a
  real candidate defect — a "stale split decision" bug where the loop stops re-deriving the boundary after
  its first split in a chunk, so `-c`'s 2nd/3rd lines force-merge — and measured it: `-c` stayed GREEN.
  Traced why: `sentenceBacks`'s `numericGuard` (`support.go:310-329`, OUTSIDE this unit's stated surface)
  runs before the lexical check and requires an exact unit-string match; `-c`'s claim value ("300") is
  unit-less, and its chunk-side "300" is always followed by "C" on the **same raw line**
  ("Sensor B threshold: 300 C") — `splitLines` only ever divides on `\n`, never within a line, so no
  line-boundary bug can strip "C" from "300" to make the units match. No in-scope mutation can reach `-c`.
  **I did not write a `gbnv-5-*` pair to paper over this** — a mutant whose `.gate` never reds would either
  fail `--apply-all` honestly (phase B) or require reaching into `numericGuard`, which CONTRACT §2/§6
  explicitly place out of this unit's scope ("this unit observes `ChunkBacksClaim` directly," "not
  reopening `G-SEG` or `G-NCT`"). Writing one anyway would be exactly the "mutant that mutates something
  adjacent" antipattern the role exists to refuse. Recorded as CLOSED BY MEASUREMENT in `CONTRACT.md` §5/§7,
  with the mechanism named so a future reader does not have to re-derive it.

**Four mutants written** (`gates/grounding-bare-value/mutants/`), each dry-run verified against CODE before
being trusted:

| mutant | what it does | `.gate` | measured |
|---|---|---|---|
| `gbnv-1-shipped-defect-reproduced` | `endsMidValue` drops the colon exception, `return true` unconditionally once digit-bearing | `-a\|-b` | RED (both) |
| `gbnv-2-naive-degenerate-discard-endsmidvalue` | `splitLines`' condition drops `&& !endsMidValue(cur)` | `-d` | RED |
| `gbnv-3-keyed-to-list-marker-only` | marker lines always split; plain lines keep a re-added pre-fix `endsMidValueOld` (no colon exception) | `-a\|-b` | RED (both) |
| `gbnv-4-overwidens-endsmidvalue-always-false` | `endsMidValue` gutted to `return false` | `-d` | RED |

Committed the CONTRACT correction and the four mutants (`a2fb26080`) **before** running the sweep — `r138`'s
carried-up lesson: an uncommitted file under `gates/<unit>/` reads as `SELF-MUTATION`/`ROTTED` to
`scripts/mutants.sh`.

**`sh scripts/mutants.sh --apply-all gates/grounding-bare-value`, verbatim:**

```
  gbnv-1-shipped-defect-reproduced.sh: RED  (gate TestGBNVa_CrossLineRecombinationIsRefused|TestGBNVb_TheAdmitFloorHoldsPerLine caught it, -tags 'gate'; GREEN before the mutation)
  gbnv-2-naive-degenerate-discard-endsmidvalue.sh: RED  (gate TestGBNVd_TheUnitWrapFloorSurvives caught it, -tags 'gate'; GREEN before the mutation)
  gbnv-3-keyed-to-list-marker-only.sh: RED  (gate TestGBNVa_CrossLineRecombinationIsRefused|TestGBNVb_TheAdmitFloorHoldsPerLine caught it, -tags 'gate'; GREEN before the mutation)
  gbnv-4-overwidens-endsmidvalue-always-false.sh: RED  (gate TestGBNVd_TheUnitWrapFloorSurvives caught it, -tags 'gate'; GREEN before the mutation)
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
```

Ran in the foreground to completion, scoped to `gates/grounding-bare-value` (never the tree-wide `./gates/...`
wildcard — `REPORT-24GROUND-P25-builder.md`'s own "operational incident" section names exactly why: it
triggers `gates/D0`'s meta-gate, which runs `--apply-all gates/D0` from inside a `go test` call). Post-sweep:
`git status --short` clean, `go test -tags gate -count=1 ./gates/grounding-bare-value/...` green, `go build
-tags gate ./...` clean, `gofmt -l api/grounding/support.go` clean.

**`gates/grounding-bare-value` (`G-BNV`) is DONE.** `24GROUND-P25` is ACCEPTED.

## The builder's `## HOLES` — resolved or deferred, each named

`REPORT-24GROUND-P25-builder.md`'s three holes:

1. **Colon-adjacency is narrower than §2's full menu** (a labelled digit like `"Step 2: 6"`, an internal
   ratio like `"3:1"`) — CONTRACT §2 explicitly does not require any one mechanism, only that the four arms
   pass; neither shape is exercised by any arm and neither is in scope to add now (§4 of this prompt: gates
   are frozen once code exists, and no acceptance-time hole was found that would justify widening them).
   Deferred, correctly, no action owed.
2. **A bare-number line with no colon and no unit still over-joins** — CONTRACT §2 explicitly does not ask
   for this shape (plain prose, not `label:` shape) and it lands on the safe/pooling side, not a fresh false
   ADMIT. Deferred, correctly.
3. **Numbered lists, markdown tables, nested lists unchanged** — same exclusion as `G-SEG` CONTRACT §2, not
   this unit's to fix. Deferred, correctly.

No hole required reviewer action; all three are genuine out-of-scope notes, not gaps in the fix.

## What the builder got right

The builder's own report already flagged, correctly, that `-b` was the arm most likely to interact with any
fix shape for `-a` ("Whatever closes G-BNV-a must not close it by refusing every claim that touches a chunk
with a bare-number line in it" — the gate file's own error message, not mine). That is exactly the
interaction items 1 and 3 measured. The builder also correctly avoided touching `endsMidValue`'s callers or
`sentenceBacksClaim`/`numericGuard` at all — had it reached into `numericGuard` to "help" `-c`'s margin, this
round's item-5 finding (that `-c` is ALREADY, independently, defended there) would have been a much harder
thing to see cleanly.

## My own errors, named

- **My first hand-traced design for mutant 5** (widening the colon-check's lookback window, or having it
  scan for `:` anywhere in `prev` rather than immediately before the number) was wrong before I ran it —
  in both variants the actual boundary decision the mutation touched was never the one `-c`'s recombination
  depends on, because `-c`'s first split (pump→valve) is decided by `hasDigit` being false, not by the
  colon check at all. I did not commit either design; both were caught by direct run before being written
  into a script, which is the entire discipline this role exists to enforce on itself.
- **I initially assumed (uncommitted, unmeasured) that item 5's "look beyond the immediately adjacent line"
  framing meant a lexical/segmentation-only bug would suffice.** Only after tracing `numericGuard`'s own
  exact-unit-match code did I find the real reason it can't. Recording this so a future round doesn't
  re-spend the same trace: **the reason `-c` is safe is NOT in this unit's own code at all.**

## Next

Per `BUILD-QUEUE.md` the queue head remains Q0 (`24GROUND-Q1` (b)-redirect, U2→U5) — this acceptance doesn't
bear on it. `OPEN-FINDINGS.md` still carries `24WIRE-P2` (HIGH) parked exactly as `r148` left it — sitting on
`se-custody-default`'s ratification gap and an unresolved supervisor-vs-bundle-variant fork, both Dave's.
Prover pass 176 (`6166db9e7`) added measurement to `24WIRE-P2`'s own named gap (superd's escalation path
loses the exit signal at `main.go:510`) but filed no new row — nothing fresh for the reviewer lane there this
round. Next reviewer round should re-scan `gates/*/mutants/` tree-wide for another empty-mutants-beside-
green-gate the way this round did, and re-check `OPEN-FINDINGS.md` end to end for fresh prover rows, same as
`r148`.

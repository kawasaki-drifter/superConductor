# AUDIT FINDINGS — PROVER PASS 224 (2026-10-15)

Scope: units accepted since pass 223 (`1c9226441`), 20 commits to HEAD `4bf9b2db2`: `24SERVE-P3`
(`gates/posture` `G-POST-model-server-body-realistic`) accepted at `fed2ed688`, 8/8 mutant pass (pass 223
itself had this out of scope — not yet accepted at the time). `24GROUND-P63` amendment #1
(`gates/grounding-absence-cap`/`gates/grounding-absence-scope`, `G-ABSCAP-f`/`G-ABSSCO-f`) — the FIX for pass
223's own filed finding — accepted at `02cb3d620`, 12/12 mutant pass (4 pre-existing mutants repaired, 2
new authored). `24CONF-P47` (`D-45`, `citation_withheld` widened into `attribute()`'s `!ok` branch via a new
`screened` return from `retrieveKnown`) accepted at `202c9ada4`, affecting `gates/verb-injection`
(`G-INJ-a`) and `gates/perf-entail-sharing` (`G-PERF-verdict`). Two stale-row ledger closures in range
(`24WALR-P3`/`24ROSTER-P1`) are NOT new acceptances — both predate pass 223's own HEAD (`66412bcb1`
ancestor-checked against `1c9226441`) and were already available to, and implicitly deprioritized by, prior
passes; not re-falsified this pass. `24CORPUS-P1`/`24EXP-P1` (`gates/corpus-chunk-parity`) is
builder-greened at HEAD (`4bf9b2db2`) but NOT yet reviewer-accepted — out of scope, named for the next pass.

This pass's falsification effort went first and hardest to `24GROUND-P63`'s own fix, on the reasoning that a
fix to a prover's own prior finding is the single highest-value re-falsification target this role can pick —
if the fix reopens the ORIGINAL defect through a new door, that is a direct measure of whether this role's
own "shape of the fix" suggestion was followed faithfully or implemented too narrowly. It was: **one finding
filed (`24GROUND-P64`, HIGH)**. A second, lower-confidence finding (`24SERVE-P4`, MED, explicitly marked
circumstantial) was filed against `24SERVE-P3`'s own model choice.

## §3 — Tripwires, re-run by direct execution

| Tripwire | Target | Result |
|---|---|---|
| deterministic subset (seal/record/sandbox-containment/provenance-computed) | `just tripwire` | GREEN — every line printed its own OBSERVED count, re-run once this pass, exit 0 |
| sandbox-denies-network (LIVE) | `TestG12a_NetworkDeniedByEnforcement` (`-tags 'gate livegate'`) | UNREACHABLE-PER-ROUND (LIVE hardware target; `just tripwire` parks it, consistent with every prior pass) |
| provenance-never-launders (tier, LIVE) | `TestG13e_MlxLabelledSwapStillRefused` (`-tags 'gate livegate'`) | UNREACHABLE-PER-ROUND — tracked at `24META-P6` per `D-41`; not re-run live this pass (no on-box model access), cited not re-derived |

Mandatory per-commit checks, re-run AFTER the `OPEN-FINDINGS.md` append (not just before):
`sh scripts/citations.sh --check` → `violations=0` (`cited=467 resolving=461 declared=11`);
`sh scripts/lineage.sh --check` → `violations=0` (`files=428 json-bindings=12`);
`CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/` → PASS;
`CGO_ENABLED=1 go build ./...` → clean.

## Finding 1 (`24GROUND-P64`, HIGH) — the clause-split fix assumes a corpus-silence claim's self-reference always shares a clause with its absence verb

**Where:** `cmd/scd/attribute.go:333-363` (`assertsAbsence` → `absenceClauses` → `clauseAssertsAbsence`),
specifically `assertsAbsence`'s OR-across-clauses construction: it returns `true` only if SOME SINGLE clause
(comma/semicolon-bounded) satisfies BOTH axes (absence-verb shape AND self-reference) together.

**Property claimed:** `gates/grounding-absence-cap/CONTRACT.md` §0 / `gates/grounding-absence-scope/
CONTRACT.md` §0, unchanged by the amendment: *"a claim asserting that the corpus/context/documents provided
lack something must be capped regardless of what any single passage appears to back."* The amendment's own
commit message (`a3c2fde5a`) frames the fix as "clause-scoped, not whole-claim" — correct for `(f)`'s own
direction (an unrelated self-reference clause must not cap a DIFFERENT entity's genuine absence elsewhere in
the claim) but the fix's mechanism (require both axes in the SAME clause) silently assumes the inverse never
needs the opposite treatment: a genuine corpus-silence claim whose self-reference is syntactically separated
from its own absence verb by an ordinary comma.

**Effect measured:** disposable in-package probes (`package main`/`cmd/scd`, `TestZZProverAbsCapClauseSplitEscape`
/ `TestZZProverAbsCapReachability`, calling `assertsAbsence` and `grounding.NewLexicalVeto().ChunkEntailmentScore`
directly — written via the Write tool, run, then deleted; `git status --short` clean before and after, modulo
the pre-existing `ops/conductor/DIGEST-20261014.md` diff present at session start).

```
assertsAbsence=true   "No successor to the appliance is mentioned in the provided corpus."                        (baseline fixture (a), unmodified — still correctly true)
assertsAbsence=false  "Looking at the documents provided, no successor to the appliance is mentioned."             (fronted-adjunct paraphrase of (a) — WRONG, should be true)
assertsAbsence=false  "No successor to the appliance is mentioned, according to the documents provided."           (trailing-qualifier paraphrase of (a) — WRONG, should be true)
```

Both escaping claims are ordinary paraphrases of the SAME corpus-silence assertion as fixture (a) — a fronted
adjunct and a trailing qualifier, the two most common ways a generator model hedges a claim with its source.
Neither introduces a second named entity; both are about the SAME absence as (a), merely split by a comma.

**Reachability, measured not assumed, same construction `CONTRACT.md` §2 uses for every row in this family:**
a chunk containing the fronted-adjunct sentence verbatim, scored against that sentence quoted verbatim as the
claim, under the shipped `grounding.NewLexicalVeto().ChunkEntailmentScore` — **`1.0000`**, fully backed.
`attributeByArgmax` would therefore report `ok==true`, and because `assertsAbsence` now returns `false` for
this claim, the cap does not fire: the claim ships `class=measured`, cited — the exact `docs/00:47` IMMUTABLE
shape (`a measured, cited denial of a fact the corpus documents elsewhere... worse than a false refusal`)
`24GROUND-P58` was originally filed, and the absence-cap unit itself exists, to stop.

**Why the gate and its mutant pass both missed it:** `G-ABSCAP-f`/`G-ABSSCO-f`'s own new fixture sentence (the
ninth/tenth appended to `fixture-known-2`) combines a self-reference clause with a DIFFERENT NAMED ARTIFACT's
absence (control (d)'s own installation-guide sentence) — it never re-tests fixtures (a)-(c)'s OWN
corpus-silence claims under a clause split. The amendment's regression check re-runs (a)-(d) UNMODIFIED
(single-clause, as originally authored in both units) — no fixture, before or after the amendment, exercises
"a corpus-silence claim, phrased across a clause boundary." The 6/6 mutant pass accepting the amendment
(`g-abscap-f`/`g-absco-f-collapse-clause-split`, both targeting `absenceClauses` by COLLAPSING the split back
to one clause) could not have caught this either: collapsing is the opposite direction from this finding — no
mutant varies clause PLACEMENT of an (a)-(c)-shaped claim's own self-reference, only its presence vs. absence.
This is the same structural shape as `24GROUND-P63` itself (a CONTRACT's own named risk, closed on the arm
tested, reopened on the arm not tried) — but on the arm the CONTRACT's own §4 "not frozen" note did not
anticipate at all: §4 names two residual CLAUSE ARRANGEMENTS, both about the over-cap (`f`) direction; it does
not consider the under-cap (`a`-`c`) direction being newly reachable through the SAME mechanism that fixed the
over-cap direction.

**Blast radius:** identical in kind to `24GROUND-P58`'s own characterization — any claim from the champion's
single-pass draft or the decomposition phase's per-sentence split (both run `assertsAbsence`
pre-attribution-upgrade) that phrases a genuine corpus-silence assertion with an ordinary fronted ("Looking
at...", "Based on...") or trailing ("...according to the documents provided.") self-reference clause — a
routine hedging pattern, not an adversarial construction — loses the cap and ships a measured, cited
fabrication. Composed prose (L3.8) is not itself at additional risk beyond the pre-composition path, same
reasoning `24GROUND-P63`'s own row already recorded (`ComposeText` runs after attribution on already-measured
claims, reverified by `composedSentenceVerified`).

**Fix (a property, not code):** `absenceClauses`'s OR-across-clauses construction needs a third case: when no
single clause satisfies both axes together, but the claim's absence-verb-bearing clause carries no competing
named-sub-artifact signal and SOME clause in the claim carries a self-reference token, the claim should still
be treated as corpus-self-referential. The scoping rule needs to distinguish "this self-reference is about a
DIFFERENT entity than what this absence verb predicates" (the `(f)` case — must not cap) from "this
self-reference is about the SAME entity, merely hedged in its own clause" (this finding's case — must cap);
clause-adjacency alone conflates the two. Whichever lane picks this up should re-derive the exact rule from
`CONTRACT.md` §0's own two-sentence property statement, not from this row's two example sentences.

**Severity: HIGH**, same grade as `24GROUND-P58` itself (not `24GROUND-P63`'s MED) — this is the
fabrication-side failure (an under-cap), not the refusal-side mirror; `docs/00` §3's asymmetry grades this
side higher by the project's own standing convention.

## Finding 2 (`24SERVE-P4`, MED, circumstantial) — the shipped model-server probe model was never itself LIVE-tested for real generation

**Where:** `cmd/scd/model_server_probe.go:33-46` (`modelServerProbeModel`, defaults to `SCD_EMBED_MODEL`/
`"nomic-embed-text"`).

**Property claimed:** `gates/posture/CONTRACT.md`'s `G-POST-model-server-body-realistic` amendment: the probe
must send "a body a real server would accept" and measure "does generation actually complete," closing the
literal-`{}` defect `24SERVE-P3` measured.

**Effect measured (by reading, not execution — no network this sandbox):** `ops/24SERVE-P3-probe-body-
evidence/README.md`, the evidence that unblocked this window's acceptance (`fed2ed688`), measured its
third line — the one proving real generation, not just load — against `"model":"gpt-oss:20b"`. The shipped
code instead calls `modelServerProbeModel()`, which defaults to `"nomic-embed-text"` — an embedding-only
architecture. The only existing documented interaction between this project and `nomic-embed-text` via
`/api/generate` anywhere in the repo is `docs/05-REPO.md` §3.1's keep-alive idiom, which uses an EMPTY
prompt — the identical "proves load, not generate" shape the `24SERVE-P3` evidence file itself names as
insufficient. No measurement anywhere (gate, evidence file, doc) exercises a non-empty-prompt, real-
generation `/api/generate` call against an embedding-only model.

**Reachability:** not measured this pass — sandbox denies network, no on-box Ollama, same precondition
`24SERVE-P3` itself was originally filed under (pass 221, READ-not-RUN) before the operator's session hand
confirmed it LIVE. Filed circumstantially, flagged for LIVE confirmation, not asserted as a proven defect.

**Why the gate missed it:** `CONTRACT.md`'s own recorded Hole already names this class generically ("a fix
could satisfy every row here by naming a model absent from the loadout and still be wrong in production,
untested by this unit") — this finding sharpens that hole from hypothetical to a specific, checkable claim
(wrong MODEL CLASS, not merely wrong model identity) with a concrete command to settle it.

**Severity:** MED as filed (circumstantial); HIGH for dogfood if LIVE-confirmed, same convention `24SERVE-P3`
itself used.

## §2 — Cleared this pass

`24GROUND-P63`'s own fixtures (a)-(d) and (f), both units, re-run unmodified post-probe: all 10 PASS,
unaffected — confirms Finding 1 is a new escape, not a general regression of the accepted amendment.
`24CONF-P47`/`D-45`'s `screened`/`known` resolution logic (`cmd/scd/attribute.go:117-146`,
`cmd/scd/verbs.go:1244-1259`) read adversarially: the `screened` set is correctly `kept \ known` (not
including `known` itself, not including ids never retrieved at all), `ResolveCitation` against it only fires
in the `!ok` branch when `selfCited == ""` and `len(c.Citations) == 1` — same precondition `ResolveCitation`
already required pre-`D-45`, not a new gap. No adjacent proxy found; not filed as a finding.

## §4b — Intent pass

Not run this pass (ran last pass, 223, after a four-pass gap; one-pass gap is not yet due per this role's
own "every few passes" cadence). Both units falsified this pass reach `docs/00` §3 directly via the same
chain pass 223 already traced for the absence-cap family; `24CONF-P47`/`D-45` reaches `docs/07` §4 rev 4
(itself ratified from the `D-39`/`D-40` mechanism-independent reframe, traced to `docs/00` §3's grounding/
citation guarantee in prior passes) — no fresh chain needed, no drift candidate.

## Probe classes run this pass

(1) Mandatory §3 tripwire re-execution plus the four per-commit checks, before and after the append. (2)
Git topology check (`git merge-base --is-ancestor`) distinguishing genuinely-new acceptances from stale-row
ledger closures, rather than trusting commit-message framing ("close stale row") at face value. (3) Targeted
re-falsification of a fix to THIS ROLE'S OWN prior finding (`24GROUND-P63`) — the highest-value
re-falsification target available, on the premise that a fix narrow enough to pass its own gate but not the
CONTRACT's own stated property is the exact failure mode this role exists to catch. (4) White-box in-package
execution probe constructing the one clause arrangement neither the original fixtures nor the amendment's
own new fixtures tried: an (a)-(c)-shaped claim split by a comma. (5) Cross-backend reachability check
(lexical veto score, measured directly) using the same verbatim-quote construction the CONTRACT's own §2
uses. (6) Adversarial read of `D-45`'s `screened`/`known` resolution order against its own stated
precondition, seeking a seam `24CONF-P47`'s acceptance did not re-test — cleared, not filed. (7)
Documentation/evidence cross-reference (`24SERVE-P3`'s own accepting evidence file vs. the shipped code's
actual model choice) in lieu of a live network probe this sandbox cannot run.

## What this pass could NOT do

A real `/tmp` tree-copy (blocked outright by this sandbox's tool-approval gate — attempted `cp
OPEN-FINDINGS.md /tmp/...` directly, refused: "may only copy files to/from the allowed working
directories... superConductor") — substituted the established in-tree disposable-probe workaround and the
line-count-preserving-append discipline in place of a `/tmp` backup. Live confirmation of Finding 1 through
the real on-box NLI entailer (no on-box model access this sandbox) — the backend-independence argument is
cited from `gates/grounding-absence-cap/CONTRACT.md` §1, not re-derived, consistent with how `24GROUND-P63`
itself handled the same limitation. Live confirmation of Finding 2 (no network, no on-box Ollama) — filed
circumstantially rather than asserted. Further falsification of `24CORPUS-P1`/`24EXP-P1` (not yet
accepted this window — out of scope, named for the next pass).

## Housekeeping

`cmd/scd/zzprover_abscap_clausesplit_test.go` and `cmd/scd/zzprover_abscap_reachability_test.go`, both
created via the Write tool and deleted within this pass, never committed. `git status --short` clean
before and after, modulo the pre-existing `ops/conductor/DIGEST-20261014.md` diff (present at session
start, left untouched — not this pass's own artefact). `OPEN-FINDINGS.md`: 488→490 lines, exactly two rows
added (`24GROUND-P64`, `24SERVE-P4`). `sh scripts/citations.sh --check` violations=0 (re-run after the
append). `sh scripts/lineage.sh --check` violations=0. `TestG09` PASS, confirmed after the append.
`CGO_ENABLED=1 go build ./...` clean. `gates/grounding-absence-cap/...` and `gates/grounding-absence-scope/
...` both re-run PASS, unaffected by the probes.

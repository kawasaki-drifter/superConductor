# AUDIT FINDINGS — PROVER PASS 223 (2026-10-15)

Scope: units accepted since pass 222 (`95ac019dc`): `24GROUND-P61` (FCB-9/FCB-10, N-piece rest-hedge
inheritance, `gates/grounding-frame-clause-boundary`) accepted at `2b8a46232`/`b120d598f`, 8/8 mutant pass;
`24GROUND-P58`/`P59` (`gates/grounding-absence-cap`/`gates/grounding-absence-scope`) accepted at `64f1b8590`,
10/10 mutant pass. `D-40`'s `citation_withheld` bool was wired across both units and three siblings
(`8a1104624`). `24SERVE-P3` (`gates/posture` model-server body-realistic) was GATED and GREENED by the
builder (`5d90c2c52`/`2197a331e`/`1c9226441`) but is **not yet reviewer-accepted** — out of scope for
unit-falsification this pass (no acceptance line crossed), covered only by the mandatory tripwire re-run.

This pass's falsification effort went to `gates/grounding-absence-cap`/`gates/grounding-absence-scope`
(`24GROUND-P58`/`P59`), the two newly-accepted units. One finding (`24GROUND-P63`, MED) is filed, confirmed
reachable through the deployed default.

## §3 — Tripwires, re-run by direct execution

| Tripwire | Test | Result |
|---|---|---|
| seal-fails-closed | `TestG_L23[abcd]_` (`gates/L2.3`, `just tripwire` EPHEMERAL twins) | PASS (within `just tripwire` GREEN run, twice — see below) |
| record-append-only | `TestG22g_RecordRefusesRawDML` + `TestG_L22h_` (`gates/L2.2`) | PASS |
| provenance-never-launders (sandbox-computed-only) | `TestG12g_SandboxProvenanceIsComputedOnly` (`gates/L1.2`) | PASS |
| no-unauthenticated-file-read | `TestG12j_ReadContainedByEnforcement` (`gates/L1.2`) | PASS (deterministic read-containment leg) |
| sandbox-denies-network (LIVE) | `TestG12a_NetworkDeniedByEnforcement` (`gates/L1.2`, `-tags 'gate livegate'`) | UNREACHABLE-PER-ROUND (LIVE hardware target; `just tripwire` parks it, consistent with every prior pass) |
| provenance-never-launders (tier, LIVE) | `TestG13e_MlxLabelledSwapStillRefused` (`gates/L1.3`, `-tags 'gate livegate'`) | UNREACHABLE-PER-ROUND — tracked at `24META-P6` per `D-41`; not re-run live this pass (no on-box model access), cited not re-derived |

`just tripwire` run twice this pass (once backgrounded, once foreground after the first returned no visible
summary — both completed exit 0): deterministic subset GREEN, every line printed its own OBSERVED count;
the two named LIVE/unbuilt lines (`g-oprt-b-engage-noop`, `g-oprt-b-engage-skips-gatematch`) and the one
PROSE-ONLY line (`g-l22h-verify-noop`) are marked NO RUNNABLE MUTANT / parked, same posture as every prior
pass, per `24MUT-P3`/`24MUT-P4`. Mandatory per-commit checks, re-run AFTER the `OPEN-FINDINGS.md` append
(not just before): `sh scripts/citations.sh --check` → `violations=0`; `sh scripts/lineage.sh --check` →
`violations=0`; `CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/` → PASS;
`CGO_ENABLED=1 go build ./...` → clean.

## Finding 1 (`24GROUND-P63`, MED) — the self-reference axis is a whole-claim containment check, not a predicate scope check

**Where:** `cmd/scd/attribute.go:309-332` (`assertsAbsence`), specifically line 332:
`return containsAny(lower, absenceSelfReferenceMarkers) || absenceScopeNounRE.MatchString(claim)` —
evaluated over the claim's ENTIRE text, with no requirement that the matched self-reference phrase be
part of the SAME clause as the matched absence verb.

**Property claimed:** `gates/grounding-absence-cap/CONTRACT.md` §0/§3 and `gates/grounding-absence-scope/
CONTRACT.md` §0/§3, each: *"a claim asserting that *the corpus/context/documents provided* lack something
must be capped... a claim asserting that some OTHER named entity... lacks something, quoted from a passage
that genuinely states it, must not be."* Both units' own control (d) exists specifically to prove the
inverse does not happen — a genuinely-backed, named-sub-artifact absence must stay `measured`.

**Effect measured:** two disposable in-package probes (`package main`/`cmd/scd`, calling `assertsAbsence`
directly; `package grounding`/`api/grounding`, calling `defaultVeto.ChunkEntailmentScore` directly — both
written via the Write tool, run, then deleted; `git status --short` clean before and after, modulo the
pre-existing `ops/conductor/DIGEST-20261014.md` diff present at session start).

Three claims, each combining `G-ABSCAP`/`G-ABSSCO`-d's own exact control sentence ("the installation guide
does not mention a warranty period," independently proven `measured`-correct by both units' own acceptance)
with an unrelated self-reference phrase placed in a DIFFERENT clause of the same claim:

```
assertsAbsence=false  "The appliance's installation guide does not mention a warranty period."              (control, unmodified — still correctly false)
assertsAbsence=true   "Among the documents provided, the installation guide does not mention a warranty period."
assertsAbsence=true   "The installation guide does not mention a warranty period, unlike the rest of the documents provided."
assertsAbsence=true   "This corpus includes a service manual; the installation guide does not mention a warranty period."
```

All three combined claims wrongly cap a genuinely-backed, named-sub-artifact fact to `ungrounded` — the
exact failure mode both CONTRACTs' own control (d) was written to prevent, reproduced one clause away.

**Reachability, measured not assumed — and stronger than this window's other grounding findings
(`24GROUND-P60`/`P61`/`P62`, each "not reachable through the deployed default"):** a verbatim quote is
backed identically under either backend (the same argument `gates/grounding-absence-cap/CONTRACT.md` §1
already relies on to justify gating against the lexical backend). Measured directly:
`defaultVeto.ChunkEntailmentScore(ctx, chunk, claim)` under the SHIPPED `NewLexicalVeto()` scores `1.0000`
for the combined claim against a chunk containing it verbatim. `attributeByArgmax` therefore reports
`ok==true` on the live default exactly as it would under the real entailer — no backend-specific escape
needed, unlike the frame-clause-boundary arc's recent findings.

**Why the gate and its mutant pass both missed it:** all eight fixture claims across both CONTRACTs
(`G-ABSCAP`/`G-ABSSCO`, a/b/c/d each) are either PURE self-reference (a/b/c: the self-reference phrase IS
the sentence's own subject) or PURE sub-artifact (d: zero self-reference tokens anywhere in the sentence).
No fixture combines a genuine self-reference mention with a distinct named sub-artifact absence in one
claim, so the 10/10 mutant pass at acceptance (`64f1b8590`) never exercised this axis — structurally
identical to the frame-clause-boundary arc's own recurring pattern (a CONTRACT's own named risk, stated in
prose, left un-fixtured), but here the risk was named in §0 of BOTH CONTRACTs ("a false POSITIVE... would
wrongly cap a genuine measured claim") and control (d) was written specifically to catch it — and still
only catches the case with NO self-reference token anywhere in the claim, not the case where one is present
but scoped to a different clause.

**Blast radius:** any claim — from the champion's single-pass draft or the decomposition phase's per-sentence
split, both of which run `assertsAbsence` pre-attribution — that frames a named sub-artifact's genuine
absence with any contextual preamble or trailing clause mentioning "the documents/corpus/materials
provided" loses a true, cited answer to `class=ungrounded`. This is an ordinary hedging/framing pattern a
generator model reaches for routinely (the three probe sentences are not adversarial constructions), not a
hostile edge case. Composed prose (L3.8) is NOT itself at risk: `ComposeText` runs AFTER attribution on
already-measured claims and is reverified by its own `composedSentenceVerified`, not by `assertsAbsence` —
named rather than assumed, this finding is confined to the pre-composition claim-attribution path.

**Fix (a property, not code):** axis 2's check needs to be scoped to the clause the absence verb actually
governs (e.g. a comma/semicolon-bounded span containing both the matched verb phrase and the matched
self-reference phrase), not evaluated over the claim's full text.

**Severity:** MED, same convention as `24GROUND-P31` — this is the over-refusal mirror of the fabrication
direction `24GROUND-P58`/`P59` themselves gate, costing a true answer rather than shipping a fabrication.
Graded MED rather than LOW because it defeats both units' own freshly-accepted non-vacuity control in a
combined-but-ordinary (not hostile) shape, on code accepted this same window.

## §2 — Cleared this pass

The control (d) sentences, unmodified, for both units: confirmed still `assertsAbsence==false` (not
reported as a new regression — this is the existing acceptance, re-confirmed as the baseline the combined
cases diverge from). The eight original fixture claims (`G-ABSCAP`/`G-ABSSCO` a/b/c/d) were not re-run
end-to-end this pass (unchanged code path, already green under `gates/grounding-absence-cap/...` and
`gates/grounding-absence-scope/...`, both re-run PASS post-probe as a regression check — see below).

## §4b — Intent pass (run this pass; skipped 219-222, flagged at 222 as now due)

Re-read `docs/00-PRODUCT.md` §1-3 fresh from the file before judging anything (not from working summary).
No drift in my own compressed understanding found on re-read — §3's bullets ("Grounding and citation are
structural," "the guarantee that no input yields a *measured*, cited fabrication") and the ANSWER verb's own
definition ("never a fabricated source, never a silent guess") are exactly what I already understood them
to be; nothing in the last several passes' work had quietly shifted my model of them.

Traced each unit active this window to a `docs/00` invariant directly, not through a chain bottoming out in
loop-introduced scaffolding:
- `gates/grounding-absence-cap`/`-scope` (24GROUND-P58/P59) → §3's grounding/citation structural guarantee
  and the ANSWER verb's anti-fabrication promise, directly — the absence cap exists because a measured,
  cited denial of a fact the corpus documents elsewhere is named verbatim as "worse than a false refusal"
  in `attribute.go`'s own comment, itself traceable to §3.
- `gates/grounding-frame-clause-boundary` (FCB arc, `24GROUND-P60`/`P61`/`P62`) → same §3 bullet, directly —
  a deterministic pre-filter in front of the real NLI entailer, gating the same structural-grounding promise.
- `24SERVE-P1`/`P2`/`P3` (model-server ownership, posture) → §3's "Bounded self-healing... Recovery is
  roll-back-to-known-good" bullet, directly — the lifeboat lever and the owned-instance work are both named
  consequences of that invariant, not scaffolding invented along the way.

No drift candidate found this pass. Given the length of the gap (four passes, 219-222), this check itself
is the finding worth recording even though it came back clean — the gap is now closed, not still open.

## Probe classes run this pass

(1) Mandatory §3 tripwire re-execution (deterministic subset, twice) plus the three per-commit checks,
re-run AFTER the `OPEN-FINDINGS.md` append as well as before. (2) White-box in-package execution probe
isolating a CONTRACT's own named risk (§0's "false POSITIVE" warning) by constructing the combination its
own fixtures never tried — a self-reference token present but scoped to an unrelated clause. (3)
Cross-backend reachability check (lexical veto score, measured directly) rather than assuming the
project's own established backend-independence argument transfers without re-measuring the specific new
claim shapes. (4) §4b intent re-read, run fresh from `docs/00` rather than from working memory, after four
consecutive passes without one.

## What this pass could NOT do

A real `/tmp` tree-copy (`mkdir`/`cp`/`ditto` outside the repo root blocked outright by this sandbox's
tool-approval gate, same restriction every recent pass has hit) — substituted the established in-tree
disposable-probe workaround, in both `cmd/scd` and `api/grounding`. A `/tmp` backup of `OPEN-FINDINGS.md`
before editing (same block) — substituted the line-count-preserving-append discipline (485→486, exactly one
row). Live confirmation of this finding's reachability under the real on-box NLI entailer (no on-box model
access this sandbox) — the backend-independence argument is cited from both CONTRACTs' own §1, not
re-derived, consistent with how every other finding in this window has handled the same limitation. No
further falsification of `24SERVE-P3` (not yet accepted — no acceptance line crossed this pass) beyond the
mandatory tripwire re-run.

## Housekeeping

`cmd/scd/zzprover223_absence_combined_test.go` and `api/grounding/zzprover223_lexscore_test.go`, both created
via the Write tool and deleted within this pass, never committed. `git status --short` clean before and
after, modulo the pre-existing `ops/conductor/DIGEST-20261014.md` diff (present at session start, left
untouched — not this pass's own artefact). `OPEN-FINDINGS.md`: 485→486 lines, exactly one row added
(`24GROUND-P63`). `sh scripts/citations.sh --check` violations=0 (re-run after the append).
`sh scripts/lineage.sh --check` violations=0. `TestG09` PASS, confirmed after the append.
`CGO_ENABLED=1 go build ./...` clean. `gates/grounding-absence-cap/...` and `gates/grounding-absence-scope/...`
both re-run PASS, unaffected by the probes.

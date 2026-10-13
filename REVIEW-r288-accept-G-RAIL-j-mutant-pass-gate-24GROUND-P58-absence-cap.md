# REVIEW r288 — accept `gates/conductor-rails` G-RAIL-j mutant pass; gate `24GROUND-P58` (`G-ABSCAP`)

*Arc slot 2 — the second reviewer session this arc (`ops/conductor/ARC-SLOT-2.md`).*

## 1. Acceptance debt cleared: `gates/conductor-rails` G-RAIL-j (`24CONF-P44`)

Found at orientation: `gates/conductor-rails/mutants/j-content-snapshot-call-removed.{sh,gate}` were
authored by the prior reviewer session this arc (the first of the two slots) and left **uncommitted** —
the CONTRACT amendment and test (`g_rail_j_dirty_revert_test.go`) had already landed at `3c7e1ea0f`, and
the unit was green, but the mutant pass was owed.

Verified the gate green at HEAD first (`TestGRail_j_*`, both PASS, 24s), then ran the full unit's mutant
sweep in the foreground, to completion, scoped to the unit (`sh scripts/mutants.sh --apply-all
gates/conductor-rails`):

```
a-decisions-log-unprotected.sh: RED
a-notebookedit-unguarded.sh: RED
b-forbidden-always-clean.sh: RED
c-config-c-flag-skips-check.sh: RED
d-pkill-not-denied.sh: RED
e-override-leaks-into-spawn.sh: RED
f-pathspec-widened-to-whole-tree.sh: RED
g-relocated-fallback-disabled.sh: RED
i-exec-flag-backstop-reverted.sh: RED
j-content-snapshot-call-removed.sh: RED
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
```

10/10, including the new `j` mutant. `citations.sh --check` and `lineage.sh --check` both `violations=0`
after. Committed (`c5db52ba7`). `gates/conductor-rails` is now fully accepted through G-RAIL-j.

## 2. Gated: `24GROUND-P58` (HIGH, over-admission, operator LIVE at 20:55 2026-10-13) as `gates/grounding-absence-cap`

**Work-selection reasoning (ADDENDUM §4 + the V1-LINE pin's own over-admission-preempts clause):**
`24GROUND-P58` is a new HIGH over-admission finding — the unsafe side of `docs/00` §3's asymmetry, a false
claim served MEASURED on the glass — filed after this arc's slot-1 reviewer session, so it was not yet
gated. Per the V1-LINE pin, an over-admission finding preempts even the pinned `L3.7` work, and per the
arc-slot-2 addendum (keep the builder fed; author the next unit when fewer than two are RED and waiting),
this was the correct next gate.

**What the finding actually requires, found by reading before writing the gate (the code pre-exists;
reading it is correct per §4 of the reviewer prompt — only NOT-YET-BUILT units are read-blind).**
`cmd/scd/attribute.go`'s `assertsAbsence`/`absenceMarkers` is shipped, pre-existing code — the fix is
unbuilt. Lengthening the marker list alone is not the fix: the shipped list already contains `"does not
mention"` with **no requirement that the absence be about the corpus's own silence** — so a genuine,
corpus-backed fact about a named sub-artifact's silence (e.g. "the installation guide does not mention a
warranty period") is **already wrongly capped today**, a live instance of the over-cap risk
`attribute.go`'s own comment names but does not close. Measured directly against the shipped lexical veto
before writing a line of the gate (`api/grounding.NewLexicalVeto`, called directly, not assumed): four
candidate sentences, appended verbatim to `fixture-known-2` and quoted verbatim as claims, all score
`ChunkEntailmentScore == 1.0` — fully backed, regardless of phrasing. This is what let the gate be built
without needing the real on-box NLI entailer (see §3 below for the limit this does NOT remove).

**Gate `gates/grounding-absence-cap` (`G-ABSCAP`), CONTRACT + `g_abscap_test.go`, wire harness (same shape
as `gates/attribution-resolve`/`gates/L3.7`):**

| id | asserts |
|---|---|
| G-ABSCAP-a | the exact LIVE-measured shape, passive "no … is mentioned" — must be capped |
| G-ABSCAP-b | "is not mentioned" sibling — must be capped |
| G-ABSCAP-c | "no mention of" sibling — must be capped |
| G-ABSCAP-d | **the mirror control**: a genuinely-backed claim about a named OTHER entity's silence (not the corpus's own) must stay measured |

(a)-(c) alone would pass under "cap anything containing a negated description verb," which is exactly
today's unaddressed over-cap risk; (d) alone cannot see whether the finding's own named shapes are covered
at all. Both are required together, which is why one unit gates them together rather than filing four
single-row gates (per this slot's own sizing instruction — gate the mechanism, not one word per round).

**Run at authoring time, actually executed:**

```
CGO_ENABLED=1 go vet -tags gate ./gates/grounding-absence-cap/...        → clean
CGO_ENABLED=1 go test -tags gate -count=1 -v -run TestGABSCAP ./gates/grounding-absence-cap/...
  → FAIL, all 4 subtests, "harness broken (or not yet built): the absencecap door did not serve the
    claim" — RED by construction: the fixture door (CONTRACT.md §2) does not exist yet, nothing here
    reads implementation that hasn't been written.
```

**What this gate does NOT cover, named rather than silently dropped (CONTRACT.md §5).** The LIVE
defect's "argmax found it backed" half was produced by the real on-box NLI entailer scoring a
topically-adjacent-but-silent passage as entailing an absence claim that is **not** a verbatim quote of
corpus text — measured, in this authoring session, to be unreproducible under the lexical fallback (every
non-verbatim paraphrase tried scored `0.0`). A `//go:build livegate` unit against the real entailer is
owed and is not authored here: this reviewer's sandboxed session refuses `ls` on
`/opt/homebrew/var/sc-entail` outright (the path `gates/L3.8/harness_l38_test.go`'s own `SC_ENTAIL_BIN`
points at), so a livegate variant could not be executed to a verified red this round, and recording that
honestly is the point of this section rather than asserting a red that was never run.

## 3. The builder was right, again, in advance, by construction

No builder round has yet touched this finding, so there is nothing of the builder's to credit this round
beyond the structural fact the CONTRACT leans on: `attribute.go`'s own shipped comment already named the
over-cap risk G-ABSCAP-d exists to catch ("a false POSITIVE … would wrongly cap a genuine measured
claim") without closing it — the defect this gate measures was visible in the code's own prose before this
review, and the gate exists to stop a plausible-looking fix from reintroducing exactly what that comment
warned against.

## 4. My own errors, named

Spent the bulk of this round's investigation on a dead end: the first design attempted to make the
"must-cap" arms non-vacuous by paraphrasing an absence claim closely enough that the lexical veto would
score it as backed on its own merits (no verbatim quote). Probed directly against `api/grounding` before
committing to a fixture — every paraphrase tried scored `0.0000`, because the lexical backend is
containment-based and an absence-claim's own wording is never a contiguous span of a chunk that doesn't
state the absence. Only the verbatim-quote construction (§2 above) made the property testable at all
under the deterministic backend; recording the dead end here rather than only the design that worked,
per this prompt's own instruction to name errors plainly.

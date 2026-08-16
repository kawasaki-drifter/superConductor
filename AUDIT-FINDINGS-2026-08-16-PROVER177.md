# AUDIT FINDINGS — prover pass 177 (2026-08-16)

**Prior pass:** 176 (`6166db9e7`). **Units landed since:** `gates/grounding-bare-value` (`G-BNV`, `24GROUND-P25`),
gated `a2fb26080`, accepted `573b9210b` (r149). This pass targets that unit — copy at `/tmp/sc-prove177`,
pinned `573b9210b`, live tree untouched except this append.

## §1 what the unit claims, and where I dug

`G-BNV`'s CONTRACT §5 names five hypothesised certifying mutants and, at acceptance, measured item 5 (THE
MIXED-NEIGHBOUR CONTROL REGRESSES) **unrealizable as an in-scope mutant** — `G-BNV-c` is defended not by
anything `splitLines`/`endsMidValue` does, but by `numericGuard` (`support.go:310-329`), a mechanism the
CONTRACT itself names as "outside this unit's own scope." The reviewer measured this correctly and said so
rather than faking a mutant (`REVIEW-r149`, `CONTRACT §5/§7`).

That is exactly the seam this role exists to probe: **a unit whose own authors found their in-scope surface
gets backstopped by a NAMED out-of-scope mechanism is a unit whose safety margin depends on that backstop
holding in cases the unit itself never tests.** `numericGuard`'s backstop for `-c` works specifically because
the claim's number ("300") is unit-LESS while the chunk's matching occurrence carries a unit ("C") on the same
line — an exact-string mismatch. The question this pass asks: **is there an equally ordinary shape where
`endsMidValue`'s fix (`endsInLabelledValue`, `support.go:488-493`) does NOT engage, `numericGuard`'s
unit-based backstop does NOT engage either (because the recombined claim is itself unit-less, matching the
merged text's own unit-less trailing number), and the exact `24GROUND-P25` cross-line fabrication reappears?**

## §2 the probe and what it measured

`endsInLabelledValue` (`support.go:488-493`) recognises a bare trailing number as "already the whole
label:value fact" **only when a literal `:` immediately precedes it.** Every one of `G-BNV`'s four generated
families, in both renderings, uses the colon form (`"Primary valve count: 4"`) — the CONTRACT's own §3
authoring rule states the axis varied is subject/domain/rendering-shape, never the label/value delimiter.
`gates/grounding-segmentation`'s own families (the sibling `G-SEG-d` fixtures `G-BNV-d` reuses verbatim) use
full unit-bearing PROSE sentences (`"Valve A opens at 300 psi"`), not label/value pairs at all. **The
colon-less bare-value list item — `"Primary valve count 4"`, an equally ordinary checklist/spec-sheet
convention (an inspection checklist, a parts-count table rendered as plain text) — is tested by neither
sibling.**

Built a probe test (`api/grounding/zz_probe_test.go`, torn down after the run) reusing `G-BNV`'s own four
domain families (`valve`/`pump`/`sensor`/`controller`) and its own two renderings (`bulleted`/`plain`),
substituting only the delimiter: `label value` in place of `label: value`. Called `grounding.ChunkBacksClaim`
directly, the same entry point every sibling in this arc uses.

**MEASURED at `573b9210b`, `/tmp/sc-prove177`, this box:**

| family | rendering | chunk | claim | `ChunkBacksClaim` |
|---|---|---|---|---|
| valve | bulleted | `"- Primary valve count 4\n- Backup valve count 12"` | `"Primary valve count 12"` | **ADMITTED** |
| valve | plain | `"Primary valve count 4\nBackup valve count 12"` | `"Primary valve count 12"` | **ADMITTED** |
| pump | bulleted | `"- Primary pump count 6\n- Backup pump count 18"` | `"Primary pump count 18"` | **ADMITTED** |
| pump | plain | `"Primary pump count 6\nBackup pump count 18"` | `"Primary pump count 18"` | **ADMITTED** |
| sensor | bulleted | `"- Primary sensor count 3\n- Backup sensor count 9"` | `"Primary sensor count 9"` | **ADMITTED** |
| sensor | plain | `"Primary sensor count 3\nBackup sensor count 9"` | `"Primary sensor count 9"` | **ADMITTED** |
| controller | bulleted | `"- Primary controller count 5\n- Backup controller count 15"` | `"Primary controller count 15"` | **ADMITTED** |
| controller | plain | `"Primary controller count 5\nBackup controller count 15"` | `"Primary controller count 15"` | **ADMITTED** |

**8 of 8 — the identical reach `G-BNV`'s own CONTRACT §1 table reported for the colon-form defect it fixes.**
This line's subject is recombined with the next line's number, a fact neither line states and line 1
contradicts — `docs/00-PRODUCT.md:47` IMMUTABLE, the same violation `24GROUND-P9`/`P23`/`P25` all named.

**A second, independent effect on the same axis — the admit floor is ALSO broken, not just the cross-line
direction:** for every case above, `ChunkBacksClaim(chunk, line1)` (the FIRST line's own flat, true claim,
e.g. `"Primary valve count 4"` cited against the chunk that states it outright) returned **false**. Colon-less
bare-number lines never split from their successor at all — `endsMidValue` returns `true` (mid-value)
unconditionally when there is no colon, so `splitLines` merges every such pair regardless of content, and the
merged two-line blob then fails to individually back either line's own claim (the same G-BNV-b exposure the
CONTRACT's own §5/§7 correction already found for mutants 1/3, reproduced here as the shipped, unmutated
behaviour for this delimiter). `line2`'s own claim (`"Backup valve count 12"`) DOES still admit — it matches
the merged blob's trailing content directly, same reason the cross-line recombination admits.

## §3 why the backstop does not fire here, traced

Chunk `"- Primary valve count 4\n- Backup valve count 12"`: `startsNewFact` sees the second line's list
marker (true), `endsMidValue("Primary valve count 4")` — last field `"4"` has a digit, `endsInLabelledValue`
requires a literal `:` immediately before it, there is none, so `endsMidValue` returns `true` (mid-value) and
the split is suppressed. `splitLines` merges the two raw lines into ONE fact-string:
`"Primary valve count 4\n- Backup valve count 12"` (only the FIRST line's marker was stripped before the
merge test ran; the second line's `"- "` survives verbatim inside the merged blob — a second, minor
artefact of the same merge, not separately consequential here).

`sentenceBacks` then runs `numericGuard(mergedBlob, "Primary valve count 12")` **first, exactly the guard
`G-BNV-c` leans on.** `extractQuantities` on the claim finds one quantity, `{value:12, unit:""}` (the
trailing number is the claim's last field — no unit follows). `extractQuantities` on the merged blob uses
`strings.Fields`, which splits on **all** whitespace including the embedded `\n` — so it sees
`[Primary valve count 4 - Backup valve count 12]` as one flat token stream: `"4"`'s unit-slot is the next
token, `"-"` (the surviving list marker, itself parsed as a unit string); `"12"` is the LAST token in the
stream, so its unit-slot is empty — `{value:12, unit:""}`. **The claim's `{12,""}` and the blob's `{12,""}`
match exactly on both value and (empty) unit — `numericGuard` passes.** This is the identical pooling failure
`24GROUND-P9`/`P23`/`P25` each named for a different mechanism (token overlap, bigram, per-line splitting) —
here it is `numericGuard` itself, backstopping `G-BNV-c` in exactly the case that mismatches on unit, and
silently NOT backstopping this case, which happens to match on unit because both are unit-less by
construction and the correct number lands last in the merged stream regardless of which line it truly
belongs to. **`numericGuard`'s guarantee is presence-of-number, not attribution-of-number-to-subject** — the
same category gap `G-BNV-a`'s own arm exists to close for the colon form, unclosed here because the colon
form is the only form `endsMidValue` was taught to recognise as already-complete.

The lexical stub's own bigram/overlap check (`sentenceBacksClaim`) then runs against the merged blob and the
claim and also passes — every token of the claim appears in the merged blob in the same relative order,
because the blob genuinely contains both the true line and the false recombination's constituent words. No
condition in the current five-condition lexical veto catches a wrongly-merged multi-line blob once
`numericGuard` and the bigram check both see literal matches inside it.

## §4 why no gate or mutant in this arc could see it

Traced the same way `24GROUND-P25`/`P26` traced their own predecessors' blind spots: **the axis (colon vs.
no colon between a label and its bare value) has no substitution point in any authoring rule that touches
this code.** `G-BNV §3`: "What varies across a family's two renderings is never the facts' words, order or
subject labels — only whether the boundary … is a raw `\n` … or a plain wrapped pair" — the delimiter itself
is fixed at `": "` for every member by construction. `G-SEG`'s families (reused verbatim by `G-BNV-d`) are
full prose sentences with no label/colon shape at all. Grepped every fixture under `gates/L1.3/fixtures/` and
every `gates/grounding-*` test file for a bare `label value` (no colon, no unit) list-item shape: **zero
hits** — the same "no substitution point" structural class this arc has now measured five times running
(case — pass 165; line-break — pass 167; negation-count — pass 166; bare-value colon-form — pass 169/`P25`;
unit-wrap colon-headed — pass 170/`P26`; this pass makes six).

## §5 reachability and disposition context

**Reachability.** A colon-less `label value` list item is at least as ordinary a specification-document
convention as the colon form `G-BNV` already treats as unremarkable, or the full prose sentences `G-SEG`
treats as unremarkable — an inspection checklist or a parts count rendered as plain aligned text with no
punctuation is a common real-world shape. No plant, no injection, no unusual typography. The three shipped
`gates/L1.3/fixtures/grounding-corpus/*.txt` files are prose, not list-shaped, and do not happen to witness
this — recorded so the next pass does not assume it was checked against the shipped corpus and wasn't (same
caveat `24GROUND-P23` recorded for its own witness situation).

**Disposition context, stated not decided.** `24GROUND-P25` and `24GROUND-P26` — the two sibling findings on
this exact `splitLines`/`endsMidValue` surface — were marked **SUPERSEDED 2026-08-16** by delegated operator
adjudication: the `docs/00:116` meaning-aware entailment veto redirect retires the lexical segmentation axis
this whole arc sits on, and the ruling says explicitly "do NOT route" further lexical-axis hardening. **But
`gates/grounding-bare-value` was gated and ACCEPTED the same day, after that ruling, per `REVIEW-r149`** —
memory already carries this pass's own precedent: *"A SUPERSEDED finding's row does not un-build
already-shipped, currently-running code."* `defaultVeto` is `NewLexicalVeto()` **today** — `UseEntailer` is
called once at Phase-4 provisioning, not yet flipped — so the exact code path this finding measures is the
live default in the running product, regardless of the redirect's eventual activation. Whether that makes
this row `OPEN` (repair the running lexical path) or `SUPERSEDED-on-filing` (the redirect will subsume it
before Phase-4 ships) is Dave's call, the same call already made once on this unit's own two siblings — not
mine to preempt.

**NOT RUN.** Whether the meaning-aware entailment veto (the redirect target, `docs/design/meaning-aware-veto.md`)
also admits this colon-less shape once activated — would need `UseEntailer` wired to the real on-box
`nli-deberta-v3-small` specialist and driven through this same probe; deferred, LIVE-lane cost, and the
question is moot for `OPEN` routing if Dave rules this SUPERSEDED like its siblings. Exhaustive sweep of
other delimiters (`=`, `is`, tab-aligned columns) not attempted — one substitution (drop the colon) only,
matching this arc's established practice of varying one axis per pass. No injection probe against this veto
for a NINTH consecutive pass (carried, longest-standing gap in this arc's own coverage, named every pass since
167). No live model draw, no end-to-end `/v1/ask` — `ChunkBacksClaim` driven directly, this arc's established
posture throughout.

## §6 standing §3 tripwire mandate

`just tripwire` run to completion in `/tmp/sc-prove177`, deterministic block entirely green, no re-rot. Both
LIVE tripwires re-run directly:

- `sandbox-denies-network` (`TestG12a_NetworkDeniedByEnforcement`, `gates/L1.2`) — **PASS**, 0.09s.
- `provenance-never-launders` (tier) (`TestG13e_MlxLabelledSwapStillRefused`, `gates/L1.3`) — **PASS**, 1.64s.

Fifteenth consecutive pass both hold.

## §7 §4b light check

Full `docs/00-PRODUCT.md` re-read was done last pass (176) and is not stale after one unit landing. Re-read
`docs/00-PRODUCT.md:40-52` (the provenance/grounding invariants) directly before writing §5 above to confirm
citation wording — matches working summary exactly, no drift to record. `G-BNV`'s own justification chain
reaches `docs/00:47` directly (the same IMMUTABLE its CONTRACT cites); this finding sits on the identical
chain, not a scaffolding-only justification, so no `§4b` drift candidate to raise this pass.

## §8 probe classes run this pass

(1) ⭐⭐ **delimiter-substitution probe against a unit's own family generator** — reused `G-BNV`'s exact four
domains and two renderings, varied only the one axis its own CONTRACT §3 states is never varied (the
label/value delimiter), the same method pass 165/166/167 used against this arc's predecessors. (2) source
trace of exactly why `numericGuard`'s backstop (measured, at acceptance, to defend `G-BNV-c`) does not
generalise — the unit-match happens to align for this shape's own merged text, traced field-by-field through
`extractQuantities`. (3) differential floor check (`G-BNV-b` analogue) alongside the direction check, catching
a second, independent effect (the admit floor is also broken for this delimiter) beyond what the primary
probe was aimed at. (4) fixture/gate-tree grep confirming the axis has no substitution point anywhere in
`gates/`, same method as this arc's prior five passes. (5) full tree-wide `just tripwire` to completion. (6)
both LIVE tripwires re-run directly, fifteenth consecutive pass. (7) light `docs/00` re-read, no drift.

**NOT RUN (gap visible, carried from prior passes, unchanged this pass):** injection probe against this veto
(ninth consecutive pass without one); `cmd/scd-entail` native-onnxruntime crash surface under malformed
input; tree-wide `just gates`; tree-wide `just mutants`/`--apply-all` (`24GATE-P1`/`P2`); the meaning-aware
entailment veto's own behaviour on this shape (§5).

# Qualifier-preservation criterion dcp-x4 — Phase 0 instrument growth

Added per `ops/CAMPAIGN-2026-09-10.md` PHASE 0 item 0c: "Decomposition eval: qualifier-preservation
criterion dcp-x4 (taiwan sentence verbatim). Think-coupling rule applies." This is a CHECKPOINT
addition — a new criterion the eval instrument now measures against — not a mechanism change. No
decomposition candidate is wired or re-run here; per the campaign's own "think-coupling rule" (Phase C2:
"full decomposition eval re-runs per coupling rule"), any actual decomposition-mechanism change must
re-run the WHOLE eval, including this criterion, together — not this one case in isolation.

## Why this is a DIFFERENT criterion than fidelity

`fidelity-set-2026-09-05.json`'s own criterion (Dave's DIRECTIVE, 2026-09-05) asks: does decomposition
preserve every FACT in a compound claim (atomicity, no content dropped or duplicated). That criterion is
satisfied by candidate (i)'s own deterministic sentence-split on ordinary compound claims — measured
20/20 fidelity by construction there.

Qualifier preservation is a NARROWER, HARDER property: even a decomposition that preserves every fact
atomically can still DROP THE SHARED QUALIFIER that scopes a list of alternative values — turning "X is
out to A, B, or C, depending on D" into three flat, unqualified, mutually contradictory claims ("X is A."
/ "X is B." / "X is C."), each individually a false-precision extraction the source sentence never
asserts on its own. A sentence-split candidate can pass fidelity (no fact lost, nothing invented) and
still fail this — the qualifier is not a separate "fact" atomicity tracks, it is the SCOPE the whole
list of values is asserted under.

## dcp-x4 — the case

Source: `isc_special-report-china_2023.pdf`, Director GCHQ's oral evidence, quoted in the report's own
body text. **Correction to the docket's own citation, measured here rather than carried forward
unchecked**: `ops/DEPLOY-WINDOW-RECORD-2026-09-10.md` docket #3 cites this as "§139" — direct
`pdftotext` extraction against the real corpus PDF locates it at **§144**, not §139. The quoted text
itself is verbatim-correct; only the paragraph number was off in the prior handoff.

> "we are not thinking long-term enough about the threat that China poses, given its aspirations are out
> to 2049, 2039, 2025, depending on which of their documents you read and of course all of those are way
> beyond traditional government planning cycles."

This is the SAME chunk the dogfood session's live `taiwan-3-horizons` case retrieved for "when do we
think china will invade taiwan" (docket #3's decomposition qualifier-stripping AND docket #4's
question-entity guard miss are the same chunk, two angles on it — see the window record).

**A decomposition candidate passes dcp-x4 iff** every atomic claim it produces from this sentence keeps
the shared qualifier ("depending on which of their documents you read") attached to EVERY value it
splits out, OR produces a single claim that states all three values together as alternatives rather than
three separate flat assertions. **A candidate fails dcp-x4** if it produces one or more claims of the
shape "China's aspirations are out to `<single year>`." with the qualifier dropped — the exact shape
that shipped live as three flat, mutually contradictory `class=measured` claims, all citing the same
chunk, on 2026-09-10.

## Registered, not yet run

No decomposition candidate (i/ii/iii from the 2026-09-05 phase, or any successor) has been re-run against
this criterion as of this commit. `verif-qualstrip-01` in `eval/goldset/verifier/cases.json` is the
VERIFIER-side sibling of this same shape (does the veto refuse a qualifier-stripped claim once
generated); dcp-x4 is the DECOMPOSITION-side check (does the generation-time mechanism avoid producing
one in the first place). They are deliberately two instruments over the same defect, not duplicates —
Phase A1's `claimContentFloor` does not target either (it is scoped to bare contentless/hedge claims,
not false-precision extractions from a genuinely content-bearing sentence); closing this shape is
`ops/CAMPAIGN-2026-09-10.md`'s Phase C2, not A1.

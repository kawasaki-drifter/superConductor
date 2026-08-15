# G-DEC — the per-sentence decision (U3)

Property: entailment must clear the THRESHOLD; an Entailer error FAILS CLOSED (refuse); and a chunk that
both entails and CONTRADICTS the claim does not ground it (the stricter contradiction guard). Design:
`docs/design/meaning-aware-veto.md`.

§1 Observed (scripted stub Entailer): entailment prob below threshold refuses; an error refuses; a two-sentence
chunk where one sentence entails and another contradicts the claim refuses.

§2 Coverage: `g-dec-contradiction-disabled` makes `sentenceContradicts` never fire → G-DEC reds on the
contradiction case. (Threshold and fail-closed landed in U1/U2; G-DEC re-asserts them as regression.)

§3 Inert under the lexical stub (which never returns Contradiction), so the whole grounding suite is unaffected.

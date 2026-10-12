# After the G-PCX fix (`7bc3f0aad`) — replay at main `86e45c703` (operator's session hand, 2026-10-12 13:40)

Same 92 live spans, real entailer, development clone. Expected verdicts: `p43-candidate-rows.json`.

| guards at the hoisted call position | true claims admitted (of 13) | correct refusals kept (of 3) | other spans changed vs before the hoist |
|---|---|---|---|
| both (main `86e45c703`) | 7 | 3 | 0 |
| both, claim typography folded to ASCII first | 8 | 3 | 0 |
| frame guard only | 12 | 2 | 0 |

History of the first row: 4 after `5a80379bd`+`807491982`, 7 now.

## What the fix recovered, and what it did not

Recovered (3): "SUSAT or SpecterOS Lightweight Day Sights are used with the SA80.", "SUSAT is used with
SA80.", "Project Grayburn is expected to be delivered in 2026."

Still refused (6), all true:

| claim | note |
|---|---|
| "The L22A2 variant is used primarily by vehicle and helicopter crews for self‑defence and by dog handlers." | the gate's own `foot` row shape; refused here only because the generator wrote `self‑defence` with U+2011 — admitted once the hyphen is folded |
| "L22A2 is used primarily by vehicle and helicopter crews for self-defence and by dog handlers." (twice) | the SAME fact against the SAME source sentence as the row above, without "The … variant" — still refused by the adjunct guard |
| "The L22A2 is used primarily by vehicle and helicopter crews for self‑defence and by dog handlers." | the same fact again, a third phrasing — still refused by the adjunct guard |
| "SpecterOS Lightweight Day Sights are used with SA80." | the other half of the coordination whose first half ("SUSAT is used with SA80.") is now admitted |
| "Project Grayburn is the replacement project for SA80." | frame guard: `expected` belongs to the sentence's other clause |

Five of the six are admitted with the adjunct guard off; they are refused for how the claim is phrased, not
for what it says. The fix made the gate's rows green and left the same facts refused in the other phrasings
the generator actually produced in the same answers.

## Gates at the same commit

`grounding-backend-parity` ok · `grounding-frame-precision` ok · `grounding-support` ok ·
`grounding-premise-construction` FAIL (the `head` row, since withdrawn by `D-34`) ·
`gates/L3.8` `TestGL38X10d` / `TestGL38X10i` still FAIL (`refused_claims=5, want 3`) — `24GROUND-P47` stands.

Files: `replay-main-86e45c703.txt`, `replay-main-86e45c703-norm.txt`, `replay-main-86e45c703-frameonly.txt`.

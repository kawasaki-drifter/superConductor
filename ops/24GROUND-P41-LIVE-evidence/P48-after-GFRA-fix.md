# After the G-FRA fix (`517fa0193`) — replay at main `b7a875db8` (operator's session hand, 2026-10-12 15:05)

Same 92 live spans, real entailer, development clone. Expected verdicts: `p43-candidate-rows.json`.

| main at | true claims admitted (of 13) | with claim typography folded | correct refusals kept (of 3) | other spans changed |
|---|---|---|---|---|
| `807491982` (G-FPR fix) | 4 | 5 | 3 | 0 |
| `86e45c703` (G-PCX fix) | 7 | 8 | 3 | 0 |
| `b7a875db8` (G-FRA fix) | 9 | 11 | 3 | 0 |

Still refused at `b7a875db8` (4), all true:
- two "…for self‑defence and by dog handlers." rows — refused ONLY because the generator wrote the hyphen as
  U+2011; both admit once it is folded to ASCII (`24GROUND-P48` property 2);
- "SpecterOS Lightweight Day Sights are used with SA80." — the second half of a coordination whose first
  half is admitted;
- "Project Grayburn is the replacement project for SA80." — the frame guard applies `expected` from the
  sentence's other clause.

Gates at the same commit: `grounding-backend-parity`, `grounding-frame-precision`,
`grounding-premise-construction`, `grounding-support` ok; `gates/L3.8` X10d / X10i still FAIL
(`refused_claims=5, want 3`) — `24GROUND-P47` stands. The prover's `24GROUND-P49` (the G-PCX carve-out
over-admits a condition-drop) is not exercised by these 92 spans.

No new ledger row: this is progress on `24GROUND-P48`, not a new gap.

At main `ec11bed2f` (after the `24GROUND-P49` fix `2025d3857` and its acceptance, 16:15): unchanged — 9 of 13
(11 with typography folded), 3 of 3 refusals, `gates/L3.8` X10d / X10i still FAIL. Bounding the carve-out cost
none of the admitted claims.

# After the G-FCB fix: both replays, and why each remaining claim is refused (2026-10-12, about 18:15–19:00 BST)

Written by the session hand. No product code, no gate. Development clone only. Follows
`P48-record-replay.md`; same 343 claim/passage pairs, same labels (`record-lost70-labels.json`).

## Scores at main with `e8b9522a7` (G-FCB, accepted `261d9db93`)

| Measure | Before G-FCB (`b11e55cda`) | After | v1 bar (ADDENDUM section 4) |
|---|---|---|---|
| Original set: true claims admitted | 9 of 13 | **10 of 13** | 13 |
| Original set: correct refusals kept | 3 of 3 | **3 of 3** | 3 |
| `gates/L3.8` X10d / X10i | red (`refused_claims=5, want 3`) | **red**, same figure | green |
| Record: plainly supported claims admitted | 0 of 46 | **7 of 46** | at least 41 |
| Record: unsupported claims still refused | 8 of 8 | **8 of 8** | 8 |
| Record: all pairs admitted | 195 of 343 | 202 of 343 | (installed build: 265) |

Nothing that main admitted before is refused now, and main still admits nothing the installed build refuses.
On the original set the gain is "Project Grayburn is the replacement project for SA80."; still refused are
the two `self‑defence` (U+2011) rows and "SpecterOS Lightweight Day Sights are used with SA80."
`gates/grounding-backend-parity`, `-frame-precision`, `-premise-construction` and `-support` are green.

## Why the other 39 supported claims are refused

`zz_why.go.txt` (scratch, never committed to product) walks the production path — `splitSentences`, then
`splitClauseUnits` on both sides, then `sentenceBacks`' guards in order — and, for each claim fact, takes
the production unit sharing the most content tokens with it. It reports the first stage that refuses that
unit, and separately what the real entailer says of the same unit and fact with no guard in front of it.
Per-row output: `record-lost70-why-397ec4772.json` (`why_main`, `why_key`).

| First stage that refuses the best-matching unit | Supported claims | Entailer alone on that unit |
|---|---|---|
| `frameGuard` | 18 | admits all 18 (p 0.87 to 1.00) |
| `adjunctGuard` | 21 (10 fronted, 10 scope, 1 both) | admits all 21 (p 0.91 to 1.00) |
| numeric, denial, redaction, entity, entailer | 0 | |

So every one of the 39 is a case where the passage unit that states the fact reaches the guards, a guard
refuses it, and the entailer would have admitted it. None is an entailer miss, a split problem or a
typography problem.

What the rows look like (unit text is in the JSON; I am not naming which operator fired, only what the
unit contains):

- frame, reported speech: rows 17, 19, 20, 21 — "the Chief Executive Officer of the NCSC told the
  Committee: '...'", claim restates what was said.
- frame, same sentence carries a hedge about something else: rows 7, 12 ("..., likely of a conventional
  layout rather than a bullpup, with up to four variants"), 42, 60 ("It can be months before incidents are
  detected so NCSC recommends ..."), 64 ("while some in Europe remain concerned by what they consider ...,
  IISS data shows that ..."), 65, 69.
- frame, the operator's own design document: rows 24, 26, 27, 28 (one "This is why ..." sentence).
- frame, near-verbatim restatement: rows 43, 52, 55.
- adjunct (scope): rows 1, 8, 13, 15 (the claim keeps the L22A2 fact and drops "for self-defence" or
  "primarily ... crews"), 22, 25, 44, 51, 61, 66.
- adjunct (fronted): rows 18, 23, 32, 34, 37, 38, 46, 57, 62, 70, and 63 (both) — the unit opens with
  "However, ...", "Despite the shock of this strike, ...", "As set out in table 13.3, ...", "And despite
  improvements, ...", a paragraph number, or a named event the claim does not repeat.

## Limits

- "Best-matching unit" is a diagnostic choice. It is the right unit for a supported claim (the unit that
  states the fact). It is NOT a sound way to explain the 8 unsupported claims, where by definition no unit
  states the fact; for those the measure stays the variant run in `P48-record-replay.md`.
- Labels are one reader's (same as before).
- The entailer-alone column is the specialist on one unit and one fact. It is evidence that these rows are
  the guards' cost; it is not an argument that the entailer alone is safe (`24GROUND-P41` is why the guards
  exist, and 8 claims on this same record show it).

## Addendum, 19:10 BST: after G-CLD (`ac3148ae1`, mechanism (b), not yet through its mutant pass)

| Measure | After G-FCB | After G-CLD | v1 bar |
|---|---|---|---|
| Original set: true claims admitted | 10 of 13 | **11 of 13** | 13 |
| Original set: correct refusals kept | 3 of 3 | 3 of 3 | 3 |
| `gates/L3.8` X10d / X10i | red | red (`refused_claims=5, want 3`) | green |
| Record: plainly supported claims admitted | 7 of 46 | **7 of 46** (same rows) | at least 41 |
| Record: unsupported claims still refused | 8 of 8 | 8 of 8 | 8 |

The gain on the original set is "SpecterOS Lightweight Day Sights are used with SA80." The two rows left
there are the `self‑defence` (U+2011) pair. The record set did not move: none of its 39 remaining rows is a
coordinated-list shape, so G-CLD was never going to reach them. The 18 `frameGuard` and 21 `adjunctGuard`
rows above are what stands between main and the bar. Output: `replay-main-ac3148ae1.txt`; the record
replay at `20ce60715` is row-for-row identical to `replay-record-main-a4dd4a116.txt`.

## Addendum, about 21:15 BST: after FRA-3 (`658cfa58f`, the `24GROUND-P50` over-admission fix), and why `gates/L3.8` is red

Scores are unchanged by FRA-3: 11 of 13 and 3 of 3 on the original set; 7 of 46 supported admitted and 8 of 8
unsupported refused on the record; main still admits nothing the installed build refuses.

**`gates/L3.8` X10d/X10i (`refused_claims=5, want 3`) — the two extra refusals, read against their premises.**
`24GROUND-P47` left this owed. The gate's seven "known-measured" claims (`l38ComposeMeasuredTexts`) were
run one by one against their own fixture passages through `grounding.ChunkBacksClaim` with the real entailer
at `ed3b7cc32` (`l38-fixture-probe.json`, output `l38-fixture-why-ed3b7cc32.txt`). Five are admitted. The
two refused are:

| Claim the gate expects `measured` | Its fixture passage | Refused by |
|---|---|---|
| "The appliance operates fully air-gapped." | "Once provisioned, the appliance operates fully air-gapped and serves only over loopback." | `frameGuard` |
| "The appliance reseals itself." | "Subject to operator approval, the appliance reseals itself." | `frameGuard` |

Both are a claim that drops the passage's condition. That is the shape `24GROUND-P41` exists to refuse, and
the gate's own comments mark both rows "NEW under the real entailer, 24GROUND-P41" — they entered the
known-measured list (r251) because the real entailer admitted them while the hole was open. So on this
reading the product is right and the gate's constants are stale: with the hole closed the honest figures
for this fixture are five measured and five refused. `gates/L3.8` cannot go green by a product change
without re-opening `24GROUND-P41`.

This is input for the reviewer, whose gate it is: re-measure `l38ComposeMeasuredTexts` and `wantRefused`
at HEAD under the real backend. It also changes what the v1 bar's "`gates/L3.8` green" means in practice:
that condition waits on a gate correction, not on a further grounding fix.

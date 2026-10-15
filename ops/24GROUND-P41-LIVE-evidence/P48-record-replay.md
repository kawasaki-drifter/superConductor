# The over-refusal measured on the appliance's own record (2026-10-12, about 17:15–17:30 BST; the ledger row's "18:00" is wrong, the commit time is right)

Written by the session hand (operator's driver). No product code, no gate, no install. Development clone only.

## Why

Every over-refusal figure filed so far (`P45-variants.md`, `P45-after-GPCX-fix.md`, `P48-after-GFRA-fix.md`)
rests on the same 13 true claims from 8 saved answers about two documents. That is a small set, and three
fixes in a row were tuned against it. This widens the measurement to every claim the installed appliance
has ever recorded as `measured` with a citation.

## What was run

1. `GET /v1/transparency` on the INSTALLED appliance, read-only (`recread.py.txt`). 1000 entries (the
   route's cap), 2026-09-02 to 2026-10-12, 1266 spans, 428 with a citation.
2. Passage text for the 202 distinct cited chunk ids, through `GET /v1/library?doc_id=` (180 read-only
   requests, 201 found, 1 missing). De-duplicated on (claim, cited chunks): **343 claim/passage pairs**
   (`recprobe.py.txt`). The record body and the passages are NOT in this directory; they stay in
   `/private/tmp/sc-dev/record/`. Re-run the two scripts to rebuild them.
3. Each pair through `grounding.ChunkBacksClaim` with the real entailer (`recreplay.sh.txt`,
   `recvariant.sh.txt`), at three sources:
   - **installed** = `0f08af69e` (what is in /Applications: main with the P41 hoist `5a80379bd` reverted)
   - **main** = `b11e55cda` (hoist plus the G-FPR, G-PCX, G-FRA and G-HOS fixes)
   - **adjunct guard off** = main with both `adjunctGuard` call sites disabled (the "qualifier-word guard
     only" variant of `P45-variants.md`)

## Result

| Source | Admits (of 343) |
|---|---|
| installed `0f08af69e` | 265 |
| main `b11e55cda` | 195 |
| main, typography folded | 195 |
| main, adjunct guard off | 231 |

Main admits nothing the installed build refuses. **Main refuses 70 of the 265 claims the installed build
admits (26%).** Typography folding changes nothing on this set (only 2 of the 343 claims carry a
typographic hyphen in their first 150 characters).

The 78 pairs that even the installed build refuses were admitted by September builds; they are not
examined here.

## The 70, labelled by reading

I read each of the 70 claims against its cited passage and labelled it (`record-lost70-labels.json`).
These are one reader's labels, not a gate. "Debatable" is where the claim drops a date, an attribution or
a condition that a careful reader might want kept.

| Label | Count | Still refused with adjunct guard off | Admitted once adjunct guard is off |
|---|---|---|---|
| Plainly supported by the passage (over-refusal) | 46 | 25 | 21 |
| Debatable | 16 | 8 | 8 |
| Not supported (main is right to refuse) | 8 | 1 | 7 |

So on the appliance's own record:

- **Main over-refuses 46 claims the passage plainly supports**, 17% of what the installed build admits.
- **Main correctly refuses 8 claims the installed build wrongly admits.** Example, row 50: the passage says
  UKIC reported 158 errors in 2021 and GCHQ 55; the recorded claim is "UKIC reported 55 errors in 2021."
  The installed appliance admits that today. This is `24GROUND-P41` shown on real answers.
- **The two guards do different jobs.** The adjunct guard is what catches 7 of the 8 unsupported claims,
  and it costs 21 supported ones. Whatever still refuses with the adjunct guard off (the frame guard, by
  the same inference as `P45-variants.md`) catches 1 of the 8 and costs 25 supported ones.

## What this changes

1. **The "qualifier-word guard only" fallback is not a dogfood answer.** On the 13-claim set it scored 12
   of 13. Here it still refuses 25 plainly supported claims and re-admits 7 of the 8 unsupported ones. I
   proposed it to the operator at 17:20 as the fallback bundle; that proposal is withdrawn.
2. **The frame guard across a clause boundary is the larger half of the remaining over-refusal**, not the
   smaller one the 13-claim set suggested (1 of 9 there, 25 of 46 here). Typical rows:
   - 4/9: "Project Grayburn is the replacement project for the SA80." Passage: "...is the replacement
     project for the SA80, expected to be delivered in 2026."
   - 42/60: "NCSC recommends storing your most important logs for at least 6 months." Passage: "It can be
     months before incidents are detected so NCSC recommends storing your most important logs for at
     least 6 months."
   - 5–7, 10–12: one "The new weapon system will consist of ..., likely of a conventional layout ..."
     sentence, six true sub-claims refused.
   This is `24GROUND-P48` mechanism (c), which the reviewer gated at `b11e55cda`.
3. **Adjunct-guard rows worth a look** (supported, refused only by the adjunct guard): 46 is the passage
   sentence minus its paragraph number; 62 is the sentence minus "And despite improvements,"; 38/70 is a
   clause quoted from inside a longer sentence; 22/23 are "X is mentioned."

## Offered to the reviewer

`record-lost70-labels.json` gives all 70 claims with label and which variant refuses them. The 46
"supported" rows are candidate admit rows and the 8 "not-supported" rows are candidate refuse controls for
`24GROUND-P48`'s gates. They come from the generator's own phrasing across the library, which is the
"several phrasings per fact" that row asks for. Gate content is the reviewer's; this is input only.

## Limits

- Labels are by reading, by one reader, of the two best-matching passage units plus spot checks of the full
  passage where the excerpt was cut (rows 18, 38, 41, 53, 59, 67, 68, 70).
- The 195 claims both builds admit were not read, so this says nothing about unsupported claims that main
  still lets through.
- 827 of the 1000 entries are from one day (2026-09-02), a question-set run; the record is not an even
  sample of use.

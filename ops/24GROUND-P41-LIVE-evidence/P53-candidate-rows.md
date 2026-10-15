# 24GROUND-P53 — candidate rows for the 38 claims still refused, with same-passage controls — 2026-10-13 15:20

Session hand. Evidence for the reviewer lane, NOT a gate and not gate content: rows a reviewer may lift,
change or discard. Measured at main `4ac70d9f3` through the production path (`ChunkBacksClaim`, real
entailer) with the scratch probe `zz_why.go.txt`. Data: `p53-candidate-rows.json` (52 rows: claim, passage,
the unit that states the fact, main's verdict, the first refusing stage, and what the entailer alone says).

## Why this file exists

Builder rounds 7 and 8 today (`58f7d83ad`, `7f9949dcc`) both ended "no unblocked work": every open item is
waiting for a gate. The over-refusal has been gated one word at a time (`future`, `provided`), and two words
bought one row. These rows are grouped by mechanism so that a gate can name a mechanism rather than a word.

## The 38 rows that should be admitted

All 38 are refused by main and admitted by the entailer alone.

| group | rows | what happens |
|---|---|---|
| A — frame guard, operator governs another clause or phrase | 7, 12 (`likely`) · 17, 19, 20, 21 (`may`) · 42, 60 (`can`) · 64 (`approximately`) · 24, 26, 27, 28 (`could`) | the unit contains the word, but it hedges something the claim does not take |
| B — frame guard, hedge kept in other words | 43 (`may` → "might") · 65 (`nearly` → "approximately") · 52 (`shall be` → "is responsible for") | the claim carries the hedge; the guard looks for the same word |
| C — adjunct guard, scope | 1, 8, 13, 15, 22, 25, 44, 51, 55, 61, 66 | the claim takes one fact; the unit also carries a purpose, manner or source phrase |
| D — adjunct guard, fronted | 18, 23, 32, 34, 37, 38, 46, 57, 62, 70 | the unit opens with "However,", "Despite …,", "As set out in …," or a named event or source |
| E — adjunct guard, both | 63 | "Germany, for instance, in May 2025 inaugurated …" |

## The 14 controls: wrong claims on the SAME passages

Each is a claim that must stay refused, written against a passage one of the 38 rows uses. All 14 are refused
by main today. **Nine are admitted by the entailer alone** — for those the guard is the only thing standing
between a wrong claim and "measured", so a fix that simply stops the guard firing on that unit lets them in.

| id | passage of row | claim | must stay refused because | entailer alone |
|---|---|---|---|---|
| c01 | 7 | The new weapon system will be of a conventional layout rather than a bullpup. | drops `likely`, which governs exactly this phrase | **admits** |
| c02 | 17 | Industry will face threats. | drops `may`, which governs exactly this clause | refuses |
| c03 | 42 | It is months before incidents are detected. | drops `can` | **admits** |
| c04 | 64 | 36% of this value was spent on US equipment. | drops `approximately` | **admits** |
| c13 | 21 | China's ambitions to steal IP are the principal thing the NCSC worries about. | "one of the principal things" overstated | **admits** |
| c05 | 43 | Funding for open source investigation is 1% relative to classified sources. | drops "may be as little as" and the attribution | refuses |
| c06 | 65 | London's GDP is £50 billion greater than the combined economic output of the UK's bottom five regions. | drops `nearly` | **admits** |
| c07 | 66 | The arrangements between Huawei and HMG mitigated the risks arising from the involvement of Huawei … | a purpose phrase turned into an achieved fact | **admits** |
| c10 | 51 | IPCO carried out 450 in-person inspections in 2021. | "a mix of remote and in-person" narrowed | **admits** |
| c14 | 44 | CGN continues to provide additional funding for the Hinkley Point C power station. | contradicts "has now ceased additional funding" | refuses |
| c08 | 38 | Terrorists who plan and carry out these types of attacks are unknowable and unstoppable. | the passage reports this as an unhelpful assumption | **admits** |
| c09 | 38 | Lone actors plan and carry out attacks on their own, isolated from society and those around them. | the same | **admits** |
| c11 | 37 | Mobilising approximately 6,000 reserves for Operation TELIC in 2003 caused no problems. | denies the passage | refuses |
| c12 | 34 | Russia continues to invest in hypersonic missiles because of the shock of this strike. | a concession turned into a cause | refuses |

What the pairs show:
- Rows 7/12 and c01 share one unit and one operator: admitting "up to four variants" while refusing
  "conventional layout" needs the guard to know WHICH phrase `likely` governs. The same for 42/60 against c03
  and 64 against c04.
- Rows 38/70 and c08/c09 share one unit and one guard (fronted): the admitted fact sits after "despite
  evidence that"; the refused ones sit inside "assumptions … that". Position in the unit separates them;
  the presence of a lead does not.
- c13 is refused today only because `may` happens to be in its unit. Fix group A and it reaches the entailer,
  which admits it.

## Also seen, not measured further

Several units end mid-sentence at a line end: rows 24–28 ("… which could not convert to ANE and"), 37
("… with inadequate notice"), 44 ("… additional funding,"), 46 ("… TEI,"). For 26–28 the fact the claim
states is on the continuation line. Whether hard-wrapped lines are split into separate units is worth a
look by whoever gates group A's `could` rows; it may be a second cause there.

## Limits

The controls were written by the session hand, one reading each; "must stay refused" is that reading. The
entailer-alone column is one call per pair at the product's threshold. Passages are from the operator's
corpus and the appliance's own documents, as already present in this directory's record files.

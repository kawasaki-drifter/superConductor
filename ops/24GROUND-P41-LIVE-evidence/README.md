# 24GROUND-P41-LIVE — what the P41 guard hoist does to real answers (operator live read, 2026-10-12)

Written by the operator's session hand (Claude), overnight, on a DEVELOPMENT instance
(`/private/tmp/sc-dev`, three public documents). Never the installed appliance.

## What was measured

The builder's `24GROUND-P41` fix (`5a80379bd`) moves the frame and adjunct checks in front of every
entailer backend. To separate its effect from the generator's run-to-run drafting variance, the factual
spans of eight saved live answers (92 spans: `p3-*`, `q-*`, `x10-*` from before the fix, `p41-*` from
after) were replayed against their own cited chunks through `grounding.ChunkBacksClaim` with the REAL
entailer activated from the pinned loadout — once with `api/grounding/support.go` at `8b9148787`
(before), once at `5a80379bd` (after). Same pairs, same entailer, only the two new guards differ.

| served as | backed before | backed after | spans |
|---|---|---|---|
| measured | yes | yes | 42 |
| measured | yes | **no** | **14** |
| measured | no | no | 17 |
| unverified | yes | no | 2 |
| unverified | no | no | 17 |

So 14 of the 56 served-measured spans the replay reproduces (25%) flip to refused.

Read one by one against the source sentence (`why.txt`):

- **1 of the 14 is a correct refusal** — "States may employ cyber tools that are unlawful under
  international law as collective countermeasures", where the source says "there is some evidence that
  they are employing cyber tools that are on their face unlawful ... and thus could constitute collective
  countermeasures". That is the hole P41 exists to close, and it was served `measured` before.
- **13 of the 14 are true claims, now refused.** Both served-unverified flips are correct refusals.

## Why the true claims are refused (three mechanisms, all visible in `why.txt`)

**A. The premise "sentence" carries material that is not part of the sentence.** Markdown headings, list
bullets and footnote markers are glued to the sentence that follows them, and the guards read them as
adjuncts or frame carriers the claim "dropped":

- `## Vision systems\n\n- Sight Unit Small Arms, Trilux (SUSAT) or SpecterOS Lightweight Day Sights (LDS) -
  for use with the SA80.` refuses "SUSAT is used with SA80." (fronted adjunct dropped).
- `## Small-arms equipment\n\n## Future assault rifle, Project Grayburn\n\nProject Grayburn is the
  replacement project for the SA80, expected to be delivered in 2026.` refuses "Project Grayburn is
  expected to be delivered in 2026." — the claim keeps `expected`; the missing operator is `future`, which
  is a word in the HEADING.
- `[7][27] A shortened carbine variant, the L22A2, is used primarily by vehicle and helicopter crews for
  self-defence and by dog handlers.` refuses the near-verbatim "The L22A2 variant is used primarily by
  vehicle and helicopter crews for self-defence and by dog handlers." (four of the 14).

**B. Noun homographs in the frame lexicon.** `frameOperatorsIn` matches bare lower-cased tokens, so
`target`, `future`, `states`, `draft`, `plans`, `reports`, `claims` count as frame operators wherever they
appear:

- "SMASH X4 sighting system is mounted on SA80 A3." is refused because the source sentence goes on to say
  the sight "acquires a target".
- Exposure in this small corpus (sentences carrying a non-temporal frame operator, top operators):
  - Chatham House countermeasures paper: 534 of 2060 (26%) — `states` 231, `may` 104, `if` 61, `must` 44,
    `can` 42, `draft` 32 ("Draft Articles", "Draft Conclusion"), `could` 28.
  - British Army equipment list: 106 of 535 (20%) — `can` 42, `states` 17 (every one is "United States"
    in the Origin column of a table row), `future` 7, `target` 6.
  - NCSC 10 Steps: 305 of 639 (48%) — `can` 93, `should` 70, `may` 39, `where` 38, `if` 33.
  A source sentence that mentions nation states can now only back a claim that also contains the token
  `states` — "a state", "the responsible state" do not count.

**C. The scope-adjunct check refuses a claim that omits a non-restrictive phrase.** "Laser Light Module
Mk3 is used with SA80 A3." against "- Laser Light Module (LLM Mk3) - used for aiming and illumination
with the SA80 A3." Omitting the purpose does not change what is asserted.

## What it looks like on the glass

`p41-sa80.json` (after) against `p3-sa80.json` (before), same question "Tell me about the SA80": the body
goes from six composed sentences to composed sentences plus leftover single facts served verbatim ("The
SA80 is known as the SA80.", "The SA80 is from the United Kingdom."), because the composer's own veto is
the same `backs` and now rejects more composed sentences; the Project Grayburn facts and the sights are
gone or `unverified`.

## Limits of this read

- Replay scores the raw cited chunk with `ChunkBacksClaim`; production also tries fallback/parent
  premises. 17 served-measured spans are not reproduced even before the fix, so the replay under-covers.
  The 14/56 delta is exact for the pairs it does reproduce.
- Three documents, two questions asked several times. A rate on Dave's real corpus is not measured here.
- Nothing here disputes that the hole P41 closes is real: one overstated claim in this very sample was
  being served `measured`.

## Files

`replay-before.txt`, `replay-after.txt` (backed? / file / served state / text), `casualties.txt`,
`why.txt` (closest source sentence and what each new guard said), `p41probe.json` (the 92 spans with their
cited chunk texts), `p41probe.py`, the scratch tests as `*.go.txt` (not compiled here; they ran inside a
development clone), `p41-sa80.json`, `p41-cm.json` (live answers after the fix).

## Added 07:30 — candidate fixture rows (filed on the ledger as `24GROUND-P43`)

`p43-candidate-rows.json`: the 16 replay casualties as (claim, premise chunks exactly as ingested, verdict
before and after `5a80379bd` under the real entailer, EXPECTED verdict, why). 13 `admit`, 3 `refuse`. The
expected verdicts are the session hand's reading of each claim against its source sentence — an operator
read offered to the reviewer lane as raw material for a precision arm, not a fixture: check each one before
relying on it. The third `refuse` row (could -> can) is the most debatable.

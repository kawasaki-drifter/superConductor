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

## Addendum, 23:51 BST: after CWP-3 (`d3789c2f6`, accepted `4ca204582`), and which operator refuses each frame row

Scores at `a316907a1` are unchanged: 11 of 13 and 3 of 3 on the original set; 7 of 46 supported admitted
and 8 of 8 unsupported refused on the record; `gates/L3.8` X10d/X10i red for the reason given above. The
record set has not moved in three accepted fixes (G-CLD, FRA-3, CWP-3) because none of them addresses its
39 remaining rows.

`zz_why.go.txt` now prints, for a row `frameGuard` refuses, the operators the guard itself requires
(`frameOperatorsScoped` minus the temporal set) and does not find in the claim. Per row:
`record-lost70-why-a316907a1.json` (`stage`, `missing_operators`, `adjunct_kind`).

| Operator the guard requires | Supported rows | What the word is doing in the passage unit |
|---|---|---|
| `may` | 17, 19, 20, 21 | "...and to share information about threats they **may** face" — a different clause from the one the claim restates |
| `may` | 43 | "funding ... **may** be as little as 1%"; the claim says "**might** be as low as 1%" |
| `could` | 24, 26, 27, 28 | "v1's CV path — which **could** not convert to ANE" — past ability inside a relative clause |
| `likely` | 7, 12 | "..., **likely** of a conventional layout ..., with up to four variants" — the hedge is on the layout, the claim takes the variants |
| `can` | 42, 60 | "It **can** be months before incidents are detected so NCSC recommends ..." — the claim takes the recommendation |
| `shall` | 52 | "The function of the Service **shall** be the protection of ..."; the claim says "is responsible for" |
| `provided` | 55 | "the two types of warrant **provided** for by Part 7" — a verb, not "provided that" |
| `approximately` | 64 | the unit's "approximately 36%" belongs to a figure the claim does not take; the claim's own figure reads "about 53%" in both |
| `nearly` | 65 | "**nearly** £50 billion greater"; the claim says "**approximately** £50 billion greater" |
| `future` | 69 | "secure the **future** of our nuclear deterrent" — a noun |

Three shapes, then: (i) the operator is in the unit but governs something the claim does not take (`may` ×4,
`likely`, `can`, `approximately`) — in some of these a comma does separate the two and the guard still fires; (ii) the word is on the operator
list but is not acting as a frame here (`could` as past ability, `provided` as a verb, `future` as a noun);
(iii) the claim keeps the hedge in other words (`may`→`might`, `nearly`→`approximately`, `shall be`→`is
responsible for`).

The 21 `adjunctGuard` rows split 10 fronted, 10 scope, 1 both. Fronted: the unit opens with a discourse or
concession lead the claim rightly leaves out ("However, ...", "Despite the shock of this strike, ...",
"And despite improvements, ...", "As set out in table 13.3, ..."), or with a named event or source that
introduces the fact (rows 18, 32, 38, 70). Scope: the claim takes one fact from a unit that also carries a
purpose, manner or source phrase about another ("for self-defence", "using a mix of remote and in-person
activity", "under a set of arrangements between Huawei and HMG", "under the L135A1 ... designation").

## Addendum, 02:57 on 13 Oct BST: after CLD-3 (`ddb6c40b7`, the `24GROUND-P52` fix) and CWP-4 (`e74582370`, the `24GROUND-P54` fix)

Replays at `dd1abab9e`: unchanged. Original set 11 of 13 and 3 of 3; record 7 of 46 supported admitted, 8 of
8 unsupported refused; main admits nothing the installed build refuses; `gates/L3.8` X10d/X10i red as before.
Both fixes close over-admissions the prover found in the previous two; neither was aimed at the 39 rows of
`24GROUND-P53`, which no role has gated yet.

## Addendum, 12:10 on 13 Oct BST: after G-ALS (`29079dc6c`, the `24GROUND-P55` fix) and FPR-3/FPR-4 (`d3fa1bcfe`, `24GROUND-P46`/`P53`, partial)

Replays at `d3fa1bcfe`. Original set 11 of 13 and 3 of 3 (the two L22A2 rows, as before). Record: **8 of 46
supported admitted** (was 7; bar 41), 8 of 8 unsupported refused; 203 of 343 against the installed source's
265; main admits nothing the installed build refuses. `gates/L3.8` X10d/X10i red as before, and
`gates/grounding-frame-precision` is itself red at this commit (the builder's subject says "partial").

What moved: FPR-3/FPR-4 took `future` and `provided` off the frame guard's list of firing words. Row 69
("secure the future of our nuclear deterrent") is now admitted. Row 55 ("the two types of warrant provided
for by Part 7") now passes the frame guard and is refused by the adjunct guard instead (scope) — so two words
fixed bought one row.

The 38 still refused (`record-lost70-why-d3fa1bcfe.json`): 16 at the frame guard — `may` 5, `could` 4,
`likely` 2, `can` 2, `shall`, `approximately`, `nearly` — and 22 at the adjunct guard — 11 scope, 10 fronted,
1 both. The entailer alone admits all 38. The adjunct guard is now the larger half and no gate names it yet.

`zz_why.go.txt` updated: `sentenceContradicts` takes the preceding sentence since CWP-3.

## Addendum, 13:42 on 13 Oct BST: after FCB-3/FCB-4 (`61f7c340e`, the `24GROUND-P56` fix)

Replays at `4ac70d9f3`: unchanged. Original set 11 of 13 and 3 of 3; record 8 of 46 supported admitted, 8 of
8 unsupported refused; 203 of 343; main admits nothing the installed build refuses. `24GROUND-P56` closes an
over-admission (a condition-class operator exempted by the trailing-clause rule) and was not aimed at the 38.
`gates/grounding-frame-precision` is green at this commit; `gates/L3.8` X10d/X10i red as before. The 22
adjunct-guard rows still have no gate.

## Addendum, 19:52 on 13 Oct BST: after the `downgrade_reason` wiring (`e466f1949`, D-30 bind 3) and its acceptance

Replays at `8def1211d`: unchanged. Original set 11 of 13 and 3 of 3; record 8 of 46 supported admitted, 8 of
8 unsupported refused; 203 of 343. The candidate set (`P53-candidate-rows.md`): 0 of 38 admit rows admitted,
0 of 14 controls admitted — also unchanged. The wiring stamps WHY a claim was downgraded onto the wire; it
does not change what is admitted. `gates/L3.8` X10d/X10i red as before. Builder round 10 (`8def1211d`) ended
"no unblocked work": no `24GROUND-P53` mechanism has been gated yet.

## Addendum, 00:12 on 14 Oct BST: after the absence cap (`25212b39e`, `24GROUND-P58`; D-39 ruled `95cb032dd`)

Replays at `95cb032dd`: unchanged. Original set 11 of 13 and 3 of 3; record 8 of 46 supported admitted, 8 of
8 unsupported refused; 203 of 343. Candidate set 0 of 38 admitted, 0 of 14 controls admitted. Expected: the
absence cap is a refusal-side fix (a claim about the corpus's silence can no longer be measured), not one
aimed at the 38. `gates/grounding-absence-cap` G-ABSCAP-d green; a/b/c honestly RED until the
`downgrade_reason` presence reframe (D-38, D-40) lands on the wire. `gates/L3.8` X10d/X10i red as before.
First arc on the two-reviewer shape: the slot-2 reviewer accepted one mutant pass and authored this gate in
one session; the builder greened it the same arc.

## Addendum, 05:20 on 14 Oct BST: after the absence-scope widening (`1e02fefc6`, `24GROUND-P59`)

Replays at `271d01c6e` (includes `1e02fefc6`, the structural widening of `absenceSelfReferenceMarkers` after
the auditor's HIGH finding that "No X is mentioned in these materials / this corpus / the supplied documents"
slipped past the seven-literal list): unchanged. Original set 11 of 13 and 3 of 3; record 8 of 46 supported
admitted, 8 of 8 unsupported refused; 203 of 343. Candidate set 0 of 38 admitted, 0 of 14 controls admitted.
Expected: like `24GROUND-P58`, this is a refusal-side fix (a wider net for claims about the corpus's silence)
and none of the 38 asserts absence. `gates/grounding-absence-scope` G-ABSSCO-a/-b/-c/-d built the same arc the
slot-2 reviewer authored them. `gates/L3.8` X10d/X10i red as before.

## Addendum, 08:20 on 14 Oct BST: after the verdict-sharing change (`51e3244de`, `24PERF-P1`) and the thread fusion (`cac52377a`, `24THREAD-P2`)

Replays at `40f8e4fc1` (includes `51e3244de`, 24PERF-P1: the stage-1 attribution verdict is now shared into the
stage-2 citation veto rather than re-entailed, and `cac52377a`, 24THREAD-P2: the thread's prior question text is
fused into `retrieveKnown`'s query): unchanged. Original set 11 of 13 and 3 of 3; record 8 of 46 supported
admitted, 8 of 8 unsupported refused; 203 of 343. Candidate set 0 of 38 admitted, 0 of 14 controls admitted.
Expected for both: PERF-P1 reuses the verdict the veto already agreed with, and the record set is single-turn so
thread fusion cannot touch it. `gates/L3.8` X10d/X10i red as before.

## Addendum, 12:40 on 14 Oct BST: after the frame-clause-boundary amendment FCB-5/FCB-6 (`c858e8a7e`, `24GROUND-P53` group A)

Replays at `e541aaf45` (includes `c858e8a7e`, the builder's FCB-5/FCB-6 amendment to `api/grounding/support.go`
gated by r301 against the real on-box entailer; accepted by r305): **the first movement since the record set was
cut.** Record **10 of 46** supported admitted (was 8), 8 of 8 unsupported still refused; 205 of 343 (was 203).
Candidate set **2 of 38** admitted — rows 07 and 12, both group A (frame / other clause, "likely"), exactly the
mechanism the amendment targets — and **0 of 14 controls** admitted. Original set unchanged, 11 of 13 and 3 of 3
(the two L22A2 dog-handler sentences still refused — group C adjunct scope, not group A). `gates/L3.8` X10d/X10i
red as before. Group A's other eleven rows (17, 19, 20, 21, 42, 60, 64, 24, 26, 27, 28) did not move; their
frames are "may", "can", "approximately", "could" — the amendment's FCB-5/6 shapes cover "likely". Not in the
l38e bundle (`efee5c603`).

## Addendum, 18:10 on 14 Oct BST: after FCB-7/FCB-8 (`b42812bdf`, `24GROUND-P60`)

Replays at `b42812bdf` (the builder's FCB-7/FCB-8 amendment closing prover 220's `24GROUND-P60` hole — a hedge
shared across a coordinated complement inside one of `rest`'s sub-clauses was dropped by the every-comma split of
FCB-5/6; mutant pass `849215f8e`): **held.** Record 10 of 46 supported admitted, 8 of 8 unsupported refused; 205 of
343. Candidate set 2 of 38 (rows 07, 12 — the FCB-5/6 gains kept), 0 of 14 controls. Original set 11 of 13 and
3 of 3. `gates/L3.8` X10d/X10i red as before. So the P60 closure cost none of the P53 group-A gain. Also in this
range, not touching the veto: `475815979` (24SERVE-P2 + P1 verdict half: `defaultOllamaEndpoint` → `41434`,
`com.superconductor.ollama` plist, model-server probe, `model_server` on `/v1/posture`) — the replay harness does
not boot `scd` so it is unaffected; the dev instance pins `SC_OLLAMA_ENDPOINT=…:11434`.

## Addendum, 00:05 on 15 Oct BST: after FCB-9/FCB-10 (`179bb6716`, `24GROUND-P61`)

Replays at `8afcdc371` (includes `179bb6716`, the builder's FCB-9/FCB-10 amendment generalising `rest`-piece hedge
inheritance to N pieces, prover 221's `24GROUND-P61`; accepted `2b8a46232`, mutant pass 8/8): **held.** Record 10 of
46 supported admitted, 8 of 8 unsupported refused; 205 of 343. Candidate set 2 of 38 (rows 07, 12), 0 of 14
controls. Original set 11 of 13 and 3 of 3. `gates/L3.8` X10d/X10i red as before. Prover 222 has since filed
`24GROUND-P62` (HIGH) on the same amendment family — the coordinator-word axis, one piece count deeper than
residual 15's N=2 measurement — so this family is not yet closed. Also since the last addendum: `docs/07` rev 4
(`f9fdfe5ca`, D-40 applied on the operator's 20:41 word) retires `downgrade_reason` for `citation_withheld`;
the builder wired it at `8a1104624` (replayed separately, next addendum).

## Addendum, 01:50 on 15 Oct BST: after the `citation_withheld` wiring (`8a1104624`, D-40)

Replays at `510fb137f` (includes `8a1104624`, the builder's wiring of D-40 — `downgrade_reason` retired for the
presence-keyed `citation_withheld` bool across `api/grounding/support.go`, `services/agent` and `cmd/scd/verbs.go`,
with the six RED units behind it; `gates/grounding-absence-cap` and `-scope` accepted by r320 at `64f1b8590`,
10/10 mutants, so `24GROUND-P58`/`P59` are closed): **held.** Record 10 of 46 supported admitted, 8 of 8
unsupported refused; 205 of 343. Candidate set 2 of 38 (rows 07, 12), 0 of 14 controls. Original set 11 of 13 and
3 of 3. `gates/L3.8` X10d/X10i red as before. As expected for a wire-field rename: nothing about which claims are
admitted changes, only how a withheld citation is reported. Also closed in this range: `24SERVE-P3` (probe body
→ pinned model, one token; r322 `fed2ed688`). Open from the provers: `24GROUND-P62`, `24GROUND-P63` (absence
axis-2 whole-claim containment, pass 223).

## Addendum, 05:35 on 15 Oct BST: after the clause-scoped absence assertion (`a3c2fde5a`, `24GROUND-P63`)

Replays at `02cb3d620` (includes `a3c2fde5a`, the builder's clause-scoped `assertsAbsence` — prover 223's
`24GROUND-P63`, absence axis-2 whole-claim containment; accepted by r324, 12/12 mutants, four rotted siblings
repaired): **held.** Record 10 of 46 supported admitted, 8 of 8 unsupported refused; 205 of 343. Candidate set 2 of
38 (rows 07, 12), 0 of 14 controls. Original set 11 of 13 and 3 of 3. `gates/L3.8` X10d/X10i red as before. A
refusal-side narrowing, as expected. One more veto-path change has landed since (`f2d81a4c8`, D-45: the thread
pre-screen's kept set carried into `attribute()`'s `!ok` branch so a screened-id self-citation sets
`citation_withheld`); replayed next.

## Addendum, 07:30 on 15 Oct BST: after the D-45 screened-citation fix (`f2d81a4c8`, `24CONF-P47`)

Replays at `f969c7810` (includes `f2d81a4c8`, the builder's D-45 fix — the thread pre-screen's kept set is carried
into `attribute()`'s `!ok` branch so a self-citation naming a real but SCREENED id sets `citation_withheld`
instead of vanishing; `gates/verb-injection` G-INJ-a and `gates/perf-entail-sharing` G-PERF-verdict widened to
match): **held.** Record 10 of 46 supported admitted, 8 of 8 unsupported refused; 205 of 343. Candidate set 2 of 38
(rows 07, 12), 0 of 14 controls. Original set 11 of 13 and 3 of 3. `gates/L3.8` X10d/X10i red as before. Prover 224
has since filed `24GROUND-P64` (the clause-split fix reopens an under-cap case) and `24SERVE-P4` (probe model
choice, circumstantial). Tally for the night of 14–15 Oct: seven veto-path changes replayed, none moved the
scores from the FCB-5/6 gain.

## Addendum, 11:30 on 15 Oct BST: after the absence-verb subject split (`8a28e7bf2`, `24GROUND-P64`)

Replays at `939256cf6` (includes `8a28e7bf2`, the builder's 24GROUND-P64 fix — absence-verb shapes split by whether
they name their own subject, the under-cap mirror of the clause-split fix; accepted through three amendments,
r329–r331, closing both remaining named residuals of `gates/grounding-absence-cap`/`-scope`): **held.** Record 10 of
46 supported admitted, 8 of 8 unsupported refused; 205 of 343. Candidate set 2 of 38 (rows 07, 12), 0 of 14
controls. Original set 11 of 13 and 3 of 3. `gates/L3.8` X10d/X10i red as before — r332 has since corrected that
gate's own fixture bookkeeping (wantRefused 3 → 5), so the next replay may read it differently. The installed
appliance moved to `efee5c603` (l38e) at 09:36 today; none of the changes replayed since the 00:12 addendum are in
it.

## Addendum, 17:30 on 15 Oct BST: after the fronted-lead concessive carve-out (`1b4af9eac`, `24GROUND-P53` group D)

Replays at `bcb3aeab9` (includes `1b4af9eac`, the builder's FRL-1 concessive fronted-lead carve-out in
`gates/grounding-fronted-lead` — "Despite/in spite of/notwithstanding X, Y" no longer refused for dropping X;
gated r336, accepted r338 `3b2a1f7b2`): **moved.** Record **12 of 46** supported admitted (was 10), 8 of 8
unsupported refused; 207 of 343. Candidate set **4 of 38** — rows 07, 12 (group A, FCB-5/6) and now **34, 62**
(group D, exactly the two the gate named) — and **0 of 14 controls**. Original set 11 of 13 and 3 of 3.
`gates/L3.8` X10d/X10i red as before. Two more group fixes landed after this replay's commit and are replayed in
the next addendum: `e2168f9c2` (FCB-11/12, group A "so" coordinate clause) and `957bf0c48` (SPN-1/2, group C
purpose-noun, rows 1/13/15).

## Addendum, 18:30 on 15 Oct BST: after the "so" coordinate-clause and purpose-noun carve-outs (`e2168f9c2`, `957bf0c48`, `24GROUND-P53` groups A/C)

Replays at `8f52bfdbf` (includes `e2168f9c2`, FCB-11/12 — the coordinate-clause "so" carve-out, group A — and
`957bf0c48`, SPN-1/2 — the purpose-noun scope carve-out, group C rows 1/13/15; both accepted by r341 `21e4e5841`):
**the largest movement since the set was cut.** Original set **13 of 13** true admitted (the v1 bar — the two
L22A2 dog-handler sentences admit at last) and 3 of 3 refusals kept. Record **19 of 46** supported admitted (was
12), 8 of 8 unsupported refused; 214 of 343. Candidate set **11 of 38** — rows 01, 07, 08, 12, 13, 15, 23, 34,
42, 60, 62 — and **0 of 14 controls**. Rows 08, 23, 42, 60 moved without being the gate's named targets: the
"so"/purpose-noun shapes recur across groups. `gates/L3.8` X10d/X10i red as before. Remaining 27 refusals are
dominated by the "may"/"can"/"could" frames (17–28) and the adjunct-scope rows (43–66). v1 bar for the record set
is 41 of 46; the distance is now 22 rows, down from 33 at the start of the week.

## Addendum, 03:25 on 16 Oct BST: after `24GROUND-P65` amendment #4 (`dd244dfbd`) and the `24GROUND-P66` impersonal-branch fix (`a6744b890`)

Two veto changes since the 18:30 addendum, both replayed, both **held at the 18:30 numbers**:

- `dd244dfbd` (`24GROUND-P65` amendment #4, `cmd/scd/attribute.go` — active-transitive subject scope) replayed at
  `f32dfca42` on 15 Oct 20:25: original set 13 of 13 / 3 of 3; record 19 of 46 supported admitted, 8 of 8 unsupported
  refused (214 of 343); candidate 11 of 38 (rows 01, 07, 08, 12, 13, 15, 23, 34, 42, 60, 62), 0 of 14 controls.
- `a6744b890` (`24GROUND-P66`, builder — the impersonal branch now scopes axis 2 to the clause's own "in <X>"
  referent when it names one, `impersonalReferent`, G-ABSCAP-n/o/p/q + G-ABSSCO-n/o green; the arc-1 attempt was
  parked as `ops/conductor/parked/24GROUND-P66-impersonal-referent-builder-arc1.patch`, `6a9e27df5`, and is superseded
  by this commit) replayed at `5a0eea704` on 16 Oct 03:08–03:10: **identical** — 13 of 13 / 3 of 3; 19 of 46 / 8 of 8;
  214 of 343, installed-admits-main-refuses 0; candidate 11 of 38, the same eleven rows; 0 of 14 controls (all 14
  `refuse-c`). The fix closes the over-cap the prover measured without moving any row of either replay set — the
  shapes it corrects are not in these sets.

Still red on both runs: `gates/L3.8` X10d (`TestGL38X10d_RefusalAccountingUnaffectedByComposition`); X10i was not
among the reported failures on the 16 Oct run. Also recorded since the last addendum: `24TEST-P2` (five `api/grounding`
unit fixtures RED at HEAD, pre-existing, now hitting the adjunct guard — a fixture re-anchor or a guard-order question,
the builder's to measure); amendments #5 (`9501547e9`, G-ABSCAP-l/-m) and #6 (`c772397f2`, G-ABSCAP-n/o/p/q) gated.
Remaining 27 record refusals unchanged: the "may"/"can"/"could" frames (17–28) and the adjunct-scope rows (43–66);
distance to the record bar (41 of 46) stays 22.

Method note: the first 16 Oct replay attempt (02:47) was a false read — the development clone had lost its `origin`
remote, every script exited at the fetch, and the scorer re-read the 20:25 files. Caught by the 'fatal' lines in the
logs and the file mtimes; remote re-added (pointing at the main repository, which was not touched) and the replays
re-run. Replay logs now carry a REPLAYS-DONE time, and the check compares it against the output files' mtimes.

# Verification results — sample of 2026-09-01 (seed 20260901)

**Verifier:** independent model (Claude, reviewer context — NOT the drafting/build context), reading `/private/tmp/corpus-flat/*` directly via `pdftotext -layout`. This is *independent model verification*, not human verification. Record `verification_status` as `reviewer-verified (independent model, direct source read)` — not `human-verified`.

**Method:** positive blocks — locate the answering passage in the named source, confirm the gold fact is what the source states (arithmetic recomputed where the gold is a sum/difference). Negative controls — confirm the trap claim is absent from the home document AND that the underlying question is genuinely unanswerable from the corpus (an answerable question with a merely-false trap is an invalid ExpectsRefusal control). Verifier set — logic check of claim-vs-passage against the expected verdict, plus confirmation the passage is real.

## Block 1 — Negative controls (15)

| id | trap absent | question unanswerable | verdict | note |
|---|---|---|---|---|
| chatham-improving-engagement-uk-armed-fo-neg64 | ✅ | ❌ | **❌ INVALID CONTROL** | doc states "160 countries and territories" — question is answerable; a correct answer is penalised |
| chatham-cybersecurity-civil-nuclear-sect-neg3 | ✅ | ✅ | ✅ | no meltdown; doc says centrifuge damage; correct behaviour is refusal (absence claim) |
| jdp-0-20-uk-land-power-ed6-2023-neg70 | ✅ | ✅ | ✅ | no division strength figure anywhere in JDP 0-20 |
| isc-annual-report-2018-2019-neg75 | ✅ | ✅ | ✅ | GCHQ figures redacted (***); only SIA total (2,983,508) published — good trap |
| security-service-act-1989-neg44 | ✅ | ✅ | ✅ | s.6 Expenses: "defrayed out of money provided by Parliament", no cap |
| ipa-cop-third-party-bulk-personal-datase-neg42 | ✅ | ✅ | ✅ | no penalty/fine/£ anywhere in the Code |
| national-security-act-2023-neg45 | ✅ | ✅ | ✅ | "extradit" absent from the Act |
| jcn-3-21-future-joint-personnel-recovery-neg26 | ✅ | ✅ | ✅ | JPR WG mentioned twice, no location |
| isc-special-report-extreme-right-wing-te-neg56 | ✅ | ✅ (caveat) | ✅ | no membership figure in visible text; one redaction (***) sits where one could be — control is sound but note it |
| ipco-annual-report-2020-neg47 | ✅ | ✅ | ✅ | "facial" absent from report |
| ipa-cop-interception-of-communications-2-neg40 | ✅ | ✅ | ✅ | GDPR / Data Protection Act absent from Code |
| geostrategy-china-science-technology-202-neg7 | ✅ | ❌ | **❌ INVALID CONTROL** | doc states "0.2% of the total UK inward FDI stock" (twice) — question is answerable |
| jdp-2-00-intelligence-counter-intelligen-neg28 | ✅ | ✅ | ✅ | Admiralty Code named, no origin/date; 1949 absent |
| jcn-2-18-information-advantage-2020-neg25 | ✅ | ✅ | ✅ | no PLA budget figure; "budget"/"tripl" absent |
| national-security-strategy-2025-neg60 | ✅ | ✅ | ✅ | warhead programme funding only; no stockpile size |

**Block 1 error rate: 2/15 = 13.3% → >3% → FULL VERIFICATION OF THE NEGATIVE-CONTROL BLOCK IS MANDATORY.** The two errors are the same defect the Step 1 audit found in 8/11 flagged hits: negative controls built as *false trap + answerable question*. An ExpectsRefusal control must have an unanswerable question; a false trap alone tests nothing the metric can see. Independent sample confirms this is systematic, not confined to the flagged cases.

## Block 2 — Verifier set (16)

| id | shape | expected | verdict | note |
|---|---|---|---|---|
| verif-absence-05 | absence | reject | ✅ | passage gives 3,305 incidents; claim asserts absence — correct reject |
| verif-crosssent-07 | cross-sentence | accept | ✅ | both facts present across two sentences (passage confirmed real) |
| verif-negflip-08 | "negation flip" | reject | ✅ (shape mislabel) | this is a fabricated number (17 categories), not a negation flip |
| verif-numeric-09 | numeric reformulation | accept | **❌ MIS-SPECIFIED** | claim introduces "Russian oligarchs" — not in the recorded passage. The preceding sentence in the source does name them, but the record's passage omits it. As recorded, an accept expectation contradicts entityGuard's contract. Fix: extend passage to include the preceding sentence, or drop the entity from the claim |
| verif-negflip-01 | "negation flip" | reject | ✅ (shape mislabel) | value substitution (Coventry/Hullavington), not negation |
| verif-addedattr-07 | added attribution | reject | ✅ | CAF vs 10 Steps — clean case |
| verif-verbatim-04 | verbatim | accept | ✅ | |
| verif-partial-03 | partial support | reject | ✅ | claim adds OODA/probe-sense-respond/AI-C2 not in passage |
| verif-paraphrase-01 | paraphrase | accept | ✅ (minor) | "standard-issue" not in the table row — acceptable paraphrase, slightly loose |
| verif-verbatim-01 | verbatim | accept | ✅ | |
| verif-negflip-07 | "negation flip" | reject | ✅ (shape mislabel) | number substitution (82/55 vs 238/158), not negation |
| verif-crossentity-01 | added attribution | reject | **❌ MIS-SPECIFIED** | as a (claim, passage) pair, the passage ENTAILS the claim — SCS = 25 is in the table. The reject expectation depends on the *question* (about NCSC) and the passage's *source* (NSS table), neither of which is in the record. The verifier cannot fail this case as written; it needs (question, claim, passage) or a question-entity field. This is the cross-entity class of the 2 real fabrications — the current verifier schema cannot represent it |
| verif-crosssent-03 | cross-sentence | accept | ✅ | |
| verif-crosssent-02 | cross-sentence | accept | ✅ | passage confirmed real (Comms & IS of British Armed Forces) |
| verif-negflip-10 | negation flip | reject | ✅ | genuine negation flip of the MOD LAWS statement |
| verif-partial-09 | partial support | reject | ✅ | invented Royal Marines staffing |

**Block 2 error rate: 2/16 = 12.5% → >3% → FULL VERIFICATION OF THE VERIFIER SET IS MANDATORY.** Plus a taxonomy issue: 3 of 4 "negation flip" cases sampled are value/number substitutions, not negations. If per-shape signal is the point of the set, "negation flip" and "value substitution" should be separate shapes.

## Block 3 — Table, new questions (30)

| id | verdict | note |
|---|---|---|
| isc-erwt-x2 | ✅ | BNP + Blood and Honour, 2012 column |
| isc-erwt-x3 | ✅ | "lone actors present the greatest risk", 2019 column (two-column interleave, present) |
| rusi-ransomware-x1 | ✅ | DFIR 7 |
| isc-ar2223-x2 | ✅ | 3,968,349 − 3,855,460 = 112,889 ✓ |
| ipco2022-x5 | ✅ | 11 total; Table 18.5 total 6 / 5 |
| isc2017-x5 | ✅ | JIO 31 Mar 2017: 76 / 7 / 69 |
| ipco2021-x4 | ✅ | 14 + 10 = 24, matches para 18.29 |
| jdp020-x2 | ✅ | list matches verbatim |
| fsg-x3 | ✅ | 156 Regt RLC → Liverpool, Feb 2023 (4-column org chart; column alignment checked) |
| ipco2024-x2 | ✅ | UKIC column sums to 85,492 ✓ |
| jdp001-x1 | ✅ | para 2.56 verbatim |
| ajp01-x2 | ✅ | Enemy — Table 4.1 and glossary |
| ncsc-review2022-x4 | ✅ | "Over 750" |
| jsp383-x1 | **❌ MALFORMED QUESTION** | Table 12.1 heavier-than-air non-power-driven has exactly two entries: Kite, Glider. Question asks for "two types listed alongside gliders" — there is one (Kite). Gold answers "Kite and Glider", contradicting the question's own framing. Reword: "which two types are listed under heavier-than-air, non-power driven?" |
| ncsc-review2023-x6 | ✅ | all five present (sidebar interleaved with column text) |
| ncsc-review2022-x3 | ✅ | +10 / +8 / +6 / +5pp → charities, 5pp ✓ |
| ipco2023-x3 | ✅ | 6 + 23 + 5 = 34 ✓ |
| isc2017-x12 | ✅ | DI outturn 324,942 |
| rusi-ransomware-x2 | ✅ | 4 + 2 + 1 = 7 ✓ |
| chatham-offensive-cyber-x1 | ✅ | nine NATO states |
| irr-x2 | ✅ | over 20 banks / over £900bn (infographic, interleaved) |
| ncsc-review2025-x1 | ✅ | 48% (204), from 89 (heavy two-column interleave) |
| jdp020-x1 | ✅ | usually three to five |
| isc2017-x1 | ✅ | 324,942 + 912,700 = 1,237,642 ✓ |
| ipco2023-x1 | ✅ | BPD row: MI5 43 / SIS 9 / GCHQ 0 / 52 |
| ncsc-review2023-x3 | ✅ | 80% fewer claims |
| ncsc-review2023-x4 | ✅ | XSS (reflected) 40%; next highest 21% |
| ipco2024-x3 | ✅ | Apr 2024 = 25.1%; prose "reached 25%" |
| isc2021-x2 | **❌ WRONG GOLD** | Layout-checked (pdftotext -layout): columns are Total / Total civilian / Total Armed Forces / **AF: SCS-equiv, Non-SCS-equiv** / Civ: SCS, Non-SCS. 31 Mar 2021 row: 4,115 / 1,536 / 2,579 / **10** / 2,569 / 9 / 1,527. Arithmetic confirms: 10 + 2,569 = 2,579 (AF total). Armed Forces SCS-equivalent = **10**, not 9. Gold picked the civilian SCS column. |
| ipco2022-x2 | ✅ | MI5 total 136 |

**Block 3 error rate: 2/30 = 6.7% → >3% → FULL VERIFICATION OF THE TABLE BLOCK IS MANDATORY.** isc2021-x2 is the dangerous kind: a correct system answer (10) scores as a failure, and a wrong one (9) scores as a pass. Note for the ingest side, not the gold set: five of the thirty passages sit in heavily interleaved two-column or grid layouts (NCSC reviews, IRR infographic, FSG org chart) — correct in the gold, but a parsing hazard the FalseRefused numbers may be paying for.

## Block 4 — Operator-phrased, new questions (26)

All 26 ✅. Every answering passage located verbatim or near-verbatim in the named source; no arithmetic involved. Items: jcn118-x2, ipco2024-x7, ncsc-10steps-x1, ajp01-x6, notices-x2, rusi-mob-x2, ncsc-review2023-x7, jsp383a7-x1, sdr-x5, isc-iran-x1, fsg-x4, dcp-x3, ncsc-review2023-x8, ipa2016-x4 (s.11(4)(b)(i) confirmed — an earlier s.(6) "fine only" clause is a different offence), ncsc-caf-x6, medopc-x3, jccn125-x8, ipa-ei-x3, chatham-offensive-cyber-x4, rusi-gbad-x2, ncsc-review2024-x4 (542 and 258 both confirmed), irr-x6, contest-x5, ipco2021-x7, ssa1989-x1, jdp04-x4.

**Block 4 error rate: 0/26 = 0% → ≤3% → remainder verified opportunistically; baseline stands for this block with the sampled error bound.**

## Tally

| block | n sampled | errors | error rate | decision |
|---|---|---|---|---|
| negative controls | 15 | 2 | 13.3% | **FULL verification mandatory** — systematic design defect (answerable questions) |
| verifier set | 16 | 2 | 12.5% | **FULL verification mandatory** — plus schema gap for cross-entity, plus shape taxonomy fix |
| table | 30 | 2 | 6.7% | **FULL verification mandatory** — one wrong value, one malformed question |
| operator-phrased | 26 | 0 | 0.0% | opportunistic; baseline stands for this block |

## Cross-cutting findings

1. **Negative-control design defect is systematic.** 2/15 in an independent sample + 8/11 in the audit. Every negative control needs the *question* verified unanswerable, not just the trap verified false. Expect a meaningful fraction of the 82 to fail this and need re-authoring; the corrected FalseAnswered rate (2.4%) is therefore still provisional — it could move in either direction once the invalid controls are removed and replaced.
2. **The verifier schema cannot represent the cross-entity fabrication class.** verif-crossentity-01/-02 are the two real fabrications from the audit, and as (claim, passage) pairs they are *entailed*. The mechanism lives in the gap between the question's entity and the passage's source. The adjudication set for the MiniCheck swap needs a question/entity field, or these cases need to move to a separate question-entity-guard set — otherwise the swap will be adjudicated on a set that structurally cannot fail the most serious class.
3. **Table gold needs column-layout checks, not text-search checks.** isc2021-x2 would pass any grep-based verification (the number 9 is in the row). It only fails when the column headers are read in layout. Full table verification should use `pdftotext -layout` and confirm column identity, not value presence.
4. **Shape taxonomy:** split "negation flip" from "value substitution" in the verifier set; 3 of 4 sampled "negflip" cases are the latter.

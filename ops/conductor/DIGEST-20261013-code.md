# Conductor digest — 2026-10-13

| time | arc | role | exit | new commits |
|---|---|---|---|---|
| 01:42 | 1 | reviewer | 0 | be0f01e75 REVIEWER r29 (surface/code): gate G-CODEz RED -- 24CODE-P22's "one writer at a time" ruling on 24CODE-P21; [dirty:4] |
| 02:01 | 1 | builder | 0 | e00fcccb6 BUILDER b28 (surface/code): REPORT-CODE-b28.md -- G-CODEz green, next is reviewer's mutant pass;b3ef33ef1 BUILDER b28 (surface/code): 24CODE-P22's in- [dirty:4] |
| 02:35 | 2 | reviewer | 0 | 7845c8051 REVIEWER r30 (surface/code): REVIEW-CODE-r30.md -- G-CODEz mutant pass, one vacuous mutant found and repaired, all five RED;3106d4566 REVIEWER r30 (su [dirty:4] |
| 02:47 | 2 | builder | 0 | 5a33b6df0 BUILDER b29 (surface/code): REPORT-CODE-b29.md -- no new builder-lane work, confirm green; [dirty:4] |
| 03:17 | 3 | reviewer | 0 | 8cdeb0695 REVIEWER r31 (surface/code): REVIEW-CODE-r31.md -- write up G-CODEaa/ab/ac's RED pass; correct three-round-stale ledger status on 24CODE-P16 and 24COD [dirty:4] |
| 03:40 | 3 | builder | 0 | 42ff64262 BUILDER b30 (surface/code): REPORT-CODE-b30.md -- G-CODEaa/ab/ac green, next is reviewer's mutant pass;1db5a3f5a BUILDER b30 (surface/code): D-9's rec [dirty:4] |
| 03:58 | 3 | prover | 0 | 8a235356f PROVER PASS 8 (surface/code): 24CODE-P23 (HIGH) -- POST /v1/code/check is a second, wire-reachable mirror writer that 24CODE-P22's "one writer at a ti [dirty:4] |
| 05:14 | 4 | reviewer | 0 | 442d0789d REVIEWER r32 (surface/code): REVIEW-CODE-r32.md -- rot repair, G-CODEaa/ab/ac mutant pass, D-C1/24CODE-P24, G-CODEad gated RED;c89b3d40f REVIEWER r32  [dirty:4] |
| 05:34 | 4 | builder | 0 | 2fe493901 BUILDER (surface/code): REPORT-CODE-b31 — D-10 check-running flag, G-CODEad green;36abc0481 BUILDER (surface/code): D-10 check-running flag — runCheck [dirty:4] |
| 06:13 | 5 | reviewer | 0 | 4177167f2 REVIEWER r33 (surface/code): REVIEW-CODE-r33.md -- G-CODEad mutant pass (7/7 RED), 24CODE-P24 ACCEPTED, 24CODE-P23 CLOSED;26c9752f3 REVIEWER r33 (surf [dirty:4] |
| 06:40 | 5 | builder | 0 | f1e5c3e04 BUILDER b32 (surface/code): L5.8 Code surface round 2 -- one-thing-at-a-time, structured refusals, honest Discard, workspace-side refs, check target,  [dirty:4] |
| 07:04 | 5 | auditor | 0 | 2ccbf369d AUDITOR: surface/code -- fifth conformance pass, AUDIT-CONFORM-2026-10-13B-CODE.md; [dirty:4] |
| 07:29 | 6 | reviewer | 0 | 5c354d127 REVIEWER r34 (surface/code): REVIEW-CODE-r34.md -- 24CODE-P17 ledger row corrected (24CODE-P26), 24CODE-P19 gated RED (D-11 zeroize-pause lever, G-COD [dirty:4] |
| 07:38 | 6 | builder | 0 | none [dirty:6] |
| 08:02 | 6 | prover | 0 | f7a100991 PROVER PASS 9 (surface/code): 24CODE-P27 (HIGH) -- openWorkspace/closeSession never consult checkRunning (or taskRunning); RunCheck's real sandboxed s [dirty:4] |
| 08:49 | 7 | reviewer | 0 | 9232a115b REVIEWER r35 (surface/code): REVIEW-CODE-r35.md -- G-CODEae mutant pass (24CODE-P19/P18 DONE), 24CODE-P27 gated RED (G-CODEaf, D-C2);ca5d21860 OPERATO [dirty:4] |
| 09:10 | 7 | builder | 0 | 9a229ae45 BUILDER b34 (surface/code): REPORT-CODE-b34.md -- 24CODE-P27 writeup, gate-vs-working-tree gotcha;4c34cee43 BUILDER b34 (surface/code): 24CODE-P27 --  [dirty:4] |
| 09:53 | 8 | reviewer | 0 | 298a80e9e REVIEWER r36 (surface/code): REVIEW-CODE-r36.md -- writeup;41808009d REVIEWER r36 (surface/code): OPEN-FINDINGS.md -- 24CODE-P27 closes (G-CODEaf DONE [dirty:4] |
| 10:21 | 8 | builder | 0 | aa46d4143 BUILDER b35 (surface/code): REPORT-CODE-b35.md -- 24CODE-P28 writeup, ending/superseded hand-off note;81c5ac535 BUILDER b35 (surface/code): 24CODE-P28 [dirty:4] |
| 10:21 | — | wrapper | 0 | batch 1 complete — +42 commit(s) |
| 10:54 | 1 | reviewer | 0 | 5d5a62d5d REVIEWER r37 (surface/code): OPEN-FINDINGS.md -- 24CODE-P13/24CODE-P26 closed, fix-on-sight;7af22a312 REVIEWER r37 (surface/code): REVIEW-CODE-r37.md  [dirty:4] |
| 11:16 | 1 | builder | 0 | none [dirty:7] |
| 12:49 | 1 | reviewer | 0 | a0dd90bd3 REVIEWER r38 (surface/code): REVIEW-CODE-r38.md -- 24CODE-P29 repair writeup, OPEN-FINDINGS.md status correction;8c2f620ec REVIEWER r38 (surface/code) [dirty:4] |
| 12:59 | 1 | builder | 0 | 70fff5ffe BUILDER b37 (surface/code): REPORT-CODE-b37.md -- no new builder-lane work, confirm green; [dirty:5] |
| 14:39 | 1 | reviewer | 0 | 10727625d REVIEWER r39 (surface/code): REVIEW-CODE-r39.md -- round writeup;6a0314e84 REVIEWER r39 (surface/code): gates/L5.8 -- CONTRACT + G-L58-a, serving must [dirty:4] |
| 15:00 | 1 | builder | 0 | e9fd9be47 BUILDER (surface/code): REPORT-CODE-b38.md -- round writeup;8f158574e BUILDER (surface/code): api/wire/wire.go -- list the eight /v1/code routes (G-WI [dirty:4] |
| 15:16 | 2 | reviewer | 0 | 65b99e387 REVIEWER r40 (surface/code): REVIEW-CODE-r40.md -- round writeup;c8a4ed259 REVIEWER r40 (surface/code): gates/L5.8/mutants -- G-L58-a hardcode-serving [dirty:4] |
| 15:40 | 2 | builder | 0 | 256e48b76 BUILDER (surface/code): REPORT-CODE-b39.md -- correct Q-CODE-EVAL line, opened mid-round;c79426df5 BUILDER (surface/code): REPORT-CODE-b39.md -- no ne [dirty:4] |
| 16:10 | 3 | reviewer | 0 | 9d8fcb5b8 REVIEWER r41 (surface/code): gates/code-eval -- CONTRACT + four gates RED, task set + registry entry; [dirty:4] |
| 16:42 | 3 | builder | 0 | 71cec7bc5 BUILDER b41 (surface/code): eval/code_bakeoff.py -- no-argument real-run mode;84b118977 BUILDER b40 (surface/code): Q-CODE-EVAL -- green all four gate [dirty:4] |
| 17:06 | 3 | prover | 0 | 02618962d PROVER PASS 10 (surface/code): 24CODE-P30 (HIGH) -- Q-CODE-EVAL's real-run safety check (/v1/code/_codeeval_models vs SC_CODEEVAL_MODEL) is tautologic [dirty:5] |
| 17:35 | 1 | reviewer | 0 | b0e5323c3 REVIEWER r42 (surface/code): REVIEW-CODE-r42.md -- round writeup;57c27d0c6 REVIEWER r42 (surface/code): gates/code-eval -- re-specify G-CEVAL-a per 24 [dirty:4] |
| 17:50 | 1 | builder | 0 | b1ff3e07c BUILDER b42 (surface/code): REPORT-CODE-b42.md -- round writeup;9a618e70c BUILDER b42 (surface/code): 24CODE-P31 items 1-3 -- withdraw the codeeval le [dirty:4] |
| 18:10 | 2 | reviewer | 0 | a66715159 REVIEWER r43 (surface/code): REVIEW-CODE-r43.md -- round writeup;a48312204 REVIEWER r43 (surface/code): gates/code-eval/mutants -- 11 mutants, accepta [dirty:4] |
| 18:19 | 2 | builder | 0 | none [dirty:5] |
| 18:53 | 3 | reviewer | 0 | c1839b0df REVIEWER r44 (surface/code): REVIEW-CODE-r44.md -- round writeup;5b4b3627a REVIEWER r44 (surface/code): OPEN-FINDINGS.md -- close 24CODE-P16/17/18/19/ [dirty:6] |
| 19:02 | 3 | builder | 0 | 5e44e9c0f BUILDER b43 (surface/code): REPORT-CODE-b43.md -- no gated L3.9 work, no un-built L5.8 item, round writeup; [dirty:6] |
| 19:26 | 3 | prover | 0 | 43d62ac5f PROVER PASS 11 (surface/code): 24CODE-P32 (HIGH-by-property-class, measured-narrow-reach) -- runTaskCheck's session-supersede check (e.mu) and its own [dirty:6] |
| 20:12 | 1 | reviewer | 0 | c31913284 REVIEWER r45 (surface/code): REVIEW-CODE-r45.md -- round writeup;6b1c2f58d REVIEWER r45 (surface/code): OPEN-FINDINGS.md -- progress note on 24CODE-P3 [dirty:5] |
| 20:35 | 1 | builder | 0 | a0e35eb30 BUILDER r44 (surface/code): REPORT-CODE-b44.md -- 24CODE-P32/P33 fix verified, progress note;c8b619d9b BUILDER (surface/code): 24CODE-P32/P33 -- runTa [dirty:5] |
| 21:10 | 2 | reviewer | 0 | 03a71c57a REVIEWER r46 (surface/code): REVIEW-CODE-r46.md -- round writeup;541f2f508 REVIEWER r46 (surface/code): OPEN-FINDINGS.md -- close 24CODE-P21/P22 (ledg [dirty:5] |
| 21:23 | 2 | builder | 0 | 440c93646 BUILDER b45 (surface/code): REPORT-CODE-b45.md -- no gated L3.9 work, no un-built L5.8 item, no owed Q-CODE-EVAL builder step, confirm green; [dirty:5] |
| 21:36 | 3 | reviewer | 0 | 72cc4edf2 REVIEWER r47 (surface/code): REVIEW-CODE-r47.md -- no new gating work, confirm green, note TODO-L3.9.md staleness; [dirty:6] |
| 21:42 | 3 | builder | 0 | none [dirty:7] |
| 22:08 | 3 | prover | 0 | 5bb5769be PROVER PASS 12 (surface/code): 24CODE-P34 (HIGH) -- closeSession/openWorkspace carry no identity check against EACH OTHER: handleCodeClose decodes no  [dirty:7] |
| 22:44 | 1 | reviewer | 0 | 4c38dd52e REVIEWER r48 (surface/code): REVIEW-CODE-r48.md -- round writeup;88759a6bc REVIEWER r48 (surface/code): gates/code -- G-CODEai (D-3 extended) RED, per [dirty:6] |
| 23:36 | 1 | builder | 0 | d4903eac9 BUILDER (surface/code): REPORT-CODE-b47.md -- round writeup, D-C3 scope correction + GCODEai_e fixture bug found;82a365d93 BUILDER (surface/code): ops [dirty:6] |
| 23:44 | 2 | adjudicator | 0 | f640b2919 ADJUDICATOR (surface/code): rule D-C4 -- option 2, D-C3's own option 2 with its site count corrected (census first, GCODEai_e fixture fixed, product f [dirty:6] |
| 00:14 | 2 | reviewer | 0 | 72f4238c4 REVIEWER r49 (surface/code): gates/code -- D-C4's exhaustive supersedes census + GCODEai_e fixture fix; [dirty:6] |
| 00:31 | 2 | builder | 0 | a8653bd01 BUILDER (surface/code): REPORT-CODE-b48.md + TODO-L3.9.md -- round writeup, openWorkspace flip to 58/58 green;4c5ce6726 BUILDER (surface/code): cmd/sc [dirty:5] |
| 01:48 | 3 | reviewer | 0 | 3ee733c79 REVIEWER r50 (surface/code): REPORT-CODE-r50.md -- round writeup, G-CODEai acceptance mutant pass;6199283ec REVIEWER r50 (surface/code): gates/code/CO [dirty:6] |
| 01:56 | 3 | builder | 0 | ffb200e7d BUILDER b49 (surface/code): TODO-L5.8.md round 4 -- Close/Discard and workspace-switch name their session; [dirty:6] |
| 02:22 | 3 | prover | 0 | 1f031f85a PROVER PASS 13 (surface/code): 24CODE-P36 (MED) -- a brand-new openWorkspace can register into codeRoot() mid-shred, measured not asserted; [dirty:6] |

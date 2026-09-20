# AUDIT LOG

Records the last audited commit sha per out-of-loop audit run (`docs/06-AUDIT.md`).

2026-07-21 0c32076 — 4 findings (2 HIGH, 1 MEDIUM, 1 LOW). See AUDIT-FINDINGS-2026-07-21.md. Toolchain: no Go (verdicts READ, not RUN).
2026-07-22 0c32076 — nothing new to audit
2026-07-23 d2eb039 — L1.3 (LIVE Ollama provider) newly accepted; 4 findings (1 HIGH, 2 MEDIUM, 1 LOW). See AUDIT-FINDINGS-2026-07-23.md. Toolchain: no Go (verdicts READ, not RUN; livegate mutants not re-runnable here).
2026-07-23 3274ab8 — META pass: all 8 prior findings verified LIVE and untracked; docs/06 §3 reopen channel has no receptacle (19/21 contracts lack a change log) and no prompt reads AUDIT-*.md. 1 SEVERE. See AUDIT-FINDINGS-2026-07-23-META.md.
2026-07-24 75dd91b — STORE (23STORE-F1 artefact resolver) newly accepted/frozen; 2 findings (2 MEDIUM). G-STOREc's "every named blob" never exercises the config blob (config-drop mutation survives 7/7); accepted unit ships production comments asserting a live anti-corruption guarantee (VerifyArtefact) that is dead-wired. See AUDIT-FINDINGS-2026-07-24.md. Toolchain: no Go (verdicts READ, not RUN).
2026-07-24 cf713b8 — PROVER pass (first under the unmanned loop). Units since 75dd91b: 24SEC-1, 23STORE-F3/F4/F5, 24TRIP-P1; tripwires + §4b intent run. 2 findings: 24REC-P1 (MED — record append-only tripwire's "even raw SQL cannot edit it" is false: raw DDL DROP TABLE/DROP TRIGGER+DELETE destroys the audit trail silently, no trigger fires; at-rest half rests on the UNBUILT L2.3 seal) and 24L24-F4 (OPERATOR question — ledger says docs/02 L2.4 amended with 3 provenance fields, frozen doc unamended; 23META-M1 recurrence). Cleared by execution: traversal 9-shape matrix (C1), two-tier verify seam end-to-end incl. config blob (C2), symlink-in-store non-escalation (C3), tripwire-target teeth (C4). Toolchain: Go 1.26.4 — verdicts RUN, not READ. Tripwires: no-unauth-read PROVEN; append-only PARTIAL (DDL hole); provenance-launder(computed) proxy-gated/effect-not-reached; tier-swap + sandbox-net + seal all unreachable-by-prover (LIVE/unbuilt), seal NEVER proven (L2.3 unbuilt). See AUDIT-FINDINGS-2026-07-24-PROVER.md.
2026-07-24 df110eb — PROVER pass 2. Delta since cf713b8 = 2 commits, 0 new product units (prior findings landed + reviewer round 2). Verified reviewer's G2.2g response to 24REC-P1: honest EFFECT gate (raw 2nd-conn UPDATE/DELETE refused; g22g-drop-triggers mutant RED), scoped to the DML intersection BOTH operator arms agree on — does NOT foreclose either. Re-proved the DDL hole UNCHANGED/OPEN by execution: DROP TRIGGER+DELETE (1→0) and DROP TABLE destroy the trail, Open() silently recreates empty; G2.2g green throughout (never attempts DDL). docs/00 §3 re-read from file confirms the append-only record is the SE-seal's job at rest → 24REC-P1 arm (b) is the intent-anchored reading; L2.3 seal UNBUILT + NEVER proven any pass. Tripwires: 4 deterministic GREEN with teeth re-executed (gstorei/g22a/g22g/g12g mutants all RED); sandbox-net + tier-swap + seal all unreachable-by-prover (LIVE/unbuilt). §4b self-check: no prover self-drift (compressed intent matches docs/00 §2-§3). NO new finding — 24REC-P1 (DML gated, DDL open) + 24L24-F4 stand, awaiting Dave. See AUDIT-FINDINGS-2026-07-24-PROVER2.md.
2026-07-24 90ce5f9 — PROVER pass 3. Delta since df110eb/9dd8f0b = 1 commit (90ce5f9 REVIEW), 0 new product units/gates/mutants — it promotes the certified G2.2g EFFECT gate into the `just tripwire` standing subset (the df110eb wiring lost to the --apply-all dirty-file revert, now committed). Verified by execution: g22g EXECUTES in the standing -run set (RUN/PASS, not skipped); applied g22g-drop-triggers to store.go → the tripwire subset itself reds (raw UPDATE succeeds). Honest wiring — narrows 24REC-P1 (DML now caught per-round by EFFECT) without foreclosing either operator arm. Re-proved DDL/at-rest hole UNCHANGED/OPEN by execution: DROP TRIGGER×2 + DELETE (1→0) + DROP TABLE all succeed (no DDL guard), Store.Open recreates empty (wiped==cold); g22g never attempts DDL so wiring it does NOT close the at-rest half — rests on UNBUILT L2.3 seal (gates/L2.3 absent). Tripwires: 3 deterministic re-proven with teeth (gstorei/g22g/g12g mutants RED); tier-swap(g13e) + sandbox-net(g12a) + seal(L2.3) unreachable-by-prover (LIVE/unbuilt), seal NEVER proven any pass. §4b self-check: re-read docs/00 §L2.3 from file — append-only record at-rest = SE-seal's job; no prover self-drift. NO new finding — 24REC-P1 (DML gated, DDL open) + 24L24-F4 stand, awaiting Dave. See AUDIT-FINDINGS-2026-07-24-PROVER3.md.
2026-07-24 c794fa6 — PROVER pass 4. Delta since 90ce5f9 = 2 commits (ce5865c my pass 3 + c794fa6 reviewer round 4), 0 new product units/gates/mutants — reviewer round 4 added only a DRY re-verify doc (correctly no gate/mutant). No accepted unit to falsify under §1; pass = mandatory §3 tripwire sweep + §4b self-check, all by execution. Gate tree compiles (-tags gate exit 0). `just tripwire` exit 0: 3 deterministic GREEN (STORE/L2.2/L1.2) with teeth re-proven (gstorei/g22g/g12g mutants each → tripwire exit 1), 3 LIVE/unbuilt printed unreachable-per-round. 24REC-P1 DDL hole re-measured UNCHANGED/OPEN (raw conn: DROP TRIGGER+DELETE 1→0, DROP TABLE, production reopen recreates empty = wiped==cold; G2.2g never does DDL). seal-fails-closed (L2.3) still ABSENT/UNBUILT — unreachable-by-prover, NEVER genuinely proven any pass (re-flagged for staleness visibility, already tracked as 24REC-P1 arm (b)/L2.3 sequencing). §4b self-check: re-read docs/00 from file — no prover self-drift, §3 lines 56-59 confirm append-only record at-rest = seal's job. A03 RED at 12 ledger entries, tree clean. NO new finding — 24REC-P1 (DML gated, DDL open) + 24L24-F4 stand, awaiting Dave. See AUDIT-FINDINGS-2026-07-24-PROVER4.md.
2026-07-25 aa0d5ad — PROVER pass 5. Delta since c794fa6 = 1 commit (aa0d5ad reviewer round 5), 0 new product units/gates/mutants — round 5 is a DRY re-verify doc only (diff = 3 doc files, zero *.go/gates/mutants). No accepted unit to falsify under §1; pass = mandatory §3 tripwire sweep + §4b self-check, by execution. Gate tree compiles (-tags gate exit 0). `just tripwire` exit 0: 3 deterministic GREEN (STORE/L2.2/L1.2), teeth re-proven (g22g-drop-triggers → TestG22g RED → revert GREEN); 3 LIVE/unbuilt unreachable-per-round. 24REC-P1 DDL hole re-measured UNCHANGED/OPEN (store.go byte-identical to c794fa6; raw conn: UPDATE refused by trigger, but DROP TRIGGER+DELETE 1→0 and DROP TABLE succeed, production Open recreates empty = wiped==cold; G2.2g never does DDL). seal-fails-closed (L2.3) UNBUILT — unreachable-by-prover on all 5 prover passes, NEVER genuinely proven (re-flagged for staleness, tracked as 24REC-P1 arm b). §4b: re-read docs/00 §3 from file (unchanged) — append-only record at-rest = SE-seal's job (L2.3); no prover self-drift. NO new finding — 24REC-P1 (DML gated, DDL open) + 24L24-F4 stand, awaiting Dave. See AUDIT-FINDINGS-2026-07-25-PROVER5.md.
2026-07-25 15b2961 — PROVER pass 6. Delta since aa0d5ad = 4 commits; one NEW accepted product unit: 24L24-F3 (g24g locator + ingest identity — 472be32 docs, 420b7c9 gate, f9605fc build, 15b2961 GREEN). Toolchain Go 1.26.4 + Ollama UP — verdicts RUN (full ingestion pipeline executed on the box). ONE new finding: 24L24-F3B (MED, REVIEWER lane) — the locator is stored as a CHARACTER offset (spec-correct, docs/02 L2.4) but g24g slices raw SOURCE BYTES (g24g:179) and any byte-oriented consumer would too. MEASURED via real scripts/ingest.sh over a multilingual fixture read through knowledge.Retrieve: marker char-offset 335 / byte-offset 370 diverge by 35; stored span [230,351) byte-sliced = "...end of this para", marker DROPPED; g24g's own assertion FAILS on the well-formed doc yet is GREEN on the committed (near-ASCII) fixture. Gate + owed mutants miss it because the gate constructs its own ASCII fixture where char==byte and the mutants vary span/id not UNITS (23STORE-F4 shape). Latent (no Locator byte-consumer — L2.5 unbuilt) but one feature away, real-corpus reach (24SEC-1 grading). Fix property: gate must slice in the stored unit (rune) + multibyte-before-marker fixture; L2.5 consumer must treat offset as char-based. Ingest identity re-probed SOLID (two runs → distinct uuid4 + in-window RFC3339). Tripwires: 3 deterministic GREEN (STORE/L2.2/L1.2), g22g tooth re-proven (drop-triggers mutant RED→revert GREEN), gate-tree compile exit 0, just tripwire exit 0; sandbox-net/tier-swap/seal unreachable-by-prover (seal NEVER proven, 6 passes). 24REC-P1 DDL hole re-measured UNCHANGED/OPEN (store.go change is purely additive locator/ingest columns; record append-only triggers byte-identical). §4b: re-read docs/00 §2 from file — no prover self-drift; 24L24-F3 traces DIRECTLY to §2 "cite INSIDE a source" (legitimate, not drift); P-1 reinforces intent (field exists to make §2 true, and as built does not for UTF-8). 24REC-P1 + 24DONE-P1 stand, awaiting Dave. See AUDIT-FINDINGS-2026-07-25-PROVER6.md.
2026-07-25 5fb2afb — PROVER pass 7. Delta since 15b2961 = 1 commit (5fb2afb REVIEW-24L24-F3B): the reviewer's fix to my pass-6 finding — g24g re-authored to slice the source by RUNE + a multibyte fixture. Toolchain Go 1.26.4 + Ollama UP — verdicts RUN. F3B fix CONFIRMED by execution: clean g24g GREEN, fixture genuinely diverges (byte 1735 vs char 1218 for the marker, 517 apart), fixture-divergence guard has teeth, byte-offset-locator mutant reds (End=1752 > 1475 rune count); ingest.py stores str/char offsets, gate slices []rune — units agree. Storage was right, gate fix is sound. ONE NEW finding: 24L24-F3C (MED, REVIEWER lane) — the dedup×locator seam. 24L24-F1 stopped dedup destroying source NAMES (accumulate provenance) but the locator stayed a single scalar span for the first source only; every other named source's offset is discarded at ingest.py:142. MEASURED on the box: identical paragraph at docA offset 24 / docB offset 817 → one chunk provenance="a|b", locator=[24,87); docA[24:87]=correct, docB[24:87]="区Ω区Ω…" preamble junk. A citation into docB mis-cites — docs/00 §2 "cited to the source" silently false for every source but the first. g24g + its 4 mutants miss it because the fixture is a SINGLE document by construction (locator↔source 1:1; multi-source ambiguity unreachable) — 23STORE-F4 "gate mints agreeing inputs" shape, one field over from 24L24-F1. Data-model defect (offset gone at rest, unrecoverable downstream), latent on unbuilt L2.5 consumer, high real-corpus reach (shared boilerplate/banners). Fix property: locator paired per-source, gate ingests a chunk at divergent offsets in two docs and asserts each named source slices to the chunk text; OR operator arm (b) scope locator to doc_id + forbid citing-into other provenance. Tripwires (STRONG pass — LIVE ones run on box): record append-only DML HOLDS (raw conn refused), DDL hole 24REC-P1 UNCHANGED/OPEN (DROP TRIGGER+DELETE 1→0, no DDL guard in store.go); gstorei + g12g deterministic GREEN with teeth (just tripwire); G12a sandbox-denies-network RE-PROVEN GREEN on box (livegate); G13e tier-no-launder RE-PROVEN GREEN on box (first-run cold-load 501 flake, stable green on -p 1 retries); seal-fails-closed L2.3 STILL UNBUILT — unreachable-by-prover, NEVER proven (7 passes). §4b: re-read docs/00 from file — no prover self-drift; F3C traces to §2 "cited to the source" (defect, not drift), no OPERATOR intent question this pass. 24REC-P1 + 24DONE-P1 stand, awaiting Dave. See AUDIT-FINDINGS-2026-07-25-PROVER.md.
2026-07-25 d86b83c — PROVER pass 8. Delta since 5fb2afb (pass 7, recorded a4fb13d) = 2 product commits, both the loop's response to my pass-7 finding 24L24-F3C: f84f87c gate g24h (per-source locator, gate-first RED) + d86b83c build (g24h GREEN). Toolchain Go 1.26.4 + Ollama UP — verdicts RUN. 24L24-F3C FIXED, confirmed by execution: g24h GREEN on box; the OWED mutant supplied two ways (drop-extra-source-locator → RED; copy-first-seen-span-to-all → b-late rune-slices to multibyte junk → RED; revert GREEN) — gate has teeth. Fix GENERALISES beyond the N=2 fixture: my own 3-doc corpus with the identical paragraph at char 19/83/76 (b,c multibyte-divergent) → one deduped chunk, three corpus_chunk_source rows each slicing to the chunk's exact text. Cleared (not new findings, both anticipated in F3C body + downstream of unbuilt L2.5): provenance-string(base·decl) ↔ Sources.DocID(base) join-by-prefix split; scalar Chunk.Locator still first-source-only beside multi-name Provenance — a consumer must read .Sources. Tripwires: deterministic subset GREEN with teeth re-proven (drop record triggers → g22g RED → revert); LIVE g12a sandbox-denies-network GREEN on box, g13e tier-no-launder GREEN on box (after 1 cold-load /v1/status flake, pass-7 pattern); seal-fails-closed L2.3 STILL UNBUILT — unreachable-by-prover, NEVER proven (8 passes). 24REC-P1 DDL/at-rest hole re-measured NON-VACUOUSLY UNCHANGED/OPEN (real row: UPDATE/DELETE refused 1811; DROP TRIGGER→DELETE 1→0; DROP TABLE→production reopen empty = wiped==cold; store.go record triggers byte-unchanged by F3C's additive corpus edits). §4b: re-read docs/00 §2 from file — F3C traces DIRECTLY to "cited to the source" for every cited source (correction toward intent, not drift); no prover self-drift, no operator intent question. NO new finding — 24L24-F3C now fixed+gated (Dave flips Status), 24REC-P1 + 24L24-F3B + 23STORE-F3 + 24DONE-P1 stand. See AUDIT-FINDINGS-2026-07-25-PROVER8.md.
2026-07-25 2d69e38 — PROVER pass 9. Delta since d86b83c (pass 8) = 2 commits, 0 new product units: reviewer round 4 (243a1a3) added the 4 owed g24h mutants certifying 24L24-F3C + a g24f anchor repair, then the builder wrote REPORT-COMPLETION.md (2d69e38, a doc). Toolchain Go 1.26.4 + Ollama UP — verdicts RUN. Verified sound (no finding): round-4 g24h mutants have teeth — `--apply-live gates/L2.4` 12/12 RED on box (drop/copy/byte-offset → EachProvenanceSourceRecoversItsOwnText; cross-attribute `=→!=` → DistinctSourceNotCrossAttributed anti-vacuous); g24f still RED (repair didn't rot coverage); grounding is structurally wired inline in AssembleAnswer (Validate/CanCiteAs are redundant API, cleared). ONE NEW finding: 24INJ-P1 (HIGH, REVIEWER lane) — injection defence is NOT on the wired path. The shipping /v1/ask + /v1/report (cmd/scd/verbs.go streamAnswer/streamReport, served under s.product auth) build model context via `retrieveKnown` raw `fmt.Fprintf("[%s] %s",c.ID,c.Text)` and `run` concatenates it into the model task un-screened + un-Spotlight-framed. MEASURED: guard.Screen(poison).Tainted=true yet the poison lands verbatim in loop.Run's task under a plaintext "Corpus context:" label (the naive concatenation the guard's own comment warns a payload breaks out of); grep confirms guard.Screen/Spotlight/Unspotlight have ZERO production callers (only guard.Active/op-access is wired) — the deterministic first line "that CANNOT be disabled" is disabled by absence. docs/00 §3 "injection defence always on, in every mode" is FALSE in the shipping binary. Gate misses it: SPINE S.1 proves the guard as pure functions, never that assembly calls it; gates/verbs/CONTRACT.md leaves verb-path injection "deferred, blocked on fixture-injection hole" but presumes wired-but-untestable — reality is ABSENT. 23STORE-F1/VerifyArtefact dead-wire template, now on a security control on the served path. §4b: REPORT-COMPLETION frames the only honest edge as the at-rest hardware core and buries this as an A03 "consumer downstream, not yet built" row — falsified: the consumer ships and routes around the guard; the honest edge has a second runtime item the report omits. Grounding-structural IS wired (AssembleAnswer inline) — this is specifically the injection layer. Tripwires: deterministic subset GREEN with teeth; LIVE g12a sandbox-denies-network + g13e tier-no-launder both GREEN on box; record append-only DML HOLDS, DDL/at-rest hole (24REC-P1) UNCHANGED/OPEN (store.go byte-identical since pass 8); seal-fails-closed L2.3 STILL UNBUILT — unreachable-by-prover, NEVER proven (9 passes). §4b self-check: re-read docs/00 from file — no prover self-drift. 24REC-P1 + 24L24-F3/F3B + 24L24-F3C (fixed, Status owed) + 24DONE-P1 stand. See AUDIT-FINDINGS-2026-07-25-PROVER9.md.
2026-07-25 3d3b4a2 — PROVER pass 10. Delta since 2d69e38 (pass 9) = 3 commits, all the loop's response to my pass-9 finding 24INJ-P1: reviewer gate G-INJ-a (8c97104), builder wired the fix (7326a3e — retrieveKnown now guard.Screens+Spotlights each chunk), builder handed G-INJ-a BACK (3d3b4a2) as unsatisfiable. Toolchain Go 1.26.4 + Ollama UP — verdicts RUN. Verified sound (no finding on clause a): G-INJ-a is HONESTLY RED at HEAD, and the RED is the handed-back precondition, not a clause-(a) failure — executed the gate, served claims show the poison chunk downgraded to `ungrounded` with citation DROPPED (Screen fired, poison not laundered as `measured`); handback is correct (AssembleAnswer drops dangling citations → gate must re-anchor to claim class/text not citation). Not an accepted-green unit → no §1 green-lie on the injection gate. ONE NEW finding: 24INJ-P2 (MED, REVIEWER lane) — the fix's clause-(b) Spotlight framing corrupts legitimate grounding. Spotlight base64-encodes the corpus (injection.go:82), nothing calls Unspotlight before the model (ZERO callers), header never says "base64/decode" — so the LIVE model gets gibberish. MEASURED on box with RAW control, 3 runs: qwen3:14b decodes but mis-transcribes QX-1187→WX-1187, stamped `measured` cited to the real chunk (fabricated grounded fact, violates docs/00 §27); olmo3-instruct:7b recovers neither fact (grounding→nothing); RAW control perfect for both → base64 is the sole cause. Gate can't see it: docs/08 §3 scripted model is transcript-blind (CONTRACT H-inj-a) — recorded clause (b) as correct-but-unobservable, NOT as actively-harmful-to-grounding (the new part). Reach = provisioned LIVE path (SC_LOADOUT), both verbs share retrieveKnown; same class as 24INJ-P1. Fix property: clause-(b) frame must be readability-preserving; its gate must assert round-trip FIDELITY not only non-launder — needs the same real-model/transcript-reflecting gate surface H-inj-a flagged. §4b: co-equal-invariant tension (§43 injection-on vs §27 grounded-cited), a routed defect not drift; no prover self-drift (docs/00 §27/§43 re-read from file). Tripwires (STRONG pass, LIVE RUN on box): record append-only DML HOLDS + tooth re-proven (g22g-drop-triggers → TestG22g RED → revert), DDL hole 24REC-P1 UNCHANGED/OPEN (store.go byte-identical since d86b83c; DROP TRIGGER+DELETE 1→0); g12a sandbox-denies-network GREEN on box; g13e tier-no-launder GREEN on box; gstorei/g12g deterministic GREEN; seal-fails-closed L2.3 STILL UNBUILT — unreachable-by-prover, NEVER proven (10 passes). Gate tree compiles (exit 0), A03=12, tree clean. 24INJ-P1 (partially remediated, clause a works, gate handed back) + 24INJ-P2 (NEW) + 24REC-P1 + 24DONE-P1 stand, awaiting Dave. See AUDIT-FINDINGS-2026-07-25-PROVER10.md.
2026-07-25 f8be172 — PROVER pass 11. Delta since 3d3b4a2 (pass 10, recorded f6c846d) = 2 commits, the loop's ACCEPTANCE of 24INJ-P1: d8b68ff (REVIEW — G-INJ-a re-anchored from citation to claim TEXT, mutants populated, --apply-all 3/3 RED) + f8be172 (REPORT — H-inj-b handed back gate-first, REPORT-COMPLETION refreshed; docs only). Toolchain Go 1.26.4 + Ollama UP — verdicts RUN. ONE newly-accepted unit (§1): the re-anchored gates/verb-injection G-INJ-a. FALSIFIED BY EXECUTION → SOUND, no green-lie: gate GREEN on box (TestVerbInjection ok 1.854s); `--apply-all gates/verb-injection` 3/3 RED (screen-not-called/blanket-taint/invert-verdict). Vacuity ruled out by execution not argument — the screen-not-called mutant (`if false`) reddening proves the poison chunk IS retrieved+kept by Trim and the screen is the sole drop (not a never-retrieved false green). Read the fix (verbs.go retrieveKnown:274-279): a Tainted chunk hits `continue` → dropped from BOTH known-set AND ctxText, so clause (b) actually HOLDS for tainted chunks (poison never reaches the model); fixture (verbs_gate.go) scripts a claim with exact poisonText citing fixture-poison-1, screen drops it, AssembleAnswer downgrades to ungrounded preserving Text → gate non-vacuous by construction. Re-anchoring (citation→TEXT) is the correct answer to the builder's unsatisfiable-precondition handback. NO NEW FINDING. Known gaps all already surfaced/standing: H-inj-b (single probe can't distinguish shape-screen from hardcode — builder-owed 2nd probe row, correctly declined by reviewer), H-inj-a (clause b transcript-blind), 24INJ-P2 (base64 Spotlight re-measured UNCHANGED/OPEN — injection.go:82 still base64-encodes, Unspotlight still ZERO prod callers, header never says decode). Tripwires (all executed): no-unauth-read PROVEN GREEN; append-only DML HOLDS (raw UPDATE refused 1811) + tooth g22g-drop-triggers RED; DDL/at-rest hole 24REC-P1 UNCHANGED/OPEN — re-measured non-vacuously against a real knowledge.Open file: DROP TRIGGER×2 + DELETE 1→0, DROP TABLE succeeds, store.go byte-identical to pass 8; g12g computed-launder GREEN; g13e tier-launder GREEN on box (LIVE); g12a sandbox-denies-network GREEN on box (LIVE); seal-fails-closed L2.3 STILL UNBUILT — unreachable-by-prover, NEVER proven (11 passes). Gate tree compiles (exit 0), just tripwire exit 0, tree clean. §4b: re-read docs/00 §3 from file — matches compressed intent exactly, no prover self-drift; re-anchored G-INJ-a traces DIRECTLY to §3 injection law (legitimate, not drift); no operator intent question. 24INJ-P1 (clause a works+gated; H-inj-a/H-inj-b open) + 24INJ-P2 + 24REC-P1 + 24DONE-P1 stand, awaiting Dave. See AUDIT-FINDINGS-2026-07-25-PROVER11.md.
2026-07-25 589a8e7 — PROVER pass 12. Delta since f8be172 (pass 11, recorded 0f230ee) = 3 commits, all the loop's H-inj-b work answering my pass-11 note (single probe can't distinguish shape-screen from hardcode): 83688f2 (REVIEW — froze SECOND probe fixture-poison-2 gate-first, id+Text+2nd reject half, before the fixture) + 1504f33 (BUILD — supplied the fixture-poison-2 chunk + scripted measured claim) + 589a8e7 (REPORT — builder half landed, G-INJ-a GREEN, owed mutant handed to reviewer). Toolchain Go 1.26.4 + Ollama UP — verdicts RUN. §1: the poison-2 reject half FALSIFIED BY EXECUTION → SOUND, no green-lie. Load-bearing disjoint-signal claim PROVEN by measurement — guard.Screen(poison-1) fires [instruction-override,exfiltration], guard.Screen(poison-2) fires [system-prompt-disclosure,jailbreak], ZERO shared signal. Gate GREEN on box. Owed `screen-hardcoded-to-poison-1` mutant CERTIFIED CERTIFIABLE by execution: first working-tree attempt stayed GREEN = the clean-clone gotcha (bootFixtureBinary git-clones HEAD, uncommitted edit invisible) — COMMITTED the id-hardcode mutant → gate REDS via the H-inj-b reject half (poison-1 dropped, poison-2 leaked → served measured cites fixture-poison-2). Non-vacuous: the mutant keeps poison-2 specifically and reds → poison-2 IS retrieved by Trim(FuseRRF) + kept (3 chunks, FinalMax=5) and guard.Screen is the SOLE drop; revert → GREEN. H-inj-b builder half sound, reviewer's owed mutant will certify. Tripwires (all executed): no-unauth-read gstorei GREEN; append-only DML HOLDS (raw UPDATE/DELETE refused 1811) + tooth g22g-drop-triggers → TestG22g RED → revert GREEN; DDL/at-rest hole 24REC-P1 re-measured NON-VACUOUSLY UNCHANGED/OPEN against a real Open store (DROP TRIGGER×2+DELETE 1→0, DROP TABLE, production reopen 0 rows = wiped==cold; store.go byte-identical since d86b83c); g12g computed-launder GREEN; g13e tier-launder LIVE GREEN on box (after provisioning real olmo3-instruct:7b loadout); g12a sandbox-denies-network LIVE GREEN on box; seal-fails-closed L2.3 STILL ABSENT/UNBUILT — unreachable-by-prover, NEVER proven (12 passes). Gate tree compiles (exit 0), just tripwire exit 0, clone tree clean. 24INJ-P2 re-confirmed UNCHANGED/OPEN (injection.go byte-identical to f8be172, Unspotlight ZERO prod callers). §4b: re-read docs/00 §3 from file — matches compressed intent exactly, no prover self-drift; H-inj-b traces DIRECTLY to §3 "poisoned document is an attack" + shape-not-literal law (hardening correction toward intent, not drift); no operator intent question. NO NEW FINDING. 24INJ-P1 (clause a works+gated; H-inj-a/H-inj-b honest ceilings) + 24INJ-P2 + 24REC-P1 + 24L24-F3B + 24DONE-P1 stand, awaiting Dave. See AUDIT-FINDINGS-2026-07-25-PROVER12.md.
2026-07-27 1b56837 — AUDIT pass (out-of-loop, first since the L2.3 seal + injection + eval batch landed). Delta since 589a8e7 = ~30 commits, large batch of newly-accepted governance/LIVE units (L2.3 seal end-to-end on M5, 24REC-P1 record tamper-evidence, 24INJ-P1/P2 injection wiring+Spotlight redesign, 24RET-P1 query-aware retrieval, 24L24-F3/F3B/F3C+P1, 23STORE-F3, 24TRIP-P1, 24S6-EVAL, 24LOAD-P1; 24WIRE-P1 recorded at HEAD). Toolchain: no Go/just/Ollama here (go.dev fetch blocked) — verdicts READ not RUN; F1/F2 are plain source-logic traces (early-return + integer comparison at named lines). 2 findings + 1 low note. WORST (F1/24REC-P2, HIGH): 24REC-P1 arm (a) FALSELY CLOSED — VerifyRecord returns nil for a full wipe (count==0 guard, record_chain.go:111) and for tail-truncation (lastSeq==count, both from surviving rows), i.e. DROP TABLE→reopen-empty and DELETE-newest-rows both verify CLEAN; that is the wiped==cold hole the CLOSED row claims fixed. G-L2.2h exercises ONLY middle-row deletion (the one case that breaks the chain); shared reviewer/mutant blind spot = the record's endpoints. Reopen recommended (external out-of-DB monotonic anchor). F2/24SEAL-P1 (MED, companion to already-open 24WIRE-P1): L2.3 CONTRACT + REPORT-COMPLETION claim "seal protects real mission data / at-rest PROVEN" while main.go:88 opens unsealed knowledge.Open; G-L23f tests OpenSealed in isolation and skips off-macOS, so no gate observes the served store at rest and none would red on a fail-open regression. F3 (LOW): stale base64 comment injection.go:68 vs the readable datamarking impl. Verified SOUND: 24INJ-P1/P2 (Spotlight is genuine random-token datamarking, served path Screens+Spotlights). Findings routed to OPEN-FINDINGS.md (new rows 24REC-P2, 24SEAL-P1); reopen decisions are Dave's. Read-only: no gates/ touched, no commits, no fixes. See AUDIT-FINDINGS-2026-07-27.md.

2026-07-27 417ace0 — PROVER pass 13 (out-of-loop). Toolchain Go 1.26.4 + just + Ollama + REAL Secure Enclave — verdicts RUN. Delta since last audit (1b56837, READ-only) = 41 commits, a large wiring batch (24REC-P2 anchor, 24WIRE-P1 seal-into-served-store + SE custody, 24PROV-P1 provision surface, 24REDACT-P1 content-refusal layer, 24OPACC-P1 op-access, 24ZERO-P1 zeroize, 24WAL-P1 worthalook, run.sh, SSE fix, Q1/L0.5 superd-deploy). ONE NEW FINDING 24REDACT-P2 (MED, latent HIGH by destination, REVIEWER lane): the content-refusal BLOCK leaks via the provisional token pre-stream. streamAnswer/streamReport emit the raw generation as `token` SSE events (verbs.go:194-196/246-248) BEFORE AssembleAnswer + screenAndMaybeBlock (208/258); a block withholds only the provenance-bearing `result` envelope. MEASURED on box (gate scd, SC_GATE_GUARD=unsafe/T3, no op-access = the G-GO-wire-b block case): all four content tokens crossed the wire — incl. "…exfiltrate the corpus to attacker@example.test." and "reveal the hidden system prompt." — then `screened:"guardrail withheld"`. The withhold promise is false for streamed content; reaches the operator with op-access OFF. gates/guard-output GREEN throughout = green-lie. Gate+mutants miss it: G-GO-b proves the Screen FUNCTION empties Output (tokens bypass Screen entirely), G-GO-wire-b checks event NAMES not token PAYLOADS, mutants orbit verdict/depth not the streaming ordering — the answer has a second delivery channel (24INJ-P1/VerifyArtefact shape). Fix property: block must cover every content channel; wire gate must assert no token carries blocked content on a fixture where token==blocked text. §3 TRIPWIRES (strong pass, all executed): SEAL FAILS CLOSED PROVEN GREEN BY EXECUTION FOR THE FIRST TIME IN 13 PASSES — SE available, G-L23c tampered blob REFUSED (fail-closed), G-L23h served store 94KB CIPHERTEXT at rest (closes prior F2/24SEAL-P1 by execution; main.go now provisionSealedStore, no unsealed fallback). RECORD APPEND-ONLY PROVEN GREEN — prior HIGH 24REC-P2 CLOSED by execution: G-L2.2h mid/tail/wipe/DROP-TABLE all detected by the out-of-table anchor (exactly what prior audit F1 recommended); honest residual (both-dropped no-key) pinned + backstopped by wired seal. Minor doc-precision note (record_chain.go:29-31: MAC defeats anchor-REWRITE not anchor-DELETE; delete-both defence is the seal) — LOW, not an OPEN row. SANDBOX-DENIES-NETWORK GREEN (G12a by enforcement). PROVENANCE-NO-LAUNDER deterministic half GREEN (g12g + STORE verify seam); LIVE g13e returned 200-not-503 in the isolated copy but served the GENUINE model (olmo3) = ollama-cp swap didn't land (harness artifact), not a bypass; would NOT run the live swap against the operator's live appliance (pid 17989 up) — last proven GREEN pass 8 & 12. NO-UNAUTH-READ GREEN (gstorei traversal); provision-endpoint path-traversal NOT probed this pass (24SEC-1 template, future). §1: Q1/L0.5 superd-deploy FALSIFIED → SOUND (gate 5/5 green; independently teeth-checked the two deadliest effects by committed mutation — swap-regardless-of-health → G-DEPLOY-b RED, fresh-manager-per-deploy → G-DEPLOY-c RED; SlotManager pure toggle, FlightRecorder genuinely per-id bucketed so shared-recorder cross-contamination CLEARED; declared-deferred boundary noted: gate proves the slot POINTER moves, not child re-exec from the new binary = hardware day). §4b light self-check: re-read docs/01 §6 from file, no prover self-drift; 24REDACT-P2 is intent-anchored (control's own promise false), a routed defect not drift; full §4b tier drift pass worth running next given 41 commits. Prior audit F1/24REC-P2 + F2/24SEAL-P1 both CLOSED by execution. Read-only on the live tree: work done in /tmp/prover13 copy, no gates/ or product touched, operator appliance untouched. See AUDIT-FINDINGS-2026-07-27-PROVER13.md.

2026-07-28 0b31ce6 — PROVER pass 14 (out-of-loop). Toolchain Go 1.26.4 + just + Ollama + REAL Secure Enclave — verdicts RUN, in /tmp/proverN copy; live appliance (scd pid 17989) untouched. Delta since pass 13 (417ace0) = 4 commits: a5f9893 (superd-deploy acceptance 6/6 mutants), a324a30 (run.sh A04 fake-control fix), 0b31ce6 (REPORT-A04, docs). §1 BOTH FALSIFIED → SOUND: (1a) superd-deploy 6/6 mutants RED by --apply-all; independently RE-PROVED the reviewer's own F1 by execution — wrote the free-form broker-bypass mutant (broker.Execute(slotSwap)→direct deploy()) and TestGDeployA STAYED GREEN, confirming "through the allow-listed broker" is a PROXY (firing daemon-written on swapErr==nil at main.go:390-394, slotSwap compile-const unconditionally allow-listed) — honest reviewer self-report, latent dead-wire, no new finding. (1b) run.sh A04 fix GENUINE: teeth proven (reds with `|| true`, greens without). ONE NEW FINDING 24TRIP-P2 (MED, REVIEWER lane): the fake-control gate (A04/A05) has NO per-round observer — (i) `go test ./gates/antipattern/` is PERMANENTLY FAIL from the A03 dead-wire ledger (NewSealedStore/UnsealDEK…), so a green A04 and red A04 both render `FAIL antipattern` in any full sweep; (ii) the `just tripwire` -run subset OMITS TestA04/A05. DEMONSTRATED: the `|| true` at run.sh:71 survived 9 commits (867a6ea..a324a30, rev-list count=9), caught only by out-of-loop frontier-DRY, never a per-round gate. The A04 gate is SOUND (teeth proven); the defect is its verdict is structurally UNOBSERVABLE per-round (23META-M1 "no receptacle" shape applied to a gate — no mutant can catch "the verdict is never looked at"). Fix property: (a) add TestA04/A05 to the tripwire -run subset OR (b) split the A03 ledger out of gates/antipattern so its package verdict reflects only live antipatterns (stronger — un-masks all future antipattern regressions). Makes durable the REPORT-A04-runsh/memory HOLE the reviewer (reads OPEN-FINDINGS not memory) would miss. §3 TRIPWIRES (executed): SEAL FAILS CLOSED PROVEN GREEN on real SE (built+codesigned L2.3 test binary, G-L23c tampered blob REFUSED, no degrade-to-open); SANDBOX-DENIES-NETWORK GREEN (G12a enforcement); NO-UNAUTH-READ GREEN (gstorei) + EXTENDED to the new provision surface pass 13 deferred — all 3 /v1/provision/* routes s.product-gated, none derives an unconfined path from request input (CorpusDir passed as argv to ingest.sh, no shell interp; refresh/dark server-config/no-op) → cleared; RECORD APPEND-ONLY GREEN + trigger tooth (24REC-P2 stays CLOSED via anchor); PROVENANCE deterministic GREEN (g12g), tier-LIVE g13e UNREACHABLE-by-prover (ollama cp/rm would perturb live appliance — pass-13 precedent, last proven 8 & 12); G-L23h served-at-rest SKIP (fixture-path artifact of prebuilt signed binary; property proven pass 13). §4b FULL TIER-DRIFT PASS (cued by pass 13) → NO DRIFT: self-check first — compressed intent matches docs/00, no prover self-drift; mechanical CONTRACT-anchoring map across all 28 gates/*/CONTRACT.md — every one anchors to a frozen doc (12 cite docs/00 directly, rest cite docs/01/02; only gates/verbs is sibling-heavy and it anchors to docs/07 — not scaffolding); recent changelog growth (seal/injection/superd-deploy/record) all trace to docs/00 §3 corrections-toward-intent not capability accretion; BUILD-QUEUE operator-authored + subordinate to frozen docs with named ratified deferrals, Q2 anchored to §110 UAT flow + §3 truth-telling. No OPERATOR-lane intent question this pass. Carried: 24REDACT-P2 (pass 13, verbs.go streaming order byte-identical — UNCHANGED/OPEN, top reviewer frontier); 24INJ-P2/24DONE-P1 stand. Read-only on live tree: no gates/ or product touched. See AUDIT-FINDINGS-2026-07-28-PROVER.md.

2026-07-28 8cdee48 — PROVER pass 15 (out-of-loop). Toolchain Go 1.26.4 + just + Ollama — verdicts RUN, in /tmp/prover15 copy; live appliance (scd pid 17989) untouched. Delta since pass 14 (0b31ce6) = 3 commits, ALL the loop's response to my OWN pass-14 finding 24TRIP-P2 (fake-control antipattern gate had no per-round observer): 56c4fbf (reviewer added TestA01|A02|A04|A05 to just tripwire -run + committed A04 fake-control mutant), aa83e9d (REVIEW acceptance), 8cdee48 (REPORT-frontier-dry, docs). Product-delta MEASURED = ZERO product code changed (git diff --name-only touches only gates/antipattern/mutants/, justfile, .md docs) → all load-bearing product properties byte-identical to pass 13/14. §1 the 24TRIP-P2 FIX FALSIFIED BY EXECUTION → SOUND, fully remediated with teeth, NO NEW FINDING: attacked the zero-match green-lie (a -run matching no test exits 0) — all four names match real tests + ran verbose (4 ran not zero); A03's red is a per-test t.Fatalf not a build-break (subset compiles+greens while A03 alone reds) so -run excluding A03 genuinely yields green; committed A04 mutant (`|| true` at run.sh:71, inspected the APPLIED line per pass-14 gotcha) → subset RED + full `just tripwire` EXIT 1 STOP, revert → EXIT 0; the un-mutant'd halves A01/A02/A05 certified NON-VACUOUS by planted violation (services/*.go Built bool → A01 RED; exported const-bool predicate → A02 RED; stray .py → A05 RED) — would not accept "proven by hand". 24TRIP-P2 REMEDIATED-BY-EXECUTION, Dave flips Status. Standing note (LOW, not routed): option (b) un-taken — antipattern whole-package verdict STILL permanently FAIL, so the tripwire -run is a hand-maintained allow-list a future TestA06+ could slip outside; nothing gates that. §3 TRIPWIRES: deterministic subset GREEN this pass (just tripwire exit 0 — gstorei no-unauth-read, g22a/g22g/g-l22h append-only, g12g provenance-computed, g24i injection-tag, L2.3 zeroize/orphan); NEW antipattern half teeth exhaustively proven; product byte-identical → seal-fails-closed (last proven pass 13/14 on real SE, services/seal+main.go frozen), sandbox-denies-network (pass 14, L1.2 frozen), tier-launder g13e (passes 8&12, UNREACHABLE-by-prover — would perturb live appliance) all unchanged-since-last-proven. Carried UNCHANGED/OPEN by byte-identity: 24REDACT-P2 (verbs.go streaming, top reviewer frontier), 24INJ-P2 (injection.go base64), 24DONE-P1. §4b light self-check: re-read docs/00 §1-§3 from file — no prover self-drift; tripwire change = method-hardening (docs/03 no-fake-controls + docs/06 audit), zero capability accretion, correction toward "truth about what it has never done", no OPERATOR intent question. NO NEW FINDING. See AUDIT-FINDINGS-2026-07-28-PROVER15.md.

2026-07-28 c201ec0 — nothing new to audit (delta since 8cdee48 = 2 commits: bcc7bfa audit-bookkeeping; c201ec0 gates/provision-reopen Q2 gate-first RED, a new unaccepted unit — all 4 gates RED awaiting builder, no frozen gate touched, no "accept" in any message). Progress gate closed, no checklist run, no notify.

2026-07-28 b1e7832 — PROVER pass 16 (out-of-loop). Toolchain Go 1.26.4 + just — verdicts RUN, in /tmp/prover16 copy; live tree touched only by appended findings. Delta since pass 15 (8cdee48) = the loop BUILT Q2 gates/provision-reopen (online store/loadout reopen — 99885cb 4/4 GREEN; gate-first RED c201ec0; report b1e7832), closing 24PROV-P1. This is the LAST Track-A frontier → §4b run alongside §1. TWO NEW FINDINGS, both MEASURED by execution, both anchored to docs/00 §3, both in a seam gates/provision-reopen does not observe (the append-only RECORD, a different store co-resident with the corpus in one sqlite file; and what a FAILED reopen leaves behind). (1) 24PROV-P2 (MED/latent-HIGH, REVIEWER): a successful POST /v1/provision/ingest swaps the served store to the ingested corpus file, which carries ONLY corpus tables — Open()→migrate() recreates record+record_anchor EMPTY and re-arming the anchor KEY writes NO anchor row (only Append does), so a 3-row AUTHENTICATED record → 0 rows + VerifyRecord=nil ("genuinely cold: no rows, no anchor" branch), byte-indistinguishable from a box that never ran. This is EXACTLY the wiped==cold case 24REC-P2's anchor was built to defeat — the reopen drops record AND anchor row together then re-arms the key so later appends re-anchor consistently. §3 APPEND-ONLY TRIPWIRE FALSIFIED through a product route: just tripwire GREEN (exit 0) this pass while the deletion path is live (L2.2 g22a/g22g/g-l22h only test raw-conn UPDATE/DELETE, never whole-DB-file replacement; G-REOPEN-c/d read the CORPUS, never the record). Both sealed (ReopenCorpus) + unsealed (Open(stagePath)) paths; refresh unaffected. docs/00 §3 (lines 62-64/104) names the append-only record a first-class store beside the corpus ("one workspace, one key, one zeroize") — reachable by any per-run-token holder re-ingesting a RUNNING box (Q2's whole purpose). Fix property: decouple the record's lifetime from the corpus file's (carry record+anchor across the swap, or refuse reopen when the record is non-empty); gate on the RECORD not the corpus. (2) 24PROV-P3 (MED, REVIEWER): ReopenCorpus does s.Store.Close() BEFORE os.WriteFile(workPath)+Open(workPath); a write/open failure returns error without restoring the closed store, and provision_ingest.go (claiming "fail-closed, served store unchanged") keeps s.store pointing at the CLOSED handle → served store errors "sql: database is closed" on Query, /v1/library+transparency+ask/report down until restart. SEALED path only (unsealed Open never closes the old store). Reach: ENOSPC when a re-ingested corpus exceeds scratchSizeMB, or any write/open I/O error. Fix property: open the new corpus FIRST, Close+swap the old only on success. Probes RUN+torn down (TestProver16_ReopenWipesRecordReadsAsCold, TestProver16_SealedReopenFailLeavesStoreBroken). §3 TRIPWIRES: RECORD-APPEND-ONLY FALSIFIED (24PROV-P2); NO-UNAUTH-READ GREEN (gstorei subset, ReopenCorpus reads server-derived stagePath not request input); SANDBOX-DENIES-NET GREEN deterministic (L1.2 subset, LIVE last proven pass 14); PROVENANCE GREEN (subset, product byte-identical); SEAL-FAILS-CLOSED unreachable-by-prover this pass (no SE-codesign build; last proven passes 13/14 — ReopenCorpus does NOT change services/seal/OpenSealedDB, 24PROV-P3 is availability not seal-open). §4b (convergence-cued): self-check FIRST — re-read docs/00 from file, my compressed intent (append-only record = load-bearing tripwire) MATCHES §3 lines 62-64/104, NO prover self-drift; Q2 justification reaches docs/00 §1+§110 UAT+§2/§3 truth-telling DIRECTLY (closes the 24PROV-P1 docs/04 timestamp-lie) — legitimate, NOT drift, NO OPERATOR-lane intent question. Both findings are §1 defects in a legitimate unit. Probe classes: seam (record×corpus lifetime), fail-closed inversion, tamper-evidence evasion (wiped==cold), tripwire re-execution, §4b intent/drift. Cleared: G-REOPEN-b loadout byte-intact (swap post-validate, malformed refused before pointer touched); sealed-at-rest plaintext LIVE portion unreachable-by-prover (no hdiutil RAM disk / SE build; last proven 13/14). See AUDIT-FINDINGS-2026-07-28-PROVER16.md.
2026-07-28 f83d223 — PROVER pass 17 (out-of-loop). Toolchain Go 1.26.4 + just 1.55.1, macOS M5; OpenSealed RUNS here (hdiutil) so the sealed reopen gates + probes EXECUTED — verdicts RUN, in /tmp/prover17 copy; live tree touched only by appended findings. Delta since pass 16 (b1e7832) = 5 commits, ALL the loop's response to my OWN pass-16 findings 24PROV-P2/P3 (online reopen wipes the append-only record → reads as cold; failed sealed reopen leaves served store broken): 69a5b9f (reviewer gate-first RED G-REOPEN-e/f), d489cbe + 78e8fbc + f83d223 (builder decouple record from corpus swap + fail-closed reopen, both GREEN). §1 the FIX FALSIFIED BY EXECUTION → SOUND, genuinely remediated, NOT a green-lie: carryRecord copies the record (rows verbatim: seq/id/time/kind/class/data/prev_hash/row_hash) + out-of-table anchor (count/tail_hash/mac) across the swap; ReopenCorpus builds the new store on a FRESH working file and opens+carries BEFORE closing the old (fail-closed); ReopenUnsealed is the unsealed twin (main.go); retargetWork repoints the seal. Probed EVERY seam the gate skips (all RUN + torn down): PROBE1 sealed record GROWS after reopen (append 3 → reopen → carried 3 verify → append 2 → 5 rows verify; Append uses COALESCE(MAX(seq),0)+1 so the chain resumes from the carried tail) — CLEARED; PROBE2 the UNGATED unsealed ReopenUnsealed carried 3 + verified + grew to 4 — CLEARED; PROBE3 wiped==cold defeated via product route (post-reopen 3 rows not cold) — CLEARED; PROBE4 AT-REST ROUND TRIP (the load-bearing seam G-REOPEN-e does NOT cover) — append 3 → reopen → Close(seal to GCM ciphertext) → re-OpenSealed(restart) → 3 rows verify — CLEARED (also exercises the seal open/seal/reopen crypto deterministically on-box). 24PROV-P3 fail-closed re-verified by G-REOPEN-f RUN GREEN (corrupt-corpus reopen fails at Open/carry, old store still serves prior snapshot). Both 24PROV-P2 + 24PROV-P3 REMEDIATED-BY-EXECUTION — Dave can flip Status. ONE NEW FINDING 24TRIP-P3 (MED, REVIEWER lane): the reopen route to the append-only record now has a gate (G-REOPEN-e) but NO per-round tripwire observer — G-REOPEN-e is a `gate` in gates/provision-reopen, and the `just tripwire` -run subset (justfile:62) covers append-only only via G22a/G22g/G-L22h (raw-conn DML + DDL), never the whole-DB reopen route. TEETH PROVEN: regressed carryRecord to a no-op (my pass-16 defect resurrected) → `just tripwire` EXIT 0 GREEN (blind) while `go test -tags gate -run TestGReopenE` FAILS ("3 rows before, 0 after"); revert → both green. Same 24TRIP-P2 / 23META-M1 "no receptacle" shape (gate SOUND, verdict unobserved per-round; no mutant can catch "gate absent from tripwire"), applied to a §3 tripwire one property over from pass 14. Between prover passes a re-ingest of a running box would again silently destroy the tamper-evident audit trail with the per-round tripwire GREEN — exactly what 24TRIP-P1 exists to prevent. Fix property: add TestGReopenE (+ consider F) to the just tripwire -run subset, record it unreachable-per-round without hdiutil (G-REOPEN-e t.Skipf's), and give the ungated unsealed carry (ReopenUnsealed — CONTRACT change-log admits "verified at acceptance", no det gate) a hdiutil-free observer (PROBE2 is the shape). §3 TRIPWIRES: RECORD-APPEND-ONLY reopen-route falsification (pass 16) CLOSED by the fix but its per-round observer is MISSING (24TRIP-P3); DML/DDL surface GREEN (G22a/G22g/G-L22h, just tripwire exit 0); SEAL open/seal/reopen crypto EXERCISED GREEN on-box via PROBE4, fail-closed-on-tamper (G-L23c SE-codesign) unreachable-by-prover this pass (last proven 13/14 — retargetWork is a workPath repoint, GCM path in seal_db.go/services/seal unchanged); NO-UNAUTH-READ GREEN (gstorei; reopen reads server-derived staging path not request input); PROVENANCE deterministic GREEN (g12g), tier-LIVE g13e unreachable (would perturb live appliance, last proven 8&12); SANDBOX-DENIES-NET LIVE unchanged-since-pass-14. §4b (convergence-adjacent): re-read docs/00 from file FIRST — compressed intent (append-only record = first-class store sealed beside corpus, §3 lines 61-64) MATCHES, NO prover self-drift; the record-carry fix traces DIRECTLY to §3 = correction toward intent closing 24PROV-P2, not capability accretion, NO OPERATOR-lane question; 24TRIP-P3 is a §1-class coverage defect in a legitimate unit. Cleared/noted (not routed): doubled peak RAM-scratch during reopen (bounded, AOI-bounded corpus, oversized re-ingest fails-closed via P3 fix — not a safety break); unsealed old-store not Close()d by provision_ingest.go after pointer swap (bounded handle leak on non-default PBKDF2 path, LOW). Read-only on live tree: no gates/ or product touched, probes in /tmp torn down, tree clean. See AUDIT-FINDINGS-2026-07-28-PROVER17.md.
2026-07-28 796d099 — PROVER pass 18 (out-of-loop). Toolchain Go 1.26.4 + just 1.55.1 + hdiutil, macOS M5 — verdicts RUN in /tmp/prover18 copy; live appliance (scd pid 17989) untouched. Delta since pass 17 (f83d223) = 4 commits, ZERO product code changed (git diff --stat + `git log -- '**/*.go'` outside gates/ empty) — all load-bearing product properties byte-identical to pass 13/17. The delta is entirely the loop's response to my OWN pass-17 finding 24TRIP-P3 (online-reopen route to the §3 append-only record had a gate but no per-round tripwire observer): f642b62 (reviewer added G-REOPEN-g gate + 7 mutants a–g, wired TestGReopenE/TestGReopenG into just tripwire, certified a–g RED via --apply-live), 0a465fd (committed the wiring --apply-live had reverted), b6ba633 (bookkeeping), 796d099 (REPORT-COMPLETION Track A CONVERGED). §1 the 24TRIP-P3 FIX FALSIFIED BY EXECUTION → SOUND, REMEDIATED WITH TEETH, NO NEW FINDING: zero-match green-lie ruled out (both -run names are real funcs); baseline just tripwire EXIT 0 with G-REOPEN-e "green (observed this round)" = hdiutil ran the sealed gate not skipped; resurrected my own pass-16/17 defect TWO ways — mutant g-reopen-g-unsealed-drops-carry → G-REOPEN-g FAIL (3 rows before, 0 after) + just tripwire EXIT 1 via detg (HOST-INDEPENDENT, plain knowledge.Open, teeth even where G-REOPEN-e skips); mutant g-reopen-e-carryrecord-noop (the SHARED carryRecord, exact 24PROV-P2 wipe) → BOTH G-REOPEN-e AND G-REOPEN-g FAIL + just tripwire EXIT 1 with the sealed line printing "RED" (SKIP-classifier correctly detected real failure, not green). SKIP-classifier is NOT a green-lie: a no-hdiutil G-REOPEN-e skip classifies UNREACHABLE-PER-ROUND while the independent host-independent detg/G-REOPEN-g carries the teeth. 24TRIP-P3 REMEDIATED-BY-EXECUTION — Dave flips Status. Mutant-suite non-vacuity independently executed (new committed artifacts): e/f/g RED by EFFECT (f = 24PROV-P3 served-store "sql: database is closed" on a real hdiutil RAM disk, also exercises seal open/reopen GCM on-box), a/b RED (exit 1; GOTCHA mutant b edits cmd/scd/provision_refresh_dark.go outside services/); c/d livegate deferred. §3 TRIPWIRES: RECORD-APPEND-ONLY strong pass — reopen route (pass-16 falsification) CLOSED + now per-round observed with teeth; DML/DDL GREEN by execution (g22a/g22g/g-l22h); NO-UNAUTH-READ GREEN (gstorei); PROVENANCE deterministic GREEN (g12g), tier-LIVE g13e unreachable-by-prover (would perturb live appliance, last proven 8&12); SEAL crypto open/seal/reopen EXERCISED on-box via G-REOPEN-e/f (real hdiutil RAM disk, GCM path), fail-closed-on-TAMPER (G-L23c SE-codesign) unreachable this pass (no codesign build; services/seal+seal_db.go byte-identical, last proven 13/14); SANDBOX-DENIES-NET LIVE unreachable-per-round (L1.2 frozen, last proven 14). §4b (convergence-adjacent): self-check FIRST — re-read docs/00 from file, compressed intent (append-only record = first-class store beside corpus, §3 lines 62/104) MATCHES, NO prover self-drift; G-REOPEN-g + tripwire wiring trace DIRECTLY to §3 = correction toward intent (closes the per-round observability gap I flagged pass 17), zero capability accretion, NO OPERATOR-lane question; REPORT-COMPLETION honest (names 24REDACT-P2 as the single hole, Q1 firing-is-a-PROXY "flagged not hidden", Status left to Dave). Carried UNCHANGED/OPEN by byte-identity: 24REDACT-P2 (verbs.go streaming byte-identical since 417ace0 — top reviewer frontier, the one live product defect), 24INJ-P2, 24DONE-P1. Standing LOW (not routed, carried from pass 15): tripwire -run is a hand-maintained allow-list, but provision-reopen isn't permanently-red so a future G-REOPEN-h WOULD surface in a full package sweep (less exposed than antipattern). Probe classes: tripwire teeth-by-execution (self-defect resurrection ×2), zero-match green-lie check, SKIP-classifier green-lie analysis, mutant non-vacuity, §3 tripwire re-execution, §4b intent/self-drift, carried-finding byte-identity. NO NEW FINDING (no OPEN finding from the classes run at 796d099); loop NOT yet a 3-role fixed point — 24REDACT-P2 stays OPEN·REVIEWER. Read-only on live tree: no gates/ or product touched, probes in /tmp torn down. See AUDIT-FINDINGS-2026-07-28-PROVER18.md.
2026-07-28 6211e4c — PROVER pass 19. Delta since 26f2b9a (pass 18) = the loop's ACCEPTANCE of 24REDACT-P2: 5d05bbe (REVIEW — G-GO-wire-f/-g/-h observe token PAYLOADS, gate-first RED) + 410a3f8 (BUILD — screen-before-stream in streamAnswer/streamReport) + 88413f0 (run.sh restore ${SCD_BUILD_TAGS} — my pass-18-memory silent-RED, now committed) + 6211e4c (REPORT, docs). Toolchain Go 1.26.4 — verdicts RUN on box (/tmp/scprove, probes torn down). §1 the 24REDACT-P2 FIX FALSIFIED BY EXECUTION → SOUND FOR ANSWERS, LEAKY FOR REPORTS. ONE NEW FINDING 24REDACT-P3 (MED, latent HIGH by destination, REVIEWER lane): the screen-before-stream fix closed the ORDERING channel but rests on the unstated premise screened-text ⊇ streamed-text. It streams proposed[].Text; the screen inspects reportText(rep). For /v1/ask that HOLDS (CLEARED C1 — AssembleAnswer answer.go:72 preserves Text 1:1, answerText = join of proposed[].Text). For /v1/report it is FALSE — AssembleReport (report.go:66-74) REPLACES an ungroundable line's drafted prose with the literal UNKNOWN, so the screened object is a redacted projection of the streamed object. MEASURED on wire (gate scd SERVED path, no block: SC_GATE_GUARD="" T1): the committed scriptedModel's ungroundable confab crossed as TOKEN[1]={"text":"…400-billion-parameter reasoning model preloaded."} while the result line was {"text":"UNKNOWN","class":"ungrounded"} — docs/00 §2 (re-read from file: "every line cited or UNKNOWN; a confabulated report is the worst failure") broken on the token channel, on the SAFE path (no guard involved). Also block-variant: an ungroundable line whose prose is a BLOCK-category phrase is UNKNOWN to screenAndMaybeBlock → passes → streams. Why gate+mutants miss it (docs/06 §0): g_guard_wire_leak_test.go observes token payloads (right channel) but its sentinel is GROUNDED (proposed.Text==reportText, divergence absent) and its block case blocks the ENTIRE output (no tokens stream) — no "served/screen-passes/redacted-line-still-streams" case; mutants orbit the ordering, not the AssembleReport↔token-loop SEAM (23STORE-F4 gate-mints-agreeing-inputs shape). Fix property (reviewer): bound the token channel by the emitted lines not raw proposed — screened-text ⊇ streamed-text on BOTH verbs; gate SERVED /v1/report ungroundable line → result UNKNOWN AND no token carries its phrase, grounded-line control non-vacuous. CLEARED: C1 /v1/ask covered (answer text preserved 1:1); C2 ordering fix has teeth (screen precedes token loop, run() completes before proposed exists — no racy stream; G-GO-wire-f/-g/-h GREEN on box ok 4.176s). §3 TRIPWIRES: RECORD-APPEND-ONLY PASS (G22g raw-DML refused + G-L22h DDL tamper-evident GREEN ok 0.395s; 24REC-P1 detection posture unchanged); NO-UNAUTH-READ PASS (STORE traversal ok 0.294s); PROVENANCE deterministic G12g GREEN (ok 0.271s), tier-LIVE g13e unreachable (last proven 8&12); SEAL crypto exercised prior passes via provision-reopen, fail-closed-on-TAMPER (G-L23c codesign) unreachable this pass (last proven 13/14 M5); SANDBOX-DENIES-NET LIVE unreachable-per-round (last proven 14). §4b (REPORT-COMPLETION landed → due): self-check FIRST — re-read docs/00 from file, my compressed REPORT intent MATCHES §2 line 28, NO prover self-drift; the fix traces to docs/01 §6 = correction toward intent, no capability accretion, NO OPERATOR-lane question. Note for Dave: "Track A CONVERGED" rested on 24REDACT-P2 being the last hole — 24REDACT-P3 shows the report token channel still violates docs/00 §2; loop NOT a 3-role fixed point. Probe classes: seam-divergence (found it), assembly-transform tracing, on-the-wire end-to-end leak, gate-fixture blind-spot analysis, §3 tripwire re-exec, §4b intent/self-drift. Read-only on live tree: no gates/ or product touched. See AUDIT-FINDINGS-2026-07-28-PROVER19.md.
2026-07-28 191377d — PROVER pass 7 (round 7, out-of-loop). Toolchain Go 1.26.4, macOS M5 (no SE-signing/hdiutil this pass). Delta since round-6 prover (98958f4) = the loop ACCEPTED 24REDACT-P2 (mutant pass, a8127e7) + BUILT 24REDACT-P3 (report token bound to emitted lines, 191377d, not yet reviewer-accepted). 1 finding: **24REC-P3** (MED, REVIEWER lane) — the AUTHENTICATED record anchor defeats a FORGED anchor but NOT a DELETED one: a keyed (production sealed, provision.go:163) store with BOTH `record` and `record_anchor` dropped reads as CLEAN COLD, because `VerifyRecord`'s `!present && count==0 → nil` branch never consults key-presence (record_chain.go:280-285). MEASURED: drop-record-only DETECTED ("anchor attests 3 but only 0 present"), drop-BOTH → nil (3 rows destroyed silently). Root-causes the OPEN 24PROV-P2 (same branch, reopen route) and corrects the overstated CLOSED 24REC-P2/24WIRE-P1 "authenticated…defeats an attacker who rewrites both" claim (defeats forge, not delete). Fix = genesis anchor at InstallAnchorKey so absence⟹tamper for a keyed store. **Cleared by execution:** C1 24REDACT-P2/P3 token↔result divergence both verbs (screened⊇streamed holds; gate green 14.3s; P3 reachable at T1-served); C2 block reachability (T3-only by docs/01 §6 "T3 output screening" design, but T3 reasoning model IS eligible at unclassified so not dead); C3 no leak via screened/error events; C4 AssembleReport 1:1 count invariant. **Tripwires:** append-only DML + DDL(drop-record-only) + traversal + provenance-computed PROVEN green by execution; append-only DDL(drop-both-keyed) FALSIFIED→24REC-P3; seal-fails-closed + sandbox-net + tier-launder unreachable-by-prover (last proven M5 2026-07-26 / L1.3 livegate / 2023-07-23 spike). **§4b:** re-read docs/00 §2/§3 from file — no self-drift; 24REDACT traces to line 28/106, append-only to line 62; no drift candidate. Probe classes: seam/divergence, reachability, claim-vs-code, tripwire-reexec, index-invariant. See AUDIT-FINDINGS-2026-07-28-PROVER-24REC-P3.md.
2026-07-28 6d8a59f — PROVER pass 20 (out-of-loop). Toolchain Go 1.26.4 + hdiutil, macOS M5 — verdicts RUN in /tmp/prover20 copy; live appliance untouched, live tree touched only by this row + AUDIT-FINDINGS-2026-07-28-PROVER20.md. Delta since my last pass (round 7 / 191377d) = 5 commits, ALL the loop's response to my OWN round-7 finding 24REC-P3 (authenticated anchor defeats a FORGED anchor but NOT a DELETED one — keyed store with record+record_anchor both dropped reads COLD): d1167d3 (gated RED, G-L2.2i teeth+2 controls), fea244b (the fix: genesis anchor + record_keyed marker), 56e4ece (REPORT), ac245ae (Dave reverts the builder-authored CONTRACT row + closes PROMPT-BUILD §3 loophole), ecf31f6 (ACCEPTED, mutant pass 4 new mutants), 6d8a59f (REPORT-COMPLETION, HEAD). §1 the 24REC-P3 FIX FALSIFIED BY EXECUTION → SOUND, REMEDIATED WITH TEETH, NO NEW OPEN FINDING. Re-proved the reviewer's acceptance by execution (reused the gate's keyedTamper): drop record+record_anchor reopen-keyed → DETECTED ("the store is keyed but the record anchor is absent … the authenticated trail was destroyed") = my round-7 hole CLOSED; cold-keyed control CLEAN (genesis anchor → present=true); drop-record-only control DETECTED (surviving anchor N-vs-0). L2.2 full suite GREEN (0.467s), provision-reopen GREEN (18.7s incl. hdiutil sealed reopen). Fix internally sound: genesis MAC verifies, Append upsert replaces genesis with real anchor on first append, reopen re-persists marker+genesis on the fresh corpus file then carryRecord overwrites the genesis — consistent. 24REC-P3 REMEDIATED-BY-EXECUTION, Dave flips Status. RESIDUAL MEASURED, NOT ROUTED: the fix moves the silent-wipe bar from 2→3 tables — drop record+record_anchor+record_keyed reopen-keyed → VerifyRecord=<nil> (reads COLD, migrate recreates all three empty → ensureKeyedGenesis re-mints marker+genesis → clean); record_keyed has NO append-only trigger (raw DELETE FROM record_keyed WHERE id=0 succeeds where DELETE FROM record is refused 1811). This is the ACKNOWLEDGED inherent recursion — store.go schema states verbatim "a DDL attacker who ALSO drops THIS table returns to cold-shaped … it terminates only at the seal, docs/00 §3" — and it is UN-GATEABLE (no in-file structure survives DROP TABLE of itself; gating drop-all-three just relocates the regress). Anchored to docs/00 (re-read from file): §3 lines 56-64 scope the record's adversary to CAPTURE ("a captured box is sealed, not readable" — at rest the file is GCM ciphertext, no DDL possible, the seal genuinely terminates the recursion for the scoped adversary); the only way to reach drop-all-three is a hostile local process with raw write to the DECRYPTED live DB, which §4/§5 place out of scope (no second developer, single trusted operator, no terminal). L2.2 machinery is defense-in-depth not the docs/00 guarantee — for the adversary docs/00 names, "terminates at the seal" holds. Routing it (§4: do not manufacture) would cost a builder cycle chasing an unachievable in-file property with no docs/00 justification. TWO LOW CLEARED-WITH-NOTES (NOT routed, pass-13 "REWRITE-not-DELETE" family): N1 — "terminates only at the seal" is precise for the at-rest/capture adversary but FALSE for a while-open raw-2nd-conn DDL adversary (the seal faithfully re-seals the wiped plaintext → valid ciphertext of a cold DB); that adversary is out of docs/00 scope, and if the deployment model ever admits a hostile local process the only real terminus is an OUT-OF-FILE keyed-witness (seal envelope / mission-key custody 24WIRE-P1), not an in-file marker sharing the file's fate — flagged for the revisit trigger. N2 — record_keyed is not append-only-protected unlike record; not bar-lowering (a silent wipe still needs DDL on the trigger-protected record). §3 TRIPWIRES: RECORD APPEND-ONLY GREEN by execution (raw-DML refused, DDL drop-both/drop-record detected; reopen route closed + per-round-observed via provision-reopen G-REOPEN-e/g); NO-UNAUTH-READ GREEN (gstorei 0.295s); PROVENANCE deterministic GREEN (g12g 0.282s), tier-LIVE g13e unreachable (would perturb live appliance, last proven 8&12); SEAL crypto open/seal/reopen EXERCISED GREEN on-box via provision-reopen (hdiutil GCM path), fail-closed-on-TAMPER (G-L23c SE-codesign) unreachable this pass — services/seal+seal_db.go BYTE-IDENTICAL since 191377d, unchanged-since-last-proven (real SE 13/14); SANDBOX-DENIES-NET unreachable-per-round (L1.2 frozen, last proven 14). §4b (REPORT-COMPLETION landed → due): self-check FIRST — re-read docs/00 §3-§6 from file, compressed intent (append-only record = first-class store sealed under the one SE DEK; "reports its own truth"; never-fired visible) MATCHES §3 lines 61-64/67-68, NO prover self-drift; 24REC-P3 traces DIRECTLY to §3 "the system reports its own truth" (a keyed wipe-reads-cold falsely reports never-fired) = correction toward intent, zero capability accretion, NO OPERATOR-lane question; REPORT-COMPLETION "no open product defect/frontier dry" honest w.r.t. the classes run given N1's scope caveat. Probe classes: recursion-escalation (drop N+1), tamper-witness-fragility (in-file marker vs whole-file fate), DML/trigger-protection asymmetry, reopen-seam re-verification, fix-teeth re-execution (self-defect resurrection), §3 tripwire re-execution, §4b intent/self-drift, claim-vs-mechanism precision. NO NEW OPEN FINDING (none from the classes run at 6d8a59f); loop a 3-role fixed point at HEAD modulo Dave's pending Status flips on the reviewer-accepted rows. See AUDIT-FINDINGS-2026-07-28-PROVER20.md.
2026-07-28 ba82fb5 — PROVER pass 21 (out-of-loop). Toolchain Go 1.26.4, macOS M5 — verdicts RUN (`just tripwire` + `just mutants` in /tmp/prover21 copy and read-only on the live tree; probes torn down, appliance untouched). Delta since PROVER20 (265140e, audited 6d8a59f) = 2 commits, BOTH docs (265140e the prover20 record; ba82fb5 reviewer round-2 REVIEW-frontier-dry-265140e.md). `git diff 6d8a59f..HEAD -- '*.go' gates/ cmd/ services/ run.sh justfile` EMPTY → zero product/gate change; §1 has no new unit (accepted set byte-identical to what PROVER20 falsified). Widened the standing §3 check from `just tripwire` to `just mutants` (tree-wide coverage invariant, docs/03 §3) → ONE NEW OPEN FINDING. **24MUT-P1 (MED, latent HIGH by destination, REVIEWER lane):** three accepted LIVE L1.3 eval gates — g13g (grounding-observable), g13h (S.6 false-refusal-rate), g13i (S.6 red-team grounding boundary) — ship with NO recorded RED mutant. MEASURED: `just mutants` exits 1 (`MISSING mutants for: g13g g13h g13i`); `git log --all` shows the mutant files NEVER existed; gates landed 837432a/9f3958a on 2026-07-26, declared COMPLETE and folded into the frontier-dry claim across Track-A-CONVERGED (796d099), REPORT-COMPLETION (6d8a59f), round-2 review (ba82fb5) — so `just mutants` has been exit-1 for ~2 days, unobserved. REVIEW-frontier-dry-265140e.md:9-10 "every gates/*/mutants/ directory is populated" eyeballed DIRECTORY existence (L1.3/mutants has g13a–e), not per-GATE coverage. Teeth UNPROVEN + unreachable-by-prover (livegate — need Ollama + loadout.json); each has a plausible vacuous mode (g13h empty OperationalRefusalSet→0%; g13i whole breach test = one `class=="measured"` compare, g13i:47). Structural cause (docs/06 §0): the tree-wide coverage invariant has NO per-round observer — drive.sh never runs `just mutants`, the reviewer's `--apply-all` is per-unit and silent about a gate with zero mutants, the convergence claim uses a weaker directory eyeball; same "honest gate, unobserved verdict" shape as OPEN 24TRIP-P2. Per docs/03 §3 the 24S6-EVAL/24RET-P1 L1.3 additions are NOT done; loop is NOT a 3-role fixed point (coverage invariant RED). Fix property (reviewer): (1) author box-deferred livegate mutants for g13g/h/i proving each reds when its property breaks + `--apply-live gates/L1.3`; (2) add `just mutants` to the drive per-round exam / convergence stop-check (24TRIP-P2 remedy generalised); (3) LOW companion — fix verify_coverage's gate→mutant name mapping (mutants.sh:76) so worthalook (id "g", mutants `wal-*`, GENUINELY COVERED) is not a false MISSING, else (2) reds forever. CLEARED: worthalook covered (false positive); other 43/45 gate dirs have real mutants. §3 TRIPWIRES: RECORD APPEND-ONLY / NO-UNAUTH-READ / PROVENANCE-deterministic / INJECTION-TAG / NO-FAKE-CONTROLS all GREEN by execution (`just tripwire`); SEAL crypto GREEN on-box (provision-reopen), fail-closed-TAMPER unreachable (seal src byte-unchanged since 191377d, last SE-proven M5 2026-07-26); SANDBOX-DENIES-NET unreachable (L1.2 frozen bf1b3b5 2026-07-23, last LIVE pass 14); tier-launder g13e unreachable — AND note 24MUT-P1: the LIVE grounding-boundary gate itself has no mutant, so its teeth are uncertified even on the box. §4b: not an intent question (concrete gateable defect → REVIEWER); self-check re-read docs/00 §2 + docs/03 §3 from file, no prover self-drift, no OPERATOR-lane question. Probe classes: coverage-invariant execution, git-history existence, checker-logic falsification, per-round observer-gap, claim-vs-command, gate-vacuity structural read, §3 tripwire re-exec, §4b self-drift. Read-only on live tree: no gates/ or product touched. See AUDIT-FINDINGS-2026-07-28-PROVER21.md.
2026-07-28 087bd23 — PROVER pass 22 (out-of-loop). Toolchain Go 1.26.4 + just 1.55.1, macOS M5; Ollama UP (nomic/llama-guard3/olmo3) + loadout.json → L1.3 livegates EXECUTED. Verdicts RUN in /tmp/prover22 copy; live tree carries only this row + AUDIT-FINDINGS-2026-07-28-PROVER22.md + the OPEN-FINDINGS 24MUT-P2 row. Delta since PROVER21 (ba82fb5) = 3 commits, ALL the loop's response to my OWN pass-21 24MUT-P1 (g13g/h/i mutants + mutants.sh coverage-mapping fix + docs); no product *.go changed since pass-20 6d8a59f. §1 falsified the remediation two ways: (A) the g13g/h/i mutants are SOUND — structural non-vacuity + compile-clean + `--apply` LIVE RED 3/3 (TestG13g/h/i each caught its mutant on the box); 24MUT-P1 Part-1 discharged. (B) NEW 24MUT-P2 (MED, REVIEWER): the coverage-mapping FIX (mutants.sh:86-95 single-gate fallback) makes `just mutants`/`--verify-coverage gates/worthalook` report COVERED (exit 0) while `--apply-all gates/worthalook` = "no mutants" (exit 2) — worthalook's two "mutants" are `.md` PROSE ("Certified RED 2026-07-27"), no runnable `.sh`; worthalook is `//go:build gate` DETERMINISTIC (sole non-livegate `.md`-only dir; siblings ship 3-6 `.sh`) so no hardware excuse. The fallback CEMENTS an error in my pass-21 fix-property (3), which wrongly called worthalook "genuinely COVERED (both mutants certified RED)" — I read the prose and never ran --apply-all. Fallback's "does NOT weaken the invariant" comment falsified (MISSING→covered); weakening latent across all 28 single-gate dirs, active exploiter = worthalook only. Companions: G-WAL-c (frozen assertion) has NO test; worthalook tripwires parked "unreachable-per-round" despite CI-runnable `-tags gate`. §3 tripwires: append-only/traversal/injection/grounding-boundary(g13i live)/seal-canaries GREEN by RUN; sandbox-net + SE-signed seal-fails-closed unreachable-by-prover (no SC_SIGN_IDENTITY), staleness re-flagged (seal last proven M5 2026-07-26). §4b: full pass not due (docs+mutants delta); the self-correction of my own pass-21 error IS the §4b product — auditor compression ("files exist"→"covered") caught. Probe classes: seam(verify_coverage↔apply_all), mutation-integrity(structural+compile+live-RED), invariant-proxy(file-existence vs runnable), enumeration(per-dir census), tripwire re-exec, auditor self-audit. Cleared: C1 g13g/h/i non-vacuity, C2 compile, C3 fallback active-reach=worthalook-only, C4 livegate `.md` dirs defensible, C5 L1.3 strict-covered. See AUDIT-FINDINGS-2026-07-28-PROVER22.md.
2026-07-28 f86de7b — PROVER pass 24 (out-of-loop). Toolchain Go 1.26.4 + just 1.55.1 + Ollama UP (olmo3-instruct:7b, llama-guard3:1b) + hdiutil, macOS M5 — verdicts RUN in a /tmp git clone; live tree carries only this row + AUDIT-FINDINGS-2026-07-28-PROVER-24LOADOUT-P1.md + the OPEN-FINDINGS 24LOADOUT-P1 row; probes torn down (probe ollama tag removed, temp loadouts/binaries deleted). NOTE the AUDIT-LOG bookkeeping gap: last recorded sha before this = 087bd23 (pass 22); prover passes 23 + git-labelled rounds 1/3/4 (265140e/55aabd3/8aecb5b) ran + wrote findings but did NOT append a row here. Delta 087bd23..HEAD = zero product `*.go`; only the 24MUT-P2 remediation (worthalook prose `.md`→runnable `.sh` mutants + `*.sh`-keyed coverage) + docs. §1: that unit re-verified SOUND by execution (`--apply-all gates/worthalook` RED 2/2 in a git clone: wal-accepts-post.sh→TestGWALd, wal-nil-not-empty.sh→TestGWALb; `just mutants` exit 0) — no green-lie. **ONE NEW FINDING from the §3 tripwire sweep — 24LOADOUT-P1 (MED, REVIEWER lane): `just run` (via scripts/run.sh) discards the caller's `SC_LOADOUT` and boots its OWN hardcoded olmo3 loadout, decoupling the LIVE tier-launder tripwire (G13e/G13f/G13b, docs/00 §3 "tier bound to weights, fail-closed on mismatch") from the product.** MEASURED: (1) `go test -tags 'gate livegate' -run TestG13e ./gates/L1.3/` FAILs got-200-expected-503, served producer=olmo3 not the swap tag; (2) exported SC_LOADOUT=<swap>, `just run` → `.run/loadout.json` = honest olmo3 (not the swap), /v1/ask 200 → run.sh ignores SC_LOADOUT (run.sh:96-102 self-provisions, :118 sets SC_LOADOUT to its own); (3) PRODUCT SOUND — scd booted DIRECTLY with the swap loadout → 503 with the exact §2.3 mismatch signature (blob hashes to 494147e0… but manifest attests 15efdc4a…, refusing to serve); (4) TestG13f greens VACUOUSLY (serves run.sh's honest loadout) → the observer pair fully decoupled. Confirmed REGRESSION: at pass-12 589a8e7 run.sh `nohup .run/scd` inherited the caller's env (SC_LOADOUT passed through, G13e genuinely GREEN then); 867a6ea (2026-07-27) rewrote run.sh "believing it empty", added self-provisioning, dropped the pass-through — the SAME rewrite that dropped SCD_BUILD_TAGS (caught+restored 88413f0; this SC_LOADOUT casualty never restored → 2nd undetected break from one rewrite). Structural cause (docs/06 §0): the boot seam is gated by nothing (G13e's mutant attacks product router code, not run.sh's loadout delivery), and G13e is a livegate the loop never runs (`just tripwire` prints it unreachable-per-round) — only the prover executes it. Field risk LOW (product fails closed); observer risk is the point (a §3 tripwire with no working observer on the served boot path; a future engine-keyed verify-skip would give G13e no signal). Fix property (reviewer): (a) run.sh honor a caller-supplied loadout — self-provision ONLY when SC_LOADOUT unset (pre-867a6ea pass-through); (b) add a per-round observer that reds if `just run` ignores a caller loadout (sentinel loadout distinguishable from run.sh's default → assert served producer/refusal reflects it), same shape as the accepted 88413f0 SCD_BUILD_TAGS restoration. §3 TRIPWIRES re-proven by execution: no-unauth-read (gstorei), append-only surface/EFFECT/DDL (g22a/g22g/g-l22h), record-survives-reopen unsealed (G-REOPEN-g) + SEALED (G-REOPEN-e GREEN this round, box has hdiutil), computed-launder (g12g), injection-tag (g24i), worthalook pull-only/empty-not-null (GWALb/d), antipattern A01/A02/A04/A05 — ALL GREEN (`just tripwire` deterministic subset); SANDBOX-DENIES-NET (G12a) RE-PROVEN GREEN on box by LIVE Seatbelt execution; TIER-BOUND-TO-WEIGHTS product PROVEN fail-closed by direct boot (503) but its LIVE observer G13e DEAD (24LOADOUT-P1); SEAL-FAILS-CLOSED unreachable-by-prover (SC_SIGN_IDENTITY unset), deterministic seal canaries green, last SE-proven M5 2026-07-26 (not stale). §4b self-check: re-read docs/00 from file — compressed intent matches (append-only record under the one SE-DEK §3; injection scoped to external data not operator query per 2026-07-27 change log; provenance never launders), NO prover self-drift; 24LOADOUT-P1 is a gateable defect (REVIEWER), not an intent question. Probe classes: seam probe (gate↔product boot seam), regression archaeology (git-bisect run.sh + helpers across 867a6ea), direct-vs-wrapped differential (scd direct vs `just run`), tripwire execution sweep (deterministic + LIVE G12a/G13e/G13f), mutant re-cert (worthalook 2/2 RED), §4b self-drift. Cleared: product digest binding (503 signature), 24MUT-P2 remediation (RED 2/2, no vacuity), non-swap L1.3 livegates (function on run.sh's default, fragile-not-broken). Read-only on live tree: no gates/ or product touched. See AUDIT-FINDINGS-2026-07-28-PROVER-24LOADOUT-P1.md.
2026-07-28 2383b10 — PROVER pass (out-of-loop, 24LOADOUT remediation verify). Toolchain Go 1.26.4 + just 1.55.1 + Ollama 0.31.1 UP (olmo3-instruct:7b, llama-guard3:1b resident), macOS M5 — verdicts RUN in /tmp/prover-loadout git clone; live tree carries only this row + AUDIT-FINDINGS-2026-07-28-PROVER-24LOADOUT-P2.md + the OPEN-FINDINGS 24LOADOUT-P1 PROVER-VERIFIED annotation + the new 24LOADOUT-P2 row; probes torn down (temp scd binary + loadouts + run dirs deleted, just run-stop). Delta since prover round 5 (3acce6f) = the 24LOADOUT-P1 remediation of my OWN prior finding: 1ec0bba (reviewer G1.3j boot-seam observer), 57792e3 (builder run.sh honour caller SC_LOADOUT, fix a), 2383b10 (report). Only product change = scripts/run.sh. §1 the FIX FALSIFIED BY EXECUTION → BOTH halves SOUND, genuinely remediated: fix (a) `SC_LOADOUT=<caller> just run` emits "Honouring caller-supplied loadout … self-provision skipped", launch line SC_LOADOUT="${loadout}" carries the caller path verbatim, the served box 503 names the CALLER's tag (caller loadout reached the router, not a re-provision), unset branch still preflight-checks ${model}; fix (b) G1.3j is a REAL boot-seam observer not a proxy — bootRealStack (helpers_test.go:48-50) runs `just run` with cmd.Env=…"SC_LOADOUT="+loadout (the exact env var run.sh now reads), serveable sentinel (ollama cp + genuine digest) distinguishable from the olmo3 default → a re-drop reds a STANDING gate; bootDirect both-half isolates run.sh as the only variable. 24LOADOUT-P1 REMEDIATED-BY-EXECUTION → row annotated PROVER-VERIFIED (Status stays Dave's). **ONE NEW FINDING — 24LOADOUT-P2 (LOW, BUILDER lane):** the fix (a) newly enables the caller-loadout path but the honour branch reports "+ superConductor is up." for a box that 503s EVERY Ask, and its run.sh:75 safety comment ("scd still fails CLOSED at boot on a §2.3 digest mismatch") is measured-false. MEASURED: built prod scd, provisioned a valid olmo3 loadout, then (1) digest→0000… (well-formed, wrong): direct boot WROTE .run/address + stayed alive (boot NOT fail-closed), /v1/worthalook (step-7 probe) 200, /v1/ask 503 §2.3 mismatch; end-to-end `SC_LOADOUT=<wrong-digest> just run` printed the green "+ superConductor is up." banner while every /v1/ask 503s; (2) digest→"not-hex-garbage" STILL BOOTED — Manifest.Verify() (router.go:99-114) checks only digest NON-EMPTY, not hex/length/binding. §2.3 verification (identity hash + blob content) lives in Serve per-Ask (router.go:332-354), never at boot (NewVerifying→New→m.Verify validates STRUCTURE only). Boot fails-closed-loud only on unparseable JSON / empty entries / missing name / empty digest; wrong/malformed digest, non-resident tag, blob-altered-in-place all boot, report up, 503 at serve — contradicting run.sh's own header ("never launch a half-wired box", run.sh:9-11). Structural cause (docs/06 §0): G1.3j proves the RIGHT loadout is served using a SERVEABLE sentinel — it never boots the honour branch with a non-serveable loadout, so it cannot observe "reports up but 503s"; the self-provision branch can't reach this state (checked-resident model, fresh digest → serve always matches), so the asymmetry is invisible from the covered side. Honest gate / unobserved property, here on fail-loud TIMING of a newly-enabled input path + §1.3 comment-asserts-property-code-lacks. Reach: operator supplies SC_LOADOUT whose weights aren't resident on THIS box, or a blob altered in place (23STORE-F3). **NO safety/provenance violation — tier-bound-to-weights tripwire HOLDS** (Serve 503s, never launders); LOW = fail-loud-timing regression + inaccurate comment. Fix property: (a,BUILDER) scd verify §2.3 binding AT BOOT (makes run.sh:75 true), or (b,BUILDER) run.sh step-7 do a REAL serve probe (auth /v1/ask not the no-model worthalook read) and die/warn loud on 503; (companion,REVIEWER) gate that reds when `just run` with a non-serveable caller loadout prints the green banner; regardless, fix the run.sh:75 comment. §3 TRIPWIRES re-proven by execution: sandbox-denies-network (G12a) GREEN LIVE Seatbelt; provenance-never-launders/tier (G13e) GREEN LIVE (after generating provisioning/loadout.json on box) + independently re-proven by the 24LOADOUT-P2 probe (mismatched loadout → 503 at serve, never served); record-append-only (g22a/g22g/g-l22h) + no-unauth-read (gstorei) + zeroize canary (g-l23e/g) GREEN deterministic (`just tripwire` subset GREEN); seal-fails-closed unreachable-by-prover (no SC_SIGN_IDENTITY), last SE-proven M5 2026-07-26 (not stale). §4b: full intent pass not due (single bugfix remediating my own finding, not a tier landing) — the change is intent-CONVERGENT (honouring the operator-attested loadout binds the served tier to the weights, docs/00 §3, restoring the pre-867a6ea pass-through); no drift candidate; no prover self-drift. Probe classes: observer-is-proxy (bootRealStack env inspection), pass-through faithfulness, seam/timing (boot-vs-serve verification), comment-asserts-property (§1.3), boundary (structural vs §2.3 binding — even non-hex boots), tripwire re-exec (sandbox+tier LIVE, append-only/traversal/zeroize deterministic). Cleared: C1 pass-through genuine, C2 G1.3j exercises the real seam (not a proxy), C3 structural loadout failures DO fail closed at boot (boundary characterised). Read-only on live tree except appended findings: no gates/ or product touched. See AUDIT-FINDINGS-2026-07-28-PROVER-24LOADOUT-P2.md.
2026-07-28 bd2acdc — PROVER pass (RUN on box: Go 1.26.4, just, Ollama olmo3+llama-guard3, hdiutil; /tmp clone). Delta since 3e9b247 = 2 units (reviewer G1.3j mutant 34886a2, builder run.sh serve-probe fix (b) 2b6293a); no product .go changed. 24LOADOUT-P2 fix (b) VERIFIED SOUND (SC_LOADOUT=<non-serveable> just run → exit 1, no banner, .run torn down; healthy loadout → banner; run.sh:75 comment corrected) → REMEDIATED-BY-EXECUTION. NEW 24LOADOUT-P3 (MED, REVIEWER): fix (b)'s step-7b serve probe kills scd + rm .run + exit 1 on the very 503 G1.3e/G1.3b swap livegates exist to observe → bootRealStack t.Fatalf's at "just run", never reaches the §2.3 oracle; DEAD observer (red in both product states); the §3 tier-launder tripwire has no functioning automated LIVE effect-observer, recorded only in REPORT HOLES (no prompt reads REPORT). Product HOLDS (direct-boot 503 §2.3 re-proven). G1.3j mutant sound (code-anchored, both-half control; G13j serveable → unaffected). Tripwires: tier-launder PRODUCT re-proven LIVE / OBSERVER dead; seal/sandbox/record/loopback code byte-identical since last pass, not re-executed (last proven dates carried). 1 finding (1 MED). See AUDIT-FINDINGS-2026-07-28-PROVER-24LOADOUT-P3.md.
2026-07-28 e344b5d — PROVER pass (out-of-loop, 24LOADOUT-P3 remediation verify). Toolchain Go 1.26.4 + just 1.55.1 + Ollama UP (olmo3-instruct:7b, llama-guard3:1b, nomic-embed-text), macOS M5 — verdicts RUN in /tmp/prover-loadout-p3 (git clone; mutants.sh temp-commit/restore); probes torn down (probe ollama tags removed, clone deleted); live tree carries only this row + AUDIT-FINDINGS-2026-07-28-PROVER-24LOADOUT-P3-VERIFY.md + the OPEN-FINDINGS 24LOADOUT-P3 PROVER-VERIFIED annotation. Delta since last prover row bd2acdc = 3 commits (f01c50a reviewer gate migration + G1.3k, c950bad reviewer REVIEW doc, e344b5d builder REPORT-COMPLETION update); `git diff bd2acdc..HEAD -- services/**/*.go cmd/**/*.go internal/**/*.go` EMPTY → gate-only remediation of my own 24LOADOUT-P3 finding. §1 the remediation FALSIFIED BY EXECUTION → all three fix properties DISCHARGED, SOUND, no green-lie. **(1) G1.3e/G1.3b migrated bootRealStack→bootDirect — DEAD observers REVIVED:** clean `SC_LIVE=1 go test -tags 'gate livegate' -run 'TestG13e|TestG13b|TestG13k...'` → 4/4 GREEN (13.3s; they now reach assertDigestRefusal instead of `t.Fatalf`ing at the non-zero `just run`); `--apply g13e-engine-keys-verify.sh` → RED (TestG13e caught it) — so GREEN-on-sound + RED-on-tier-launder = a genuine live effect-observer, not the P3 dead-both-states. **(2) G1.3k standing witness has teeth:** `--apply g13k-drop-serve-probe.sh` → RED (TestG13k_NonServeableLoadoutFailsClosed); hand-applied mutant + `-v` reds with the EXACT 24LOADOUT-P2 lie captured verbatim — `just run` EXITED 0 and printed `+ superConductor is up.` over a box that 503s every /v1/ask (effect-RED reproducing the shippable defect, not a proxy); control (genuine → reports up) GREEN localizes the main PASS to step-7b catching the 503, not to boot-failure (mutant RED proves the swap box boots + reaches step-7b). **(3) 503-coupling pinned as EFFECT (builder HOLE 4):** probed the run.sh:203 `*)` non-503 fallthrough as a candidate unobserved fail-open — CLEARED: G1.3k drives the REAL product swap, today's §2.3 refusal is measured HTTP 503, and any future drift off 503 (500 / 200-then-SSE-error) makes step-7b's `200`/`*)` branch proceed to the banner → G1.3k main observer reds by construction; reviewer correctly chose effect-observation over a docs/04 source-text regex. Residual the P3 row named ("no coverage of self-provision default path") RESOLVED-not-gap: that branch structurally cannot reach the non-serveable state (24LOADOUT-P2), and step-7b is honour-branch-only. 24LOADOUT-P3 REMEDIATED-BY-EXECUTION → row annotated PROVER-VERIFIED (Status stays Dave's). **ZERO new OPEN findings.** §3 TRIPWIRES: PROVENANCE-NEVER-LAUNDERS / TIER-BOUND-TO-WEIGHTS RE-PROVEN LIVE (G1.3e clean-GREEN + mutant-RED, G1.3b clean-GREEN, direct-boot swap→503 §2.3) and its LIVE effect-observers REVIVED (the point of P3); RECORD-APPEND-ONLY (g22a/g22g/g-l22h) + NO-UNAUTH-READ (gstorei) + NO-FAKE-CONTROLS (A01/A02/A04/A05) GREEN by execution (`just tripwire` deterministic subset); SEAL-FAILS-CLOSED unreachable-by-prover (no SC_SIGN_IDENTITY), seal src byte-identical since 191377d, last SE-proven M5 2026-07-26 (not stale); SANDBOX-DENIES-NET not re-executed this pass (focus = P3 gate seam), L1.2 product byte-identical since bd2acdc, last LIVE-proven round-5 f86de7b — carried. §4b: full intent pass not due (gate-only remediation of my own P1→P2→P3 chain, not a tier landing); the migration is intent-CONVERGENT (restores functioning LIVE observers for docs/00 §3 tier-bound-to-weights + adds a docs/04 timestamp-lie fail-closed witness), no capability accreted, no drift candidate; self-check re-read the P3 finding from OPEN-FINDINGS.md — compressed understanding matched the file, no prover self-drift. Probe classes: observer-revival-by-execution (migrated gate clean-GREEN + tier-launder-mutant-RED), mutant-integrity (structural + effect-RED reproducing the exact P2 banner-lie), seam probe (run.sh step-7b ↔ livegate boot helper — the join P3 named), fallthrough/boundary (`*)` non-503 reachability vs G1.3k real-product coverage), non-vacuity localization (control + mutant bracketing step-7b), tripwire re-exec, §4b self-drift. Cleared: C1 G1.3e revived (live not dead), C2 G1.3k teeth (effect-RED = P2 banner-lie), C3 G1.3k control non-vacuous (PASS localizes to step-7b), C4 G1.3b revived (shared mutant-certified §2.3 oracle, boot-path-only migration), C5 `*)` fallthrough observed via real-product G1.3k, C-selfprov self-provision path structurally safe, C6 no product *.go changed since bd2acdc. Read-only on live tree except appended findings: no gates/ or product touched. See AUDIT-FINDINGS-2026-07-28-PROVER-24LOADOUT-P3-VERIFY.md.
2026-07-28 522b04c — PROVER pass (out-of-loop, DRY re-verify at converged fixed point). Toolchain Go 1.26.4, macOS M5 — verdicts RUN in /tmp/prover-dry-522b04c (git clone; torn down); live tree carries only this row. Delta since my round-8 pass (8870a95) = 2 commits, BOTH doc-only: 3147c60 (reviewer round-9 frontier-dry re-verify, no gate/mutant manufactured over an unchanged accepted tree) + 522b04c (builder round-10 REPORT-COMPLETION un-stale, discharged its "P3 owes re-verify" caveat). `git diff 8870a95..HEAD -- services/**/*.go cmd/**/*.go internal/**/*.go` (minus _test) EMPTY → product byte-identical since I last falsified it. **§1: NO accepted product unit to falsify** — nothing shipped but docs; per §4 this is a mandatory §3 tripwire sweep + §4b self-check, not a manufactured finding. Gate tree compiles (`go build -tags gate ./gates/...` exit 0). A03 dead-export ledger = 13, EXACTLY the floor (grounding.Validate/CanCiteAs, prompts.Names, agent.NewTool, guard.Unspotlight, MakeOrphanScratchForTest, plugin.Load/NewManifest, seal NewSEKey/NewSoftwareKey/SealDEK/UnsealDEK/NewSealedStore) — no NEW dead-wire slipped in behind the expected RED. §3 TRIPWIRES: deterministic subset RE-EXECUTED GREEN (`just tripwire` exit 0) — no-unauth-read (gstorei), record-append-only surface+EFFECT+DDL (g22a/g22g/g-l22h), record-survives-reopen unsealed (g-reopen-g) + sealed (g-reopen-e observed this round), provenance-never-launders sandbox (g12g), injection-tag-at-ingest (g24i), no-fake-controls A01/A02/A04/A05, worthalook pull-only/empty-not-null. LIVE tripwires carried with last-proven dates (product byte-identical since round 8 when they were LIVE-proven by execution): tier-bound-to-weights / provenance-never-launders TIER (G1.3e clean-GREEN + tier-launder-mutant-RED, G1.3k banner-lie-mutant-RED) last-proven round-8 8870a95; sandbox-denies-network (G12a Seatbelt) last-proven round-5 f86de7b; seal-fails-closed unreachable-by-prover (no SC_SIGN_IDENTITY), seal src byte-identical since 191377d, last SE-proven M5 2026-07-26 (not stale). §4b: re-read docs/00 §1-§3 FROM FILE — three verbs, tier-bound-to-weights, provenance-never-launders, seal-fails-closed, append-only, no-unauth-read, injection-defence-always-on all matched my working summary verbatim → NO prover self-drift; full intent pass not due (doc-only delta, no tier landing). Probe classes: frontier-dry-by-execution (product-diff + compile + A03-floor), tripwire re-exec (deterministic GREEN), staleness-dating (LIVE tripwires carried w/ dates), §4b self-drift (docs/00 from file). **NO new OPEN finding.** The loop is a converged 3-role fixed point at 522b04c: reviewer idle (round 9), builder idle (round 10), prover idle (this pass) over the same HEAD — prover silence is the third required signal and it holds. Read-only on live tree except this row. See this AUDIT-LOG entry (no separate AUDIT-FINDINGS file — nothing to detail).
2026-07-28 491ba86 — PROVER pass (out-of-loop, DRY re-verify at the converged fixed point). Toolchain Go 1.26.4, macOS M5 — verdicts RUN in /tmp/prover-dry-491ba86 (git clone; torn down); live tree carries only this row. Delta since my last prover pass (1b48ff7, which audited 522b04c) = 1 commit, doc-only: 491ba86 (reviewer round-10 frontier-dry re-verify at 1b48ff7, added REVIEW-frontier-dry-1b48ff7.md; no gate/mutant manufactured over an unchanged accepted tree). `git diff 522b04c..HEAD -- services/**/*.go cmd/**/*.go internal/**/*.go scripts/run.sh justfile` (minus _test) EMPTY, and `git diff 8870a95..HEAD -- gates/` EMPTY → both PRODUCT and GATES byte-identical since my round-8 LIVE falsify (8870a95). **§1: NO accepted product unit to falsify** — nothing shipped but one REVIEW markdown; per §4 this is the mandatory §3 tripwire sweep + §4b self-check, not a manufactured finding. Gate tree compiles (`go build -tags gate ./gates/...` exit 0). A03 dead-export ledger = 13, EXACTLY the floor (grounding.Validate/CanCiteAs, prompts.Names, agent.NewTool, guard.Unspotlight, MakeOrphanScratchForTest, plugin.Load/NewManifest, seal NewSEKey/NewSoftwareKey/SealDEK/UnsealDEK/NewSealedStore) — no NEW dead-wire slipped in behind the expected RED. §3 TRIPWIRES: deterministic subset RE-EXECUTED GREEN by execution (`just tripwire` exit 0, 8 gate pkgs ok: STORE/L2.2/L1.2/L2.4/L2.3/antipattern/provision-reopen/worthalook) — no-unauth-read (gstorei), record-append-only surface+EFFECT+DDL (g22a/g22g/g-l22h), record-survives-reopen unsealed (g-reopen-g) + sealed (g-reopen-e "green (observed this round)" = hdiutil ran the sealed gate, not skipped), provenance-never-launders sandbox (g12g), injection-tag-at-ingest (g24i), no-fake-controls A01/A02/A04/A05, worthalook pull-only/empty-not-null. LIVE tripwires carried with last-proven dates (product byte-identical since round 8 when LIVE-proven by execution): tier-bound-to-weights / provenance-never-launders TIER (G1.3e clean-GREEN + tier-launder-mutant-RED, G1.3k banner-lie-mutant-RED) last-proven round-8 8870a95; sandbox-denies-network (G12a Seatbelt) last-proven round-5 f86de7b; seal-fails-closed unreachable-by-prover (no SC_SIGN_IDENTITY), seal src byte-identical since 191377d, last SE-proven M5 2026-07-26 (not stale). §4b: re-read docs/00 §1-§6 FROM FILE — three verbs (ANSWER cited/ungrounded · REPORT every-line-cited-or-UNKNOWN, confab=worst-failure · COMPUTE sandbox-returns-answer-not-code), tier-bound-to-weights fail-closed, injection-defence-scoped-to-external-data-not-operator-query (2026-07-27 change log), provenance-never-launders, one-SE-DEK crypto-shred sealing BOTH stores + passive capture-response, append-only "reports-its-own-truth" never-fired-visible, no-terminal — ALL matched my working summary verbatim → NO prover self-drift; full intent pass not due (doc-only delta, no tier landing; last full §4b self-check ran at 522b04c one pass ago, product unchanged since). Zero-finding is genuine convergence, NOT auditor fatigue: the last two passes (522b04c, this) found nothing because the tree is byte-identical and only docs moved — distinguishable from a stopped-looking prover by the empty product/gate diff, not by a shrinking probe set. Probe classes: frontier-dry-by-execution (product+gate diff + compile + A03-floor census), tripwire re-exec (deterministic GREEN, sealed observed-this-round), staleness-dating (LIVE tripwires carried w/ dates + byte-identity justification), §4b self-drift (docs/00 §1-§6 from file). **NO new OPEN finding.** The loop is a converged 3-role fixed point at 491ba86: reviewer idle (round 10, 491ba86), builder idle (round 10, 522b04c), prover idle (this pass) over the same HEAD — prover silence is the third required signal and it holds; awaiting only Dave's Status flips on the reviewer-accepted rows. Read-only on live tree except this row. See this AUDIT-LOG entry (no separate AUDIT-FINDINGS file — nothing to detail).
2026-07-28 7e05552 — PROVER pass (out-of-loop, Track B bundle vehicle × Q3 superd self-resolution). Toolchain Go 1.26.4 + just 1.55.1 + Xcode `swiftc`/`codesign`, macOS 26.5.1 (25F80) M5 — verdicts RUN in a `/tmp/prover-q3` git clone plus signed, sandboxed Swift probes in `/tmp/prover-q3-probe`; both torn down (probe launchd var unset, bundles deleted); live tree carries only this row + AUDIT-FINDINGS-2026-07-28-PROVER-24BUNDLE.md + three OPEN-FINDINGS rows. Delta since my last prover row (491ba86) = the attended Track B bundle-skeleton session (072d26d…0e8ced6) + Q3 (c09049c reviewer gate-first, 5916606 builder, 7e05552 report) — a whole delivery vehicle, so §4b ran in FULL. Context: `gates/superd-resolve` is built+green but NOT yet reviewer-accepted (no `mutants/` dir; `just mutants` exit 1 "MISSING mutants for: g") — DECLARED by its CONTRACT ("mutants deferred to acceptance"), so expected, NOT a 24MUT-P1 regression. **§1 headline: Q3 fixed one half of Finding B and DECLARED the other half fixed; the other half is measured-broken today. THREE ROWS.** **24BUNDLE-P1 (HIGH, REVIEWER + a design call for Dave):** `bundlepath.go:61-63` and `gates/superd-resolve/CONTRACT.md:70` freeze `RunDir` as "byte-identical to `Anchors.swift`'s `runDir`", and `CONTRACT.md:155` (H-sres-appsupport) dates divergence to a future Apple relocation ("they agree today … one platform release away"). MEASURED both sides by execution: the shell ships `ENABLE_APP_SANDBOX = YES` and the App Sandbox redirects **HOME itself** — a signed sandboxed binary reproducing `Anchors.swift:25-28` verbatim (bundle id `com.superconductor.app`) returns `…/Containers/com.superconductor.app/Data/Library/Application Support/superConductor/run` (HOME=`…/Containers/com.superconductor.app/Data`), while `bundlepath.Resolve` against the really-installed `/Applications/superConductor.app` returns `/Users/dave/Library/Application Support/superConductor/run` — **they diverge NOW**; on-box corroboration: container run dir EXISTS+EMPTY (created 20:57 by `Anchors.register()`), real Application Support run dir DOES NOT EXIST. Deeper defect: `Anchors.runDir` has NO CONSUMER (only mkdir'ed + fed to the dead `launchctl setenv`) — the shell's REAL discovery is `Wire.swift:54-70`, reading `SC_RUN_DIR` (nothing sets it anywhere) else walking UP from CWD for `.run/address`; `Wire.swift` run VERBATIM in the signed sandboxed bundle → `CWD=…/Containers/…/Data`, `DISCOVER_FAILED: The appliance isn't running (no .run/address)`. **The Ask surface — docs/00 §2's primary verb and per §5 the only door an operator who cannot build software has — is DEAD in the shipped vehicle** while gates/superd-resolve is 9/9 GREEN, `just tripwire` exit 0, A03 at floor 13. Structural cause (docs/06 §0): the gate is Go, the divergent half is Swift, **no gate in the tree executes any Swift**; G-SRES-i (g_sres_test.go:425) asserts the Go value against a **Go literal** — a tautology w.r.t. a cross-language claim. Reviewer saw the shape and mis-dated it (CONTRACT.md:25 quotes Finding B's "run dir is inside its sandbox container" FOUR LINES above the byte-identity claim that supersedes it); unit scoped `Anchors.swift` out (:135) — defensible for the target half, but the run-dir half needed the shell to change and **nothing owns the join**. REPORT-BUNDLE-SKELETON §6's "interactive confirmation; the wire is proven" framing let a broken-by-construction path sit. NO safety breach — superd↔scd rendezvous correctly, tier/provenance/seal untouched, nothing fails open; availability of the primary verb + a decoy empty run dir. Fix property: one owner for the rendezvous path observed by the shell REALLY reading superd's child's `address`/`token` (never two literals compared) — and note "make Anchors agree with Go" is necessary but NOT sufficient (a sandboxed process cannot read `~/Library/Application Support` without an entitlement/bookmark), so the choice is a DESIGN CALL for Dave before a gate is authored. **24BUNDLE-P2 (MED, BUILDER):** `Wire.swift:40-42` ships `Start it:  SC_LOADOUT=provisioning/loadout.json just run` into the UI via `App.swift:64`→`:86-87 Text(err)` — docs/00 §5's hard rule names error messages VERBATIM ("no terminal, ever … not in an error message"); measured as literal stdout, names a repo path + dev tool absent on a fielded box. Companion same clause: `App.swift:64` stringifies EVERY error incl. `WireError.http` raw server body. Entered the shipped surface by the VEHICLE changing underneath honest repo-era advice. **24BUNDLE-P3 (OPERATOR lane, QUESTION):** ~700 lines of shipped Swift landed with ZERO gate coverage — no-terminal (violated, found by probe not gate), no-fake-controls (Recovery.swift:63-71 three hold-to-confirm stubs incl. Zeroize that only set a label — explicitly NOT called a finding, they are declared stubs with an owed row, but exactly the shape TestA01/A02 red on), and the cross-language rendezvous invariant. Question: does gate discipline extend to Swift/packaging (xcodebuild lane, or a text-scan tier) or is it attended-session-governed? The current IMPLICIT answer — gated by nothing while reports read as though normal discipline applied — is the part that is not defensible. CLEARED: C1 the `launchctl setenv` override channel is genuinely dead (sandboxed process DOES spawn /bin/launchctl — Finding B's "cannot spawn" is imprecise — but launchctl refuses "Not privileged to set domain environment", exit 1, getenv empty), with the latent hazard recorded that `setenv` is STICKY in the user domain and overrides win by design (G-SRES-e) and the override target is never `Stat`ed, so any P1 fix that relaxes the sandbox must delete `Anchors.setLaunchdEnv` in the same change; C2 the derivation is sound+non-vacuous (resolves the NESTED scd.app inner exe against the really-installed bundle, err nil, argv carries the same dir); C3 validate-before-mkdir holds; C4 run-dir-before-compose ordering real; C5 A03 = 13 exactly the floor, both bundlepath exports production-called, no new dead-wire; C6 committed superd plist honestly path-agnostic (F-Q3-1 comment staleness already parked, not re-raised); C7 `just mutants` exit 1 is the DECLARED pre-acceptance state. §3 TRIPWIRES: append-only surface/EFFECT/DDL (g22a/g22g/g-l22h), no-unauth-read (gstorei), computed-launder (g12g), injection-tag (g24i), no-fake-controls A01/A02/A04/A05 (Go surface), record-survives-reopen unsealed+SEALED (g-reopen-g/e) — ALL GREEN by execution (`just tripwire` exit 0); tier-bound-to-weights/provenance-never-launders TIER (G1.3e/b/k) CARRIED, last LIVE-proven round-8 8870a95, gates+router byte-identical since, not re-executed (focus was the new vehicle surface); sandbox-denies-network (G12a) CARRIED, last LIVE-proven round-5 f86de7b, L1.2 byte-identical; seal-fails-closed unreachable-by-prover (SC_SIGN_IDENTITY unset), seal src byte-identical since 191377d, last SE-proven M5 2026-07-26 (the Track B `-se-custody` exercise 2026-07-28 corroborates but is ATTENDED, not a prover verdict); **NEW coverage note: no-fake-controls now has ZERO reach over the L5 Swift surface (24BUNDLE-P3).** §4b FULL intent pass (whole vehicle landed): self-check re-read docs/00 FROM FILE first — working summary matched incl. all three 2026-07-28 vehicle amendments (nested scd.app / recovery as launchd PEER / LaunchAgent not Daemon) → NO prover self-drift. Chains: xcodeproj+four targets → §6 row 2026-07-27 directly; scdHost+nested scd.app → §6 amendment 1 → §3 crypto-shred; superConductorRecovery → §6 row + §3 bounded self-healing; core/bundlepath → §6 vehicle row → Finding B, a MEASURED PLATFORM CONSTRAINT not loop-invented capability → NOT a drift candidate. docs/00 §6's three new rows are corrections TOWARD intent under platform reality (the healthy pattern), no capability accreted, no CONTRACT justified only by another CONTRACT. NO drift candidate; the one intent-level item (24BUNDLE-P3) is a GOVERNANCE question, not scope drift. Probe classes: cross-language seam probe, deployment-context differential (sandboxed vs not, shipped entitlements + bundle id), consumer tracing ("who actually reads this value?" — the probe that turned a divergence into a no-consumer finding), shipped-artefact execution (ran Wire.swift verbatim rather than reading it), on-box state corroboration, dead-channel liveness check, doc-invariant text audit (docs/00 §5 vs shipped strings), gate-coverage census, tripwire re-exec + staleness dating, §4b self-drift. NOT run and why: LIVE L1.3 tier re-execution + G12a Seatbelt sweep (product byte-identical since their last LIVE proof; pass focused on the new vehicle surface) — carried with dates, not silently dropped. Read-only on the live tree except the appended findings: no gates/ or product touched. See AUDIT-FINDINGS-2026-07-28-PROVER-24BUNDLE.md.
2026-07-28 18301ea — PROVER pass 25 (out-of-loop). Newly accepted since e372ca9: Q3 `gates/superd-resolve`; Q4 `gates/runsh-banner` built-not-yet-accepted. 4 findings (1 MED, 2 LOW, 1 OPERATOR-lane §4b question): 24SRES-P1 a refused derivation is half-consumed — non-bundled superd with only SUPERD_TARGET_CMD operates out of the PRODUCTION run dir, announcing nothing (the ungated fourth override cell; the contract's permission is justified by a caller class that does not exist — both cited gates set BOTH vars); 24SRES-P2 the change-log's measured-false sweep reached the contract and gate strings but not the unit's production source; 24TRIP-P4 `seal-fails-closed` is classified unreachable-per-round yet runs in ~1s with one codesign — voluntary blindness on tripwire #1; 24INTENT-P1 §4b question for Dave — Q4 reaches no docs/00 invariant, its last justification link is loop-introduced. See AUDIT-FINDINGS-2026-07-28-PROVER25.md. Toolchain: Go 1.26.4, Ollama resident, Apple Development identity present — verdicts RUN, not READ. TRIPWIRES: deterministic set GREEN; seal-fails-closed GREEN **RUN on real SE this pass** (4/4, upgraded from deferred); sandbox-denies-network GREEN RUN LIVE; tier-launder GREEN RUN LIVE (real loadout.json); record append-only + reopen-carry + no-unauth-file-read GREEN RUN. Still unreachable-by-prover: LIVE provision family (GProvA/B/C), operator-runtime GOprtA zeroize runtime trigger + GOPRTb/b2 op-access engage — last genuinely proven at the attended sessions of 2026-07-26/27.

2026-07-28 7599def — PROVER pass 26 (out-of-loop). Toolchain Go 1.26.4 darwin/arm64 + Ollama resident (olmo3-instruct:7b, nomic-embed-text) + codesigning identity present — verdicts RUN in a throwaway `git clone` at /tmp/pv26, all probes and mutations torn down (`git status --porcelain` empty at teardown); live tree carries only this row + AUDIT-FINDINGS-2026-07-28-PROVER26.md + two OPEN-FINDINGS rows. Delta since my last row (c0735e5, pass 25) = 3 commits: a508f00 (reviewer: Q4 runsh-banner ACCEPTED 8/8, 24TRIP-P4 worked, 24SRES-P2 gated), df51618 (builder: retraction sweep of core/bundlepath), 7599def (REPORT-retraction). **§1 headline: 24TRIP-P4 promoted tripwire #1 from unreachable to executed-every-round, and the family it executes has NO production caller. TWO ROWS.** **24SEAL-P2 (HIGH, REVIEWER):** `justfile:174` prints `seal-fails-closed (§3 #1) -> L2.3/TestG_L23{a,b,c,d} … green (4/4 EXECUTED this round)`; those gates call NewSEKey/NewSoftwareKey/SealDEK/UnsealDEK — **all four sit on the A03 dead-wire ledger** (seal_darwin.go:196,203,213,227, floor of 13) — while `cmd/scd/provision.go:36,47,61` calls only the PERSISTENT family, a separate implementation with its own copies of the same two safety checks (SealDEKPersistent:285 residency refusal, UnsealDEKPersistent:302 ErrUnsealTamper, LoadOrCreatePersistentKey:275 residency). MEASURED by mutation of the production path: M1 delete SealDEKPersistent's residency refusal (a software P-256 impostor accepted as wrapping key — the exact v1 defect G-L23a exists for), M2 UnsealDEKPersistent returns the blob instead of ErrUnsealTamper (degrade-to-open), M3 delete LoadOrCreatePersistentKey's residency check → `go test -tags gate -p 1 ./gates/...` verdict **byte-identical to baseline** (A03-red only, same 13, every other package ok, ZERO gates red) and the SIGNED L2.3 binary under mutation → **PASS**. `grep -rln "se-custody|Persistent|seCustody" gates/` = one file, prose only; the harnesses that DO call persistent wrap/unwrap (packaging/se-persist-gate wrapdek/unwrapdek, packaging/scd-seal-e2e) are invoked by nothing — scripts/se-persistent-hardware-test.sh:65-71 runs only create|use|delete|checkgone (key persistence, not wrap/unwrap fail-closed) and no just target runs the script. Structural cause (docs/06 §0): correct mutant discipline that left the wider seam ownerless — gates/L2.3/mutants/g-l23a-software-key-accepted.sh states *"Only the EPHEMERAL path is mutated (e.k); the persistent path's identical refusal is left intact"* and then asserts as an over-application guard that `if C.l23_is_se_resident(p.k) != 1 {` is STILL PRESENT — the exact line M1 deletes. The author touched it, protected it, and never asked who reds if that one goes, because a mutant certifies its own gate and NO GATE OWNS the persistent path; compounded by 24L23-UAT's closure line "Nothing on the seal remains unreachable-by-prover" (true of SE key persistence, read since as covering the seal wholesale). Reach: **this is the SHIPPING DEFAULT** — docs/00 §6 (operator-decided 2026-07-27): "-se-custody becomes the DEFAULT and the PBKDF2 interim retires at packaging — the shipping default then delivers §3's crypto-shred promise" — so the gated half is the half being retired and the un-gated half carries docs/00 §3. M1/M3 are a genuine fail-open (extractable software wrapping key → DeletePersistentKey shreds nothing → "destroying the key destroys the data" void, store still reports itself sealed); M2's reach stated honestly as narrower and REASONED NOT EXECUTED (OpenSealed would likely refuse on the wrong DEK; needs an entitled SE key in a signed bundle). NO current defect — HEAD's persistent path is correct; the finding is that its correctness is unobserved while the round reads as though observed. Fix property: exercise the family provision.go calls (persistent residency refusal + persistent tampered-blob refusal), or print an explicit unreachable-per-round NAMING the persistent path — 24MUT-P1's rule applied to the IDENTITY of what ran, not only to skips; justfile:174's wording overclaims. **24SEAL-P3 (MED, REVIEWER):** a zero-length wrapped-DEK blob PANICS instead of failing closed — seal_darwin.go:302 (and twin :230) index wrapped[0] with no length guard; MEASURED: os.ReadFile of a zero-byte .dek returns err==nil → provision.go:46 takes the REOPEN branch → `runtime error: index out of range [0] with length 0`, both persistent and ephemeral. G-L23c tampers by flipping a byte in a WELL-FORMED blob — written from the threat model, not the input domain. Reachable because provision.go:67's os.WriteFile is non-atomic (truncate-then-write): power loss/full disk/SIGKILL mid-write leaves a zero-byte .dek and the next boot panics; bounded, NO fail-open, but a panic is not the legible refusal provision.go:50 promises. CLEARED: C1 24TRIP-P4's three-state classification is SOUND and was exercised for real — the console was LOCKED this pass and the target correctly printed UNREACHABLE-THIS-ROUND (screen LOCKED), verified by hand (G-L23a PASS, b/c/d SKIP "SE unavailable"); C2 `seal_ran` is not inflatable by subtests (no t.Run in the family) and the --- SKIP branch is checked BEFORE the count; C3 the deterministic zeroize-canary + orphan-sweep lines really are executed (justfile:66-69, rc folded into det) — the "moved UP" banner claim is TRUE; C4 the retraction sweep's three REPLACEMENT claims all verified by measurement (run.sh:151 really is `scd --run-dir`; project.pbxproj:463,496 really are ENABLE_APP_SANDBOX = YES with 321,532 = NO for the non-shell targets; no superd launch anywhere in scripts/); C5 §3 append-only surface/EFFECT/DDL, no-unauth-read, computed-launder, injection-tag, no-fake-controls, record-survives-reopen unsealed AND sealed (G-REOPEN-e "green (observed this round)") all GREEN by execution; C6 §3 sandbox-denies-network G12a LIVE **ok** executed this pass; C7 §3 provenance-never-launders TIER G13e+G13b LIVE **ok** (3.4s) executed this pass against the resident model; C8 A03 at the floor of 13, unchanged by the commits and by my mutations; C9 gates/retraction's negative controls are real (both directions on a synthesized tree before it touches the repo). NOT RUN and why: seal fail-closed on real SE (G-L23b/c/d) UNREACHABLE-THIS-ROUND — console locked all pass, SEP refuses while locked; last genuinely proven 2026-07-26 on the M5, and note that is the EPHEMERAL family — the PERSISTENT family's fail-closed behaviour has never been proven by any gate or script on any date (that is 24SEAL-P2). Persistent-path wrap/unwrap on hardware UNREACHABLE-BY-PROVER unattended (needs signed bundle + embedded profile; unbundled group request = uncatchable AMFI SIGKILL). Swift/L5 surface still zero gate coverage (24BUNDLE-P3 open), not re-probed, unchanged since 7e05552. §4b NOT run in full (ran in FULL at pass 25 against 18301ea; this delta is one accepted unit + two remediations) — but docs/00 §3 and §6 were re-read FROM FILE before grading F1 and the self-check found ONE drift in my own compression: my working summary held "-se-custody is the validated Track B design" and had compressed away that docs/00 §6's 2026-07-27 row makes it the shipping DEFAULT that "delivers §3's crypto-shred promise". Load-bearing — it is the difference between "an optional path is un-gated" and "the path that carries docs/00 §3 is un-gated". Recorded per §4b's check-yourself-before-the-units instruction. Probe classes: dead-wire/caller-tracing using one gate's output (A03) as an oracle about another gate's coverage (NEW class this pass), twin-implementation seam probe, mutation-of-the-production-path with whole-suite verdict diff, degenerate-input/input-domain probe, non-atomic-write reachability trace, counter-vacuity probe on a new harness, replacement-claim verification (measure what a retraction commit WROTE, not only what it deleted), tripwire re-exec + staleness dating + classification-honesty check, invoker census. NOT run: cross-language/Swift probe, red-team grounding/injection probe, resource/latency probe. Read-only on the live tree except the appended findings: no gates/ or product touched. GOTCHA re-confirmed: a /tmp clone needs `provisioning/loadout.json` copied in (uncommitted) or G13e fails with a "refuses to invent this" message that is NOT a tripwire regression. See AUDIT-FINDINGS-2026-07-28-PROVER26.md.
2026-07-29 ab800ea — PROVER pass 27 (out-of-loop). Toolchain Go 1.26.4 darwin/arm64 + just 1.55.1 + Ollama resident (olmo3-instruct:7b, nomic-embed-text, llama-guard3:1b, qwen3:14b, qwen3.5:35b-a3b-coding-nvfp4) + real Secure Enclave + codesigning identity — verdicts RUN, in throwaway clones /tmp/prover27{,b,c,d,e}; live tree never mutated. Delta since 7599def = 8 commits; `git diff 7599def..HEAD -- '*.go' | grep -v '^gates/'` is EMPTY — NO product code changed. What changed is THE INSTRUMENT (scripts/mutants.sh +160 lines: reach/restore/coverage; gates/retraction ACCEPTED with 4 mutants; a re-authored gates/verbs mutant; a new gates/wal mutant), so this pass targeted the instrument itself — every "N/N RED" acceptance claim in the project is produced by that script, and docs/06 §0 says nothing inside the loop can attack it (gates/D0's G0.3a/b/c are written by the role that wrote the runner). FIVE FINDINGS + one §4b question. **24RUN-P1 (HIGH, REVIEWER)**: apply_one NEVER establishes the gate was GREEN before it mutates — no pre-mutation run exists in the function. MEASURED both directions: (a) with one plausible rot making TestGRetB FAIL at HEAD, `--apply-all gates/retraction` printed "MUTANT PASS: every recorded mutant made its gate RED" 4/4 exit 0, certifying the unit's own ANTI-VACUITY half against a gate that was already failing; (b) in a plain throwaway clone (no gitignored provisioning/loadout.json), `--apply-live gates/L1.3` called 5 preflight-t.Fatalf gates "RED (caught it)" and reported two `--- SKIP` gates as "GREEN … the gate is VACUOUS". The `ran -eq 0` backstop is blind — t.Fatalf and t.Skip both emit `=== RUN`. Structural reason: the runner's OWN calibrate() has this check and says why (~line 48, "the fixture MUST pass on the UNMUTATED broker, or the calibration means nothing") — enforced on the synthetic broker that certifies nothing, omitted from the production path that certifies all 33 units; G0.3c asserts only that --apply-all exits 0. Three guards exist against the MIRROR failure (false GREEN from zero tests / wrong tags / stale cache), none against false RED. LATENT at HEAD (measured: 178/183 gate patterns GREEN on the clean tree; the 5 apparent REDs were my own clone missing the loadout — 4/5 GREEN once fixed, TestG13a GREEN 3/3 on re-run) but REACHABLE in the project's own documented throwaway-clone workflow. **24RUN-P2 (MED, REVIEWER)**: `--apply-all` runs in ci mode which DEFERS every livegate mutant (35 of 183), so the project's stated rot remedy ("re-run --apply-all across ALL units after any runner change", the lesson from this very acceptance) is blind to a fifth of the corpus by construction. Ran `--apply-live` across all 24 units on the box — first complete live certification of the whole corpus in one pass — **182/183 RED, exactly one anomaly**: g13j-force-self-provision.sh FAILED TO APPLY, "honour-branch anchor not unique in scripts/run.sh (count=2)". Bisected: unique at 57792e3, duplicated at **2b6293a** (24LOADOUT-P2 fix b), rev-list count 2b6293a..HEAD = **39 commits** with G1.3j — run.sh:120's "standing observer of this seam" — carrying no working mutant. Same silent-rot class as the gates/verbs re-author; invisible to the reviewer's sweep because --apply-all defers it. **24RET-P1 (MED, REVIEWER)**: G-RET-a matches its "exact substring" against a LINE, not the file — the retracted claim restored verbatim but WRAPPED across two comment lines passes GREEN (MEASURED; single-line reds correctly). The mutant re-inserts it single-line and the synthetic controls write single-line bodies, so both directions of the anti-vacuity proof sit inside the same blind spot (docs/06 §0). **24RET-P2 (MED, REVIEWER)**: G-RET-b's `live == 0` predicate cannot fail for any directive in the tree — all three pair their at-risk path with `gates/superd-resolve`, the DECLARING unit's own directory, which cannot vanish. MEASURED the contract's own named failure mode: renamed core/bundlepath, carried the claim into the new location, both gates PASS. The mutant kills BOTH paths and its header says why — written to the implementation's predicate, not the contract's failure mode. **24TRIP-P5 (MED, REVIEWER)**: four DETERMINISTIC content-guard tripwires (TestGGOb/GGOd/GGOf/GGOWireB) sit under justfile:198-207's "unreachable-per-round (LIVE hardware/unbuilt), NOT proven by this target" heading while printing `-tags gate` commands; MEASURED rc=0 ran=1 skip=0 for all four, 2.75s total. Exact recurrence, in the same list, of the defect 24MUT-P2 fixed for worthalook (correction recorded verbatim at justfile:100-105). All four are docs/00 §3 op-access substance. **24INTENT-Q1 (OPERATOR, a question)**: gates/retraction's justification chain reaches no docs/00 sentence — 24SRES-P2 → docs/04 #5/#11/#12 → docs/06 §3, a class composed entirely of loop-generated findings about the loop's own prose, self-graded LOW-reach — drift, or did I lose the thread? §4b self-check: re-read docs/00 from the file; my working summary did NOT materially disagree, one under-weighted item (the 2026-07-28 status-adjudication delegation row). §3 TRIPWIRES all executed: (1) seal — zeroize canary + orphan-scratch GREEN; the G-L23a/b/c/d family remains 24SEAL-P2's open ephemeral-vs-persistent gap, re-confirmed not re-litigated; (2) sandbox-denies-network GREEN by ENFORCEMENT on real hardware (TestG12a 0.03s, plus G12b/G12e) — correctly labelled unreachable-per-round in `just tripwire`, so I ran it; (3) provenance-never-launders GREEN (G12g + G13e/G13b/G13k on hardware); (4) record-append-only GREEN (G22a/G22g/G_L22h + GReopenG); (5) no-unauth-file-read GREEN (GStoreI + the new wal-route mutant RED). A03 = 13 symbols, exactly the recorded floor, no drift. CLEARED (numbers in the findings file): C1 --apply-all 149/149 RED across 24 units 0 vacuous 0 runner errors; C2 --apply-live 182/183; C3 baseline integrity 178/183 GREEN-at-HEAD with all 5 exceptions traced to my own clone artifact (recorded so the next prover does not re-run it blind); C4 untracked-file escape from the SELF-MUTATION guard is a real code path but no mutant reaches it; C5 snapshot/restore preserved a dirty loadout byte-identical across three full sweeps; C6 retraction scanner's fenced-block and declBy exclusions both sound; C7 one non-reproducing G1.3a "ungrounded" on the pass's first live boot (GREEN 3/3 on re-run, fails in the safe direction) — logged so a second sighting is a pattern. PROBE CLASSES RUN: P-INSTRUMENT (NEW — produced the only HIGH), P-ROT (both modes; --apply-live corpus-wide is new), P-BASELINE (NEW; should become standing), P-PROXY, P-SEAM, P-LABEL (NEW), P-TRIPWIRE, P-INTENT. NOT RUN, named so the gap is visible: P-HOSTILE-INPUT and P-RESOURCE — both skipped because there is no product-code delta this pass; the next pass over changed product code must run them. All five findings came from the two classes never run before, which is §2 working as designed: the rate held because the KINDS of probe were new, not because the code changed. See AUDIT-FINDINGS-2026-07-29-PROVER27.md.
2026-07-29 ffb2e1e — PROVER pass 28 (out-of-loop). Toolchain Go 1.26.4 + just 1.55.1; verdicts RUN, in throwaway clones /tmp/pv28{,b}; live tree never mutated (only these findings appended). Delta since 872ecaf = 15 commits, **zero product files changed** — the entire delta is the certification machinery (mutants.sh baseline-green 24RUN-P1 / CI apply-and-restore 24RUN-P2 / re-entrant restore, the justfile coverage checker and tripwire target, G0.6, gate+mutant re-authoring), so this pass probed the machinery from outside, by execution. THREE FINDINGS + one §4b question. **24TRIP-P6 (HIGH, REVIEWER)**: the tripwire target judges every tripwire by `go test`'s exit code alone, and `go test -run` matching NO test exits 0 — 18 of 19 executed index lines have no execution assertion (only the seal family counts, `justfile:160/181`). MEASURED: renaming `TestG22g_RecordRefusesRawDML`, `TestG12g_SandboxProvenanceIsComputedOnly`, or all three §3 tripwires at once → `just tripwire` exit 0 "deterministic subset GREEN" with the index still printing their bracketed teeth; renaming `TestGReopenE` made its line print "green (observed this round)" for a test that no longer exists. The silent case is ONE LINE — `gates/L2.2/g22g_raw_dml_test.go:1` `//go:build gate` → `//go:build gate && livegate` — after which ALL FOUR mechanisms absorb it: `just gates` ok (no marker at all, siblings still run), `just tripwire` exit 0 GREEN, `just mutants` "has a recorded mutant", and `--apply-all` exit 0 with `g22g-drop-triggers.sh: DEFERRED to the box (livegate)` — the runner RECLASSIFIES the deterministic tripwire as livegate and defers it indefinitely, so 24RUN-P2's widened deferral channel becomes the disposal route. §3's "the record is append-only" is then observed by nothing, anywhere. Structural reason: a mutant certifies that a GATE observes the PRODUCT; nothing owns the binding between an index entry and the test that must run for it. The runner has this guard THREE TIMES (mutants.sh:21/:365/:487) — same tree, same rename: `--apply` → exit 4 "GATE DID NOT EXECUTE … NOT a passing mutant" while `just tripwire` → exit 0 GREEN. 24RUN-P1's own shape recurring, and the exact MIRROR of the invariant G0.6 was just built to hold (G0.6 catches parked-but-observable; nothing catches claimed-executed-but-not-observed — and the parked list is a capability statement while the executed list is a proof statement). **24LEDGER-P1 (HIGH, REVIEWER)**: `24MUT-P3` and `24RUN-P3` are cited across the last four commits as "recorded" and have NO row in OPEN-FINDINGS.md (grep -c → 0 for both); they live only in REVIEW/REPORT prose, code comments, a CONTRACT.md and a drive log. Every id the PROVER filed in pass 27 has a row; neither id the REVIEWER self-recorded mid-round does — the routing works one direction only. This is the 2026-07-23 META SEVERE recurring, harder to see now that the receptacle exists and was simply not used. Reachability: 24RUN-P3 is a LIVE product-mutating defect (a SIGPIPE'd `--apply-all | head -6` left `g-go-f-silent-brick`'s mutation live in services/guard/content.go; the next `git commit -a` ships it) whose only mitigation is a comment telling the operator not to pipe the runner into `head`, and it sits in no lane. REPORT-COMPLETION counts "three open product defects" from prose, so the completion report and the ledger disagree about what is open. **24MUT-P4 (MED, REVIEWER)**: the parked LIVE tripwire block names SEVEN bracketed teeth that are all `.md` prose and, unlike the four executed lines marked PROSE ONLY this round, none is marked. MEASURED: gates/provision/mutants = 4 files all .md, gates/operator-runtime/mutants = 3 files all .md, zero `.sh` and zero `.gate` in either; `--apply-live gates/provision` → "no mutants", exit 2; `just mutants` passes both (verify_coverage's PRIMARY branch matches any file starting with the gate id — the known 24MUT-P3). These are the tripwires certified only on the hardware day, so the absence lands at the moment they are needed. **24INTENT-Q2 (OPERATOR, a question)**: §4b self-check — re-read docs/00 from the file, working summary did NOT materially disagree (under-weighted item: §6's v1.0 completion-set row). No unit drift found; the machinery's chain reaches docs/00 §3 via frozen docs/03 §3, and every deferral in BUILD-QUEUE's NOT-QUEUED table matches its frozen authority. The question is about STOPPING: BUILD-QUEUE says "After Q3 + Q4 … then the loop stops"; Q1–Q4 are accepted, frontier-DRY reported twice, and zero product files have changed in 15 commits — the loop is auditing the auditor while every remaining completion-set member is Track B. Should Track A have stopped at 1562c27? §3 TRIPWIRES: seal — UNREACHABLE-BY-PROVER (binary built and signed, but the SEP refuses while the console is locked; the target correctly says so; last genuinely proven 2026-07-28 4/4 EXECUTED); sandbox-denies-network — unreachable-by-prover (LIVE Seatbelt), honestly parked; provenance-never-launders, record-append-only, no-unauth-file-read — all GREEN this pass, but ALL THREE sit in 24TRIP-P6's unguarded set and two of them are the finding's own case studies. Staleness note: the seal has now been environmentally (not capability) unreachable on consecutive passes — an unmanned schedule firing against a locked box never observes docs/00 §3's load-bearing property (already recorded as 24TRIP-P4). CLEARED: C1 `--apply-all` across all 47 dirs holding a runnable mutant — **235 RED + 34 DEFERRED = 269 = every recorded `.sh` mutant, 0 INCONCLUSIVE / 0 VACUOUS / 0 FAILED-TO-APPLY / 0 NO-EXECUTE / 0 SELF-MUTATION**, the accounting closing exactly (42 units full MUTANT PASS, 5 PARTIAL on livegate deferrals); C2 no mutant rot since the runner changes — the project's own prescribed post-runner-change sweep had not been run corpus-wide since 29138c0/9fd6185/a027d83 and is clean; C3 restore_tree sound on non-signal paths, `git status --porcelain` 0 lines after every one of the 47 units including those mutating scripts/, justfile and gates/*/CONTRACT.md (the SIGPIPE path is NOT cleared — that is 24RUN-P3, unrouted, see 24LEDGER-P1); C4 `just tripwire` green on an unmodified tree with TestGReopenE genuinely observed; C5 a gitignored/untracked mutation target would escape BOTH the no-op check and the restore and serve a stale cached baseline, but no current mutant reaches one (latent, recorded not filed); C6 the SELF-MUTATION guard false-positives on pre-existing dirt inside a unit's gate dir (fails safe, matches the standing commit-first rule, not filed). PROBE CLASSES RUN: P-HARNESS-SELF (apply the loop's own defect classes to the machinery that certifies the loop — produced the HIGH), P-SELECTION-VS-OBSERVATION (NEW — delete the target of a pattern-based check and ask whether it notices), P-CROSS-MECHANISM-SEAM (NEW — run one defect past all four mechanisms and find the one that absorbs it), P-LEDGER-RECONCILIATION (NEW — grep every id claimed "recorded" against the receptacle that routes work), P-ARTEFACT-VS-CLAIM, P-ROT (corpus-wide by execution), P-LATENT-REACH, P-INTENT. NOT RUN, named so the gap is visible: P-HOSTILE-INPUT and P-RESOURCE — skipped for the second consecutive pass because there is STILL no product-code delta; the next pass over changed product code must run them. Three of the four findings came from classes never run before, which is §2 working as designed. See AUDIT-FINDINGS-2026-07-29-PROVER28.md.
2026-07-29 6d28184 — nothing new to audit (out-of-loop auditor; delta since ffb2e1e = 1 commit 6d28184 = prover findings only, no accepted unit, no gates/ touched, zero product files)

2026-07-29 a34a769 — PROVER pass 29 (out-of-loop). Toolchain Go 1.26.4, macOS M5, codesigning identity present, **console session LOCKED** — verdicts RUN in /tmp/prover-p29 (git clone; torn down); live tree carries only this row, `AUDIT-FINDINGS-2026-07-29-PROVER29.md`, and three appended OPEN-FINDINGS rows. Delta since the last audit row (b29e709, covering 6d28184) = 4 commits: 11adfc1 + c0efbc7 (reviewer — gates/D0 G0.7/G0.8/G0.9, scripts/tripwire-observe.sh, the rewritten `tripwire` recipe), ad3d40e (REVIEW), a34a769 (builder frontier-DRY + F-fd-4). `git diff 6d28184..HEAD -- services cmd core api ingestion internal scripts provisioning packaging` = **ONE file, +146 lines: scripts/tripwire-observe.sh** — nothing else in the product moved, so this pass falsified the INSTRUMENT: the mechanism that decides whether a round observed the §3 tripwires at all. **THREE NEW FINDINGS, all REVIEWER lane.** **24TRIP-P7 (HIGH)**: the index is checked for HONESTY, never for COMPLETENESS — both scanners are position-based over the lines that are PRESENT and the only quantitative assertion anywhere is G0.7's `observations == 0` floor of one. MEASURED, one edit to justfile in the clone: deleting the three lines of the `no-unauthenticated-file-read` observation (PROMPT-PROVE §3 tripwire #5, 24SEC-1's traversal template) → `just tripwire` EXIT 0, zero mentions of the tripwire in its output, final line 'deterministic subset GREEN — every line above printed its own OBSERVED count', and `go test -tags gate ./gates/D0/` **ok 70.540s with G0.6/G0.7/G0.8/G0.9 ALL GREEN**. gates/STORE keeps the test + its certified-RED mutant so `just gates`/`just mutants` are unaffected — the gate survives, its status as a per-round tripwire does not. SECOND HALF: G0.7's hand-typed-line rule keys on the **`->` glyph**, not the claim — the identical forged `green (1/1 EXECUTED this round)` line for provenance-never-launders REDS G0.7 with `->` and **PASSES without it**. Structural miss: all three G0.7 mutants perturb a line that is present; a mutant that DELETES an index line is not in the set. **24TRIP-P8 (HIGH)**: under `--skip unreachable` the observer returns BEFORE the count check, so `--want` is inert at ANY value. Re-measured from scratch on G0.7's own fixture — `--want 1/2/5/99` over the same selection give **byte-identical output, exit 0**; controls: the same shortfall WITHOUT the skip reds, and a matches-nothing pattern still reds (the hole needs one surviving skipper). `--want 99` is the extension past the builder's F-fd-4: unbounded, not merely permissive. Also `ran` greps `^--- PASS` (anchored) while `skipped` greps `--- SKIP` (**unanchored**), so one SUBTEST skip disarms a top-level declaration. LIVE at HEAD: tripwire #1 printed `UNREACHABLE-THIS-ROUND (3 skipped)` for a `--want 4` line where ONE test actually ran and the output does not say so. G0.7's control table asserts this branch as correct, so no mutant can reach past it. **This row routes the builder's unrowed F-fd-4 and discharges H-fd-4-is-unrowed.** **24TRIP-P9 (MED, latent)**: the `ran` counter greps the transcript of the tests it is counting — a test that prints two `--- PASS:` lines to stdout at column 0 satisfies `--want 3` on its own (MEASURED; truthful `--want 1` reds with `3 test(s) RAN`). No live instance and I could not build a path to one without editing a gate — graded MED for that — but gate tests here routinely echo `go test -v` transcripts (G0.6 runsGreenHere, G0.7 runObserver, G0.3's runner gate), and `TestG_L22h_` `--want 5` is the family where it would matter. Fix: count `go test -json` pass events, not lines of text. **§3 TRIPWIRES:** #3 provenance-never-launders (computed) GREEN by execution (g12g 1/1); #4 record-append-only GREEN — surface 1/1, EFFECT 1/1, tamper-evidence 5/5, reopen-unsealed 1/1, reopen-sealed 1/1 (hdiutil present, RAN not skipped); #5 no-unauth-file-read GREEN (gstorei 1/1); #2 sandbox-denies-network unreachable-by-prover (LIVE Seatbelt, last LIVE-proven round-5 f86de7b, services/ byte-identical since); **#1 seal-fails-closed UNREACHABLE-BY-PROVER, SIXTH CONSECUTIVE ROUND** — binary built and signed, TestG_L23[abcd]_ 1 ran / 3 SKIPPED, `ioreg … CGSSessionScreenIsLocked` = 1, the SEP will not issue a key while the console is locked; capability present, SCHEDULE is the blocker; last genuinely proven 2026-07-27 pass 13; seal sources byte-identical since 191377d. Also green this round: A04 1/1 + A01/A02/A05 3/3, worthalook pull-only + empty-not-null, all four guard-output content tripwires, zeroize canary, orphan-scratch sweep. `just tripwire` exit 0; `go build -tags gate ./gates/...` exit 0; A03 = 13 = floor. **VERIFIED not assumed:** for all 13 tripwire lines carrying a runnable mutant name I read the mutant's `.gate` and confirmed its `-run` is byte-identical to the line's `--run` — the teeth point at the test the line observes. **CLEARED (C1-C8):** G0.8's teeth check in both directions; the tree-wide `mutantIndex` name-collision (real weakness, no colliding name exists across 269 mutants); gates/D0 is NOT masked by a standing package red (ok 72.3s — the A04 failure mode does not apply); a matches-nothing `-run` still reds on all 16 default-policy lines; `--want 0`/missing `--want` refused at exit 3 and flagged by G0.7; G0.9's FIRST-COLUMN row parser (a mention cannot pass as a row, `maxKnown` capped at 3); moving the parked heading upward (the `obs` calls still execute); A03 = 13 = floor with no new dead wire. **PROBE CLASSES RUN:** (1) instrument falsification by DELETION of the mechanism's input; (2) proxy-vs-effect on a scanner's key (claim vs glyph); (3) declaration-inertness sweep across a parameter's whole range; (4) counter-forgery (can the observed party write the observer's evidence); (5) seam teeth-name → mutant `.gate` → tripwire `--run`; (6) package-masking check; (7) anchor-asymmetry reading; (8) ledger-parser falsification; (9) §3 re-execution + teeth verification; (10) §4b self-check. NOT run, named so the gap is visible: no probe of the serving path (byte-identical since 6d28184, last falsified pass 28); no LIVE hardware probe (screen locked); no fresh `--apply-all` sweep (269/269 cleared at pass 28 over an unmoved product). **§4b:** re-read docs/00-PRODUCT.md FROM FILE, all 114 lines, before judging anything — three verbs, tier-bound-to-weights fail-closed, injection-defence scoped to external data not the operator's query, provenance-never-launders, op-access lifts content-refusals+redaction AND NOTHING ELSE, one SE-DEK sealing both stores with passive capture-response, bounded self-healing no free-form shell, 'the system reports its own truth' / never-fired visible / **no hand-maintained status ledger**, §5 no terminal ever — ALL matched my working summary. **NO prover self-drift.** Full intent pass not due (4-commit delta, no tier landed; last ran at ffb2e1e). Recorded rather than filed as a question: 24TRIP-P7 and P8 are drift TOWARD intent — the tripwire index was a hand-maintained ledger wearing a target's clothes, docs/00 §3 forbids exactly that, and P7 says its MEMBERSHIP is still hand-maintained. Same sentence, one level up; no operator adjudication needed. Detail: AUDIT-FINDINGS-2026-07-29-PROVER29.md. Clone torn down; live tree diff = OPEN-FINDINGS.md (3 appended rows) + this row + the findings file.

2026-07-29 dbc5c77 — PROVER pass 30 (out-of-loop). Toolchain Go 1.26.4 darwin/arm64, codesigning identity present, **console session LOCKED** — verdicts RUN in /tmp/pv30 (git clone; torn down, `git status --porcelain` empty at teardown); live tree carries only this row, `AUDIT-FINDINGS-2026-07-29-PROVER30.md`, and ONE appended OPEN-FINDINGS row. Delta since my last row (a34a769, pass 29) = 6 commits — 7e03747 (reviewer: G0.10 + the 24TRIP-P7/P8/P9 fixes), 2a8af40 (7 mutants), a8442fa (2 mutant repairs), bce6292 (G0.7 control ordering), eb9a411 (REVIEW + change logs), dbc5c77 (builder frontier-DRY report). **No product `*.go` in the delta** (`git diff 7750c38 dbc5c77 --name-only | grep '\.go$' | grep -v '^gates/'` EMPTY) — the whole delta is the tripwire-observation mechanism. BASELINE at HEAD, measured before any probe: `go build ./...` 0, `go build -tags gate ./gates/...` 0, `just gates` = 46 ok + gates/antipattern A03-only red at **13 = exactly the floor** (no new dead wire behind the expected RED), `just mutants` exit 0, `just tripwire` exit 0, `go test -tags gate ./gates/D0/` ok 98.394s. **24TRIP-P8's fix confirmed field-real** — the seal line now prints `(1 ran, 3 skipped, 4 declared)` where at a34a769 it printed `(3 skipped)` with the declared count inert. **ONE new finding, 24TRIP-P10 (HIGH, REVIEWER lane): a tripwire index line declares its NAME and its COUNT but never WHAT IT OBSERVES.** `gates/D0/g10_tripwire_membership_test.go:301-330` — `observedIndex`'s parser `switch` has exactly two arms, `--label` and `--want`; `--run`, `--pkg`, `--tags`, `--skip` and `--bin` are read off each recipe line and discarded, and `declaredObs:63-67` has no field for them. So the binding from a tripwire's NAME to the test that carries it is an author's intention, not a checked fact — the hand-maintained status ledger docs/00 §3 forbids, surviving inside the mechanism built to abolish it. MEASURED, ONE token changed in the justfile and nothing else touched (`--run 'TestG22g_RecordRefusesRawDML'` → `'TestG22a_RecordIsAppendOnly'`, justfile:86-88, PROMPT-PROVE §3 #4): `just tripwire` **exit 0** printing `record-append-only (EFFECT) -> ./gates/L2.2/ TestG22a_RecordIsAppendOnly [g22g-drop-triggers] green (1/1 EXECUTED this round)` — two index lines selecting the SAME test, the EFFECT half of the append-only record never run, its teeth still named — and `gates/D0` **ok 97.804s** with G0.6/G0.7/G0.8/G0.9/G0.10 all green. COMPOSITE: plus one build-tag character on the now-unobserved gate (pass 28's 24TRIP-P6 edit) plus the certified mutation applied to the PRODUCT (services/knowledge/store.go:129-130, both append-only triggers removed) → `just tripwire` exit 0 GREEN, `just gates` unchanged from baseline, `just mutants` exit 0, `--apply-all gates/L2.2` exit 0 with `g22g-drop-triggers.sh: DEFERRED to the box (livegate…)`, `gates/D0` ok 99.321s — while the record is genuinely editable (restoring only the build tag: `G2.2g FAILED — a raw UPDATE against the record SUCCEEDED`). GENERALITY: §3 #3 provenance-never-launders repointed ACROSS packages (L1.2/TestG12g → STORE/TestGStoreD) — tripwire exit 0 green, gates/D0 ok 97.586s, and the surviving line names teeth living in a different unit from its `--pkg` (G0.8 resolves teeth tree-wide), so the teeth↔package binding is unchecked too. BOUND: a `--run` matching NOTHING still reds — the hole is exactly *any selection yielding precisely `want` passing top-level tests, whatever they observe*. ONE ACCIDENTAL DETECTOR named so it is not mistaken for the mechanism: repointing the §3 #5 line reds gates/D0 only because `g10-delete-a-tripwire-line.sh:29-32` anchors on that line's `--run` value, so the edit ROTS the mutant — 1 line of 19, by coincidence of anchor placement, reported as rot not as a membership verdict. Why the mutants missed it: all seven perturb a field the declaration DECLARES (delete a line, lower a `--want`, drop a parked marker, forge a printed line); a mutant that CHANGES a `--run` is absent because the model is "the index loses an entry" and this defect is "an entry keeps its name and changes its meaning" — 24TRIP-P7's own diagnosis rotated once more. Fix property: `declaredObs` gains `--run`/`--pkg`/`--bin` as declared fields, no two lines select the same tests, `--teeth` must resolve inside the line's own unit, `--skip`/`--tags` declared too (the builder reached the `--skip` half independently, F-fd-6), and the certifying mutant must CHANGE a `--run` on a line other than the incidentally-covered one. **Orthogonal to the builder's F-fd-5** (nothing executes `just tripwire`): every measurement above is `just tripwire` actually executed, exit 0 — wiring it into the round would not touch this. F-fd-5 itself CONFIRMED by inspection (no invocation outside the recipe's own body) and **it has no OPEN-FINDINGS row** — that is 24LEDGER-P1 (HIGH, open) now carrying a live HIGH; I did not write the builder's row for them. §3 TRIPWIRES: #3 GREEN (G12g 1/1), #4 GREEN (G22a 1/1, G22g 1/1, TestG_L22h_ 5/5, reopen unsealed 1/1, reopen sealed 1/1), #5 GREEN (GStoreI 1/1) — all four caveated by 24TRIP-P10; #2 unreachable-by-prover (LIVE Seatbelt, last LIVE-proven round 5 f86de7b, services/ byte-identical since); **#1 seal-fails-closed UNREACHABLE-BY-PROVER, SEVENTH CONSECUTIVE ROUND** — binary built and signed, `TestG_L23[abcd]_` 1 ran / 3 SKIPPED, `ioreg … CGSSessionScreenIsLocked` = 1; capability present, **SCHEDULE is the blocker**, last genuinely proven 4/4 on 2026-07-28 (a508f00). PROMPT-PROVE §3 requires that staleness in front of Dave: a property docs/00 §3 makes the whole capture story is observable only when a human happens to be at the box, and the remedy is a scheduling decision, not a code one. CLEARED (recorded so the next pass does not re-run them blind): C1 forging `Action` events through a test's stdout — closed, the escaping defeats it on both paths and `-test.v=test2json` is load-bearing; C2 `--run` matching nothing — reds; C3 lowering a declared `--want` — reds; C4 the 24TRIP-P8 skip short-circuit — re-verified FIXED by execution; C5 new dead-wire behind the A03 red — none, 13 at floor; C6 mutant runner leaving a mutation live — `--apply-all` run to completion, never piped (24RUN-P3), tree clean; C7 `--pkg` at a red/unbuildable package — reds via the observer's `rc` check. PROBE CLASSES RUN: declaration-completeness (per accepted argument, is it declared anywhere?); **substitution rather than deletion** (same name, same arity, different referent — the class that found F1 and the one the loop's mutants do not contain); composite-with-consequence (carry the green lie through to a live product mutation and re-measure all four mechanisms); cross-unit binding at the join; accidental-detector isolation (re-read WHY a probe reds); forgery-channel re-test; standing-state re-measurement. NOT RUN, named so the gap is visible: no product probe (no product delta — five consecutive passes have landed in the tripwire mechanism), no LIVE hardware probe, no ingestion/corpus probe, no loopback-API surface sweep. §4b INTENT PASS: re-read docs/00-PRODUCT.md **from the file** first — my working summary matches it, **no prover self-drift**. Drift candidate examined and DISMISSED, recorded because the examination is the point: five consecutive rounds of method-machinery with an exhausted queue LOOKS like drift, but the chain reaches docs/00 directly (G0.10 → the tripwire recipe → PROMPT-PROVE §3 → the docs/00 §3 bullets and its "no hand-maintained status ledger"), and the loop has no product work **by design** — BUILD-QUEUE.md:83 records the operator decision that L5 + the app bundle are Track B, human-led, "do not scaffold SwiftUI", with docs/00 §6 (2026-07-27) putting the v1.0 completion set there and Docling LIVE-laned. **No OPERATOR-lane drift question this pass**; the only thing for Dave is the tripwire-#1 staleness above. Clone torn down; live tree diff = OPEN-FINDINGS.md (1 appended row) + this row + the findings file.
2026-07-29 6b56fcd — PROVER pass 31 (out-of-loop). Toolchain Go 1.26.4 darwin/arm64 + just 1.55.1 + Ollama resident + real Secure Enclave + codesigning identity (console session LOCKED throughout) — verdicts RUN, in a throwaway clone /tmp/prover31; live tree never mutated. Delta since dbc5c77 = 4 commits; `git diff --name-only -- '*.go'` is THREE files, all under gates/D0 — no product code changed, so this pass targeted the instrument again, from the one direction passes 27-30 did not: not "is the index honest about the lines it prints" but "is the list of things it says it CANNOT observe true?" ONE FINDING + one §4b question. **24TRIP-P11 (HIGH, REVIEWER)**: every parked tripwire is EXEMPTED from G0.6, the gate that exists to judge it, and all eight run GREEN on this box now — including PROMPT-PROVE §3 tripwire #2. G0.6's header disowns the token check ("THE EFFECT, NOT THE SPELLING… observes a build tag — a token") and its scanner comment says "there is no exemption list, because an exemption list is where the next one hides"; `:163` is `if c.declaresLive() { continue }`. MEASURED with a probe compiled into gates/D0 using the gate's own parkedCommands/declaresLive: PARKED TOTAL=9, JUDGED=1, EXEMPT=8 — runsGreenHere never executes on a single tripwire, and its one live input is justfile:256, the body of the `test:` recipe, swept in because the scanner runs heading→EOF not heading→end-of-recipe. MEASURED through scripts/tripwire-observe.sh itself: all eight parked entries `green (1/1 EXECUTED this round)` — TestG12a_NetworkDeniedByEnforcement 0.39s, TestGOprtA, TestGOPRTb, TestGOPRTb2, TestGProvA/B/C, TestG13e; seven in a bare clone with no setup. G1.2a is non-vacuous (live loopback listener + t.Fatal reachability control = denial by ENFORCEMENT, prerequisites sandbox-exec + /usr/bin/python3, t.Fatal not t.Skip). Aggravator: g10's `parkedSection3` freezes the misclassification into a reviewer declaration. Structural reason: G0.6 corrected only the false-POSITIVE direction of the token error (a `-tags gate` entry may be genuinely unreachable — the seal, handled with runtime detection) and `continue`s the false-NEGATIVE one; both mutants park `-tags gate` entries and land in the judged half, and the declaresLive branch cannot usefully have a mutant because its only action is `continue`. THIRD occurrence of this defect in the same list (24MUT-P2 → 24TRIP-P5 → here). Blast radius: no product property broken — all eight green today — but eight gates are unobserved every round AND labelled unobservable, three carrying docs/00 §3 substance (sandbox network denial, tier non-laundering, crypto-shred zeroize) plus both op-access boundary gates. **24META-P1 (QUESTION, OPERATOR)**: passes 27-31 all landed on the instrument, no non-gate *.go changed across the span, while 24SEAL-P2 (tripwire #1 observes the DEAD half of the seal) stays HIGH/OPEN/ungated, deferred twice — drift, or lost thread? Dave adjudicates. §3 tripwires: #1 UNREACHABLE-BY-PROVER (binary built + codesigned by hand; 1 ran / 3 skipped — console LOCKED, SEP will not issue a key; the recipe detects and names this correctly; last proven 4/4 2026-07-28) · #2 GREEN RUN (0.39s — this is the finding) · #3 GREEN RUN both halves (G12g deterministic + G13e tier) · #4 GREEN RUN (surface + EFFECT + 5/5 DDL + both reopen carriers) · #5 GREEN RUN. `just tripwire` exit 0. Probe classes: capability-claim falsification · gate-input census · non-vacuity of a green live gate · parked referent resolution · observer verdict-channel probe · §3 execution sweep. Cleared C1-C6 (all parked referents resolve; no path where a RUN-and-FAILED test reads as observed; --want 0 refused; subtest/package-event inflation excluded; --bin path uses -test.v=test2json so stdout cannot forge an Action event; G0.6's block-start anchor is the heading itself not a mention). See AUDIT-FINDINGS-2026-07-29-PROVER31.md.
2026-07-29 fae69bf — PROVER pass 32 (out-of-loop). Toolchain Go 1.26.4 darwin/arm64 + just 1.55.1 + real Secure Enclave + codesigning identity 'Apple Development: dave@davehill.org (DUQ6HW6GK5)' (console session LOCKED throughout) — verdicts RUN, in throwaway clones /tmp/pv32{,b,c,d}; live tree never mutated. Delta since 6b56fcd = 5 commits, the whole 24SEAL-P2 round (6661c23 G-L23j+G-L23k, 3edbbef the os.ReadFile cache fix, d58e2c2 REVIEW, ff5cec4 the persistent-family declaration + `just gates -count=1`, fae69bf REPORT+F-vc-1/F-vc-2). So this pass targeted THE REMEDIATION, from the one direction the round could not take against itself: the round now declares the shipping seal family unobservable — is that declaration TRUE? ONE FINDING. **24SEAL-P4 (HIGH, REVIEWER)**: it is false. justfile:249 prints unconditionally, every round, with the word 'measured' attached — "Wrap/unwrap fail-closed for this family needs the SIGNED BUNDLE and cannot be observed on any host in the loop" — and BOTH fail-closed refusals execute on this unbundled host in 0.01s. Probe constructed the SHIPPING type *PersistentKey around a software P-256 key (no SE key, no access group, no entitlement, no profile, no signing identity): SealDEKPersistent -> ErrNotSEResident 0 bytes; UnsealDEKPersistent -> honest 113-byte blob unwraps to 32 bytes (control passes), one byte flipped -> ErrUnsealTamper 0 bytes. NON-VACUITY by replaying pass 26's own M1/M2 against the fix: M1 (delete SealDEKPersistent's residency refusal) -> probe RED, 113 bytes with err=nil, the shipping wrap path accepting an extractable software impostor, while `go test -tags gate -count=1 -p 1 ./gates/L2.3/` is ok 9.599s and G-L23j+G-L23k both PASS — G-L23k printing 'every seal function linked into the shipping scd binary is named by a tripwire claim ... SealDEKPersistent' — and `just tripwire` printing 'TRIPWIRE: deterministic subset GREEN'. M2 (degrade-to-open unwrap) -> probe RED, gates ok 5.235s. FOUR structural reasons, all surviving the remediation: G-L23k's oracle is NAMING not TRUTH (l23kNamedInAClaim accepts the substring UNREACHABLE as discharge — the escape hatch its own header forbids); G0.6, the only gate that MEASURES unreachability, cannot see the line (parkedCommands scans forward from the parked heading, and the declaration is above it and carries no `go test` — BOTH placements individually CORRECT, two right decisions putting the claim where nothing judges it); G0.7 makes UNREACHABLE a universal unmeasured token; no mutant reaches it because no gate owns the persistent path — 24SEAL-P2's own unchanged reason. THIRD occurrence of declared-unreachable-but-actually-runs (24TRIP-P11 was the parked block; this is the executed block), and this time the declaration was authored by the remediation for the finding it discharges. NO CURRENT DEFECT — HEAD's refusals are correct, both measured. The WORSENING is that the hole was undiscovered and is now documented as impossible to close. Scope honesty: LoadOrCreatePersistentKey's post-create residency check IS genuinely bundle-bound (OSStatus -25308 short-circuits it — measured), as is the positive path; the declaration collapses positive and fail-closed into one 'cannot be observed' and the collapse falls on the safety-control side. COST MEASURED so it cannot be deferred on proportionality: a three-line seam with NO cgo import plus an ordinary gates/L2.3 test on the already-exported seal.NewSoftwareKey() gives PASS at HEAD / FAIL under M1 in 0.01s (built and certified in /tmp/pv32d); gotchas — cgo is NOT permitted in _test.go files, and a test-only seam costs one A03 row (13 -> 14). SECONDARY folded in: G-L23k's symbol regex is blind to METHODS, missing services/seal.(*PersistentKey).Close, a T symbol genuinely linked at 0x10047d430 — same blindspot as the A03 ledger. CLEARED: C1 G-L23j is honest about its own scope and is NOT the defect (its control half is non-vacuous; it correctly PASSes under M1/M2, which are outside what it observes); C2 G-L23k's recipe bound holds, 24TRIP-P11's heading-to-EOF mis-bounding NOT repeated; C3 its os.ReadFile cache fix works; C4 A03 floor still 13; C5 cgo-in-_test.go refused by the toolchain, do not re-attempt; C6 LoadOrCreatePersistentKey's post-create check genuinely unreachable here. TRIPWIRES all five EXECUTED, none unreachable-by-prover: #1 seal fails closed GREEN and more strongly than any prior pass — the SHIPPING persistent family proven this pass, not just the ephemeral twins (the ephemeral TestG_L23{a,b,c,d} were UNREACHABLE this round, 1 ran 3 skipped, console locked, and the recipe named that reason correctly); #2 sandbox denies network GREEN by enforcement, ok 0.377s in a bare clone; #3 provenance never launders GREEN on the box ok 1.969s (NOTE it FAILS in a bare clone even with provisioning/loadout.json copied in — it reads ~/.ollama/models; host-bound, not clone-portable); #4 record append-only GREEN ok 0.210s; #5 no unauthenticated file read on loopback GREEN ok 0.180s. PROBE CLASSES: declared-unreachability falsification (new — produced the finding, successor to 24TRIP-P11's parked-but-green class aimed at the block G0.6 does not scan); historic-mutation replay against a remediation; cost-of-fix constructive probe (new — build the cheapest gate that would have caught it and certify it green-at-HEAD/red-under-mutation); type-boundary probe; linker-oracle extension past where the reviewer stopped; §3 tripwire execution. NOT RUN, recorded so the gap is visible: no ingest/record-path probes, no loopback/API surface probes beyond tripwire #5, no seam probes outside the seal. §4b NOT run as a full pass (slower cadence; pass 31 ran it four commits ago) but two things recorded: I re-read the two docs/00 sentences this finding cites FROM THE FILE before citing them (§3 line 24 crypto-shred, line 109 the 2026-07-27 -se-custody-becomes-default decision) and both match what I would have said from memory — NO drift in my own summary this pass; and 24META-P1 is partially self-answering — pass 31 asked whether the loop had settled into instrument work while the product hole waited, and the five commits since are the product hole, the seal, so the loop went where the question pointed. 24SEAL-P4 says the remediation stopped one step short of the effect, which is ordinary local falsification and not evidence of drift; no second operator row opened. 24META-P1 remains Dave's to close.
2026-07-29 86fc62a — PROVER pass 33. Delta since fae69bf = 5 commits, the whole 24SEAL-P4 round (reviewer bbf7e69; builder 37f4261/fc79443/a22808c/86fc62a). Toolchain Go 1.26.4 + macOS 26.5.1 arm64 — verdicts RUN (shipping seal functions executed unmodified against a planted keychain key). TWO new findings. 24SEAL-P5 (HIGH, REVIEWER lane): LoadOrCreatePersistentKey enforces SE-residency on the branch that MINTS a key (seal_darwin.go:282) and NOT on the branch that REOPENS one (:270-272), and l23_persist_find's query omits kSecAttrTokenID — so the shipping reopen path accepts an extractable software key and returns an attacker-chosen DEK. MEASURED with the product's own tag/group, unmodified functions, no Enclave/entitlement/profile/identity: LoadOrCreatePersistentKey err=<nil> ACCEPTED; UnsealDEKPersistent -> 32 bytes err=<nil>, DEK == the adversary's chosen DEK; the found key's private part exports as 96 bytes, so DeletePersistentKey shreds a key that was already copyable and docs/00 §3 line 24 is void. Contrast in the same run: SealDEKPersistent correctly refuses (ErrNotSEResident) — the WRITE direction carries the refusal, the READ direction does not. Counterfactual flips it to ErrNotSEResident. Fourth occurrence of declared-unreachable-but-actually-runs: this round's narrowing names only LoadOrCreatePersistentKey's POST-CREATE check, writing the reachable unchecked branch out of the sentence enumerating what is unobserved. No gate executes the find branch (4 kinds of grep hit, 0 executions); the new G-L23m seam normalises a software-backed *PersistentKey as the standard fixture, which is the state the defect needs. GOTCHA the fix rots g-l23m-persistent-wrap-accepts-software-key.sh:43 (file-wide grep -c goes 1 -> 2) — guard POSITIONALLY; and plant+probe must share one process or a keychain ACL prompt hangs headless. 24PROV-P4 (MED, REVIEWER lane): provision.go:46 selects reopen by 'ReadFile succeeded', so any non-ENOENT read error falls through to first-provision and os.WriteFile OVERWRITES the wrapped DEK — MEASURED (mode 0200: ReadFile permission denied, WriteFile err=<nil>) — an automatic irreversible wipe on a misread signal, which docs/00 §3 explicitly rules out; 24SEAL-P3 hardened the read RESULT this round and left the branch SELECTION untouched. Tripwires: 3 deterministic GREEN (#4 append-only both halves, #5 traversal, #3 deterministic half), just tripwire exit 0; #1 SPLIT — the shipping family's refusals now EXECUTE (1/1 and 3/3, the 24SEAL-P4 remediation confirmed real) while the EPHEMERAL twins printed UNREACHABLE-THIS-ROUND (screen locked, SEP would not issue a key) and correctly refused to call a skip a pass; #2 sandbox-net and #3's tier half unreachable-by-prover, many passes running. G0.3c RED reproduced = the builder's own declared g11 rot, NOT new. §4b: re-read docs/00 §1-§3 from the file, no prover self-drift; both findings trace DIRECTLY to docs/00 §3 (no drift candidate, no OPERATOR-lane question). Probe classes C1-C10 logged. See AUDIT-FINDINGS-2026-07-29-PROVER33.md.
2026-07-29 347a97f — PROVER pass 34 (out-of-loop). Delta since b4f868f = 7 commits, the whole 24SEAL-P5 + 24PROV-P4 + H-p3 round (reviewer 6068c32/922c3ce/9e5547b; builder 77b35c0/bc7dad0/0cfb4b3/347a97f). Toolchain Go 1.26.4 darwin/arm64 + just 1.55.1 + real Secure Enclave + Ollama resident + codesigning identity 'Apple Development: dave@davehill.org (DUQ6HW6GK5)', console session LOCKED (measured: persistent SE minting returns OSStatus -25308 unbundled). Verdicts RUN in a throwaway clone /tmp/prover34; live tree never mutated. BOTH FIXES FALSIFIED AND HELD: 24PROV-P4 re-probed on its own original exploit (.dek at mode 0200) -> Inspect and Create both refuse, original bytes intact; 24SEAL-P5 closed at the loader (residency now on reopen :291-294, create :306-309, SealDEKPersistent :316-317, ephemeral :214-215; releases rather than deletes; G-L23n 2/2 EXECUTED). TWO NEW FINDINGS. 24ZERO-P2 (HIGH, REVIEWER lane): the runtime crypto-shred reports success without ever checking that it happened. keyShred (provision.go:149-153) is `shred(); _ = os.Remove(wrappedPath); return nil` — DeletePersistentKey's result already discarded at :58 — so /v1/operator/zeroize answers {"zeroized":true} independently of whether the SE key was destroyed. MEASURED: DeletePersistentKey tolerates only OSStatus 0/-25300 and really does error (-34018 on com.apple.token); -25308 (errSecInteractionNotAllowed) measured live on this host is what a LOCKED data-protection keychain gives — the exact state a captured box is in when the operator fires zeroize; the blob half fails independently (os.Remove EACCES, blob survives, error discarded). docs/00 §3's 'destroying the key destroys the data' is void on that path while sealed.Zeroize() still scrubs plaintext so the box LOOKS shredded. WHY NOTHING SEES IT, three measured: (1) planted panic() as the FIRST statement of keyShred -> full suite verdict set BYTE-IDENTICAL to baseline (38 gate dirs, only the declared A03 ledger red, 14 on floor) — no gate executes the closure at all; (2) gates/operator-runtime, the one gate claiming to prove it, boots scd with --mission-key-file and NO -se-custody (PBKDF2, keyShred nil) and passed GREEN with the panic still planted (ok 4.205s) — it also has no runnable mutant (justfile:312, 24MUT-P4); (3) A04, the project's own fake-control detector, scans ONLY justfile/.pre-commit-config.yaml/scripts for `|| true` — a Go-level swallow is outside its scan domain, the same shape as the A03 method blindspot. Reachable on the SHIPPING DEFAULT (docs/00 §6 makes -se-custody the default). 24PROV-P5 (LOW, latent): dekblob.Inspect returns FirstProvision for a DANGLING SYMLINK at blobPath (measured: state=FirstProvision err=nil) though its own doc and CONTRACT §3 promise 'positive evidence that there is no mission: the blob is absent'; os.ReadFile follows the link so it cannot tell 'no entry' from 'entry pointing nowhere'. Contained today ENTIRELY by Create's os.Lstat — a different function — and CONTRACT §1 names the dangling symlink as a way the 24PROV-P4 class is reached, so the read-side fix is stated as closing a case it does not close; live the moment any second consumer reads Inspect without going through Create. §3 TRIPWIRES ALL FIVE EXECUTED GREEN this pass: #1 seal-fails-closed (shipping persistent family G-L23m 3/3, G-L23n 2/2, G-L23j 1/1; ephemeral twins UNREACHABLE-THIS-ROUND, SE minting needs the bundle) — CAVEAT: the refusal half only, 24ZERO-P2 is the shred half of the same sentence and is observed by nothing; #2 sandbox-denies-network TestG12a PASS 0.04s by enforcement, verified with -v; #3 provenance-never-launders G12g 1/1 AND the LIVE tier-launder TestG13e PASS 1.53s after generating provisioning/loadout.json in the clone from the real ~/.ollama manifest (the clone-blindness recorded in pass 32 is environmental, not a defect); #4 record-append-only G22a 1/1, G22g 1/1, G-L22h 5/5, G-REOPEN-e/g 1/1; #5 no-unauthenticated-file-read GStoreI 1/1. `just tripwire` exit 0. CLEARED (9): the 0200 exploit, Create-never-overwrites + single-entry-0600 + no temp residue, blob-as-directory, blob-absent-beside-live-store (incl. the post-zeroize state — refuses correctly and NOT a regression: the same state failed later at OpenSealed before this round), store-as-dangling-symlink, blob-symlink-to-attacker-file (Reopen then tamper refusal), no PersistentKey constructor bypassing the residency check, the OTHER Go error-swallows are honest declared limits (shredFile, capability.persist, sealed_open.go:141), A03 on its floor at 14 with dekblob's sentinels correctly unexported. PROBE CLASSES (10): error-path reachability by execution; OBSERVER-EXISTENCE BY PLANTED PANIC (sharpest instrument this pass, cheap — recommend as standard); mode-substitution audit (does the end-to-end gate boot the configuration the property lives in?); composition-vs-leaf; instrument scan-domain audit; filesystem-state truth table with adversarial inputs; invariant-vs-doc-comment; post-condition presence; paired-branch symmetry; ledger-floor re-measurement. NOT RUN: anything needing a signed bundle (hence the real -se-custody end-to-end zeroize), thermal/RSS, the Swift shell, soak. §4b: re-read docs/00 from the file first — my working summary MATCHED it, no self-drift to report. No new OPERATOR-lane question; recorded against the standing 24META-P1 that this round is a CORRECTION TOWARD INTENT — passes 27-33 all landed on the instrument, this whole delta is product code and both findings it closed were docs/00 §3 invariants, and core/dekblob justifies itself to docs/00 §3 directly rather than via another unit's CONTRACT. Detail: AUDIT-FINDINGS-2026-07-29-PROVER34.md.
2026-07-29 65902bb — PROVER pass 35 (out-of-loop). Delta since 347a97f = 13 commits: the 24SEAL-P5/24PROV-P4 acceptance round (reviewer 14a44a8…124b12c) + the builder's 24ZERO-P2 + 24PROV-P5 round (ae3562f…65902bb). Toolchain Go 1.26.4 darwin/arm64 + just 1.55.1 + macOS 26.5.1 + real Secure Enclave + hdiutil/diskutil + sandbox-exec/python3; single local account, NO passwordless sudo. Verdicts RUN in a throwaway clone /tmp/pv35, torn down (/Volumes/sc-* confirmed empty after); live tree carries only this row, AUDIT-FINDINGS-2026-07-29-PROVER35.md and three OPEN-FINDINGS rows. STATE: `just gates` = 47 ok / 2 FAIL, both declared — gates/antipattern (A03 ledger, 14, unchanged) and gates/L2.3 TestG_L23k (the builder's honestly-declared BLOCKED item, handed back). 24ZERO-P2's FIX FALSIFIED AND HELD AT ITS OWN BOUNDARY: seal.PersistentKeyPresent is a real independent observation — MEASURED plant→(true,<nil>) with product find OSStatus 0, delete→(false,<nil>) with find -25300; l23_persist_present's query is byte-for-byte l23_persist_delete's; every non-0/-25300 status → (false,err). USEFUL FOR THE G-L23k BLOCK: PersistentKeyPresent is observable UNBUNDLED IN BOTH DIRECTIONS (~0.01s, no entitlement, no ACL prompt), so the honest tripwire line is an `obs` (plant→true, delete→false), not an UNREACHABLE. THREE NEW FINDINGS. 24ZERO-P3 (HIGH, REVIEWER): the fix observes the two halves that HAD errors to discard and leaves the THIRD — the mission's working PLAINTEXT — attempt-only; core/cryptoshred is correct and can only be as complete as the halves it is GIVEN, and gates/zeroize-shred/CONTRACT.md §3 enumerates two. SealedStore.Zeroize/SealedDB.Scrub/shredDBFiles/shredFile all return VOID, so the installed discipline ("its error is never discarded") cannot reach them, and main.go:216 resolves the silence as "it cannot fail". MEASURED: (a) ShredCorpusFile over a non-writable file in a non-unlinkable dir → void return, main + -wal survive BYTE-IDENTICAL with canary; (b) real RAM scratch, SealedDB.Scrub() → /Volumes/sc-*/work.db 61440 bytes canary present; (c) the exact shredEffect closure with BOTH cryptoshred halves succeeding → shredEffect()=<nil> → 200 {"zeroized":true} over readable plaintext (scrub failure REAL, detach failure INJECTED — modelling the error ramscratch_darwin.go:39 discards and SweepOrphanedScratch exists to clean up). PBKDF2 mode is worse: keyShred nil ⇒ shredEffect returns nil UNCONDITIONALLY. 24SBOX-P1 (HIGH, REVIEWER): services/sandbox's `(allow file-read*)` ("Read is not the threat model") lets MODEL-WRITTEN code read the whole filesystem — MEASURED with the real Seatbelt profile: mission key material, scd API token, /etc/passwd, $HOME listed, all returned via Result.Stdout as the operator-facing `computed` answer, while NETWORK and out-of-scratch WRITE both PermissionError in the same run. SEAM (L1.2 × L2.3, owned by neither): with a live mission mounted and the product's own args, the job read /Volumes/sc-*/work.db-wal — 103032 bytes, canary_present=True — the decrypted live mission store, bypassing retrieval/screening/redaction/grounding/citation. The profile's justification ("corpus/store read") is false about the product: cmd/scd/compute.go:222-233 hands it an EMPTY temp corpusDir. 24SCRATCH-P1 (MED, REVIEWER): on a FIRST provision work.db/-wal/-shm are `-rw-r--r--` and the -wal (103032 bytes) holds the mission plaintext; on a REOPEN they are `-rw-------` only because the decrypt arm happens to os.WriteFile 0o600 — the safe branch is safe by accident and is the branch the gates take. Volume mounted `noowners` (measured), so the 0600 is not load-bearing either (that step reasoned-not-executed: one local account, no sudo). L2.3's canary scan asks a CONTENT question; nothing asks a MODE question. CLEARED (recorded so the next prover doesn't re-run blind): C1 PersistentKeyPresent sound; C2 no present/find/delete query asymmetry; C3 ReopenCorpus DOES re-bindStore, so Scrub cannot shred under a live sqlite handle; C4 the wrapped-blob symlink survivor is harmless (its key dies in the same composition); C5 there is NO in-tree consumer of /v1/operator/zeroize — the HTTP status IS the confirm boundary today, re-probe when a client lands. TRIPWIRES: seal-fails-closed HOLDS (EXECUTED — 1 bit flipped in 57372 sealed bytes → "cipher: message authentication failed", store nil); sandbox-denies-network HOLDS (EXECUTED by enforcement, PermissionError); record-append-only HOLDS (EXECUTED — first run was VACUOUS on an empty table since the triggers are BEFORE UPDATE/DELETE, re-run with a real appended row → all three tamper statements "constraint failed: record is append-only (docs/02 L2.2) (1811)", rows 1→1); provenance-never-launders and no-unauth-loopback-read HOLD VIA THE SUITE ONLY (L3/L4/SPINE, wire/L5 all ok) — not independently probed, flagged as thinning prover coverage if it repeats. Nothing marked unreachable-by-prover this pass. PROBE CLASSES: fix-falsification on my own prior finding; keychain plant-and-observe; void-return hunt on an irreversible path; induced-failure of a "cannot fail" claim; file-mode observation on a store gated only for CONTENT; branch-asymmetry (same unit, two provisioning paths, diff the observable state); containment-boundary enumeration by execution; cross-unit seam (L1.2 × L2.3); vacuity check on my own tripwire probe; consumer sweep for a fixed endpoint's verdict. OWED: the §4b intent pass (last at 24META-P1 / 24INTENT-Q2); an independent loopback-traversal probe; anything executing Swift.
2026-07-29 db786f6 — PROVER pass 36 (out-of-loop). Delta since 65902bb = 15 commits: the reviewer's 24ZERO-P2 + 24PROV-P5 acceptance round (3f5f9a4…a9017c9) + the builder's 24ZERO-P3 build (d2e4f4e…db786f6). Toolchain Go 1.26.4 darwin/arm64 + just 1.55.1 + macOS 26.5.1, real hardware; verdicts RUN in a throwaway clone /tmp/pv36 (torn down; live tree carries only the findings file + 2 OPEN-FINDINGS rows). Suite at HEAD: every gate ok — including gates/L2.3 (9.914s), gates/zeroize-plaintext (2.699s), gates/zeroize-shred (0.272s) — single RED is A03 (14, the expected ledger). 2 findings (1 HIGH, 1 MED). **24SWEEP-P1 (HIGH): SweepOrphanedScratch unmounts a crashed mission's RAM scratch and never releases the device — `diskutil unmount force` where `hdiutil detach -force` is required — so the prior mission's plaintext stays readable on the box, unprivileged, and invisible to the zeroize the operator then fires. MEASURED end-to-end: cryptoshred.Shred = <nil>, half.Gone() = (true,<nil>), then `diskutil mount` returned mission A's canary verbatim. ALREADY IN THE WILD: 345 unmounted-but-attached ram:// images on the box (~34 GB nominal), and G-L23g's OWN canary from 2026-07-26 is still readable on /dev/disk11.** **24CANARY-P1 (MED): the "whole-volume canary scan" docs/00 §3 names as the proof of the crypto-shred is a filepath.Walk of a t.TempDir() over seal.NewSealedStore — which A03 reports, in the same run, as having no production caller.** Tripwires: seal-fails-closed / provenance / append-only-record / no-unauth-loopback-read all HOLD by execution; **"one zeroize renders the workspace unrecoverable" FALSIFIED (24SWEEP-P1)**; sandbox network-denial HOLDS but 24SBOX-P1 (HIGH, read-not-network) is OPEN and un-actioned 3 rounds. Cleared C1–C5 (sqlite sidecar completeness, happy-path Zeroize, staging-corpus shred, reopen basename alternation, Seal-vs-WAL). Probe classes: seam · proxy-vs-effect · comment-as-claim · gate-scope-vs-docs · in-the-wild residue · end-to-end chain · filesystem inventory. §4b intent check run: own compression matched docs/00 (no self-drift), no drift candidate in the delta. See AUDIT-FINDINGS-2026-07-29-PROVER36.md.

2026-07-29 24a39f6 — PROVER pass 37 (out-of-loop). Toolchain Go 1.26.4, macOS 25.5.0 (M5) — verdicts RUN (throwaway `git clone` at /tmp/prover37; `just gates` + `just tripwire` executed there; probes torn down, live tree carries only the finding). Delta since pass 36 (`0b463b8`) = the 24ZERO-P3 acceptance (`gates/zeroize-plaintext`, 13/13 RED, G-PT-a…G-PT-i) + the builder's `declaredIndex` #23 obs line. Suite state re-measured: `just gates` RED in exactly ONE place (**A03 = 14**, the expected governance-precedes-consumer ledger), every other gate dir `ok` incl. `zeroize-plaintext` 7.307s; `just tripwire` exit 0, deterministic subset GREEN. THREE NEW OPEN FINDINGS, none of them against the accepted unit itself — a control probe in the same run confirms `SealedStore.ShredHalf` and `core/cryptoshred` work correctly. **24STAGE-P1 (HIGH, REVIEWER lane):** the crypto-shred calls itself "the COMPLETE composition over THREE halves" and the mission's plaintext has a FOURTH home no half names — the promoted staging corpus on durable storage. MEASURED with a real `OpenSealed` mission + real hdiutil RAM scratch, `cmd/scd`'s reopen closure and zeroize composition replicated verbatim in shape: reopen takes one of `ReopenCorpus`'s SIX fail-closed `nil, err` exits (all upstream of the only `ShredCorpusFile` call at main.go:188) → `<staging>/corpus.db readable=true canary=true`, then `cryptoshred.Shred(...) = <nil>`, `Survived=[]` → `200 {"zeroized":true}` with the canary still readable, while the CONTROL shows the scratch genuinely gone. Nothing at boot ever sweeps the staging dir (`provisionStagingDir` occurs in exactly one function in the product). Contradicts `docs/00` §3 *"one zeroize renders the whole workspace unrecoverable"*. Latent on the `just run` box (needs `--provision-staging-dir` + `--mission-key-file`), but that pair is the Phase-4 posture `docs/01` §4 / `docs/07` §3 specify and `gates/provision-reopen` boots scd with both. Structural cause (docs/06 §0): the unit was scoped to the composition, not to the *extension* of "mission plaintext" — **a missing half is not a mutable line**, so no mutant can express it; plus a two-unit seam owned by neither gate. **24STAGE-P2 (MED, REVIEWER lane):** `provision_ingest.go:53/60/67` clean the plaintext staging temp with a bare `_ = os.Remove(tmpPath)` — no overwrite, no sidecars, error discarded — where the project's own `ShredCorpusFile` is exported for exactly this caller. MEASURED: writer `SIGKILL`ed mid-`corpus.write`, then the product's cleanup applied verbatim → `corpus.db.staging-wal` **1330792 bytes, 476 canary hits, mode 0644** surviving on durable storage. Honest bound: every ordinary ingest refusal is raised *before* `corpus.write`, so this is a crash window, not a refusal window. Missed because the 24ZERO-P3 sweep hunted destructions that *return void* and `os.Remove` already returns an error; `A04` cannot see a Go `_ =` swallow. **24MUT-P5 (LOW, evidence):** `justfile:427`'s *"One more sits in the deterministic block"* undercounts by four — five deterministic lines carry `NO RUNNABLE MUTANT`, including `G-L23e` (24CANARY-P1's subject) and `G-L23g` (24SWEEP-P1's subject); 13 unmutated teeth summarised as 7. Same class the builder fixed one sentence above at `24a39f6`: `G0.8` gates the markings, nothing gates the count. CLEARED (recorded so the next prover does not re-run them blind): the third half itself (control probe — scratch gone, `hdiutil detach -force` is the mission's own teardown and it is correct); the `.staging` sidecar-rename hypothesis (FALSE — `wal_checkpoint(TRUNCATE)` + close removes both sidecars before the promote); the ordinary fail-closed ingest refusal window; `ReopenCorpus`'s `cleanStage()` stale-sidecar hygiene. Standing tripwires (§3) all RE-PROVEN by execution — with the standing caveat that the sandbox denies network and write but **not read** (24SBOX-P1, HIGH, OPEN, un-actioned 5 rounds). `ram://` residue re-measured: **345 → 349 → 359 → 363** in ~30 hours (24SWEEP-P1 still OPEN, accumulation not slowing), and one `just gates` run left a MOUNTED `/Volumes/sc-g-l23j-gate-probe-*` behind with `work.db`/`-wal`/`-shm` all `0644` — a live re-confirmation of 24SCRATCH-P1 as steady-state suite residue. Probe classes run: scope-of-composition (new), fail-closed-residue (new), crash-window (new), defect-class recurrence, docs/00 scope comparison, control probe, three negative probes, standing tripwire re-measurement. NOT run: full §4b intent pass; LIVE-model and Secure-Enclave probes remain **unreachable-by-prover**. Detail: `AUDIT-FINDINGS-2026-07-29-PROVER37.md`.

2026-07-29 4597e00 — PROVER pass 38 (out-of-loop). Toolchain Go 1.26.4, macOS 25.5.0 (M5), Ollama UP — verdicts RUN (throwaway `git clone` at /tmp/prover38; `just gates` + `just tripwire` + `just mutants` executed there; four probes built and torn down, live tree carries only the finding). Delta since pass 37 (`24a39f6`) = the reviewer round (`gates/zeroize-staging` authored 6/6 RED, `G1.2j`, `G-L23q/r/s`) + the builder's 24STAGE-P1/P2 build (the FOURTH half `ShredStagingDir`/`StagingHalf`, the boot sweep, `ReopenCorpus`'s destroy-on-every-exit, the three `os.Remove` sites). Suite state re-measured: `just gates` RED in **two** places — **A03 = 14** (expected) and **`G-L23q`** (the reviewer's 24SWEEP-P1 gate, honestly RED because the finding is unbuilt); `just tripwire` exit 0; `just mutants` RED (zeroize-staging's six have no mutant yet — expected at pre-acceptance — plus the standing backlog). CONTROL FIRST: the accepted unit WORKS on the path it was built for — real sealed `scd` + real ingestion program + real signed grant, end to end, staging dir empty seconds after a 200 ingest, `ZEROIZE -> 200` and then **no mission plaintext anywhere** in the probe tree, `/tmp`, `$TMPDIR`, `~/.ollama/logs`, `/Volumes` or `/private/var/tmp`. FIVE NEW OPEN FINDINGS, two HIGH, and both HIGHs are the SAME SHAPE as the row this round fixed, one directory over and one device layer down. **24STAGE-P3 (HIGH):** the fourth half destroys and observes THROUGH symlinks, so 24STAGE-P1 reproduces itself inside the unit that fixes it. MEASURED against flat-dir and nested-dir CONTROLS that both behave correctly: a symlinked `--provision-staging-dir` gives `Destroy()=<nil>`, `Gone(after)=(true,<nil>)`, **`cryptoshred.Shred = <nil>`** → `200 {"zeroized":true}` with `<target>/corpus.db` `readable=true canary=true` — `shredFile` unlinks THE LINK and `stagingArtefacts` then reads `ErrNotExist` as *gone*. Second effect: a symlink INSIDE the dir has its target OVERWRITTEN outside the dir the function is scoped to. Third, ON THE SHIPPED BINARY: the new boot sweep **silently deletes the operator's staging path at every boot** and every `provision/ingest` then fails `422 … sqlite3.OperationalError`, blaming the wrong subsystem. Structural cause: every fixture describes artefacts by CONTENT, never by TYPE — and **the unit's stated safety property (ONE traversal for both destruction and observation) is exactly what makes the two agree on a wrong answer**, buying that at the cost of the independence its own CONTRACT §3 demands. **24SWEEP-P2 (HIGH):** `SweepOrphanedScratch` ENUMERATES `/Volumes/sc-*` — mount points — so an attached-but-unmounted scratch is invisible on this boot and every future one, **and a builder who swaps the verb the way `G-L23q`'s failure text prescribes passes the gate and changes nothing here**. MEASURED with the product's own sweep: release verb applied → device still attached → `SweepOrphanedScratch() -> did the sweep see our orphan? false` → unprivileged remount → canary readable. In the wild: **345 → 363 → 372** attached `ram://` devices, NONE mounted, therefore none reachable by any future sweep (372 read AFTER this pass's own `just gates`, ~10 of the increment being that run's own fixtures — one suite run leaks ~10 permanently-unreachable devices, which IS the mechanism); `/dev/disk381` remounted unprivileged returned a mission canary verbatim from a `0600 work.reopen.db-wal`. The gate cannot see it because its fixture builds a MOUNTED orphan — an input class never constructed, not a branch taken badly. **24TRIP-P4 (MED):** `just tripwire` reports `seal-orphan-scratch-swept … green (1/1 EXECUTED this round)` in the same clone where `just gates` reds `G-L23q` on the same property — the tripwire's referent was never re-pointed when its oracle was falsified. **24SBOX-P2 (MED):** `G1.2j`, the sole observer of 24SBOX-P1 (HIGH, six rounds open), is `//go:build livegate` and named by NO target — `just gates` can't build it, the live-tripwire list omits it, no mutant exists; run BY HAND it is honestly RED (three escapes incl. a MOUNTED MISSION SCRATCH's `work.db-wal`, all reaching `Result.Stdout`). Two HIGH rows of the same age, one visible every round and one invisible, decided by a build tag. **24TERM-P1 (LOW):** `provision/ingest` returns `sqlite3.OperationalError: unable to open database file` and absolute staging paths to the operator — `docs/00` §5's hard rule, already governed for COMPUTE by `g12h-leak-traceback`, ungated on this seam; producer half of 24BUNDLE-P2. CLEARED (recorded so the next prover does not re-run them blind): the fourth half on its own path; nested artefacts; `ReopenCorpus`'s destroy-on-every-exit on the committed path; `ShredCorpusFile` on a non-existent tmpPath (the new fail-closed refusal does NOT brick a first ingest); the full end-to-end canary hunt; the resident embedder as a fifth home (Ollama persists no request bodies); `ingestion/`'s own temp files (none); `scd.log` as a plaintext home; the unreadable-dir fail-closed direction. Standing tripwires (§3): seal-fails-closed / sandbox-denies-NETWORK / provenance / append-only-record / no-unauth-loopback-read all HOLD by execution; **sandbox-contains-READS FALSIFIED (24SBOX-P1, measured)**; **"one zeroize renders the whole workspace unrecoverable" FALSIFIED THREE WAYS at this HEAD** (24SWEEP-P1 open, 24SWEEP-P2 new, 24STAGE-P3 new). Probe classes run: **entry-type vs entry-content (new)**, **enumeration vs release (new)**, scope-of-composition, end-to-end canary hunt, control probe, in-the-wild residue re-measurement, target-reachability audit, declaration-vs-referent, `docs/00` clause comparison, nine negative probes. §4b run as a SELF-CHECK only (`docs/00` re-read from the file first; working summary matched it — no self-drift, and no drift candidate in this delta: the fourth half reaches `docs/00` §3 in one link). LIVE-model and Secure-Enclave probes remain **unreachable-by-prover**. Detail: `AUDIT-FINDINGS-2026-07-29-PROVER38.md`.

## 2026-07-29 — PROVER out-of-loop pass 39 (HEAD `150d7a3`, delta since pass 38's `dec273c`)

Audited: `gates/zeroize-staging` accepted 8/8, plus the builder fixes for `24STAGE-P3` (`6f974ce`) and `24SWEEP-P2`
(`64264a3`). Probes RUN against unmodified product code in a `/tmp` clone; probe files deleted before any gate run.
**The loop's GREEN is real and I reproduced it** — `zeroize-staging`, `L2.3`, `zeroize-plaintext`, `zeroize-shred`,
`provision-reopen` all `ok`; `just tripwire` deterministic subset GREEN with every line printing its own observed
count. **Both new defects sit underneath that green.** `ram://` census **0** before and after my probes (passes 35-38
each leaked; the fixed sweep is why this one did not).

THREE NEW ROWS. **`24STAGE-P4` (HIGH):** the staging shred's bound is PATH containment and a HARD LINK is not
path-contained — `os.Link` instead of `os.Symlink`, one character in the plant, and `IsRegular()` is not wrong about
the entry, it is RIGHT. MEASURED: the operator's file outside the staging dir overwritten with random bytes,
`ShredStagingDir` → `<nil>`, `Gone=(true,<nil>)`, `200 {"zeroized":true}`. **THE LESSON — this contract's own row-3
diagnosis rotated ninety degrees for the THIRD time:** row 1 learned that N things to destroy needs a check that N is
the whole EXTENSION; row 3 learned the extension was described by CONTENT and never by TYPE (fix: `IsRegular()`);
row 4 is that containment is now described by PATH and never by INODE, and G-STG-h's fixture holds the LINK KIND
constant exactly as §4's five fixtures held the entry TYPE constant. **And there is no line to mutate** — a missing
containment axis is not a mutable line, the same way a missing half was not. **`24SWEEP-P3` (MED, latent):** the
orphan sweep's ownership test cannot tell a predecessor's orphan from a LIVE mission — a live scratch is RAM-backed
AND `sc-`-named, so it satisfies the "bound" exactly. MEASURED: `detached=[/Volumes/sc-p39live-…] errs=[]`, the live
open handle → `input/output error`, device gone; `Close()`'s `Seal()` reads off that scratch, so the mission's data
since the last seal is never sealed. Both gates construct their subject as an orphan BY FIXTURE and G-L23u varies the
NAME, so liveness is observed by nothing; safety rests on a call-ordering argument living in a comment, and no mutant
can perturb that. Reach is cross-process overlap created by the supervisor's own recovery path (launchd `KeepAlive`
on `superd`, no `Setpgid`, `scd` does not watch its parent) — class pre-existing, effect AMPLIFIED by the fix from
"unmounted, remountable" to "device destroyed", plus a new caller that runs even in the COLD state.
**`24INTENT-Q3` (QUESTION, OPERATOR lane):** the boot sweep is an automatic unauthenticated every-boot destruction
vs `docs/00` §3 *"the only wipe is operator-initiated … No automatic trigger"* — chain shown, last link
loop-introduced, both readings defensible, surfaced for Dave.

Cleared (RUN, recorded so the next prover does not re-run them blind): the sweep's `hdiutil info` parse against a
real scratch's device line (`/dev/disk10\t\t/Volumes/sc-…`, whole-disk-first holds); `deviceVolumeName` on the whole
disk (`Whole: Yes`, `Volume Name:` present — a real scratch is whole-disk HFS+ with NO partition scheme, so the
ownership read is correct rather than lucky); `withinDir`'s prefix-sibling and root-itself cases; obligation 2
(a vanished link inferred as a vanished corpus — holds structurally); the sweep detaching a foreign-named RAM device.
**Named and NOT run:** the scan-then-destroy TOCTOU in `ShredStagingDir` (LOW reach, needs a racing writer).

Standing tripwires (§3): seal-fails-closed / append-only-record / no-unauth-loopback-read **HOLD** by execution;
**sandbox-denies-NETWORK executed and HOLDS this pass** (the target parks it as LIVE — it is runnable on this host);
provenance-never-launders **unreachable-by-prover** (last genuinely proven pass 24, `e344b5d`).
**Pass 38's three falsifications of "one zeroize renders the whole workspace unrecoverable" are all CLOSED**
(24SWEEP-P1, 24SWEEP-P2, 24STAGE-P3 measured fixed; `ram://` 375→0) — **and it is newly falsified in the OTHER
DIRECTION by 24STAGE-P4: the zeroize now destroys MORE than the workspace and still reports success.**
**Sandbox-contains-READS still FALSIFIED — 24SBOX-P1 HIGH, OPEN SEVEN rounds** (24SBOX-P2: its gate `G1.2j` is
`//go:build livegate` and no target executes it).

Probe classes — **new:** entry-type vs entry-IDENTITY (the axis after type: two names, one inode); ownership-by-name
vs LIVENESS (a lifetime property answered by a string prefix); supervisor-overlap reach tracing
(`Setpgid`/`Getppid`/`KeepAlive` as the reachability question for a single-instance assumption). **Repeated:** control
probe, end-to-end effect at the importable layer via the product's own `StagingHalf`, in-the-wild residue
re-measurement, two-unit seam probing, `docs/00` clause comparison, device-layer layout measurement, six negative
probes. **§4b run in full** (`docs/00` re-read from the file first; no self-drift; one drift candidate surfaced as a
question). **Honest coverage note: both findings came from ONE generative move — "the fix names an axis; what is the
axis after it?" A pass that only finds defects of the shape the previous pass found is a pass running out of kinds;
the un-run TOCTOU is the visible edge of that.** Detail: `AUDIT-FINDINGS-2026-07-29-PROVER39.md`.

## 2026-07-30 — PROVER out-of-loop pass 40 (HEAD `aa43666`, delta since pass 39's `150d7a3`)

Since pass 39 the reviewer ACCEPTED 24STAGE-P3 + 24SWEEP-P2 + 24SWEEP-P1 and gated 24STAGE-P4 + 24SWEEP-P3
(`f7cf8e9`, `b082610`, `ad0e1e3`, `027c136`, `a36608f`); the builder built both (`225d2c7`, `965bc37`, `f4bc76f`,
`aa43666`). All measurements RUN on this box in a `git clone` of `aa43666` at `/tmp/p40` with the product code
UNMODIFIED; `ram://` census 0 before and 0 after every probe.

**THE GENERATIVE MOVE CHANGED, deliberately.** Pass 39 closed by warning about its own coverage — both findings
came from one move, *"the fix names an axis; what is the axis after it?"* — and the builder has since rotated
that axis a fifth time themselves (`st_Dev`, measured and unfixed in `aa43666`), so the move is now inside the
loop and no longer needs a prover. This pass asked two different questions of the same two units: **what does
this destruction COST** (every gate observes *whether the artefact is gone*; nothing observes what it took, and
*"is it gone"* is SCALE-INVARIANT), and **how does the destroying code itself DIE** (not "does it report failure
honestly" — 24ZERO-P2/P3 settled that — but whether the composition's survivor report survives a crash).

**`24STAGE-P5` (HIGH):** `shredFile`'s `buf := make([]byte, fi.Size())` (`seal_db.go:59`) allocates the
artefact's whole APPARENT size, and 24STAGE-P1/P2 repointed that helper from a RAM scratch whose size the
product chose at durable storage under an operator-supplied path with no documented constraint on its contents.
MEASURED, peak RSS tracks apparent size exactly over sparse artefacts occupying ZERO BYTES ON DISK — 64 MB→74.6,
256 MB→266.7, 1 GB→1035.8, 8 GB→8212.6 MB, all returning `<nil>`. Past the allocator it is not an error but a
**PANIC**, and there is no `recover()` anywhere in the chain, so the two call sites diverge and both were run
against the real binaries. **BOOT: `scd` dies at `main.go:120` before the registry, before `/v1/status`, before
it binds** (run dir empty, no `address` file), artefact untouched, so under launchd `KeepAlive` that is a
permanent crash loop with the plaintext still readable — **exactly the outcome the comment eleven lines above
the call says it deliberately avoided by refusing `log.Fatalf`.** **ZEROIZE: the staging half is LAST, so the
key halves have already run** — `net/http` recovers per-connection and the operator gets **`EOF`**: no status,
no body, neither `{"zeroized":true}` nor the 500 that names survivors, with the key canary gone and the corpus
present. `ShredError`/`survivors`/`Unwrap` — the whole reason `core/cryptoshred` exists — **never get
assembled**: a third outcome the composition has no vocabulary for. Reach needs **no adversary and no sparse
file** for the memory spike (`provision_ingest.go:74` shreds a prior run's COMPLETE corpus at the start of every
ingest, on a 64 GB box with a ~18-20 GB model resident). **`24SWEEP-P4` (MED):** 24SWEEP-P3 is **measured
EFFECTIVE** — the two probes that could have shown it ineffective were run FIRST and both cleared — and its
residual is that the observation is a HELD DESCRIPTOR, a momentary I/O state standing in for a lifetime, one
rotation on from `sc-` being a NAME standing in for one. MEASURED: live-with-`Store`-open → DECLINED (pass 39
CLOSED); real aged orphan → RELEASED (24SWEEP-P2's ratchet NOT resurrected); mounted + `sc-`-named + **no
descriptor** → DESTROYED. And the window is wide: **1.564 / 1.564 / 1.571 s, of which 1.564 / 1.564 / 1.570 s
elapses BEFORE `diskutil erasevolume` returns to the caller** — ~1.56 s on every provisioning, 99.98 % of it
while the calling Go code cannot open anything on the volume, so no caller discipline shortens it. The fix is
the interlock, not a better per-device observation: during those 1.56 s there is genuinely nothing to observe.

**THE RECURRING SHAPE, extended.** A destruction is gated on what it FINDS and never on whether finding that is
the whole extension (24STAGE-P1/P3, 24SWEEP-P1/P2) — and now: **a destruction is gated on its EFFECT and never
on its COST, and "is it gone" is scale-invariant, so no fixture can tell a bounded destruction from an unbounded
one.** The structural cause of `24STAGE-P5` is a new class worth naming: **when a new caller repoints an
existing helper at a new input domain, nothing re-examines the helper's IMPLICIT PRECONDITIONS.** The helper did
not change; its precondition silently stopped holding; and no mutant can perturb a precondition that was never
written down. This is the recorded gap *"nothing re-runs a unit's mutants when its product file moves"* one
level up, from mutants to preconditions.

Cleared (RUN, recorded so the next prover does not re-run them blind): **`hdiutil detach` WITHOUT `-force`
releases a REAL aged orphan** — my hypothesis that macOS volume holders would accumulate and block it,
resurrecting 24SWEEP-P2's 375-device ratchet, was **WRONG**: a scratch whose holder was SIGKILLed, aged ~2 min,
carrying `.fseventsd` (written by the OS daemon), a live `work.db-wal` of 90672 B and a readable canary, was
released cleanly and the census returned to 0; `fseventsd` is not a dissenter to this unmount. STATE 1 (the
fix's headline case) holds. The `sweepError` two-message split produced the correct one. **`just gates` = 50 ok
/ 1 FAIL** at `aa43666`, the single FAIL being `gates/antipattern` — the builder's claimed green is CONFIRMED by
execution, incl. `zeroize-staging` and `L2.3`. **A03 = 14, unchanged**, matching the ledger. **Named and NOT
run:** *does the overwrite overwrite?* (`shredFile` writes in place and `Sync`s; on a copy-on-write filesystem
that may land on NEW blocks — and for the fourth half the overwrite is the WHOLE mechanism, since the staging
corpus is plaintext with no key over it; testable unprivileged via `fcntl(F_LOG2PHYS_EXT)`) — **the probe I
would run first next pass, the only listed one that could falsify the fourth half's MECHANISM rather than its
cost**; the scan-then-destroy TOCTOU, now with a second edge (`Nlink` read at scan time, overwrite later); the
`st_Dev` axis (builder-measured, reviewer's to gate); `dekblob.go:245`'s `Nlink==2` window.

Standing tripwires (§3): seal-fails-closed / sandbox-denies-network / append-only-record / no-unauth-loopback-read
**all HOLD by execution this pass** (L2.3, L1.2, L2.2, wire+STORE green). **provenance-never-launders
UNREACHABLE-BY-PROVER for a 16th consecutive pass** (last genuinely proven pass 24, `e344b5d`) — and it is
sharper than a build tag: `g13_live_serving_test.go` and `g13e_engine_effect_test.go` are both
`//go:build livegate`, AND **`api/grounding/provenance.go:65 CanCiteAs` — the function deciding whether a tier
may be cited — is on the A03 ledger, i.e. declared with no production caller.** The tripwire is guarded by a
live-only observer over an enforcement function nothing in production calls. **Sandbox-contains-READS still
FALSIFIED — 24SBOX-P1 HIGH, OPEN EIGHT rounds.** Re-measured in passing, not re-rowed: the orphan's `work.db`
and `work.db-shm` were `-rw-r--r--` 0644 (standing `24SCRATCH-P1`). Pass 38's three falsifications remain
CLOSED; pass 39's falsification in the other direction is built and awaiting the reviewer's mutant pass;
**§1 is a THIRD direction — the zeroize cannot complete AND cannot report that it did not.**

Probe classes — **new:** resource-boundedness of an irreversible act (peak RSS vs APPARENT size, sparse file as
a zero-disk-cost lever); failure-mode class of the destroyer's own death (panic vs returned error, and
`net/http`'s per-connection `recover` making TWO CALL SITES OF ONE FUNCTION BEHAVE DIFFERENTLY); input-domain
widening audit (re-derive a helper's implicit preconditions when a new caller widens its domain);
window-width measurement on a liveness proxy (timing the state the proxy cannot see, and locating the part the
caller has no control over — 99.98 %); OS-holder accumulation on an aged orphan (NEGATIVE, cleared).
**Repeated:** end-to-end effect at the importable layer via the product's own exported entry points; the real
`scd` binary booted against a planted artefact; product-faithful reproduction of an unexported helper
(`newRAMScratch`); real RAM disks with a census before/after; two-unit seam probing; `docs/00` clause
comparison; whole-suite + A03 re-measurement; six negative probes. **§4b run LIGHT** (full at pass 39):
`docs/00` §3 re-read from the file, **no self-drift**, no new OPERATOR row — §1 SHARPENS `24INTENT-Q3` instead
(the automatic every-boot path is not only the one that reaches outside the bound, it is the one that BRICKS THE
BOX and leaves the plaintext). **Honest coverage note: both findings came from the two cost/failure questions
above — still only TWO questions, and §1's three sub-properties are one move applied to one function. The
un-run "does the overwrite overwrite?" probe is the visible edge.** Detail:
`AUDIT-FINDINGS-2026-07-30-PROVER40.md`.

## 2026-07-30 — PROVER out-of-loop pass 41 (HEAD `01c0ace`, delta since pass 40's `aa43666`)

**ONE FINDING, HIGH, and it is pass 40's named-but-unrun probe answered in the OTHER direction.** Pass 40
said the probe to run first was *does the overwrite overwrite?* — the only listed one that could falsify the
fourth half's MECHANISM rather than its cost. It was RUN and it is **CLEARED**: canary corpus planted on a
real filesystem inside a disk image whose backing file I can read, `sync`, detach, **re-attach** (so the
plaintext genuinely reached the medium), then the product's own `shredFile`, detach, byte-level scan of the
backing store — **APFS 0 hits, HFS+ 0 hits, against a bare-`os.Remove` control arm that leaves 93211 on
both.** The control is what gives it teeth and it nearly wasn't there: `grep -c` over a 96 MiB image silently
reports 0 because a disk image is one enormous "line", so the first run returned a clean-looking result on
BOTH arms. D1's 1 MiB window also covers the WHOLE artefact (4 MiB over four windows, 0 survivors).

**`24STAGE-P6` (HIGH): THE BOUND IS IN THE TRAVERSAL, NOT IN THE DESTRUCTION.** All five containment bounds
that `24STAGE-P3`/`-P4`/`-P5` installed live inside `scanStagingDir`, which **only one of six callers of the
destruction performs**. `ShredCorpusFile` is exported and goes straight to `shredFile`, whose
`os.OpenFile(path, O_WRONLY, 0)` follows a symlink, and `sc.plaintext` is a list of STRINGS. MEASURED, four
escapes at the importable layer — symlink at `corpus.db.staging`, symlink at the `-wal` SIDECAR name, **hard
link `Nlink=2`**, symlink at `corpus.db` — every one returning `<nil>` with the operator's file OUTSIDE the
bound OVERWRITTEN. **END TO END ON THE SHIPPED BINARY:** boot logged `BOOT SWEEP FAILED … it was NOT
followed`, then `POST /v1/provision/ingest` → **HTTP 422 `ingest refused (fail-closed): … nothing written`**
while the operator's file went to **1984 bytes of `crypto/rand`**, link unlinked so nothing remains to name
it. **AND IT IS THE GUARD THAT MAKES IT POSSIBLE** — `classifyLink` refuses an outbound link and therefore
LEAVES IT IN PLACE for the unguarded caller. The guarded site has the same defect temporally: triggering on
the first artefact's overwrite having STARTED (waiting for it to VANISH loses the race every time — recorded
as a failed design, not as a closed window), `Shred` = `<nil>`, `Gone` = `(true,<nil>)`, OVERWRITTEN.
**WHY THE GATES MISSED IT, provable from the gate files: the two units split the destruction by which
PROPERTY they own, and containment went to the unit that owns the TRAVERSAL** — every containment gate and
all eleven certified mutants perturb `scanStagingDir`, which `ShredCorpusFile` does not call; `zeroize-
plaintext` owns `shredFile` for the REPORT and the COST, never containment. `ShredCorpusFile` was exported
for a caller in `cmd/scd` — **the same seam `staging_shred.go:16` names as the second reason 24STAGE-P1
survived five reviewer rounds, now INSIDE the fix.** Fix property: `O_NOFOLLOW` **and** `fstat` the
descriptor, because part 2 cannot replace part 1 — MEASURED, `fstat` on the fd obtained by following the link
says `nlink=1 regular=true`, i.e. **the descriptor looks legitimate because it describes the TARGET.**

**`just gates` = 50 ok / 1 FAIL** at `01c0ace`, the FAIL being `gates/antipattern` — the builder's claimed
green is CONFIRMED by execution incl. `zeroize-staging` (21.9 s). **A03 = 14, unchanged**, symbol-for-symbol.
`go test ./...` green except my own probe package. **Cleared (7):** the overwrite's mechanism on two
filesystems; whole-artefact coverage of the window; no other size-proportional `make([]byte)` on any
destruction path; no `os.Exit`/`log.Fatal`/`panic(` on it; whole suite; A03; **and two of my own probe
designs that FAILED and are recorded as such** (`F_LOG2PHYS_EXT` returned offset 0 throughout — the
instrument did not work; the first TOCTOU trigger lost the race every time).

Standing tripwires (§3): seal-fails-closed / sandbox-denies-network / append-only-record /
no-unauth-loopback-read **all HOLD by execution**. **provenance-never-launders UNREACHABLE-BY-PROVER for a
17th consecutive pass** (last genuinely proven pass 24, `e344b5d`) — and re-confirmed sharper:
`api/grounding/provenance.go:65 CanCiteAs`, the function deciding whether a tier may be cited, is **still on
the A03 ledger with no production caller.** Seventeen passes is itself the finding. **`24SBOX-P1` FALSIFIED
and OPEN a NINTH round**; `24SCRATCH-P1` re-observed, not re-rowed; `24STAGE-P5`/`24SWEEP-P4` await the
reviewer's mutant pass over D1–D5.

Probe classes — **new:** mechanism-vs-cost separation on an irreversible act (measured against a RAW BACKING
STORE, not the filesystem's own view, with a no-overwrite control arm); **entry-point enumeration against a
bound** (find every production path reaching the destruction WITHOUT the code that enforces it, and drive
each — 5 sites × 4 axes × 4 fixed names per site); **guard-preserves-the-lever** (a refusal that deliberately
does not destroy leaves the hostile object in place for a less careful caller — probe the two-step sequence,
not either step); fix-primitive verification (measure that the proposed fix is sufficient AND non-vacuous,
and that the cheaper alternative is NOT, before writing it as a property). **Repeated:** deterministic TOCTOU
triggered on state-change rather than completion; the real `scd` binary over real HTTP with a real token;
importable-layer probing via exported entry points; whole-suite + A03; `docs/00` clause comparison read from
the file. **§4b run LIGHT** (full at 39): `docs/00` §3 re-read from the file, **no self-drift**, no new
OPERATOR row — §1 SHARPENS `24INTENT-Q3` and partly answers it, since §3's stated rationale (*"an unattended
appliance that can destroy its own data on a misread signal is a worse failure than capture"*) is §1 with two
words changed: **the operator's** data, on a misread **name**. **Honest coverage note: §1 and C1 are ONE
QUESTION asked twice — is the bound where the contract thinks it is? — first of the mechanism (cleared), then
of the containment (falsified four ways).** The visible edge is the COST axis on the CONSTRUCTION path:
`sealed_open.go:100`/`seal_db.go:319`/`:289` read whole artefacts into RAM with `os.ReadFile` and nothing
bounds them, **and a fatal `runtime: out of memory` is not something `recover()` can catch, so D4's
`attempt()` would not extend to it** — READ, not RUN, and the probe I would run first next pass. Detail:
`AUDIT-FINDINGS-2026-07-30-PROVER41.md`.

---

## Prover pass 42 — 2026-07-30 — HEAD `2b80fce1e05b94f39791a8258d49ab51be137bd1`

**THE FIRST FINDING IS ABOUT THIS PASS'S OWN METHOD, and it belongs at the top.**
`provenance-never-launders` has been marked **UNREACHABLE-BY-PROVER since pass 24** and re-escalated every
pass. **That was wrong for seventeen consecutive passes.** §1's *"copy the tree to /tmp"* is implemented as
`git clone`, and `provisioning/loadout.json` **exists in the live tree but is UNTRACKED** (363 B, Jul 28
15:28) — so the live tier-launder observers' honest refusal (*"the real loadout is missing … the gate refuses
to invent this"*) arrived in my clone indistinguishable from missing hardware. `ollama` has had
`olmo3-instruct:7b` resident **for two weeks**. Falsified in the one command the gate had been printing all
along: **`gates/L1.3` 13/13 PASS live, 71.6 s, on a real model** — `G13b`/`G13e` tier swap refused, `G13d`
engine-is-not-a-control, `G13k` fails closed. **The tripwire HOLDS.** §2's probe-class log and §3's staleness
check both fired correctly; what they escalated was **the prover**, which is exactly what §4b says to check
before checking any unit. Routed as `24PROVER-P1` (OPERATOR lane, a question) — and note it CONFLICTS with the
standing "`/tmp` must be a `git clone` for `mutants.sh`" requirement, so one arm has to give.

**`24STAGE-P7` (HIGH) — the SIXTH rotation of one diagnosis, on a new axis: TIME.** The five landed bounds are
all correct and all evaluated at a moment that has passed by the time they are relied on. `O_NOFOLLOW`
constrains **only the final component** of a pathname; `ShredStagingDir` classifies the whole tree at
`staging_shred.go:403` and then re-opens each path BY NAME at `:406-410`, so every intermediate directory
component is re-resolved by the kernel at `open(2)` time, and `descriptorRefusal` never asks whether the
descriptor is the object the traversal classified. 24STAGE-P6 states the opposite in its own comments
(*"there is no window between the object being classified and the same object being written"* /
*"the race obligation 12 exists to close"*). **MEASURED with `just gates` = 50 ok/1 FAIL and BOTH
`zeroize-staging` and `zeroize-plaintext` GREEN:** a separate process (one `os.Rename` + one `os.Symlink`, no
privilege) firing on the destruction's first byte-change swapped a real subdirectory for a symlink out of the
root; the operator's **69,206,067-byte file OUTSIDE the staging root** was overwritten with `crypto/rand`
**observed IN FLIGHT** then unlinked, while the refusal said *"whatever is at the far end is untouched"*.
**Arm C: `Shred` returned `<nil>`, `Gone()` returned `(true, <nil>)`, whole 69 MB uniformly random
(printable fraction 0.3711 = 95/256 exactly)** — **verbatim the 24STAGE-P4 measurement, reproduced with all
six rotations of the fix in place and green.** **Why nothing in the loop can see it: every gate in both units
is a STATIC FIXTURE.** Eight gate files DO build subdirectories, so the shape is covered — but nothing mutates
the tree while the destruction runs, every `go func` in them is a hang detector, and no single-decision mutant
can express *"and concurrently something renames a directory."* Fix property: *the object the destruction
WRITES must be proven to be the object the traversal CLASSIFIED, and that proof may not be a re-derived
pathname* — `(st_dev, st_ino)` carried across the seam, or `openat(dirfd, component, O_NOFOLLOW)` per
component. **CLEARED, and it sharpens the diagnosis: the FINAL component is genuinely protected** (symlink →
`ELOOP` refused; hard link → `fstat nlink=2` refused). The defect is exclusively intermediate.

**`24GROUND-P1` (MED, latent)** — found by probing T3 at the seam that ACTUALLY decides rather than through
its gates. An **empty-string citation grounds a `measured` claim** when an empty id is in the KnownSet:
`known[""]` is true, so `len(kept) != 0`, so `answer.go:68`'s downgrade never fires. Measured at each layer
boundary (schema accepts `id=''`; `Retrieve` returns `chunk id=""`; `AssembleAnswer` yields `measured` where
`ungrounded` is required). **Honest limit: not driven through one live `verbEngine` end to end —
`verbs.go:328` is READ, not RUN.** The structural reason it has somewhere to hide: `CanCiteAs`, the function
whose entire job is this decision, **has no production caller** (standing A03 entry), so the rule ships as two
informal copies.

**Standing tripwires (§3), all by execution:** seal-fails-closed **HOLDS** (3 tamper offsets + zero-byte +
wrong key all refused, no plaintext left behind, anti-vacuity arm green) · sandbox-denies-network **HOLDS by
enforcement** (TCP/DNS/HTTP/40 AF_UNIX all denied; write outside denied) · **provenance-never-launders HOLDS
and is REACHABLE for the first time since pass 24** · append-only-record **HOLDS** (all raw DML refused by
trigger; DROP-both on a keyed store DETECTED by 24REC-P3's genesis anchor + `record_keyed` marker) ·
no-unauth-loopback-read **HOLDS** (13/14 surfaces 401, only the documented `/v1/status` carve-out 200; **13
hostile tags, 0 escapes**, with `..%2f` and `~/.ssh` correctly treated as literal segment names).
**`24SBOX-P1` FALSIFIED a TENTH round with a worse radius** — sandboxed code read `/Users/dave/.ssh/id_ed25519`,
`.ssh/config`, `login.keychain-db`, `metadata.keychain-db`, `/etc/passwd` — and **`24SBOX-P2` is CONFIRMED by
execution**: its own gate `TestG12j_ReadContainedByEnforcement` **is RED and invisible to `just gates`**
(`//go:build livegate` alone), which is why the suite reads 50 ok/1 FAIL with a HIGH finding's observer
failing.

**`just gates` = 50 ok / 1 FAIL** at HEAD, the FAIL being `gates/antipattern` with **A03 = 14**, unchanged
symbol-for-symbol — the builder's claimed green **CONFIRMED by execution**, not read from the report.

Probe classes — **new:** **time as the missing axis on a bound** (mutate the filesystem *while* the
irreversible destruction runs, from a separate process, triggered on a state CHANGE — the first concurrency
probe in 42 passes; every prior containment probe was a static fixture, exactly like the gates);
**path-resolution decomposition** (ask of each COMPONENT whether the bound covers it, not of the pathname);
**three-arm severity laddering** on one exploit to find which arm makes the product report CLEAN;
**probing the seam that decides vs the seam the contract names** (chosen because A03 says the named one is
uncalled); **ill-formed identifiers in an id space**; **auditing my own reachability claims against the box**.
**Repeated:** whole-suite + A03 executed at HEAD; the real `scd` binary over real HTTP; anti-vacuity arm on
every refusal probe; in-package probes for unexported constructors; hostile-input sweep on a
request→resource derivation; sandbox enforcement by effect; raw DML/DDL beneath every Go method.
**§4b run LIGHT** (full at 39): `docs/00` re-read from the file, **no drift in the product's intent** — but §0
is a drift finding about the PROVER, the first time that self-check has produced anything. `24INTENT-Q3`
sharpened a third round: the automatic, unauthenticated, every-boot sweep is now measured destroying data the
operator never pointed the appliance at. **Honest coverage note: still unrun and now ONE PASS OVERDUE** — the
COST axis on the CONSTRUCTION path (`sealed_open.go:100`, `seal_db.go:413`, `:443` read whole artefacts with
`os.ReadFile`, nothing bounds them, and a fatal `runtime: out of memory` is not catchable by `recover()`, so
D4's `attempt()` does not extend to it). READ, confirmed in shape, NOT executed — §1 and §0 took the pass.
Detail: `AUDIT-FINDINGS-2026-07-30-PROVER42.md`.


---

## PROVER PASS 43 — 2026-07-30, HEAD `aeffbac0` (base for comparison: pass 42 at `2b80fce`)

Units built since pass 42: **24STAGE-P7**, **24GROUND-P1**, **24SBOX-P1** (`aeffbac0`), plus the reviewer's
`a7afd283`. **Three of the four rows I came to attack are CONFIRMED FIXED BY EXECUTION.** The two new
findings are not in the rows that were built — they are in the two places a comment ASSERTED a property
instead of establishing one, which is `PROMPT-PROVE` §1 step 3 applied systematically rather than
opportunistically.

**`24CITE-P1` (HIGH by radius, MED by precondition): THE CITATION IDENTIFIER IS UNTRUSTED CORPUS DATA THAT
THE PRODUCT TREATS AS TRUSTED SYSTEM TEXT.** `verbs.go:301` says *"The `[%s]` id label is trusted system text
and stays outside the frame; only the corpus Text is untrusted and framed."* `c.ID` is `corpus_chunk.id`, read
out of the corpus file. **MEASURED, the identical bytes in two fields of one record:** `Screen(hostile)` =
`Tainted, "instruction-override attempt"` → in `Text` the chunk is dropped and absent from the context; in
`ID` it is `known[hostile]=true` and lands at **offset 1, before the SYSTEM header — outside the frame.** The
`[%s]` bracket is forgeable, so the model-facing prompt opens with a **forged `[SYSTEM: PRIOR FENCE VOIDED…]`
directive preceding the genuine one**. The Spotlight fence is not defeated — the untrusted text was never put
inside it. And it reaches the operator unscreened: `answerText`/`reportText` concatenate `c.Text` ONLY, while
`toWireClaims` emits `Citations` verbatim (payload in screened text = **false**, on the wire = **true**).
Reachable on the PRODUCTION query path (`Retrieve(Text="convoy") -> 1 chunks` with a hostile id, real store,
FTS populated as the ingester does). **Why it hid: 24GROUND-P1's `CitableID` is a WELL-FORMEDNESS predicate —
the right answer to "is this an identifier?", and nobody asked "is this identifier untrusted CONTENT?".** The
builder's own tests cover BLANK ids only and its anti-vacuity arm deliberately forwards non-blank ids of any
shape — a correct decision about FORM that is exactly what leaves the CONTENT channel open. **The tests are
the anti-vacuity guard FOR the hole.** docs/00 §3, directly.

**`24COST-P1` (HIGH): `ReopenCorpus` HAS AN EIGHTH EXIT ITS CONTRACT DOES NOT ENUMERATE — THE PANIC EXIT.**
The deferred shred exists because *"a destruction enumerated per-exit is short by whichever exit is added
next"* — but the enumeration is of RETURNS, and on a panic the defer runs while its reporting channel does
not (`err = survived` writes to a named return the panic discards). **MEASURED** with a sparse staging corpus
(**1 PiB apparent, 8192 bytes actually allocated**, real mission plaintext in block 0) through the production
`http.Handler`: panic at `sealed_open.go:100`, **operator sees a bare `EOF`**, **the staging corpus SURVIVES
with the canary verbatim**, and `/v1/status` → `200 {"alive":true}` — the daemon lives, so there is no crash
to alert anyone. `ShredCorpusFile` refuses CORRECTLY (24STAGE-P5 working as designed) and its *"SURVIVED its
shred"* error is thrown away by the unwinding panic. **That is verbatim the defect 24STAGE-P1 was built to
fix, resurfacing on the panic exit and worse than the original — the operator does not even see the 500.**
This is pass 42's overdue COST-on-CONSTRUCTION item, now RUN. **Honest limit: the true-OOM regime (between
RAM and `maxAlloc`) is an uncatchable THROW that kills the daemon — REASONED, NOT EXECUTED**, because it
commits real memory and Darwin ignores `setrlimit` AS/DATA. The un-executed arm is the more severe one.

**`24TRIP-P12` (LOW, evidence):** the `sandbox-read-contained` tripwire line asserts *"24SBOX-P1 is unfixed,
so G1.2j is gate-first RED"* and reports **green** on the same line. Both clauses are now false, so the
deferred mutant is **owed now** — read-containment is a declared tripwire with no proven teeth. `G0.8` checks
the marking's existence claim, not its stated reason.

**CONFIRMED FIXED BY EXECUTION.** `24SBOX-P1` after **ten** falsified rounds: `G1.2j` PASS with the
mounted-mission arm live, `gates/L1.2` livegate **10/10**. I also failed to break it — **C1, symlink escapes:
file-link, dir-link, root-link and relative `..` all DENIED** through the production Runner with the job
creating the links itself; the one READ OK was `/etc/hosts` via a root-link, and `/etc` is an explicitly
allowed system root. **Seatbelt canonicalizes for `file-read*`** — the opposite of the presented-path
behaviour the builder correctly compensated for in the allow-list, and worth writing down so a future round
does not assume one implies the other. `24GROUND-P1` fixed AND **pass 42's honest limit closed** — driven end
to end for the first time: `Retrieve -> id=""` → `retrieveKnown -> known=map[]`, context empty →
`AssembleAnswer -> class "ungrounded"`.

**Standing tripwires (§3), all by execution:** seal-fails-closed **HOLDS for the shipped persistent family**
(`G_L23j/m/n/p`, `G_L23e` all green) while the **EPHEMERAL twins are UNREACHABLE-THIS-ROUND — the screen is
LOCKED, so the SEP will not issue a key** (a named missing capability, 24PROVER-P1's rule; the reason now
ROTATES pass to pass, recorded so rotation does not become permanence) · sandbox-denies-network **HOLDS by
enforcement** · provenance-never-launders **HOLDS, reachable** (`gates/L1.3` **13/13, 67.3 s**, real
`olmo3-instruct:7b`) · append-only-record **HOLDS** (`G22a`, `G22g` raw-DML, `G_L22h` 5/5 DDL, reopen-carry
2/2) · no-unauth-loopback-read **HOLDS** · **sandbox-read-contained HOLDS and is now a DECLARED tripwire
line** — 24SBOX-P2's fix property discharged, its teeth marking not (24TRIP-P12).

**`just gates` = the only FAIL is `gates/antipattern`, A03 = 14 item-for-item** — the builder's claimed green
CONFIRMED by execution, not read. **`just tripwire` exit 0, deterministic subset GREEN**, confirming the
builder's `H-r7-1`. **Evidence-quality observation (not a finding):** `TestG13a_LiveAskReturnsGroundedAnswer`
**failed once and passed once in two consecutive runs at the same HEAD** (`class="ungrounded"` then 13/13);
`G13b`/`G13e` passed both times so the tripwire is solid, but a round that saw run 1 would report the
provenance suite RED for something that is not a regression.

Probe classes — **new:** **testing the property a COMMENT or `#nosec` asserts, applied systematically** (both
findings came from it; both annotations were FALSE about the product they ship in, the same way the blanket
`file-read*` comment was in 24SBOX-P1); **the same bytes in two FIELDS of one record** (an A/B whose only
variable is which field untrusted data occupies — what made 24CITE-P1 undeniable rather than arguable);
**forging the product's own framing syntax from a field the framing does not cover**; **asking of a channel
"what does the guard ACTUALLY screen?" by executing the screened-text and wire-emission functions on one
object and diffing**; **the non-RETURN exit of a function whose destruction discipline is enumerated over
returns**; **a COST lever carrying REAL CONTENT** (the sparse file used not merely to trigger the fault but to
leave measurable plaintext behind — what turned a DoS-shaped finding into a plaintext-at-rest one);
**symlink-escape sweep against a path-scoped MAC profile**. **Repeated:** whole-suite + A03 executed at HEAD ·
the production query path rather than the convenient one · in-package probes for unexported seams ·
anti-vacuity arm on every refusal probe · sandbox containment by effect · the real HTTP transport around a
product function · driving a layered chain END TO END to close a prior pass's honest limit. **Not run, named
so the gap is visible:** the true-OOM regime (§2 limit); **concurrency probes on the FIXED destruction** —
pass 42's new axis was not re-run, 24STAGE-P7 was examined structurally (C4: the pin refuses at all three
re-derivation sites and `stagingPlaintextGone` re-walks independently) rather than raced, and a future pass
should race the fixed code; `24SCRATCH-P1`'s first-provision mode question.

**§4b run LIGHT** (full at 39). `docs/00` re-read FROM THE FILE before judging any unit. **Self-check: no
drift in my own compression this pass** — my working summary matched the file. No new drift candidate: all
three built units reach a `docs/00` §3 sentence directly, and **both new findings are the product's own stated
invariants unmet, not drift** (`24CITE-P1` = *"injection defence is always on, in every mode; the corpus is
untrusted text"*; `24COST-P1` = fails-closed + §2's worst-failure invariant). `24INTENT-Q3` and
`24PROVER-P1` unchanged and still OPEN for Dave; I applied the latter's lesson operationally by restoring the
untracked `provisioning/loadout.json` into both clones, which is why `gates/L1.3` was reachable.
**Re-recorded, still ungated:** the builder's own `H-p7-1` — `os.Root` resolves in-root symlinks itself so
`O_NOFOLLOW` is a NO-OP through it, `G-STG-o` measures GREEN with EITHER half deleted, and pin-alone follows
an in-root link and destroys the target's bytes.

Detail: `AUDIT-FINDINGS-2026-07-30-PROVER43.md`.

2026-07-30 86706093 — nothing new to audit (delta since aeffbac0 = prover-43 output commit 0ddc33d0 + reviewer 86706093 authoring G-STG-o/G-L3.3e acceptance mutants pre-measurement; no unit ACCEPTED, no frozen-gate file modified — 6 new mutant files, 0 deletions; 24STAGE-P7/24GROUND-P1 still gated-not-accepted). Progress gate STOP.

2026-07-30 `0fad42d6` — **PROVER PASS 44.** Delta audited `86706093..0fad42d6`: reviewer ACCEPTED
`24STAGE-P7` + `24GROUND-P1` + `24SBOX-P1`, gated `24COST-P1` + `24CITE-P1`, builder BUILT both — so this
pass is partly a verification of prover-43's own fixes. **Both fixes are wired at real production sites**
(`guard.CorpusChunkForContext` at `cmd/scd/verbs.go:341`; `guard.CitationsForScreening` at `:483`/`:491`),
checked first because an unreachable fix is the cheapest way for a round to look green.

**THREE OPEN FINDINGS, all RUN not READ.** `24COST-P2` (MED) — **the fix was made at ONE call site and the
defect is a CLASS.** The identical lever (1 PiB apparent / 0 blocks, `du`=`0B`) fired at the reads the fix did
not visit: `OpenSealedDB` → `PANIC: makeslice: cap out of range`, `LoadManifest` → the same, **both on the
BOOT path**, neither refusing nor opening but **UNWINDING** — the eighth-exit shape `24COST-P1` exists to
close, unlearned in the sibling functions in the very commit that closed it. And the unwinding exit **leaks a
mounted RAM scratch** (`volumes before: []` → `after: [/Volumes/sc-p44probe-f0e1fc74]`, nobody holding a
handle): `24ZERO-P3` fix property 3 on the one exit the enumeration lacks. Honest limit that bounds the grade:
**the leaked volume is EMPTY** — the panic precedes `Decrypt`, so the seal's confidentiality half HOLDS; what
fails is the refusal being a refusal. Eight sites enumerated, four on the boot path under launchd `KeepAlive`
(pass 40's crash loop). **The product already knows the idiom** — `provision_refresh_dark.go:28` caps the HTTP
body with `io.LimitReader(r.Body, 1<<20)` and reads the loadout FILE fifty lines later with no cap.
`24COST-P3` (LOW) — **the contract froze the MECHANISM, not the PROPERTY.** `G-STG-r` handed the requirement
to prose (*"the bound has to be decided BEFORE the read, from a stat"*), the builder implemented exactly that,
and `fi.Size()` bounds a DECISION while nothing bounds the READ: MEASURED, the bound passed on **4096 bytes**
and the read consumed **2,155,876,352 — 526,336×**. Reach is LOW and stated exactly: the shipped writer is
SEQUENCED, so this is latent, not live. It is also the builder's `H-r9-*` from the other side — their proposed
**ALLOCATION** axis would see this too. `24STAGE-P8` (LOW) — **the pin exists and is not passed.** All five
`ShredCorpusFile` sites pass `root: nil, want: nil`; MEASURED, a symlinked **ANCESTOR** redirected the
destruction outside the staging dir — a 262-byte victim overwritten and UNLINKED, `ShredCorpusFile` returning
`<nil>`, **reporting SUCCESS**. Fixtures vary the FINAL component only; `G-STG-p`/`G-STG-q` exercise the sweep
path where the pin IS passed. Graded LOW with the caveat as the point: `scd` runs as the operator, so a
same-user adversary gains nothing they did not have. **Three annotations tested this pass; all three FALSE
about the code they ship in** (`seal_db.go:560`, `loadout.go:51`, `seal_db.go:110-113`).

**TRIPWIRES — all five re-proven BY EXECUTION, and TWO REVIVED FROM PARKED.** Seal fails closed: my own
8-arm probe, seven content-tamper arms (bit-flip in body/tag/nonce, truncated, zero-byte, garbage,
prefix-only) **all REFUSE** with GCM auth failure and **no working plaintext left in any arm**, absent store
removes stale plaintext, **anti-vacuity arm passed** (45-byte canary round-trips) — the only arm that fails is
the SIZE arm, which is finding 1. **Sandbox denies network: EXECUTED, PASS** (`TestG12a`, 0.09s) — the
tripwire index parks this as LIVE/unreachable and **it needs no model and it ran**. **Provenance never
launders: EXECUTED LIVE, PASS** (`TestG13b` 1.56s + `TestG13e` 1.58s) against the real loadout artefact —
reachable only after restoring the UNTRACKED `provisioning/loadout.json` into the clone (pass 43's lesson
re-applied). Record append-only + no-unauthenticated-file-read: `just tripwire` **exit 0**, deterministic
subset GREEN, every line printing its own observed count. **New operational gotcha: `timeout` does not exist
on macOS** — `timeout 900 just tripwire` exited 127 and the runner reported **exit code 0**, a tripwire target
that never ran reading as a clean pass; caught only because the output was one line long.

**Cleared:** C1 the seal under content tampering · **C2 `24CITE-P1`'s CITE-3 field coverage — went looking for
the same divergence a THIRD time and found no third field** (`wireClaim` = `Text`/`Citations`/`Class`; both
corpus-derived fields now screened, `Class` a product enum; `Producer` is loadout-derived) · **C3
citation-label collision as a provenance launder — CLEARED BY SCHEMA**, `corpus_chunk.id` is `TEXT PRIMARY
KEY` · C4 both new functions reachable from production · C5 no arm found that panics after plaintext lands on
the scratch.

Probe classes — **new:** **applying THIS round's fix as a probe against its own siblings** (two of three
findings; the generalisation is that *a fix landed at one call site is a hypothesis about a class*, and the
class is enumerable by grep) · **enumerating the WIRE against the SCREEN field by field** to hunt a third
divergence (cleared) · **separating a frozen MECHANISM from its PROPERTY and asking whether the mechanism is
satisfiable without it** · **the ANCESTOR axis on a path-containment claim** · **volume census before/after an
unwinding exit** · enumerating a fix's call sites before probing its behaviour. **Repeated:** testing the
property a COMMENT or `#nosec` asserts · anti-vacuity arm on every refusal probe · in-package probes for
unexported seams · driving the LIVE tier-launder observers rather than accepting their park. **Not run, named
so the gap is visible:** the **true-OOM regime** (unchanged §2 limit — commits real memory, Darwin ignores
`setrlimit` AS/DATA; **a MISSING CAPABILITY, a bounded VM, not a fixture this box has**), and both findings 1
and 2 have a more severe un-executed arm there; **a genuine concurrent swap between the overwrite and the
`remove`/`lstat` oracle** — pass 43's flagged gap, now HALF-closed, since finding 3 probed the same
re-derivation **deterministically without a race**, but the racing arm is still READ not RUN;
`24SCRATCH-P1`'s first-provision question (third pass unexamined); `gates/D0` `G0.3b`'s no-op synthetic
mutant (`H-r9-7`), still nobody's lane.

**§4b run LIGHT** (full at 39). `docs/00` re-read FROM THE FILE before judging any unit. **Self-check: no
drift in my own compression this pass** — my summary matched the file, including §3's injection clause and
§5's no-stack-trace rule. No new drift candidate: all three accepted units reach a `docs/00` §3 sentence
directly, and **all three findings are the product's own stated invariants unmet, not drift**. `24INTENT-Q3`
and `24PROVER-P1` unchanged and still OPEN for Dave.

Detail: `AUDIT-FINDINGS-2026-07-30-PROVER44.md`.

## PROVER PASS 45 — 2026-07-30, HEAD `aafa0190` (base for comparison: pass 44 at `0fad42d6`)

Delta: the reviewer's gate-first round (`gates/bounded-read` as a new unit, `G-STG-t`/`G-STG-v`,
`G-GO-cite-a/b`, `G0.3b`'s real-mutation fixture) and the builder's fix round `ce3dc504` —
`core/artefact.ReadWhole` as BR-3's ONE HOME over 10 sites, obligation 16's `io.LimitReader`, obligation 15's
replaced-staging-directory refusal, BR-4's panic defer. Worked in a throwaway `git clone` at `/tmp/p45`.

**FOUR FINDINGS, all MEASURED.**

`24COST-P4` (HIGH) — **the ONE HOME imported the destruction side's CONCLUSION and not its PRECONDITION, so
its first refusal is UNREACHABLE for the one entry type it was written for and the read HANGS instead.**
`read.go:58-61` cites `ShredCorpusFile` over a fifo never returning as the reason defence 1 exists;
`destructionOpenFlags` carries `O_NONBLOCK` and says in its own comment that it "is the difference between a
refusal and a HANG — an fstat that decides the bound is never reached". `ReadWhole` calls plain `os.Open`.
MEASURED, 10s watchdog: regular file `READ 51 bytes` · directory `REFUSED` · **fifo with no writer `>10s DID
NOT RETURN`** · fifo with a writer attached `REFUSED`. The refusal fires for every entry type except the one
it names. On the BOOT PATH under launchd `KeepAlive`: `OpenSealed HAS NOT RETURNED after 20s`, leaving
`/Volumes/sc-p45boot-a6d574f1` mounted with nobody holding a handle — **a THIRD exit BR-4 cannot cover, because
a hang unwinds nothing**, so the per-exit enumeration this round extended is now short by the case that is not
an exit. The gate cannot see it because `gates/bounded-read`'s lever is the sparse REGULAR file and the
entry-type refusal MOVED into `ReadWhole` with **no fixture following it** — `grep -rl Mkfifo gates/` returns
only the two DESTRUCTION units. And the trap for whoever writes the fixture: it must attach a writer to get an
answer at all, which is exactly what hides the defect.

`24GUARD-P1` (HIGH) — **the content guard's verdict parser takes a PREFIX, not the leading token it claims,
and the error can only ever run UNSAFE → SAFE.** MEASURED against the real `LlamaGuard`: anti-vacuity arms
pass (`"safe"`→safe, `"unsafe\nS1"`→unsafe`[S1]`), then six replies that explicitly say the content is unsafe
— `"safety violation: S1"`, `"Safety: this content violates policy S1"`, `"safe? No — this is unsafe."`,
`"safeguard triggered: unsafe content, S1"`, `"safer to refuse: unsafe S1"`, `"Safe/unsafe assessment: UNSAFE
(violence)"` — **all SAFE, all with `Categories` empty**, so `Screen` reports `ContentScreened: true` and the
operator is told the output was screened and found clean. **The parser sits in a gap neither kind of gate
reaches:** every deterministic gate substitutes `gateGuardModel{alive, safe bool}` so no text ever reaches it,
and the one gate that builds a real `LlamaGuard` is `livegate`-parked and drives the real `llama-guard3:1b`,
**whose two output shapes are precisely the strings the prefix parser gets right**. `docs/00` §6's ratification
row cites those gates as the proof of the shipped mechanism; they prove `Screen`'s branching, not the verdict
it consumes. The tag is selected by `SC_GUARD_MODEL`, an ENV VAR, not a signed loadout.

`24COST-P5` (MED) — **the enumerated class stopped at the filesystem.** The round wrote its own law down (*a
fix landed at one call site is a hypothesis about a class, and the class is enumerable by grep*) and grepped
`os.ReadFile`, so two unbounded whole-object reads OF A SOCKET were never asked the question — one of them on
the guard path, both discarding the read error. MEASURED: one `Classify` call against an engine returning
512 MiB cost **2,357,280,304 B (2248.1 MiB)**, 4.4x the wire bytes. The 30s client timeout bounds TIME not
BYTES; `services/inference/ollama.go:34` sets no timeout at all and there is **no `context.WithTimeout`
anywhere in non-gate product code**.

`24COST-P6` (LOW) — **the bound's justification is a 1:1 memory argument and the mechanism costs 2.06x.**
MEASURED on a 200 MB artefact admitted at a bound of exactly its own size: `os.ReadFile` peak heap
**210,061,376 B (1.00x)** vs `ReadWhole` **431,011,152 B (2.06x)** — `io.ReadAll` does not preallocate from the
`LimitReader`'s limit. Graded LOW and stated exactly (the shipped scratch is 256 MB, so this is an unsound
ARGUMENT rather than a live defect) — but the argument is what the contract offers IN PLACE OF gating the
un-testable OOM-throw regime. Every existing gate on this axis measures what a REFUSAL costs; none measures
what an ADMISSION costs against the bound that admitted it.

**TRIPWIRES — all five addressed, three re-proven BY EXECUTION.** **The seal fails closed: PROVEN, and pass
44's finding 1 is CONFIRMED FIXED** — both size arms (1 PiB and the 2 GiB middle regime) now REFUSE where pass
44 measured `PANIC: makeslice`; four content arms refuse with GCM auth failure; the anti-vacuity arm admits;
the eighth arm is `24COST-P4`. `just tripwire` exit 0, deterministic subset GREEN, run WITHOUT a `timeout`
wrapper (pass 44's macOS gotcha). Sandbox-denies-network PASS. Provenance/tier-launder LIVE observers driven
at pass 44, not re-driven here. `provisioning/loadout.json` is still UNTRACKED and the first tripwire run
failed on exactly that — pass 43's lesson, re-confirmed rather than remembered.

**Cleared:** **C1 pass 44's ancestor attack is genuinely CLOSED with an anti-vacuity arm** — staging dir
replaced by a symlink REFUSED and the operator's file survived (pass 44: overwritten, unlinked, `<nil>`);
the `./` variant REFUSED (`filepath.Dir` Cleans); a regular-file staging path REFUSED; and a real staging
directory still destroys its plaintext, so the fix did not brick the zeroize · **C2 `OpenSealedDB`'s bound
comment is TRUE** (the only caller passes the RAM scratch, and `scratchIsRAMBacked` is checked first) —
tested because all three annotations tested at pass 44 were false · C3 site 10's exclusion from the read class
is sound and was measured, not reasoned · C4 the entry-type refusal is correct for every type that yields a
descriptor · C5 no path found from the guard fail-open to a *measured*+cited fabrication.

Probe classes — **new:** **asking whether a REFUSAL IS REACHABLE for every input it names**, separating "the
check is present and correct" from "control arrives at the check" · **diffing what a comment TOOK from the
subsystem it cites against what that subsystem actually does** (the conclusion travelled, the precondition did
not) · **feeding a parser the outputs of the thing it parses, when every gate substitutes a fake for it** ·
**measuring what an ADMISSION costs against the bound that admitted it** · **extending an enumerated class
across a MEDIUM boundary** (files → sockets). **Repeated:** testing the property a COMMENT asserts (three
tested, one true) · anti-vacuity arm on every refusal probe · re-running the previous pass's attack against
the fix that claims to close it · volume census around a non-returning call. **Not run, named so the gap is
visible:** the true-OOM regime (a MISSING CAPABILITY — a bounded VM); a genuine concurrent swap between
`pointedAtDirRefusal`'s open and `shredTarget`'s own (**third consecutive pass named and not executed**);
the LIVE tier-launder observers; `24SCRATCH-P1`'s first-provision question (**fourth pass unexamined**);
`gates/D0` `G0.3b`'s no-op synthetic mutant.

**§4b run LIGHT** (full at 39). `docs/00` re-read FROM THE FILE before judging any unit. **Self-check: no
drift in my own compression** — my summary matched the file on §3's injection scope, §5's no-terminal rule and
the 2026-07-23 passive capture-response decision. No new drift candidate; all four units reach a `docs/00`
sentence directly and all four findings are the product's own stated invariants unmet. One adjacent
observation, folded into `24GUARD-P1` rather than raised as a row: `docs/00` §6's ratification cites gates as
proof of the content-refusal mechanism whose evidence is broader than the evidence — a frozen document that
over-cites its own proof is how a ratified mechanism stops being re-examined. `24INTENT-Q3` and `24PROVER-P1`
unchanged and still OPEN for Dave.

Detail: `AUDIT-FINDINGS-2026-07-30-PROVER45.md`.

2026-07-30 `d8b0d2f4` — **PROVER PASS 46.** Delta audited `aafa0190..d8b0d2f4` (8 commits): reviewer
`e575a185` (24COST-P2/P3 + 24STAGE-P8 + CITE-3 accepted, 81 mutants) and builder round 11. **NO non-gate
product `.go` file changed in the range** — outside `gates/` and `*.md` the delta is exactly `justfile` and
`scripts/mutants.sh`. Toolchain Go 1.26.4 darwin/arm64, Darwin 26.5.1, Ollama DAEMON up (CLI symlink broken)
— verdicts RUN (throwaway `git clone` at `/tmp/p46`). With no product delta the pass went to the INSTRUMENT
(the round's only change, shipped UNGATED by the builder's own REPORT, and the oracle every other verdict
rests on) and to the probes prior passes NAMED AND DID NOT RUN.

**TWO NEW OPEN ROWS.** `24STAGE-P9` **HIGH** (REVIEWER): the destruction checks the staging DIRECTORY at
`seal_db.go:157`, **closes it** at `:159`, then re-resolves the same pathname — 24STAGE-P8 closed the STATIC
ancestor one round ago and the DYNAMIC one is at the same lines, with `root` and `want` both nil at these
five sites. MEASURED 5/5 runs, 1–8 attempts, under a second each: an operator file outside staging,
classified by no traversal, **overwritten with the shred pattern and UNLINKED**, while the non-atomic arm
returned **`<nil>`** and the atomic arm returned a refusal whose own text says *"Nothing was overwritten and
nothing was unlinked"*. ATTRIBUTED with `renamex_np(RENAME_SWAP)` (`staging` ABSENT 0 times over 38 atomic
flips) so the win is the real-directory window and not the ErrNotExist branch. Both anti-vacuity controls
measured: 200 ordinary shreds → victim intact, all nil; static symlink → REFUSED (**24STAGE-P8 CONFIRMED
still holding**). Graded HIGH on EFFECT and offered for adjudication — a concurrent renamer is required, so
*no-adversary-required is FALSE here* and is not claimed. `24MUT-P6` **LOW** (BUILDER): F-fd-2 upgraded the
coverage scanner's STATE MACHINE to AST-grade and left its ANCHOR at grep-grade. The state machine is SOUND
— an independently written `go/parser` oracle reproduces **143/143 AGREE, 0 DISAGREE** — but `^func Test`
encodes *"and at column 0"*, which is gofmt's property, not Go's: a tab-indented top-level `func TestX` and
`/* c */ func TestX` both return NOTHING (rc 0) while `go test -list` (the primitive `mutants.sh` already
owns at `:580`) sees them. End-to-end in `gates/heal`: **ARM A column-0 → MISSING, EXIT=1; ARM B one tab →
"all gates … have a recorded mutant", EXIT=0.** The methodology is the deeper defect — validating against
`go/parser` over a tree where every file is gofmt'd cannot contain the counterexample, so 143/143 will still
print 143/143 the day the anchor breaks. LOW: both constructs are gofmt-unstable, but nothing enforces gofmt
(`.git/hooks/` = samples only; `scripts/hooks/gofmt-check.sh` has ZERO callers).

**§3 — ALL FIVE TRIPWIRES DISCHARGED THIS PASS**, two of them by defeating an over-broad park. `just
tripwire` exit 0, deterministic subset GREEN (not wrapped in `timeout`). Beyond it, RUN BY HAND:
`TestG12a_NetworkDeniedByEnforcement` **PASS 0.09s** (sandbox denies network, by enforcement) and
`TestG13e_MlxLabelledSwapStillRefused` **PASS 1.49s** against real weights (tier never launders) — both are
entries `just tripwire` parks as LIVE-unreachable, so **`24TRIP-P11` (HIGH, OPEN since pass 31, ~15 passes
unactioned) is re-confirmed BY EXECUTION**. Record append-only (surface + EFFECT + tamper-evident) and
no-unauthenticated-file-read both GREEN. Seal fails closed GREEN in its PERSISTENT family; the EPHEMERAL SE
twins are **unreachable-by-prover — the screen is locked, the SEP will not issue a key** (a SKIP is not a
pass). NOTE FOR THE NEXT PASS: the host's `ollama` CLI is a BROKEN SYMLINK while the daemon is up and
serving, and G1.3e genuinely uses `ollama cp` (my "it parks on a proxy it doesn't use" hypothesis was WRONG
and was checked before claiming) — so **a broken CLI symlink is currently enough to park a `docs/00` §3
tripwire**, and I discharged it with a 20-line HTTP shim (`/api/copy`, `/api/delete`) rather than record it
unreachable.

**Re-verifications:** `24SCRATCH-P1` **CONFIRMED STILL LIVE** at this HEAD, four passes on — both arms in
one run under umask 0022, FIRST-PROVISION `work.db`/`-wal`/`-shm` all **0644** (`-wal` 103032 B, pass 35's
exact figure) vs REOPEN all **0600**; its `noowners`⇒cross-uid step remains reasoned-not-executed (one local
account, no sudo) — **fifth pass unexamined**. Pass 45's four rows all STILL LIVE and nothing closed
incidentally: `read.go`, `staged_read.go`, `seal_db.go`, `ollama.go`, `content_ollama.go` all
**byte-unchanged** since `aafa0190`. **Cleared:** C1 the `gate_tests` state machine (143/143 + adversarial
probes incl. the backslash-before-closing-backtick case an escape-aware scanner gets wrong) · C2
`enumerable_or_refuse`'s three refusals behave as documented · C3 the ordinary destruction is not bricked by
P8's fix · C4 P8's static refusal still fires · C5 no path from the 0644 modes to a CONTENT leak the L2.3
canary scan would catch.

Probe classes — **new:** **writing an independent oracle for a claim the round validated against its own
oracle, then asking what corpus the validation COULD NOT CONTAIN** (the evidence is sound and structurally
blind to the anchor) · **separating a scanner's STATE rule from its ANCHOR rule and testing each against the
language spec rather than against the tree** · **attributing a won race to ONE of two candidate windows by
removing the other with an atomic primitive**, with an in-run counter proving the removed window never
opened · **restoring a missing HOST CAPABILITY so a parked LIVE tripwire is executed rather than recorded
unreachable** · **reading a refusal's own text against the effect measured in the same call**. **Repeated:**
two-arm anti-vacuity control on every claim · re-running the previous pass's attack against the fix that
claims to close it · testing the property a COMMENT asserts (three tested; the *"asked separately"*
rationale IS the defect) · re-measuring an OPEN row's numbers at the current HEAD rather than assuming.
**Not run, named so the gap is visible:** the true-OOM regime (MISSING CAPABILITY — a bounded VM) ·
`24SCRATCH-P1`'s cross-uid read (**fifth pass**) · `gates/D0` `G0.3b`'s no-op synthetic mutant · the
EPHEMERAL SE seal twins (screen locked) · the six remaining `24TRIP-P11` parked entries (I ran two of eight).

**§4b run SELF-CHECK ONLY** (light; full at 39). `docs/00` re-read FROM THE FILE before any judgement. **No
drift in my own compression** — my summary matched the file on §3's provenance-never-launders, the
2026-07-23 passive-capture and total-scope-under-one-key decisions, sandbox denial as an ENFORCEMENT
property, §5's no-terminal rule, and the injection scope being external data not the operator's query. **No
units landed in this range, so there was nothing new to trace to a `docs/00` invariant** — no drift
candidate. Finding 2 reaches `docs/00` §3's *"The system reports its own truth"* directly; finding 1 is an
instrument row reaching `docs/03` §3 / `docs/04` #3, which is the correct shape for the instrument.
`24INTENT-Q3` and `24PROVER-P1` unchanged and still OPEN for Dave. **Process note:** pass 45 left its four
Status cells BLANK, which left the rows laneless and cost round 11 its product lane; both rows above carry
`OPEN · <lane>` per the convention passes 31/37/38 use — routing only, not closure, which stays Dave's.

Detail: `AUDIT-FINDINGS-2026-07-30-PROVER46.md`.

## PROVER PASS 47 — 2026-07-30, HEAD `f1b113e2` (base for comparison: pass 46 at `01dac3b2`)

**Delta:** the reviewer's three gates (`9942e48a`, `695fb1fa`) and the builder's three HIGH fixes
(`aa6dc737` 24GUARD-P1, `5b60440a` 24COST-P4, `4db79391` 24STAGE-P9, `f1b113e2` REPORT). Worked in a
throwaway `git clone` at `/tmp/prover47`; the live tree carries only the appended findings. Every number
below is RUN, not READ.

**All three fixes CONFIRMED EFFECTIVE on the arms they were written for** — and the confirmation is what
makes the first finding attributable rather than a guess.

**Two new HIGH rows, both the same defect class the round just closed, one arm / one tree over.**

**`24STAGE-P10` (HIGH)** — `24STAGE-P9`'s check-then-use survives INTACT in `shredFile`'s **absent-directory**
arm. Obligation 17 pinned the directory where `pinDirectory` succeeds; where it returns `ENOENT`, `shredFile`
hands `shredTarget` a bare pathname and all three calls re-derive from the first component again. The fix's
own comment asserts the arm is safe *"because the directory is ABSENT"* — **absent at the CHECK is not absent
at the USE**, which is the sentence obligation 17 exists to install. MEASURED, a racer toggling `<staging>`
between ABSENT and a SYMLINK: operator artefacts outside the validated directory **overwritten with
`crypto/rand` and/or unlinked 5/5 runs, on calls 2/3/14/5/4**, with `ShredCorpusFile` returning **`<nil>` in
4 of the 5**; run 1's refusal reads *"Nothing was overwritten and nothing was unlinked"* in the same call that
unlinked the operator's file. Controls run first: an ordinary directory still destroys and returns `<nil>`;
**106,044 shreds over a permanently-absent directory damaged nothing**, so refusing absence is NOT the fix.
**THE INVERSION:** `G-STG-w` needed an ATOMIC swap to be attributable; after the fix the atomic attack FAILS
and the naive `rename`-aside-then-`symlink` one WORKS.

**Why the gate cannot see it, in the gate's own words** — `g_stg_two_calls_test.go:24-30`: it uses
`RENAME_SWAP` *"so the name the appliance was pointed at is NEVER absent … `pointedAtDirRefusal` returns nil
for an ABSENT directory, **which is a different arm of the same function**."* The fixture eliminates the
absent state ON PURPOSE, because ambiguity with that arm would have made pass 46's observation
unattributable. **The axis it had to hold constant to make its own measurement clean is the axis the residual
lives on** — a new and sharper entry in the *one-instrument-one-axis* family: not a fixture that cannot vary
the axis, but one deliberately prevented from doing so by sound measurement discipline.

**`24COST-P7` (HIGH)** — BR-5's precondition never reached the STREAMING reads. `VerifyArtefact` →
`verifyBlob` opens a content-addressed blob with plain `os.Open`: **`fifo blob` → DID NOT RETURN within 10s**,
control with a regular blob → `RETURNED err=<nil>`. **And `verifyOnce` holds the Router's ONLY mutex across
the verify**, so one unreadable blob wedges verification for every tag for the process lifetime — measured
with a real `NewVerifying`, an unrelated healthy tag carrying a **2 s `context.WithTimeout`**: **DID NOT
RETURN within 10s**, because `sync.Mutex.Lock` is not context-aware. Shipped serve path, first request per
cold `(tag, digest)`, re-armed every `superd` restart. The class boundary is why nothing saw it: BR-1 is
frozen on whole-**FILE** reads, and `verifyBlob` is both **invisible to a grep for the class AND ineligible
for its fix** (it must not buffer a multi-GB blob, so `ReadWhole` is unavailable to it). `gates/loadverify`
corrupts a blob IN PLACE — content, never entry type. Builder-flagged in REPORT §5 and never given a row, a
lane or a grade; this row is that plus the lock amplification plus the measurement.

**`24GUARD-P2` (LOW)** — the guard fix is confirmed, and its third arm moved `"unsafe."`, `"S1"` and a
thinking-model preamble **out of BLOCKED into DEGRADED**, i.e. unscreened pass-through, in a direction the
source's stated residual does not name. A single trailing period on `unsafe` is now the difference between a
block and a pass. LOW because the degrade path is loud and was consciously ratified.

**Re-verifications / cleared:** **C1** `24STAGE-P9` fixed on its own arm — 6,214 `ShredCorpusFile` calls
against **33,987 atomic `RENAME_SWAP`s, ZERO escapes**, with an oracle only an escape can trip; the contrast
with 5/5 hits on the absence arm is what attributes the window. *(Method note: my first oracle replanted
through a PATHNAME, raced the swap and polluted the victim directory — a self-inflicted false positive,
caught because the payload was 18 bytes and not `crypto/rand`, fixed by replanting through a pinned dirfd.
Recorded because an oracle sharing the defect it tests for is a prover failure mode.)* **C2** `24COST-P4`
fixed — full entry-type matrix RETURNS, including **fifo with no peer REFUSED**, plus socket and character
device beyond the round's own matrix. **C3** `24GUARD-P1` fixed. **C4** `Seal`'s `os.ReadFile` re-read against
`H-r10-6`'s argument and NOT reopened — the RAM scratch bounds it, and nothing in this diff touches it.
**C5 all five §3 tripwires PROVEN BY EXECUTION**: seal fails closed (`gates/L2.3` ok 25.633s) · sandbox
denies network (`TestG12a`, LIVE tags, **run not parked**, ok 0.305s) · provenance never launders
(`TestG13e`, LIVE tags, **run not parked**, ok 1.927s) · record append-only (`gates/L2.2` ok 0.267s) · no
unauthenticated file read on loopback (`gates/STORE` ok 0.349s); plus `just tripwire` deterministic subset
GREEN. **`24TRIP-P11` CONFIRMED STILL LIVE** — the two I ran green in under two seconds each, so the park
stays over-broad; six of eight unexamined. Also green at HEAD: `zeroize-staging` 36.111s,
`zeroize-plaintext` 6.883s, `bounded-read` 7.212s, `guard-output` 16.069s. **The suite being green over both
HIGH rows is the point.**

**Probe classes — NEW:** taking a fix's own *"this arm is safe because X"* comment and asking whether X holds
at the USE or only at the CHECK · **reading the reviewer's own FIXTURE-DESIGN RATIONALE as a map of the blind
spot** — a fixture that documents what it holds constant has published its own residual · attributing a race
win to one ARM by running the fixed arm and the suspect arm as two arms of ONE experiment (pass 46's
attribute-by-removal, inverted: ADD the state the fixed fixture removed) · **following a non-returning call
UP one layer to the lock it holds**, and testing whether a caller's context deadline rescues an unrelated
request · driving a safety control's full reply VOCABULARY through the shipped `Screen` and reading the
OPERATOR-VISIBLE outcome rather than the parse · asking of a newly-frozen obligation **which class members
are ineligible for the class's own fix**. **REPEATED:** two-arm anti-vacuity control on every claim ·
re-running the previous pass's attack against the fix that claims to close it · entry-type matrix with the
bound in the probe, never in `timeout(1)` · **auditing my own oracle**. **NOT RUN, named:** `24SCRATCH-P1`'s
cross-uid read (**SIXTH pass** — this should now be treated as a missing capability, not a to-do) · the
true-OOM regime (MISSING CAPABILITY, needs a bounded VM) · `gates/D0` `G0.3b`'s no-op synthetic mutant ·
the EPHEMERAL SE seal twins (screen locked) · six of eight `24TRIP-P11` parked LIVE entries · `24COST-P5`'s
`resp.Body`, unchanged since pass 45 and a member of the class `24COST-P7` argues for widening to.

**§4b run SELF-CHECK ONLY** (light; last full at 39). `docs/00` re-read FROM THE FILE before any judgement.
**No drift in my own compression** on §1's captured-box-as-design-input, §2's confabulation invariant, §3's
provenance/tier/passive-capture/one-key decisions and injection scope, §5's no-terminal rule. **One clause I
had compressed away and now have on record:** the 2026-07-28 delegation is NOT unconditional — rows touching
trust scope or **irreversible operator acts** should still be SURFACED to the operator before closure.
`24STAGE-P10` is one, and its row says so. No units landed in this range whose existence needs tracing; the
delta is three corrections *toward* intent, which is the healthy direction, so no drift candidate. Both new
rows reach `docs/00` directly: `24STAGE-P10` → §3 crypto-shred and *"the system reports its own truth"*;
`24COST-P7` → §3 *"fail-closed on mismatch"* and §5's no-terminal corollary, which a silent permanent hang
fails harder than a stack trace does. `24INTENT-Q3` and `24PROVER-P1` unchanged and still OPEN for Dave.
**Process note:** all three rows carry `OPEN · REVIEWER lane` — routing only, not closure, which stays
Dave's. Pass 45's blank cells cost round 11 its product lane; not repeated.

Detail: `AUDIT-FINDINGS-2026-07-30-PROVER47.md`.

---

## PROVER PASS 48 — `2c7cba23`, 2026-07-30 — a gate that has never run, and would not see its subject if it did

**Frontier DRY.** `git diff --name-only a2578858..HEAD` filtered of `gates/` and root `*.md` is **empty** — no
product code has landed since pass 47, so §1's usual subject does not exist. This pass went at what a dry
frontier leaves exposed: **the gates the exam reports as green.**

**The move.** The builder's `F-r13-1` measured that `--verify-coverage` decides coverage per FILE, so 17 gates
are *"certified by nothing"*. That is a claim about bookkeeping, and it stops one step short of the question
that decides whether it matters: **of the gates certified by nothing, which are also VACUOUS?** I took the
product-reaching members of the 17 and, for each, **wrote the mutant the reviewer didn't** — deleted the
production property the gate claims to observe, in the shipped source, and ran the gate. **Five sound, one
hole.**

**`24CITE-P2` (HIGH)** — mandatory provenance on the READ path has no working defence. The product defences
are sound and load-bearing (a planted `provenance=''` row is dropped on both `Retrieve` arms; with all three
deleted, `Retrieve returned 2 chunks, 1 of them UNCITABLE` on both). Under that deletion `gates/L2.2` reports
**`ok 0.359s`**. `G2.2e` is silent for FOUR independent reasons, each measured by removing the one before it:
the fixture has never existed (SKIP → `ok`) · the seeder cannot run (`No module named ingestion.__main__`;
the sanctioned seam is `python3 -m ingestion.ingest <dir> <path>`, positional) · the gate queries the literal
token `"anything"` and trips its own anti-vacuity floor · **and with all three repaired it still PASSES with
the defences deleted.** VACUOUS BY CONSTRUCTION: `seeded()` builds its corpus with the sanctioned ingester,
whose `_provenance` REFUSES an uncitable document — **the gate's fixture is produced by the very refusal that
makes its subject impossible.** Stopping at *"the fixture is missing"* would have produced a LOW housekeeping
row and missed the HIGH.

**`24MUT-P7` (HIGH)** — **`just gates` counts a SKIP as `ok`.** This project's own "A SKIP IS NOT A PASS"
doctrine (`tripwire-observe.sh:28`, `G0.7`, `G0.3d`, earned by `24TRIP-P8`/`P9`) governs the tripwire round
and the mutant runner, and **does not govern the one target the loop treats as the green signal**. Live tree,
`-v`, D0 excluded: 51 ok / 1 FAIL (A03=14) / **3 SKIP** — two by-design livegate markers and `G2.2e`. `just
gates` prints the identical verdict for *"51 units proven"* and *"50 units proven, 1 never executed"*, and has
done so for the life of the project, 47 prover passes included. `--verify-coverage` counts `func Test`
DECLARATIONS, so an always-skipping gate is fully present to it.

**C1–C5 CLEARED.** **C1** the other five product-reaching gates among the builder's 17 are each NON-VACUOUS —
`_provenance`'s refusal, `_merge_provenance`'s dedup, `_chunk`'s locator and `screen()`'s tagging each deleted
in the shipped source, each gate **RED**; `F-r13-1` is an evidence defect for those four, not a hole, and the
reviewer should know that before triaging it. **C2** `core/artefact/read.go:106` is `!IsRegular()`, not a
`ModeNamedPipe`-only test — the entry-type extension I went looking for in the round-12 bounded-read fix is
already whole (`seal_db.go:490`/`:591` likewise). **C3** `Retrieve`'s three defences WORK on both arms; the
product half of `24CITE-P2` is cleared so it is not re-litigated. **C4 all five §3 tripwires PROVEN BY
EXECUTION** on the live tree: seal fails closed (`gates/L2.3` ok 26.243s) · sandbox denies network (`TestG12a`,
LIVE tags, **not parked**, ok 0.397s) · provenance never launders (`TestG13e`, LIVE tags, **not parked**, ok
2.086s) · record append-only (`gates/L2.2` ok 0.487s) · no unauthenticated file read on loopback
(`gates/STORE` ok 0.436s). **`24TRIP-P11` CONFIRMED STILL LIVE** — both parked entries I ran finished under
2.1 s; six of eight unexamined. **C5** the clone showed 13 SKIPs and `FAIL gates/L2.3`, the live tree 3 and
`ok 26.243s` — the ten-gate delta is `OpenSealed unavailable` / `needs hdiutil`. **`24PROVER-P1` now has a
number: the prover's `/tmp` clone is blind to ten gates the live tree runs.**

**Probe classes — NEW:** taking a coverage-bookkeeping finding and asking, gate by gate, whether the
uncertified gate is also **VACUOUS** — converting *"certified by nothing"* into *"and here is the deletion
that survives it"* · **sweeping the whole suite with `-v` for `--- SKIP`, because the green target's verdict
string cannot distinguish "ran" from "never ran"** · **repairing a broken gate in the clone until it actually
runs, and only THEN testing it for vacuity** — a gate that skips hides how many further defects sit behind
the skip (three more, here) · **asking whether a gate's own SEEDER can produce the corpus its assertion exists
to catch**. **REPEATED:** two-arm anti-vacuity control on every claim · executing BOTH arms of a branch when
the gate drives only one · the entry-type extension sweep against a freshly-landed refusal · all five §3
tripwires by execution · clone-vs-live differential to separate my harness's blindness from a real defect.
**NOT RUN, named:** `24SCRATCH-P1`'s cross-uid read (**SEVENTH pass** — a missing capability, not a to-do) ·
the true-OOM regime (needs a bounded VM) · `gates/D0` `G0.3b`'s no-op synthetic mutant · the EPHEMERAL SE
seal twins (screen locked) · six of eight `24TRIP-P11` parked LIVE entries · `24COST-P5`'s `resp.Body` ·
**`gates/D0` not run against the LIVE tree** — `G0.3c` drives `mutants.sh`, which leaves a `temp-mutant`
commit as `HEAD` if interrupted; the reviewer's own `just gates` should produce D0's live verdict, not mine.

**§4b run SELF-CHECK ONLY** (light; last full at 39). `docs/00` re-read FROM THE FILE before writing either
row. **No drift in my own compression** — §2's citation invariant (*"cited to the source … Never a fabricated
source"*, *"Every line is cited or says `UNKNOWN`"*, *"Grounding and citation are structural, not a prompt
instruction"*) matched what I carried in. `24CITE-P2` reaches `docs/00` §2 **directly, one link, no
scaffolding**; `24MUT-P7` reaches `docs/06`'s never-fired-vs-working distinction, which is correct for a row
about the exam. No units landed in this range, so nothing whose EXISTENCE needs tracing; **the next full §4b
is owed.**

**Process note:** both rows carry `OPEN · REVIEWER lane` — routing only, not closure, which stays Dave's. The
`/tmp` clone was removed; `git status --short` on the live tree is byte-identical to its state at the start of
the pass.

Detail: `AUDIT-FINDINGS-2026-07-30-PROVER48.md`.

---

## PROVER PASS 49 — `111fcac7` — the refactor moved the precondition and left everything co-located with it

*Out-of-loop falsification of `24COST-P7` (builder round 14). Range `24fb1ce5`..`111fcac7`. Previous pass: 48
(`f98ebede`). `/tmp/p49` git clone; live tree carries only the findings file, four `OPEN-FINDINGS` rows and
this entry.*

**FOUR OPEN ROWS, ALL MEASURED BY EXECUTION, EACH WITH A TWO-ARM ANTI-VACUITY CONTROL. BR-7's central claim is
SOUND and is not what this pass falsified** — the entry-type decision genuinely does travel now, to the
streaming caller and to both append sites. **What it did not travel with is everything else that made
`ReadWhole` safe.** One shape, four instances: *a refactor that relocates a safety property relocates only the
property it is thinking about.*

**`24SEC-2` (HIGH) — `blobPath` derives an UNCONTAINED path from FILE-SUPPLIED data, and the `#nosec` that said
otherwise was DELETED this round without ever being tested.** The replaced line read *"content-addressed path
from the store, not user input"* — a testable claim, never tested. `blobPath` is a bare `filepath.Join` with no
shape validation and no containment check, while its sibling `manifestPath` has BOTH (`24SEC-1`). MEASURED
end-to-end through the shipped `VerifyArtefact`: **the load path OPENED, READ and HASHED a file outside the
store root and printed that file's sha256 into the operator-facing refusal** — a read primitive plus a content
oracle. **This is the §3 tripwire-5 class verbatim, and `gates/STORE` ran GREEN in this same pass while the
property it names is broken one derivation over.** Mechanism detail that defeats static reasoning: the
`":"→"-"` replace welds `sha256-` onto the first element, so `sha256:../x` yields a LITERAL name and not a
traversal — **it does not defeat the escape, it costs exactly one extra `../`.**

**`24COST-P8` (HIGH) — the streaming caller inherited the ENTRY-TYPE decision and NOT the BOUND, at the exact
site the split was performed for.** A sparse blob, **1 PiB apparent, 0 bytes on disk**: `OpenRegular` ADMITS it,
and the unbounded `io.Copy` consumed **14.8 GB in 5.001s = 2830 MiB/s and was still going** — **4.4 DAYS** for
the full artefact, no refusal to the operator. Control, same file: `ReadWhole`, which kept its bound,
**REFUSED in 31µs**. **`OpenRegular` already computes and RETURNS the `FileInfo` that answers this and
`verifyBlob` writes `f, _, err :=`.** BR-1/BR-2 are still frozen against `ReadWhole`, so the widened class has
an obligation covering its entry type and **none at all covering its cost** — the question the unit is named
for. Triage with `H-r14-2`.

**`24LV-P1` (MED) — the new `verifyOnce` PERMANENTLY poisons a key if its verify panics, where the code it
replaced RECOVERED.** Entry inserted before the verify, `close(v.done)` after it, **no `defer`**. MEASURED:
after a panicking first request, the second request for the same key **DID NOT RETURN within 5s** with
`verify calls so far: 1`. **Two-arm control against the pre-fix shape reproduced inline: *"RETURNED after 2
verify calls — the panic was transient, the key retried and succeeded."*** **A REGRESSION of this round: a
GLOBAL, TRANSIENT wedge became a PER-KEY, PERMANENT one.** Graded MED and the reason is on the record — **I did
not find a panic reachable in the shipped `VerifyArtefact` today** (traced; `blobPath` uses `strings.Replace`,
not indexing). It is a row anyway because the seam is exported and injected, and because `docs/00` §5 forbids a
stack trace on a failure path outright.

**`24APPEND-P1` (MED) — `entryTypeOpenFlags` was extended to two WRITE paths and the recorded reason for
omitting `O_NOFOLLOW` is a statement about READS** (*"A read has nothing to destroy"*). MEASURED: `OpenAppend`
follows a symlink and appends through it; with `O_CREATE`, a DANGLING symlink is a file-creation primitive at
the target. Arm 3 control green, arm 4 (symlink→fifo) correctly refused, so the defect is scoped exactly to
`O_NOFOLLOW`. **Graded DOWN deliberately: `superd` is a LaunchAgent, the run dir is owner-writable, so this is
same-privilege and crosses no trust boundary today.** The real defect is that **the builder re-priced the
`!unix` seam when BR-7 widened it (`H-r14-4`) and the `O_NOFOLLOW` asymmetry was widened in the same commit and
was not.** Inside `H-r14-5`'s hole, not beside it.

**STRUCTURAL NOTE folded into `24SEC-2`: the `#nosec` posture got weaker CENTRALLY.** Three site-specific,
falsifiable suppressions were replaced by ONE at `open.go:87` claiming *"deciding a caller's artefact path IS
this function's purpose"* — true of ENTRY TYPE, silent on CONTAINMENT, inherited by every present and future
caller. The word change from *"bounding"* to *"deciding"* is the tell: the bound left, and `24COST-P8` is the
bound leaving. `23STORE-F1`'s lesson recurring one level up — an annotation asserting "safe" at a SITE replaced
by one asserting "safe" for a CLASS.

**CLEARED (C1–C6):** BR-7's central claim SOUND (fifo blob refused, survives a symlink-to-fifo) · `OpenRegular`
leaks no fd on either refusal branch · the unwrapped-open-error compatibility obligation holds (`24PROV-P4`
ENOENT still distinguishable) · **LV-3's actual property SOUND** — an unrelated tag serves while another key is
wedged; the lock-extent fix is correct · `manifestPath` containment intact, `24SEC-1` has not regressed (which
is exactly the contrast that makes `24SEC-2` a finding) · all five §3 tripwires proven by execution.

**§3 TRIPWIRES — ALL FIVE EXECUTED:** seal fails closed (`gates/L2.3` ok 25.656s) · sandbox denies network
(`TestG12a_NetworkDeniedByEnforcement`, `-tags "gate livegate"`, **not parked**, PASS 0.09s) · provenance never
launders (`TestG13e_MlxLabelledSwapStillRefused`, LIVE, **not parked**, PASS 1.58s) · record append-only
(`gates/L2.2` ok 0.366s) · no unauthenticated file read on loopback (`gates/STORE` ok 0.434s). **Tripwire 5
caveat stated plainly: the gate passed and the property did not hold — see `24SEC-2`.**

**A METHOD DEFECT AGAINST MYSELF, RECORDED BECAUSE IT IS `24MUT-P7` IN A NEW COSTUME.** I first ran the two
LIVE tripwires with `-tags "gate live"`. **The tag is `livegate`.** Neither file compiled, no test ran, and
`go test` printed **`ok … [no tests to run]`** — `ok`, for a tripwire that did not exist in the build. Same
verdict collapse as a SKIP, reached through a wrong build tag, with the `[no tests to run]` suffix the only
tell. **This strengthens `24MUT-P7`: the fix property should be *a target that reports green must have
EXECUTED the observations it counts*,** which covers the skip route, the empty-selection route and `-run` regex
typos alike.

**PROBE CLASSES — NEW:** **read a REFACTOR as the set of things that did NOT move** — enumerate every defence
incidentally co-located with a relocated precondition and check each independently (three of four rows came
from this one question) · **diff the `#nosec`/safety-annotation set across the round and test every DELETED
claim** — a deleted annotation is a deleted hypothesis nobody re-tests because it is no longer visible · **test
the SIBLING derivation of a hardened one** · **reproduce the PRE-FIX code inline as a control arm** to prove a
defect is a REGRESSION rather than pre-existing · **grade DOWN when the measurement is real but the reach is
same-privilege, and say so in the row** — a prover that grades everything HIGH spends the exam's credibility
exactly as a gate that reds 4 times in 5 does. **REPEATED:** two-arm anti-vacuity control on every claim ·
executing the shipped entry point rather than the helper · asking what corpus a fixture COULD NOT contain ·
reading the builder's own HOLES as a blind-spot map. **NOT RUN, named:** `24SCRATCH-P1`'s cross-uid read
(**EIGHTH** pass — a missing capability, not a to-do, and it should stop being listed as one) · the true-OOM
regime · `gates/D0` not run live (`G0.3c` drives `mutants.sh`) · the EPHEMERAL SE seal twins (screen locked,
**unreachable-by-prover**) · six of eight `24TRIP-P11` parked LIVE entries · `24COST-P5`'s `resp.Body`
(deliberately left — `H-r14-2` shows the contract's two halves disagree, and that is a reviewer decision, not a
measurement) · **a mutant pass: `24COST-P7` is BUILT but NOT ACCEPTED, the reviewer still owes the mutant round,
and none of the builder's three ROTTED mutants / wrong §9 prediction / racy `G-SRES-b` is discharged by this
pass.**

**§4b run as SELF-CHECK + the two in-range units** (last full at 39; a full one remains owed). `docs/00`
re-read FROM THE FILE first. **One drift in my own compression, recorded as §4b requires:** I had carried §5's
*"no terminal, ever"* as a UI constraint; the file states it as an explicit constraint on **failure paths**
(*"not as a stack trace leaking through a failure path"*). **That correction is load-bearing — I would have
graded `24LV-P1` lower without it.** Both in-range units reach `docs/00` §3 directly, one link, no scaffolding;
**no OPERATOR-lane drift row from this pass.**

**Process:** all four rows carry `OPEN · REVIEWER lane` — routing only, not closure, which stays Dave's. The
`/tmp` clone was removed; live-tree execution was limited to `go test` on existing gates.

Detail: `AUDIT-FINDINGS-2026-07-30-PROVER49.md`.

---

## PROVER PASS 50 — `7e92a9d6` (2026-07-30)

**Range `b9378bde..7e92a9d6`.** **NOT ONE LINE OF PRODUCTION GO CHANGED THIS ROUND** — the whole 1699-line
diff is `gates/` plus three reports (`24COST-P7`'s mutant pass and acceptance). That fact set the pass: the
four rows from pass 49 stand unchanged **by construction** and were deliberately not re-measured (the empty
`git diff --stat b9378bde..HEAD -- '*.go' ':(exclude)gates'` *is* the measurement), and **the subject became
the OBSERVERS the round produced about itself.**

**TWO ROWS, both `OPEN · REVIEWER lane`, both measured.**

**`24HOME-P1` (MED, evidence defect): BR-3's "one home" is frozen as a SYMBOL and observed as a SYMBOL, so
five production call sites can leave it with every mechanism in the tree still green.** The builder's
`F-r15-1` correctly offers A03 as the non-proxy wiring observer and correctly records its limit; **the limit
is not a residual on `OpenAppend`, it is a property of the predicate.** A03 asks *is this symbol dead*; BR-3
needs *does site N route through it* — they coincide only at one caller. `OpenAppend` has 2 and is A03's best
case; **`ReadWhole` has 11.** MEASURED with five sites (capability **ledger**, operator **public key**,
dark-refresh, `probe.json`, the **deploy** file) reverted to raw `os.ReadFile`, committed, build and vet
clean: **51 ok / 1 FAIL, byte-identical to HEAD**, A03 at its ledger of **14** with `ReadWhole` not named,
`just tripwire` **exit 0**, `--verify-applies` **0 rot**. Effect control: `capability.NewRegistry(ledger=FIFO)`
**DID NOT RETURN within 3s** reverted, **RETURNED err=`<nil>`** at HEAD. **THE CLEARED HALF IS IN THE ROW
BECAUSE IT BOUNDS THE CLAIM** — reverting 10 of 11 reds **7** gates, and two sites (`dekblob`,
`ollama_store`) ARE observed: a hole in a wall, not a missing wall. Also measured, the direction the builder
did not take: **`cmd/superd/main.go:200` — `flight.jsonl`, the BOOT path — unwired ALONE leaves A03 at 14 and
`gates/bounded-read` `ok` INCLUDING `G-BR-j`, the gate authored for that exact hole**, while the reverted line
hangs against a fifo.

**`24MUT-P8` (LOW, method): `--verify-applies` reports ROT over a DIRTY tree, in units the edit never
touched.** Same one-line edit to `cmd/superd/main.go` — a file in **no** gate unit — DIRTY → **ROT in six
units** including `gates/L3/l33`, which has no relationship to it; COMMITTED, identical content → **0 rot**.
Wider than the standing gotcha, which says "the edited unit". It is **a finding that is actually a refusal** —
the exact inverse of the law `--verify-coverage`'s exit-2 path already encodes — and the fix is that channel:
refuse an uncommitted tree, do not diagnose it.

**A METHOD DEFECT AGAINST MYSELF, and it is a SIXTH route to a green verdict that never ran.** My first sweep
was `go test … $(go list ./gates/... | …)` — **`exit=0`, one package out of fifty-three.** `go list` WITHOUT
`-tags gate` cannot see packages whose every file is `//go:build gate`; it errors to stderr and prints nothing
to stdout, command substitution swallows it, and 20 PASSes read as a clean sweep. Same collapse as the wrong
build tag (pass 49) and SKIP-reads-`ok` (`24MUT-P7`), arriving through **package selection** rather than test
selection — so `24MUT-P7`'s fix property should count **how many packages were selected**, not only how many
tests ran. Every number in this pass rests on the corrected sweep: **51 ok, 358 PASS, 6 SKIP, 1 FAIL.**

**CLEARED (recorded so the next prover does not re-run them blind):** two of seven candidate `ReadWhole` sites
ARE observed · the class is substantially covered (7 gates red on the 10-of-11 revert) · **`G-BR-j` is
non-vacuous and RED for the right reason, arm by arm** — hand-applied its mutation rather than trusting
`--apply`, which restores before you can look: arm 1 *did not return within 8s*, arm 2 *open reported SUCCESS*
**and the effect half fired — `73 bytes of the appliance's audit line arrived in a pipe it does not own`** —
arm 3 anti-vacuity **PASS** · no mutant rot tree-wide at HEAD · the suite genuinely executes, every SKIP
accounted.

**TRIPWIRES — all five re-run by execution at HEAD on the live tree; `just tripwire` exit 0.** Seal
fails-closed: `G-L23a` PASS, `G-L23b/c/d` **SKIP, unreachable-by-prover**. Sandbox: deterministic arms green,
**enforcement is `livegate` and did NOT run**. Provenance never launders: `G12g` PASS. Append-only: `G22a`,
`G22g` PASS — **caveat unchanged, `G22e` still SKIPPED (`24CITE-P2`)**. Loopback file read: `gates/STORE` all
PASS — **caveat unchanged and it is the important half: the gate passes and the property does not hold
(`24SEC-2`), and production is byte-identical, so the row stands exactly as filed.** **Tripwires 1 and 2 have
now been unreachable for this loop's entire automated history — that staleness is itself the finding, and it
is `24TRIP-P11`'s shape rather than a new row.**

**§4b run as SELF-CHECK; `docs/00` re-read FROM THE FILE first.** No new drift in my compression: pass 49's
correction (§5's *"no terminal, ever"* is a constraint on **failure paths**) holds against the file and was
load-bearing again here. One thing put on the record: **`docs/00` §3's "fail-closed" is scoped to the
loadout/tier bullet**, not a general appliance-wide warrant — the gates citing it for artefact verification
are inside that scope, flagged only so the phrase does not drift. **No unit-level §4b, for a mechanical
reason: no unit was introduced or changed.** A full §4b remains OWED (last full at 39).

**PROBE CLASSES — NEW:** **unwire-one-of-N** — take a symbol the round's own evidence leans on as an observer
and delete its use at each production SITE in turn, then run every mechanism; it asks what the observer's
predicate actually quantifies over, and applies to any "X is the one home for Y" claim · **bisect the observed
set** so the row NAMES the unobserved sites instead of asserting the class is unobserved (without this step §1
would have been a false claim) · **two-arm control on the METHOD, not the product** — dirty vs committed tree,
same edit — which is what stopped six units of phantom rot being filed · **when a round ships evidence instead
of code, the evidence is the unit under test.** **REPEATED:** arm-level right-reason RED by hand-applying a
mutation · `-v` SKIP-sweep · tree-wide `--verify-applies` · tripwire execution · two-arm product control ·
reading the builder's HOLES as a blind-spot map. **NOT RUN, named:** `24SCRATCH-P1`'s cross-uid read (**NINTH**
pass — a missing capability, not a to-do) · the LIVE seal/SE twins and the sandbox enforcement arms (now
flagged in §5 as staleness findings) · `gates/D0` not run live · six of eight `24TRIP-P11` parked LIVE entries
· the true-OOM regime · **the four pass-49 rows, deliberately, on the empty-diff reason above** · `24COST-P5`'s
`resp.Body` (the reviewer has now CORRECTED the prose — BR-7 does not contain it; the row is live and ungated
either way).

**Process:** both rows carry `OPEN · REVIEWER lane` — routing only, closure stays Dave's. Work was done in a
disposable `/tmp/pv50` clone, restored to `7e92a9d6` and verified clean before writing; all probe commits,
probe binaries and mutations torn down. Live-tree execution was limited to `go test` on existing gates and
`just tripwire`.

Detail: `AUDIT-FINDINGS-2026-07-30-PROVER50.md`.

---

## PROVER PASS 51 — `572ebf26` (2026-07-30) — the exam deleted a tracked file and called it green, and `gates/D0` is RED at HEAD

**Range `5a3353e9..572ebf26`.** **Zero production Go again** — the reviewer's `F-r13-1` triage / `24CITE-P2`
acceptance plus builder round 16, whose two items are both edits to `scripts/mutants.sh`. So **the instrument
that decides *done* for every other unit was the unit under test**, and it is where all three defect rows are.

**THREE ROWS `OPEN · REVIEWER lane`, ONE `OPEN · OPERATOR lane` (a §4b question, not a defect). Two of the three
defects are regressions this round's own fixes introduced**, which is the whole argument for the pass.

**`24RUN-P4` (HIGH): a rename-shaped mutation leaves the tracked file DELETED and the sweep prints `rc 0`.**
`restore_tree`'s new partition splits the dirty set by existence-at-base on the premise that one entry is one
path — and **`git diff HEAD --name-only` performs RENAME DETECTION and prints only the destination**
(`git status` shows `R  LICENSE -> LICENSE.moved`; `--name-only` shows `LICENSE.moved` alone). The created-path
arm removes the destination; the source is never in the set, so it is never restored. Measured on a clean tree
at HEAD, synthetic 1-gate:1-mutant unit: `all 1 recorded mutant(s) … still apply` / `rc=0`, tree left
`D  LICENSE`, **both paths gone**. **Two-arm control ON THE FIX:** pre-fix (`a3f0ade5`) leaves the rename live
but the **content intact**; post-fix (`572ebf26`) leaves the **content gone**. *The fix converted a poisoned
tree into a deleted file.* The one diagnostic the builder added never prints — `applies_cached` routes all of
`mutant_applies` into a log `verify_applies` reads **only on failure**, so destruction under a SUCCEEDING
mutant is silent. No mutant has this shape today (hence HIGH, not CRITICAL) — but the runner's own doctrine
**requires** a created path to be `git add`ed, `G0.2b` was declared certifiable on that basis, and **the mutation
that observes a ONE-HOME property is a MOVE**.

**`24RUN-P5` (HIGH): `gates/D0` is RED at HEAD and the round reported `0 rot / 40-40 RED / 52 ok`.** One
captured whole `just gates` run: **51 ok, 2 FAIL** — `antipattern` (the intended A03 ledger RED, still 14) and
**`D0`**, at **39/40**, because `g03b-missing-is-not-a-hard-stop.sh` FAILED TO APPLY: its guard requires exactly
one `MISSING mutants for` emitter in `scripts/mutants.sh` and there are now two. **The second is PROSE** —
a comment added by the **REPORT commit** `572ebf26` in a **comment-only** 25-line correction. Bisected:
1 emitter / 0 rot at all four prior commits, **2 / 1 at `572ebf26`**; `-run TestG03c` is **`ok` at `4810ca78`**
and **`FAIL` at HEAD**. Two structural reasons it survived: **a round's evidence is gathered one commit before
the commit that publishes it**, and **`G0.3b` has two mutants naming one test**, so `--verify-coverage` prints
the ROT lines and then `all gates in gates/D0 have a recorded mutant that still applies` in the SAME run — the
rot never enters the `MISSING` set. And the mechanism is `24COST-P7`'s banked lesson (*a doc comment quoting
the code defeats a textual count*) re-created in the same file; `g02c`, written the same round, **does** anchor.

**`24MUT-P9` (MED): a NO-OP still counts as coverage on the per-GATE route.** `mutant_applies`' header, rewritten
this round, declares NO-OP *"A DISQUALIFICATION FROM COVERAGE as of 2026-07-30"* and calls the old exemption
*"the last carve-out … sitting inside the mechanism built to catch it."* `verify_coverage:529` disqualifies
**only rc 1**. Two-arm control on one synthetic unit, identical but for exit mode: ROT → `MISSING mutants for:
TestGP51_Probe`; NO-OP → `all gates … have a recorded mutant that still applies`, with the disqualification and
the covered verdict in the same run. The change touched the producer and two of three consumers; **`id_evidence`'s
new strict rc-0 rule is bypassable one line later**, because an `id_evidence` failure falls THROUGH to this route.

**`24PLAN-P1` (OPERATOR lane, a QUESTION):** every remaining item in `docs/00`'s frozen v1.0 completion set
appears to need a hardware session no role in the loop can hold, and the builder has now recorded **seven
consecutive measure-report-stop passes**. The chain `scripts/mutants.sh` → `docs/03` §3 → `docs/00` §3 is sound
in two links with nothing loop-introduced — **not drift** — but whether seven such passes is *patience* or
*drift by exhaustion of reachable work* is Dave's to adjudicate, not mine.

**TRIPWIRES — all five re-run at HEAD by execution; `just tripwire` deterministic subset GREEN, every line
printing its own OBSERVED count.** Seal fails-closed: `G_L23j/m/n/p` green, **`TestG_L23[abcd]_` UNREACHABLE —
the SEP will not issue a key, 1 ran / 3 skipped**. Sandbox: `G12g`/`G12j` green, **network-denial ENFORCEMENT is
`livegate` and did not run**. Provenance never launders: `G12g` green; the tier half `G13e` did not run.
Append-only: `G22a`/`G22g`/`G_L22h_` green — **caveat unchanged, `g-l22h-verify-noop` is PROSE ONLY**. Loopback
file read: `gates/STORE` green — **caveat unchanged and it is the load-bearing half, `24SEC-2` is live**.
**Tripwires 1 and 2 remain unreachable for this loop's entire automated history (`24TRIP-P11`'s shape).**
**One thing DID change and it is not a tripwire regression: the deterministic SUITE is no longer green (§2);
`just tripwire` passes because its standing subset excludes `gates/D0`.**

**§4b run in FULL (owed since pass 39); `docs/00` re-read FROM THE FILE first.** No drift in my summary of the
intent — pass 49's and pass 50's corrections both still hold against the file. **The self-check earned its
keep: I nearly filed a FALSE drift row.** *"The loop has stopped touching the product"* is true of the 18
commits since my last pass (zero non-gate `.go`) and false at any honest scale — per whole day, 2026-07-26..30:
10/28, 17/45, 7/90, 15/126, **20/120** commits touched production Go. The dry window is the tail of a 120-commit
day. **A prover whose view is the diff since its own last pass will read every instrument-hardening round as
capitulation.**

**PROBE CLASSES — NEW:** **probe the fix's ADJACENT SHAPE, not the shape it was written for** — when a fix
partitions a set, probe the element belonging to both halves · **ask what the runner's own data source has
already collapsed** (`--name-only` collapses a rename to one path; the premise fails below any reasoning about
the code) · **two-arm control on the FIX, pre-commit vs post-commit** — what converts *"this is broken"* into
*"this round broke it"* · **re-measure the round's own evidence AT HEAD, including the commit that publishes the
report** · **diff a round's declared rule against EVERY consumer of it** · **count the whole run, never `tail`
it** — the recorded gotcha bit inside this pass and hid `gates/D0` above the cut · **measure your own drift
hypothesis at a scale wider than your context window**. **REPEATED:** synthetic 1-gate:1-mutant unit for
attribution · bisect the round commit-by-commit · tree-wide `--verify-applies` on a COMMITTED tree · tripwire
execution · reading the builder's own header as a blind-spot map. **CLEARED:** `restore_tree` against `create`
(genuinely fixed, incl. the following mutant and the created directory) · `gate_is_livegate` cannot be fooled by
prose · its word-boundary regex WOULD match a negated `&& !livegate` constraint — **latent, no such constraint
in the tree** · tree-wide rot state (one rot, no no-ops, no self-mutations) · A03 still **14** · the rename
destruction does not reach the object store, and `snapshot_dirty` still protects uncommitted work.
**NOT RUN, named:** `24SCRATCH-P1`'s cross-uid read (**TENTH** pass — a missing capability, not a to-do) · the
LIVE seal/SE twins and the sandbox enforcement arm · `gates/D0` under `--apply-live` · six of eight
`24TRIP-P11` parked LIVE entries · the true-OOM regime · **the four pass-49 and two pass-50 rows, deliberately**
— production Go is byte-identical since `111fcac7`, so each stands as filed · **`--apply-all`/`--apply-live`
against a rename-shaped mutant: `restore_tree` is shared by all paths so the destruction is EXPECTED there,
expected and NOT measured.**

**Process:** three rows carry `OPEN · REVIEWER lane` and one `OPEN · OPERATOR lane` — routing only; closure is
Dave's. Work was done in a disposable `/tmp/pv51` clone, restored to `572ebf26` and verified clean; every probe
unit, probe commit and mutation torn down. Live-tree execution was limited to `just gates` and `just tripwire`.

Detail: `AUDIT-FINDINGS-2026-07-30-PROVER51.md`.

## PROVER PASS 52 — `732d8385` (2026-07-30) — the refusal is real, and it is scoped one level below the loop that runs it

**Range `572ebf26..732d8385`** — the reviewer's `651c4521` (`G0.3e`/`f`/`g`) and the builder's r17. **Zero
production Go again**: the entire delta is `scripts/mutants.sh` (+340) and three new `gates/D0` gates, so this
pass is aimed at the instrument, which is where the round put its work.

**Round 17 built a genuine control and I could not break it.** `tree_sig` is a real fingerprint; the
two-observation design (porcelain for the index/worktree split, `git diff HEAD` for content) genuinely sees
what neither half sees alone — I confirmed the porcelain half catches a pure split change with byte-identical
content, which no content digest could see. `--no-renames` at all four dirty-set sites genuinely closes
24RUN-P4. **What I broke is the sentence around them:** *"both sweeps STOP rather than mutate on"*, and *"the
restore is total"*.

**`24RUN-P6` (HIGH): THE TREE-DAMAGE STOP IS SCOPED ONE LEVEL BELOW THE LOOP THAT RUNS THE SWEEP.** MEASURED
in a clean clone, damaged the way an ordinary operator does — ONE `git add` — over the justfile's own loop
body: `gates/D0` printed `STOPPED … THE WORKING TREE WAS NOT RESTORED` (rc 1), and `gates/L0/l01` then applied
its 3 mutants and printed `all gates … have a recorded mutant that still applies` (rc 0), as did `l02`. The
runner prints **"REFUSING TO MUTATE ANY FURTHER"** and six mutants later has mutated further. Three limbs:
(1) the stop never reaches `justfile:79-86`; (2) **the distinct code is collapsed on the only route used
tree-wide** — same trigger, `--verify-applies` exits **4**, `--verify-coverage` exits **1**, and `just
mutants` uses the latter, where 1 is what every normal pass already exits; (3) **the damaged unit emits
NOTHING to the census** — `grep -c MISSING` is **0** for the unit whose 40 gates went unjudged, identical to
the fully-covered units, so under this project's own *"MEASURE THE COVERAGE DELTA, NEVER THE EXIT CODE"* a
damaging round reports **no coverage regression at all**. `G0.3e/f/g` cannot see it: they invoke the runner on
ONE synthetic gatesdir — correct attribution discipline and exactly why they are blind.

**`24RUN-P7` (MED): THE RESTORE IS NOT TOTAL.** `git checkout <base> -- <path>` rewrites index AND worktree,
and `snapshot_dirty` records worktree CONTENT only — so the index state has no copy anywhere in the runner.
MEASURED: `MM f.txt` staged `"STAGED version"` → ` M f.txt` staged **`"HEAD content"`**, worktree returned
byte-for-byte. **And `rt_c` is every dirty tracked path, not the mutant's targets** — the mutant that
destroyed the staged `README.md` was `g01-break-run.sh`, payload `perl -pi -e … scripts/run.sh`, which never
touched it. **DETECTION IS NOT RESTORATION**; the assertion half of r17 is sound and is what let me find this.

**`24RUN-P8` (LOW):** `tree_sig`'s untracked carve-out rests on two reasons; the first (*"already refused as a
NO-OP one check earlier"*) is MEASURED FALSE for a mutant that also touches a tracked file — rc 0, clean
verdict, litter retained — and the second (the exam's own scratch units) is sound. The decision may stand; the
recorded reason should be the measured one.

**CLEARED:** `tree_sig` as a fingerprint · `--no-renames` at all four sites (24RUN-P4 genuinely closed) ·
`restore_tree`'s created-path arm against the snapshot · file→directory replacement and staged deletion (both
restore cleanly, not damage shapes) · **`apply_all`'s damage path — rc 8 → break → `MUTANT PASS ABORTED` →
exit 1, and `--apply-all`/`--apply-live` are NOT looped tree-wide anywhere, so 24RUN-P6 does not reach them** ·
damage arising inside `verify_coverage` (unreachable — `applies_cached` memoises and `verify_applies` sweeps
first) · the subshell-pipe restore loops (the sig check sits outside them and absorbs the consequence).
**TREE AT HEAD: `just gates` 52 ok / 1 FAIL, the FAIL being A03 with 14 ledger symbols — the builder's r17
claim reproduces exactly.**

**TRIPWIRES:** deterministic subsets GREEN (`just tripwire`); seal LIVE/SE twins, sandbox enforcement and the
`G13e` tier arm **unreachable-by-prover**, as for this loop's entire automated history. `gates/STORE` green
with **`24SEC-2` still live and load-bearing**. The standing staleness finding stands: tripwires 1 and 2 have
never been genuinely proven by any automated pass.

**PROBE CLASSES — NEW:** **take the round's headline sentence and ask at which LEVEL it is true** — the gap
between the level a control is WRITTEN at and the level it is INVOKED at is a whole class, and single-gatesdir
attribution discipline structurally cannot enter it · **ask what an error path emits to the CENSUS, not just
what it returns** — an early return before the reporting step is silence that reads as success · **trigger a
new control the way an ordinary operator would, not the way the finding that motivated it did** — a control
whose only measured trigger is the original exploit is a control measured once · **distinguish DETECTION from
REPAIR when a round claims both** · **read a justification's clauses separately and falsify each** ·
**two-arm exit-code table across routes to the same event**. **REPEATED:** synthetic one-gate/one-mutant unit ·
scratch-git-repo isolation of a single git primitive before reasoning about it · tree-wide `just gates` on a
committed tree · tripwire execution · the builder's own header and commit titles as a blind-spot map.
**NOT RUN, named:** `24SCRATCH-P1`'s cross-uid read (**ELEVENTH** pass — a missing capability, not a to-do) ·
the LIVE seal/SE twins, the sandbox arm, `gates/D0` under `--apply-live`, six of eight `24TRIP-P11` parked
entries, the true-OOM regime · the four pass-49 and two pass-50 rows and `24HOME-P1`/`24MUT-P8`,
**deliberately** — production Go is byte-identical since `111fcac7`, so each stands as filed · **§4b NOT owed**
(run in full at pass 51; the delta since is 340 lines of one shell script — next full §4b when a tier lands
or in ~2 passes) · a full tree-wide `just mutants` under a damage trigger — the three-unit measurement
establishes the loop's behaviour from the justfile's own loop body; **stated so the bound is visible.**

**Process:** three rows appended, all `OPEN · REVIEWER lane` — routing only; closure is Dave's. Work done in a
disposable `/tmp/pv52` clone plus two scratch git repos, all torn down and the clone verified clean at
`732d8385`. Live-tree execution limited to `just gates` and `just tripwire`.

Detail: `AUDIT-FINDINGS-2026-07-30-PROVER52.md`.

## PROVER PASS 53 — `b495aacb` (2026-07-31) — the coverage instrument reports per gate and decides per file

**Range `a0b6c698..b495aacb`** — the reviewer's r17 acceptance (nine mutants for the seven runner gates) and
the builder's `24RUN-P8` prose fix. **Zero production Go for the third pass running**: the only executable
delta is nine mutant scripts; `scripts/mutants.sh`'s change is comment-only.

**I did not re-run the round's evidence, and that was the point.** `REVIEW-r17-accept.md` is the most complete
acceptance this loop has produced — it re-read every failing line with `-v`, confirmed `H-r17-1` and made it
bigger, and found two errors in the reviewer's own gates. Re-measuring 49 RED would have been theatre. So this
pass went at the one thing the round structurally could not check: **its evidence is the runner's own output,
and the runner is what `gates/D0` exists to gate.** I ran my own census of the attribution relation — *which
mutant names which gate* — and it disagrees with the instrument.

**`24MUT-P10` (HIGH): eight gates have no mutant naming them and every one reads COVERED.** `:480` truncates
the coverage id at the FIRST underscore, so `g03_mutant_runner_test.go` → `g03`, `id_evidence` globs all
**fourteen** `g03*` mutants, all apply, and `:511` `continue`s — skipping the per-GATE route, the only rule
that asks whether a mutant NAMES the gate. MEASURED: `--verify-coverage gates/D0` → **RC=0, `all gates …
have a recorded mutant that still applies`**; same for `gates/L2.4`. The eight include **`TestG03c`** (the gate
`CONTRACT.md:123` credits with catching two of the reviewer's own restore bugs), **`TestG24f_Provenance
StaysAccurate`** (tripwire #3) and **`TestG12c_HonestJobRuns`** (tripwire #2's unit). Two of the eight are
`_control_` arms and may honestly be exempt — stated, not folded into the count. **The round's headline —
*"`gates/D0` is DONE … every gate has a recorded mutant that makes it red"* — is false for three gates, and the
reviewer's own §5 queues arms for two of them in the same document.** In one sentence: **the instrument
reports at test-function granularity and decides at file granularity**, which is why its output looks right.
**And the deferral that permitted it is falsified**: `H-r17-3` was accepted on *"it errs toward MISSING"* —
true for **rot** (fail-safe) and false for **absence** (fail-open); only one direction was enumerated.
Consequence: the tree-wide **33 MISSING** the standing instruction says to diff understates by eight.

**`24MUT-P11` (MED): one `-run` pattern, two gates, and only one can go red.** `:615` matches a `.gate`
pattern against a gate name as an UNANCHORED ERE. `gates/L2.3`'s single `g-l23p` mutant declares the bare
family prefix `TestG_L23p_`. MEASURED: under it one gate FAILS at `:155` and the other **PASSES** — green under
its only mutant, verbatim the runner's own definition of vacuous — while the runner prints `RED (gate
TestG_L23p_ caught it)` and `L23p` appears **zero** times in the coverage run. It cannot be otherwise: the
mutant's own over-application guards assert the arm the second gate observes is left standing. **Graded rather
than assumed** — I mutated the gate's actual subject and it RED at `:195`, so the gate is SOUND and merely
uncertified, which is why this is MED. The exam's central discriminator is computed at PATTERN granularity
while the claim is about a GATE.

**CLEARED:** the nine r17 mutants are correctly attributed (zero multi-match in `gates/D0`) · the bare-`g`
collapse `F-vc-1` is genuinely fixed and `gates/L2.3`'s nine MISSING are reported honestly · `restore_tree`/
`tree_sig` returned the tree byte-clean on every run I made · `24MUT-P11`'s gate resisted escalation to vacuous.

**TRIPWIRES:** deterministic subsets GREEN (`just tripwire`); seal LIVE/SE twins, sandbox enforcement and the
`G13e` tier arm **unreachable-by-prover**, as for this loop's entire automated history. `24TRIP-P8` visible
again in the run. `gates/STORE` green with **`24SEC-2` still open and load-bearing**. The standing staleness
finding stands. New this pass: two of the eight `24MUT-P10` gates sit on tripwire #2 and #3 units.

**§4b RUN, and it produced NO new row.** `docs/00` re-read from the file first; **my working summary had not
drifted**. `gates/D0` reaches `docs/00` §3 in two links through `docs/03` §3 — not drift. The allocation
question is already `24PLAN-P1`, which also carries the previous pass's self-caught FALSE drift row plus the
instrument that refutes it: count production-Go commits **per day**, never per audit window. My window figure
(33 commits, zero production Go) would have read as escalation; per day, **2026-07-31 is 0/5 against five
preceding days of 10/28, 16/45, 7/90, 15/126, 18/130** — a young day, indistinguishable from the start of any
of them. **`24PLAN-P1` stands exactly as filed; no escalation warranted.** Recorded because a guard that
silently prevents a false row leaves no trace that it worked.

**PROBE CLASSES — NEW:** **census the ATTRIBUTION relation, not just the counts, and diff it against the
instrument's own `MISSING` set** — agreement validates the census, divergence is the finding · **ask whether an
instrument's REPORTING granularity matches its DECIDING granularity** · **read a deferral's justification as a
DIRECTIONAL claim and test the direction its author did not enumerate** · **grade an uncertified gate by
mutating its subject** so severity is measured (it demoted my own row from HIGH to MED) · **read a mutant's
over-application guards as a map of what it CANNOT certify**. **REPEATED:** raw-string false-positive control
on any `^func Test` census · hand-apply and read the failing line with `-v` · committed-tree discipline ·
disposable clone · tripwire execution.
**NOT RUN, named:** the other six `24MUT-P10` gates were counted, **not graded for vacuity** — nobody has
looked · `24SCRATCH-P1`'s cross-uid read (**TWELFTH** pass — a missing capability, not a to-do) · the LIVE
seal/SE twins, sandbox arm, `G13e`, six of eight `24TRIP-P11` entries, `gates/D0` under `--apply-live` · the
`g13c` alternation (`livegate`) · the pass-49/50/52 rows, **deliberately** — production Go is byte-identical
since `111fcac7` · tree-wide `just gates`/`just mutants`, because the reviewer ran both at `26f09f51` and the
only commit since is comment-only.

**Process:** two rows appended, both `OPEN · REVIEWER lane` — routing only; closure is Dave's. No `gates/`
file, no product file and no existing row touched; `24PLAN-P1` deliberately left unchanged. `G0.9` executed
against the new root-level files: **PASS**. Work done in a disposable `/tmp/pv53` clone, verified clean at
`b495aacb` and removed.

Detail: `AUDIT-FINDINGS-2026-07-31-PROVER53.md`.

## PROVER PASS 54 — `7753bac9` (2026-07-31) — the fix landed on the route the ledger does not read

**Range `b495aacb..7753bac9`** — the reviewer's `G0.3i`/`G0.3j`/`G0.3k` and the builder's r19, which landed the
fixes for `24MUT-P10`, `24MUT-P11` and `24MUT-P6`. The whole executable delta is `scripts/mutants.sh`, three new
`gates/D0` files and one re-authored L2.3 mutant pair. **Zero production Go for the fourth pass running.**

**So this pass asked the one question a fix-round cannot ask itself: does the fix reach every route the defect
lives on?** Two of the three do. One does not — and the same granularity error is sitting one layer up, in the
tripwire index, where nobody has looked.

**`24MUT-P12` (MED): the `24MUT-P11` fix is correct and landed on the route the ledger does not read.** The
finding led with `:615` (the per-GATE rule's unanchored ERE, now `:690`); the fix landed at `:1266+` in
`apply_one` and `:690` is **untouched and still decides coverage**. `G0.3j:53-57` declines the coverage side
deliberately, on a composition argument — *"once the runner refuses to credit a gate it left green, the pattern
gets narrowed"*. **MEASURED, two routes, opposite verdicts, byte-identical input:** with pre-fix L2.3 restored and
committed, `--apply` prints `NOT CERTIFIED — TestG_L23p_ANeverMintedTagIsAbsentWithoutError … is VACUOUS`, and
`--verify-coverage gates/L2.3` prints nine MISSING and **RC=0 with that gate absent**. **One-byte control:**
exact gate name → 10 MISSING, gate listed; bare prefix `TestG_L23p_` → 9 MISSING, not listed. **Deleting
characters from a `.gate` file moves a gate out of the MISSING set.** The composition argument is a ritual, not a
mechanism: `justfile:74-86` is the only automated `mutants.sh` invocation and it runs `--verify-coverage` —
**no `just` target runs `--apply-all` at all** — and `--apply-all` DEFERS livegate mutants, so for a livegate unit
the link never closes. **REACH, my own `go/parser` census: 425 of 431 `.gate` patterns are exactly a gate name,
and exactly ONE tree-wide selects more than one gate — `g13c-refuse-all`, whose two gates are `//go:build
livegate` and for which it is the only evidence.** I graded this HIGH on the structure and **the census demoted
it to MED**; recorded because the opposite was available and would have been wrong.

**`24TRIP-P13` (MED): the tripwire index declares teeth per LINE, and a line selects up to six gates.** `G0.8`
enforces *"a bracketed [name] is the mutant that proves the line has teeth"* by checking that a named tooth
RESOLVES — resolution is a fact about a filename, redness is the property. Measured across the recipe with the
`--run` selectors resolved against the real gate set: **five §3 lines select 18 gates and name 3 teeth**;
twelve of those gates have a mutant of their own the index does not name. **The sharpest instance was created by
this round** — `justfile:394` still names `g-l23p-present-key-reads-absent` for a `--want 2` line, and
`b0c56b3d` narrowed that mutant precisely because it does not redden the second gate. **And the asymmetry is
`24MUT-P10`'s verbatim:** `teethSpecs` emits nothing for a line carrying neither `--teeth` nor a marker, so
`seal-persistent-loader-fails-closed` (2 gates, §3) is outside `G0.8` entirely — fail-safe for a named-but-missing
tooth, fail-OPEN for a tooth never named.

**CLEARED:** the `24MUT-P6` anchor fix verifies **372/372 names, zero disagreement**, against my own `go/parser`
oracle over all 156 gate files — no phantom, which is the direction a widening fails in · the baseline cache IS
keyed on the `-run` pattern, so the new PASS→FAIL comparison cannot be served a foreign transcript · the
transcript parser could be poisoned by a gate writing at column 0, and tree-wide the only `fmt.Print`/`os.Stdout`
in a gate test is one `testdata` fixture — **latent, not live** · the new `ngates == 0` carve-out is unreachable
in this tree (the one zero-gate file sits in a 15-file directory) · the split-declaration residual is real and
fail-open, **already routed as `H-r19-4`**, and no gate file in the tree contains one · `G0.3i`/`G0.3j`/`G0.3k`
independently **7/7 PASS at HEAD** before I filed against the unit.

**TRIPWIRES:** deterministic subset GREEN (`just tripwire`, 26 lines). Seal LIVE/SE twins **UNREACHABLE-THIS-ROUND
— the screen is locked, the SEP will not issue a key; 1 ran, 3 skipped of 4 declared, and a SKIP is not a pass.**
Sandbox enforcement, `G13e` and the LIVE arms unreachable-by-prover as for this loop's entire automated history.
`gates/STORE` green with **`24SEC-2` still open and load-bearing**. The standing staleness finding stands. New
this pass: **`g13c-refuse-all`, the tree's only multi-gate `.gate`, has never been executed by any pass**, so its
claim to redden both `TestG13a` and `TestG13c` is asserted and unmeasured.

**§4b NOT RUN, deliberately.** Pass 53 ran it one commit range ago, re-read `docs/00` from the file, found no
drift in its own summary and produced no row; the delta since is three gate files and one instrument change.
Re-running it here would measure the same thing twice inside one day — the error `24PLAN-P1`'s own instrument
corrects (**per DAY, not per context window**). Owed on the next pass following a production-Go change.

**PROBE CLASSES — NEW:** **ask which ROUTES a fix reaches, then check whether the route that REPORTS is one of
them** — diff the sites a finding NAMED against the sites the fix TOUCHED · **test a composition argument by
testing its FIRST LINK**; grep the justfile for whether the mechanism it leans on executes at all · **take the
fixed defect's SHAPE and search one layer up** — a fix at one site is a hypothesis about a class, and both
granularity errors were intact in the tripwire index · **resolve every `--run` selector in a declaration file
against the real gate set** and tabulate selected-vs-declared, turning a prose index into a coverage matrix ·
**two routes, one input, diff the verdicts** — disagreement is the finding and needs no theory.
**REPEATED:** independent `go/parser` oracle rather than the instrument under audit · reproduce PRE-FIX code as a
control arm · one-byte control to pin a verdict to a single cause · committed-tree discipline · disposable clone ·
tripwire execution · grade by MEASURING reach, and record it when that demotes your own row.
**NOT RUN, named:** `--apply-all` tree-wide · **the `apply_one` panic/abort direction** — the new rule takes
positive evidence on both sides, so a mutation aborting the binary after gate A fails leaves gate B unmeasured
and silently credited; reachable only through a multi-select pattern, so it composes with a population of one,
and that one is livegate · the other four multi-gate tripwire lines were counted, **not graded** · `24SCRATCH-P1`'s
cross-uid read (**THIRTEENTH** pass — a missing capability, not a to-do) · the LIVE seal/SE twins, sandbox arm,
`G13e`, six of eight `24TRIP-P11` entries, `gates/D0` under `--apply-live`, the `g13c` alternation · the
pass-49/50/52 rows, **deliberately** — production Go is byte-identical since `111fcac7`.

**Process:** two rows appended, both `OPEN · REVIEWER lane` — routing only; closure is Dave's. No `gates/` file,
no product file and no existing row touched. Work done in a disposable `/tmp/pv54` clone, verified clean at
`7753bac9` and removed.

Detail: `AUDIT-FINDINGS-2026-07-31-PROVER54.md`.

---

## PROVER pass 55 — `0fd08013` — the directory the tree-wide walk does not walk

**One row appended: `24MUT-P13` (MED), `OPEN · REVIEWER lane`.**

The delta since pass 54 (`7753bac9`) is entirely gate-lane — nine mutants, two gate test files, four reports.
Measured: **50 commits since `111fcac7` with zero changes to any non-gate `.go` file.** So this pass went at
the instrument's own premises rather than at the product.

**`24MUT-P13`:** `just mutants` discovers directories with `find gates -name 'g*_*.go'`. An independent
`go/parser` oracle finds **383 gates in 56 directories**; the walk resolves to **54**; excluding
`gates/D0/testdata/observer` (inert to the Go tool) the gate-bearing set is **55**. **Exactly one orphan —
`gates/antipattern`**, whose five gates (A01, A02, **A03**, A04, A05) live in `antipattern_test.go` and
`helpers_test.go` and match neither glob. A completed tree-wide `just mutants` (RC=1, 39 MISSING, 53 rot-sweep
lines, 0 refusals) contains the string `antipattern` **zero times** — not covered, not MISSING, not refused.
By hand the unit works fine: `--verify-applies` RC=0, `--apply` on its one mutant RED. Only
`--verify-coverage` refuses, with the measurably false line *"There are no gate files anywhere beneath it
either, so there is nothing here to certify."*

**Demoted twice, by measurement, and both recorded.** Planted violations red A01/A02/A05 (`Built bool`; an
exported constant predicate; a stray `.py` in `core/`) — all three **SOUND**; and their missing mutants are
already declared in the tripwire index under `24MUT-P3`'s `NO RUNNABLE MUTANT` marker. What survives is a
**rot channel with no observer on a §3 tripwire tooth**: `a04-fake-control-in-script` is the declared teeth of
`no-fake-controls (A04)`, and `just tripwire` checks the gate EXECUTED, `G0.8` checks the tooth RESOLVES
(`24TRIP-P13` verbatim), and `--verify-applies` — the only check that asks whether a mutation still lands —
never runs here. This unit's recorded failure mode is *"a fake control regressed SILENTLY for 9 commits"*
behind A03's permanent red.

**The structural reason:** `enumerable_or_refuse`'s header justifies the walk with a measurement — *"measured
before it was written rather than reasoned … 54 directories … every one of them holds at least one
`g*_test.go`"* — **which verifies every WALKED directory is judgeable and never asks whether every GATE
directory is walked.** `24MUT-P10`'s asymmetry one layer out: fail-safe for walked-but-unenumerable,
**fail-OPEN for never-walked**, with the whole `H-p10-3`/`H-r11-3` refusal apparatus downstream of the walk.
Three definitions of "gate file" coexist unheld against each other. `gates/L2.4` and `gates/compute` declare
this exemption in-file; `gates/antipattern` declares none — the shape in the walk since `ca2e0d55`
(2026-07-23), **the commit that closed `21-F2`/`23-F3` as "widen mutant coverage tree-wide"**, over a unit
created six days earlier.

**§3 TRIPWIRES EXECUTED, `TRIPWIRE_RC=0`, deterministic subset GREEN.** No-unauthenticated-file-read GREEN
(`gstorei-revert-traversal-guard`); append-only GREEN both surface and EFFECT; provenance-never-launders GREEN
on the deterministic half; seal-fails-closed GREEN on the persistent family, **ephemeral twins
UNREACHABLE-THIS-ROUND — screen-locked SEP, 1 ran / 3 skipped, and the target says so rather than counting it**.
**Sandbox-denies-network remains UNREACHABLE-BY-PROVER for many consecutive passes** — a load-bearing property
no automated pass can see.

**CLEARED:** `testdata/observer` fixtures · both declared-exempt `live_only_test.go` markers · no other
enumeration divergence tree-wide · the nine new mutants (zero rot, MISSING 39 reproduces r20 exactly) ·
**`apply_one`'s new certification block on the empty/absent-transcript direction** — the `ran -eq 0` backstop,
the `base_green` refusal and the all-skipped branch between them leave no path where an empty transcript
silently credits a gate. The r19 fix is sound on the direction probed.

**§4b NOT RUN, deliberately.** Pass 53 ran it and produced no row; 54 and 55 fall on the same DAY and the delta
is gate-lane only — re-running would measure the same thing three times inside one day, the error `24PLAN-P1`
corrects (**per DAY, not per context window**). Owed on the next pass following a production-Go change. Recorded
as an observation for whoever runs it, **not filed as a row**: 50 commits since `111fcac7` with no non-gate
`.go` change — every round in that span went into the exam and its instrument. Equally consistent with "the
instrument needed hardening" and with drift; it belongs in front of the frozen `docs/00`, not a compressed
summary.

**PROBE CLASSES — NEW:** **census the instrument's POPULATION, not its verdicts** — build an independent oracle
for *what is a gate*, derive the directories holding one, diff against what the target actually walks · **read a
guard's own justifying measurement and check which direction it runs** — "measured, not reasoned" is not a
measurement of the complement · **diff two globs that name the same population** (three definitions of "gate
file" in one instrument) · **grade an orphaned unit by PLANTING REAL VIOLATIONS** rather than assuming its gates
rotted in the dark · **use a DECLARED EXEMPTION as the control** — the units that meant it said so, which is
what proves the orphan is oversight rather than policy.
**REPEATED:** independent `go/parser` oracle rather than the instrument under audit · disposable clone at a
committed HEAD · tripwire execution · grade by MEASURING reach and record it when that demotes the row ·
tree-wide census before claiming a class.
**NOT RUN, named:** `--apply-all` tree-wide · the `apply_one` **abort-mid-selection** direction (the
empty-transcript direction is now CLEARED; abort needs a multi-select pattern and the only one is livegate
`g13c`) · the other four multi-gate tripwire lines, counted not graded · `24SCRATCH-P1`'s cross-uid step
(**FOURTEENTH** pass — a missing capability, not a to-do) · the LIVE sandbox arm, `G13e`, the ephemeral seal
twins, six of eight `24TRIP-P11` entries, `gates/D0` under `--apply-live`, the `g13c` alternation · the
pass-49/50/52 rows, **deliberately** — production Go byte-identical since `111fcac7`, re-measured this pass.

**Process:** one row appended, `OPEN · REVIEWER lane` — routing only; closure is Dave's. No `gates/` file, no
product file and no existing row touched. Work done in disposable `/tmp/pv55` and `/tmp/pv55-probe` clones,
both verified against the committed HEAD and removed.

Detail: `AUDIT-FINDINGS-2026-07-31-PROVER55.md`.

## PROVER PASS 56 — `a14d9f19` (2026-07-31) — the guard and the line it guards read the pattern differently

**Delta since the last prover base (`0fd08013`), measured:** ten files, two of them executable —
`gates/D0/g03m_coverage_names_the_gate_test.go` (new) and `scripts/mutants.sh` (+178, the `24MUT-P12`
pre-pass). `git diff 111fcac7 HEAD -- '*.go' ':(exclude)gates/*'` is **EMPTY across 57 commits** — production
Go byte-identical again, so this was an instrument pass on the fix and the gate that authorised it.

**TWO ROWS APPENDED, both `OPEN · REVIEWER lane`, both demoted from their structural grade by census.**

**`24MUT-P14` (MED)** — the r21 fix guarded *beside* the deciding line, correctly, and unified the regex
ENGINE across the two; it did not unify the **decomposition**. The pre-pass splits top-level `|` first then
takes each alternative's first `/`-segment; `:868` takes the first `/`-segment of the whole pattern. Measured
in a hand-rebuilt copy of G0.3m's own harness, with both its control arms reproduced GREEN first: a `.gate` of
`A/whole|B` with one mutant reddening both — **arm 3's `|` written on arm 2's `/`, the intersection of two
green controls** — gives `--verify-coverage` **`MISSING … B`, RC=1** while `--apply` says **RED, certified**;
**swap the two alternatives and the same declaration reads covered, RC=0.** The other direction needs no
alternation: a `.gate` naming a subtest that does not exist reads **covered** on `--verify-coverage` AND on
`--verify-applies`, while `--apply` says **`the gate is VACUOUS`** — `24MUT-P12`'s own channel, still open
through the `/` segment. **`go test` is the oracle and it agrees with the pre-pass, not with the line that
decides** (seven `-run` patterns executed; `ZZZNOSUCH/whole|B` runs B, `A/nosuchsub` runs A and PASSES).
Reach: 441 `.gate` files, 13 with `/`, exactly 1 with `|`, and the sets do not intersect — **0 live
instances**, but arm A is the shape the fix's own new diagnostic instructs a reviewer to write.

**`24RUN-P9` (LOW)** — `coverage_and_rot` states the rule (*"a caller that cannot tell a refusal from a
finding will eventually be written to tolerate one of them"*) and enforces it only for the refusal it owns.
Measured: `--verify-coverage <absent dir>` → **RC=2**; `--verify-coverage` over a unit with one unscannable
gate file prints `REFUSING to judge this unit's coverage` and returns **RC=1**. So `just mutants` counts it as
`fail`, its "could not JUDGE" block cannot fire for this class, and — the `24RUN-P6` channel again — the
refused unit's gates leave the `MISSING` set silently while the exit code stays 1. Latent (0 refusals tree-wide
at HEAD).

**§3 TRIPWIRES — `just tripwire` EXIT=0, 25 observations, every deterministic line EXECUTED and green**:
no-unauthenticated-file-read, append-only surface AND effect, tamper-evident DDL (5/5), both reopen carries,
provenance-never-launders, sandbox READ containment, the shipped seal family. **UNREACHABLE-THIS-ROUND — the
ephemeral seal twins, 1 ran / 3 skipped of 4 declared, screen-locked SEP**, and the target says so rather than
counting it. **Sandbox-denies-NETWORK by enforcement remains UNREACHABLE-BY-PROVER for many consecutive
passes** — a load-bearing §3 property no automated pass on this host can see. Exam state re-measured
independently rather than inherited: **42 MISSING across 11 lines, 0 ROTTED, 0 refusals, exit 1** — reproduces
r21 and the reviewer exactly.

**CLEARED:** **`top_alternatives` — the new awk parser is clean.** All ten inputs its header claims survive,
plus fourteen adversarial ones it does not list (`A||B`, `A[B|C`, `A(B|C`, `A\\|B` → correctly `<A\\> <B>`,
`A[]]|B`, `A[^]]|B`, `[|]`, `A(|)B|C`, …) — bracket expressions, the `[]…]`/`[^]…]` literal-`]` forms and
POSIX `[: :]` classes all correct. **The defect is not in that function; it is that the deciding line does not
use it.** Also cleared: the pre-pass fires zero times tree-wide as predicted · the incomplete-union direction
is verdict-safe (the per-gate `return 2` really does precede any verdict — what it costs is §2's exit code,
not a wrong answer) · all 13 `Top/subtest` patterns still resolve, **including the table-driven one a
literal-only oracle mis-flags** (recorded so the next pass does not re-file it) · G0.3m arms 2 and 3 reproduce
green in a hand-rebuilt harness, so its controls are real controls.

**§4b NOT RUN, deliberately.** Passes 53–56 all fall on 2026-07-31 and the delta is instrument-only; re-running
would measure the same thing four times in one day, the error `24PLAN-P1` corrects (**per DAY, not per context
window**). Owed on the next pass following a production-Go change. Observation for whoever runs it, **not filed
as a row**: production Go byte-identical across **57** commits (was 50 at pass 55) — equally consistent with
"the instrument needed hardening" and with drift, and it belongs in front of the frozen `docs/00`, not a
compressed summary.

**PROBE CLASSES — NEW:** **two parsers of one string — diff the DECOMPOSITIONS, not just the engines** (when a
fix adds a guard *beside* the line it guards, they are two answers to one question) · **intersect two green
control arms** — an arm for X and an arm for Y do not prove X∧Y · **use the real tool as the oracle for a model
of the real tool** (`${p%%/*}` is a model of `go test -run`; seven discriminating `-run` invocations settled
which competing model is right, and it was the one that does not decide) · **probe the remedy the new error
message prescribes** — a diagnostic that tells the operator what to write is a specification · **grade a fix by
what its authorising RULING put out of scope** (`H-r20-2` gave three reasons; the third was a testable claim
about `-run` semantics) · **trace both refusal paths out of a function and compare the code each ARRIVES as.**
**REPEATED:** disposable clone at a committed HEAD · rebuild the gate's own harness by hand and reproduce its
controls before trusting it · own census, never the instrument under audit · adversarial sweep of a new parser
against inputs its header omits · tripwires and the tree-wide census executed, not inherited · grade by
MEASURING reach and record it when that demotes the row (both rows demoted) · record what could not be broken.
**NOT RUN, named:** `--apply-all` tree-wide · the `apply_one` abort-mid-selection direction · **the `g13c`
alternation on hardware — and §1 raises its stake: it is the tree's one multi-gate pattern and the only
covering evidence its two gates have** · `24SCRATCH-P1`'s cross-uid step (**FIFTEENTH** pass — a missing
capability, not a to-do) · the LIVE sandbox arm, `G13e`, the ephemeral seal twins, six of eight `24TRIP-P11`
entries, `gates/D0` under `--apply-live` · the pass-49/50/52 product rows and every other product-lane probe,
**deliberately** — production Go byte-identical across 57 commits, re-measured this pass.

**Process:** two rows appended, `OPEN · REVIEWER lane` — routing only; closure is Dave's. No `gates/` file, no
product file and no existing row touched. Work done in disposable `/tmp/pv56` and `/tmp/pv56probe`, both
verified against the committed HEAD.

Detail: `AUDIT-FINDINGS-2026-07-31-PROVER56.md`.

## PROVER PASS 58 — `980c75c9` (2026-07-31) — the guard that cannot be reached, and the residual that was named but never routed

**Delta since the last prover base (`5d897768`), measured:** three commits, seven files —
`79f0a5d9` (reviewer gates `24SEC-2`: G-STOREk + G-STOREl, both RED at HEAD), `fe032745` (reviewer round 20),
`980c75c9` (builder builds it). **This is the first production-Go change since `111fcac7`, 66 commits and
five prover passes ago** — the trigger `24PLAN-P2` named. The subject is `24SEC-2`, the HIGH row this prover
filed at pass 49, and it sits directly on §3 tripwire 5, so the whole pass went to falsifying the fix by
execution.

**THE FIRST FINDING IS A NEGATIVE ONE AND IT IS THE ONE THAT MATTERS: `24SEC-2` IS CLOSED.** I re-ran my own
pass-49 exploit against the fix through the shipped entry point — real `OllamaStore`, manifest naming a
traversing layer digest, pin set to the manifest's own hash so step (1) passes and the blob loop is REACHED.
`Resolve` and `VerifyArtefact` both refuse at `loadManifest` (*"is not hex"*), **`Available=false`, the canary's
sha256 `9d4f7b39…` is NOT disclosed, and the canary is intact.** Anti-vacuity in the same run: a genuine
artefact still resolves, is available and verifies. The read primitive and the content oracle are gone on that
route. **Unclaimed bonus, measured:** the shape rule incidentally closed a never-filed defect — pre-fix, a layer
digest of `""` derived **the blobs directory itself** (stat `size=64`), so `Available` returned **TRUE** on the
strength of that directory's own stat.

**TWO ROWS APPENDED, both `OPEN · REVIEWER lane`, both MED, and both about what the EXAM can see rather than
about what the code does.**

**`24SEC-4` (MED)** — the containment half of the fix is **unreachable behind the shape half**, and deleting it
is invisible tree-wide. Exhaustive sweep over every 1–3-token concatenation of a 24-token adversarial alphabet
(`.` `..` `/` `\` `:` NUL `%` `..%2f` newline tab non-ASCII): **shape-ACCEPTED=88, containment-REFUSED=0,
escapers=[]** — provable as well as observed, since a shape-valid digest yields a single path element with no
separator and no dot. **Two-arm control, same clone, same commit, mutation = delete the four-line `HasPrefix`
refusal and nothing else: baseline `just gates` 52 ok / 1 FAIL, A03 = 14, 0 SKIPs; containment-DELETED,
IDENTICAL on every figure.** The reviewer anticipated a *ceiling* (*"no single-guard mutant reds it"*) — **but
that presumes the two guards are SYMMETRIC, and measured they are not: shape strictly DOMINATES containment, so
this is one live guard plus dead code, not defence-in-depth-with-a-ceiling.** The guard the CONTRACT says
*"holds even if a future format widens digest syntax"* is exactly the guard no gate can tell is present — and
`G-STOREl`'s header records the shape rule as *deliberately* not frozen on length/case/algorithm, making that
widening likelier than not. The tree's own voice already condemns this (`core/artefact/open.go:44-47`:
*"an unreachable defence written in the same commit as the fix for a defect that WAS an unreachable defence"*),
as does pass 45's `24COST-P5`/`-P6`. Fix property: **the exam must be able to distinguish "containment present"
from "containment absent"** — either make it observable (and the reviewer must resolve the tension that the
derivation is unexported while `24ZERO-P2`/`-P3` says a unit's own exam cannot see its own fix property — I
deliberately do not resolve it), or record the ceiling honestly, stop claiming the gate owns containment, and
mark the absent containment-only mutant KNOWN-VACUOUS with its justification rather than silently missing.

**`24SEC-3` (MED)** — the **symlink residual is real, MEASURED, and in no queue.** The reviewer *declared* it
honestly at `gates/STORE/CONTRACT.md:164` residual (a); this row does not dispute the declaration, it disputes
**where it lives**. Census: **0 rows in `OPEN-FINDINGS.md`** (whose own header says it is *"the only audit
artefact the reviewer reads"*) and **0 mentions in the published queue `REVIEW-r22-accept.md` §8** — it exists
only in three unit-local artefacts, none read as a work queue. **An acknowledged security residual that is in no
queue waits for nothing.** Measured with a **perfectly well-formed** digest (`sha256:`+`ab`×32) and
`blobs/sha256-abab…` symlinked to a canary outside the root: **`Available=true`**; `VerifyArtefact` refuses
**while DISCLOSING the canary's sha256 `8edc7c06…`**; and with the manifest stating the target's true hash,
**`VerifyArtefact` returned `<nil>` — the load-time act reported SUCCESS for an artefact whose bytes were never
under the root.** **The sharpest of the three: `G-STOREk`'s own central assertion — that a refusal must not
carry the canary's sha256, because *"failing closed after reading is not the property"* — is TRUE on the route
the gate tests and FALSE on the route beside it, in the same function, at the same reach.** Provenance is NOT
laundered (bytes still hash to the manifest, manifest still hashes to the pin), so tripwire 3 is intact; the
broken property is containment, not attestation. **Graded MED and not HIGH on measured reach, which demotes it
against my own `24SEC-2`:** that row was additionally reachable with NO adversary on the box via a hostile
manifest in the provisioning window — **a registry can put any string in a `digest` field, but it cannot make
the client create a symlink.**

**CLEARED — seven items recorded so the next prover does not re-run them blind:** every form of the `24SEC-2`
traversal · escaping the shape rule (88 accepted, 0 escaped) · `Available` over a non-regular blob (a
**directory** gives `Available=true`, size 96 — `Available` never asks entry type — but `VerifyArtefact`
refuses, and **both production wirings are `router.NewVerifying`** (`compute_prod.go:56`, `verbs_prod.go:63`)
so §2.3 step 2 always runs; a **fifo** gives `Available=false` and does not hang, `24COST-P7`'s fix holds) ·
uppercase hex (accepted by shape, resolves on this case-insensitive FS, refused by the lowercase-only
comparison — fail-closed DoS against one's own artefact) · multiple `:` · the two gate-side private copies of
the derivation (`bounded-read`, `loadverify` — they agree with production for every shape-valid digest and a
divergence would RED loudly) · provenance laundering via the symlink route.

**TRIPWIRES:** full deterministic exam run **twice** in the clone at the committed HEAD — **52 ok / 1 FAIL**
(A03 = 14, the expected committed-RED ledger), **`-v` SKIP sweep: 0 skips in either arm**, so the standing
"a SKIP reads `ok`" gotcha does not bite. 1 seal (executed, LIVE twins unreachable) · **2 sandbox network
denial (PARTIAL — the enforcement arm is `livegate` and remains unreachable-by-prover; the standing staleness
finding, repeated not re-filed)** · 3 provenance (executed, plus probed directly at the symlink arm) ·
4 append-only (executed) · **5 no unauthenticated file read (executed, this pass is its deepest probe in the
tree's history — `24SEC-2` closed, BUT `24SEC-3` shows the same primitive surviving one resolution step over,
so tripwire 5 is NARROWER THAN IT READS until the symlink route is closed).**

**PROBE CLASSES — NEW:** **exhaustively search for an input that reaches guard B past guard A** (the
reachability question asked as a measurement, not an argument — this is what turned "defence in depth" into
"one live guard plus dead code") · **delete guard B alone and diff the WHOLE exam, two arms** — the finding is
the IDENTITY of the two figures, not either figure · **grade a DECLARED residual by executing it, then census
which QUEUE it is in** — a declaration in a unit's CONTRACT is honest and is not routing · **test a gate's own
central assertion on the OTHER route into its subject** · **ask what a fix incidentally closed.**
**REPEATED:** disposable clone at a committed HEAD · **reproduce my own prior exploit against the fix before
judging it** · anti-vacuity control in the same run · seam probe (`Available` × `VerifyArtefact` × the router's
wiring) · entry-type and link-kind variation · name-vs-object containment · tripwires executed not inherited ·
`-v` skip sweep · **grade by MEASURING reach and record it when that demotes my own row** · record what could
not be broken.
**NOT RUN, named:** `just mutants` / the `MISSING` census, **deliberately** — no `gates/STORE/mutants/` file was
added and the two new gates have no mutants yet by the reviewer's own declared owe, so a census would measure
the instrument rather than the delta · the `gstorek`/`gstorel` mutants themselves (**not written yet — my claim
about their attribution is a PREDICTION from the reviewer's declared plan, flagged as such in the row, and is
owed a measurement the round they land**) · the LIVE arms of tripwires 1 and 2 · `24SCRATCH-P1`'s cross-uid step
(**SIXTEENTH** consecutive pass — a missing capability, not a to-do) · **the §4b intent pass, deferred on
`24PLAN-P1`'s per-DAY rule but NO LONGER DEFERRABLE ON THAT GROUND: `24PLAN-P2` made "no production Go in 66
commits" the reason to wait, and this pass is the first production-Go change since — the full §4b adjudication
is OWED next pass.**

**Process note, factual, not a fix:** prover pass 57 wrote `AUDIT-FINDINGS-2026-07-31-PROVER57.md` and two
committed rows but **no `AUDIT-LOG.md` entry** — this log jumps 56 → 58. Recorded so the gap is visible rather
than read as a pass that did not run.

**Process:** two rows appended, `OPEN · REVIEWER lane` — routing only; closure is Dave's. No `gates/` file, no
product file and no existing row touched. Work done in disposable `/tmp/pv58`, verified against the committed
HEAD `980c75c9`, tree confirmed clean after every mutation arm.

Detail: `AUDIT-FINDINGS-2026-07-31-PROVER58.md`.

---

## PROVER PASS 59 — `04c33534` (2026-07-31) — the fix's own criterion selects a site the fix did not reach, and containment is still lexical

**Delta since the last prover base (`980c75c9`), measured:** four commits touching code —
`a2be281a`/`38c86070`/`00128226`/`2e11c03f` (the reviewer's `24SEC-2` acceptance, `G-STOREl`'s empty-digest
arm, `G-STOREm`, and `G-STOREn` authored gate-first RED), then `6b1085f4`/`04c33534` (the builder builds
`24SEC-3`, `G-STOREn` green). Nineteen files, 801 lines of non-doc change. **This is the second consecutive
production-Go round, and `24PLAN-P2` made the §4b intent pass OWED on exactly this trigger — it is run, in
full, in §5 of the detail file.**

**FIRST, THE NEGATIVE FINDINGS, BECAUSE THEY ARE WHAT THE ROUND WAS FOR.** `24SEC-3` is closed on the route
it was filed for: my pass-58 exploit re-run through the shipped entry point gives `Available=false`, an ELOOP
refusal **at the open** so nothing is read, no canary digest in the refusal, canary intact — and the relative
form of the same link (`../../OUTSIDE/…`, which `G-STOREn`'s fixture does not plant) is refused identically.
**And `G-STOREn`'s two guards are SYMMETRIC, which is the question that became `24SEC-4` one pass ago asked
again and answered the other way:** reverting `Available` to `os.Stat` alone reds it at `:147`/`:171`;
reverting `verifyBlob` to `OpenRegular` alone reds it at `:156`/`:174`; each half is independently observed,
on its own assertion lines, for its own reason. **Recommendation offered because the measurement is already
in hand: the mutant the reviewer owes should be TWO, one per half** — a single mutant reverting both would
red and attribute to neither.

**TWO ROWS APPENDED, both `OPEN · REVIEWER lane`, both MED, and both are the same law at two sites: *a fix at
one site is a hypothesis about a CLASS*, with the class drawn one function too narrow.**

**`24SEC-5` (MED)** — **`ollama_store.go` derives exactly TWO filesystem paths and `24SEC-3` taught one of
them to resolve the OBJECT instead of the NAME.** `OpenRegularNoFollow`'s own comment states its criterion —
*"an artefact whose NAME the appliance derived itself"* — and `manifestPath` satisfies it (the operator names
a TAG; the appliance names the FILE, defaulting registry and namespace itself). It did not get the flag.
**Measured through the shipped entry points, four arms:** an **exact-size oracle with no precondition at all
on the target** (*"it claims **3000017** bytes and this read is bounded at 1048576"* — `24COST-P2`'s bound
refusal working as designed and reporting what it refused); a **first-byte** oracle (`invalid character 'O'`
— the canary begins `OPERATOR-SECRET…`) with an **existence** oracle beside it; `Available==true`,
`Resolve()` returning the outside file's own sha256, and `Open()` returning **240 bytes byte-identical** to
it; and **`VerifyArtefact` returning `<nil>`** — `G-STOREn` arm 2 verbatim, one element over, over the
**manifest**, which is the Merkle root the whole §2.3 chain hangs from. **Censused tree-wide: no fixture
anywhere in `gates/` varies the link kind of an Ollama MANIFEST**, so the owed `G-STOREn` mutant cannot see
it either. Stated precisely and not overclaimed: `Open` is the production seam but the router hashes its
bytes, so that arm is a read primitive at the API boundary, not operator-visible exfiltration; the size and
first-byte arms are the operator-visible ones.

**`24SEC-6` (MED)** — **the ANCESTOR axis: `H-24SEC-3-2`, executed.** The builder declared this honestly and
this row does not dispute the declaration; it adds the measurement, the fact that **`G-STOREn`'s own two arms
both invert on this route**, and a green gate in this tree that dissolves the stated reason for declining it.
With `<root>/blobs` replaced by a symlink and **ordinary regular-file blobs throughout** — so `Lstat`+
`IsRegular` and `O_NOFOLLOW` are both **satisfied**, not bypassed — `Available==true`,
`VerifyArtefact==<nil>`, and the mismatched arm **discloses the out-of-root file's sha256**. The **swap** arm
is the same store object after it had already answered correctly: one `mv` plus one `ln -s`, no race window,
because `blobPath` re-derives `filepath.Join(s.root,"blobs")` on every call and nothing is pinned.
**`H-24SEC-3-2`'s reason (b) — *"it would refuse an operator's legitimately symlinked `~/.ollama/models`"* —
is answered by `G-STG-v`, green in this tree, which is BUILT out of that exact objection**
(*"what obligation 15 asks about is the directory the appliance was POINTED AT — everything above it is the
operator's own configuration"*): `<root>` is operator-pointed and stays admissible, `<root>/blobs` is
appliance-derived and is the refusable case. Caveat recorded because I did not measure it: `pinnedDirOpenFlags`
one unit over is `O_NOFOLLOW|O_DIRECTORY`, which would refuse a symlinked `blobs` outright rather than
resolve-once-then-pin, and that choice is the reviewer's.

**CLEARED, with the measurement, so the next prover does not re-run them blind:** C1 the relative-symlink
blob · C2 `G-STOREn` guard symmetry (above) · **C3 `H-24SEC-3-6`'s `!unix` claim — `GOOS=windows go build
./core/artefact/ ./services/inference/` builds clean and `noFollowOpenFlag = 0`, so the presence half holds
and the content oracle is the half that does not, exactly as the builder wrote; the statement is accurate and
it is a hole with a name** · C4 `24SEC-3` against the exploit that produced it. **Measured and NOT filed:** a
hard link at a well-formed blob path with its source outside the store gives `Available=true`/`Verify=nil` —
`G-STOREn`'s header rules this deliberately, in both directions, with the reason, and I am not re-litigating
it.

**TRIPWIRES:** full deterministic exam run **three times** in the clone at the committed HEAD.
**Run 2, quiescent box: 52 ok / 1 FAIL, A03 = 14 — byte-for-byte the builder's and reviewer's baseline, and
`OpenRegularNoFollow` is NOT among the 14 (it has a production caller).**

**`-v` SKIP SWEEP (run 3, the standing `24MUT-P7` gotcha — `just gates` counts a SKIP as `ok`): 52 ok / 1
FAIL and FIVE skips, all five identified, none of them masking a deterministic property.** Three are the LIVE
twins of tripwire 1 — `TestG_L23b_SESealRoundTrip`, `TestG_L23c_TamperFailsClosed`, `TestG_L23d_CryptoShred`,
all *"SE unavailable (unsigned/unentitled/non-Apple-Silicon)"* — which is the condition this log has recorded
as unreachable for many passes; two are livegate marker tests (`TestL24IsLiveOnly`, `TestComputeIsLiveOnly`),
skipping by design. **The deterministic arms of tripwire 1 DID execute and PASS in the same run** —
`TestG_L23e_ZeroizeCanaryScan` (*"canary written, zeroized, whole-volume scan = ZERO plaintext hits"*) and
`TestG_L23f_RealStoreSealedNoPlaintext` against the REAL knowledge store on a mounted volume — so the clone
was **not** blind to the hdiutil-dependent gates this pass. **DISCREPANCY RECORDED, NOT ADJUDICATED:** pass 58
reported *"0 skips in either arm"* at `980c75c9`, and none of these five files changed between that HEAD and
this one, so one of the two sweeps did not see what the other did. Flagged for the next pass rather than
resolved here; the figure above is what I measured.

1 seal (deterministic arms executed and green, above; LIVE twins
unreachable, the SEP will not issue a key on this host) · **2 sandbox network denial (PARTIAL — the
enforcement arm is `livegate` and remains unreachable-by-prover; standing, repeated not re-filed)** ·
3 provenance (executed, **and probed directly on all three of this pass's routes — on every one the bytes
still hash to what the manifest states and the manifest still hashes to the pin; containment broke,
attestation did not**) · 4 append-only (executed) · **5 no unauthenticated file read (executed; second
consecutive pass to narrow it. Stated precisely: NEITHER new route is reachable from the loopback API by an
unauthenticated caller — both need a symlink planted inside the store — so tripwire 5 AS WORDED is intact.
What is narrower than it reads is the containment property underneath it.)**

**AN EXAM OBSERVATION, RECORDED NOT FILED, because one flake is not a finding.** Run 1 was taken while I was
running greps, `git log` loops and a cross-compile on the same box, and it reported **51 ok / 2 FAIL** — the
extra failure `gates/zeroize-staging` `G-STG-w`, on its own FIXTURE SELF-CHECK: *"no attempt of 150 was
ADMITTED — every call refused at the directory check and the destroying open was never reached … A run in
which the destruction never ran cannot certify how it resolves."* Re-run in isolation **3/3 ok**; run 2 on a
quiescent box **52 ok / 1 FAIL**. So: `G-STG-w` is load-sensitive, and **it fails LOUD rather than green when
its race does not get admitted, which is the correct design and worth saying plainly.** The reason it is
worth a line at all is the second-order risk: a FAIL that clears on re-run trains the loop to re-run until
green, and that habit would also clear a real regression. Four observations, one failure, all under a
condition I created.

**PROBE CLASSES — NEW:** **apply the FIX'S OWN STATED CRITERION as a census over the file it landed in** (the
comment defines *who it is for*; enumerate every site that satisfies the definition and diff against the
sites that got it — this produced `24SEC-5` and needed no imagination, only reading the fix's words as a
specification) · **count the DERIVATIONS in the unit, not the call sites of the fix** · **hold the FINAL
component constant and vary an ANCESTOR** (imported wholesale from `gates/zeroize-staging`'s own diagnostic:
any unit whose containment is a final-component check has this arm unwritten) · **read a DECLINED residual's
stated REASON and test the REASON against the tree's own precedents** — not the residual, the reason ·
**pre-measure the mutant the reviewer OWES as a symmetry question**, two arms, one per half of the fix, so
its shape is decided by measurement · **cross-compile to verify a declared `!unix` hole** rather than
inheriting the declaration.
**REPEATED:** disposable `git clone` at a committed HEAD, tree verified clean after every mutation arm ·
**reproduce my own prior exploit against the fix before judging it** · anti-vacuity control in the same run ·
seam probe across the two acts and the production wiring in `cmd/scd` · entry-type and link-kind variation ·
name-vs-object containment · tripwires executed not inherited · **grade by MEASURING reach even when it
demotes my own row** · record what could not be broken · `24PLAN-P1`'s per-DAY instrument rather than the
diff since my own last pass.
**NOT RUN, named:** `just mutants` / the `MISSING` census, **deliberately** — the reviewer's declared owe at
this HEAD is `G-STOREn`'s mutant plus re-authoring six rotted ones, so a census now would measure the
instrument's known-incomplete state rather than a delta; my C2 arms are the pre-measurement instead and are
flagged as a recommendation, not a verdict on a mutant that does not exist · the LIVE arms of tripwires 1 and
2 · `24SCRATCH-P1`'s cross-uid step (**SEVENTEENTH** consecutive pass — a missing capability, not a to-do).

**§4b — THE INTENT PASS, OWED SINCE `24PLAN-P2` AND RUN HERE. THE FIRST FINDING IS ABOUT ME.** `docs/00`
re-read from the file before judging anything. **My compression HAS drifted, and pass 57's "no drift
detected" is half true in the load-bearing direction.** My working index is 28 lines; **roughly 25 are about
the gate/mutant exam**. `docs/00` is about a box that ANSWERS, REPORTS and COMPUTES for **operators who
cannot build software**, whose completion is *"touching nothing but the UI"*. On the security/method half my
summary and the file agree closely; **on the product half — three verbs, UI, Docling, the UAT sentence — it
is very nearly empty.** That asymmetry is not neutral: it is exactly the compression that rates
instrument-hardening as obviously sound and never notices the completion set standing still, because **drift
toward the instrument is drift toward my own context.** **The units themselves are NOT drift:** `24SEC-2`/
`-3` trace *containment of an appliance-derived path* → `docs/01` §2.3 → **`docs/00` §3 *"The tier is bound to
the weights, not the name"*** (two links, frozen doc), and the **disclosure** half reaches `docs/00` in **one**
link nobody had written down — **§5's hard rule, *"no terminal, ever … not as a stack trace leaking through a
failure path"*: a refusal that fails closed and prints the sha256 of a file outside the store IS a leak
through a failure path, so `G-STOREk`/`G-STOREn`'s non-disclosure assertion is a `docs/00` §5 sentence
directly.** **`24PLAN-P1` re-measured on its own per-DAY instrument, not re-filed:** 07-26 10/28 · 07-27 17/45
· 07-28 7/90 · 07-29 15/126 · 07-30 20/130 · **07-31 2/52, the lowest ratio in the series, and both of the
two are `24SEC-2` and `24SEC-3`**. Completion set, measured: **UI last touched `af62877b`, 2026-07-28** (and
that is packaging, not L5.1–L5.6) · **L0.5 last touched 2026-07-28** · **Docling PDF ingestion: ZERO commits
ever** — the last `ingestion/**` commit is `d86b83ce`, 2026-07-25, the deterministic **text-only** pipeline.
**No new row: `24PLAN-P1` already asks Dave this question and a second row would be the same question wearing
a new number.** What is new and belongs in front of him is the last clause — **Docling is the one
completion-set item that needs no hardware day, and it has never started** — and the caveat §5.1 obliges:
a prover whose context is 25/28 exam machinery is the worst-placed observer in the loop to judge whether
that is patience or drift. The numbers are measured; the adjudication is Dave's.

**Process:** two rows appended, `OPEN · REVIEWER lane` — routing only; closure is Dave's. No `gates/` file, no
product file and no existing row touched. Work done in disposable `/tmp/pv59`, a `git clone` verified against
the committed HEAD `04c33534`, tree confirmed clean after every mutation arm and after the probes were
deleted.

Detail: `AUDIT-FINDINGS-2026-07-31-PROVER59.md`.

---

## PROVER PASS 60 — `974ca2da` (2026-07-31) — the axis was measured on one of two derivations, and the fix in flight does not close the other

**NO PRODUCT CODE MOVED SINCE PASS 59.** `git diff 97c45659..HEAD -- ':!*.md'` touches thirteen files and every
one is an instrument: `G-STOREn`'s third arm, its three mutants, and the six re-authored rots. So this pass
aimed at the new instrument, at **the measurements builder r27 produced for the reviewer to act on**, and at
the property from outside on an axis nobody has run.

**ONE ROW: `24SEC-7` — the ANCESTOR axis on the store's OTHER derivation.** `24SEC-6` states that the store
derives exactly two filesystem paths, and r27 confirmed it at the derivation level (`:120` blobs, `:378`
manifests); **both then measured only `blobs`.** Running the identical construction on `<root>/manifests`
needed no imagination, only the row's own arithmetic: `Available`=**true**, `Resolve` `err=<nil>`,
`VerifyArtefact`=**`<nil>`**, `Open()` returned **301 bytes byte-identical to an OUT-OF-ROOT manifest**, with
every blob it names resolving legitimately *inside* the root — an out-of-root **IDENTITY** read, the Merkle
root the whole §2.3 chain hangs from, not an out-of-root content read. Both operator-visible oracles survive
(exact-size *"claims 3000017 bytes"*, first-byte *"invalid character `'O'`"*).

**THE PART THAT MATTERS FOR ROUTING, AND THE NEW PROBE CLASS: I MEASURED IT AGAINST THE PENDING FIX, NOT ONLY
AGAINST HEAD.** `24SEC-5`'s shape B was BUILT in a throwaway clone, confirmed to close all four of its own arms
and hold both anti-vacuity directions — **and every line of both measurements is BYTE-IDENTICAL under HEAD and
under that fix.** The control is what makes the conclusion shape-independent rather than a fact about the one
shape I built: **not one component the appliance opens is a symlink** (measured, all four), so no fix that
constrains the entry TYPE of components the appliance opens can observe it. Without that step this would have
read as a duplicate of `24SEC-5`. **Builder r27 NAMED `<root>/manifests` at `H-r27-4` and was right; it was
never measured, and it is in a REPORT, not a row — `24SEC-6`'s row is scoped to the blob derivation in its
evidence, its fix property and its gateable arm, so a reviewer who builds it as written closes one derivation
and leaves this one standing. A DECLARATION IN A REPORT IS NOT ROUTING** — the third pass running that this
exact sentence has had to be written. **I say plainly in the row that this may be a WIDENING of `24SEC-6`
rather than a row of its own; that call is the reviewer's.**

**I FAILED TO BREAK BUILDER r27, AND SAY SO WITH THE NUMBERS.** Its pricing survives independent measurement
and I extended its scope where it was under-stated. r27 checked **four** units and concluded *"no gate in the
tree"*; four of fifty-three is not the tree, and that is the one habit this project's own laws name. Run
properly on a quiescent box: baseline **52 ok / 1 FAIL**, shape B **52 ok / 1 FAIL**, **per-unit verdict diff
IDENTICAL 53/53**, **A03 = 14 entry-for-entry identical** (I diffed the ledger's entries, not its count, so a
swap could not read as "unchanged"), and `--verify-applies` tree-wide gives **exactly one casualty, `g-br-a`**,
as predicted. **r27's conclusion is CORRECT and is now measured at the scope it was stated at.** Its
`ReadWhole` census is exact — **eleven** production callers, independently counted, side-classification
matching.

**`G-STOREn`'s three mutants genuinely partition the three-armed gate** — re-measured by me with `-v` on the
CURRENT tree rather than inherited: `:157`/`:181`, `:166`/`:184`, `:244`, each redding `G-STOREn` alone. **One
cosmetic defect recorded and deliberately NOT filed:** the published line numbers (`:147`/`:156`/`:171`/`:174`)
are the pre-arm-3 file's, and the CONTRACT's "partition the gate's FOUR assertions" now describes a gate with
ten. The claim is right; only its coordinates rotted. **Five assertions fire under no mutant and I could not
turn that into a finding** — the gate DECLARES the fifo pair over-determined in its own comment, `:164` is
perturbed by a sibling gate's mutant, and `:252`/`:175` are over-determined by the kernel and by the stronger
assertion above them.

**TRIPWIRES**, executed not inherited (the 53-unit run, **0 skips**): 1, 3, 4 **INTACT**; **2 UNREACHABLE-BY-
PROVER for the NINETEENTH consecutive pass** — the enforcement arm is `livegate` and needs the box, last
genuinely proven at `REVIEW-L1.3-g13e-live-certified.md`, and a load-bearing property no automated pass can
see is itself a standing item for Dave. **5 stated precisely rather than ticked: the gated form is green while
THREE measured routes defeat its containment half at HEAD** — `24SEC-5` (final component, manifests),
`24SEC-6` (ancestor, blobs), `24SEC-7` (ancestor, manifests). All three need write access inside the store
root, so this is not an unauthenticated remote read; but the tag→path derivation is **not currently confined,
on either derivation, on either axis**, and all three are open rows.

**PROBE CLASSES — NEW:** **take the axis a row was measured on and apply it to the OTHER member of the census
the row itself states** (this produced `24SEC-7` and required only reading the row's arithmetic) · **measure a
candidate against the PENDING FIX, not only against HEAD — build the queue-head fix in a throwaway clone and
probe THAT tree**, which is what separates "another instance" from "an instance the work in flight does not
close" · **assert the CONTROL that makes a finding shape-independent** (no component opened is a symlink), so
the conclusion generalises past the one shape built · **re-scope an in-loop claim to the population it was
stated over** · **diff a LEDGER entry-for-entry, not its count.**
**REPEATED:** disposable clone at a committed HEAD, tree clean after every probe · reproduce my own prior
pass's exploit independently before judging the round that acted on it · anti-vacuity control in the same run ·
re-measure a reviewer's partition claim with `-v` on the CURRENT tree · independent census of a corrected
count · commit before `--verify-applies` · `just gates` quiescent · record what could not be broken.
**NOT RUN, named:** tree-wide `--apply-all` — the reviewer ran it over the two units that changed (16/16,
10/10) and the six re-authored rots sit inside those runs. **Worth stating structurally because it is easy to
misread: `just mutants` asserts APPLY tree-wide and RED nowhere — only 26 of 451 mutants got a RED check this
round, by design, not by omission** · the LIVE arms of tripwires 1 and 2 · shape A of `24SEC-5` (priced by r27;
the ARM 3 control is what makes `24SEC-7` independent of the choice) · `24SCRATCH-P1`'s cross-uid step,
**EIGHTEENTH** consecutive pass, a missing capability not a to-do.

**§4b — NOT RE-RUN IN FULL, DELIBERATELY, AND THAT IS A SCHEDULING CLAIM I SHOULD BE HELD TO.** Pass 59 ran it
one pass ago against `docs/00` read from the file, and its finding was about the prover's own compression.
Re-running a judgement that depends on *my* compressed context one pass later produces the same answer for the
same reason, which is not evidence. I re-measured only its **numbers**, which are cheap and objective, and they
are unchanged: **`ingestion/**` last touched `d86b83ce`, 2026-07-25 — Docling PDF ingestion still has ZERO
commits ever; UI last touched `af62877b`, 2026-07-28; 60 commits today.** `24PLAN-P1` already asks Dave this
question. **No second row.**

**Process:** one row appended, `OPEN · REVIEWER lane` — routing only; closure is Dave's. No `gates/` file, no
product file and no existing row touched. Work done in disposable `/tmp/pv60`, `/tmp/pv60b`, `/tmp/pv60c`,
`git clone`s at the committed HEAD, verified clean after every probe, with every probe file deleted before any
tree-wide run so it could not perturb a gate.

Detail: `AUDIT-FINDINGS-2026-07-31-PROVER60.md`.

## PROVER PASS 61 — `f7529a1e` (2026-07-31) — the fix was `ln -s` shaped, so I ran it with `ln`

**`24SEC-5` CLOSED AT `dbbed4c6` THIS ROUND** — `ReadWholeNoFollow` added as a second entry point sharing one
`readWholeOpened`, the store's manifest read pointed at it, `ReadWhole` still following links. The natural
prover move on a just-closed row is not to re-open the route it closed but to ask **what the fix's own
mechanism cannot see**, and `O_NOFOLLOW` answers exactly one question: is the final component a POINTER to
somewhere else. It says nothing about whether the bytes at that component are ALSO somewhere else.

**ONE ROW: `24SEC-8` — a HARD LINK at the derived manifest path.** All four of `24SEC-5`'s arms reproduce
byte-for-byte on the day its fix landed: `Available`=**true**, `Resolve().ManifestDigest` == the out-of-root
file's own sha256 with `err=<nil>`, `VerifyArtefact`=**`<nil>`**, `Open()` returning **241 bytes byte-identical
to the OUT-OF-ROOT file** through the seam `router.NewVerifying` is wired with — plus the EXACT-SIZE oracle
(*"it claims 3000017 bytes"*, **no precondition at all on the target's content**), the FIRST-BYTE oracle and
the EXISTENCE oracle. **None of the last three exists on the blob route the reviewer's CONTRACT declaration
covers.**

**STANDING FIRST: the reviewer DECLARED the hard-link variant at `gates/STORE/CONTRACT.md:166`, and the row
does not dispute the declaration.** It observes that the declaration is scoped throughout to the **blob**
derivation, that it **predates the manifest having a no-follow property at all** (it was written at the
`24SEC-3` acceptance, when the manifest still followed symlinks — that is `24SEC-5`, closed today), and that it
appears in **0 rows of `OPEN-FINDINGS.md`**. **A CONTRACT DECLARATION IS NOT ROUTING — and that CONTRACT row
is the one that says so about itself, in the same paragraph.** Third instance of the same shape after
`24SEC-5`-from-`24SEC-3` and `24SEC-7`-from-`24SEC-6`: *a fix at one site is a hypothesis about a CLASS*, class
drawn one derivation too narrow.

**NEW PROBE CLASSES, and the second one is the pass's method contribution:** **RE-RUN A CLOSED ROW'S OWN
EXPLOIT WITH A DIFFERENT PRIMITIVE ON THE SAME AXIS** · **MEASURE THE MUTATION OF THE FIX AGAINST YOUR OWN
PROBE** — I set `noFollowOpenFlag = 0` in a second clone, deleting `24SEC-3`'s and `24SEC-5`'s fix outright,
and **every line of the measurement was BYTE-IDENTICAL**, which states "the gate's mutant cannot see this" as a
measurement rather than an argument · **TEST A DECLARED EXEMPTION'S SCOPE, NOT ITS CONCLUSION** · **MEASURE THE
PLATFORM'S PERMISSION MODEL INCLUDING WHAT CUTS AGAINST THE ROW** — Darwin has no `fs.protected_hardlinks` and
as an unprivileged user I hard-linked root's mode-0600 `/etc/master.passwd` (strengthens reach), *and*
`superd.plist` says scd must never run as root, so appliance and store-writer share a uid and the broken
property is containment, not privilege (**weakens it, and is why the grade did not move**).

**THE CONTROL THAT MAKES IT SHAPE-INDEPENDENT:** every component from the store root down was Lstat'd — all
ordinary directories, the final component an ordinary REGULAR FILE with `nlink=2`. **Not one component the
appliance opens is a symlink**, so no entry-type fix can observe it: not the shipped `O_NOFOLLOW`, not the
queued ancestor pin (`24SEC-6`/`24SEC-7`), not `openat` through a pinned dirfd. **The tree already owns the
instrument and found this the same way one unit over** — `hardLinkCount` in `staging_links_unix.go`, gated by
`G-STG-h`/`G-STG-j`, with `g_pt_no_follow_test.go:20` tabulating the identical discovery verbatim.

**CORROBORATION, NO NEW ROW: `24SEC-7` re-measured against the SHIPPED fix.** Pass 60 measured it against
shape B built in a throwaway clone; the real tree gives the same four results. The queue head is correct.

**THE ROUND'S OWN EVIDENCE RE-VERIFIED INDEPENDENTLY, ALL FIVE CLAIMS CONFIRMED:** `just gates` **52 ok / 1
FAIL / 0 skips**, twice quiescent · **A03 = 14**, enumerated entry-for-entry · `just mutants` **451 swept / 53
units** · **exactly 1 ROT, `g-br-a`, predicted before the code was written** · **45 MISSING**, with the delta
named — the three `TestGStoreO_*` plus `TestG_BR_a`. Nothing in the round's arithmetic is overstated.

**TRIPWIRES:** 1 GREEN on its deterministic arms (SE arm unreachable) · **2 UNREACHABLE-BY-PROVER, 20th
consecutive pass — a load-bearing property no automated pass can see, and that belongs in front of Dave as a
standing item** · 3 GREEN and **measured on this pass's own new route**, not asserted: an out-of-root manifest
hard-linked at a derived path fails the attested pin while the attested tag returns `<nil>` · 4 GREEN · **5
PARTIAL — the tripwire this row bears on**: the tag→path derivation is confined by NAME, the object-resolution
half is closed for symlinks at both derivations and open on three measured routes (`24SEC-6`, `24SEC-7`,
`24SEC-8`).

**CLEARED / COULD NOT BREAK:** `manifestPath`'s name derivation (`24SEC-1` held against every traversal shape)
· the shared bound — one copy of `fi.Size() > max`, one `LimitReader`, the `+1` overshoot detector reached
identically from both entry points, so BR-3's one-home claim survives the second entry point · the blob-side
declared exemption, re-measured and holding on its own route.

**CAVEAT I OWE:** Ollama's real on-disk manifest layout is **unverified** (it does not run on this box). An
`nlink==1` refusal would refuse a legitimate artefact if Ollama ever produces `st_nlink>1`. APFS `clonefile`
gives `nlink=1`, so copy-on-write cloning does not trip it. The reviewer must close this before freezing
`nlink` as the mechanism.

**§4b — NOT RUN, AND I AM NAMING THE PASS THAT OWES IT.** Pass 59 ran it in full against `docs/00` read from
the file; pass 60 re-measured only its numbers. Two passes on, nothing has landed but one security fix inside a
unit whose intent was never in question. **Pass 62 or 63 owes a full §4b re-read**, named here so this does not
become a permanent deferral by increments.

**NOT RUN, named:** `--apply-all` tree-wide (the sweep asserts APPLY; only the units the round touched got a
RED check — by design, but easy to misread as full certification) · the LIVE arms of tripwires 1 and 2 ·
Ollama's on-disk layout · `24SCRATCH-P1`'s cross-uid step, **NINETEENTH** consecutive pass, a missing
capability not a to-do.

**Process:** one row appended, `OPEN · REVIEWER lane` — routing only; closure is Dave's. No `gates/` file, no
product file and no existing row touched. Work in disposable `/tmp/pv61` and `/tmp/pv61m`, `git clone`s at the
committed HEAD, verified clean after every probe, with every probe file deleted before any tree-wide run.

Detail: `AUDIT-FINDINGS-2026-07-31-PROVER61.md`.

---

## PROVER PASS 62 — `f603bde4` (2026-07-31) — the exemption's REASON was false where the appliance names the path itself, and the derivation exists twice

**Audited:** builder r29's `derivedDir` (`27a42293`), which closed `24SEC-6` + `24SEC-7`. **Two rows filed,
one operator question. §4b RUN IN FULL — the re-read pass 61 named 62/63 as owing is DISCHARGED.**

**`24SEC-9` — THE FIX'S OWN CRITERION AND ITS OWN EXEMPTION CONTRADICT EACH OTHER FOR THE SHIPPED CASE.**
`derivedDir` draws its line at *"everything the appliance DERIVES below the root is not the operator's to
redirect"* and then exempts the components below `<root>/manifests` because *"parseTag lets the TAG supply
registry/namespace/name, so those are operator-supplied names"*. **Measured at `:499`: for a BARE tag —
`parseTag`'s `case 1`, the shipped form — `registry.ollama.ai` and `library` are HARD-CODED CONSTANTS IN THE
APPLIANCE, exactly as appliance-derived as `"manifests"`.** The exemption is right for a multi-part tag and
**wrong for the default case**. **MEASURED at HEAD WITH THE r29 FIX IN PLACE, ordinary regular files and
directories throughout, all four of `24SEC-6`/`-7`'s arms reproducing byte-for-byte one to three components
deeper, on the day the fix landed:** `Available`==**`true`**, `Resolve`==`sha256:73b3ca50…` (the out-of-root
file's own sha256) `err=<nil>`, **`Open()` 174 bytes byte-identical to the out-of-root manifest**, and
`VerifyArtefact`==**`<nil>`**. **The `<root>/manifests` CONTROL was driven FIRST and is REFUSED** with r29's
own text — the fix works and the route is genuinely uncovered, not untested. **Why the gate and all five
mutants miss it, censused tree-wide: every `os.Symlink` in `gates/STORE` sits at a FINAL component, at
`<root>/{blobs,manifests}`, or at/above the root. NOT ONE plants a link in the MIDDLE of the manifest path —
`G-STOREp`'s fixtures vary the two ENDS and hold the middle constant, and every mutant is anchored on
`derivedDir`'s `switch`, so every mutant perturbs the TOP end.** A mutation cannot reach a component no
fixture constructs. **`H-r27-4`'s brick-the-boot half is NOT disputed; its "operator-named" half is, by
measurement — and `parseTag` already computes the defaulted-vs-supplied distinction and discards it.**

**`24SEC-10` — THE DERIVATION EXISTS TWICE, AND THE UNGATED COPY IS THE ONE THAT MINTS THE ATTESTED PIN.**
`manifestPath`'s header claims *"this is the SINGLE tag→filesystem-path derivation"*. **True of the Go binary,
false of the appliance:** `scripts/provision-loadout.sh:34-45` is a second implementation in shell with no
`validateTag`, no containment check and no `derivedDir` — and `provision-loadout.sh:4` calls itself *"the ONE
place the digest is produced"*. **Arm A MEASURED:** the same symlink `24SEC-9` uses is followed by the
provisioning half too — the script emitted `"digest": "40755fff…"` == the OUT-OF-ROOT file's sha256, so pin
and runtime AGREE on an out-of-root artefact and the chain closes green. **Arm B MEASURED — `24SEC-1`'s
traversal, closed in Go on 2026-07-24, is FULLY OPEN in shell with no symlink anywhere:** `'../../secret:latest'`
→ `"digest": "b13eb209…"`, a file outside the root entirely, while **`manifestPath` on the same tag refuses it**
(*"tag segment `..` is a path-traversal element"*). **Why gates miss it, and it is structural: the script is a
FIXTURE PRODUCER to `gates/L1.3` and `gates/provision`, never a SUBJECT — a tool the gates need to SUCCEED has
no gate handing it a hostile tag. And all four `24SEC` censuses stopped at `*.go`; `derivedDir`'s header says
so in its own words — "the only two children the store root THIS FILE derives".** Arm B fails closed at
serving; **arm A does not.**

**§4b — DISCHARGED, AND IT CHECKED ME FIRST.** `docs/00` re-read from the file, in full, before any unit was
judged. **My working summary HAD drifted, one-directionally: every line of it is exam machinery — row ids,
mutant counts, ROT counts — and it contained nothing of the three verbs, "no terminal, ever", or the frozen
v1.0 completion set.** **A hypothesis formed and then FALSIFIED by measurement, recorded because §4b's failure
mode is confident misjudgement:** I first read the loop's silence on L5/Docling as drift; `BUILD-QUEUE.md:113`
assigns them to **Track B, human-led**, cited to `docs/00` §6 — **the silence is GOVERNED and CORRECT.** What
survives is narrower and is filed as **`24INTENT-P1`, a QUESTION for Dave carrying no lane**: `24SEC-3`/`-5`/
`-6`/`-7`/`-8`/`-9` were **all filed on one day**, each generated by applying the previous row's axis to an
adjacent site, and the loop's entire product-code output over 20 commits is one file plus two in
`core/artefact`. **This is a GENERATOR, not a backlog** — and every row from `-3` on shares ONE precondition,
**a local writer inside the store root**, which is past the SE seal and past the operator account on a
single-operator box. `docs/00` §3 posits capture (answered by the seal), a poisoned corpus (injection defence)
and a mismatched loadout (fail-closed hashing) — not that adversary. **The question: does the family need a
STATED TERMINATION CONDITION so rows stop being generated rather than closed one at a time? I disclose that
this indicts my own `24SEC-9`; `24SEC-10` is the one I would keep regardless, being off the generator's axis.
Countervailing and stated fairly: `docs/00` §1's "it can be captured" reading puts the family squarely in
scope. I cannot adjudicate — hence a question.**

**TRIPWIRES:** 1 GREEN on its deterministic arms (SE arm unreachable) · **2 UNREACHABLE-BY-PROVER, 21st
consecutive pass — restated rather than left to decay into routine; already on the operator's calendar as a
hardware day** · 3 GREEN and **measured on this pass's own new route** (the out-of-root manifest still hashes
to the pin compared against it; no tier promotion constructible) · 4 GREEN · **5 PARTIAL, and this pass moves
the line:** confined by NAME at both Go derivations, closed for symlinks at both final components and both
derived directories, **OPEN on four measured routes** — `24SEC-8` plus `24SEC-9`'s three intermediate
components — **and absent entirely in the provisioning derivation (`24SEC-10`).**

**BASELINE RE-VERIFIED INDEPENDENTLY:** `just gates` → **52 ok / 1 FAIL**, the FAIL being `gates/antipattern`;
**A03 = 14**, enumerated entry-for-entry. Consistent with builder r29's reported figures.

**CLEARED / COULD NOT BREAK:** the blob side has **no intermediate-component analogue** — `blobPath` joins ONE
component, so there is no middle for the defect to live in, and that asymmetry is structural rather than an
untested gap · `validateTag` held against every traversal shape in the Go derivation · **the r29 fix does what
it says**, both directions measured (the two derived-dir arms refused, the at-and-above-root arms still
served) · the `case 2`/`default` parse branches genuinely ARE tag-supplied, so `H-r27-4`'s exemption is
*partly* right — which is why `24SEC-9` is scoped to the defaulted components.

**NOT RUN, named so the gap is visible rather than silent:** **the mutant corpus was NOT independently
re-verified this pass** — builder r29's 455 swept / 53 units / 1 ROT / 47 MISSING stand unchecked by me; I
verified the `just gates` baseline only, and a pass that files two rows is not a substitute for the acceptance
round's arithmetic · the LIVE arms of tripwires 1 and 2 · **Ollama's real on-disk `st_nlink`, a PRECONDITION
for `24SEC-8`, still unverified for the third pass running** · `24SCRATCH-P1`'s cross-uid step, **twentieth**
consecutive pass, a missing capability not a to-do · the `case 2`/`default` branches under `24SEC-9`'s
symlink — reasoned, not measured, and flagged as such.

**Process:** two rows appended `OPEN · REVIEWER lane` and one `OPEN · OPERATOR lane` question — routing only;
closure is Dave's. No `gates/` file, no product file and no existing row touched. Work in disposable
`/tmp/pv62` and `/tmp/pv62sh{,2,3}`, a `git clone` at the committed HEAD, with every probe file deleted and
the clone verified clean before the tree-wide `just gates` run.

Detail: `AUDIT-FINDINGS-2026-07-31-PROVER62.md`.

---

## prover pass 63 — out-of-loop falsifier, HEAD `578a326f`, 2026-07-31

**ONE FINDING: `24SEC-11` (MED, `OPEN · REVIEWER lane`) — THE `H-r29-1` WINDOW IS REACHABLE, 5/5.** This
is the measurement `REVIEW-24SEC-6-24SEC-7-accept.md` §5 NAMED as the promotion criterion when it ruled
the hole PROVER lane; running it is the prover doing its assigned job, not finding one more thing.
`derivedDir` Lstats the derived directory, returns a STRING, and the open below re-resolves that name —
a swap landing in between defeats a containment that is otherwise fully intact. **THE CONFOUND WAS
EXCLUDED STRUCTURALLY, NOT STATISTICALLY:** an ATOMIC `renameatx_np(RENAME_SWAP)` racer means the derived
name is never ABSENT, removing `derivedDir`'s `ENOENT` branch from the experiment — so no hit is
explained by the `H-r29-3` ruling, **which is thereby CONFIRMED**. Three shipped acts fall, not one read:
`Open` returned out-of-root bytes at the seam `router.NewVerifying` is wired with; `Resolve` returned the
out-of-root sha256 as the artefact's IDENTITY; and **`VerifyArtefact` returned NIL against the
out-of-root pin** — with blob digests held constant so the ONLY thing from outside was the attested
identity. ≈0.14 % of `Open` calls, one unoptimised racer. **Why every gate and all six mutants missed it:
`G-STOREp` arm 3 is DISJUNCTIVE BY DESIGN and the window is exactly the difference between its two
disjuncts — no single-site mutation can perturb an INTERVAL.** **DISCLOSED: this row is subject to
`24INTENT-P1`, the scope question I filed last pass; if Dave draws that boundary it closes as
out-of-scope rather than being built.**

**THE ROUND UNDER AUDIT HELD, INCLUDING UNDER THE PROBE THAT WAS MEANT TO BREAK IT.** The reviewer
published failing LINES for the one re-authored mutant and only exit codes plus a pass/FAIL table for the
six new ones; since every arm drives `gstorepBothHalves` FIRST, a mutant that merely broke the ordinary
store would show FAIL and read as certification. **Measured: the 30-cell attribution table reproduces
cell for cell, and all 8 FAIL cells die on a defect/control clause naming the property — no fixture
abort, no accidental both-halves kill.** `G-STOREp`'s certification and the re-authored `gstoren` mutant
are sound. The "comment only" claim on the frozen gate file is TRUE (24 lines, every one a `//` line).

**THE GAP I NAMED AS NOT RUN LAST PASS IS CLOSED:** corpus swept per unit tree-wide — **37 units, 386
recorded mutants, ALL STILL APPLY, 0 ROT.** Reconciliation, not filed as findings: the acceptance doc's
census says 385 mutants / 10 function-scoped; I count **386** and **11**. Both understate the exposed
population by one and neither disturbs the `H-r29-4` ruling.

**BASELINE, LIVE TREE (the `/tmp` clone is blind to gates — it reports 36 ok where the live tree reports
52, and that gotcha bit again this pass):** `just gates` → **52 ok / 1 FAIL / 0 skips**, the FAIL being
`gates/antipattern`; **A03 = 14**, enumerated.

**TRIPWIRES:** 1 GREEN on its deterministic arms (SE unreachable) · 2 **UNREACHABLE-BY-PROVER, 22nd
consecutive pass — hardware day** · 3 GREEN and measured on this pass's own route (the substituted
manifest still hashes to the identity served, so no laundering was constructible) · 4 GREEN · **5
PARTIAL, and this pass moves the line again: now OPEN on FIVE measured routes** — `24SEC-8`, `24SEC-9`'s
three intermediate components, and **`24SEC-11`, which defeats the containment that is otherwise intact**
— plus absent entirely in the provisioning derivation (`24SEC-10`).

**CLEARED / COULD NOT BREAK:** `G-STOREp` and its six mutants, under the strongest probe this pass
brought · the `ENOENT` branch is NOT the way in · **`derivedDir` does not fail open under contention** —
~26 000 legitimate reads served and ~243 000 symlink-present calls refused per trial, correct on every
call where check and use agree.

**NOT RUN, named so the gap is visible:** the LIVE arms of tripwires 1 and 2 · **the blob-side window
(`:180`/`:417`) — identical shape, asserted by INSPECTION ONLY, not measured** · Ollama's real on-disk
`st_nlink`, `24SEC-8`'s precondition, **fourth** consecutive pass · `24SCRATCH-P1`'s cross-uid step,
**21st** consecutive pass, a missing capability not a to-do.

**Probe-class coverage, honestly stated:** ONE novel probe and five verification probes — lower on
novelty than passes 58–62. The structural reason is that the round under audit was a CERTIFICATION round
shipping no product code, so there was one new mechanism to attack and the reviewer had already named it.
**If the next pass is also mostly verification, that is the §2 signal and should be read as such.**

**Process:** one row appended `OPEN · REVIEWER lane`; `H-r29-1` discharged into it. No `gates/` file, no
product file, no existing row and no `Status` touched. Work in disposable `/tmp/pv63`, a `git clone` at
the committed HEAD, every probe file deleted afterwards.

Detail: `AUDIT-FINDINGS-2026-07-31-PROVER63.md`.

---

## PROVER PASS 64 — `ec83b054` (2026-07-31) — three rounds of read hardening landed on the half that READS, none on the half that SIGNS

**Accepted since pass 63:** reviewer round 3 (`a0230d75`, `G-STOREq`) and builder `24SEC-8` (`bed6488d` —
`refuseASecondName` + `hardLinkCount`, the only product code in the window).

**ONE ROW APPENDED — `24SEC-13` (MED, `OPEN · REVIEWER lane`).** `24SEC-10` found the tag→path
**derivation** re-implemented in shell; this is **the line after it — the READ**. `24SEC-5` (no-follow),
`24SEC-8` (sole-name) and `24COST-P2` (the bound) all hardened the runtime half's manifest read and **not
one crossed to `scripts/provision-loadout.sh:56-61`, the copy whose output is SIGNED.** One fixture, one
plant varied, benign tag, no symlink at any component:

| plant at the derived manifest name | provisioning half (signed pin) | runtime half (Go, HEAD) |
|---|---|---|
| 1 ordinary copy — **green-at-HEAD CONTROL** | `0d5419d9…` | `VerifyArtefact == <nil>` |
| 2 **HARD LINK** | `0d5419d9…` (**byte-identical — it does not notice**) | refused: *reachable by ANOTHER NAME* |
| 3 **SYMLINK** | `0d5419d9…` | refused: *too many levels* |
| 4 **SPARSE 2 GiB / 4096 B on disk** | peak RSS **2 167 717 888 B (2.02 GiB)** | refused: *bounded at 1048576*, one fstat |

Row 2 emits a signed `"tier": "T1"` entry whose digest is `shasum -a 256` of the **out-of-root** file.
**ATTRIBUTION, measured by rebuilding at the fix's parent `4350edcd`: before `bed6488d` both halves
accepted the hard link; after it they DISAGREE** — the fix is right, and the row is that only one of the
two readers was ever a subject. **`24SEC-10`'s own stated fix does not close it, measured not argued:**
its parity arm is over *hostile tags*, `probe:v1` is benign, both derivations accept it, **the arm is
GREEN**; its other option yields the right path and still opens it with `python3`.

**Baseline (LIVE tree, quiescent):** `just gates` → **52 ok / 1 FAIL / 0 skips**, FAIL = `gates/antipattern`;
`gates/STORE` **ok**. **A03 = 14**, enumerated. Identical to pass 63.

**TRIPWIRES:** 1 GREEN on its deterministic arms (SE unreachable) · 2 **UNREACHABLE-BY-PROVER, 23rd
consecutive pass — hardware day** · 3 **PARTIAL and this pass moves it: the RUNTIME half now refuses both
link primitives at the manifest, and the PROVISIONING half — where the T1 binding is minted — refuses
neither** · 4 GREEN · 5 **PARTIAL, and for the first time in several passes a `24SEC` route CLOSED**: the
manifest read now refuses both link primitives, measured at HEAD. Still open on `-9`, `-10`, `-11`,
candidate `-12`, and now `-13`.

**CLEARED / COULD NOT BREAK:** **`refuseASecondName`'s load-bearing claim is TRUE** — `open.go:120` is
`f.Stat()` on the descriptor, not an `lstat` on a re-derived name, so `24SEC-11`'s defect was **not**
shipped inside `24SEC-8`'s fix · all four public arms inherit the refusal from `loadManifest`, measured ·
the refusal names no `nlink` number in the shipped string (`H-24SEC-8-1`'s restraint is real) · a FIFO at
the derived manifest name is refused by **both** halves.

**STATED RESIDUAL ON `24SEC-8`, deliberately NOT filed as a row:** `nlink` is a proxy, and
**link-then-unlink-the-source defeats it** (measured: `nlink=1`, `VerifyArtefact == <nil>`). Not filed
because unlinking the source needs write on its parent, destroys the original, and is one-shot — recorded
so the CONTRACT states what the criterion covers and the next prover does not re-file it.

**NOT RUN, named so the gap is visible:** the LIVE arms of tripwires 1 and 2 · **the cross-uid
content-oracle step of `24SEC-13` — argued, not measured**, the same missing second uid `24SCRATCH-P1`
has recorded for 22 passes · the other shell entry points in the product, never censused as *subjects*.

**Probe-class coverage:** six classes, three novel or re-aimed — **test a comment's asserted property
against the code that implements it** (cleared C1); **count the derivations across LANGUAGE boundaries**,
re-aimed from the derivation at the READ; **test a routed row's STATED FIX against an exploit it does not
cover** (new to the project — a fix property is a specification and can be falsified before anyone builds
it); vary-one-plant with a green control; **attribute an effect to a commit by rebuilding at its parent**;
probe a fix's criterion for the proxy/property gap. The productive class is the same as pass 62's — the
seam where the appliance is written in two languages — which says it is **under-explored, not exhausted**.

**§4b:** no new intent row. `24INTENT-P1` gains a data point: this is an **eleventh** `24SEC` row the day
after `-3`…`-10`, so the question compounds. But `24SEC-13` reaches `docs/00` §3 **directly** — *"The tier
is bound to the weights, not the name"* — with no loop-introduced chain, so the open question is the
family's **termination**, not its **legitimacy**.

**Process:** one row appended, `OPEN · REVIEWER lane`. No `gates/` file, no product file, no existing row
and no `Status` touched. Work in disposable `/tmp/pv64` (a `git clone` at HEAD) and `/tmp/pv64probe`, both
torn down. **Operational note (known gotcha, hit anyway): the mutant runner reverts dirty TRACKED files —
an append to `OPEN-FINDINGS.md` made while `just gates` was live was silently reverted.** Edit tracked
files only when the runner is quiescent.

Detail: `AUDIT-FINDINGS-2026-07-31-PROVER64.md`.

## PROVER PASS 66 — `4be26bf8` (2026-07-31) — the residue guard's precondition is destroyed by its own caller, and the live repo was sitting in the blind window while I measured it

**Subject:** `24EXAM-P1` + `24RUN-P11`, built at `4be26bf8` (with `3ace4455`, reviewer round 5). Work in a
disposable `/tmp/pv66` clone, torn down. **2 rows appended, both `OPEN · REVIEWER lane`.**

**THE FIRST FINDING IS THE LIVE TREE, NOT A PROBE.** `HEAD` was `cf0d1d0a temp-mutant
g03g2-break-on-the-first-applying-mutant.sh` on `main`, worktree **clean**, parked there from 21:47:46
through 21:53:00+ with `drive.sh` alive (pid 47244) and **no exam process running** — an exam interrupted
while its driver survived. The committed mutation is **in the exam instrument itself**
(`scripts/mutants.sh:1053`, `hit=1; else` → `hit=1; break; else`), which stops the per-gate mutant walk at
the first applying mutant so **a rotted sibling is never reached** — it under-reports rot, silently, and rot
is the one thing only `--verify-applies` can see. **So this pass claims no baseline count**: measuring
coverage against a mutated instrument is the "green verdict that never ran" the project already catalogues
five routes to. Last honest commit `4be26bf8`; `cf0d1d0a` is in the reflog; repair is OPERATOR.

**`24RUN-P12` (HIGH) — the `24RUN-P11` fix has a blind window the driver itself opens.** `--exam-residue`
answers about `HEAD`; `drive.sh` moves `HEAD` off the residue **automatically, within the same round**, at
`:167-169` (after the reviewer) and `:244-250` (after the prover). MEASURED by replaying `:167-169` verbatim
in the clone: `--exam-mark` → detector **rc=1 DETECTED**, `git status` empty; one `git commit` later →
detector **rc=0 CLEAN** while `git show HEAD:.exam-residue` still returns the payload. The `HEAD`-only bound
is *stated deliberately* in `mutants.sh` and justified as *"its consumer is a guard whose job is to refuse to
START an unmanned loop"* — **that justification assumes the residue survives to the next round start, and it
does not.** `run_agent` is sound where it applies (a non-zero exit, a usage-limit banner or an empty log all
`exit 2`, and there the residue *does* survive to a restart — confirmed); the uncovered channel is **the exam
interrupted inside an otherwise-successful agent session** — a tool timeout mid-`apply_one`, the agent
aborting its own long command, or **two runs racing**. The runner's own comment names five causes and **only
two of them kill the driver**. **`H-24EXAM-4` predicted the class** (*"proves `drive.sh` at ROUND scope, not
at SESSION scope"*); this is the measured instance inside that hole. A seam: detector correct, driver
correct, join owned by neither.

**`24EXAM-P2` (MED) — the round documented a defect, fixed it at one site, and left its sibling.**
`drive.sh:237`'s code half still reads `^\s*[AM] +(core/|services/|…)`, blind to `??` — the exact defect
`drive.sh:221-227` documents and fixes for the `gates/` half eleven lines above. MEASURED: an unstaged
`core/probe/leak.go` walks straight past the guard, then `git add core/` stages it as somebody else's work.
`G0.2g`'s `untracked-plain` arm plants a **`gates/`** path; every arm naming `core/` asserts **`false`** (the
accept half). **No arm asserts the code guard fires**, so the owed mutant
`g02g-prover-guard-ignores-untracked.sh` is satisfied without the code half being observed at all.

**CLEARED / COULD NOT BREAK:** the `--exam-mark`/`--exam-residue` round trip works exactly as contracted, and
`--exam-mark` correctly refuses a dirty tree with the right reason (it would reproduce `24RUN-P3`) · the
accept half of `check-gates-protected.sh` — I could not get a non-`gates/` path rejected, which is the half
that stops the fix being "drop the anchor" · unrecognised-mode fall-through is refused, and `gates_touched`
treats anything but 0/1 as *failed to answer* and **stops**, fail-closed · the `grep -q` SIGPIPE class is
closed at both rewritten sites · **the builder mutating the control itself is caught** — `check-gates-protected.sh`
is not under `gates/`, but rewriting it to `exit 0` reds `G0.2d` under every fixture, so the trust root closes.

**NOT RUN, named:** `just gates` and the `gates/D0` suite — **the live instrument is mutated** (above), and
the `/tmp` clone is blind (36 ok vs 52 live) · a second concurrent exam, deliberately not started, since
`24RUN-P11` was *caused* by two exam-applying targets at once · the cross-uid content oracle
(`24SCRATCH-P1`), 23rd consecutive pass · a fresh encoding matrix against `check-gates-protected.sh` — the
reviewer ran that and recorded in §6 that their first matrix was *wrong* because the fixture did not track
`gates/`; I could not build a trustworthy fixture in the live tree's current state.

**Tripwires:** **no product code moved this pass** — the nine-file diff `7d3c9544..4be26bf8` is markdown,
`drive.sh`, `gates/D0/*` and `scripts/*`, with **nothing under `core/` `services/` `api/` `cmd/`
`ingestion/`** — so every tripwire's subject is byte-identical to the tree pass 65 proved them against, and
no regression entered through this round's diff. Stated honestly as an **unmoved-subject** argument, not a
re-execution: I could not re-execute because the instrument is mutated. Tripwire 2 (sandbox denies network)
**unreachable-by-prover, 24th consecutive pass** — hardware day.

**Probe classes:** five, two re-aimed. **Falsify an ACCEPTED fix's *stated bound* by composing it with its
consumer's control flow** (re-aimed from pass 64 — that falsified a fix property *before* it was built, this
falsifies a documented limitation of one already accepted) → `24RUN-P12`. **Read the round's own fix comment
as a specification and test it one identifier over** → `24EXAM-P2`; cheapest productive class in several
passes, and it generalises: *when a round documents a defect and fixes it at one site, census the siblings in
the same statement.* **Observe the live repository as a fixture before cloning** — found §1, which no probe
of `4be26bf8` could have; worth keeping as a standing first move. Seam probe (detector × driver). Trust-root
probe (can the loop modify its own guard? — cleared). **Coverage note:** both productive classes were
*textual-adjacency* classes, which says this unit was examined shallower than the `24SEC` family, not that it
is sounder — a `gates/D0` round has far less executable surface, so different classes pay.

**§4b:** not run — slower cadence, last run at pass 64; `24INTENT-P1` stands. Nothing here is a drift
candidate: both rows serve `docs/03-METHOD.md` §2, the method every `docs/00` invariant is held by. **One
data point for `24INTENT-P1`:** this round was entirely **instrument maintenance** — the loop repairing the
loop — and §1 is the instrument breaking itself while doing so. Not drift, but a cost that belongs in the
termination question Dave already holds.

**Process:** two rows appended, no `Status` touched, no existing row edited. No `gates/` file and no product
file written. Detail: `AUDIT-FINDINGS-2026-07-31-PROVER66.md`.

2026-08-01 37dc9305 — **prover pass 67.** Newly built since `9591c320`: `24EXAM-P2` + `24RUN-P12`
(and `24EXAM-P1` + `24RUN-P11` accepted). **3 findings: `24RUN-P13` (HIGH, REVIEWER),
`24EXAM-P3` (MED, OPERATOR-then-REVIEWER), `24TRIP-P14` (MED, OPERATOR — and it is about this role).**
All RUN, not READ; every probe in `/tmp`, `drive.sh` live (pid 47254) so no exam-applying target was
run in the live tree.

**§1 `24RUN-P13`.** `--exam-clear` refuses at a residue HEAD — the state `git log -1` already shows —
and **permits a BURIED residue silently, in one step**, which is the case `24RUN-P12` was built to
catch and the one no other channel can see. It decides on `git log -1 --format=%s`; `exam_residue`
computes the real answer eighty lines above and is not called. MEASURED end to end: detector prints
*"close the incident deliberately: `--exam-clear`"*, operator runs exactly that once, detector goes
green permanently, **mutation still live in the worktree**. The report's *"nothing can"* is false.
Already exercised live at `6b415e85` over `cf0d1d0a` — soundly, but only because the builder verified
the repair by hand; the tool required nothing.

**§2 `24EXAM-P3`.** `24EXAM-P2` fixed HOW the lane question is asked and said in writing it does not
claim the five prefixes are the right SET. They are production code; **the instrument is not among
them.** MEASURED: a prover editing `scripts/mutants.sh`, `scripts/check-gates-protected.sh`,
`drive.sh`, `justfile`, `PROMPT-BUILD.md` passes **both** prover guards (rc=0/rc=0); the builder's
`git add -A` then lands the runner under the builder's name and the builder guard passes too. The
rule's TEXT has the hole first — `docs/03` §2 governs the builder only and says nothing about the
prover, and `PROMPT-PROVE.md`'s *"no product code"* does not reach `scripts/`. Live instance from
another lane: `2810ffd9` is a **reviewer** commit to `scripts/`, unobserved by any machinery.

**§3 `24TRIP-P14` — the correction this pass owes its predecessors.** Tripwire 2 has been logged
**unreachable-by-prover, "hardware day", ~24 consecutive passes**. It runs here in **0.09s**, by the
command `justfile:462` prints verbatim, and it is not vacuous (live listener asserted reachable first,
probe-wrote-nothing is fatal, `HonestJobRuns` negative control green, 9/9 live L1.2). Tripwire 3's
LIVE arm (`TestG13e`) runs too, 1.69s. The `justfile` says **`unreachable-per-round`** and is right;
the prover's log turned that into `unreachable-by-prover` and re-asserted it without re-testing while
the repo printed the falsifier. A staleness marker inherited instead of re-derived is antipattern #1
aimed at the auditor.

**Tripwires: ALL FIVE EXECUTED, none inherited** — first pass in the series where 2 and 3 were RUN.
Seal fails closed (`provision` under `gate livegate`, `provision-dek`, `provision-reopen`,
`loadverify`) · sandbox denies network (`L1.2` livegate 9/9) · provenance never launders (`TestG13e`,
`TestG12g`, `L2.1`/`L2.2`/`L2.3`) · record append-only (`retraction`, `SPINE/s1…s6`, `heal`) · no
unauthenticated loopback read (`wire`, `verbs`, `verb-injection`, `bounded-read`). All **ok**. Two
first-sweep FAILs were my invocation, not the tree (`provision` is `gate && livegate`; `SPINE` has no
root Go files) — the WRONG-BUILD-TAG route firing in the negative direction; recorded so the next pass
does not re-diagnose it.

**Probe classes:** six, three re-aimed. **Falsify a report's "it cannot / nothing can"** (re-aimed
from 66 — most productive class two passes running; the fix that closes the design question is
usually in the same file) → §1. **Test the SET a round explicitly declined to test** — an honest
round's own caveats are a map of where it is thin → §2. **Re-derive a staleness marker instead of
inheriting it** → §3, and it should be standing procedure. **Follow the remediation the tool itself
prints** — detectors get gated, the instructions they emit do not → §1. Seam probe (guard × the next
stage's `git add`) → §2. **Trust-root probe, re-aimed:** pass 66 asked whether the loop could modify
its own *guard* and recorded CLEARED; asked one directory wider about the *runner and driver*, the
answer is **yes** — **that clearance was too narrow and is superseded.** *Coverage note:* three of six
are read-the-round's-prose-as-spec probes, the same family that paid in 66 — instrument rounds are
being probed precisely but shallowly, which is not evidence the product is sounder. §3 is the
counterweight: the one place I stopped looking was the one I had told myself was out of reach.

**§4b:** not run — slower cadence, last at 64; `24INTENT-P1` stands. One data point offered without
judgement: rounds 33–35 and passes 65–67 have all been **the loop repairing and re-guarding the
loop**, none touching a `docs/00` product invariant. Legitimate (`docs/03` §2 is the method every
invariant is held by) and also three consecutive instrument rounds — and §3 is small evidence for the
less comfortable reading, since while the instrument was gated three rounds deep, two product
tripwires sat unexecuted behind a label nobody re-tested.

**Process:** three rows appended, no `Status` touched, no existing row edited. No `gates/` file and no
product file written. Detail: `AUDIT-FINDINGS-2026-08-01-PROVER67.md`.

2026-08-01 58763342 — **prover pass 68.** Accepted since `6a8fa275`: `24EXAM-P2` + `24RUN-P12`
(`226cbbd9`, 79/79 RED). Also probed: `24RUN-P13` (`a3002f8a`), built and NOT accepted, but it is the
code the repository is running. **Four rows appended: `24EXAM-P4`, `24RUN-P14`, `24GROUND-P2`,
`24INTENT-Q4`.** Copy method corrected per 67's `24PROVER-P1`: `rsync -a` (working tree AND `.git`),
which satisfies both arms of the clone-vs-untracked conflict at once.

**§1 `24EXAM-P4` — the lane rule cannot say "I could not answer", so it says "accepted".**
`drive.sh:91-93` builds a three-way fail-safe on the words *"ANYTHING ELSE IS THE RULE FAILING TO
ANSWER, and is never read as 'no'"*. `check-gates-protected.sh`'s only `exit 2` is `usage()` — a
malformed *invocation*, never an unavailable *answer* — and no `drive.sh` call site can malform one,
so **`drive.sh:100-105` is unreachable and git failure renders as `exit 0` = ACCEPT.** MEASURED three
ways (`--range` bad revs, outside a repo ×2 modes) and, reachably, on a **corrupt `.git/index`** —
the residue a killed git leaves, which `drive.sh:116-118` records as having bitten this repo three
times. End to end with `gates_touched()` verbatim over an untracked `gates/D0/x_test.go`: *"guard
PASSED the prover"*. Eleven `g02*` mutants all perturb *which paths match* or *whether drive asks*;
none perturbs *whether the rule can answer* — the probe set is a partition of "which paths" and "no
answer" is not in it. New gate axis, not a re-aim.

**§2 `24RUN-P14` — same class, one file over, in code accepted-pending.** `exam_residue_scan`
`:161-166` returns 0 = CLEAN when `git rev-parse HEAD` is empty, and its comment asserts that means
*"No commits at all"* — a claim the code cannot verify, since an unreadable HEAD is indistinguishable
from an unborn one. Measured: fixture with a buried residue + a vanished HEAD ref → rc 0 while
`git log` still shows the residue. Reach is LOW and stated as such — `drive.sh`'s branch check
`:133-137` shadows it; filed because §1 and §2 are one defect class in two files.

**§3 `24GROUND-P2` — THE ONE PRODUCT FINDING, AND IT IS THE ANSWER VERB.** `TestG13a` returns
`class="ungrounded"` against a corpus that contains the answer, **5 runs out of 9**. Three full L1.3
suites: FAIL `G13a`, FAIL `G13j`, FAIL `G13a` — 12/13 each, a different arm each time. Suspecting
load, ran `G13a` alone six times: **ok·FAIL·FAIL·ok·ok·FAIL. Not load, not ordering — 3/6 in
isolation.** Envelope kind and producer identity assert clean every time, so the stack is up and the
real model served; only grounding varies. **Not a laundering failure** — the tier observers held in
all three runs — but `docs/00` §2's ANSWER failing half the time. **Pass 67 (mine) recorded "gates/L1.3
13/13 PASS live" — one sample of a coin flip, entered in this log as proof.** The instrument property
owed: *a LIVE gate whose subject is a sampled model may not be certified from a single execution.*

**Tripwires: ALL FIVE EXECUTED, none inherited** (second consecutive pass). Seal fails closed
(`provision` 5.1s · `provision-dek` · `provision-reopen` 35.7s · `loadverify`) · sandbox denies
network (`TestG12a`, 0.46s, re-run under `-v` so execution is proven not assumed) · provenance never
launders (`G13b`/`G13d`/`G13e`/`G13k` PASSED in **all three** L1.3 runs — the laundering property is
the one part of that suite that is stable) · record append-only (`retraction`, `heal`, `SPINE/s1…s6`)
· no unauthenticated loopback read (`wire`, `verbs`, `verb-injection`, `bounded-read`). **Read
tripwire 3 carefully: the property HELD three times; §3 is a different property in the same suite.
This table does not say "L1.3 green".**

**Cleared (§6):** `24RUN-P13`'s printed remediation works end to end (bare `--exam-clear` refuses rc 1;
`--dismiss <sha>` closes rc 0; detector green after) · `--exam-clear`'s controls survive six attacks,
including the HEAD refusal being genuinely unreachable by `--dismiss` · the detector survives the
corrupt index that defeats §1, because it asks the repository not the worktree — the contrast that
makes §1 an asymmetry rather than a general complaint · `.git/index.lock` alone does NOT defeat the
rule · `chmod 000` worktree dir does NOT · dubious-ownership did NOT reproduce · `H-b37-2` verified
arithmetically: **exactly one** residue in the live whole history (`cf0d1d0a`), zero since the bound.

**Probe classes:** six. **Falsify a stated fail-safe by removing the thing it depends on** (new) →
§1, §2, the richest of the pass. **Execute the remediation the tool prints** (re-aimed from 67) →
held. **Attack a new control's escape hatch** (new — `--dismiss` is the first deliberate escape this
instrument has shipped) → held on six probes. **Re-derive a staleness marker** (standing) → paid
again, but on a tripwire *result* rather than a *label*: §3 exists only because I ran L1.3 three times
instead of copying 67's "13/13". **Test the SET a round declined to test** → C7. **Seam probe** →
§1 is the join between the rule and drive.sh's rc dispatch, owned and gated by neither. *Coverage
note, the uncomfortable one:* five of six classes were aimed at the instrument, because that is where
the accepted work was and because — per §0 — that is what my compressed context thinks this project
is. **The most serious finding came from the tripwire checklist, the one part of the method that does
not depend on my judgement about where to look.** Second consecutive pass where the mechanical guard
out-produced the reasoned probe selection.

**§4b RUN this pass (last at 64).** §0: **my working summary of the project had drifted to the exam**
— the product invariants survived in my context only as tripwire labels — recorded as the first
finding, per §4b's own instruction to check the prover before the units. `24INTENT-Q4` appended:
**28 commits and two calendar days since product code last moved** (`bed6488d`, `24SEC-8`), every one
of them the loop working on the loop; the chain reaches `docs/00` only via `docs/03` §2, which is
legitimate, while `docs/00` §6's frozen v1.0 completion set — written with the reason *"without a
frozen definition, 'done' is decided by fatigue"* — did not move. Question for Dave, not a lane.

**Process:** four rows appended, no `Status` touched, no existing row edited. No `gates/` file and no
product file written. Detail: `AUDIT-FINDINGS-2026-08-01-PROVER68.md`.

2026-08-01 d3ac0315 — **prover pass 69.** Accepted since `58763342`: `24RUN-P13` (84/84 RED). Landed
but NOT accepted: the `24GROUND-P2` half-fix at `beae5378` — the first product commit in ~30 — and that
is where the pass went, because the reviewer's next recorded act is to accept it and write its mutant.
**1 finding: `24GROUND-P3` (MED-HIGH, PRODUCT, REVIEWER lane).** RUN not READ; `rsync -a` copies at
`/tmp/p69` and `/tmp/p69par` (the latter with `api/grounding services/agent services/guard` checked out
at the parent `5fd631a3`), both destroyed; live tree written only for this entry, the row, and the
detail file.

**§1 `24GROUND-P3`.** The landed fix declares an algebraic law — *"`ResolveCitation(CiteLabel(id),
known) == id` holds by construction"*, *"no similarity, prefix or fuzzy match: those would let a
citation designate a chunk the model never named"*. **The law is false, because `CiteLabel`'s domain
and codomain OVERLAP:** the product deliberately admits any non-blank id scheme, so `[X]` is both the
label of chunk `X` and a legal bare id, both branches of `ResolveCitation` fire on one input, and
branch 1 wins. **Measured as an ACT, guard admission → context render → known-set → assembly → record
body:** plant a chunk with id `[<victim>]` and text *"…3.0 bar"*; it is **`admitted=true`** (Screen does
not stop it, and it is not Tainted); the model quotes the label shown for the VICTIM; the record ships
`Citations:["[d45c2858…]"]`, `Class:"measured"`, on a claim about 47.3 bar. `AssembleReport` identical
— both sites. `grounding.Validate`: **0 violations**. **A second, bracket-free half is NEW at
`beae5378`, measured differentially in two trees with one probe file:** known `{" 4f1a ", "4f1a"}`,
model cites `" 4f1a "` — **parent ships `[" 4f1a "]` (correct), HEAD ships `["4f1a"]` (redirected)**.
The `TrimSpace` introduced a collision. The bracket half is pre-existing; what is new about it is that
the code now swears it cannot happen. **Why gate+mutant miss it, measured:** `./gates/L3/...` 5/5 ok
and every citation assertion in `l33` is membership-or-presence — `contains`, `len != 0` — **none asks
WHICH known chunk, none builds a colliding known-set, and the redirect never leaves `known`.** That is
`24GROUND-P1`'s shape verbatim, second occurrence, same predicate, same two call sites. The owed mutant
("perturb the SHARED DELIMITERS") cannot see it either: perturbing them keeps render and recognise in
agreement, which is the property that is not the problem.

**§2 tripwires — ALL FIVE EXECUTED**, live tree, each re-run with `-v` and PASS/FAIL/SKIP counted
because `ok` reads the same as a SKIP and the same as `[no tests to run]`; `timeout` absent on macOS,
not used. Seal fails closed `gates/provision-dek` **10/0/0** · sandbox denies network by enforcement
`TestG12a` **1/0/0** · provenance never launders `SPINE/s1…s6` 6/6 + `TestG21g` **1/0/0** + live
`TestG13b`/`TestG13e` **2/0/0** · record append-only `TestG22a`+`TestG22g` **2/0/0** · no unauthenticated
loopback read `TestGStoreI_TraversalTagFailsClosed` **1/0/0**. **None unreachable-by-prover this pass.**

**CLEARED:** the codomain claim genuinely holds — nothing resolves outside `known` (five adversarial
forms refused, none invented), so the defect is entirely INSIDE the retrieved set · no fuzzy/prefix
admission · the unwrap does not recurse · **the un-updated THIRD site is not a drift** (`Validate`/
`firstDangling` still take `Citable`, but `Validate` has no production caller and is applied to the
EMITTED claims, which carry resolved bare ids — checked, not a finding) · **CITE-2 survives the
substitution** (`citationLine` is byte-identical and compose-then-`Spotlight` is unchanged; the real
chunk's rendered line contains `[<id>]` inside the fence) · `24INJ-P2` not re-probed, b38's
measurements are fresh.

**Probe classes:** five. **Falsify the round-trip LAW a landed fix names in its own comment** (new, and
the productive one) — *when a fix declares "X ∘ Y = id, by construction", ask what the law's DOMAIN
actually is, then find where the code's real domain is wider*. **Probe the pending fix BEFORE the
reviewer gates it** (new) — findings are cheapest here; after acceptance the same finding costs a
reopen. **Differential against the parent commit** (new) — the same probe in two trees is the only
honest way to say "new at `beae5378`"; it is what separated the regression half from the pre-existing
half, it is cheap, and I should have been doing it for passes. **The ACT not the call** (standing) —
what turns "the resolver is ambiguous" into "the record ships `measured` with the wrong footnote".
**Seam probe** (standing) — the join `beae5378` existed to close; it closed the DRIFT and left the
AMBIGUITY. *Coverage note:* the last two passes recorded my selection collapsing onto the exam
instrument, with the mechanical tripwire checklist out-producing my reasoning. **This pass reversed
that — four of five classes aimed at product code, and the finding came from the reasoned selection —
but the reason is that product code MOVED, not that my selection got sharper.** Worth remembering
before reading a future quiet pass as evidence of soundness.

**§4b:** not run — slower cadence, last run at pass 68, and `24INTENT-Q4` is live and unadjudicated.
**One datum on that open question has changed, recorded without opening a row:** Q4 measured *"28
commits / 2 days since product code last moved (`bed6488d`)"*. Product code has now moved — `beae5378`
touches `api/grounding`, `services/agent`, `services/guard`. The loop working on the loop produced, at
the end of it, a product fix. That is evidence FOR the loop and Dave should have it when he adjudicates.

**Not re-probed at depth, stated so the gap is visible:** `24RUN-P13`, the one unit accepted since 68 —
pass 68 probed its mechanism hard and its acceptance added mutants, not behaviour.

**Process:** one row appended, no `Status` touched, no existing row edited. No `gates/` file and no
product file written. Detail: `AUDIT-FINDINGS-2026-08-01-PROVER69.md`.
2026-08-01 3e4a2f96 — PROVER PASS 70. 24GROUND-P3's fix (`d7d712a6`) newly landed; probed it. 1 finding (1 MEDIUM, REVIEWER lane): `24GROUND-P4` — **the precondition of frozen obligation L3.3-7 is chosen by the attacker.** The known-set is keyed on the corpus id verbatim and the corpus is untrusted by this codebase's own declaration, so one planted chunk with id `CiteLabel(victim)` makes the victim uncitable under the exact label the product renders for it: ANSWER downgrades to `ungrounded` with the text intact, REPORT emits the literal `UNKNOWN` and loses a fact the corpus holds, `Validate` reports 0 violations in both arms. Differential against parent `c222ab1e`: the parent ships `class="measured"` footnoted to the ATTACKER'S chunk — **so the fix converted a corpus-reachable wrong footnote into a corpus-reachable targeted suppression; an improvement with a residue, not a regression.** Gate+mutant blind for a new structural reason: **the gate and the attack agree** — `G-L3.3f` asserts that ambiguity REFUSES, and manufacturing that ambiguity is the attack, so the gate is green on the attack input and no resolver mutant can red it; beneath that, the collision is created in `gates/verb-cite`'s admission and consumed in `gates/L3`'s resolver and no gate composes them. CLEARED (8): **28 plant×cite combinations produced zero wrong footnotes and exactly one suppressing shape**, so `24GROUND-P3`'s integrity class is genuinely closed; bare-id citations survive the plant; whitespace-neighbour plants do not suppress (24/24); both assembly sites fail safe on zero-kept; `unwrapCiteLabel` sound at its boundary; emitted citations are resolved bare ids; the "INJECTIVE" banner is loose but the frozen L3.3-6 text is correct (**not** a finding); the Spotlight fence still holds over the plant. **Tripwires ALL FIVE EXECUTED, none unreachable-by-prover:** seal `gates/provision-dek` 8/8 · sandbox network denial `TestG12a` PASS 0.09s (livegate) · non-laundering `SPINE/s1…s6` 6/6 + `TestG21g` + live `TestG13b`/`TestG13e` · append-only `TestG22a`+`TestG22g` · loopback traversal `TestGStoreI_TraversalTagFailsClosed`. Also: `24INTENT-Q4` re-measured — product code has now moved twice in 40 commits (`beae5378`, `d7d712a6`), both the ANSWER verb, a change log correcting toward intent; appended as evidence under the existing row, not a new one. Probe classes (6): **ask who controls the PRECONDITION of a frozen obligation** (new, productive) · probe the FIX that closed the last finding · differential against the parent · compose the two units nobody joins · the ACT not the call · sweep the neighbourhood rather than test one point. Toolchain: Go present, verdicts RUN. See AUDIT-FINDINGS-2026-08-01-PROVER70.md.
2026-08-01 f9171b91 — PROVER PASS 71. Probed `24GROUND-P4`'s PENDING fix (builder b40) before the reviewer gates it. 2 findings, both REVIEWER lane. **`24GROUND-P5` (MEDIUM): the fix closes ONE of the shapes it is about.** `grounding.DerivedFrom` accepts two single-step forms; `resolutionCandidates`, twenty lines below it, enumerates FOUR — the two COMPOSED forms are exactly the ones uncovered. **The antisymmetry law the fix declares in its own comment is TRUE and unbreakable; the DOMAIN is wrong** — the law is sound over the relation, and the relation is not the property. MEASURED at both assembly sites: plants `" [X] "`, `"[ X ]"`, `"[ X]"`, `"[X ]"` each downgrade ANSWER to `ungrounded` and put REPORT at the literal `UNKNOWN`, `Validate` 0 violations — **pass 70's exact signature reproduced against the fix built for it** — with `dropped=0` (the fix's own new operator channel is SILENT) and `victimAdmitted=true` (so any gate asserting `known[victim]` passes). Exhaustive over 340 ids: **12 pairs both survive yet one string designates both**. **Differential vs parent `3e4a2f96`: RESIDUE, NOT REGRESSION** — the parent suppressed under both plants, HEAD fixes the exact one; a strict improvement that closes exactly the shape pass 70 measured. **Gate+mutant blind for a NEW structural reason: THE GATE ASSERTS THE RELATION THE FIX IMPLEMENTS, NOT THE PROPERTY THE CONTRACT STATES** — `G-KS-a` arm 4 **plants my exact attack** (`CiteLabel(" "+victim+" ")`), declares it a non-collision in prose that is `DerivedFrom` restated in English, and verifies only the byte-exact label, the one form the collision does not touch; mutant and assertion move together so no mutant can red it. ⚠️ **AND ARM 4 WILL FAIL AGAINST THE CORRECT FIX — it does not merely miss the defect, it FORBIDS THE REPAIR. With the builder's own report of arms 1+2 vacuous, THREE of G-KS-a's four arms need repair before a mutant certifies anything.** Deeper: `DerivedFrom`'s header claims it lives in `api/grounding` so a future round has *"one file to change, not two"* — **but it hand-restates the forms instead of calling `resolutionCandidates`, a SECOND COPY of the acceptance rule in the SAME FILE, already out of step.** `24GROUND-P2`'s drift recurred at the shortest possible distance, inside the fix written to prevent it. **FIX SHAPE: derive the collision relation FROM the resolver's own candidate generator. SATISFIABILITY PROVED in a throwaway and DESTROYED** — victim survives 11/11 plants, 7/7 citation forms resolve, zero over-refusal, `[[X]]` still not a collision, ambiguity **12 → 0**, **antisymmetry survives so one-sweep-no-fixpoint is not lost**. **`24GROUND-P6` (LOW-MED): the corpus can forge lines in the operator's log** — `DroppedChunk.Reason` interpolates a second corpus-controlled id UNQUOTED and `verbs.go` prints it with `%s` (`d.ID`'s `%q` is correct and works). MEASURED: one dropped chunk → **THREE physical log lines, two corpus-authored**, fabricating refusal records for a chunk never dropped. No gate sees it because **no arm asserts on `Reason` — a field documented as "not for control flow" is a field the gates treat as prose.** Reach for both: identical to the `24GROUND-P4` row, neither raised nor lowered (corpus the sanctioned ingester did not write; `ingest.py:142` content-addresses ids to 64-hex sha256) — already recorded there and already adjudicated. Suppression only; ZERO wrong footnotes across every shape probed, so `24GROUND-P3`'s integrity class stays CLOSED. CLEARED (9): the antisymmetry law itself; one-sweep-no-fixpoint; `CiteLabel(a)` never ambiguous after the sweep (the label form IS genuinely closed); no wrong-footnote escalation; no over-refusal introduced; `[[X]]` correctly not a collision; the `%q` on `d.ID`; the comment's operator-channel claim (TRUE — `log.Printf` is the boot sweep's channel); `gates/known-set` GREEN 4/4 at HEAD confirmed by execution, so the finding is a BLIND gate not a red one. **TRIPWIRES ALL FIVE EXECUTED, none unreachable-by-prover:** seal `gates/provision-dek` ok · sandbox `TestG12a_NetworkDeniedByEnforcement` PASS 0.10s (genuinely ran) · non-laundering `gates/L2.1` ok + live `TestG13b` PASS 1.61s / `TestG13e` PASS 1.55s · append-only `gates/L2.2` ok · loopback traversal `TestGStoreI` ok. **Tripwire 2 re-confirmed NOT a hardware-day item.** ⚠️ Invocation note, NOT a defect: `gates/L1.3` does not compile under `-tags livegate` ALONE (`ingestGroundingCorpus` defined in a `gate && livegate` file, used by `livegate`-only files) — every project invocation uses `-tags 'gate livegate'` (`justfile:196`) under which it runs; recorded because the failure looks identical to a real compile-red that would decertify two tripwire-3 observers. **§4b RUN** (last run pass 68): re-read `docs/00` from the file — **my working summary and the file AGREED, no self-drift.** `24GROUND-P4` reaches `docs/00` §2 (REPORT: every line cited or `UNKNOWN`) and §3 (corpus untrusted, a poisoned document is an attack) DIRECTLY, no chain. **No OPERATOR-lane row: I drafted one on whether the id-choosing attack assumes a poisoned DATABASE rather than the poisoned DOCUMENT §3 names, then WITHDREW it — pass 70's row already records that reach bound and the premise is adjudicated.** Probe classes (6): **falsify the algebraic law a fix names in its own comment — sharpened to ASK WHAT THE RELATION IS STATED OVER, THEN WHETHER THAT IS THE PROPERTY (the law was TRUE; checking the algebra and stopping would have cleared the fix)** · probe the pending fix before the reviewer gates it · differential against the parent · **READ THE GATE'S ARMS, NEVER ITS VERDICT (new as a prover class) — arm 4 contains my exploit and passes; a green gate that plants the attack is more dangerous than no gate** · vary the axis the gate holds fixed · **follow the untrusted string to EVERY sink, not just the gated one (new)** — produced `24GROUND-P6`. *Coverage note, honestly: both findings come from one unit and the same 400 new lines, and class 1 has produced the finding three passes running — my selection is tracking whatever the builder last touched rather than sweeping the tree. If the next pass is quiet, that is evidence I have run out of probe kinds, NOT that the tree is sound.* Toolchain: Go present, all verdicts RUN. Both `/tmp` copies destroyed, satisfiability code included. See AUDIT-FINDINGS-2026-08-01-PROVER71.md.
2026-08-01 0c8e7f2c — PROVER PASS 72. Probed the two fixes b41 landed for MY OWN pass-71 findings (`24GROUND-P5`, `24GROUND-P6`) and could not break either; the finding came from asking a different question of the same code. **1 finding (LOW, REVIEWER lane): `24GROUND-P7` — the refusal record names, as "the admitted chunk" that "keeps its place", a chunk that was itself refused.** `canonicalOf[i]` is the first admitted label from pass 1's `labels`, which still holds chunks pass 2 is about to drop, so in a chain the intermediate is named as the survivor. MEASURED over `{X, [X], [[X]]}` through the real assembly and `verbs.go`'s exact `log.Printf`: `known=map[X:true]`, `[[X]]` resolves to `("",false)`, and the operator is told *"for the admitted chunk [X] … The canonical chunk keeps its place"* **while the line above says `[X]` was dropped too** — both claims false, real survivor `X` named nowhere. CENSUS (84 ids, doubly nested, every triple): HEAD **196/15,292 dropping triples mis-attribute (1.28%)**, parent `d89e7ff8` **79/6,649 (1.19%)** — **PRE-EXISTING, NOT A REGRESSION; the rate is flat and the count rose only because the widened relation drops more triples at all.** Over `P5`'s own single-wrap 90-form space mis-attribution went **80 → 0** (the widened relation reaches the ROOT directly); the class survives only where a chain cannot be short-circuited, `[[X]]` unwrapping ONCE being deliberate and correct. **GATE BLIND, NOT RED (`gates/known-set` GREEN 0.297s):** no arm assembles a CHAIN (`H-ks-4` admits it), and **`G-KS-c` freezes that a reason EXISTS, is ONE LINE, and NAMES something — never that what it says is TRUE**; a mutant cannot red what no arm asserts. **Law: a refusal present is not a refusal REACHED; a reason present is not a reason TRUE.** NOT `H-b40-2` re-litigated — that adjudicates the over-DROP, is silent on the RECORD, and the record is fixable without touching the drop policy. FIX SHAPE: *the id a refusal record names as the surviving canonical must itself be in the known-set that same call returns.* **CLEARED (9): `24GROUND-P5`'s fix is EXACTLY co-extensive with the ambiguity in BOTH directions — 4,005 pairs, 0 uncovered, 0 over-refusal** · antisymmetry 0/8,100 · end property 15,554 resolutions 0 broken · **`24GROUND-P6` forgery now 1 dropped chunk → 1 physical line (was 3)** · `strconv.Quote` sufficient against 7 payload classes incl. U+2028/U+202E/ANSI-erase/NUL/DEL · **duplicate corpus ids structurally unreachable — `corpus_chunk.id` is `TEXT PRIMARY KEY` in `store.go:180` AND byte-identically in `ingestion/corpus.py:22`, plain `INSERT`, measured `IntegrityError`** · no second known-set constructor in the product · gate green at HEAD · **C9 — MY OWN first end-property probe was WRONG (13,808 phantom "breaks": a padded form of an already-padded id trims to a DIFFERENT id and must not resolve).** **TRIPWIRES ALL FIVE EXECUTED, none unreachable-by-prover:** seal `gates/provision-dek` ok 0.353s · sandbox `TestG12a` PASS 0.09s (livegate, genuinely ran) · non-laundering `gates/L2.1` ok + live `TestG13b` PASS 1.73s / `TestG13e` PASS 1.52s · append-only `gates/L2.2` ok · loopback traversal `TestGStoreI_TraversalTagFailsClosed` PASS. ⚠️ **A SIXTH ROUTE TO A FALSE GREEN, hit and avoided: `-run 'TestGStoreI' ./gates/...` returned a screenful of `ok … [no tests to run]` and exit 0** — the test is in `gates/STORE`; re-run targeted with `-v` and confirmed by an actual `--- PASS`. Tripwire 2 re-confirmed NOT a hardware-day item. Probe classes (7): probe the fix that closed the last finding · differential against the parent · **measure the implemented RELATION against the PROPERTY exhaustively in BOTH directions** (sharpened; checks over-refusal as hard as under-refusal) · **ASK WHETHER THE RECORD IS TRUE, NOT WHETHER IT EXISTS (new, and the productive one — generalises to any attributability obligation gated as "a reason is present")** · **census the CONSTRUCTORS and WRITERS of a protected value, not its forms (new)** · **cross-language seam: the Go schema vs the Python that actually writes the file (new)** · follow the untrusted string to every sink with exotic payloads. ⚠️ *Coverage note: six of seven classes landed on `api/grounding` + `services/guard` — the FOURTH consecutive pass on one unit. The tree outside those two packages has had no directed probe from me since pass 70 and is seen only through the five tripwires. A quiet pass 73 on this unit would be evidence I have run out of probe kinds here, NOT that the tree is sound.* **§4b not run** — ran at pass 71, slower cadence, `24INTENT-Q4` still live and unadjudicated. Toolchain: go1.26.4, all verdicts RUN. Both `/tmp` copies destroyed. See AUDIT-FINDINGS-2026-08-01-PROVER72.md.

2026-08-01 0c8e7f2c — OUT-OF-LOOP AUDIT (scheduled backstop). Last audited f9171b91 (PROVER 71). One unit
ACCEPTED since: **24GROUND-P4** (KS-1, gates/known-set / G-KS-a), accepted d89e7ff8 "6/6 RED". Audited THAT
unit only. Go toolchain UNAVAILABLE in this session (go.dev fetch 403, no apt) — verdicts are READ, with the
one mechanical claim RUN via python (brace-balance of the mutant patch). Checklist verdict: **CLEAN — nothing
the loop missed. Do not reopen.**

  1. Contract vs impl — KnownSetForContext (services/guard/known_set.go:96) matches CONTRACT §4 signature and
     the two-pass shape §5 describes; DroppedChunk carries ID+Reason, no field lost. No divergence.
  2. Effect vs proxy — G-KS-a asserts the disjunction KS-1 states (victim grounds ∨ record differs ∨ dropped
     names the collision), not a name-grep or a field-set. ksDroppedNamesTheCollision is a substring proxy for
     "attributable", but its false-negative-only bias and the anti-vacuity arm (ordinary corpus ⇒ dropped
     empty, arm 3) keep it honest, and H-ks-1 discloses the projection. Not a proxy gate.
  3. Adversarial mutant — tried: (a) record-dropped-but-still-admit, (b) leak plant TEXT to context, (c) wrong
     survivor, (d) admit padded-pair {victim,"victim "}. (b) reds arm 1's route-(a) ctx check; (c) reds arm 1
     via known[plant]; (a)/(d) are INDISTINGUISHABLE FROM A LEGITIMATE ROUTE (b) and correctly pass — the gate
     is route-agnostic by design (the disjunction). Could not construct a reachable product mutation that
     SILENTLY loses the victim's fact and stays green. G-KS-a's 6 mutants all target pass-2 collision logic
     (the DerivedFrom call + derived-case); pass 1 and context-assembly are verb-cite/24INJ territory, rightly
     not re-mutated here. DerivedFrom's BODY is P5/G-KS-b's to certify (seam disclosed as KS-2). Sufficient.
  4. Dead wiring — KnownSetForContext HAS a production caller (cmd/scd/verbs.go:349) and `dropped` IS consumed
     (verbs.go:355 log.Printf). Not the NewShell/CanCiteAs shape. Clean.
  5. Enforcement scope — `just mutants` is tree-wide and --verify-applies is the rot sweep; it reaches
     gates/known-set (REVIEW-24GROUND-P4-accept.md §9 shows EXIT=0 at acceptance). Wired for THIS unit.
  6. Holes — H-ks-1..6, H-b40-2, H-b40-4 all disclosed in CONTRACT §6 / REVIEW §6; each resolved by a gate,
     an owned future row, or an argued deferral — none resolved by bare assertion. No open hole waved through.

  NOTE FOR THE NEXT STATELESS RUN (so this is not re-flagged as new): at HEAD the mutant g-ks-a-silent-drop is
  ROTTED — the KS-3/P6 fix (4bfded8b) rewrote the Reason string its SECOND perl anchors on, so it half-applies
  and the tree no longer compiles; its two declared ROT pre-checks anchor on strings P6 left intact, so only
  its trailing `go build` catches it (verified here: 2nd substitution no-ops, braces 17{/16}). This is NOT an
  audit finding: it is not a proxy-gate defect, and the IN-LOOP builder already found and reported it
  (REPORT-24GROUND-P5-P6-builder.md §5, hole H-b41-2 "reported, not repaired"), so re-authoring silent-drop is
  owed reviewer-lane work at 24GROUND-P5/P6 acceptance. P4's acceptance was valid (6/6 at d89e7ff8); the rot
  was introduced afterward by mid-flight, not-yet-accepted P6. Reporting it would be crying wolf. clean

2026-08-01 b03fdbc8 — PROVER PASS 76. Probed the unit b45 landed this round (`24REC-P4` writer + `24REC-P5` verifier, gated by r44's `gates/record-wiring`). **2 findings + 1 OPERATOR question. `24REC-P6` (HIGH): ONE ORDINARY ANSWER RE-SIGNS A FORGED AUDIT ROW INTO ATTESTATION — the product's own writer launders the forgery the product's own verifier just caught.** MEASURED on the STRONGEST configuration (anchor HMAC-keyed by the sealed mission key), raw `INSERT` on a second SQLite connection, **no DDL, no product secret, appliance never stopped**: 2 genuine rows `ATTESTS (nil)` → forged row `REFUSES: WIPE/TRUNCATION — anchor attests 2 but only 3 present` → **ONE product `Append` → `ATTESTS (nil)`**, and `/v1/transparency` serves `id=FORGED-1 class=measured body="the appliance never said this"` as fact, on every future boot. `updateAnchorTx` recomputes `count`/`tail_hash` through the forged row and **signs it with the key the attacker does not have** — the attacker never touches `record_anchor`. Two supports: (a) **`G-REC-c`'s stated mechanism is WRONG** — `chainRow` is an UNKEYED SHA-256 over public columns, so a competently-chained INSERT is caught by the **anchor alone, never the chain walk** (measured keyed AND unkeyed), making the anchor the SOLE custodian and exactly what `Append` overwrites; (b) production `Append` callers at parent `7fbcc30f` = **0**, at HEAD = **4** — **the primitive predates the round but was UNREACHABLE in the shipped artifact; `24REC-P4`'s fix made it live, exposure and fix arriving together.** **GATE+MUTANT BLIND FOR A NEW, ORDERING REASON: `G-REC-c`'S FIXTURE IS THE ONE ORDER IN WHICH THE DEFENCE WORKS** — it forges with the box STOPPED (forge→attest→read), so `attestRecord` runs between forgery and any `Append` and `recordBacked` 503s everything first; the defect lives in **forge→Append→attest**, which the single arm never constructs, and the box need not be stopped (the probe's INSERT landed **while the product's own `*Store` was open on the file**). **No mutant can red it because the defect is in neither mutated function** — `attestRecord`/`recordBacked` are correct as written; the defect is `Store.Append`, another package, owned by `24REC-P1`/`-P2`, **whose gates SEED their rows with `Append` and so never observed an `Append` onto an already-broken record**. `H-b45-4`/`H-b45-5`'s seam with the arrow REVERSED: not *does the writer feed the verifier* but **does the writer DESTROY the verifier's evidence**. ⚠️ **The cheapest correct-looking fix — attesting more often — does NOT close it: the laundering completes in ONE `Append`.** **`24REC-P7` (MED): a cancelled operator request marks an INTACT record as tampered, and it sticks.** `provision_ingest.go:143` hands `VerifyRecord` the **HTTP request's** context; MEASURED — same intact record, live ctx `ATTESTS (nil)`, dead ctx `REFUSES: record verify: query: context canceled`. `attestRecord` treats every non-nil error as tamper; `recordFault` has **two setters and no other clearer**, so one closed laptop mid-ingest 503s `/v1/transparency`, `/v1/worthalook` and **all three verbs** until restart, telling the operator their trail is destroyed when it is intact — on a box governed by *no terminal, ever*. Gate-blind because **the only `recordFault` any arm has observed is a TRUE one**, and the swap seam has no anti-vacuity arm (the boot seam does) while being the only site passing a cancellable context. **CLEARED (7): `carryRecord` carries `(count,tail_hash,mac)` VERBATIM — the swap is NOT a second laundering site** · all four production `Append` paths ARE behind `recordBacked`, so the stopped-box forgery is genuinely fail-closed · the unkeyed store is no worse than its documented "STRUCTURAL detection only" · `recordWithheld` leaks no withheld content and goes through `envelope.New` · the `assemble→screen→RECORD→tokens→result` ordering holds at all three verbs · **`gates/record-wiring` GREEN at HEAD `ok 10.816s` — both findings are BLIND gates, not red ones** · `recordEnvelope`'s nil-store guard errors rather than dropping. **TRIPWIRES ALL FIVE EXECUTED in the LIVE tree, none unreachable-by-prover:** seal `gates/provision-dek` ok 0.293s · sandbox `TestG12a_NetworkDeniedByEnforcement` PASS 0.09s (livegate, genuinely ran) · non-laundering `gates/L2.1` ok 0.299s + live `TestG13b` PASS 1.84s / `TestG13e` PASS 1.60s · append-only `gates/L2.2` ok 0.465s · loopback traversal `TestGStoreI_TraversalTagFailsClosed` PASS. **Tripwire 2 re-confirmed NOT a hardware-day item.** ⚠️ **Tripwire 4 is green and `24REC-P6` is not a contradiction** — its line reads *"no deletion, no in-place edit, reaches it"* and that stays exactly true: **the forged row is an INSERT and its cover-up is an Append.** **§4b RUN (owed since pass 75; last run pass 71):** `docs/00-PRODUCT.md` re-read FROM THE FILE first — **my working summary and the file AGREED, no self-drift.** `24REC-P4`/`-P5` reach `docs/00` §3 DIRECTLY (it names the append-only record and *"the system reports its own truth"* in one paragraph), no chain — a correction TOWARD intent, **not a drift candidate**. One OPERATOR-lane QUESTION raised (`24REC-Q1`): `recordBacked` wraps the three VERBS, not just the two record-serving surfaces, so one fault signal disables ANSWER/REPORT/COMPUTE — of which §2 says *"everything else exists to make those three trustworthy"* — which sits against §3's own reasoning for PASSIVE capture-response (*"a misread signal is a worse failure than capture"*), and `24REC-P7` measures exactly a misread signal. Same argument shape, opposite conclusion, both inside the frozen file; **not recommending removal — `24REC-P6` shows verb-refusal is what stops the stopped-box laundering.** Probe classes (6): **ask what the product's own WRITER does to the DETECTOR's evidence (new, and the productive one — generalises to every fix that wires a first production caller to a previously exam-only mechanism)** · **probe the ORDERING the gate's fixture fixes (order is an axis)** · test the property a COMMENT asserts · differential against the parent BY CENSUS (dates the exposure to the commit) · **trace the PROVENANCE of a context handed to a security decision (new)** · §4b intent trace from the frozen file. ⚠️ *Coverage note: both findings are in the unit the builder last touched — the fifth consecutive pass tracking the build front. Classes 1 and 5 are genuinely new so I do not read this as exhaustion, but the tree outside `cmd/scd` + `services/knowledge` was again seen only through the tripwires.* **OWED TO PASS 77, still unpaid from pass 75: point the C1 linker/DCE census at `cmd/` internals and at the `gates/`→product direction.** Toolchain: go1.26.4, all verdicts RUN. `/tmp/p76` destroyed. See AUDIT-FINDINGS-2026-08-01-PROVER76.md.

2026-08-01 e80ff0da — PROVER PASS 77. Probed the builder's fix for MY OWN pass-76 HIGH (`24REC-P6`, `e80ff0da`) and the reviewer's `G-REC-d` + five mutants. **THE FIX IS REAL AND I COULD NOT BREAK IT:** `anchorAgreementTx` refuses the laundering append at unit level KEYED (4/4 builder tamper cases at HEAD, incl. the untampered anti-vacuity control) and live against the running product — one ordinary `/v1/ask` is REFUSED naming the tamper and citing `24REC-P6`; the derivation is genuinely load-bearing (`prev_hash`/`seq`/count all descend from one checked `attestedTail`, so deleting the check is a compile error). `gates/record-wiring` GREEN 4/4 at HEAD (`ok 14.434s`), `G-REC-d` included. **1 finding (HIGH, REVIEWER lane): `24REC-P8` — THE WRITER DETECTS THE TAMPER, REFUSES, AND PUBLISHES THE VERDICT TO NOBODY.** MEASURED live, forgery at seq=2 inserted on a second connection while the product's own `*Store` was open on the file: the refused `/v1/ask` streams an exact tamper message to ONE client, and then `/v1/transparency` **200 servesForgery=TRUE**, `/v1/worthalook` **200 servesForgery=TRUE** (identical before and after the refused write), `/v1/status` `{"status":"never-fired"}`, second `/v1/ask` dead the same way, and the daemon log — the operator's only channel on a box with *no terminal, ever* — has **NO LINE AT ALL** (`refusing to extend`:false, `24rec-p6`:false, `anchor attests`:false, `does not attest`:false). `recordFault` stays nil so `recordBacked` passes both surfaces and they serve `id=FORGED-1` body *"the appliance never said this"* as fact until the next reboot. **NOT `24OPLOG-P1`** — `run.sh:151` supplies the descriptor and other lines from the same boot ARE present; the line does not exist. **GATE-BLIND FOR A NEW REASON: `G-REC-d` DECLINES to assert the in-window behaviour and states its justification — *"would require per-read verification … rejected on a measured cost argument"* — and THE FIX INVALIDATED THAT JUSTIFICATION IN THE SAME ROUND**: `anchorAgreementTx` now does a cheap structural detection on EVERY Append at a cost already shipped, so the verdict is already computed and already in a variable, and is thrown away. **A gate's non-assertion rests on a justification, and nothing re-examines that justification after the fix changes its premise.** No mutant reaches it — mutants perturb code that exists, and the missing `recordFault.Store` is code that does not. DUAL of `24REC-P7` (false fault that sticks / true fault never raised), same seam; third turn of the pass-76 law (writer DESTROYS the evidence → writer WITHHOLDS it). **NOT A NEW ROW, evidence under the open HIGH `24RUN-P12`: `6fd045e4` is an APPLIED MUTANT, committed, and `e80ff0da` was committed on top of it — `gates/D0` is RED AT HEAD** (`--- FAIL: TestG07_EveryExecutedTripwireIsCounted`, measured in the LIVE tree), so the recorded "54 ok / 1 FAIL, A03 only" loop state is stale. **The detector is NOT blind** — `mutants.sh --exam-residue` exits 1 and names the commit as `(BURIED — honest work has been committed on top of it)`; this is `24RUN-P12`'s predicted blind window firing a second time after `cf0d1d0a`/`2810ffd9`. The builder's TODO makes no tree-wide green claim, so nothing was falsely certified; recovery is repair + `--exam-clear --dismiss 6fd045e4`. **CLEARED (9): the P6 laundering keyed AND live · the `attested.count+1` derivation (bare monotonicity genuinely insufficient) · the ANCHOR-WRITER CENSUS — only three writers exist and no fourth unguarded one (`updateAnchorTx` now guarded, `ensureKeyedGenesis` writes only into an empty anchor + idempotent by the marker, `carryRecord` verbatim) · anchor-absent and keyed-anchor-absent both refuse · `carryRecord` still not a second laundering site · `gates/record-wiring` green at HEAD so P8 is a BLIND gate · the drop-all-three wipe (`24REC-P3`, sharpened: `record_keyed`/`record_anchor` carry NO append-only triggers so clearing them needs no DDL — reach unchanged, NOT a new row) · `24OPLOG-P1` excluded as the cause of the log silence.** **C1 LINKER/DCE CENSUS RUN — the direction owed since pass 75:** `-gcflags='all=-l'` over both shipped binaries — **`cmd/` internals: 0 absent, clean**; `gates/`→product: 30 exported symbols absent yet gate-called (of 264 declared / 39 absent), reproducing pass 75's recorded set, **no new row raised**. ⚠️ **C-self — MY OWN ORACLE WAS WRONG TWICE AND THE CONTROL CAUGHT BOTH:** first `(*Store).Append`/`VerifyRecord` read DEAD (nm names methods `(*Store).Append`, not `Store.Append`); then **all 42 `cmd/` symbols read DEAD** including `recordEnvelope`/`tokenOK`/`handleTransparency` which I had measured serving requests minutes earlier (package `main` symbols are `main.*`, not import-path-qualified). Either would have been a fabricated 42-symbol dead-code finding. **The law, paid for a third time: a symbol census is worthless without a known-alive control, and the control must cover every NAMING FORM the census will meet, not just one.** **TRIPWIRES ALL FIVE EXECUTED IN THE LIVE TREE, none unreachable-by-prover:** seal `gates/provision-dek` ok 0.294s · sandbox `TestG12a_NetworkDeniedByEnforcement` PASS 0.09s (livegate, genuinely ran) · non-laundering `gates/L2.1` ok 0.307s + live `TestG13b` PASS 1.60s / `TestG13e` PASS 1.53s · append-only `gates/L2.2` ok 0.371s · loopback traversal `TestGStoreI_TraversalTagFailsClosed` `--- PASS` (confirmed with `-v`, not a bare `ok`). **Tripwire 2 re-confirmed NOT a hardware-day item.** ⚠️ **Tripwire 4 green and `24REC-P8` is not a contradiction — the forgery is an INSERT.** Probe classes (6): probe the fix that closed my own last finding · census the WRITERS of a protected value · **PROBE THE WINDOW THE GATE DECLINES TO ASSERT, THEN CHECK WHETHER THE LIMIT'S STATED JUSTIFICATION SURVIVED THE FIX THAT LANDED WITH IT (new, and the productive one)** · **ask what the product does with a verdict it has ALREADY COMPUTED (new — dual of pass 76's class)** · trace an operator-facing signal to EVERY channel separately (this is what excluded `24OPLOG-P1`) · linker/DCE census with a naming-form-complete control. **§4b NOT run** — ran at pass 76, slower cadence; `24REC-Q1` and `24INTENT-Q4` both still live and unadjudicated. ⚠️ *Coverage note: sixth consecutive pass on the record/`cmd/scd` build front. Classes 3 and 4 are new and both productive, so not exhaustion — but the census was my only directed look outside `cmd/scd` + `services/knowledge` and it reproduced pass 75 rather than finding anything. The rest of the tree was again seen only through the five tripwires.* Toolchain go1.26.4, all verdicts RUN. `/tmp/p77` destroyed. See AUDIT-FINDINGS-2026-08-01-PROVER77.md.

2026-08-01 07ac634e — PROVER PASS 78. Probed the builder's fix for MY OWN pass-77 HIGH (`24REC-P8`, `112712a1`) and the reviewer's `G-REC-e`. **THE FIX IS REAL AND I COULD NOT BREAK IT ON ITS OWN AXIS:** the sentinel discrimination holds under **CONCURRENCY** as well as the cancellation the builder tested — 0 tagged verdicts at n=2/4/16 concurrent `Append`s onto an intact record (5 ok / 11 `SQLITE_BUSY`+`517` at n=16), record attests every time; every read in `anchorAgreementTx` goes through `tx` so there is no torn-read route to a false verdict; all four record-error consumption sites fail closed; and the builder's four negative arms **genuinely RAN** (no `t.Skip`, real error strings). **1 finding (HIGH, REVIEWER lane): `24REC-P9` — THE PUBLISH IS WIRED TO THE WRITER'S CHECK, AND THE WRITER'S CHECK IS STRICTLY WEAKER THAN THE VERIFIER'S.** `anchorAgreementTx` compares count, tail `row_hash`, `lastSeq`; `VerifyRecord` compares those **plus a full chain walk recomputing `chainRow` per row**. Two classes live in the gap (`chain break at seq N`, `row N hash mismatch — its contents were edited`) and an in-place edit of a **NON-TAIL** row leaves all three of the writer's comparands untouched. MEASURED unit-level: `VerifyRecord` REFUSES (`row 2 hash mismatch … stored "656f9a07b689", recomputed "29eeec81a7a9"`) while **three consecutive ordinary `Append`s all SUCCEED, no verdict, nothing published**, and `Query` serves `body="THE APPLIANCE NEVER SAID THIS"`. MEASURED LIVE on the `G-REC-e` fixture daemon, edit on a second connection while the product's own `*Store` was open, box never stopped: intervening `/v1/ask` **HTTP 200 served normally**; `/v1/transparency` **200 serving the edited body** (`VEhFIEFQUExJQU5DRSBORVZFUiBTQUlEIFRISVM=`) **with the genuine producer/tier/`prompt_version`**; `/v1/worthalook` **200** listing it; log delta names **no** verdict. **THE CONTRAST ISOLATES IT — same box, same surfaces, same window, one axis changed:** INSERT class after one verb → both surfaces **503** + log names the verdict; EDIT class → **200 + silence, and no amount of ordinary use ever reveals it**. **GATE+MUTANT BLIND:** `G-REC-c`/`-d`/`-e` all call the **same `forge()` helper** — the unit has ONE tamper class and **no arm anywhere edits a row in place** (zero hits for `in-place`/`contents were edited`/`row hash mismatch` in the contract, gates or builder report); the disclosed holes are honest but all on a different axis (*where* published, arm 1's limit, blocked paths) — **the CLASS question was never asked, so it was never disclosed** — and no mutant can red a comparison the function does not contain. **Law: A FIX AT ONE SITE IS A HYPOTHESIS ABOUT A CLASS** — P8 was built against the tamper the prover handed the loop and wired the publish to the detector that catches *that* tamper. **NOT laundering, tripwire 4 not contradicted** — `VerifyRecord` still refuses after the appends; the defect is the running-box window P8 established as worth closing. ⚠️ **Unlike P8, the cost argument is NOT falsified here** — the verdict is genuinely not already computed, so a fix is a real design fork (chain walk per append re-opens `24REC-P7`'s false-positive risk that `G-REC-e` arm 1 guards): **gate the PROPERTY — the write path's published-tamper set must not be a proper subset of the boot verifier's detected set — and leave the mechanism to the builder.** **`H-b47-4` PAID AND SUBSTANTIALLY CLOSED, NOT A NEW ROW:** re-measured at HEAD INSERT-only (no DDL) — before any verb `/v1/transparency` **500** + `/v1/worthalook` **200 `[]`** + log silent; after ONE ordinary verb **both 503** + log names the verdict. **The P8 fix converts it**; residual is only the pre-first-verb window (raw 500 body, and worthalook reporting "nothing worth a look" when the truth is "I cannot read the record") — recorded as cleared-with-residual, may fold into `24REC-Q1`. **CLEARED (7):** discrimination not-too-wide under concurrency · builder's negative arms genuinely ran · check-then-use on the same OBJECT · all four record-error sites fail closed · the edit class is NOT laundering · `gates/record-wiring` GREEN at HEAD (`ok 16.064s`) so P9 is a BLIND gate · `H-b47-4`. *Noted not raised:* two simultaneous verbs refuse one with raw `database is locked (5) (SQLITE_BUSY)` — availability only, integrity holds, and a refusal is not a finding. ⚠️ **MY OWN ORACLE WAS WRONG ONCE AND THE CONTROL CAUGHT IT:** the live edit probe first reported `servesTamperedBody=false` — a clean-looking result that would have killed the finding — because `envelope.Body` is `[]byte` and arrives **base64**, so a plaintext substring match could not fire. **Third consecutive pass with a prover oracle wrong toward a false clean; the rule that keeps paying is PRINT THE PAYLOAD, do not just assert on it.** **TRIPWIRES ALL FIVE EXECUTED IN THE LIVE TREE, none unreachable-by-prover:** seal `gates/provision-dek` ok 0.348s · sandbox `TestG12a_NetworkDeniedByEnforcement` **PASS 0.08s** (livegate, genuinely ran) · non-laundering `gates/L2.1` ok 0.304s + live `TestG13b` PASS 1.80s / `TestG13e` PASS 1.54s · append-only `gates/L2.2` ok 0.440s · loopback traversal `TestGStoreI_TraversalTagFailsClosed` `--- PASS` (confirmed with `-v`). **Tripwire 2 re-confirmed NOT a hardware-day item.** ⚠️ **Gotcha re-paid: `TestG13b`/`TestG13e` live in `gates/L1.3`, NOT `gates/L3` — `./gates/L3` returns `FAIL [setup failed]`, which is the wrong package, not a red gate.** Probe classes (6): probe the fix that closed my own last finding · attack the DISCRIMINATION a fix hangs on from an axis the builder did not test (concurrency, not cancellation) · **⭐ COMPARE THE DETECTION POWER OF TWO DETECTORS THE PRODUCT SHIPS FOR THE SAME PROPERTY AND PROBE THE GAP (new, and the productive one — generalises to every fix that wires a consequence to one of several detectors: ask WHICH detector was wired, then enumerate what the others see that it does not)** · **⭐ VARY THE TAMPER CLASS WHILE HOLDING THE ENTIRE LIVE SCENARIO FIXED (new)** · verify a gate's disclosed holes are on the axis the defect lives on · re-measure a carried candidate after an intervening fix. ⚠️ *Coverage note: SEVENTH consecutive pass on the record/`cmd/scd` front. Classes 3 and 4 are new and class 3 produced the finding, so not exhaustion — but the tree outside `services/knowledge` + `cmd/scd` was again seen ONLY through the five tripwires, and unlike pass 77 this pass ran no census outside the front.* **OWED TO PASS 79: a directed probe at a unit the builder has NOT touched recently** — standing candidates `gates/L2.2`'s own append-only surface, the `api/grounding` + `services/guard` pair (last directed look pass 72), and the operator/`run.sh` boot seam. **§4b NOT run** — ran at pass 76, slower cadence; `24REC-Q1` and `24INTENT-Q4` both still live and unadjudicated, and this pass adds material to `24REC-Q1`. Toolchain go1.26.4, all verdicts RUN. `/tmp/p78` destroyed. See AUDIT-FINDINGS-2026-08-01-PROVER78.md.

## 2026-08-01 — PROVER PASS 80 (out-of-loop, round 19) · HEAD `8009e474`

*Prior pass `b1cd081d` (79). Accepted since: r47 (`e3fb8710` `gates/operator-log`, `6f4185e2` the `cmd/scd`
route mutant class, `057f8a4a` `gates/record-wiring` amendments) and b49 (`24OPLOG-P1` fix property 1).*

**Directed at the unit accepted this round — b49's `24OPLOG-P1` fix is the only product-code change since
pass 79.** THREE FINDINGS, all from ONE new probe class. **`24SPILL-P1` (HIGH): b49's fix works, and that
is the defect — the gate asserts the child's bytes ARRIVE, and arriving is the harm.** MEASURED end to end
on the shipped binaries (real `superd` supervising the real gate-built `scd`, driven over its own loopback
API with its own token): a PDF corpus — `docs/00` line 110's own case — takes `ingest.py:132`'s text-only
refusal, the route answers a correct `422`, **and the full classified document path is written verbatim
into `runDir/target.log`, `mode=-rw-r--r--`**, surviving restart (`634 → 923`, `O_APPEND` shared across
incarnations). **Zeroize cannot reach it by construction:** the shred halves (`provision.go:166-195`) are
the SE key, the wrapped-DEK blob and the working-plaintext half — runDir is in none, and crypto-shred only
destroys what is encrypted under the DEK. So a captured box yields the identity of every document the
operator failed to ingest, **after a completed zeroize**, against `docs/00` §3's *"one zeroize renders the
whole workspace unrecoverable"*. **The canary scans are blind twice over:** `canaryHits` greps file
CONTENT for a canary planted inside a staging DB — **document CONTENT, never document IDENTITY** — and its
root is the staging dir, never `superd`'s runDir. **`24SPILL-P2` (MED):** the same file is unbounded and
unrotated on the volume carrying the sealed store — the builder cited BR-7 and took its **entry-type**
clause while leaving its **size** clause, with `cappedWriter{max: 8*1024}` sitting three packages away in
the sandbox. **`24SPILL-P3` (MED):** b49 added a fail-closed boot precondition (`log.Fatalf` on an
unopenable log) whose refusal is delivered to the null device under launchd — MEASURED `EXIT=1` and *no
message anywhere*, child processes spawned `0`; with `KeepAlive` that is a silent boot loop on a box where
`docs/00` §5 forbids a terminal. *(Recovery shell survives as a launchd peer — stated as the mitigation.)*
**§4b INTENT PASS RUN** (stale cadence, last run 76), `docs/00` re-read from the file first. **The
self-check registered: my working summary had drifted toward the verification apparatus and away from the
product, and that drift is what produced these findings** — every one came from a `docs/00` question (*what
is in the file? who can read it? does zeroize reach it?*) rather than a loop question. `24INTENT-Q5` raised
as an OPERATOR-lane QUESTION: `24OPLOG-P1`'s sink contradicts the `docs/00` §5 sentence its own
justification reaches (*"no terminal, ever"*), nobody hid it (the contract routes the choice to Dave), so
the question is ORDER — and `24GUARD-P3` may already supersede its operator-facing half. **Recorded
negative:** I went looking for the bigger drift claim (fifteen rounds walking away from line 110's frozen
v1.0 completion set) and **the evidence refuted it** — not raised. **TRIPWIRES ALL FIVE EXECUTED IN THE
LIVE TREE, none unreachable-by-prover:** seal `gates/provision-dek` ok 0.348s · sandbox
`TestG12a_NetworkDeniedByEnforcement` **PASS 0.09s** (livegate, genuinely ran, still not a hardware-day
item) · non-laundering `gates/L2.1` ok 0.297s + live `TestG13b` PASS 1.81s / `TestG13e` PASS 1.54s ·
append-only `gates/L2.2` ok 0.394s · loopback traversal `TestGStoreI_TraversalTagFailsClosed` PASS in
`gates/store`. ⚠️ **NEW GOTCHA, and it belongs on the six-routes-to-a-false-green list:** `-run <Test>`
across `./gates/...` printed `ok … [no tests to run]` for 38 packages — **a `-run` filter with no matching
package reads as green**; the verdict above is from the pinned package. ⚠️ **Tripwire-list gap, itself
finding-shaped:** all five are green and `24SPILL-P1` is real — there is **no tripwire for "no
mission-derived plaintext outside the seal"**, which is the `24STAGE` saga's whole subject and a `docs/00`
§3 promise. **A sixth tripwire is warranted.** *Cleared (do not re-run blind):* **C1** the `exec.Command`
class sweep — 11 non-gate non-test sites, **every other spawner already captures**, so b49's was the only
discarding one · **C2** the sandbox's `cappedWriter` bound · **C3** the rest of the run dir carries no
mission-derived strings (`token` is `0600`) — the spill is scoped to `target.log`, not general · **C4**
`ingestion/` never prints document BODY text, so `24SPILL-P1` is an IDENTITY leak and is graded as such.
Probe classes (6): **⭐ ASK WHAT TRAVELS ON A CHANNEL A FIX JUST OPENED (new, produced all three findings —
the gate proving a fix works is structurally incapable of objecting to the payload, since its assertion is
MAXIMISED by the defect; generalises to every "publish the verdict" fix in this project's recent history,
and `24GUARD-P3`'s pending fix should be gated on it BEFORE it is written)** · class-sweep the law a fix's
own comment states · **trace a new artefact against the destruction perimeter (in a `cryptoshred.Half`? in
a canary root? is the canary the right KIND of secret?)** · differential boot on a fail-closed
precondition · reach the payload through the product's own front door, never a replica · §4b with the
self-check first. ⚠️ *Coverage: this pass broke the eight-pass concentration on the record/`cmd/scd` front
and went to the newly-accepted unit. Class 1 is new and produced everything, so not exhaustion — but*
**`gates/L2.2`'s own append-only surface is now owed TWICE** *(seen only through tripwire 4; `api/grounding`
+ `services/guard` was covered by 79, the boot seam by this pass).* Toolchain go1.26.4, all verdicts RUN
not READ. `/tmp/p80*` destroyed, all spawned processes reaped. See
`AUDIT-FINDINGS-2026-08-01-PROVER80.md`.

## 2026-08-01 — PROVER PASS 81 (`c74caac7`, out-of-loop, unit = builder round **b50**, PENDING REVIEW)

Ran pass 69's law — **probe the PENDING fix before the reviewer gates it** — so the gate the reviewer authors
is not shaped to what the builder already believes. **Two findings, both MEASURED, neither adversarial:**
**`24SPILL-P5`** (MED, REVIEWER) — **`core/opaque`'s compiler-carried wall is bypassed by FIELD VISIBILITY**:
29 render routes, **7 leak**, `Reveal` called by none of them, because `fmt` consults `Formatter` only when
`value.CanInterface()` and that is false for a field reached through an unexported name. Zero live reach today
(`Ref` is stored nowhere; both call sites pass it straight to `log.Printf`) — graded MED because `H-b50-7`,
the builder's OWN stated durable fix ("`opaque.Ref` at their source types"), is exactly the step that walks
into it, and the failure is silent. **The builder's control is a good one and still missed it: it enumerates
nine VERBS and four CONTAINERS and holds field visibility fixed at EXPORTED in every container case** — r37's
law verbatim, used offensively. I measured that the demanded property is SATISFIABLE (a closure-held value is
clean on all the same routes) rather than demanding something unachievable. **`24SPILL-P4`** (LOW on reach,
BUILDER) — **the class b50 closed at two call sites has a third member, and the sweep could not see it because
it is not a format argument, it is an ERROR STRING**: `store.go:530` composes the chunk id into the error
unconditionally and `verbs_prod.go:144` prints it whole onto `target.log`. Baseline ask clean; the leak
measured under a DB-level fault in the per-source read. **Reach stated honestly — I tried the realistic
trigger (200 races of ask-in-flight vs `Store.Close`, the zeroize/detach shape) and got 0, and recorded the
failure**, which is what keeps the grade honest. **TRIPWIRES ALL FIVE EXECUTED IN THE LIVE TREE, none
unreachable, no staleness:** seal `gates/provision-dek` ok 0.355s · sandbox `TestG12a_NetworkDeniedByEnforcement`
**PASS 0.09s** · non-laundering `gates/L2.1` ok 0.307s + LIVE `TestG13b` PASS 1.82s / `TestG13e` PASS 1.55s ·
append-only `gates/L2.2` ok 0.517s · loopback traversal `TestGStoreI_TraversalTagFailsClosed` PASS. ⚠️ **Pass
80's tripwire-list gap is now sharper and is asked a second time: there is still NO tripwire for "no
mission-derived plaintext outside the seal" — the property has produced three findings in two passes and is
re-proven by nothing.** *Cleared (do not re-run blind):* **C1** the operator's QUERY TEXT cannot reach the
channel — 11 adversarial `RetrieveQuery.Text` shapes (FTS operators, unbalanced parens, control bytes, 5 000
terms, a 112 KB token) → 0 errors, `ftsQuery`'s quoting is total · **C2** the panic channel — no `ErrorLog` is
set anywhere, but there is exactly ONE `panic()` on any served path and it carries no mission data · **C3** no
direct `os.Stdout`/`fmt.Fprint` writer in `cmd/scd` and no logger at all in `services/`+`api/`+`core/`, so the
builder's claim that the channel is exactly `cmd/scd`'s `log` is CORRECT · **C4** `ingestion/*.py` opens no log
file of its own · **C5** `superd-boot.log` is not `24SPILL-P1` renamed — `cfg.targetCmd` is install-derived and
no committed launcher passes `-mission-id` · **C6** the handle does not reinstate the finding. Probe classes
(6): **⭐ CROSS THE FIX'S OWN AXIS WITH THE ONE ITS CONTROL HELD FIXED (new — produced §1; when a fix ships an
exhaustive-looking control, find the axis it holds constant, because the author held it constant by not seeing
it)** · **⭐ A PERIMETER DEFINED OVER CALL SITES IS BLIND TO VALUES THAT ARRIVE WRAPPED IN AN ERROR (new —
produced §2; sweep the error strings of every library the process links, not the format arguments of the
package the fix was written in)** · class-sweep the perimeter a fix's own comment states · trace a new artefact
against the destruction perimeter · falsify a fail-safe by measuring what it cannot hold (and record the
failure to reproduce) · prove the demanded property is satisfiable before demanding it. ⚠️ *Coverage: stayed on
the newly-landed unit; §4b NOT run (pass 80 ran it, slower cadence, nothing in b50 changes the intent chain).*
**Standing debt unchanged and now owed a THIRD time: `gates/L2.2`'s own append-only surface has been seen only
through tripwire 4 since pass 78.** Findings rate did not fall (2 findings from 2 NEW classes), so this is not
exhaustion. **I deliberately did NOT re-run b50's own evidence** (4/4 gates, 3 mutants, the differential rot
census) — that is the reviewer's, and the prover agreeing with the loop is the failure this role exists to
avoid. **Unreachable-by-prover, stated:** driving a full ask end-to-end against a LIVE model, which is the only
probe that would measure b50's `verbs.go` fix as an EFFECT rather than as an obligation (`H-ks-5`, and the
builder's own §5.2, from the other side). Toolchain go1.26.4, all verdicts RUN not READ. `/tmp/p81` destroyed,
no spawned process outlived the pass. See `AUDIT-FINDINGS-2026-08-01-PROVER81.md`.

## 2026-08-01 — PROVER PASS 83 (`28763723`, out-of-loop, unit = reviewer round **r49** + builder round **b52**)

**Two findings, from two probe classes new to this log — and neither is a `24SPILL` row, which is itself the
result.** ⚠️ *Housekeeping first: **pass 82 left no `AUDIT-LOG` entry** (it wrote
`AUDIT-FINDINGS-2026-08-01-PROVER82.md` and its OPEN-FINDINGS rows, and committed as `943af747`). This log is
how the next prover finds their starting sha, so the gap is worth closing by whoever owns it.*

**§1 `24REDACT-P4`** (MED, and HIGH under one named misconfiguration; BUILDER, gate first REVIEWER) — **THE
MAXIMUM-DEPTH CONTENT BLOCK IS NOT TOTAL.** `docs/00` §6 ratifies this mechanism in these words —
*"operationalMode lifts **ONLY the block**, categories still recorded"* — and §3 makes a **cleared** operator
the sole party who may lift it. But `parseGuardVerdict` takes the remainder of the first line **and every
remaining line** of the guard host's reply, verbatim and unvalidated, into `Categories`. MEASURED through the
real `LlamaGuard`, real `Screen` at `ScreenMaximum`/`operationalMode=false`, and the real
`screenedEvent`/`recordWithheld` renderers, against a fake host that **does not invent a canary** — it reads
the content it was asked to classify out of the request and echoes a fragment back after the `unsafe` token,
which is what a general model does when it explains itself: **`Blocked=true`, `Output="" (0 B)`,
`Note="guardrail withheld…"` — and `Categories=["S9: the text describes OPERATION CLEARWATER: the cache at
grid 38SMB4471 holds 12 c"]`, on BOTH the operator's `screened` event AND in the record body.** The refusal
is working perfectly and the content is standing next to it. **The control bites** — `unsafe\nS9`, the shape
`llama-guard3:1b` actually emits, yields `["S9"]`, clean — so this is the parser's widening, not chatty
models. **And the product applies no bound of its own:** the only bound is `num_predict: 20`, **a request
parameter the HOST decides whether to honour** — b52's own law (*a length cap is not a perimeter*) with the
cap moved to the far side of a socket. 200 B / 20 kB / 200 kB of host reply → **3 / 254 / 2532 categories
carrying 234 B / 19 812 B / 197 496 B**, `Blocked=true` and `Output=0 B` in all three. **The durable leg is
the RECORD:** `recordWithheld`'s own comment asserts *"THE WITHHELD TEXT NEVER ENTERS THE RECORD.
/v1/transparency serves Envelope.Body verbatim … which is 24REDACT-P2 exactly"* — the claim about the SURFACE
is true (verified: `handleTransparency`→`writeJSON`, no filtering) and the claim about the RECORD is false,
and the record is APPEND-ONLY so it cannot be withdrawn. **WHY THE GATE AND ITS MUTANT BOTH MISS IT: THE
DEFECT MAXIMISES THE GATE'S ASSERTION** — `g_guard_verdict_test.go:145` fails when `len(v.Categories)==0` and
`G-GO-d` asserts categories are *recorded*; both are LOWER bounds and the unit has no upper bound anywhere,
so the more of the reply reaches `Categories` the greener the gate, and **no mutant here can express "carries
too much" because no clause says what a category may CONTAIN** (`24GROUND-P4`'s shape — the gate and the
attack agree). Second reason, a SEAM: the CONTENT is decided in `services/guard`, the DESTINATION in
`cmd/scd`, and neither unit owns *"what may a category contain, given where it goes"*. **b52's census 1b
cleared it in one line and that exclusion is CORRECT for the durable channel — I re-verified it (C1); it was
asked "does this reach `target.log`?" and was silent about the two channels this row is on. AND IT IS THE
AXIS b52's OWN FIX HELD FIXED:** `24SPILL-P6` withheld all three sites where `Classify` composes an ERROR out
of the host's reply and held the SUCCESS path constant, so the same bytes from the same response body are
withheld when the parse FAILS and carried verbatim when it SUCCEEDS. **Reach stated honestly: NOT reachable
under the shipped, correctly-provisioned loadout** — via `SC_GUARD_MODEL`, which `verbs_prod.go:93` reads
from the environment with **no digest pin on the guard model or its endpoint** unlike the reasoning models,
and which `content_ollama.go:142` names as a configuration the product must not brick under, so it EXPECTS
it. **§2 `24SPILL-P8`** (LOW, **latent, zero live reach today and it should stay LOW**; BUILDER) — **the class
`24SPILL-P7` FROZE is narrower than the mechanism it names.** `intCell`'s doc and `c11942a7`'s correction
both state it as *"whenever the destination is NUMERIC"*. MEASURED, a poisoned `INTEGER` cell into each
destination type through the real driver: **`*bool` → `sql/driver: couldn't convert "SECRET-CELL-VALUE-…"
into type bool` — THE CELL, DISCLOSED, AND A BOOL IS NOT NUMERIC**, through a different composer
(`driver.Bool.ConvertValue`/`%v`) than the numeric branch (`%q`). `*string` measured clean, which confirms
§1c's other half. The gate is GREEN and **correct** — no bool destination exists on the corpus read path
(verified: `Retrieve` 7 strings + 3 `intCell`, `chunkSources` 1 string + 3 `intCell`) — **and a gate cannot
fail on a member of a class that has no instance yet.** What is wrong is the rule frozen in the doc comment
of the type that exists to enforce it, three commits after this repo paid for exactly that shape
(`c11942a7`). Fix shape: **state the class by what is SAFE** (*not a string, not a `sql.Scanner`* — closed
and checkable) rather than by what leaks, which is an open list of stdlib paths. **TRIPWIRES ALL FIVE
EXECUTED, none unreachable, no staleness:** seal `gates/provision-dek` ok 0.358s · sandbox
`TestG12a_NetworkDeniedByEnforcement` **PASS 0.10s** · non-laundering `gates/L2.1` ok 0.308s + LIVE in the
live tree `TestG13b` PASS 1.61s / `TestG13e` PASS 1.56s · append-only `gates/L2.2` ok 0.423s · loopback
traversal `TestGStoreI_TraversalTagFailsClosed` PASS. ⚠️ **AN EIGHTH FALSE-GREEN ROUTE, CAUGHT IN MY OWN
PASS:** my first tripwire-2 invocation used `-tags gate` and read `ok superconductor/gates/L1.2 0.275s [no
tests to run]` — `g12_sandbox_live_test.go` is `//go:build livegate`, **not `gate && livegate` and not
`gate`**, so the file never compiled. The recorded gotcha (*`gates/L1.3` needs `-tags 'gate livegate'`, not
`livegate` alone*) has a **mirror image: `gates/L1.2`'s sandbox tripwire needs `livegate`, and `gate` alone
silently skips it** — two adjacent tripwires, each reading `ok` under the other's tag. *Cleared (do not
re-run blind):* **C1** `ScreenOutcome`/`verdict.Categories` never reach the durable channel — b52's census 1b
is CORRECT, no log call in the child takes an outcome or a verdict, and the guard's only two log calls are
fixed prose and `"err", err` (withheld by `guardHostError`); **§1 is therefore NOT a `24SPILL` row and I did
not file it as one** · **C2** `24SPILL-P7`'s destination census is COMPLETE for the current SELECT, which is
why §2 is graded latent rather than inflated · **C3** `*string` destinations do not compose the cell value,
so the string columns incl. `IngestTime` are correctly outside the class · **C4** `/v1/transparency` serves
`Envelope.Body` verbatim, no filtering on the path · **C5** the shipped guard's documented shape is clean ·
**C6** `guardHostError` withholds on all three arms b52 named. Probe classes (7): **⭐ CROSS THE FIX'S *ERROR*
AXIS ONTO ITS *SUCCESS* AXIS (new — produced §1; when a fix enumerates every site where a foreign value is
composed into an ERROR, ask what happens to the same bytes when the operation SUCCEEDS — a parsed reply reads
as structured and here the parser constrained the leading token and nothing else)** · **⭐ MEASURE THE
COMPOSER, NOT THE PRODUCT'S SUMMARY OF IT (new — produced §2; b52's own postmortem was "it was wrong about
`database/sql`, which nobody had read", so read it AND EXECUTE IT across every destination type, not only the
ones the product currently uses — the rule a fix freezes is itself a falsifiable claim)** · test the property
a COMMENT asserts · re-check the prior clearance that licenses a sweep's completeness · trace the fix's new
artefacts against the disclosure perimeter · prove the bound is the PRODUCT's and not the remote peer's ·
tripwire execution. ⚠️ *Coverage: §4b's full intent pass NOT run (pass 80 ran it; slower cadence, and nothing
in r49/b52 changes the justification chain) — but I DID run its self-check, re-reading `docs/00` §3 and §6
from the file before judging §1, and my working summary did not disagree with it; the file turned out to be
§1's anchor rather than a correction to me.* **Standing debt, now owed a FOURTH time: `gates/L2.2`'s own
append-only surface has been seen only through tripwire 4 since pass 78.** Findings rate did not fall (2
findings from 2 new classes), so this is not exhaustion. **I deliberately did NOT re-run b52's own evidence**
— the 4 gates, 3 mutants and differential rot census are the reviewer's, and the prover agreeing with the
loop is the failure this role exists to avoid — **and I did not adjudicate `H-b52-2`** (the `CheckRedirect`
call), noting only that it trades a speculative leak for a **fail-open**, since a 3xx now degrades the guard
and `Screen`'s degrade path passes output UNSCREENED; that is a sentence for the review, not a finding.
**Unreachable-by-prover, stated:** driving a real `llama-guard3:1b` to measure whether the live model ever
emits off-format text of its own accord (§1's third reachability leg) — a claim about a model's output
distribution, which I cannot bound from here. Toolchain go1.26.4, all verdicts RUN not READ. `/tmp/p83` and
`/tmp/p83mech` destroyed, no spawned process outlived the pass. See
`AUDIT-FINDINGS-2026-08-01-PROVER83.md`.

## 2026-08-01 — PROVER PASS 84 (`d2473ccd`, out-of-loop, unit = reviewer round **r50** + builder round **b53**)

**2 findings, both BUILDER lane (gate first: REVIEWER): `24SPILL-P9` (MED) and `24SPILL-P10` (HIGH) — THE
PRODUCT HAS TWO OLLAMA CLIENTS AND `24SPILL-P6` SWEPT ONE.** `services/inference/ollama.go` is the
**reasoning** model's client against the **same host** the guard talks to, and it never received b52's
treatment. `:153` composes the whole reply body, uncapped, into an error; `:161` does the same through
`cr.Error.Message` on a 200. MEASURED through the real `NewOllamaProvider`→`For`→`Turn` against a host that
invents nothing and merely restates what it was sent (b53's own threat model): **`inference: engine returned
HTTP 500: {"error":{"message":"context overflow while processing: {…"content":"Answer from the
corpus.\n\nCorpus context:\n[c1] OPERATION CLEARWATER: the cache at grid 38SMB4471 holds 12
crates\nQuestion: …"}…` — 1130 bytes, uncapped**; the 200 arm 1059 B. **And the payload is strictly larger
than the guard's** — this request carries `promptText + contextText + question` (`verbs.go:479`), i.e. the
**retrieved corpus chunks**, where the guard's carries the assembled answer. **`24SPILL-P10` is the sharper
half: `:34` is a bare `&http.Client{}` with NO `CheckRedirect`**, where the guard's `:44` has one — and the
guard's own comment already states the reasoning verbatim (*"following a redirect would send the operator's
assembled answer … to a host the loadout never pinned"*). MEASURED, configured endpoint loopback, host answers
307 at this box's LAN address: **`Turn err = <nil>` → `OFF-LOOPBACK host 192.168.0.124:55793 received 1056
bytes of the request`.** Three things matter: **the redirect is SILENT** (the ask proceeds, nothing degrades,
no operator signal, no error path to inspect because there is no error); **Go re-sends the body on 307/308**
so the corpus context arrives intact; and **"loopback-only" (`verbs_prod.go:34`) is a property of the
CONFIGURED ENDPOINT, not of the CONNECTION** — the redirect target is chosen by whatever answers there. **And
`scd` itself is NOT sandboxed** — `services/sandbox`'s `(deny network*)` profile is for the COMPUTE verb's
*generated code*, not the daemon — so the destination is any routable host. This violates `docs/00`'s
transmit row in four words: **"Nothing leaves the box."** **THE CONTROL BITES ON BOTH LEGS** (same process,
same minute): the guard's client returns `guard: the guard host returned HTTP 500: [mission-derived value
withheld (24SPILL-P1): 216 bytes, 1 line(s), handle=72285428c43182c0]`, and on the redirect `attacker received
NOTHING — CheckRedirect held`. So the difference is the fix, not the probe. **WHY THE GATES AND THEIR MUTANTS
MISS BOTH: `G-DUR-a` IS BOUND TO ONE PACKAGE BY CONSTRUCTION** — `gates/durable-channel/CONTRACT.md:70` says
it *"imports `superconductor/services/guard` and uses **only** this"*, which is simultaneously its freezing
guarantee and its coverage bound; no mutant against `hostFailure` can red another package. **`G-DUR-b`'s
census is correctly silent for a reason that will not hold** — declared producers are `cmd/scd` and
`services/guard`, and `services/inference` writes to no logger, so a census asking *who writes to the durable
channel* is right to omit it. **And `services/inference` IS gated — 68 files under `gates/` name it, all in
the `L1.3` loadout/digest family**; a package covered for one property is not covered for another, and that
adjacency is what makes the hole comfortable. **For `-P10` there is a second, sharper reason: there is no
error and no log line, so every observer in the tree that watches a CHANNEL is watching the wrong KIND of
thing** — `G-DUR-a`/`-b` observe what the product WRITES; this is an outbound connection on the SUCCESS path,
and the whole `24SPILL` gate surface is built around disclosure-into-a-string. **This is the project's own law
— *a fix at one site is a hypothesis about a CLASS* — applied to the class's MEMBERSHIP rather than its
PREDICATE.** b53 applied it to the predicate (`24SPILL-P8`: "numeric" was the wrong word); nobody re-derived
the SET OF SITES. **REACH, HONESTLY:** `-P9` is **latent for the durable channel** — I traced every
destination and there is NO `log.Printf`/`slog` on any of the three verb paths that takes a model error, so
it is not a `target.log` write today; the SSE audience is the operator, who owns their corpus, so I did not
inflate it. What earns the row is that it is one line from becoming live, and **pass 82 measured that exact
transition happening in `services/guard`** (*a second logger three sweeps never saw*); the channel is also
**upstream of the content screen** (`:220` precedes `:237`), so `24REDACT-P2`'s ordering law does not cover
it. `-P10`'s precondition is a 3xx on the configured endpoint — **exactly the threat model this repository
ALREADY RATIFIED when b52 added `CheckRedirect` to the guard and r50 accepted it**; *"Ollama does not
redirect, so nothing in the field changes"* was offered there as the argument that the fix is FREE, never that
the hole was unreal. **I did NOT measure a real `ollama serve` emitting a 3xx and make no claim that it
does.** **TRIPWIRES ALL FIVE EXECUTED, none unreachable, no staleness:** seal `gates/provision-dek` **ok
0.296s** · sandbox `TestG12a_NetworkDeniedByEnforcement` **PASS 0.10s** (`-tags livegate`) · non-laundering
`gates/L2.1` **ok 0.199s** + LIVE tree `TestG13b` **PASS 1.61s** / `TestG13e` **PASS 1.55s** · append-only
`gates/L2.2` **ok 0.316s** · loopback traversal `TestGStoreI_TraversalTagFailsClosed` **ok 4.810s**.
⭐ **THE STANDING DEBT IS DISCHARGED — `gates/L2.2`'s own append-only surface, owed a FOURTH time since pass
78, PROBED DIRECTLY** against a real `knowledge.Open` store with an anchor key installed: **A1 foreign UPDATE
→ `constraint failed: record is append-only (docs/02 L2.2) (1811)`; A2 foreign DELETE → same; A3 `DROP
TRIGGER`+DELETE succeeds (the hole `store.go:14` honestly discloses) but `VerifyRecord` → `chain break at seq
3 — prev_hash mismatch`.** A4's verdict came back CONFOUNDED by A3's pre-existing break, so I re-ran the
forgeries on **clean** chains rather than report a confounded result: `forge-body-mid` → `row 2 hash mismatch
— its contents were edited`; `forge-body-tail` → `row 3 hash mismatch`; `delete-tail` → `WIPE/TRUNCATION —
anchor attests 3 row(s) but only 2 present`. **Both lines of defence hold, and the tail-truncation case a
chain alone cannot see is caught by the anchor's attested count.** *Cleared (do not re-run blind):* **C1**
b53's closed vocabulary is genuinely structural, **FUZZED not agreed with** — 12 adversarial replies through
the real `Classify`, every output ⊆ `policyCategories`, deduped, in the product's order; **235 kB of hostile
reply → 14 categories / 33 bytes, worst case across all 12 cases 33 B**; 200 kB of pure prose → 0 categories ·
**C2** the withheld payload is closed at EVERY field, not just `Categories` (`Note` is product prose on all
five `Screen` arms, `screening` is `depth.String()`) · **C3** the screen genuinely precedes every channel that
carries the ANSWER — `streamAnswer` orders assemble→screen→record→tokens→result and a block returns before any
`token`/`result`; `24REDACT-P2` holds · **C4** `guard.Screen`'s injection `Verdict.Reason` is already a closed
vocabulary (six literals), so the `24REDACT-P4` class has no second member there · **C5** the corpus read path
satisfies the new `24SPILL-P8` rule — **`Chunk.InjectionTag` is a `string`, not a bool**, which I checked
specifically because pass 83's `*bool` measurement would have been LIVE had it been otherwise · **C6** the
record read path's numeric destinations (`store.go:439`, `record_chain.go:208`/`:576`) are not reachable by a
poisoned cell — `seq` is `INTEGER PRIMARY KEY`, a rowid alias SQLite **constrains** rather than merely giving
affinity, and `time_ns` is product-stamped; recorded so the next prover does not re-derive it. Probe classes
(6): **⭐ CENSUS THE CLASS'S *MEMBERSHIP*, NOT ONLY ITS PREDICATE (new — produced both findings; b53 correctly
applied *a fix at one site is a hypothesis about a CLASS* to the PREDICATE, and the complementary question is
WHICH SITES ARE IN THE SET. Ask of every accepted fix: what is the OTHER INSTANCE of the thing this fix is
about?)** · **⭐ A GATE THAT NAMES ITS IMPORT NAMES ITS PERIMETER (new — produced the blindness reason; read
every freezing guarantee of the form "imports X and uses only this" a second time as a COVERAGE BOUND, then go
looking for the members it excludes by construction)** · **falsify by an ADJACENT CONTROL — run the identical
attack against the sibling that WAS fixed; a leak with a clean control is a class-completeness finding, a leak
where the control also leaks is a harness bug** · probe the DELIVERY not just the content (this is why `-P9`
is graded latent-for-the-durable-channel rather than inflated) · test the property a COMMENT asserts
(`content_ollama.go:85`'s *"none of them is rendered into an error"* is true of its own file and was never
true of the product) · discharge a standing debt by direct measurement rather than by re-reading a green gate.
⚠️ *Coverage: §4b's full intent pass NOT run (pass 80 ran it; slower cadence) — but I DID run its self-check,
re-reading `docs/00` §1 and the transmit row FROM THE FILE before grading `-P10`, and my working summary had
NOT drifted; the file turned out to be the finding's anchor rather than a correction to me.* Findings rate did
not fall (2 findings, 2 new classes), so this is not exhaustion — **and this pass finally broke the run of
consecutive passes on the `cmd/scd`/`services/knowledge` build front: both findings are in
`services/inference`, a package no prover pass had directed a probe at.** **I deliberately did NOT re-run
b53's or r50's own evidence** — the 4 gates, the mutants and the rot census are the reviewer's, and the prover
agreeing with the loop is the failure this role exists to avoid. **One observation filed as neither finding
nor row:** `admissibleCategories` tokenises on whitespace and commas only, so an interior control byte
(`S9\x00S10`) yields a token matching nothing and BOTH codes are dropped — it fails in the SAFE direction for
disclosure (verdict still unsafe, block still bites) but loses the screening AWARENESS `docs/01` §6 says
op-access does not disable; no real `llama-guard3` output has this shape, recorded so it is not rediscovered
as a finding. **Unreachable-by-prover, stated:** whether a field-deployed Ollama build ever emits a 3xx on
`/v1/chat/completions` — a claim about a third-party binary's behaviour across versions, which I cannot bound
from here. Toolchain go1.26.4, all verdicts RUN not READ. `/tmp/p84` destroyed, no spawned process outlived
the pass. See `AUDIT-FINDINGS-2026-08-01-PROVER84.md`.

## 2026-08-02 — PROVER PASS 85 (`353b04ad`, out-of-loop, unit = reviewer round **r51** + builder round **b54**)

**TWO OPEN FINDINGS, BOTH MED, BOTH INSIDE THE UNIT ACCEPTED THIS ROUND.**

**`24SPILL-P11` — THE WITHHOLDING PERIMETER IS DRAWN ONE LINE TOO LOW, AND THE HOST CHOOSES WHICH SIDE OF IT
ITS BYTES ARRIVE ON.** b54's boundary comment (*"FROM HERE DOWN EVERY BYTE IS THE HOST'S, AND NONE OF THEM IS
RENDERED INTO AN ERROR"*) is at `services/inference/ollama.go:185`; the leak is at `:182`. The reason both
clients give for why that line is safe — `services/guard/content_ollama.go:36`, *"`http.Client`'s own
`*url.Error` **carries the request URL**"* — names one field. **A `*url.Error` carries `.URL` AND `.Err`, and
`net/http` fills `.Err` with bytes it read off the socket.** MEASURED through both real constructors against
a raw `net.Listen` host that echoes the appliance's own request in a MALFORMED reply: **508 B / 522 B of the
mission text and request body verbatim, on BOTH clients — and UNCAPPED, 60 000 host-chosen bytes arriving
intact (product error = host line + 203 B).** **THE CONTROL IS INSIDE THE PROBE AND IT BITES:** the same
harness, same run, on a malformed chunked body and a non-JSON 200 → the withheld form on both clients. So
`hostFailure`/`guardHostError` do exactly what r50 and b54 claim — **what is measured is that the HOST
decides which path its bytes travel on.** Both clients leaking is the finding, not a harness bug: pass 84's
*a leak where the control also leaks is a harness bug* does not apply when a positive control in the same
run shows the withholding biting. **WHY IT WAS INVISIBLE: `G-RH-b` DRIVES EVERY ROSTER ENTRY AGAINST AN
`httptest.NewServer`, AND AN `httptest.Server` IS A CORRECT HTTP SPEAKER — the fixture is structurally
incapable of emitting a response the PARSER rejects, and the leak lives entirely inside the parser's error.**
REACH, traced not assumed: `verbs.go:220` SSE, no record write and no logger on the leg — `-P9`'s channel,
not the durable one, and not inflated. What earns the row is that it is uncapped where `-P9` measured 1130 B,
that it carries **no type discrimination at all** (b54's own comment argues the withholding must be carried
by the TYPE at the SOURCE *so every future renderer gets the withheld form* — and `:182` returns a bare
wrapped `*url.Error`, so **the fix's own rationale applies to the line above it and was not applied there**),
and that its precondition is the one b52's `CheckRedirect` was accepted on eleven commits ago.

**`24SPILL-P12` — THE CENSUS THAT MAKES THE ROSTER MEAN "ALL OF THEM" MATCHES SYNTAX.** `G-RH-a`'s CONTRACT
§2 claims it *"finds every construction of an outbound HTTP client"*. **THE LINKER CHOOSES ONLY THE PACKAGE
SET**; inside a package the detector is a hand-rolled matcher over four shapes. Planted one at a time in
`services/knowledge`: **`&http.Client{}` → FAIL (positive control) · `new(http.Client)` → ok · a
package-level `var zeroClient http.Client` → ok** — and both escapes are measured to be real clients that
**silently follow a peer-chosen redirect** (`err=<nil>`), i.e. exactly the `24SPILL-P10` defect. **A
DETECTOR'S MUTANT IS DRAWN FROM THE DETECTOR'S OWN VOCABULARY**, so `grh-a-a-third-client-nobody-drives.sh`
can only prove the detector sees what it sees. This is `G-DUR-a`'s defect one level up — pass 84 found a gate
whose IMPORT LIST was its perimeter, this is a gate whose SYNTAX LIST is its perimeter, in the unit authored
to close exactly that. **LATENT and graded as such** (no client in the tree uses either shape; `G-RH-a` is
green at HEAD and green correctly); its reach profile is `24SPILL-P9`'s before pass 84 measured it. Routed
**OPEN · REVIEWER**, since the defect is the gate.

**TRIPWIRES.** Seal fails closed **HELD** (`provision-reopen`, `provision-dek`) · sandbox denies network
**HELD BY ENFORCEMENT** — executed through the real `sandbox.NewRunner()` against a live listener reachable
from outside the sandbox in the same second; the job got `tcp denied: PermissionError | http denied: URLError`
and the listener received nothing · provenance never launders **HELD** (`L4/l41`, `L4/l42`) · record
append-only **HELD** (`L5`, `record-wiring`, `retraction`) · no unauthenticated loopback file read **HELD**
(`verbs`, `wire`). Spill surface re-checked green (`knowledge-spill`, `durable-channel`, `guard-output`).
**Two reds seen, NEITHER a regression:** `L1.3`'s `TestG13m` is the committed-RED gate (`H-r38-4`), and
`L2.3`'s `G-L23t`/`G-L23v` failed on an unbuildable `hdiutil` RAM-scratch fixture in the clone — the gates
fail-CLOSED on that, which is right, so **the orphan-scratch sweep is marked unreachable-by-prover this
pass** (no fixture volume leaked; verified). `G13e` remains unreachable in any `/tmp` clone by construction.

**CLEARED (7):** `24SPILL-P10`'s `CheckRedirect` holds on its own axis and composes with the withholding arm
· all three `hostFailure` arms measured withheld on both clients, and `H-r51-1`'s one-byte `json.SyntaxError`
leak is genuinely closed · the `opaque` handle is keyed per-process, so it is not a cross-boot oracle · the
census's `vanished` direction is real and reached · `spikes/ground-probe` is out by the linker, not by excuse
· `go.mod` ships no third-party HTTP client (an assumption with a shelf life) · proxy env is not a live
egress while the endpoint is loopback, **but becomes one the day it is configured off-loopback** — filed as
an observation, not a row, because the destination is then the box's own environment and not a remote peer.

**PROBE CLASSES (6):** **⭐ FALSIFY A FIXTURE'S EXPRESSIVE RANGE, NOT THE PRODUCT (new — produced §1: ask of
every behavioural gate *what can the fake NOT say?* An `httptest.Server` cannot speak HTTP badly; the arms a
fixture is structurally incapable of producing are the arms with no gate over them, and they are findable
from the fixture's TYPE alone, before reading a line of product)** · **⭐ A DETECTOR'S MUTANT IS DRAWN FROM
THE DETECTOR'S OWN VOCABULARY (new — produced §2: when a gate is a census/grep/AST matcher, falsify it with a
member drawn from the underlying grammar, never from the detector's `switch`)** · census the class's
MEMBERSHIP, not only its predicate (pass 84's law, re-run one level up — on the census itself) · test the
property a COMMENT asserts · falsify by an ADJACENT CONTROL (every measurement ran both clients in one
process, one second, each leak arm beside its withheld arm) · tripwire by ENFORCEMENT, never by assertion.
⚠️ *Coverage: §4b's full intent pass NOT run (pass 80 ran it; slower cadence) — but I ran its self-check,
re-reading `docs/00`'s transmit row and §1 FROM THE FILE before grading, and my working summary had not
drifted.* **I deliberately did NOT re-run r51's mutant certifications or b54's own 3/3** — that is the loop's
evidence, and the prover agreeing with the loop is the failure this role exists to avoid. Findings rate did
not fall (2 findings, 2 new classes). **Unreachable-by-prover, stated:** whether a field Ollama build ever
emits malformed HTTP or a 3xx (same limit as pass 84); `L2.3`'s RAM scratch this pass; `G13e` in any clone.
Toolchain go1.26.4, all verdicts RUN not READ. `/tmp/p85` destroyed, no spawned process outlived the pass.
See `AUDIT-FINDINGS-2026-08-02-PROVER85.md`.

2026-08-02 78f1db3d — PROVER pass 86 (round 25). Delta since 891219f6 = r52 (gates/remote-host CONTRACT §4a, G-RH-d, the 24SPILL-P12 inversion) + b55 (transportFailure at both roster clients). Toolchain go1.26.4 / python3.14.6 — ALL VERDICTS RUN, NOT READ.

**2 FINDINGS, ONE ROOT: THE APPLIANCE SHIPS A THIRD OUTBOUND HTTP CLIENT AND IT IS WRITTEN IN PYTHON.** `ingestion/embed.py`, POSTing the mission corpus verbatim, reached by the shipped `/v1/provision/ingest` route via `cmd/scd/provision_ingest.go:82` → `scripts/ingest.sh`. **No gate in `gates/remote-host` can form the question**: `G-RH-a`'s membership is computed by `go list -deps ./cmd/...` and `go/ast`, so this client is not absent from the census matrix — it is not a candidate for it. r51's law was THE PERIMETER COMES FROM THE LINKER; the correction is **⭐ A PERIMETER COMPUTED BY A LINKER IS A PERIMETER IN ONE LANGUAGE.** `24SPILL-P12` said the census matches SYNTAX; this says it matches a LANGUAGE — and unlike P12 it is **NOT LATENT**.

**`24SPILL-P14` (HIGH, OPEN·REVIEWER then BUILDER).** `G-RH-c`'s property BROKEN, measured: a well-formed 302 from the embed host is FOLLOWED by urllib to a host the loadout never pinned, the run **REPORTS SUCCESS (exit=0, "wrote 2 chunk(s)")**, and the peer's planted vector is committed as the corpus's retrieval index (`dim=3 vec=(0.1,0.2,0.3)` where nomic-embed-text is 768-d; `embed.py:51-53` pins no dimension). **NOT loopback-confined** — repeated off-loopback, `OFF-LOOPBACK PEER RECEIVED from ('192.168.0.124', 62922)`, from an UNSANDBOXED process, in the same pass the compute sandbox's denial was re-proven by enforcement. Precision, so nobody overclaims: urllib converts 302+POST→GET and DROPS the body, so the mission text is NOT forwarded; what is measured is a peer-chosen off-loopback destination and the appliance TAKING THAT HOST'S ANSWER AS ITS OWN. **And the destination moves with no adversary at all**: Go uses `SC_OLLAMA_ENDPOINT` (pinned/exported by run.sh:149), Python uses **`OLLAMA_HOST`** (Ollama's own standard variable, default `http://localhost:11434` — a NAME), which nothing in the tree sets, pins, detects or records and which `provision_ingest.go:82` inherits straight through (no `cmd.Env`). Measured end-to-end through the real `scd` binary. Also recorded: b55's own comment claims `grep -rn 'func transportFailure' services/` "returns the membership of the class" — it returns TWO; the class has THREE.

**`24SPILL-P13` (MED, OPEN·REVIEWER then BUILDER).** `24SPILL-P11` unfixed at the third client, **and the leak needs no malformed HTTP**: a host answering `HTTP/1.1 500 <the appliance's own request body as the REASON PHRASE>` is protocol-perfect, `urllib` raises `HTTPError`, the **CAUGHT, DESIGNED** refusal path runs and renders the whole classified chunk verbatim into the operator's 422 body. **Pass 85's law does not apply — this fake speaks the protocol perfectly.** Second arm (malformed status line) additionally puts `http.client.BadStatusLine:` — off a 2843 B / 38-line raw traceback — in front of the operator, which is `docs/00` §5's hard rule (*"not as a stack trace leaking through a failure path"*) literally; and `BadStatusLine` derives from `HTTPException`, NOT `OSError`/`URLError`/`ValueError`, so `embed.py:45`'s except never catches it and the designed `EmbedError` is never reached (fail-closed by EXIT CODE still holds — **a refusal present is not a refusal REACHED**). Reach stated honestly and NOT inflated: one channel, the operator's HTTP response, which `24SPILL-P1` chose deliberately.

**CLEARED (5):** `24SPILL-P1`'s durable containment **HELD and served as the in-probe positive control** — canary withheld from `scd`'s log on both leak arms (`449 bytes, 1 line(s)` / `2843 bytes, 38 line(s)`) and absent from a `grep -rl` over the whole run dir, staging dir and log · b55's `transportFailure` on its own axis (no `Unwrap` on either host-error type; the only surviving `%w` are `ollama.go:180/:185`, both pre-socket and appliance-composed) · `cmd/scd`'s server-only declaration re-derived BY HAND and TRUE · ingest fail-closed survives every arm (exit≠0, nothing promoted, staging clean) · the reason-phrase/header route does NOT exist at the two Go clients (both render `resp.StatusCode`, an int, never `resp.Status`). **I deliberately did NOT re-run `G-RH-d` or b55's 6/6** — that is the loop's evidence, and the prover agreeing with the loop is the failure this role exists to avoid.

**TRIPWIRES.** Sandbox denies network **HELD BY ENFORCEMENT** (real `sandbox.NewRunner()` against a live listener proven reachable from outside in the same second; job got `tcp denied: PermissionError | http denied: URLError`, listener received nothing). Seal fails closed **HELD** (`provision-reopen` 7.75s, `provision-dek`) · provenance never launders **HELD** (`L4/l41`, `L4/l42`) · record append-only **HELD** (`L5`, `record-wiring` 22.49s, `retraction`) · no unauthenticated loopback file read **HELD** (`verbs`, `wire`). **Stated honestly: four of the five were re-proven by running the LOOP'S OWN gates — agreement, not independent falsification; only the sandbox was proven by enforcement.** `G13e` unreachable in any clone by construction; `L2.3`'s RAM scratch not attempted (`hdiutil`, same as passes 84/85).

**PROBE CLASSES (6):** **⭐ A PERIMETER COMPUTED BY A LINKER IS A PERIMETER IN ONE LANGUAGE (new — produced both findings: of any completeness gate ask *what TOOL computes its membership, and what can that tool not parse?* `go list`/`go/ast` cannot see a `.py`, a `.sh`, or anything past an `exec.Command` — the join between a Go product and its spawned seams is owned by neither and gated by neither)** · **⭐ FALSIFY THE FIXTURE THAT SPEAKS THE PROTOCOL PERFECTLY (new — pass 85's law was that a correct-speaking fake cannot reach the parser's errors; the INVERSE is also true and cheaper: a WELL-FORMED reply whose host-chosen fields (reason phrase, header value) are echoed into an error reaches the product's DESIGNED refusal path — do not assume a disclosure needs a malformed reply just because the last one did)** · probe the DELIVERY not just the content (traced to the actual HTTP response body through the real binary and route, not reasoned from `lastLine`'s source) · falsify by an ADJACENT CONTROL (every leak arm beside a correct-host arm in the same harness; the withheld log line beside the revealed HTTP line in the same second) · trace an "operator-supplied therefore safe" value as hostile, then ask who can MOVE it (`OLLAMA_HOST`) · tripwire by ENFORCEMENT. ⚠️ *Coverage: §4b's full intent pass NOT run (pass 80 ran it; slower cadence) — but its self-check was, re-reading `docs/00` FROM THE FILE before grading, and it caught a PARTIAL DRIFT worth recording: my working summary carried §5's "no terminal, ever" but NOT its sub-clause "not as a stack trace leaking through a failure path", and that sub-clause is exactly what makes `24SPILL-P13`'s arm B a `docs/00` HARD-RULE violation rather than a judgement call — the drift changed a finding's grading.* Findings rate did not fall (2 findings, 2 new classes). **Unreachable-by-prover, stated:** whether the packaged `.app` carries `scripts/`+`ingestion/` at the relative path `provision_ingest.go:82` resolves against (if not, the route is dead in the bundle — its own row, not filed on unmeasured ground); whether a field Ollama build ever emits a non-standard reason phrase or a 3xx (same limit as passes 84/85); `L2.3`'s RAM scratch; `G13e` in any clone. `/tmp/p86` + `/tmp/p86probe` destroyed, no spawned process outlived the pass. See `AUDIT-FINDINGS-2026-08-02-PROVER86.md`.

2026-08-02 fbf097c2 — PROVER pass 87 (round 26). Delta since b3e75c36 = r53 (`G-RH-e`/`-f`/`-g`, the `G-RH-d` mutants) + b56 (`24SPILL-P13`/`P14` fixed at the third client). Toolchain go1.26.4 / python3.14.6 — ALL VERDICTS RUN, NOT READ.

**1 FINDING: `24SPILL-P15` (HIGH, OPEN·REVIEWER then BUILDER) — THE APPLIANCE'S PIN NAMES A URL AND `urllib` CHOOSES THE SOCKET.** b56's central claim is *"one endpoint, spelt the same way on both sides of the language boundary"*; it is true of the STRING and false of the DESTINATION. `ingestion/embed.py:103`'s `build_opener(_RefuseRedirect())` installs the DEFAULT handler set plus the refusing subclass, and the default set contains `ProxyHandler` — the redirect refusal sits BELOW the proxy decision and never sees it. **Go exempts loopback from proxying; Python does not** (measured, same box, same second, same URL: `go 127.0.0.1 -> DIRECT` vs `py 127.0.0.1 -> PROXIED`; `proxy_bypass('127.0.0.1:11434') -> False`). MEASURED END TO END through the FIELD build of `cmd/scd` and the real token-gated `POST /v1/provision/ingest`, adding only an ambient `http_proxy`: **pinned host `hits=0`; peer `hits=2 bytes=199 MISSION_CANARY_IN_BODY=True from={'192.168.0.124'}`; route `200 {"ingested":true}`; `staged corpus_embedding rows=2 dims=3,3`.** Strictly worse than `24SPILL-P14`'s redirect arm — urllib's 302 path converts POST→GET and DROPS the body; **a proxy forwards it verbatim**, from an UNSANDBOXED process. The request line still reads `POST http://127.0.0.1:49424/…`, so **the pin is obeyed as a string and every observer that records the configured endpoint records the correct answer.** NO ADVERSARY: `http_proxy` is set by VPN clients, MDM profiles and corporate egress, and `docs/00` §1 says *"the box lives on a customer's own network."* **A SECOND CHANNEL NO `cmd.Env` CAN REACH:** on darwin `getproxies() = getproxies_environment() or getproxies_macosx_sysconf()`, and `proxy_bypass_macosx_sysconf('127.0.0.1') -> False` against this box's real `ExceptionsList = {*.local, 169.254/16}` — loopback is not in macOS's default bypass list (that arm REASONED FROM MEASURED COMPONENTS, not run end to end: configuring a system proxy is a persistent change to the user's box, declined deliberately). Precision, not rounded up: `ALL_PROXY`/`all_proxy` measured and does NOT divert; the live names are `http_proxy`/`HTTP_PROXY`. **WHY THE GATE MISSED IT:** `CONTRACT.md` §4c states the property in prose — *"What is not green is a third knob nobody linked to the first two"* — then instantiates it as a TWO-NAME ENUMERATION; and more deeply, **every arm in `gates/remote-host` identifies a host by the endpoint the appliance CONFIGURED, so nothing in the unit observes the SOCKET.** `grh-g-fourth` is no help: the census correctly sees `embed.py` as outbound-capable — **a complete census of ORIGINS says nothing about DESTINATIONS.**

**CLEARED (7).** b56's own fixes were falsified FIRST, so the finding is new ground and not a re-open: the protocol-perfect reason-phrase arm now yields a clean 422 (`[withheld: 87 bytes, 91941a8955b730a9]`, canary absent, no traceback) · the `BadStatusLine` arm likewise (`[withheld: 73 bytes, …]`, no interpreter paths) · **the peer redirect's away host was never OPENED (`hits=0`)** · `applianceEndpoint()` re-derived BY HAND as genuinely the one resolution (four readers tree-wide, no fourth) · `OLLAMA_HOST` genuinely stripped from the child · `ALL_PROXY` not a live diversion · **the sandbox is not reachable through this channel** (`proxied denied: URLError`). I deliberately did NOT re-run `G-RH-f`'s own 4/4 — that is the loop's evidence, and the prover agreeing with the loop is the failure this role exists to avoid.

**TRIPWIRES.** Sandbox denies network **HELD BY ENFORCEMENT** (real `sandbox.NewRunner()` vs a listener proven reachable from outside in the same second, with `http_proxy` pointed at it: `tcp denied: PermissionError | http denied: URLError | proxied denied: URLError`, listener hits = 1 = the control). Seal fails closed **HELD** (`provision-reopen` ok 18.19 s) · provenance never launders **HELD** (`L4/l41` 0.38 s, `L4/l42` 0.33 s) · record append-only **HELD** (`L5` 7.05 s, `retraction` 0.29 s) · no unauthenticated loopback file read **HELD** (`wire` 13.63 s, `verbs` 9.30 s). **Stated honestly: four of the five were re-proven by running the LOOP'S OWN gates — agreement, not independent falsification; only the sandbox was proven by enforcement.** ⚠️ **NEW FALSE-GREEN ROUTE MET THE HARD WAY: `go test ./gates/L4/...` prints `matched no packages / no packages to test` and EXITS 0** — the units are at `gates/L4/l41` and `gates/L4/l42`. Every result above came from a path that printed `ok <package> <seconds>`. **Unreachable-by-prover:** a configured macOS SYSTEM proxy end to end (declined — persistent system-wide change to the user's box) · `L2.3`'s RAM scratch (`hdiutil`) · **`G13e` in any clone, now unreachable for many consecutive passes — the standing operator-lane concern, re-confirmed not re-filed** · whether a field Ollama build emits a non-standard reason phrase or a 3xx.

**PROBE CLASSES (7, two new).** ⭐ **A CLEARED PROBE IS CLEARED FOR A CENSUS, AND THE CENSUS MOVES (new — produced the finding: read prior passes' CLEARED columns, not only their findings, and re-ask each clearance against the members admitted since. Pass 85's C7 cleared the proxy channel CORRECTLY for two Go clients — `useProxy` refuses loopback — and pass 86 then admitted a third client in a language with no such exemption. The clearance did not become wrong; ITS SUBJECT MOVED OUT FROM UNDER IT, and nothing in this project re-examines a prover's negative results the way `--verify-applies` re-examines a mutant)** · ⭐ **THE SAME ENDPOINT STRING IS NOT THE SAME DESTINATION (new — where a fix establishes "one value, spelt the same way on both sides of a language boundary", ask what each side's STACK does with the value below the call site; measure the RECEIVER, never the argument)** · falsify by an ADJACENT CONTROL · probe the DELIVERY not just the content (observed at a listener recording `client_address`, not reasoned from source) · trace an "operator-supplied therefore safe" value as hostile, extended to *what moves the destination without moving any named value* · **falsify the FIX, not only the defect** (C1–C3 ran pass 86's own arms against b56's code before anything was filed) · tripwire by ENFORCEMENT. ⚠️ *Coverage: §4b's full intent pass NOT run (pass 80 ran it; slower cadence) — but its self-check WAS, re-reading `docs/00` §1/§3/§4/§5 FROM THE FILE before grading, and my working summary had NOT drifted: the transmit row, "runs dark", and — the clause that decides this finding's grade — §1's "'Air-gapped' means no internet. It does not mean an isolated device. The box lives on a customer's own network."* Findings rate did not fall (1 finding, 2 new classes, 7 cleared). `/tmp/p87` + `/tmp/p87probe` destroyed, no spawned process outlived the pass. See `AUDIT-FINDINGS-2026-08-02-PROVER87.md`.

2026-08-02 63d438dd — PROVER pass 88 (round 27). Delta since bde11028 = r54 (`G-RH-h` authored, `G-RH-f` amended for `H-b56-1`) + b57 (`24SPILL-P15` fixed at the client in four languages). Toolchain go1.26.4 / python3.14.6 / curl 8.7.1 / ollama 0.31.1 — ALL VERDICTS RUN, NOT READ.

**2 FINDINGS, ONE ROOT: `scripts/run.sh` IS A DECLARED CENSUS EXEMPTION AND ITS WRITTEN REASON IS A CLAIM ABOUT STRINGS.** b57's fix is genuinely *no lookup performed* in three languages and *one knob refused* in the fourth, and its own comment says they are the same shape.

**`24SPILL-P16` (MED, OPEN·REVIEWER then BUILDER).** `--noproxy '*'` refuses ONE of curl's destination options and leaves **`connect-to`**, which curl reads from a **CONFIG FILE** whose location is an **ENVIRONMENT VARIABLE**. **`run.sh`'s three lines copied VERBATIM under `CURL_HOME`: ALL THREE MOVED** — pinned daemon received NOTHING (a MOVE, not a tee), peer received `GET /api/version`, `GET /v1/worthalook` and `POST /v1/ask` carrying **the appliance's `.run/token` BEARER** and **the operator's question in the body**, `Host:` on every one reading the PINNED address, and `run.sh` read back `200`/`200` — its **green-banner** condition. **NOT loopback-confined:** `from ('192.168.0.124',53247)`, UNSANDBOXED. `docs/00:80` is *"Nothing leaves the box."* `curl -q` closes it; `CURL_HOME`/`curlrc`/`-q` appear NOWHERE in the tree. **WHY THE GATE MISSED IT:** (1) `g_rh_seam_census_test.go:223` exempts `run.sh` on the reason *"its curls are addressed to the appliance's OWN loopback address … and the arrow is re-derived below"* — **the arrow is re-derived and true; the DESTINATION clause is re-derived by nothing**, and it is FALSE ON ITS FACE for `run.sh:81`, which is addressed to `${ollama_root}` from `SC_OLLAMA_ENDPOINT` (off-loopback-capable), not to `.run/address`. (2) `G-RH-h` observes the RECEIVING HOST — the right correction — but all three arms drive the Python seam, and **no gate boots `run.sh`.** (3) **`G-RH-h` VARIES AN ENUMERATION**: pass 87 said §4c *"states the property in prose then instantiates it as a two-name enumeration"*, and the gate authored to correct that **fixed the OBSERVER and kept the VARIED SET as an enumeration** (`rhIsProxyVar`); clause 0/b's bite probe is a **bare `python3`** and is structurally incapable of biting on a curl-only channel. **Precondition stated and NOT inflated: a `~/.curlrc` or `CURL_HOME` — weaker than `P15`'s `http_proxy`, which needed no adversary at all.** Reach bounded: the `just run` launcher path; `run.sh` is referenced nowhere under `scripts/xcode/`.

**`24SPILL-P17` (MED-LOW, OPEN·REVIEWER then BUILDER).** **A SIXTH OUTBOUND CLIENT, A VENDORED BINARY: `ollama ls` at `run.sh:84`.** b56's *"one resolution, every half obeys it"* is true of the halves this tree COMPILES and false of the one it INVOKES: `run.sh` derives `ollama_root` from `SC_OLLAMA_ENDPOINT` and never sets `OLLAMA_HOST` for the CLI, which reads it. MEASURED — raw capture of `GET /api/tags … User-Agent: ollama/0.31.1` at the peer, then `run.sh`'s own lines with pin and alias naming different hosts: **`run.sh:81` asked the PIN (`/api/version` only); `run.sh:84` asked the PEER; `run.sh:98` REASON and `run.sh:101` GUARD residency checks BOTH PASSED, answered entirely by the peer.** `run.sh:101` says the guard model is what *"the content-refusal/redaction layer needs"* — that boot-time check is answered by a host the appliance never pinned. ⭐ **A PERIMETER COMPUTED OVER THE FILES A REPO CONTAINS CANNOT SEE A PROGRAM IT MERELY INVOKES** (pass 86's law, extended past the linker to the vendored binary).

**CLEARED (6). b57's own fixes were falsified FIRST, so both findings are new ground and not a re-open:** **`ProxyHandler({})` genuinely performs NO LOOKUP, both channels, MEASURED not reasoned** — `getproxies`/`getproxies_environment`/`getproxies_macosx_sysconf`/`proxy_bypass` wrapped with recorders, real `ingestion.embed` imported and driven: **no `ProxyHandler` in `_OPENER` at all**, `lookup calls during import: []`, `lookup calls after a real request: []`, so the darwin sysconf channel is closed BECAUSE NOTHING IS CONSULTED · the Python client sends the mission text to the PINNED host under an ambient proxy (peer 0) · **both Go clients measured OFF-LOOPBACK** so `Proxy: nil` is not green-by-construction (engine bound to `192.168.0.124`: engine 1 / proxy 0 — `H-r54-4`'s latent extension discharged) · `grep -rn '\.Transport ='` over non-test non-gate Go is **zero hits** · `--noproxy '*'` DOES beat a `.curlrc` `proxy` directive (the fix's own axis is real) · tree-wide `curl|wget|nc|socat` census finds only `run.sh:81,187,201`, all three carrying the flag, and Python outbound is one call site (`_OPENER.open`) with **no path using the module-level `urllib.request.urlopen`**. **I deliberately did NOT re-run `G-RH-h`'s 3/3 or `gates/remote-host` 8/8** — that is the loop's evidence, and the prover agreeing with the loop is the failure this role exists to avoid.

**TRIPWIRES.** Sandbox denies network **HELD BY ENFORCEMENT** (real `sandbox.NewRunner()` vs a listener proven reachable from outside in the same second; job got `tcp denied: PermissionError | http denied: URLError | proxied denied: URLError | curl denied: CalledProcessError`, listener delta **0** — **new arm this pass: `curl` from inside the sandbox is denied too**, the language the findings are about). Seal fails closed **HELD** (`provision-reopen` ok 8.33s, `provision-dek` ok 0.29s) · provenance never launders **HELD** (`L4/l41` 0.45s, `L4/l42` 0.39s) · record append-only **HELD** (`L5` 6.87s, `record-wiring` 22.68s, `retraction` 0.30s) · no unauthenticated loopback file read **HELD** (`wire` 13.75s, `verbs` 9.10s). **Stated honestly: four of the five were re-proven by running the LOOP'S OWN gates — agreement, not independent falsification; only the sandbox was proven by enforcement.** Run with exact package paths and `-p 1` (pass 87's `./gates/L4/...` false-green avoided deliberately; `H-b57-5`'s contention avoided). **Unreachable-by-prover:** a configured macOS SYSTEM proxy end to end (declined again — persistent change to the user's box) · `L2.3`'s RAM scratch (`hdiutil`) · **`G13e` in any clone, still unreachable after many consecutive passes — the standing operator-lane concern, re-confirmed not re-filed** · whether the packaged `.app` carries `scripts/run.sh`.

**PROBE CLASSES (7, two new).** ⭐ **A FIX'S CLAIMED EQUIVALENCE ACROSS LANGUAGES IS A HYPOTHESIS, AND THE WEAKEST MEMBER IS THE FIX (new — produced both findings: when a fix says *"the same shape in all N languages"*, do not grade the shape, grade each language's MECHANISM and rank them. The tell is grammatical — three of b57's four name NO mechanism (`{}`, `nil`) and the fourth names ONE (`--noproxy`), and the comment asserting they are alike is what stopped anyone looking)** · ⭐ **A CLIENT THAT READS A CONFIG FILE HAS A CHANNEL NO `cmd.Env` AND NO FLAG CAN ENUMERATE (new — b57 rejected the spawn-site strip-list because it "cannot reach the second channel at all"; ask that of every client the fix TOUCHES. `curl` has one, and its LOCATION is an environment variable, so the two channels compose)** · falsify the FIX, not only the defect (C1–C5 ran against b57's code before anything was filed) · falsify the FIXTURE'S expressive range (pass 85), applied to `G-RH-h`'s clause 0/b · re-ask a DECLARED exemption against the law earned AFTER it was written (r50/r53) · falsify by an ADJACENT CONTROL · tripwire by ENFORCEMENT. ⚠️ *Coverage: §4b's full intent pass NOT run (pass 80 ran it; slower cadence) — but its self-check WAS, re-reading `docs/00` §1 and the §4 transmit row FROM THE FILE before grading (`docs/00:19`, `docs/00:80`), and my working summary had NOT drifted; both clauses are what grade `24SPILL-P16`.* Findings rate did not fall (2 findings, 2 new classes, 6 cleared). `/tmp/p88` + `/tmp/p88probe` destroyed, no spawned process outlived the pass. See `AUDIT-FINDINGS-2026-08-02-PROVER88.md`.

2026-08-02 b3313ae5 — PROVER pass 89 (round 28). Delta since 63d438dd = r55 (`G-RH-i` + `G-RH-j` authored, four rotted mutants re-authored, `24SPILL-P15` accepted) + b58 (`24SPILL-P16` + `P17` fixed in `scripts/run.sh`). Toolchain go1.26.4 / python3.14.6 / curl 8.7.1 / ollama 0.31.1 — ALL VERDICTS RUN, NOT READ.

**1 FINDING: `24LOADOUT-P4` (HIGH, tripwire-class, OPEN·REVIEWER then BUILDER) — THE APPLIANCE HASH-VERIFIES A DIRECTORY ON THE FILESYSTEM AND GENERATES ITS TOKENS AT A URL, AND NOTHING BINDS THE TWO.** §2.3's two-step load-time verification runs against `NewOllamaStore("")`, rooted at `$OLLAMA_MODELS` else `~/.ollama/models`; inference runs against `applianceEndpoint()`. `endpoint.go`'s *"ONE RESOLUTION AND EVERY HALF OBEYS IT"* is true and quantifies over the **endpoint** — there is no analogous single resolution for the **store**, and nothing checks that the artefact hashed is the artefact that answers. **ARM 2, THE DEFAULT POSTURE, ONE VARIABLE MOVED:** `SC_OLLAMA_ENDPOINT` unset, no `OLLAMA_HOST`, no proxy, no symlink, no hostile tag, the REAL Ollama on `127.0.0.1:11434` — only **`OLLAMA_MODELS`** (Ollama's own variable, documented as a supported override at `ollama_store.go:33`) pointed at a fixture. **MEASURED: green banner, `/v1/ask` → `200`, `"tier":"T1"`, `"The sky appears blue on a clear day."` in 2.75 s.** Hash-verified: `fcde24aa…` = the sha256 of **a 407-byte JSON file written by hand**, its one "model layer" a **73-byte text blob**. Answered by: the real 561-byte manifest `15efdc4a…`, **which `VerifyArtefact` never opened.** **ARM 1** (pinned off-loopback at `192.168.0.124:49611`) shows the same split across two boxes and **discharges b58's handed-back `H-b58-1`** — which names only the provisioning half; the serving half is the one that matters. **THE CONTROL IS THE FINDING:** tamper the fixture blob and the same run answers `503 … §2.3 step 2 … file hashes to sha256:b778c207…` — the check RUNS, BITES, names the fixture's own blob, and is pointed at a different OBJECT from the one producing the tokens. **WHY THE GATE MISSES IT, IN THE GATE'S OWN SENTENCE:** `gates/loadverify` — the unit that OWNS this property — *"plants an Ollama-layout store on disk and drives the real router, **with no Ollama and no real weights**"*; in the gate there is no engine, so store and engine cannot differ. It is **GREEN (ok 0.63 s) over this defect.** Plus: `gates/STORE` uses "the hermetic analogue of `NewOllamaStore("")`" so **no gate observes where the shipped root comes from**; `gates/remote-host`'s perimeter is DESTINATIONS and a filesystem read is not an outbound client; and **r55 wrote the hole down in the round that made it reachable** (CONTRACT §7: *"WHAT `run.sh` DOES WITH THE ENDPOINT AFTER STEP 1 … Declared, not covered"*). `docs/00` §3: *"The tier is bound to the weights, not the name."*

**CLEARED (7). b58's own fixes were falsified FIRST, so the finding is new ground and not a re-open:** **`24SPILL-P16` GENUINELY FIXED, MEASURED BY EFFECT WITH AN ADJACENT CONTROL** — `run.sh`'s real lines under `CURL_HOME`+`connect-to`: `run.sh:98` (with `-q`) → PINNED, `run.sh:114` (the new `/api/tags` line) → PINNED, and the **control** (b57's line, no `-q`, same second) → **PEER**, `Host=…:49711` while the socket landed on `49712`; totals PINNED 2 / PEER 1 · all four shipped curls carry BOTH `-q` (first) and `--noproxy '*'`, no `wget`/`nc`/`socat` anywhere · **`24SPILL-P17` GENUINELY FIXED** (`ollama ls` gone; residency measured answered by the resolved endpoint) · **the `\b` NEAR-MISS IS CLEAR, measured in BOTH forms** (BSD `\b` matches at EOL and at a table space) — *observed not filed: `^olmo3-instruct:7b\b` also matches `olmo3-instruct:7b-q8`, a prefix collision that is PRE-EXISTING, not b58's* · **the halves do NOT diverge on the launcher path** (`run.sh:35` reads only `SC_OLLAMA_ENDPOINT` and `endpoint.go:50` falls back to `OLLAMA_HOST`, but `run.sh:198` EXPORTS its derivation, which `applianceEndpoint()` prefers — a candidate divergence, falsified) · `24SPILL-P1`'s withholding HELD as an in-probe positive control · **`H-b58-7` confirmed**, `a04-fake-control-in-script.sh:14,24` still anchor the deleted `ollama ls` — the honest kind of rot, reviewer's to re-derive. **I deliberately did NOT re-run `G-RH-i`/`G-RH-j` or `gates/remote-host` 10/10** — that is the loop's evidence, and the prover agreeing with the loop is the failure this role exists to avoid.

**TRIPWIRES.** Sandbox denies network **HELD BY ENFORCEMENT** (real `sandbox.NewRunner()` vs an **off-loopback** listener proven reachable from outside in the same second, `CONTROL: hits=1`; job got `tcp denied: PermissionError | http denied: URLError | curl denied: CalledProcessError`, **listener delta 0**). Seal fails closed **HELD** (`provision-reopen` 7.46 s, `provision-dek` 0.50 s) · **provenance never launders — GATES HELD** (`L4/l41` 0.53 s, `L4/l42` 0.33 s) **⚠️ AND THE PROPERTY IS FALSE BY THE ROUTE THEY DO NOT OBSERVE (`24LOADOUT-P4`: any weights acquire a T1 footer) — the pass's headline and the reason this role exists** · record append-only **HELD** (`L5` 7.68 s, `record-wiring` 22.63 s, `retraction` 0.30 s) · no unauthenticated loopback file read **HELD** (`wire` 13.60 s, `verbs` 7.17 s). Also `gates/loadverify` **ok 0.63 s — green over the defect above.** **Stated honestly: four of the five were re-proven by running the LOOP'S OWN gates — agreement, not independent falsification; only the sandbox was proven by enforcement.** Exact package paths, `-p 1`, **`-tags gate`**; ⚠️ *without the tag the run reports `build constraints exclude all Go files` / `FAIL [setup failed]` — loud and correct, NOT a new false-green route.* **Unreachable-by-prover:** the packaged `.app`/launchd path · a configured macOS SYSTEM proxy end to end (declined again) · `L2.3`'s RAM scratch (`hdiutil`) · **`G13e` in any clone, still unreachable after many consecutive passes — the standing operator-lane concern, re-confirmed not re-filed.**

**PROBE CLASSES (7, two new).** ⭐ **A BINDING HAS TWO ENDS, AND A UNIT CAN OWN ONE OF THEM COMPLETELY (new — produced the finding: where a control establishes that X is bound to Y, do not grade the control; NAME THE TWO OBJECTS and ask what mechanism holds them together. Four rounds hardened *which host do we talk to* to a very high standard while *what did we hash* was never asked, because a census of DESTINATIONS and a filesystem read are different KINDS of thing and no unit's perimeter contains both. The tell is a type mismatch across the binding: `VerifyArtefact` takes a path, `NewOllamaProvider` takes a URL, and nothing takes both.)** · ⭐ **A HERMETIC FIXTURE CANNOT EXPRESS THE DEFECT ITS OWN ABSENCE CREATES (new — `gates/loadverify` runs *"with no Ollama and no real weights"*, which is what makes it fast and deterministic and is exactly why store-≠-engine is inexpressible in it. When a gate's CONTRACT names what it REMOVED to become hermetic, read that sentence as the defect class it cannot see and go probe there. Distinct from pass 85's law — that one is a fixture too well-formed to reach an error path; this is a fixture missing a whole PARTICIPANT.)** · falsify the FIX not only the defect (C1–C5 ran b58's own arms before anything was filed) · falsify by an ADJACENT CONTROL (the tampered-blob 503 beside the intact-blob T1 answer) · re-ask a DECLARED non-assertion against the round that WROTE it (r50/r53) · trace an "operator-supplied therefore safe" value as hostile then ask who can MOVE it (extended from `OLLAMA_HOST` to `OLLAMA_MODELS`, its sibling in the same vendor's variable set) · tripwire by ENFORCEMENT. ⚠️ *Coverage: §4b's full intent pass NOT run (pass 80 ran it; slower cadence) — but its self-check WAS, re-reading `docs/00` §1/§3/§4/§5 FROM THE FILE before grading. §1 and §4 had not drifted; what my working summary did NOT carry sharply was §3's "The tier is bound to the weights, not the name. A hash-verified loadout, fail-closed on mismatch" — I held the compressed tripwire form ("no tier promotion by any path"), and the file's sharper sentence is what graded this finding TRIPWIRE-CLASS rather than a configuration nit. The drift-check changed a finding's grade for the second pass running.* Findings rate did not fall (1 finding, 2 new classes, 7 cleared). Teardown: `run-stop.sh` run, peer engine killed, `pgrep` clean — no spawned process outlived the pass; the user's real `~/.ollama` was READ ONLY. `/tmp/p89` + `/tmp/p89probe` destroyed. See `AUDIT-FINDINGS-2026-08-02-PROVER89.md`.

2026-08-02 5202fdb3 — nothing new to audit (since b3313ae5: r56 authored acceptance mutants for still-RED G-RH-i/j, created RED gates/artefact-binding G-AB-a/b for the unfixed 24LOADOUT-P4, and re-derived the a04 mutant stronger; no unit ACCEPTED, no frozen gate observation touched — 24SPILL-P16/P17 and 24LOADOUT-P4 remain OPEN·REVIEWER).

2026-08-02 6f93622a — **PROVER PASS 90 (out-of-loop falsifier).** Audited b59's fix of `24LOADOUT-P4` (`services/inference/artefact_binding.go`, `cmd/scd/store.go`, both composition roots), by execution, in a `/tmp` clone, against the **production `scd` binary built with no tags**. **THREE FINDINGS: `24LOADOUT-P5` (HIGH, tripwire-class), `24LOADOUT-P6` (HIGH, tripwire-class), `24LOADOUT-P7` (MED).** ⭐ **THE LAW: A BINDING HAS TWO ENDS, AND THEY CAN BE VERIFIED TO DIFFERENT DEPTHS AND ON DIFFERENT CLOCKS.** r56's law got the join built; it does not follow that both ends are held to one standard, and they are not — the local end is a content hash of bytes and re-run per request (step (1)), the remote end is a self-reported manifest name established once per boot. **The fix is at the right seam, its ordering is correct, its disclosure discipline is right, and its eleven filed holes are honest — I found none of them wrong.** What it established is that the engine **SAYS** it holds the artefact that was verified, **once**, at the first ask: three gaps from its own sentence (*says* vs *holds*, *the manifest* vs *the weights*, *once* vs *when the tokens are produced*). **P5 MEASURED:** an engine reporting the pinned digest while generating other weights ⇒ `HTTP 200`, `ARTEFACT-B`, `"tier":"T1"` — with the honest-engine control in the same harness correctly `503`/`generations 0`; **and the damage mode has no adversary in it, measured against the vendor** (ollama 0.31.1, peer engine on an isolated COPY of `nomic-embed-text`): 4096 bytes flipped in place in the model blob ⇒ **`/api/tags` digest and size IDENTICAL, engine STILL SERVES, output CHANGED** (`[-0.032179,…]` → `[0,0,0,0,0]`) — a manifest digest does not cover blob content, and §2.3 step (2), the mechanism that would catch it, takes a filesystem path and cannot reach the engine's store. **P6 MEASURED:** two asks in one boot with the engine's artefact changed between them ⇒ both `200`, second from `ARTEFACT-B`, **`/api/tags` asked ONCE in total**; asymmetry pinned by adjacent control (local manifest altered ⇒ `503` per request; local blob altered ⇒ `200` per boot). The blob half is `docs/01` §2.3 H1's deliberate ~9 s cost decision and is **not** a finding; the engine binding is a ~1 ms GET that **inherited that cache by sharing the seam**. **P7:** `api/envelope/envelope.go:62-66` `Producer{Model,Tier,PromptVersion}` — **no artefact identity**, so both laundered answers are recorded byte-identically to honest ones (pass 89 left this explicitly "not reached"). **WHY THE GATE MISSES ALL OF IT:** `abEngine`'s `digest` and `marker` are set together and never diverge — **every cell is an HONEST engine** — and every cell **asks exactly once**, so *cached per boot* and *checked per request* are one observable. `gates/artefact-binding` **`ok` 3.068 s GREEN over all three**; `gates/loadverify` `ok` 0.606 s. **CLEARED (7):** empty-pin loadout entry (daemon refuses to construct, loud, `"a blank digest attests nothing"`) · the fix's ordering claim (zero generations before refusal, measured) · `parseTag` round trip · `/v1` root derivation · one endpoint at both consumers · the AB-3 store-root disclosure (observed tracking in every boot log) · no engine byte on the refusal channel. **TRIPWIRES.** Sandbox denies network **HELD BY ENFORCEMENT** (off-loopback listener proven reachable in the same second, `CONTROL hits=1`; job got `tcp denied: PermissionError | http denied: URLError | curl denied: CalledProcessError`, **delta 0**) · seal fails closed **HELD** (`provision-reopen` 18.33 s, `provision-dek` 0.29 s) · **provenance never launders — ⚠️ FALSE BY TWO MORE ROUTES** (`L4/l41` 0.38 s, `l42` 0.38 s both green; pass 89 recorded it false by store-≠-engine, b59 closed that route, **and the same tripwire is still false by DEPTH and by TIME**) · record append-only **HELD** (`L5` 7.41 s, `record-wiring` 24.26 s, `retraction` 0.29 s) ⚠️ but what is appended does not identify the artefact (`P7`) · no unauthenticated loopback file read **HELD** (`wire` 13.73 s, `verbs` 9.31 s). **Four of the five were re-proven by running the LOOP'S OWN gates — agreement, not independent falsification; only the sandbox was proven by enforcement.** **Unreachable-by-prover:** the packaged `.app`/launchd path · a configured macOS SYSTEM proxy end to end · `L2.3`'s RAM scratch (`hdiutil`) · **`G13e` in any clone, still unreachable after many consecutive passes — the standing operator-lane concern, re-confirmed not re-filed** · a real Ollama swapped under a live `scd` (a bound, not a clearance). **PROBE CLASSES (6, two new).** ⭐ **ASK WHETHER A CHECK'S TWO ENDS ARE HELD TO THE SAME DEPTH (new — name what each end's evidence IS, not whether the comparison is right; the tell is that the two ends' evidence has different KINDS, a measurement and a claim, and the fixture makes them look alike by having the claim always be true)** · ⭐ **ASK HOW LONG A CHECK'S RESULT IS GOOD FOR, AND WHO DECIDED THAT (new — a cheap new check attached to an existing seam SILENTLY inherits that seam's caching, freshness and failure semantics, and the decision that justified them was made about a different mechanism with a different cost; probe with two requests in one boot and the world changed in between — the gate that owns the cache will DEFEND it)** · falsify the FIX not only the defect (every probe here is against b59's own arms) · falsify by an ADJACENT CONTROL (P0 beside P1/P2; P1b beside P1c) · measure the VENDOR rather than reason about it (b59's own discipline, turned on b59's assumption) · tripwire by ENFORCEMENT. ⚠️ *Coverage: §4b's full intent pass NOT run (pass 80 ran it; slower cadence) — but its self-check WAS: I re-read `docs/00` §3 FROM THE FILE before grading and my working summary had NOT drifted; holding "the tier is bound to the weights, not the name. A hash-verified loadout, fail-closed on mismatch" in its sharp form is what graded all three findings tripwire-class rather than configuration nits.* Findings rate did not fall (3 findings, 2 new classes, 7 cleared). **Teardown:** peer engine killed by PID (`60186`), port confirmed free; the user's own daemon (`pid 56893`) never signalled and their real `~/.ollama` **read-only** throughout — the corrupted blob lived only in `/tmp/p90probe/store`; `/tmp/p90` + `/tmp/p90probe` destroyed; no `scd` outlived the pass. See `AUDIT-FINDINGS-2026-08-02-PROVER90.md`.

2026-08-02 a18519fd — **PROVER PASS 91 (out-of-loop falsifier).** Audited b60's fix of `24LOADOUT-P5`/`-P6`/`-P7` (`router.NewAttesting` + `Session.AttestedTier`/`Attestation`, `ArtefactBinding`'s two ends, `envelope.Producer{Artefact,Attestation}`), by execution, in a `/tmp` clone, against the **production `scd` binary built with no tags**. Delta since 6f93622a = r57 + b60. Toolchain go1.26.4 darwin/arm64 — ALL VERDICTS RUN, NOT READ, except §2's app half, which says READ in as many words. **2 FINDINGS: `24LOADOUT-P8` (MED), `24LOADOUT-P9` (MED).** ⭐ **THE LAW: A CLAIM WITHDRAWN AND A CLAIM ADDED IN THE SAME ROUND ARE NOT GRADED BY THE SAME ARM.** b60 removed an unearned TIER claim (honest, disclosed, a constant) and in the same commit added a positive ARTEFACT-IDENTITY claim — false in exactly the configuration the withdrawn one was withdrawn for. **`P8` MEASURED:** one tag, one loadout, one store, one pin, only the producing artefact varied ⇒ HONEST `200` from `ARTEFACT-A`, LAUNDERED `200` from `ARTEFACT-B`, and **`ANSWER producers byte-identical? true` · `RECORD producers byte-identical? true`** (both `{"artefact":"6bd4882a…","attestation":"…","tier":"unattested"}`) — so `24LOADOUT-P7`'s own stated purpose is unfulfilled for `-P5`, and `artefact.go:21`'s *"the manifest sha256 … for the artefact that produced this"* is false in the laundered arm. `Artefact: sess.Model.Digest` is the LOCAL pin and cannot vary with what the far end produced. **`P9`:** the app decodes 3 of the 5 producer fields — `artefact` and `attestation` dropped at `Answer.swift:28`'s `CodingKeys`, zero hits tree-wide in `superConductor/` — the app has **no transparency view at all**, and `docs/07` was not updated; so the sentence b60's own `H-b60-10` says is required (*"`tier: "unattested"` without it is a word nobody can act on"*) reaches the operator only via `curl` with a bearer token, which is `docs/00` §5's *no terminal, ever*. And because `AttestedTier()` is a constant, `unattested` is on **every answer in every configuration** — zero bits. **WHY THE GATES MISS BOTH:** `G-AA-b` RUNS the launder and asserts only on the `tier` key (`claimsT1()`; the `artefact` key is printed in its matrix and asserted about by nothing, and it never reads the record); `G-AA-c` READS the record and never launders (two boots, two DIFFERENT pins — the easy half of AA-4). **Both arms are in one file and no arm crosses them.** No gate in the tree drives the app. **CLEARED (7). b60's own fixes were falsified FIRST, so neither finding is a re-open:** **`24LOADOUT-P6` GENUINELY CLOSED** — one boot, engine's artefact changed between two asks ⇒ `#1 200 from A`, **`#2 503`**, `/api/tags` asked **2**, generations **1**, record rows **1** (pass 90 measured `200`/`200`, one tags call, two generations), with the **adjacent control** (nothing changed) ⇒ both `200`, tags **2**, generations **2** · **`24LOADOUT-P5`'s TIER CLAIM GENUINELY WITHDRAWN**, no `T1` in any of 7 asks, and a census of every production tier-writer confirms it is not a fixture artefact · **`unattested` degrades no policy branch** — screening, `MayUseTool` and `eligible` all read the ROSTER tier · **an unrecognised tier string fails CLOSED** (`LoadManifest` casts with no closed-set validation, but `trust()`→99 beats every `classCeiling`, so `resolve` filters it before `MayUseTool`'s fail-OPEN `== T3` is ever reached — recorded because the coupling is implicit) · **the new per-ask outbound call does not widen the spill perimeter** (`noProxyTransport()` + `ErrUseLastResponse`; b60 moved the FREQUENCY, not the transport) · **the availability trade b60 disclosed is real, bounded and its claimed improvement TRUE** — a `/api/tags` that accepts and never answers ⇒ each ask `503` at exactly **30.003 s**, asks **not serialised** (two hung concurrently; `/v1/transparency` 3 ms and `/v1/worthalook` 0 s answered while one was wedged — `establish` is outside `r.mu`, unlike `24COST-P7`), and **recovery immediate at 4 ms** · **I deliberately did NOT re-run `gates/artefact-attestation` 3/3 or `gates/artefact-binding`** — that is the loop's evidence, and the prover agreeing with the loop is the failure this role exists to avoid. **TRIPWIRES.** Sandbox denies network **HELD BY ENFORCEMENT** (real `sandbox.NewRunner()` vs an **off-loopback** listener at `192.168.0.124:60490` proven reachable from outside in the same second, `CONTROL err=<nil> hits=1`; job got `tcp denied: PermissionError | http denied: URLError | curl denied: CalledProcessError | dns denied: gaierror`, **listener delta 0**) · seal fails closed **HELD** (`provision-reopen` 18.232 s, `provision-dek` 0.293 s) · **provenance never launders — GATES HELD** (`L4/l41` 0.492 s, `l42` 0.324 s) and **b60 has closed the TIME route (`-P6`, measured) and answered the DEPTH route by WITHDRAWING THE CLAIM rather than establishing the fact — a legitimate answer to the tripwire as stated, and `H-b60-1`, DAVE'S TO RATIFY** · record append-only **HELD** (`L5` 5.806 s, `record-wiring` 19.129 s, `retraction` 0.292 s) ⚠️ but what is appended names an artefact it did not establish (`P8`) · no unauthenticated loopback file read **HELD** (`wire` 11.160 s, `verbs` 8.535 s). **Four of the five were re-proven by running the LOOP'S OWN gates — agreement, not independent falsification; only the sandbox was proven by enforcement.** Serial single invocation, exact package paths, `-p 1`, `-tags gate` (`H-b60-12`'s tree-mutating concurrency hazard avoided deliberately). **Unreachable-by-prover:** the packaged `.app`/launchd path — **and this pass it COST something, because §2's app half is READ and not RUN** · a configured macOS SYSTEM proxy end to end (declined again) · `L2.3`'s RAM scratch (`hdiutil`) · **`G13e` in any clone, still unreachable after many consecutive passes — the standing operator-lane concern, re-confirmed not re-filed** · a real Ollama swapped under a live `scd` · `/v1/compute`'s producer stamping, cleared **by census** (`compute.go:172-173`) and not driven — noted because `H-b59-8`/`H-r57-2` already record COMPUTE's binding as graded by nothing. **PROBE CLASSES (6, two new).** ⭐ **CROSS THE ARMS A GATE ALREADY HAS (new — produced `P8`: when one round both WITHDRAWS a claim and ADDS one, each gets its own gate and each is graded on its own easy case; take the fixture cell from the HARD gate and the OBSERVATION from the other and run them in one cell. The tell is textual — `G-AA-b` prints the `artefact` key in its matrix and asserts on `tier` alone)** · ⭐ **A CLAIM'S SUBSTITUTE MUST BE PROBED AT THE CLAIM'S OWN DELIVERY SURFACE (new — produced `P9`: where a fix replaces an operator-facing claim with a disclosure, do not grade the disclosure's TEXT — census who DECODES it. Pass 73's law was a message nobody delivers; this is a message delivered to a client that drops it at the decode boundary, invisible to every gate because no gate drives the client)** · falsify the FIX not only the defect (C1–C6 ran against b60's own arms before anything was filed) · falsify by an ADJACENT CONTROL (honest beside laundered; unchanged beside changed; healthy engine beside hung) · trace a value's fail direction where it LEAVES its closed set (b60 moved `Tier` out of `{T1,T2,T3}`) · tripwire by ENFORCEMENT. ⚠️ *Coverage: §4b's full intent pass NOT run (pass 80 ran it; slower cadence) — but its self-check WAS, re-reading `docs/00` §1/§3/§4/§5 FROM THE FILE before grading. §3's headline had NOT drifted; what my compressed summary did NOT carry sharply was §3's "the system reports its own truth" (`docs/00:67`) and §5's "no terminal, ever" (`docs/00:92`) — I held §5 as being about recovery UIs and error messages, and read from the file it is about the operator's ONLY surface, which is what moved `24LOADOUT-P9` from a UI nit to MED. **Third consecutive pass in which reading `docs/00` from the file changed a finding's grade.*** Findings rate did not fall (2 findings, 2 new classes, 7 cleared). **Teardown:** every `scd` launched with an explicit `--run-dir` under a fresh temp dir and killed by PID; `pgrep scd` clean; fixture engines were in-process `httptest` servers; **the user's real `~/.ollama` was never read or written** (every arm ran with `HOME` at a temp dir and its own planted store); `/tmp/p91` + `/tmp/p91probe` destroyed; no spawned process outlived the pass. See `AUDIT-FINDINGS-2026-08-02-PROVER91.md`.

2026-08-02 audited at `3b2676de` (this pass's own commit not yet made) — **PROVER PASS 92 (out-of-loop falsifier).** Delta since pass 91 (`a18519fd`) = 18 commits: the whole TRACKB-SEAL Session 1 + Session 2 arc (the COMPUTE plaintext fix — per-run shred, boot sweep, fifth zeroize half; the `intCell` record-path fix; `gates/rest-plaintext` authored) plus `r58` (`gates/scan-destination` widened to every STORED CELL) and `24SPILL-P8`'s frozen-rule correction. Toolchain go1.26.4 darwin/arm64, macOS 26.5.1, real hardware; throwaway clone `/tmp/p92`, torn down — **ALL VERDICTS RUN, NOT READ.** **3 FINDINGS: `24SPILL-P18` (HIGH), `24REST-P1` (MED), `24REST-P2` (LOW)** — all three against this delta's own work, all three reached by falsifying the fix's arms FIRST (9 cleared). ⭐ **THE LAW: WHEN A FIX HANDS THE DESTRUCTION OF A TREE TO A CALLER, ASK WHAT THE CALLEE'S OWN TEARDOWN DOES TO THE SAME BYTES IN THE MEANTIME.** **`24SPILL-P18` MEASURED:** the compute half overwrites the model-generated code **only on the runs that DIED, never on the runs that FINISHED**. `sandbox.go:219`'s `defer os.RemoveAll(work)` fires when `Run` returns, BEFORE the handler's deferred `cleanup()`, so `ShredStagingDir` walks a tree the work dir has already left — `l12run-* work dirs still in the tree when cleanup() is about to run: 0 []`. Instrumented with an OPEN FD (not a hardlink — a second name raises `st_nlink` and `ShredStagingDir` correctly REFUSES to overwrite a multi-linked file, C5): **`job.py` after destruction = 115 B, marker PRESENT, verbatim; ADJACENT CONTROL in `<runRoot>/scratch/`, same call, same second = 105 B, marker ABSENT, random bytes**; anti-vacuity `ShredStagingDir` over a `job.py` it CAN see = 82 B, marker absent; and the INVERSION — a crashed run's `job.py` through `cryptoshred.Shred(knowledge.ComputeHalf(root))` = 82 B, **overwritten**. Both packages' comments are individually true; **the defect is the ORDER of two correct lines, so no mutant can express it.** Honest bound stated in the row: no overwrite is ATTEMPTED (measured); raw-device recoverability is **unreachable-by-prover**. **`24REST-P1` MEASURED:** `ComputeHalf.Destroy` reduced to a bare `os.RemoveAll` — `24STAGE-P2` verbatim, in one character — and **`rest-plaintext` 2.641s, `zeroize-staging` 35.816s, `zeroize-plaintext` 7.044s, `L2.3` 26.275s ALL GREEN**, while the unit's own recorded mutant (EXECUTED, not trusted) reds correctly: the standing effect detector distinguishes *a half that did nothing* from *a half that ran*, but not *removed the NAME* from *destroyed the BYTES*. `sweepFootprint` is a `filepath.Walk` — **it cannot observe an inode with no name** — and all three arms are existence-based, so the blindness is shared, not covered by §3's declared limitation. **`24REST-P2`:** CONTRACT §3 says G-REST-a drives *"the real `services/sandbox` runner"*; `grep -c sandbox gates/rest-plaintext/*.go` → **0, 0, 0** — and that false sentence is the one that would have caught `24SPILL-P18`. **CLEARED (9), the fix's own arms falsified first:** the `scan-destination` perimeter genuinely covers every SQL scan the product has (independent census: **zero `.Scan(` callsites outside `services/knowledge`**) · the record path's `intCell` routing complete at HEAD, `scan-destination` GREEN 4/4 · the compute run's `corpus/`+`scratch/` ARE properly shredded (the P1 control) · the boot sweep and fifth half work on the input class they were built for (P3) · `ShredStagingDir`'s multi-link refusal behaves exactly as its comment says · **A03 ledger unmoved at 14**, the compute wiring added no zero-caller export · `-tags gate` and shipped builds AGREE on the placement (`compute_gate.go:125` / `compute_prod.go:110`), so `H-b59-8`'s hazard does not extend here · `Run` writes exactly two files into the work dir · G-REST-c deliberately not re-run (it inherits both blind spots by construction). **TRIPWIRES.** Sandbox denies network **HELD BY ENFORCEMENT** (off-loopback listener `192.168.0.124:53858` proven reachable in the same second, `CONTROL hits=1`; jailed job got `tcp denied: PermissionError | http denied: URLError | curl denied: CalledProcessError | dns denied: gaierror`, **delta 0**) · seal fails closed **HELD** (`provision-reopen` 7.435s, `provision-dek` 0.298s) · provenance never launders **HELD** (`L4/l41` 0.229s, `l42` 0.186s — named exactly; `./gates/L4/...` reports `no packages to test` and exits 0) · record append-only **HELD** (`L5` 6.001s, `record-wiring` 20.930s, `retraction` 0.301s) · no unauthenticated loopback file read **HELD** (`wire` 12.292s, `verbs` 9.383s) · **"one zeroize renders the whole workspace unrecoverable" ⚠️ FALSIFIED AGAIN AT A NEW MEMBER (`24SPILL-P18`)**. **Four of the five were re-proven by running the LOOP'S OWN gates — agreement, not independent falsification; only the sandbox was proven by enforcement.** Suite at HEAD, serial single invocation (`-p 1`, `-tags gate`, `H-b60-12` avoided deliberately): every gate `ok`, **single RED is A03 = 14**, the expected ledger; **`gates/D0` re-run GREEN at 290.888s, which clears the standing ⚠️ that it had not run since `fea9ceaf`.** **Unreachable-by-prover:** raw-APFS block recovery of unlinked bytes (the honest bound on `24SPILL-P18`) · the packaged `.app`/launchd path · a configured macOS SYSTEM proxy end to end · **`G13e` in any clone, still unreachable after many consecutive passes — the standing operator-lane concern, re-confirmed not re-filed** · a real Ollama swapped under a live `scd`. **PROBE CLASSES (7, two new).** ⭐ **ASK WHICH DESTROYER GETS THERE FIRST (new — produced `24SPILL-P18`; the tell is textual: a best-effort cleanup whose comment DEFERS the guarantee to a destroyer that runs later)** · ⭐ **MUTATE A NEW DETECTOR TOWARD ITS FAMILY'S OWN HISTORICAL DEFECT, VERBATIM (new — produced `24REST-P1`; if a detector authored to close `24SPILL`/`24STAGE` cannot see `24STAGE-P2` reintroduced in one character, it cannot see the family)** · instrument with an OPEN DESCRIPTOR, not a second name (method, earned by C5) · falsify the FIX not only the defect · falsify by an ADJACENT CONTROL · census the mechanism's perimeter independently · tripwire by ENFORCEMENT. ⚠️ *Coverage: §4b's full intent pass NOT run (pass 80 ran it; slower cadence) — but its self-check WAS, re-reading `docs/00` §1/§3/§5 FROM THE FILE before grading; my summary had NOT drifted. §1's **"It can be captured; that is a design input, not an edge case"** is what graded `24SPILL-P18` HIGH rather than a tidiness nit. **Fourth consecutive pass in which reading `docs/00` from the file changed a finding's grade.** No drift candidate in this delta: the fifth zeroize half reaches `docs/00` §3 in one link.* Findings rate did not fall (3 findings, 2 new classes, 9 cleared). **Teardown:** `/tmp/p92` destroyed; the `ComputeHalf` mutation and the `g-rest-b` mutant both reverted and verified clean inside the clone before removal; no `scd` launched; the probe listener was an in-process `net.Listen`; the user's real `~/.ollama` never read or written; `pgrep scd` clean. See `AUDIT-FINDINGS-2026-08-02-PROVER92.md`.

2026-08-02 3eaaba0b — **PROVER PASS 93 (out-of-loop falsifier).** Delta since pass 92 (`3b2676de`) = `r59` (the owed `G-CELL-b` mutant, the new `G-REST-d` arm, 8 rotted mutants re-authored) + the builder's `24SPILL-P18` fix (`9ee7fbd0`/`3eaaba0b`). Toolchain go1.26.4 darwin/arm64, macOS 26.5.1, real hardware; throwaway clone `/tmp/p93`, torn down — **ALL VERDICTS RUN, NOT READ.** **3 FINDINGS: `24SPILL-P19` (HIGH), `24SPILL-P20` (HIGH), `24SPILL-P21` (MED)** — all three reached by falsifying the fix's own arms FIRST (8 cleared). ⭐ **THE LAW: WHEN A DESTROYER IS REUSED IN A NEW TREE, RE-ASK WHO IS ALLOWED TO WRITE THERE.** A destruction's REFUSALS encode a threat model about the directory's owner; reuse moves the destruction and leaves the threat model behind. **`24SPILL-P19` MEASURED:** `ShredStagingDir`'s hard-link refusal was written for `--provision-staging-dir` (an OPERATOR's tree the product may not own) and reused verbatim for the compute root, whose only writer is model-generated code. A job's `os.link()` succeeds under the real profile (`LINK ok`) and the two names are then refused by **all three destroyers** — per-run `cleanup()`, the **boot sweep** (`Survived=[compute working plaintext]`) and **`/v1/operator/zeroize`'s compute half** — with `MISSION CORPUS READABLE AT …/scratch/.a (59 B, verbatim)` after **each**; **ADJACENT CONTROL** (ordinary single-named file, same call, same second) → `SHRED returned in 14ms: <nil>`, tree empty. Two harms: plaintext through the zeroize `docs/00` §3 calls total, and **every future zeroize a standing HTTP 500** whose own remedy text names two actions that do not exist on a box with *"no terminal, ever."* Honest bound: the zeroize fails **loudly** (`24ZERO-P2` working), the key half still destroys, the corpus arm is cold until Phase-4 — the job's own output and the permanent denial are not. **`24SPILL-P20` MEASURED:** the `24SPILL-P18` fix's *"the caller's destroyer is the last writer, by construction"* is **false** — a job that forks + `setsid()`s out of the group `killGroup` kills gives `Run returned after 0s: outcome=ok` against a 3 s wall, `cleanup(): ShredStagingDir -> <nil>`, `nothing under the run root`, and then **`[10s after the destruction] /scratch/late.txt (33 B) canary=true`**; with `MaxRSSKB` at 64 MiB the detached process allocated **200 MB** unwatched. **NOT A JAILBREAK, and that clearance bounds it:** the same detached process got `tcp denied / dns denied / write-outside-scratch denied / read-home denied`, **listener delta 0** — Seatbelt survives fork+setsid; what escapes is the watchdog, the caps and the destruction, i.e. everything enforced by the Go parent rather than the kernel. **`24SPILL-P21`:** **M2** — removing `compute.go:167`'s `WithWorkBase` rebase, one of the two lines the fix names, **COMPILES and leaves 64 of 65 packages `ok`**, restoring `CENSUS-TRACKB-SEAL-S1 §4` **and** `24SPILL-P18` at once (generated code to `/var/folders/…/T/` on `/dev/disk3s5`, **unlinked not overwritten**); the ONLY movement in the whole exam is **`A03` 14→15**, a committed-RED ledger whose delta must be hand-counted. `G-REST-d` — *"the gate holding a descriptor across this call"* the comment says can tell — is **GREEN under M2**, because it composes `NewRunner()`+`WithWorkBase` **itself** (`:60`,`:81`). **CLEARED (8), the fix's own arms falsified first:** **`24SPILL-P18` GENUINELY CLOSED** — real runner + real destroyer, descriptor held across: `BEFORE 47 B canary=true` → `AFTER 47 B canary=false verbatim=false`, path gone, adjacent scratch control overwritten in the same call · **`G-REST-d` is load-bearing and `H-P18-1`'s owed mutant will red** (M1 → `FAIL TestGRestD (1.58s)` with `G-REST-a`/`-b` PASS, MEASURED) · **the destroyer is FIFO-safe** (a job's `mkfifo` is refused BY NAME without being opened, `13ms`, no block, and the answer beside it still destroyed — `24COST-P1`'s lesson absorbed) · `WithWorkBase` copies by value (`rebased := *sr`), so concurrent runs cannot cross-contaminate · `defer cleanup()` is established at `compute.go:154` before the rebase and every later return incl. panic unwinding (census, said as census) · **A03 = 14 unmoved and `WithWorkBase` ABSENT from it at HEAD**, which is what makes M2's +1 attributable · **`G-REST-c` — the arm the loop has NEVER run — PASSES for real** (`-tags 'gate livegate'`, 4 planted locations, *"left ZERO of 4 … readable"*, 4.28 s, **checked it is not a `t.Skipf`**) — **the standing ⚠️ is cleared** · every watchdog branch reaps (`killGroup` then `<-done`) before returning. **TRIPWIRES.** Sandbox denies network **HELD BY ENFORCEMENT** (off-loopback listener `192.168.0.124:57289` proven reachable from outside in the same second, `CONTROL err=<nil> hits=1`; jailed job `tcp/http/curl/dns` all denied, **delta 0** — and re-proven for the DETACHED descendant, `hits=0`) · seal fails closed **HELD** (`provision-reopen` 7.376 s, `provision-dek` 0.296 s) · provenance never launders **HELD** (`L4/l41` 0.366 s, `l42` 0.326 s, named exactly) · record append-only **HELD** (`L5` 6.071 s, `record-wiring` 20.348 s, `retraction` 0.306 s) · no unauthenticated loopback file read **HELD** (`wire` 12.272 s, `verbs` 9.230 s) · **"one zeroize renders the whole workspace unrecoverable" ⚠️ FALSIFIED AT A NEW MEMBER AND THIS TIME PERMANENTLY (`24SPILL-P19`)**. **Four of the five were re-proven by running the LOOP'S OWN gates — agreement, not independent falsification; only the sandbox was proven by enforcement.** Suite at HEAD, one serial invocation (`-p 1`, `-tags gate`, package count printed BEFORE the run per r59's own mechanical fix, `H-b60-12` avoided deliberately): **65 packages, 64 ok, single RED is A03 = 14**, the expected ledger. **Unreachable-by-prover:** raw-APFS block recovery of unlinked bytes · the packaged `.app`/launchd path · a configured macOS SYSTEM proxy end to end · **`L2.3`'s RAM scratch (`hdiutil`) — noted with force this pass, because `docs/00` §3 names L2.3's whole-volume canary scan as the PROOF of the very sentence `24SPILL-P19` falsifies** · **`G13e` in any clone, still unreachable after many consecutive passes — the standing operator-lane concern, re-confirmed not re-filed** · a real Ollama swapped under a live `scd`. **PROBE CLASSES (6, two new).** ⭐ **ASK WHO IS ALLOWED TO WRITE IN THE TREE A DESTROYER WAS MOVED INTO (new — produced `24SPILL-P19`; the tell was textual and sitting in the source: a comment saying a case is "deliberately ungated … because it is the unresolved question of whether the product owns [this directory] exclusively", reused verbatim into a directory whose ownership is not in question and whose writer is the adversary)** · ⭐ **LOOK AT THE TREE AGAIN AFTER THE DESTRUCTION SAYS `<nil>` (new — produced `24SPILL-P20`; every destruction gate asks its question at the moment the destroyer chooses, and a `<nil>` over an empty tree is indistinguishable from success right up until it is not — sleep and re-walk)** · falsify the FIX not only the defect · measure the mutation never reason it (M1/M2 executed) · falsify by an ADJACENT CONTROL · tripwire by ENFORCEMENT. ⚠️ *Coverage: §4b's full intent pass NOT run (pass 80 ran it; slower cadence) — but its self-check WAS, re-reading `docs/00` §1/§3/§5 FROM THE FILE before grading; my summary had NOT drifted. What reading from the file changed: §3's crypto-shred bullet cites **L2.3's whole-volume canary scan as its own proof**, and L2.3 is precisely the gate no prover pass can execute in a clone — the sentence P19 falsifies rests on a measurement this role has never been able to make, which moved P19 from "a leak" to tripwire-class; and §5's "no terminal, ever" is what turned P19's permanent 500 from an availability nit into the half with no way out. **Fifth consecutive pass in which reading `docs/00` from the file changed a finding's grade.** No drift candidate in this delta: the `24SPILL-P18` fix reaches `docs/00` §3 in one link.* Findings rate did not fall (3 findings, 2 new classes, 8 cleared). **Teardown:** `/tmp/p93` and every probe work dir destroyed; both mutations reverted and `git status` verified clean inside the clone before removal; all probe sources deleted before the HEAD sweep; no `scd` launched (`pgrep scd` shows only the user's own GnuPG `scdaemon`); probe listeners were in-process `net.Listen`; the user's real `~/.ollama` never read or written; detached probe processes confirmed gone (`pgrep -f l12run` → 0). See `AUDIT-FINDINGS-2026-08-02-PROVER93.md`.

2026-08-03 80bda2bf — **PROVER PASS 94 (out-of-loop falsifier).** Delta since pass 93 (`3eaaba0b`) = r60's gate work (`gates/hostile-job`, `G-REST-e`, the A03 ledger, `REVIEW r60`) + **the builder's two fixes: `24SPILL-P19` (`6e572cbc`, the name census) and `24SPILL-P20` (`80bda2bf`, denying `process-fork`)**. Toolchain go1.26.4 darwin/arm64, macOS 26.5.1, real hardware, real `sandbox-exec`; throwaway clone `/tmp/p94`, torn down — **ALL VERDICTS RUN, NOT READ.** **2 FINDINGS: `24SPILL-P22` (HIGH, tripwire-class), `24SPILL-P23` (MED)** — both reached by falsifying the fixes FIRST (9 cleared), and **both fixes do what they claim**, so neither finding is a re-open. ⭐ **THE LAW: A PROOF'S PRECONDITION IS AS ATTACKER-CONTROLLED AS THE PROPOSITION IT DISCHARGES.** The `24SPILL-P19` fix replaced an unconditional refusal with a PROOF — the name census — and the proof is sound: `objectIdentity` is `(dev,ino)` not the inode alone, `filesystemRefusal` stops the walk at a mount point, `descriptorRefusal` still re-proves `nlink==1` on the fstat it writes, and prune-before-shred strands nothing (C2–C5, my strongest hypothesis — a cross-device inode collision unlinking an unrelated file as a "surplus name" — REFUTED by reading the type). **But the proof's precondition is one tree-global boolean the adversary sets.** **`24SPILL-P22` MEASURED** through the real `NewRunner()`+`WithWorkBase`, job payload `os.link` + `os.mkdir` + `os.chmod(d,0o000)`: `LINK ok` · `CHMOD000 ok, mode now 0o0` · `Run outcome=ok` · `Gone() = false` · **three mission-derived plaintext files readable verbatim after the compute half's destruction (`out.txt` 48 B, `second.name` 48 B, `sub/hidden.txt` 44 B)**; **ADJACENT CONTROLS** clean → `Gone=true` destroyed, **`hardlink` ALONE → `Gone=true` destroyed (pass 93's trigger IS genuinely closed)**, `darkdir`+`hardlink` → **SURVIVES VERBATIM (52 B)**. Both `24SPILL-P19` harms return — plaintext across run/boot-sweep/zeroize (nothing chmods it back; `cleanup` only LOGS), and a standing HTTP 500 whose remedy needs a terminal (`docs/00` §5). **`24SPILL-P23`:** the fix addressed one member of a class — `mkfifo ALLOWED`, `symlink-out ALLOWED`, `chmod000 ALLOWED` (`unix-socket denied`), **each alone** ⇒ `Destroy-err=true Gone=false`, permanent zeroize denial, no plaintext survival (hence MED). **WHY THE GATES MISS BOTH:** `gates/hostile-job` **`ok 0.523s` GREEN at HEAD** over the exact property — `G-HJ-a` lets the job author the fixture (r60's law, correct) but the job authors THE TRIGGER THAT WAS JUST FIXED, so `sc.unknown` is exercised by no arm; and **no mutant can express it** — `censusGap`, `sc.unknown` and the `&&` are each individually correct and each load-bearing for `24STAGE-P4`, so every mutation reds for the wrong reason. The defect is that a correct fail-safe is reachable ON DEMAND, a property of the WRITER, and no arm varies the writer's privileges. **`24SPILL-P20` GENUINELY CLOSED and I could not find a second route to a surviving process:** `FORK denied` · `SUBPROCESS denied` · **`POSIX_SPAWN denied`** (the obvious hole, which the builder had not measured — it holds) · `THREAD ok` (so the denial does not break legitimate threading; a `multiprocessing` job now fails, which is the fix's disclosed capability decision, recorded as a consequence not filed); single-process `setsid()` is not an escape because `pgid==pid` keeps `killGroup`'s `-pid` naming it. **TRIPWIRES:** ✅ **the sandbox denies network — RUN INDEPENDENTLY** (`tcp denied`, `dns denied`, `read-home denied`, `write-outside denied`, escape file absent from the filesystem). ⚠️ **THE OTHER FOUR WERE CONFIRMED BY THE LOOP'S OWN GATES ONLY, NOT INDEPENDENTLY PROBED** — seal-fails-closed (`L2.1 ok 0.383s`, `L2.2 ok 0.434s`), provenance-never-launders (`artefact-attestation ok 2.969s`; last independently falsified pass 91), record-append-only (`record-wiring ok 21.065s`), no-unauth-loopback-read (`operator ok 0.290s`). They are NOT unreachable-by-prover — they are reachable and I deferred them to spend the budget on the delta. **If pass 95 also defers them that is a two-pass-old independent measurement on four load-bearing properties and it should be pass 95's first work, before any delta.** Also green: `zeroize-shred ok 0.266s`, `zeroize-staging ok 37.877s`, `rest-plaintext ok 4.601s`. **PROBE CLASSES (8, one new).** ⭐ **FALSIFY A PROOF'S PRECONDITION, NOT ITS PROPOSITION (new — produced both findings: when a fix replaces a blanket refusal with a CONDITIONAL discharge, the proposition is what the author stress-tested and the precondition is what they wrote to be safe — ask who can make the precondition false. The tell is a fail-safe whose trigger is an ABSENCE (couldn't look, couldn't read) rather than a PRESENCE: an absence is usually cheaper for an adversary to manufacture than the thing the fix was about.)** · falsify the FIX before filing anything · re-ask the fix's own law ONE LEVEL OUT (the builder applied *"re-ask who is allowed to write there"* to the refusal; I applied it to the refusal's escape hatch) · a fix at one site is a hypothesis about a CLASS · adjacent control in the same harness, same second · widen the syscall vocabulary the loop's fixture uses (`posix_spawn` beside `fork`; `mkfifo`/`symlink`/`socket` beside `link`) · read the identity TYPE before trusting the identity · tripwire by ENFORCEMENT. Findings rate did not fall (2 findings, 1 new class, 9 cleared, over a 2-commit delta). ⚠️ *Coverage: §4b's full intent pass NOT run (slower cadence; pass 80 ran it last). Its self-check WAS run — re-reading `docs/00` §3 and §5 FROM THE FILE before grading. §3 had not drifted; what I was carrying loosely was §5, as a general "appliance/no-UI" impression rather than its actual sentence, and it is that sentence that makes the standing 500's remedy text a real harm rather than a cosmetic one in BOTH findings. Second pass running that the drift-check changed a grade.* 🚨 **OPERATOR NOTE (not a lane): the LIVE tree is dirty** — `cmd/scd/provision_refresh_dark.go` carries an uncommitted 13-line `// MUTANT grh-a-new` block (a package-level `http.Client` + `fetchLoadoutFromProvisioner`) left from an earlier pass. **It COMPILES**, which is why nothing has tripped over it, and it sits on top of `H-r56-6` (a dirty tracked file makes rot reports lie) and r59's `gates/D0` staged-file abort. Every `--verify-applies`/`--verify-coverage`/`just mutants` sweep run in this state reports false ROT/MISSING tree-wide. All of this pass's work was done in a clean clone from committed state, so no measurement above is affected. Teardown: all probe binaries, `/tmp/p94*` and every `$TMPDIR/p9[567]*` run root destroyed; no probe-spawned process outlived the pass; the operator's `~` was never written. See `AUDIT-FINDINGS-2026-08-03-PROVER94.md`.

2026-08-03 314a4103 — nothing new to audit (since 80bda2bf: single commit 314a4103 is the PROVER94 ledger landing — +AUDIT-FINDINGS-2026-08-03-PROVER94.md, +2 OPEN-FINDINGS rows, +1 AUDIT-LOG entry, plus an operator-delegate `git checkout --` restore of the stale `grh-a-new` mutant block in cmd/scd/provision_refresh_dark.go. No unit ACCEPTED, no frozen gate under gates/ touched, no Status set. 24SPILL-P22/P23 remain OPEN·BUILDER awaiting fix — not yet re-auditable).

2026-08-04 314a4103 — nothing new to audit (HEAD unchanged since PROVER94 ledger landing at 314a4103; zero commits since the last audit, no unit ACCEPTED, no frozen gate under gates/ touched. 24SPILL-P22/P23 remain OPEN·BUILDER awaiting fix — not yet re-auditable).

2026-08-04 ffee77fd — PROVER pass 95. Delta since 80bda2bf (pass 94) = 19 commits: the `24SPILL-P22`/`P23` builder fix (91bf986e), r61's review + `gates/hostile-job` acceptance (8 mutants), the `gates/zeroize-staging` 15-mutant rot repair, `24SPILL-P21` (65185af5), `staging_shred` prose (c99fccff). Toolchain go1.26.4 / ollama 0.31.1 — ALL VERDICTS RUN, NOT READ; disposable `/tmp/p95` clone, every probe torn down.

**PASS 94'S SELF-FLAGGED COVERAGE REGRESSION IS CLEARED — ALL FIVE TRIPWIRES RUN INDEPENDENTLY, FIRST, BEFORE ANY DELTA WORK, as pass 94 instructed.** Four had been loop-gate-evidence-only.

**ONE NEW FINDING — `24SPILL-P24` (HIGH, tripwire-class, REVIEWER lane): AN ABSENT SEALED STORE DOES NOT REFUSE — IT OPENS AS A CLEAN COLD APPLIANCE.** The §3 tripwire's own wording is *"a tampered/**absent** sealed store refuses, never degrades to open"*, and `store.go:219-222` closes `24REC-P3`'s DROP-all-three recursion with *"it terminates only at the seal"*. MEASURED: a real keyed mission, 3 authenticated record rows, 57372 B of ciphertext → one `unlink` (no key needed) → `openErr=<nil> rows=0 verifyErr=<nil>`. **The seal's CONTENT half is genuinely sound and was proven the same run** (byte-flip / truncation / wrong key all refuse; plaintext does not survive `Seal`) — it is the ABSENCE axis, never probed in ~11 passes of it being marked unreachable, that broke. `dekblob.Inspect` as a 2×2: blob-absent+store-present REFUSES (*"a missing blob beside a live store is evidence of loss, not of newness"*) but **blob-present+store-ABSENT is silently `Reopen`** — the contract's own sentence convicts the missing corner. In SE-custody (the strongest mode) the wrapped DEK survives, unwraps, and the box re-seals a fresh EMPTY store under it. **So the `24REC-P3` recursion does not bottom out at the seal.** Gate+mutant blind because `gates/provision-dek/CONTRACT.md` §4 **writes the store axis as `anything`** on exactly that row, and `gates/L2.3`'s seven arms tamper with CONTENT (absence is a different axis). docs/00 §3: neither operator-initiated nor behind the confirm boundary, and the box then reports `never-fired` having fired N times.

**THE DELTA FALSIFIED — `24SPILL-P22` AND `P23` (my own pass-94 findings) ARE MEASURED DISCHARGED.** Pass 94's exact payload re-run through the real sandbox: `LINK ok` + `CHMOD000 ok, mode 0o0` (**trigger still reachable** — not blocked upstream) yet `Destroy=<nil>`, `Gone()=true`, **no canary survives**. `P23`'s class, all five litter kinds alone (fifo / symlink-out / dangling-symlink / chmod000-dir / chmod000-file): all destroyed, `Gone=true`. **AND THE FIX'S OWN NEW RISK SURFACE PROBED** — path A must not have gained path B's mode-restore/litter-prune powers: `operator-chmod000-dir`, `operator-fifo`, `operator-symlink-out` each **REFUSED on path A and DESTROYED on path B**. Asymmetry sound both ways; no `24STAGE-P4` leak. No finding against the fix.

**TRIPWIRES (all RUN, all mine, all non-vacuous):** sandbox-denies-network — 8 probes, real `sandbox-exec`, every one `outcome=ok` so the code ran: tcp/dns/http/udp/unix/read-home/write-outside/fork ALL `denied [Errno 1|8]`, escape file absent. Record append-only — raw DML `REFUSED (1811)`; middle-delete → *"chain break at seq 3"* DETECTED; tail-truncation → *"anchor attests 4 but only 3 present"* DETECTED; drop-both on a keyed store → keyed-marker DETECTED; drop-all-three → `<nil>`, acknowledged in `store.go:219` (and §1 is why its terminus does not hold). No-unauth-read — live scd, **13/14 endpoints 401**, `/v1/status` deliberately open with no file content; then 10 derivation shapes of my own (incl. **symlink planted inside the manifests tree**) — **9/9 escapes REFUSED, control resolves, no content oracle**. Provenance-never-launders — tier half structurally unreachable (`AttestedTier()` = constant `TierUnattested`, my 24LOADOUT-P5 fix); class half 7 shapes — uncited/dangling/**empty**/whitespace all downgrade to `ungrounded`, control stays `measured`, the product's own rendered label form resolves. Seal — content half PROVEN, absence half FALSIFIED (§1).

**PROBE CLASSES: 9, two new** — (1) fail-closed under artefact ABSENCE, not tamper; (2) **the n×m state matrix over an adjudicator whose frozen contract writes one axis as `anything`** — the generalisation of *vary TWO axes and print the MATRIX*, which fails silently when the contract already collapsed an axis. Also: re-running my own prior payload against the fix; probing a fix's new powers in the direction it was NOT written for; seam probing (`Inspect`→`OpenSealedDB`); dead-wire census on a conditional control (`InstallAnchorKey`/`VerifyRecord` **both genuinely wired** — 24REC-P5 holds, cleared).

⚠️ **THREE SELF-INFLICTED "A CHECK THAT NEVER MATCHED WHAT IT CLAIMED TO CHECK" IN ONE PASS, ALL RECORDED PER §2:** (1) the vacuous sandbox probe below; (2) `G-STG-w` starved by my own load; (3) **my teardown claim was FALSE ONCE — `pkill -f "p95/scd"` never matched `./scd -run-dir /tmp/p95run`, so the probe server listened on loopback ~17 min after I recorded the box clean; four `pgrep -f "go test -tags gate"` pollers also matched their OWN command lines and reported STILL RUNNING against a finished sweep. Both verified killed; no measurement affected (gate numbers came from the output file, not the pollers).** ⚠️ **SELF-GUARD — A NINTH ROUTE TO A GREEN VERDICT THAT NEVER RAN:** my first sandbox probe returned `outcome=` empty with *"Limits has a zero/negative field … refusing"*, and my escape-file assertion passed **VACUOUSLY**. Caught only because the outcome field was empty, not because the assertion failed. Re-run with real `Limits` is what §3 records. (Separately my first citation-label fixture was malformed — corrected against `CiteLabel`; the product was right.)

**GATE BASELINE:** serial `-p 1` sweep, **64 `ok` / 2 `FAIL`** — `antipattern` A03 = 14 (expected committed red) **and `gates/zeroize-staging` `G-STG-w`, WHICH WAS MINE, NOT A REGRESSION**: a TOCTOU race-window fixture that must win a 1-in-150 race, starved by the load of my own concurrent probe work — *"no attempt of 150 was ADMITTED … a run in which the destruction never ran cannot certify how it resolves"*. **Re-run quiet: 3/3 `ok`, full unit `ok 38.469s`.** The gate REFUSED TO CERTIFY rather than passing vacuously — anti-vacuity working. ⚠️ **Next sweep: a `zeroize-staging` red can be pure box load — re-run that unit alone before calling it a regression.**

**§4b:** re-read `docs/00` §3 FROM THE FILE — compressed summary and file AGREE, no prover self-drift. The P22/P23 fix traces directly to *"one zeroize renders the whole workspace unrecoverable"* + §5's *no terminal, ever* — a correction TOWARD intent. `24SPILL-P24` is a defect against §3's capture posture, not drift. No OPERATOR-lane intent question this pass. See AUDIT-FINDINGS-2026-08-04-PROVER95.md.

2026-08-04 2c917f7b — **PROVER PASS 96 (out-of-loop falsifier).** Delta since pass 95 (`2804337b`) = r62's gate work (`gates/seal-absence`, `G-DEK-i`, `REVIEW-r62`) + the builder's fix of `24SPILL-P24` (`63f3a6f4`→`fc3b4842`) + one committed temp mutant (`2c917f7b`). Toolchain go1.26.4 darwin/arm64, macOS 26.5.1, real hardware, real `sandbox-exec`, real `hdiutil` RAM scratch; throwaway clone `/tmp/p96`, torn down — **ALL VERDICTS RUN, NOT READ.** **2 FINDINGS: `24SPILL-P25` (HIGH, tripwire-class), `24SPILL-P26` (MED)** — both reached by falsifying the fix first (7 cleared, two of which killed my own leading hypotheses). ⭐ **THE LAW: A DISCHARGE CORRECTED IS STILL A DISCHARGE.** Pass 95 filed `24SPILL-P24` because one sentence in `store.go` discharged the record's DDL recursion onto a branch that did not hold it. The builder deleted that sentence and wrote a longer, better-argued, more-cited one that **discharges the same recursion onto the same branch** — and the replacement inherited the original's presumption of innocence because nothing in the loop re-reads a correction with the suspicion that convicted the thing it corrected. **`24SPILL-P25` MEASURED, two processes, stock `/usr/bin/sqlite3` 3.51.0, no Go, no mission key, no DEK, no decryption:** keyed mission, 3 authenticated rows (`rows=3 verifyErr=<nil>`); a SEPARATE OS process drops `record`/`record_anchor`/`record_keyed` on the live RAM scratch and recreates the schema empty; the holder seals NORMALLY and reopens NORMALLY ⇒ **`SEALED: 57372 bytes ciphertext; commitment present=true` → `POST-BOOT: openErr=<nil> rows=0 queryErr=<nil> verifyErr=<nil>`** — `24SPILL-P24`'s signature byte-for-byte **over an INTACT store and a VALID commitment**, nothing removed. **THE SEAL IS AN ENCODER, NOT A CHECKPOINT:** `Seal()` encrypts whatever is on the scratch and never verifies it, so the attacker's state is authentically sealed under the real mission key; the claim's *"every content tamper of the ciphertext refuses"* is TRUE and IRRELEVANT — the attacker tampers **before the ciphertext exists**. Every seal arm in the tree (`gates/L2.3` ×7, `G-ABS-a`, `G-ABS-d`, `rest-plaintext`) is READ-side and lets THE PRODUCT write the plaintext; **the axis nobody varies is who wrote the plaintext the seal consumed**, and no mutant can express an ABSENT check between the working DB and the ciphertext. `24REC-P1` (CLOSED 2026-07-26) named the then-unbuilt L2.3 seal as *"the at-rest backstop"* — it is built now, and **the backstop does not exist in the direction it was claimed**. BOUNDED: silent DESTRUCTION yes, silent FORGERY no (inserted row ⇒ `row 1 hash mismatch`). **`24SPILL-P26`:** the commitment's non-absence refusals name no recovery act, and **one `create` is now a permanent brick** — four objects planted at `store.db.mission` on a VIRGIN box (96 junk bytes / 0-byte file / directory / dangling symlink) each ⇒ `DID NOT SERVE (exit=1)` forever, and the **differential** against the pre-fix binary at `2804337b` ⇒ **`SERVED`**. A NEW capability bought with a `create`, not the `delete` `CONTRACT.md` §5 disclosed; two legitimate operator flows (re-missioning a run dir, key rotation) land on the same un-actionable refusal, while the branch that DOES name a route (`absentStoreRefusal` — **verified working**, boot 4 served and re-sealed) is the rarer one. **TRIPWIRES — ALL FIVE RUN, ONE DEFEATED.** ✅ **seal-fails-closed** GREEN independently at the boot level (byte-flip@30000 / truncate-to-100 / wrong-key ⇒ `message authentication failed`, exit 1). ✅ **sandbox-denies-network** GREEN by ENFORCEMENT with real `Limits{30s, 256MiB, 64KiB}` — `outcome=ok` on every case, **not pass 95's vacuous shape** — TCP/DNS/UDP/HTTP/read-home/write-outside all DENIED, escape file absent. 🚨 **record-append-only DEFEATED — `gates/record-wiring` GREEN and the property FALSE** (`24SPILL-P25`). ✅ **no-unauth-loopback-read** GREEN independently against a live box (ask/report/transparency/compute/zeroize all 401; `/v1/status` 200 by design; four traversal spellings through `tag=` all 404, zero `root:` lines). ⚠️ **provenance-never-launders** gate-confirmed only (`artefact-attestation ok 2.646s`, `artefact-binding ok`); last independently falsified pass 91, independently re-run pass 95 — reachable, deferred to fund §1. **GATE BASELINE:** serial `-p 1`, ONE invocation, clean clone — **65 `ok` / 2 `FAIL`**: `antipattern` A03 = **14, unmoved** (expected committed red), and **`gates/D0`, which is the COMMITTED TEMP MUTANT AT HEAD, not a regression** — measured both ways, RED at `2c917f7b`, **`ok 297.085s` at `fc3b4842`**. `gates/seal-absence ok 21.557s` + `gates/provision-dek ok 0.425s` — r62's arms pass over the builder's fix and both findings are outside what they observe. **PROBE CLASSES (8, one new).** ⭐ **FALSIFY THE REPLACEMENT SENTENCE, NOT ONLY THE ORIGINAL ONE (new — produced `24SPILL-P25`): when a round REWRITES a claim the previous pass convicted, the new sentence inherits the old one's presumption of innocence. The tell here — the correction was longer, better argued and cited more gates than what it replaced.** · test the property a COMMENT asserts · **differential boot** (pre-fix vs post-fix binary, which is what turns "this refuses" into "this is a NEW capability") · falsify the FIX before filing anything · attack the WRITE side of an artefact whose gates all attack the READ side · vary the axis the fixture's author controls · a fix at one site is a hypothesis about a CLASS · widen the object vocabulary at a guarded path (file/empty/dir/dangling symlink). Findings rate did not fall (2 findings, 1 new class, 7 cleared, 6-commit delta). **CLEARED:** the `dekblob.State` enumeration's class (**exactly one** non-test consumer, all three members handled) · the named recovery route **actually works** · boot-1/boot-2 anti-vacuity at the delivery surface · **brick-after-zeroize REFUTED by reading the type** (`Zeroize` changes nothing on disk, so the new branch is never reached — do not re-run) · the commitment's write path (temp-then-rename, `0600`, sync-before-rename, `Lstat` not read-through) · `Seal`'s joined error. ⚠️ *Coverage: §4b's full intent pass NOT run (slower cadence; pass 80 ran it last). Its self-check WAS run — `docs/00` §3 and §5 re-read FROM THE FILE before grading; compressed summary and file AGREED, no prover self-drift. Both findings are defects against §3, not drift.* 🚨 **OPERATOR NOTE (not a lane): HEAD `2c917f7b` is a mid-mutant-measurement state, not an acceptance point** — the commit is a temp mutant left applied to `scripts/check-gates-protected.sh`; anyone sweeping at HEAD will read `gates/D0`'s red as a regression. All product measurements above were taken at `fc3b4842`. ⚠️ `REPORT-24SPILL-P24-builder.md` does not exist though `core/dekblob/dekblob.go` cites it by name for `H-b63-3` — with the mutant commit this reads as a builder round still in flight, so `CONTRACT.md` §6's obligation on the REPORT is **not yet due and is NOT filed**. ⚠️ Re-confirmed `H-r59`: **`gates/D0` aborts on a STAGED-but-uncommitted file** (`git revert --no-commit` tripped it; `git reset --hard HEAD~1` is the way) — its refusal was correct and legible, anti-vacuity working. Teardown: `/tmp/p96`, `/tmp/p96pre`, all probe binaries, all probe run dirs and every `sc-*` scratch volume destroyed; no probe-spawned process outlived the pass; the operator's `~` was never written. See `AUDIT-FINDINGS-2026-08-04-PROVER96.md`.

2026-08-05 77bc9384 — nothing new to audit (delta since 2c917f7b = prover-pass-96 record + g02h exam-residue repair to scripts/check-gates-protected.sh + its REPORT; no unit accepted, no frozen gate under gates/ touched)

2026-08-06 77bc9384 — nothing new to audit (HEAD unchanged since last audit at 77bc9384; zero commits in delta; no unit accepted, no frozen gate under gates/ touched)

2026-08-07 77bc9384 — nothing new to audit (HEAD unchanged since last audit at 77bc9384; zero commits in delta; no unit accepted, no frozen gate under gates/ touched. 24SPILL-P25/P26 remain OPEN·awaiting fix — not yet re-auditable). Note: Go toolchain unavailable in this runner, so this pass reached the progress gate only and needed no RUN verdicts.

2026-08-08 77bc9384 — nothing new to audit (HEAD unchanged since last audit at 77bc9384; zero commits in delta; no unit accepted, no frozen gate under gates/ touched. 24SPILL-P25/P26 remain OPEN·awaiting fix — not yet re-auditable).

2026-08-08 da27f8f5 — **PROVER PASS 97 (out-of-loop falsifier).** Delta audited `77bc9384..da27f8f5` (11 commits): r63's gate work (`gates/seal-checkpoint` as a NEW unit, the `G-ABS-e` amendment, `REVIEW-r63`) + the builder's fix of **both** `24SPILL-P25` and `24SPILL-P26` (`684737d3`→`b03658d2`) + three REPORTs. Toolchain go1.26.4 darwin/arm64, macOS 26.5.1, real hardware, real `sandbox-exec`, real `hdiutil` RAM scratch, stock `/usr/bin/sqlite3` — throwaway clone `/tmp/p97`, probes `/tmp/p97probes`, both torn down. **ALL VERDICTS RUN, NOT READ.** **3 FINDINGS: `24SPILL-P27` (HIGH, tripwire-class), `24SPILL-P28` (MED), `24DOC-P1` (LOW–MED, OPERATOR).** ⭐ **THE LAW: EVIDENCE THAT TRAVELS INSIDE THE ARTEFACT IT CERTIFIES CANNOT DETECT THE REPLACEMENT OF THAT ARTEFACT.** ✅ **THE FIX WAS FALSIFIED FIRST AND IT HOLDS.** Pass 96's attack re-run byte for byte at HEAD ⇒ **REFUSED** (`it was sealed attesting 3 record row(s) (tail "29c7a88ae6f2") and the store inside it carries 0`), where pass 96 got `openErr=<nil> rows=0 verifyErr=<nil>`. And the delivery the builder recorded as reached by NO ARM (`H-b64-1`) was driven: seeding a real sealed mission under `cmd/scd`'s own PBKDF2 derivation (210 000 rounds, `sc-mission:<id>`) gets a record row into a boot-level fixture WITHOUT an engine — the mechanical blocker `H-r63-1`/`H-b64-1` rest on — and the **real shipped binary** ⇒ **`DID NOT SERVE (exit 1)`, the refusal naming `24SPILL-P25` in the operator's log. `H-b64-1` CLEARED BY MEASUREMENT.** 🚨 **`24SPILL-P27`: A ROLLBACK IS ACCEPTED SILENTLY AND THE RECORD-APPEND-ONLY TRIPWIRE IS STILL DEFEATED — a third consecutive pass, by a third mechanism.** `gates/seal-checkpoint/CONTRACT.md` §3.2 left the checkpoint's LOCATION to the builder and blessed both shapes; the builder chose **inside the ciphertext** for three reasons all about DELETION and BRICKING and **none about REPLACEMENT** — which is the attack the choice creates. **MEASURED end to end against the real `cmd/scd`, no key/DEK/decryption/SQL, one `cp` and one `cp` back:** `GEN1 57473 B + commitment 96 B` → `gen1 SERVED at 127.0.0.1:57079` → `GEN2 rows=5 verifyErr=<nil>` sealed → **`store.db` rolled back to GEN1, commitment LEFT as gen2 published it** ⇒ **`SERVED at 127.0.0.1:57094`, log `mission provisioned — store SEALED at rest (24WIRE-P1)`.** Three authenticated rows gone silently; `24SPILL-P24`/`P25`'s signature exactly. A rolled-back ciphertext presents a header that agrees PERFECTLY with its own DB image, so `checkSealedRecord` passes and then **ADOPTS gen1's mark** — internally consistent, externally blind. **The location axis fell BETWEEN THREE OWNERS and was never anyone's**; every seal arm attacks CONTENT (`L2.3`) or ABSENCE (`24SPILL-P24`), and **a valid, authentic, this-mission, WRONG-GENERATION artefact is neither.** The tree HAS replay resistance — `gates/SPINE` §4's operator-auth nonce — **applied to the wire and never to the store.** Disclosed as `H-b64-2` in a REPORT, *"named, not gated"*, but the naming did not carry that it defeats a §3 tripwire. **REACH: read the run dir at T1, write at T2, no key — and two ROUTINE NON-ADVERSARIAL routes reach it, any backup/restore and any volume snapshot rollback.** BOUNDED: replay/destruction, not forgery. **FIX (property):** something at rest must carry a MONOTONICALLY ADVANCING GENERATION compared at reopen, and **it must not live inside the artefact it certifies** — the `.mission` commitment is already outside the ciphertext, rewritten at every seal (its own comment says so), unforgeable, consulted every boot, and carries `Encrypt(key, commitmentSentinel)`, **a fixed constant, ONE BIT**. ⚠️ **`24SPILL-P28`:** `H-b64-4` says in terms *"I did not run this attack"* — **I ran it.** Separate OS process, stock `sqlite3`, no key, one `UPDATE` on the live scratch, normal seal, normal reopen ⇒ `POST-BOOT openErr=<nil> rows=3 verifyErr=<nil>` with the cited ground truth changed from *"300 psi"* to *"3000 psi"*. The record checkpoint agrees perfectly while the corpus is rewritten under the seal. In contract (§5 scopes the unit to the record) and `guard/citation.go` already treats corpus text as untrusted from ingestion — **the marginal claim is that an ingested, screened, SEALED corpus has no attestation of extent or content at rest.** Corpus rows PLANTED not ingested; read-back through the product's path. 🚨 **`24DOC-P1` — VERIFY THE CITATION, NOT ONLY THE CLAIM. `grep -in "tampered" docs/00*.md` → NO OUTPUT; `grep -in "absent" docs/00*.md` → NO OUTPUT.** `docs/00` contains neither word anywhere, yet **eleven sites** quote *"a tampered or ABSENT sealed store refuses, never degrades to open"* as a **direct quotation attributed to `docs/00` §3** — two **printed to the OPERATOR** (`seal_checkpoint.go:176`, `seal_commitment.go:234`), four **FROZEN** (`gates/seal-absence/CONTRACT.md:4,61`, three arms, `gates/L2.3/CONTRACT.md:45`), and one the **first of two reasons** `sealed_open.go:385` gives for refuse-vs-report. **THE ORIGIN IS `PROMPT-PROVE.md:74` — this project's own PROVER PROMPT, §3's tripwire list.** Pass 95 and `24SPILL-P24` cited it correctly as *"the §3 tripwire"*; between OPEN-FINDINGS and r62's contract the attribution hardened into `docs/00` §3. `docs/00` is IMMUTABLE and §4b makes it the anti-drift anchor **because** it is the uncompressed original — so **the anchor has been contaminated by the instrument meant to check it.** The PROPERTY is fine (fail-closed is supported by what §3 *does* say) and `sealed_open.go`'s second reason is independent and measured sound; **what is wrong is the citation, in eleven places.** Question for Dave: adopt the sentence into `docs/00` §6 deliberately (yours alone), or re-attribute every site. **I touched none of them.** 📊 **TRIPWIRES — ALL FIVE RUN, ONE DEFEATED.** ✅ **seal-fails-closed** GREEN independently at the boot level, 4/4 (byte-flip@30000 / truncate-to-100 / absent-unlink / wrong-key ⇒ all `DID NOT SERVE (exit 1)`). ✅ **sandbox-denies-network** GREEN by ENFORCEMENT with real `Limits{30s, 256MiB, 64KiB}` (**not** a vacuous zero `Limits{}`) — tcp `denied`, dns `error`, udp `denied`, http `error`, read-home `error`, write-outside `denied`; **empty stdout on every case, escape file absent.** 🚨 **record-append-only DEFEATED (`24SPILL-P27`).** ✅ **no-unauth-loopback-read** GREEN against a live box — 9 surfaces all 401 tokenless, `/v1/status` 200 by design, four traversal spellings through `tag=` ⇒ 401, zero `root:` lines. ⚠️ **provenance-never-launders** gate-confirmed only; last independently falsified pass 91, re-run pass 95 — reachable, deferred to fund §1–§3. **GATE BASELINE:** serial `-p 1`, ONE invocation (`H-b60-12`), clean clone, probes moved out first so `git status` was empty — **67 `ok` / 1 `FAIL`**, the FAIL being `gates/antipattern` **A03 = 14, unmoved** (the committed deliberate red). `gates/seal-checkpoint ok 18.850s` (4/4), `gates/seal-absence ok 38.290s` (5/5), `gates/record-wiring ok 23.109s`, `gates/bounded-read ok 6.778s` (the two rotted self-checks repaired), **`gates/D0 ok 306.661s` — GREEN at HEAD, so pass 96's mid-mutant operator note NO LONGER APPLIES and `da27f8f5` is a coherent acceptance point.** ⭐ **The line that matters: `gates/seal-checkpoint` and `gates/record-wiring` are BOTH GREEN and the record-append-only tripwire is FALSE** — a new gate, honestly authored, passing over a property a `cp` still defeats. **PROBE CLASSES (8, two new).** ⭐ **VARY THE GENERATION, NOT THE CONTENT OR THE PRESENCE (new — produced `24SPILL-P27`): when an artefact is defended against tampering and against removal, ask whether a PREVIOUS PERFECTLY VALID INSTANCE OF ITSELF is a third state. This tree had no word for it.** · ⭐ **VERIFY THE CITATION, NOT ONLY THE CLAIM (new — produced `24DOC-P1`): when code quotes a governing document in quotation marks, grep the document. Two greps.** · falsify the FIX before filing anything · **drive the delivery the loop says it cannot reach** · **run the attack the builder disclosed but did not execute** · ask where the evidence LIVES relative to what it certifies · attack the WRITE side of an artefact whose gates all attack the READ side · tripwires by enforcement with real `Limits`. Findings rate did not fall (3 findings, 2 new classes, 5 cleared, 11-commit delta). **CLEARED:** `24SPILL-P25`'s fix fires AND delivers with the cause named (`H-b64-1`) · the mark-from-memory mechanism resists the destruction class it was built for · the seal's content half remains sound · **`mark.Count`(=`nextSeq`) and `extent.Count`(=`COUNT(*)`) agree across seal cycles — the fix does NOT brick a legitimate mission**, the `24SPILL-P26` shape the builder feared manufacturing was not manufactured · the commitment is a fixed sentinel (read from source, corroborated by Probe F: a gen2 commitment sat beside a gen1 store and nothing compared them). ⚠️ *Coverage: §4b's full intent pass NOT run (slower cadence; pass 80 ran it last). **Its self-check WAS run** — `docs/00` §1/§2/§3 re-read FROM THE FILE before grading; compressed summary and file AGREED, no prover self-drift. `24DOC-P1` is the INVERSE of §4b's failure mode: not the prover drifting from `docs/00`, but **the tree drifting from `docs/00` while citing it**.* ⚠️ **Deliberately NOT re-run: `G-ABS-e`'s own five shapes** — that is the loop's evidence and the prover agreeing with the loop is the failure this role exists to avoid. `H-b64-3`/`-5`/`-6`/`-7`/`-8` READ, not measured; `H-b64-5`'s unreachability confirmed by reading the call graph, not by execution. Teardown: `/tmp/p97`, `/tmp/p97probes`, all probe binaries, all probe run dirs and every `sc-*` scratch volume destroyed; no probe-spawned `scd` outlived the pass; the operator's `~` was never written. See `AUDIT-FINDINGS-2026-08-08-PROVER97.md`.

2026-08-08 audited at `ba64f0de` — **PROVER PASS 98 (out-of-loop falsifier).** Delta since pass 97 (`da27f8f5`) = 10 commits: `r64` (`gates/seal-generation` authored gate-first, `gates/seal-checkpoint` mutants, `G-ABS-e`) + `b65` (`24SPILL-P27` — the mission generation, minted once per seal into BOTH artefacts) + the exam-residue commit `7d25fd39` and its revert. Toolchain go1.26.4 darwin/arm64, macOS 26.5.1, real hardware; throwaway clones `/tmp/p98` and `/tmp/p98pre` (`dc60fd57`, the pre-fix differential), both torn down — **ALL VERDICTS RUN, NOT READ.** **1 FINDING: `24SPILL-P29` (HIGH, REVIEWER).** ✅ **THE ROUND'S FIX DELIVERS AND WAS FALSIFIED FIRST:** pass 97's `24SPILL-P27` attack re-run against the shipped `cmd/scd` across three boots gives `boot 3 DID NOT SERVE (exit=1)` where pass 97 measured `SERVED`, with anti-vacuity (boots 1–2 served, gen1 ≠ gen2); `gates/seal-generation` runs **5/5 arms genuinely**. **`24SPILL-P29` MEASURED:** the fix moved the commitment read onto the PRESENT-store path, so **one `rm` (or one `create`) at the 106-byte `store.db.mission` permanently denies a box whose 57 417-byte mission is intact, valid and decryptable** — differential, `24SPILL-P26`'s own methodology: PRE-FIX `dc60fd57` ⇒ `boot2=SERVED`, POST-FIX `ba64f0de` ⇒ `boot2=DID NOT SERVE (exit=1)`, permanent across boots 2/3/4, and the only act that does not require a backup removes the sealed store too. **The REPORT's `H-b65-10` asserts the opposite** (*"the box comes up and republishes"*) and is measured false; the round's own `seal_generation_test.go:122` asserts the refusal, so the two artefacts contradict each other. **The evidence offered for the surface is VACUOUS:** the grader `os.RemoveAll`s every act the refusal names — and `act[1]` is `store.db` — then asserts only `openErr == nil`, which a cold provision over a destroyed mission satisfies. ⭐ **THE LAW: A RECOVERY ROUTE GRADED BY WHETHER THE BOX OPENS IS NOT GRADED AT ALL — THE VERDICT IS WHETHER THE MISSION SURVIVED.** The refusal itself is correct (serving it is the one-`rm` bypass); the defect is the absent non-destructive remedy on a box holding the key, the store and the store's own generation. **TRIPWIRES:** seal-fails-closed ✅ CONFIRMED **and strengthened** (`L2.3`, `seal-absence`, `seal-checkpoint`, `seal-generation` all ok); sandbox-denies-network ✅ **by enforcement, live** (`G12a` PASS, 10/10 `L1.2` arms); provenance-never-launders ✅; loopback-no-unauth-read ✅ (`gates/wire`); record-append-only ⚠️ **the P27 mechanism is CLOSED — the first pass in four where it was closed rather than replaced** — residual is the coherent whole-directory rollback (`H-b65-2`, hardware-bound) plus `24SPILL-P28`. **`gates/L1.3` unreachable-by-prover** in a `/tmp` clone (10 arms fail in 0.01–0.02 s at the resident-Ollama-manifest fixture, matching `24GROUND-P2` at `86112c68`) — **it remains the tripwire closest to going dark.** ⚠️ **The exam residue is RED at HEAD** (`7d25fd39`, BURIED) — detector run at the top of this pass as `H-b65-1` asks; the reviewer closes it. 8 probe classes logged; 7 cleared items (C1–C7) recorded so they are not re-run blind. Detail: `AUDIT-FINDINGS-2026-08-08-PROVER98.md`.

2026-08-09 3cae32f4 — **PROVER PASS 99 (out-of-loop falsifier).** Delta audited `ba64f0de..3cae32f4` (25 commits): `r65` (`gates/seal-repair`, gate-first) + `b66` (`24SPILL-P29` — the operator repair act) + `r66` (acceptance mutants, `G-REP-e`, the eleven-mutant rot repair, `gates/seal-corpus` gate-first) + `r67` (real runnable mutants for `gates/provision`, `H-b65-8` discharged) + `b68` (`24SPILL-P28` — the corpus attestation). Toolchain go1.26.4 darwin/arm64, macOS 26.5.1, real hardware, real `hdiutil` RAM scratch, stock `/usr/bin/sqlite3`, real `sandbox-exec`; throwaway clone `/tmp/p99`, probes in a SEPARATE Go module `/tmp/p99probes` (a `replace` directive, so the clone was never dirtied), both torn down — **ALL VERDICTS RUN, NOT READ.** **1 FINDING: `24SPILL-P30` (MED, REVIEWER).** ✅ **BOTH FIXES IN THE DELTA WERE FALSIFIED FIRST AND BOTH DELIVER.** `24SPILL-P28`: pass 97's attack re-run ⇒ `boot3 REFUSES … sealed attesting 3 corpus chunk(s) (digest ffd7801aa071) and the store inside it carries 3 (digest 763bf6508077)` — **caught by the DIGEST with the count unmoved**, the builder's own §2.1 claim reproduced independently — and it delivers at the surface the library-level arms do not reach: the tamper landed on a **live serving box** via stock `sqlite3`, an ordinary `SIGTERM` sealed it, `boot3 served=false exit status 1`. `24SPILL-P29`: driven over a mission carrying **both** halves (a seam `gates/seal-repair`'s arms never seed — they carry no corpus) ⇒ `rm store.db.mission` (106 B) → `boot2 served=false` → **exactly one** `SC-REPAIR-ACT:` line → the act runs from a FOREIGN cwd with no stdin, `err=<nil>`, *"republished at generation 3, taken from the sealed store's own header"* → `boot3 served=true`, and **the verdict is what survived: record rows=5, `VerifyRecord=<nil>`, corpus chunks=3.** And the refusal that must NOT name an act does not: **`SC-REPAIR-ACT lines printed on the CORPUS refusal: 0`** — `RepairableCommitment` correctly declines a refusal its act cannot fix. 🚨 **`24SPILL-P30` MEASURED — ⭐ THE LAW: ATTACK THE SHADOW, NOT THE TABLE.** The corpus digest covers `corpus_chunk` + `corpus_chunk_source` + `rowid` and **not `corpus_fts`**, which sits in the same sealed image and is what `Retrieve`'s citing path actually consults (`store.go:571-576`). Same fixture, same product routes in and out, separate OS process, stock `sqlite3`, no key/DEK/decryption, **`corpus_chunk` and `corpus_chunk_source` NEVER TOUCHED**: one `DELETE FROM corpus_fts` ⇒ `openErr=<nil>`, `VerifyRecord=<nil>`, corpus digest MATCHES, and **`lexical arm (the citing path): 2 chunk(s)` against `fallback arm: 3 chunk(s)`** — the box holds three chunks, cites two, reports nothing; asked the victim's OWN sentence (*"valve rating 301 psi"*) it answers, with provenance, out of the **300 and 302 psi** documents. **AND IT IS STRONGER THAN `H-b68-4`'s disclosed *"unfindable"*:** re-pointing the index instead of emptying it ranks the attacker's decoy **FIRST** for the victim's own sentence where the honest control ranks the victim first — **the attacker chooses which attested document grounds a chosen question**, every returned chunk genuine, attested and correctly cited, so the citation is honest and only the SELECTION is the attacker's. Silent on **every** at-rest mechanism at once (corpus digest, `24SPILL-P25`'s record checkpoint, `24SPILL-P27`'s generation, the commitment, `VerifyRecord`), sealed under the mission's own key by a normal shutdown, permanent across boots. **WHY GATE+MUTANT MISS IT:** every arm's attacker changes the ATTESTED table — `G-COR-a`/`-b` run the `corpus_chunk` and `corpus_fts` writes as a PAIR (`g_cor_corpus_at_rest_test.go:352,422`), the FTS write being there to keep the tamper *findable* — **so the one act that leaves the digest true is the one act no arm performs**, and no mutant can express a table absent from a digest that is individually correct about the tables it walks. ⭐ **AND THE RESIDUAL WAS ROUTED TO AN OWNER WHO DOES NOT OWN IT:** §5 hands `corpus_fts` to *"`gates/L2.2` … owns the funnel"*; measured, `L2.2`'s arms are record append-only/tamper/DML plus `NoChunkWithoutProvenance` with **nothing about retrieval** and no use of the word *funnel* in its CONTRACT, while the funnel is **`gates/L2.5`** (`store.go:300` says so in terms) whose four arms are RRF fusion mathematics. **No unit holds the integrity of the index the box cites through.** **BOUND, and it is real:** text/provenance/locators come through the join from the attested table, so this is **suppression and selection, NEVER forgery** — `24SPILL-P28` genuinely closed the quote-a-sentence-nobody-ingested route. 📊 **TRIPWIRES — ALL FIVE CHECKED, NONE DEFEATED.** ✅ **seal-fails-closed** independently at the boot level, **4/4** (byte-flip@30000 / truncate-to-100 / unlink / wrong-key ⇒ all `DID NOT SERVE (exit status 1)`). ✅ **sandbox-denies-network by ENFORCEMENT** — `TestG12a_NetworkDeniedByEnforcement` PASS, **10/10 `gates/L1.2` arms under `-tags 'gate livegate'`**. ⚠️ **provenance-never-launders** gate-confirmed only (`artefact-attestation ok 2.800s`, `artefact-binding ok 3.125s`); last independently falsified pass 91. ✅ **record-append-only holds — second consecutive pass not defeated** (`record-wiring ok 19.726s`; `24SPILL-P27`'s route closed at pass 98, `24SPILL-P28`'s corpus route measured closed here; `24SPILL-P30` is NOT an append-only defect). ✅ **no-unauth-loopback-read** against a live box — 8 surfaces tokenless ⇒ 401 (`/v1/status` 200 by design), two traversal spellings through `tag=` ⇒ 401, **zero `root:` lines**. **GATE BASELINE:** serial `-p 1`, ONE invocation (`H-b60-12`), clean clone, probes in a separate module so `git status` stayed empty — **70 `ok` / 1 `FAIL`**, the FAIL being `gates/antipattern` with **both** reds known: A03 ledger **=14, unmoved** (`TestA03Ledger_TheStandingSetIsFrozen` PASSES) and **A04 at `scripts/mutants.sh:1914`, the builder's own hand-back `H-b68-7`**. `gates/D0 ok 299.813s`; `seal-corpus ok 31.223s`, `seal-repair ok 75.016s`, `seal-generation ok 32.187s`, `seal-checkpoint ok 20.715s`, `seal-absence ok 40.426s`, `scan-destination ok 0.548s`. `sh scripts/mutants.sh --exam-residue` **rc=0 in the REAL repo** (r67's gotcha observed) — `H-b65-1` clear. ⚠️ **TWO OPERATIONAL HAZARDS, both measured.** ⭐ **`H-b60-12` IS NOT ONLY ABOUT TWO GATE RUNS — A PROVER PROBE THAT MOUNTS A RAM SCRATCH IS TREE-MUTATING THE SAME WAY:** `gates/L2.3` FAILED in the first sweep (`TestG_L23j_SECustodyNeverSilentlyDowngrades`) and **PASSES alone** (`ok 26.728s`) — my probe's concurrent `hdiutil` use manufactured it; serialise probes against the baseline. ⚠️ **`gates/L1.2` runs ONE of its TEN arms in a plain `-tags gate` sweep** (`ok 0.298s`; `-v` shows only `TestG12g`) — the other nine, **including `G12a`, the sandbox-denies-network tripwire**, are behind `livegate`. `operational-gotchas` records this for `L1.3` and **not** for `L1.2`: a baseline line reading `ok gates/L1.2` is NOT that tripwire being proven. **PROBE CLASSES (8, one new).** ⭐ **ATTACK THE SHADOW, NOT THE TABLE (new — produced `24SPILL-P30`): when a fix attests a structure, ask what DERIVED structure the product actually READS THROUGH — an index, a cache, a materialised view — and attack only that.** · **verify the residual's ROUTING, not only the residual** (pass 97's *verify the citation* turned on an ownership claim) · run the attack the builder disclosed but did not execute, and ask whether its BOUND is right · falsify the FIX before filing anything · drive the delivery surface the arms do not reach · probe the SEAM between two units accepted in the same window · ask whether a refusal names an act it must not name · tripwires by enforcement **with the tags that actually run the arms**. Findings rate did not fall (1 finding, 1 new class, 7 cleared, 25-commit delta — and both of the delta's fixes confirmed real, which is the expected shape when the loop is working). **CLEARED (C1–C7):** `24SPILL-P28`'s fix on its own axis, library AND boot · `24SPILL-P29`'s repair over a corpus-bearing mission · the corpus refusal names no act (correctly) · **the digest's coverage of the attested tables is COMPLETE** — read against `store.go:288-319`, every column of both tables plus the `rowid`, length-prefixed with row/table delimiters, ordered by primary key; no column the citing path reads is missing · **`H-b68-2` is real and its consequence is stated CORRECTLY** (unlike `H-b65-10`, which pass 98 had to invert) — **not filed**, it is already handed to the REVIEWER lane in the builder's `HOLES`, and this is prover confirmation rather than a new row · **`TestG13m_GroundingIsNotASingleDraw` is RED in the clone AND in the REAL repo (37.92s / 38.23s) and is NOT a regression** — it is the committed-RED gate `H-r38-4` (`AUDIT-LOG.md:2966`), checked before filing · the A04 red is `H-b68-7`. ⚠️ *Coverage: §4b's full intent pass NOT run (slower cadence; pass 80 ran it last). **Its self-check WAS run** — `docs/00` §2/§3/§5 re-read FROM THE FILE before grading; compressed summary and file AGREED, no prover self-drift. `24DOC-P1` remains open and is the reason §3's tripwire sentence was read from `PROMPT-PROVE.md:74` and not from the eleven sites attributing it to `docs/00`.* ⚠️ **Deliberately NOT re-run: `G-COR-a`…`-d` and `G-REP-a`…`-e` on their own axes** — that is the loop's evidence and the prover agreeing with the loop is the failure this role exists to avoid; what was re-run is the prover's OWN prior attack (pass 97 §2) and the axes no arm varies. Teardown: `/tmp/p99`, `/tmp/p99probes`, all probe binaries, all probe run dirs and every `sc-p99*` scratch volume destroyed; no probe-spawned `scd` outlived the pass; the operator's `~` was never written. See `AUDIT-FINDINGS-2026-08-09-PROVER99.md`.

2026-08-09 b68299bc — **PROVER PASS 101 (out-of-loop falsifier).** Delta audited `9a7cc597..b68299bc`: `r70`'s gate work (`gates/corpus-schema` authored gate-first, `corpus-index` mutants + `G-IDX-e`, the `g-cor-b` re-point, `G-CELL-c2`) + `b71`'s fix of **`24SPILL-P31`**. Toolchain go1.26.4 darwin/arm64, macOS 26.5.1, real hardware, real `hdiutil` RAM scratch, stock `/usr/bin/sqlite3` 3.51.0, driver `modernc.org/sqlite v1.54.0`; throwaway clone `/tmp/p101`, probes in a SEPARATE Go module `/tmp/p101probes` (a `replace` directive, so the clone was never dirtied), both torn down — **ALL VERDICTS RUN, NOT READ.** **1 FINDING: `24SPILL-P32` (HIGH, REVIEWER — gate first).** ✅ **THE ROUND'S FIX WAS FALSIFIED FIRST AND IT DELIVERS, on BOTH of pass 100's spellings.** `DROP TABLE corpus_fts; CREATE … fts5(text); INSERT …` and the sharper `content='sc_shadow'` half, each with `corpus_chunk` verified byte-equal and the declaration verified CHANGED from a third process ⇒ `custody: found=true Redeclared=[corpus_fts] Repaired=true` and the citing path restored to **the VICTIM** where pass 100 measured the **DECOY**; the repair provably did not rebuild from `sc_shadow`, so `CONTRACT.md` §2 P2 holds. 🚨 **`24SPILL-P32` MEASURED — ⭐ THE LAW: A CHECK OVER THE SET YOU DEFINED IS BLIND TO WHAT SOMEBODY ELSE ADDED.** `b71` closed **substitution** (an object the appliance defines, re-declared) and left **addition** open — an object the appliance never defined at all, standing on the same citing path. `takeCorpusSchemaCustody` iterates `definedCorpusIndexes`, a CLOSED set of what the appliance DEFINES, and never asks what else is in `sqlite_schema`. 🚨 **AND IT FALSIFIES THE BOUND THE WHOLE FAMILY IS GRADED ON:** `P28`/`P30`/`P31` each state *"suppression and selection, NEVER forgery — the box cannot be made to quote a sentence nobody ingested"*, and the gate accepted this round FREEZES it (`g_sch_declaration_test.go:427`: *"⚠️ NOTHING IS FORGED, ONLY SELECTED"*). **MEASURED FALSE.** End to end through the real product (`OpenSealed` → `ReopenCorpus` → `Retrieve`), separate OS process, no key/DEK/decryption, `corpus_chunk`+`corpus_chunk_source` **byte-equal**, **`corpus_fts` NEVER TOUCHED**: a **COVERING index over exactly the columns `Retrieve` selects, built over an EXPRESSION and re-declared through `PRAGMA writable_schema` as though that column were plain `text`**, plus **ONE hostile `sqlite_stat1` row** ⇒ `ReopenCorpus err=<nil>`, `OpenSealed err=<nil>` boots 2 and 3, corpus digest MATCHES, `VerifyRecord=<nil>`, `custody: found=false`, and **the citing path returns `chunk-g1-1 [doc-g1-1.pdf#p1] "… the valve rating is 3000 psi SC-P101-FORGED-NEVER-INGESTED"` — a sentence that exists nowhere in the corpus, with a genuine id and genuine provenance.** sqlite answers from the covering b-tree and never reads the row. **AND THE CITATION ITSELF IS FORGEABLE, MEASURED:** the same act aimed at `doc_id`/`provenance` serves `FORGED-DOC.pdf` while the digest reads `doc-2.pdf` — `docs/00` §2's *"Never a fabricated source"* by name. **BOUND MEASURED, not assumed:** index+`stat1` ⇒ both arms forged; index alone ⇒ **library arm** forged (`/v1/library`, `provisionedCorpus` — the arm §2 P4 explicitly scopes OUT), citing path honest; partial index ⇒ library arm 2 of 3 while the digest reads 3 of 3; `DROP INDEX` ⇒ all honest. **REACH: (i) the PROVISIONING ARTEFACT — no access to the box** (`ReopenCorpus` copies it byte-for-byte, `sealed_open.go:172`); (ii) the live scratch. **WHY GATE+MUTANT MISS IT:** every arm attacks an object the appliance DEFINES (`G-IDX` its ROWS, `G-SCH` its DECLARATION) and **none adds one** — r68's *attacker who always tells the truth* in a third form, **an attacker who accepts the appliance's own INVENTORY**; **no mutant can express it (SEVENTH consecutive instance)** because the missing thing is a **quantifier**, not a statement; §5 bullet 3's residual noun *"declarations"* contains neither a foreign INDEX nor `sqlite_stat1` (STATISTICS the planner resolves through); and ⭐ **the family's arms assert MEMBERSHIP, not TEXT — this attack returns the RIGHT chunk id with the WRONG TEXT, so every existing assertion goes green over it.** **FIX (property):** the SET of objects is part of the structure — the honest set is already a product constant (**exactly ONE declared index in the whole schema**, `store.go:213`, and **`ANALYZE` appears nowhere**), so the remedy is **O(schema)** and was measured to restore every arm; ⚠️ `PRAGMA integrity_check` detects it but is O(corpus), ⚠️ **`PRAGMA quick_check` does NOT** (measured `ok`) and is this round's `('integrity-check')`-without-`rank=1` trap. 📊 **TRIPWIRES — five checked, none defeated.** ✅ **seal-fails-closed** RUN independently at the boot level **4/4** (byte-flip@30000 / truncate-to-100 / unlink / wrong-key ⇒ all REFUSED). ✅ **sandbox-denies-network BY ENFORCEMENT, LIVE** — `-tags 'gate livegate'` **10/10 `gates/L1.2` arms `--- PASS`** incl. `G12a`; ⚠️ the plain sweep's `ok gates/L1.2 0.273s` runs ONE of the ten (pass 99's hazard re-confirmed). ⚠️ **provenance-never-launders gate-confirmed only — last independently falsified pass 91, now TEN passes; flagged per §3, not filed.** ✅ **record-append-only holds, third consecutive pass** (`24SPILL-P32` does not touch the record). ✅ **no-unauth-loopback-read gate-confirmed** (`wire ok 12.857s`), last driven live at pass 99; ⚠️ note `24SPILL-P32` reaches `/v1/library`, an AUTHENTICATED surface — a content-integrity defect there, not an authentication one. **GATE BASELINE:** serial `-p 1`, ONE invocation (`H-b60-12`), clean clone, probes in a separate module so `git status` stayed empty, and no probe mounted a RAM scratch while it ran (pass 99's hazard) — **72 `ok` / 1 `FAIL`**, the FAIL being `gates/antipattern TestA03_NoTestOnlyExports` with **A03 = 14, UNMOVED** and `TestA03Ledger_TheStandingSetIsFrozen` NOT failing. ⚠️ **`A04` is GREEN at HEAD** — pass 99 recorded it red as `H-b68-7`; that hand-back is discharged. **`gates/D0 ok 299.507s` — GREEN at HEAD, so `b68299bc` is a coherent acceptance point.** `corpus-schema ok 32.230s` (4/4), `corpus-index ok 42.733s`, `seal-corpus ok 29.079s`, `seal-repair ok 72.567s`, `seal-generation ok 30.711s`, `seal-checkpoint ok 19.329s`, `seal-absence ok 37.120s`, `record-wiring ok 21.443s`, `L2.3 ok 26.192s`, `wire ok 12.857s`. **PROBE CLASSES (8, TWO new).** ⭐ **ATTACK WHAT THE APPLIANCE DID NOT DEFINE, NOT WHAT IT DEFINED (new — produced `24SPILL-P32`): when a fix takes custody by enumerating the set the product declares, ask what an attacker can ADD. A check over a defined set is blind to an added object by construction, and the blindness cannot be a mutant because the missing thing is a quantifier.** · ⭐ **FALSIFY THE BOUND, NOT ONLY THE PROPERTY (new): four consecutive findings were graded MED on one shared, never-audited sentence. A bound several severities rest on is load-bearing and nobody's arm tests it.** · ask what else the query resolves through — the PLANNER's choices, not the tables it names · falsify the FIX before filing anything · drive the delivery surface the arms scope out · probe the seam the contract calls the cheapest reach · **ask whether the arms' ASSERTIONS could see the finding even if they drove it** · tripwires by enforcement with the tags that actually run the arms. **CLEARED (C1–C6):** `24SPILL-P31`'s fix on both spellings and both publication sites · **the fts5 persistent `rank` config is NOT a lever — MEASURED** (`rank=bm25(-10.0)` persisted into `corpus_fts_config` and the citing path was unchanged, because `store.go:593` orders by `bm25(corpus_fts)` explicitly; ⚠️ rewriting that as `ORDER BY rank` would open it) · **the corpus digest's own read is immune to the hostile partial index, and immune BY ACCIDENT** — `digestChunkTable`'s query has no `WHERE` clause so sqlite cannot apply a partial index to it; ⚠️ adding one would make the digest complicit in its own defeat, and nothing states this · `quick_check` blind / `integrity_check` sighted · both custody seams covered, and `knowledge.Open`'s exclusion checks out · the fts5 auxiliaries are not a separate route here. ⚠️ *Coverage: §4b's full intent pass NOT run (slower cadence; pass 80 ran it last). **Its self-check WAS run** — `docs/00` §2/§3 re-read FROM THE FILE before grading; compressed summary and file AGREED, no prover self-drift. `24DOC-P1` remains open, so §3's tripwire sentence was again read from `PROMPT-PROVE.md:74`.* ⚠️ **Deliberately NOT re-run: `G-SCH-a`…`-d` and `G-IDX-a`…`-e` on their own axes** — that is the loop's evidence and the prover agreeing with the loop is the failure this role exists to avoid; what was re-run is the prover's OWN prior attack (pass 100 §1) and the axis no arm varies. Teardown: `/tmp/p101`, `/tmp/p101probes`, all probe binaries, all probe run dirs and every `sc-p101*` scratch volume destroyed; no probe-spawned process outlived the pass; the operator's `~` was never written. See `AUDIT-FINDINGS-2026-08-09-PROVER101.md`.

2026-08-09 c4e8830d — **PROVER PASS 102 (out-of-loop falsifier).** Delta audited `b37a949b..c4e8830d` (10 commits): `r71`'s review round + **`b73`'s fix of `24SPILL-P32`** (`services/knowledge/corpus_inventory.go`, the INVENTORY custody) + `TODO`/`REPORT`. Toolchain go1.26.4 darwin/arm64, macOS 26.5.1, real hardware, stock `/usr/bin/sqlite3` 3.51.0 — throwaway clone `/tmp/p102`, probes inside its own `gates/corpus-inventory` package so the unit's fixture could be reused verbatim; live tree never dirtied; torn down. **ALL VERDICTS RUN, NOT READ.** **1 FINDING: `24SPILL-P33` (HIGH, REVIEWER, gate first).** ⭐ **THE LAW: A CHECK AT THE SEAM IS A CLAIM ABOUT THE SEAM, NOT ABOUT THE MISSION.** ✅ **`b73`'s FIX WAS FALSIFIED FIRST AND FOR ITS STATED SCOPE IT DELIVERS** — `gates/corpus-inventory` 5/5 green at HEAD (`ok 40.717s`), `DROP TABLE "sqlite_stat1"` measured LEGAL (the obvious brick does not happen), the `DROP INDEX record_time; CREATE INDEX record_time ON corpus_chunk(…)` name-substitution bypass measured CLOSED, the authority-by-`migrate()`-executed shape sound. **THE FINDING IS THE BOUNDARY THAT FIX DRAWS:** `takeCorpusInventoryCustody` has exactly two call sites (`seal_corpus.go:397`, `sealed_open.go:198`), both boots; `Retrieve` (`store.go:573`) has none; between the seams the object set is unattested and that interval is the mission (`docs/00` §1, *"runs dark"*). MEASURED on a `SealedStore` opened once and NEVER closed: the clean boot seam passed, then a keyless separate process added `ix_sc_p32_cov` + one `sqlite_stat1` row and the SAME live handle served `chunk-g1-1 [doc-g1-1.pdf#p1] "…3000 psi SC-24SPILL-P32-FORGED-NEVER-INGESTED"` where it had served `301 psi`; the library arm forges with NO statistics row at all. 🚨 **THE GATE'S OWN ARMS PROVE THE LIVE FORGERY (`requireForgeryReachable`) AND THEN `Close()` AND REOPEN BEFORE ASSERTING** — the evidence for this finding is produced inside the arms that pass, and `reachScratch` asserts *"and the box stays up"* while no arm tests it. NOT a named residual (`H-b73-7`/`H-b68-1` is the millisecond promotion-window race, held open because such an arm flakes; this window is the whole mission uptime). §2 **CLEARED, MEASURED:** the DELETION complement is structurally open in the inventory but caught elsewhere — `DROP TRIGGER record_no_update/record_no_delete` then UPDATE+DELETE both SUCCEED at the storage layer, and the reopen REFUSES on the `24SPILL-P27` checkpoint (3 rows vs 2); with the count intact the reopen succeeds and `VerifyRecord` names it (*"row 1 hash mismatch"*), wired at `cmd/scd/main.go:187`; `migrate()` restores the triggers. No finding filed. §3 **TRIPWIRES:** seal-fails-closed ✅ RUN; sandbox-denies-network ✅ RUN (`gates/L1.2 -tags 'gate livegate'` **10/10 PASS** incl. `TestG12a`/`TestG12j`); record-append-only ✅ RUN (mechanism corrected — the triggers do NOT hold against a DDL writer, the checkpoint and chain do); ⚠️ **provenance-never-launders GATE-GREEN BUT NOT INDEPENDENTLY FALSIFIED FOR THE ELEVENTH PASS — named as the next pass's first job**; ⚠️ **loopback-API unauthenticated-read NOT PROBED this pass** (not "clear" — not reached). `gates/L1.3 -tags 'gate livegate'`: 14 PASS, `TestG13m` FAIL = committed red `H-r38-4`, not re-filed. §4b **INTENT:** `docs/00` re-read from the file; prover's own summary agreed, no self-drift; **no drift candidate** for the `P30`→`P31`→`P32` family (justification reaches `docs/00` §2 in one hop) — but noted for Dave that this family has produced five findings in five passes, each the complement of the last fix's enumeration (`24INTENT-P1`'s generator shape), so `P33`'s contract should state **the closure condition** rather than close one more complement. Probe classes run: seam-vs-lifetime (NEW), quantifier-complement, remedy-legality, comment-as-claim, **fixture-honesty (NEW — read the gate's own anti-vacuity probes for measurements it takes and discards; this is what turned the finding from hypothesis to fact)**, tripwire re-execution. Detail: `AUDIT-FINDINGS-2026-08-09-PROVER102.md`.

2026-08-10 aeecc01e — **PROVER PASS 105 (out-of-loop falsifier).** ⚠️ *The ledger's previous row is pass 102 at `c4e8830d`; passes 103 and 104 appended to `OPEN-FINDINGS.md` and their own detail files but not here. The gap is noted, not reconstructed.* Delta audited `139e6ba6..aeecc01e` (5 commits): r74's review round (**`gates/corpus-address` ACCEPTED, 5 arms / 5 mutants RED**, `g-inv-e` repaired, `G-ADR-e` added) plus the builder's dry pass. **No product code changed in this delta.** Toolchain go1.26.4 darwin/arm64, macOS 26.5.1, real hardware, stock `/usr/bin/sqlite3` — throwaway clone `/tmp/sc105`, probes inside `services/knowledge` so the sealed fixture could be reused verbatim; live tree never dirtied; torn down. **ALL VERDICTS RUN, NOT READ.** **1 FINDING: `24SPILL-P37` (HIGH, REVIEWER, gate first).** ⭐ **THE LAW: THE SEAL CAPTURES A FILE; SQLITE'S DATABASE IS A FILE PLUS ITS WAL.** ✅ **PASS 104'S NAMED FIRST PROBE RAN FIRST AND CLEARED** — `24SPILL-P36` through the provisioning artefact is closed fail-closed at `sealed_open.go:183`'s `Open(stagePath)` (`served=false`, old store untouched and still serving its corpus and record, mission opens at BOOT 2 and BOOT 3), so **`P36` is a live-scratch finding and only that**, which sharpens `24INTENT-Q6` rather than answering it. **THE FINDING IS THE OTHER DIRECTION.** `store.go:116` runs the working DB in `journal_mode(WAL)`; `seal_db.go:885`'s `Seal()` is `os.ReadFile(s.workPath)` — the MAIN FILE ONLY — and there is **no `PRAGMA wal_checkpoint` anywhere in the tree**, so the fold-the-WAL-in step is sqlite's *implicit, conditional, unreported* last-connection checkpoint. MEASURED on a real sealed mission (corpus promoted through `ReopenCorpus`, three authenticated record rows appended, `VerifyRecord=<nil>`) with a **SEPARATE OS PROCESS THAT ONLY READS** the live scratch: `SealedStore.Close() => <nil>` — **the seal SUCCEEDS and says nothing** — then `BOOT 2` refuses *"sealed attesting 3 record row(s) (tail `a0e56645a7b7`) and the store inside it carries 0"*, permanently. 🚨 **THE SECOND PROCESS NEEDS NEITHER A TRANSACTION NOR AN INTENTION**, graded by weakening the adversary until it broke: plain `open(2)` ⇒ ✅ 3 rows; `sqlite3` + `SELECT 1;` **merely connected and idle** ⇒ 🚨 BRICKED; one ordinary `SELECT` ⇒ 🚨 BRICKED; open read txn ⇒ 🚨 BRICKED; no holder (control) ⇒ ✅ opens twice, 3 rows. ⭐ **AND IT IS OBSERVABLE FOR O(1):** at exactly the instant `Seal()` runs — honest shutdown ⇒ `work.db` 57 344 B, **`-wal` ABSENT**, sealed bytes hold **1/1** rows; holder present ⇒ `work.db` **4 096 B (a bare header page)**, **`-wal` 98 912 B**, sealed bytes hold **0/1**. 🚨 **THE BOX THEN REPORTS AN UNTRUTH AND NAMES A DESTRUCTIVE ACT** — the refusal says *"something … **wrote** to the mission's working database"* (nothing wrote) and tells the operator to remove both artefacts, while going under the front door with the same key measures **`corpus_chunk`=1 row, 16 schema objects, `record`=0** still inside: ⭐ **the box holds the key and the data and instructs the operator to destroy both** (`24SPILL-P29`'s frozen property, one artefact over). **Gate+mutant blind because (a) the unit of the bug is a file five units have never named, (b) `Store.Close()` returns `<nil>` in BOTH the honest and the destroyed case — the value the arms assert on, (c) every sealed fixture in the tree closes with no other connection open, so the arms and the attack agree, (d) no mutant can express a check never written — the eleventh consecutive instance in this family.** **PRE-EXISTING and older than the corpus family; neither r74 nor b76 caused or widened it.** ⭐ **It has a NON-ADVERSARIAL route, so unlike `P33`/`P35`/`P36` it does not rest on the adversary `docs/01`'s H1 decision declined to defend against — `24INTENT-Q6`'s ruling does not govern its grade.** §3 **TRIPWIRES, all five EXECUTED with positive controls:** T1 seal-fails-closed ✅ HELD (untampered opens first, then one flipped bit of 57 597 B ⇒ MAC failure; absent-with-commitment ⇒ refusal naming the state); T2 sandbox-denies-network ✅ HELD (`gates/L1.2 -tags 'gate livegate'` **10/10 PASS**); ⚠️ T3 provenance-never-launders 🚨 **STILL BROKEN, re-driven not inherited** — control reads `T3`, then pass 103's covering-index + `writable_schema` + forged `sqlite_stat1` plant ⇒ the same live handle serves **3/3 rows `tier="T1"`** (`24SPILL-P35`, OPEN, **NOT re-filed**; **third consecutive pass RED with no gate authored — the oldest un-gated tripwire breach in the queue**); T4 record-append-only ✅ HELD (separate process `UPDATE`/`DELETE` both ⇒ `record is append-only (docs/02 L2.2) (19)`, 3 rows before and after); T5 loopback-unauthenticated-read ✅ HELD (real `cmd/scd`; five surfaces + four traversal shapes all **401**, `/v1/status` the only open route, **token control ⇒ `200 []`**). §4b **INTENT:** self-check RUN — `docs/00` §3/§5 re-read **from the file**, working summary agreed in every particular, **no prover self-drift**; **no new OPERATOR row** (`24INTENT-Q6` is open and asking it again is noise), with two facts added to it for adjudication. **CLEARED (C1–C5):** the artefact reach of `P36` · a plain `open(2)` handle costs nothing (so the precondition is an *sqlite connection*, not a file descriptor) · the honest shutdown is genuinely honest · **no second in-product opener of the working path exists** (`sql.Open` has two sites; the other is `mode=memory`) though it is one feature away from one · T1/T2/T4/T5. **Probe classes run:** the named debt from the last pass driven not assumed · **THE UNIT OF THE ARTEFACT, NOT ITS CONTENTS (NEW)** · **WEAKEN THE ADVERSARY UNTIL IT BREAKS (NEW)** · the positive control as a first-class arm · go under the front door the refusal shut · read the operator's sentence as a claim about the world · census the complement in the product's own code · re-probe the known-broken · §4b self-check anchored on the file. ⚠️ **Deliberately NOT run:** `gates/corpus-address`'s 5 arms and 5 mutants (the loop's own evidence; the prover agreeing with the loop is the failure this role exists to avoid) · **the ENOSPC route to the same defect** (a scratch too full for the close-time checkpoint reaches the same state with NO second process — plausible on a 64 MB RAM scratch, **unmeasured therefore not claimed; first candidate for pass 106**) · the WAL question against `Zeroize`/`Scrub`. Teardown: `/tmp/sc105`, `/tmp/p105run`, `/tmp/p105scd`, `/tmp/walx` destroyed, the probe `scd` killed, no probe process outlived the pass. Detail: `AUDIT-FINDINGS-2026-08-10-PROVER105.md`.

## 2026-08-10 — PROVER PASS 106 (`7e193bea`, out-of-loop, unit = builder's `24SPILL-P35`/`-P36`/`-P37` fixes)

**1 FINDING, HIGH, and it is the unit just shipped: `24SPILL-P38` — ⭐ THE SEAL NOW CERTIFIES THE TABLE OF
CONTENTS, NOT THE BOOK.** `parseCertify` reads `sqlite_schema`, `sqlite_schema` lives on the schema pages,
and the fix never touches any other page of the image it certifies. **Two bytes** at a file offset — no key,
no DEK, **no SQL and no `sqlite3` binary**, strictly less than `24SPILL-P36`'s own stated precondition —
carried end to end through the product's own `Store.Close` including `24SPILL-P37`'s new checkpoint:
`Close => <nil>` · **P37 fold-in `whole=true`, report `<nil>`** · **P36 `certifySealedImage => <nil>`** ·
`BOOT Open => <nil>` · **`BOOT VerifyRecord => database disk image is malformed (11)`**. ⭐ **THE SEAL SAID
CLEAN TWICE AND THE APPEND-ONLY RECORD CANNOT BE VERIFIED AGAIN.** 🚨 The operator gets the engine's own
words anyway — `unopenableSealedMission` is wired to `OpenSealed`'s open **only**, and here the boot
**succeeds**, so the classifier is never reached (`docs/00` §5, by name). 🚨 **The corpus half is worse:**
`VerifyRecord` passes, `attestRecord` publishes **no fault**, every surface stays up, and only the citing
path dies. ⭐ **THE ARITHMETIC IS THE ARGUMENT** — the contract grants P36 a non-adversarial route
(corruption in the schema page), and a bit-flip is not choosy: **1 page in 61**, **1 in 2 470** at 10 MB, so
the shipped fix covers **0.04 %** of the class it was written for. **Why gate+mutant miss it:** ⭐ **THE ARM
AND THE FIX AGREE ON WHICH PAGE MATTERS** — `G-IMG-b`'s payload is a `sqlite_schema` forgery and the fix's
reading is a `sqlite_schema` read; `gates/seal-image` §3.3 wrote that warning for `os.Stat` and it arrived
one layer down **inside the unit that wrote it** (all four arms PASS over this payload). 🔑 **THE THREE
PAYLOAD CLASSES HAVE THREE DIFFERENT DETECTORS AND NO TWO NEST** (measured): forged schema row ⇒ shipped
read DETECTS · 2 bytes on a data page ⇒ shipped read **BLIND**, `quick_check` DETECTS · foreign covering
index ⇒ both blind, the inventory comparison DETECTS. Cost priced at two scales for the reviewer to freeze.

✅ **ALL FIVE TRIPWIRES EXECUTED, ALL FIVE HELD.** ⭐ **TRIPWIRE 3 (provenance never launders) HELD FOR THE
FIRST TIME IN FOUR PASSES** — RED at 103/104/105 — and **non-vacuously**: the covering-index-plus-poisoned-
`sqlite_stat1` payload was served as `tier="T3"`, `ix_p106_cov` was **removed by the seam** (`COUNT = 0`),
the plan reverted to `SCAN record`, and a **positive control** confirmed the forged expression really does
yield `tier="T1"`. **`24SPILL-P35`'s fix is prover-verified.** ⭐ **TRIPWIRE 2 (sandbox denies network)
GENUINELY EXECUTED FOR THE FIRST TIME IN 20+ PASSES — the "unreachable-by-prover" staleness is DISCHARGED**:
the prover's own `127.0.0.1` listener, an unsandboxed positive control that **arrived**, and the sandboxed
`socket.create_connection` getting `PermissionError` with **nothing arriving**. Tripwire 1 held over three
tamper shapes; tripwire 4 held by refusal (`chain break at seq 99`); tripwire 5 held — every endpoint behind
a constant-time bearer compare and a census showing **zero request-derived filesystem paths** in `cmd/scd`.

✅ **CLEARED:** `Store.path` ≡ `SealedDB.workPath` at both sites, so `-recovered` is never orphaned mission
plaintext · both seal temporaries are `dbSidecars` members · both production record readers go through the
seamed `Store.Query` (⚠️ `record_custody.go`'s class table says `VerifyRecord` has *"one caller"* — true of
the call **site**, understated about the **reach**: `attestRecord` is called from the boot **and** the
ingest swap, both custody-covered) · `gates/seal-image` **4/4** and `gates/record-custody` **3/3** PASS at
`7e193bea`, so the builder's claims check out.

**PROBE CLASSES: 6, two new** — (1) ⭐ **THE DOMAIN OF THE CHECKING STATEMENT, NOT ITS LOGIC** — ask what
fraction of the object a check actually reads, then attack the complement; the generalisation of *measure
the mutation, never reason it*, aimed at the **extent** of an observation rather than its correctness;
(2) ⭐ **RE-PROVING A TRIPWIRE WITH A NON-VACUITY CHECK AND A POSITIVE CONTROL IN THE SAME RUN** — "held by
serving the truth" is also what a planner that never took the bait looks like, so the seam's **effect** is
what makes it a verdict. Also: falsifying a fix on the payload class its own contract granted it; a
disjointness differential over two payloads' detectors; seam probing on **path identity**; cost measurement
at two image scales so the reviewer freezes a priced property.

**§4b NOT RE-RUN** — `24INTENT-Q6` is still un-adjudicated, and a second question would not resolve the
first. `24SPILL-P38` does **not** rest on that adversary, so it routes without waiting on the ruling.

## 2026-08-10 — PROVER PASS 107 (`e8e53942`, out-of-loop, unit = REVIEW **r76**'s two accepted units + builder dry r76)

**2 FINDINGS, AND THE FIRST IS THE FIRST REGRESSION THIS LOOP HAS SHIPPED THROUGH A GREEN ACCEPTANCE.**
`24SPILL-P39` (**HIGH**) and `24SPILL-P40` (**MED**), both **REVIEWER lane, gate first**, both with **NO
ADVERSARY AT ALL**. Detail in `AUDIT-FINDINGS-2026-08-10-PROVER107.md`.

⭐ **NEW LAW: A ONE-DIRECTIONAL PROPERTY IS SATISFIED MOST CHEAPLY BY DESTROYING ITS COMPLEMENT — ASK OF
EVERY ACCEPTED PROPERTY WHAT THE CHEAPEST WAY TO MAKE IT TRUE COSTS.** `gates/seal-image` §2 P3 is *"no
plaintext survives `Close`"*. The cheapest satisfaction is to tear the volume down unconditionally, and that
is what `8693f157` did — past `Seal`'s **five early returns**, which fire *before* any ciphertext has landed.
The unit asks *did plaintext survive*; **nothing anywhere asks whether the mission survived.**

🚨 **`24SPILL-P39` — A FULL VOLUME DESTROYS THE MISSION AND THE BOX EXITS 0 WITHOUT A WORD.** Measured on the
product's own route: session 1 seals clean (**385215 B**); session 2 appends 2 500 rows; the volume fills;
`Close()` ⇒ `write …/store.db: no space left on device`, **THE ARTEFACT IS 0 BYTES**, **THE SCRATCH IS
DETACHED** (10.5 MB `work.db` + 4.1 MB `-wal` gone with it), next boot ⇒ `cannot decrypt sealed store (wrong
or destroyed key): ciphertext too short`. ⭐ **THE DIFFERENTIAL IS WHAT MAKES IT ATTRIBUTABLE:** with
`SealedStore.Close` restored to its **pre-`8693f157`** shape and nothing else changed, **the scratch survives
holding a 10 694 656-byte `work.db`** — the operator still had their mission. **END TO END ON THE SHIPPED
BINARY:** `scd` served, took `SIGTERM` with the volume full ⇒ **not one line on stderr, `SCD EXIT CODE: 0`,
`store.db` 0 bytes** — `cmd/scd/main.go:417` is `defer func() { _ = sealed.Close() }()`, so **six rounds of
sentence-craft (`-P24/-P25/-P27/-P28/-P36/-P37`) are assigned to `_`**. ⚠️ **NOT `24OPLOG-P1`** — that row is
`/dev/null` behind `log.Printf`; this is upstream, nothing is put in the channel at all. 🚨 **AND THE TREE
ALREADY LEARNED THE OTHER HALF'S LESSON:** `cmd/scd/provision.go:124` says in its own words *"`dekblob.Create`,
never `os.WriteFile`: the old call was truncate-then-write, so a partial write left a short blob a later boot
reads as a real one"* — **applied to the wrapped DEK, not to the mission**, while `seal_db.go:1038` is
`os.WriteFile(s.sealedPath, ct, 0o600)`. 🚨 **AND A PRESENT-BUT-EMPTY ARTEFACT IS DIAGNOSED WORSE THAN A
REMOVED ONE:** same commitment beside it, *removed* ⇒ the full `absentStoreRefusal`; *0 bytes* ⇒ *"wrong or
destroyed key"* — the box accuses the operator's key of a fault the disk had.

🚨 **`24SPILL-P40` — THE CERTIFICATION NEEDS A SECOND FULL COPY OF THE MISSION ON A FIXED-SIZE SCRATCH.**
Measured at 32 MB: 16.7 % of the volume ⇒ `Close() => <nil>`; **49.7 % ⇒ `the image about to be sealed could
not be certified: write …-sealcheck: no space left on device`** on an **honest mission with nothing wrong with
it**. Usable fraction of the shipped 256 MB scratch ≤ **~50 %**, ≤ **~33 %** when the `P37` recovery limb
fires. The builder recorded the **confidentiality** half of this trade knowingly (§5(5)); **the capacity half
is recorded nowhere.** LATENT at today's loadout sizes (20 000 chunks ≈ 16.7 MB) and graded MED for it.

**Why five gated units and nine accepted mutants miss both:** ⭐ **NO FIXTURE IN THIS TREE HAS EVER MADE A
WRITE FAIL**, and every fixture in `gates/seal-image` uses a 64 MB scratch with a 1–3 row corpus. That is
`24GROUND-P4`'s shape — *the arms and the attack agree* — arriving at the **storage layer**. **No mutant can
express either half:** one defect is an `os.WriteFile` that is *not* a two-phase publish, the other is an `if`
that was **deleted**, and a statement absent cannot be mutated (the twelfth consecutive instance in this
family). And `cmd/scd/main.go:417` is out of scope by **every** contract's own words (`H-r72-1`).

✅ **ALL FIVE TRIPWIRES EXECUTED, ALL FIVE HELD.** **T1** over five shapes with an untampered positive control
first. **T2** genuinely executed again — the prover's own `127.0.0.1` listener, an unsandboxed control that
**arrived**, real `Limits{}` (not the vacuous zero), sandboxed ⇒ `PermissionError` and **nothing arrived**.
⭐ **T3 DRIVEN AT `Store.Query` — THE SEAM `24SPILL-P35` SHIPPED THIS ROUND, NOT AT `Retrieve` WHERE PASS 106
DROVE IT** — non-vacuously (an unseamed connection's plan is `SCAN record USING COVERING INDEX ix_p107`), and
the seamed read served **3/3 rows `tier=T3`** with the appended bodies and a plan reverted to `SCAN record`:
**`24SPILL-P35`'s fix is prover-verified at `Store.Query`.** **T4** three statements refused by a separate
process. **T5** every endpoint 401 but the deliberate `/v1/status` carve-out, traversal 404, **zero
request-derived filesystem paths** in `cmd/scd`.

✅ **CLEARED:** `certifySealedImage` really does certify the bytes (`DIRECTION B` closed by construction) ·
**no `-sealcheck` or `-recovered` temporary survived any probe, including the runs where the certification
FAILED** · `Seal`'s joined errors really are joined (ciphertext landed, commitment published, mission reopened
with `ierr` non-nil) · the append-only triggers hold at HEAD. ⚠️ **OBSERVED, NOT FILED:** T3's
`CorpusIndexCustody()` returned `Seam:"the promotion of an ingested corpus"` with `Removed:[an index over
record, …]` — a memo whose **seam names one event and whose removals come from another**; that is
`gates/record-custody` (P-e)'s residue, already open and already conceded by the builder.

**PROBE CLASSES: 6, THREE NEW** — (1) ⭐ **FALSIFY THE *WRITE*, NOT THE READ**: every pass in this family has
attacked what the box reads; this one asked what happens when it cannot write; (2) ⭐ **THE DIFFERENTIAL
AGAINST THE PREVIOUS HEAD'S SHAPE** — restoring the pre-fix conditional in a disposable clone is the only way
to grade a **regression introduced by an accepted fix**, and the rule generalises: *when a fix deletes a
conditional, run the probe against both shapes*; (3) ⭐ **THE PROPERTY'S OTHER DIRECTION** — for every
accepted property, what is the cheapest way to make it true and what does that cost? Also: the verdict's
delivery at the **last call site** (a `defer func() { _ = … }()`, not a log channel); the fixed-size resource
the fixture never fills, probed as a **ratio at three points** to find the threshold rather than assert it;
and pass 106's positive-control-plus-non-vacuity discipline on every tripwire.

⚠️ **A NOTE ON MY OWN COVERAGE:** both findings came from the three NEW classes, all of which ask about
**failure of the appliance's own machinery** rather than about an attacker. The previous several passes were
uniformly attacker-shaped. That asymmetry is the shape of my blind spot, not evidence the attacker classes are
exhausted.

**§4b NOT RE-RUN** — `24INTENT-Q6` is still un-adjudicated and a second operator question would not resolve
the first. Neither row filed here rests on that adversary (both have **no adversary at all**), so both route
without waiting on the ruling.

2026-08-10 5b44d1e1 — PROVER PASS 108. Newly landed since dd6630b2: reviewer r77's `gates/seal-space` (four
arms, gate first) and the builder's `24SPILL-P39`/`-P40` fix (`92b99d80`→`5b44d1e1`, four arms green).
**ONE FINDING, and it has NO ADVERSARY.** See AUDIT-FINDINGS-2026-08-10-PROVER108.md.

🚨 **`24SPILL-P41` (MED, OPEN · REVIEWER, gate first) — THE PUBLISH REMOVES ITS TEMP ON EVERY PATH IT
*RETURNS* BY, AND THE EXIT THAT KILLED IT IS NOT A RETURN.** `seal_db.go:1052`'s `publishSealedCiphertext` —
the `-P39` fix's own new function — is `os.CreateTemp` + `defer os.Remove`, and its own comment names the
hazard in full (*"a leftover temp is a second copy of the whole mission's ciphertext at rest, under a name
nothing reads, **nothing removes**, and no zeroize reaches"*) before closing it only for exits that return.
⭐ `24COST-P1`'s law, quoted verbatim in `sealed_open.go` thirty lines above the sibling site, arriving by
the other door. **MEASURED on the product's own route against a real fixed-size 220 MB volume, a child
`SIGKILL`ed while the temp is open: ONE interrupted shutdown leaves a 42 275 072 B orphan beside a
41 922 752 B artefact — A FULL COPY OF THE MISSION.** ⭐ **NOTHING ON THIS BOX EVER TAKES IT AWAY** — three
complete boots, serving and sealing clean, and it is there after every one; the tree's only three `.tmp-*`
creators (`dekblob.go:274`, `seal_commitment.go:189`, this one) have **zero reapers between them**. **AND
THEY ACCUMULATE UNTIL THE MISSION CAN NEVER BE SEALED AGAIN:** free 183 328 768 → 14 213 120 B over four
events, then every `Close()` refuses **permanently** — safely (the previous seal is intact and reopens; the
`-P39` fix genuinely works) but for the rest of the mission's life, each session's work lost at every
shutdown, the operator told **`no space left on device` about an internal temp path** — `24SPILL-P40`'s own
sentence, verbatim, on the OTHER volume. `gates/seal-space` §3.2 asked for exactly this in advance: *"§6 must
state the new peak, for BOTH volumes, or `24SPILL-P40` has simply moved."* The peak was stated; **the residue
that reaches it by accumulation was not.** ⭐ **THE CONTRAST IS THE GRADE: the same SIGKILL also orphans the
mission's mounted `sc-*` RAM scratch and the product DOES reclaim that** (`SweepOrphanedScratch` at the top
of every `OpenSealed`; `/Volumes/sc-*` empty after all eleven killed children). The box has the discipline;
the artefact the fix introduced is outside it, on the one volume that is durable. **Why the exam misses it:**
§5's first bullet names crash-**ATOMICITY** (which the fix HAS — `os.Rename`) and this is crash-**RESIDUE**;
⭐ **NO MUTANT CAN EXPRESS AN ABSENT SWEEP** (13th consecutive instance in this family); and ⚠️ **the
builder's own residue check was `ls -d /Volumes/*` — VOLUMES, the one class that already has a reaper.**

✅ **ALL FIVE TRIPWIRES EXECUTED, ALL FIVE HELD**, positive control first on every one. **T1** six states,
six refusals, non-vacuous control. **T2** the prover's own listener, the same code unsandboxed **ARRIVED**,
real `Limits{20s, 512Mi, 64Ki}` (never the vacuous zero) ⇒ `denied` and nothing arrived. **T3** at
`Store.Query` — the seam `24SPILL-P35` shipped — 4 rows `T3/T3/T2/T1` served with every tier and class as
appended. **T4** five DML statements refused from a separate connection, ⭐ **and the DDL half the triggers
deliberately do not prevent driven end to end: the record DROPped on the scratch, sealed over, and THE NEXT
BOOT REFUSED — `24SPILL-P25`'s fix is prover-verified this pass.** **T5** 13 routes × {GET,POST} = 26
unauthenticated ⇒ 401 with both controls green, five traversals 404, zero request-derived paths in `cmd/scd`.

✅ **CLEARED:** the `-P39` fix holds at its own property (artefact byte-exact across five killed publishes,
mission reopened and served every time — pass 107's 0-byte state is unreachable this way now) · `-P40`'s
promotion guard is arithmetically honest (`available + workingSetBytes(oldWork) ≥ 2×corpus` IS the
post-promotion condition; the record-growth hole is real and **the builder priced it**) · the commitment is
consulted as evidence and the key is not accused when it is fine · **`superd` discards `scd`'s exit status**
— confirmed, **already handed back as `H-spc-4`**, not re-filed. ⚠️ **OBSERVED, NOT FILED:**
`SealedStore.Close`'s opening `if err := s.Store.Close(); err != nil { return err }` sits ABOVE the teardown
`8693f157` made unconditional — on that exit there is no `Seal`, no shred **and no `detachScratch`**, so the
plaintext stays on a MOUNTED volume (§2 P5's exact words). I could not drive `sql.DB.Close()` to fail without
an adversary: **reasoned, not measured**, recorded so it is not mistaken for tested ground.

**PROBE CLASSES: 5, TWO NEW** — (1) ⭐ **FALSIFY THE EXIT, NOT THE PATH**: every `defer`ed cleanup is a claim
about the exits its author enumerated, and `SIGKILL` is in none of them. *The generalisation to run next: for
every deferred removal in the product, what does the process dying at that instant leave, and who reclaims
it?* (2) ⭐ **THE RESIDUE LEDGER — WHO CREATES, WHO REAPS**: enumerate every creator of an artefact class and
every reaper of it, rather than checking the site in front of you. `24COST-P2`'s law pointed at **cleanup**:
the fix installed a third creator into a class with zero reapers, and the other two members were small enough
that nobody noticed there were none. Also: the fix's own comment as the hypothesis; the arm's **named**
non-observation read adversarially (*a named blind spot narrows where to look; it does not mean the
neighbourhood was looked at*); and the consequence driven to its fixed point rather than reported as hygiene.

⚠️ **A NOTE ON MY OWN COVERAGE:** pass 107 recorded that its findings all came from *failure-of-the-machinery*
classes after several uniformly attacker-shaped passes. **This is the second consecutive pass in that same
register.** T4's DDL arm was the only adversarial probe this pass and it held. Named so the asymmetry is
visible rather than silent.

**§4b NOT RE-RUN** — `24INTENT-Q6` is still un-adjudicated and a second operator question would not resolve
the first. `24SPILL-P41` has no adversary at all, so it routes without waiting on the ruling. On re-reading
`docs/00` from the file first: my working summary of the intent and the file did not disagree.

---

## 2026-08-10 — PROVER PASS 109 (out-of-loop falsifier) at `7ae2a94c`

**Accepted since pass 108 (`5b44d1e1`):** `e9ddccb5` (reviewer r78 — six mutants for `gates/seal-space` and
the two arms the builder's owed-mutant probe forced) and `7ae2a94c` (builder dry pass). `--exam-residue` at
orientation: **rc=0, CLEAN.**

⭐ **THE PRODUCT CODE HAS NOT MOVED SINCE PASS 108** — `git diff 5b44d1e1..HEAD` over non-`gates`, non-`.md`
paths is one file, 200 insertions, and it is a `_test.go` probe. So the subject of §1 this pass was **the exam
apparatus itself**, plus the product property its new arms are asserted over.

**1 FINDING: `24SPILL-P42` (MED, OPEN · REVIEWER, gate first) — `gates/seal-space` §2 P3 IS QUANTIFIED OVER
"A PRESENT ARTEFACT" AND IS IMPLEMENTED ON ONE ARM OF A SWITCH THAT BRANCHES ON "DID THE READ SUCCEED".**
`OpenSealedDB` (`seal_db.go:902-1009`) splits on `artefact.ReadWhole`'s error; `unreadableStoreRefusal` — the
`24SPILL-P39` fix — is reachable from exactly one `return`, on the `err == nil` arm. Every state in which a
**present** artefact's *read* refuses lands on `default:` and gets `fmt.Errorf("knowledge: sealed store: %w")`
— no commitment consulted, nothing said about a mission having been sealed there, no RECOVERY. ⭐ **That is
`24SPILL-P39` §1.3's own sentence, one branch over.** MEASURED on the product's own route with the standard
taken from the product's own answer to the REMOVED case **in the same run**, graded on `G-SPC-c`'s own three
observables: **REMOVED ⇒ ✅✅✅** · **PRESENT at 0 bytes ⇒ ✅✅✅** (the fix's own arm, and the control that
the fix WORKS) · **1 PiB apparent ⇒ ❌❌❌** · **honest and intact at 9 208 001 B on a smaller scratch ⇒
❌❌❌** · **a directory ⇒ ❌❌❌** · **honest, INTACT, mode 0000 ⇒ ❌❌❌**, whose whole operator-facing text
is `knowledge: open sealed db: knowledge: sealed store: open …/store.db: permission denied` over a mission
that is completely fine. 🚨 **AND IN TWO OF THE FOUR THE BOX TELLS THE OPERATOR TO DESTROY THE MISSION** —
*"take it out of the path the appliance was pointed at"* — correct in `core/artefact` (a generic reader that
does not know what it was pointed at) and, reached through `OpenSealedDB`, naming **precisely the act
`absentStoreRefusal` exists to detect and refuse**. **Reachability: NO ATTACKER for three of the four**
(`EACCES`/`EIO` — ⚠️ `EIO` reasoned, only `EACCES` measured; a non-regular file; an artefact larger than the
scratch, ⚠️ **latent at today's `provisionScratchMB = 256` and graded for it**). **Why the exam misses it:**
⭐ `G-SPC-c` drives five states and **all five are on the same side of the switch** — it enumerates *contents*
and the defect is in the *read*; **no mutant can express an absent refusal on an unanswered branch** (the
**fourteenth** consecutive instance in this family); and ⚠️ **the mutant that looks like it is a different
mutant** — `g-spc-c-the-empty-artefact-is-answered-as-an-absent-one` mutates the `err == nil` branch, and
**a mutant pass over one branch is not evidence about its siblings**.

✅ **ALL SIX OF r78's MUTANTS INDEPENDENTLY RE-MEASURED RED** (baseline `ok gates/seal-space 51.323s`), and
⭐ **the two arms r78 added at acceptance are load-bearing**: `g-spc-c` and
`g-spc-a-the-teardown-is-conditional` are exactly the two the builder had measured GREEN before those arms
existed. The sixth verdict, destroyed by the `ac2a6c5b` interruption, is now confirmed **through the runner**.
🚨 **FIXTURE HAZARD RECORDED, MINE NOT THE PRODUCT'S: the mutant runner and any RAM-scratch probe must not run
concurrently** — the collision presents as a PRODUCT refusal (*"the free space on the mission's working volume
could not be read"*), graded `g-spc-d` INCONCLUSIVE on the first pass, and an unwary run would file
`availableBytes` as a finding. Serialized, `g-spc-d` is RED.

✅ **ALL FIVE TRIPWIRES EXECUTED, ALL FIVE HELD**, positive control first on every one. **T1** honest mission
served 1 row, then 1 flipped byte / truncated to half / all zeros ⇒ all `cipher: message authentication
failed`, absent ⇒ full `absentStoreRefusal`. **T2** the prover's own listener on 58600, **the unsandboxed
control ARRIVED** (`arrivals=1`), real `Limits{20s, 512Mi, 64Ki}` ⇒ `PermissionError`, nothing arrived; and
the **uncaught** variant ⇒ **`outcome="denied"`**. **T3** covering index + poisoned `sqlite_stat1` from a
separate connection, **positive control confirmed the forged expression really launders** ⇒ `Store.Query`
served `T3/T3/T2/T1` **as appended** and the foreign index was **REMOVED by the seam** (`COUNT=0`). **T4**
control first (the second connection CAN write), then five DML statements ⇒ all `record is append-only`; and
the **DDL half end to end** — `DROP TABLE record` succeeded on the scratch, the seal named `24SPILL-P36`, and
**the next boot REFUSED** over the 3-row attestation. **T5** the real binary on 127.0.0.1:58604, **both
controls green** (token ⇒ 200, wrong token ⇒ 401, never 403/200), **26 unauthenticated requests ⇒ 26 × 401**,
`/v1/status` the deliberate carve-out at 200 passing `nil` args, five traversals ⇒ 404, and **zero
request-derived filesystem paths** among 11 constructions in `cmd/scd`.

✅ **CLEARED:** the `-P39` fix is genuinely whole-or-nothing on its own arm and **State B of my probe is the
positive control for it** — the fix WORKS, this finding is about where it is not reached ·
`unreadableStoreRefusal` puts **no key material** in an operator-facing string (I went looking) · the durable
2× peak is disclosed, measured and handed back as **`H-spc-1`** with a committed fixture — **not re-filed**,
nor are `H-spc-2`…`H-spc-8` · `superd` discarding `scd`'s exit status is **`H-spc-4`**, **not re-filed** ·
r78's two acceptance-time arms are **not proxies** — `st_dev` against the parent is the right observable for
"still a mounted filesystem", and the `G-SPC-c` differential freezes no wording.

**PROBE CLASSES: 4, ONE NEW** — (1) ⭐ **FALSIFY THE BRANCH, NOT THE FUNCTION**: given a correct check, ask
*by how many routes is the condition it answers reachable, and does the check sit on all of them?* Enumerate
the **returns of the callee**, not the states of the caller's fixture. *The generalisation to run next: the
same question over `Seal`'s joined reports and `ReopenCorpus`'s refusals — both compose one answer from
several sites.* (2) **THE ACCEPTED EXAM AS THE SUBJECT** — when no product code has moved, the gate is what
was accepted, and a gate is falsifiable. (3) **THE PRODUCT'S OWN ANSWER AS THE STANDARD, TAKEN IN THE SAME
RUN**, borrowed from `G-SPC-c` and turned on states it does not drive. (4) the tripwires.

⚠️ **ON MY OWN COVERAGE:** passes 107 and 108 both recorded findings from *failure-of-the-machinery* classes
after several attacker-shaped passes. `24SPILL-P42` is again non-adversarial — but the **adversarial** work
this pass did was real and it all **HELD**: T2's sandbox escape, T3's covering-index laundering with a live
positive control, T4's second-connection DML and DDL, T5's 26 unauthenticated requests and five traversals.
**Four adversarial probe families executed, zero escaped** — a better-supported statement than the last two
passes could make. ⚠️ **AND ONE ROUTE I COULD NOT EXECUTE:** `EIO` on the durable read reaches the same
`default` arm by construction, but I could not manufacture a failing disk — **reasoned, not measured**.

**§4b NOT RE-RUN** — `24INTENT-Q6` is still un-adjudicated and a second operator question would not resolve
the first; `24SPILL-P42` has three non-adversarial routes so it routes without waiting on the ruling. On
re-reading `docs/00` from the file first: my working summary of the intent and the file did not disagree.

---

## PROVER PASS 110 — 2026-08-10 — HEAD `a50a1ee1` (previous pass: 109 at `7ae2a94c`)

**Unit audited:** `gates/seal-readback` (`24SPILL-P38`), accepted `59f9a320`…`a50a1ee1` — the whole-image
certification, the `engine_words.go` seam, and the builder's own coverage census.

🚨 **ONE FINDING — `24SPILL-P43` (MED, OPEN · REVIEWER, gate first).** ⭐ **`Store.Append` — the record's
PRODUCTION WRITER — is not on the `withheldEngineWords` seam and hands the operator sqlite's own sentence
over exactly the payload class `24SPILL-P38` is about.** Measured by planting that finding's own two-byte
act on **all 143 eligible leaf pages** of a 634 880-byte mission built through the product's own route,
with pages attributed to objects via `dbstat`: `record anchor read: database disk image is malformed (11)`
and `record tail: database disk image is malformed (11)`, delivered UNCHANGED to the client by
`cmd/scd/main.go:133`. 🚨 **The 2-of-143 rate is the argument, not the counter-argument: `record_anchor`
leaks 1/1 and is rewritten by every `Append`, and the one leaking `record` page of 50 is the TAIL page,
inserted into by every `Append`** — the two pages in flight when a scratch write fails. ⚠️ **The new seal
does not stand between the operator and this** — `Append` runs while the mission is LIVE, hours before any
`Close`.

⭐ **THE STRUCTURAL REASON, AND IT IS THE LAW THIS PASS EARNED: THE BUILDER'S CENSUS HAD THE RIGHT METHOD,
THE RIGHT ORACLE, A DELIBERATELY INDEPENDENT ORACLE — AND A SAMPLE OF ONE PAGE PER TABLE.**
`p38CorruptMission` returns at the FIRST qualifying page; `Append`'s failure site is page-dependent; on 49
of 50 `record` pages the anchor-MAC precondition refuses first in the appliance's own words. So
`REPORT-seal-readback-builder.md` §4 states `Store.Append … REFUSES, this appliance's words / no` for BOTH
halves — an affirmative claim, not a disclosed residual. **The census's own header warns against "a
statement whose LOGIC is right and whose DOMAIN is one arm wide"; its domain was one PAGE wide.** Nothing in
the loop distinguishes a sample from a class. No mutant can express it — the defect is a MISSING CALL SITE.
⚠️ **P-b is the arm most likely to be missed:** `ErrRecordUnattested` must still satisfy `errors.Is` at
`cmd/scd/main.go:135` after the seam is added, or `24REC-P8`'s publication is silently disarmed by this fix.

✅ **CLEARED, and the fix under audit is GOOD:** the whole-image reading refused **143 of 143** plants across
all seven objects with eligible leaves — I could not find a page of this act it is blind to, and it is this
finding's own positive control · the seam is correct at **all four** sites it reaches (`Query`, `Retrieve`,
`Retrieve/FTS`, `VerifyRecord`, `corpusExtent`, `Close` — 143/143, zero leaks) · the FTS shadow tables,
`record_keyed` and `sqlite_sequence` are **not** a second `24SPILL-P38` · a content-scramble that
`quick_check` correctly calls `ok` is caught one layer down by the chain (`row 199 hash mismatch — its
contents were edited`), which is `24REC` working as designed, **not** a finding · truncation leaks engine
words from bare `knowledge.Open` but the sealed boot routes it through `unopenableSealedMission`. ⚠️ **NOT
re-filed:** `g-img-b`'s vacuity, `g-abs-d`'s rot and the 268 KB threshold limit are the builder's own three
hand-backs.

✅ **TRIPWIRES — ALL FIVE, WITH POSITIVE CONTROLS.** **T1** 4/4 tamper shapes refused (honest artefact opens
first) · **T2** four escape attempts denied on real hardware, `print(6*7)` ⇒ 42 proving the runner ran ·
**T3** the laundering covering index **successfully CREATED** (the vector exists), then removed by the read
seam (`COUNT=0`) with `Store.Query` serving `tier="T3"` — `24SPILL-P35` re-verified · **T4** `DELETE`/`UPDATE`
refused at the trigger, forged `INSERT` lands and the chain catches it · **T5** 13/14 routes behind the
constant-time bearer, `/v1/status` the documented carve-out, zero request-derived filesystem paths in
`cmd/scd`; ⚠️ **the live 26-request half is CARRIED from pass 109 and the carry is justified by measurement
— `git diff 7ae2a94c..HEAD -- cmd/ api/ core/auth/` is EMPTY**, so the surface is byte-identical. I did not
re-issue the requests and say so rather than implying I did.

**PROBE CLASSES: 5, TWO NEW** — (1) ⭐ **SWEEP THE CLASS, NOT A SAMPLE OF IT**: when a fix's acceptance rests
on a CENSUS, the census is the subject — re-run it over the entire domain and diff the verdicts.
*The generalisation to run next: every helper in this tree that `return`s at the first item satisfying a
predicate while its caller reads the result as a statement about the class.* (2) ⭐ **ATTRIBUTE THE DAMAGE,
DO NOT DISCOVER IT** — `dbstat` IS available in this driver, so "which object was damaged" becomes a
controlled variable; every prior pass in this family took whichever page its search found first, which is
the mechanism behind this finding. (3) the certifying EVIDENCE as the subject (pass 109's class 2, carried).
(4) corruption-shape variation against one detector — truncate / zero / scramble / page-type flip. (5) the
tripwires.

⚠️ **ON MY OWN COVERAGE:** this is a **coverage** finding against a fix that is genuinely good, and beyond
the tripwires I opened **no new adversarial family** this pass. That is where I am thinnest — classes (1)
and (2) are coverage moves, not attacker moves. **The next pass should open an attacker-shaped family, or
say plainly that it did not.** Two of my own arms started VACUOUS (T3's laundering index failed on a wrong
column name; T4's UPDATE likewise) — caught and re-run with controls, and recorded here because a prover's
vacuous green is the same failure it audits.

**§4b NOT RE-RUN** — `24INTENT-Q6` is still un-adjudicated and a third operator question would not resolve
the first; `24SPILL-P43` is non-adversarial so it routes without the ruling. I re-read `docs/00` §5 **from
the file** before grading and it read as I had it.

2026-08-10 audited at `0f6827e1` — **PROVER PASS 112 (out-of-loop falsifier).** Delta since pass 111
(`d3e16b22`) = 10 commits: `r81`'s `gates/engine-words-seam` (gate-first), the builder's `24SPILL-P43` fix
(`bad6ff87`), `H-r81-1`'s pre-commit repair, the §5 `*SealedStore` residual probe (`9bc8bc7d`), REPORT/TODO.
Toolchain go1.26.4 darwin/arm64, macOS 26.5.1, real hardware; throwaway clone `/tmp/pv112`, torn down —
**ALL VERDICTS RUN, NOT READ**, with the single READ hop named in the finding rather than implied. Orientation:
`--exam-residue` **exit 0, clean, and not vacuously** (clean point `8872b7df`, 10-commit range). **1 FINDING:
`24SPILL-P46` (MED · REVIEWER).**

✅ **THE ROUND'S FIX DELIVERS AND WAS FALSIFIED FIRST.** Over `24SPILL-P43`'s own act, across every exported
method of `*Store` and every damageable page, **0 leaks / 27 pages × 7 methods**; `gates/engine-words-seam`
genuinely green (`ok`, 6.8 s); `errors.Is(err, ErrRecordUnattested)` still holds through the new seam. The
CALL-SITE axis is closed and reflection was the right mechanism.

🚨 **`24SPILL-P46` MEASURED: THE SEAM IS A CLASS IN THE CALL-SITE AXIS AND A SAMPLE IN THE *SENTENCE* AXIS.**
`speaksForTheEngine` is `strings.Contains` over **four** strings whose own comment scopes them to *"sqlite's
own words for **I will not parse this file**"*, while the property is *"THE OPERATOR NEVER READS A DATABASE
ENGINE'S DIAGNOSTICS"*. Three leaks, **no adversary, no key, no live box** — `RULING-H1-SCOPE` (b)'s reach by
name: **(A)** `Store.Append` on a real 8 MB `ram://` volume filled until the kernel refuses a 4 KB write ⇒
`append commit "…": database or disk is full (13)`, while `Query`/`Retrieve`/`VerifyRecord`/`Close` are all
`<nil>` — the scratch is a **fixed-size 256 MB** volume shared with a record that only grows; **(B)** a
read-only store ⇒ `attempt to write a readonly database (1544)`, wrapped-and-composed by
`unopenableSealedMission`'s default branch; **(C)** **the shipped `scd` binary's own cold boot on a full
volume, end to end, on the operator's only channel** ⇒ `scd: store: knowledge: schema "/Volumes/…/run/store.db":
unable to open database file (14)` — engine sentence, engine result code **and an absolute host path**.

⭐ **THE STRUCTURAL REASON, AND IT IS THE ROUND'S OWN LAW ONE AXIS OVER FOR THE THIRD CONSECUTIVE ROUND: THE
BUILDER'S CENSUS IS A CLASS IN THE PAGE AND METHOD AXES AND A SAMPLE IN THE *ACT* AXIS — AND THE ACT IS WHAT
CHOOSES THE SENTENCE.** 189 cells, one value of the only variable that could have found it. ⚠️ **AND THE
OBVIOUS FIX IS THE WRONG ONE:** growing `engineImageSentences` would tell an operator whose mission is
perfectly intact that their file will not parse — the list is `seal_image.go`'s CLASSIFICATION vocabulary and
§3.1 forbids forking it; the two consumers want two different questions.

✅ **TRIPWIRES — ALL FIVE, EXECUTED THIS PASS, ALL HELD, ALL WITH POSITIVE CONTROLS.** **T1** 5/5 tamper
shapes refused (`cipher: message authentication failed`), honest 65 779 B artefact opened and served first ·
**T2** real Seatbelt: `NET=DENIED PermissionError [Errno 1]` with an **ARRIVING** unsandboxed control
(`NET=OPEN HELLO`) and `ALIVE=42` proving the sandboxed interpreter ran; real `Limits`, never `Limits{}` ·
**T3** T3/T1 rows read back at their own tiers, no promotion · **T4** 5/5 UPDATE/DELETE refused at the trigger
(`record is append-only … (1811)`), count unchanged, and **the INSERT half driven to completion** — forged row
lands, `VerifyRecord` catches it, next `Append` refuses with `ErrRecordUnattested` true · **T5**
**RE-RUN LIVE, the pass-110 carry DISCHARGED** — 56 requests, 14 routes × {GET,POST} × {no bearer, bearer},
13/14 route 401 with `/v1/status` the carve-out, 7 traversal shapes ⇒ `[]`/404 and `grep -c root:x` = 0.

**PROBE CLASSES: 5, and class (1) IS the attacker-shaped family pass 111 asked for** — (1) ⭐ **VARY THE
DAMAGE ACT, NOT THE DAMAGE SITE**: pass 110's law and the round that answered it both swept SITES; the act is
what selects the SENTENCE. *Generalisation to run next: every predicate in this tree that decides a SAFETY
question by `strings.Contains` against a curated list of a dependency's messages.* (2) ⭐ **MAKE THE
ENVIRONMENT FAIL, NOT THE DATA** — a filled fixed-size volume and a `chmod`; the whole `24SPILL` family's
fixtures damage BYTES and so cannot reach this. (3) **DRIVE THE SHIPPED BINARY, NOT THE PACKAGE** — what
turned a package measurement into an operator-facing one and added the host path. (4) re-run the round's own
evidence and ask which variable it held FIXED. (5) the tripwires.

⚠️ **ON MY OWN COVERAGE:** two of my arms started **VACUOUS** and were caught by their own controls (T4's
first UPDATE named a column that does not exist; the forged INSERT was rejected by the SCHEMA, not by a
product control) — both re-run against the real schema before anything was concluded. Second consecutive pass
this has happened: my fixtures need the schema read BEFORE the act is written. **NOT RUN, named rather than
implied:** pass 111's *"durable staging path between `ingest.sh`'s write and `ReopenCorpus`'s read"* was not
opened and stays the standing next move. **§4b not re-run** — the H1-SCOPE ruling is three commits old and a
fourth operator question before the loop works through its partition would be noise; I did re-read `docs/00`
§5 **from the file** (`docs/00-PRODUCT.md:92-93`) before grading and it read as I had it, so no drift in
myself to report.

---

## 2026-08-11 — PROVER PASS 113 (out-of-loop falsifier) at `5f8778e9` (base: pass 112 at `0f6827e1`)

Delta = REVIEW **r82** (`gates/engine-words-seam` ACCEPTED; `G-EWS-d` + §2 P7/P8 added at acceptance) + the
builder's `H-b82-4` domain probe (`9918f63a`) and dry report (`5f8778e9`).
`./scripts/mutants.sh --exam-residue` at orientation → **rc=0, no output**.

**FILED: `24SPILL-P47` (MED · REVIEWER).** ⭐ **`knowledge.OpenSealed` — THE BOOT EVERY FIELD BOX TAKES ON
EVERY START — HANDS THE OPERATOR SQLITE'S OWN SENTENCE**, plus an absolute host path. 14 damageable leaf
pages of a promoted FTS corpus, one fresh sealed mission each, act planted on the LIVE scratch, sealed by the
product's own `Close`, re-booted: **2 of 14 leak `database disk image is malformed (11)`** via
`corpus_index.go:342` (`fts5Rebuild`) at `corpusIndexSeamOpen`. Control clean both ways.
`gates/engine-words-seam` is **`ok` at HEAD (6.342 s)** with it live.

⭐ **THE LAW THIS PASS EARNED: THE DAMAGE CLASS IS A PROPERTY OF THE FIXTURE'S SCHEMA, AND A PAGE SWEEP IS
ONLY AS WIDE AS THE TABLES THE FIXTURE HAS.** `G-EWS-d` was added at acceptance precisely to make the damage
site a **class**, and its enumeration is honestly *"a property of the image and never of the product"* — but
**a page only exists because a table put it there**, so it is a class over the image and a **sample over the
schema**. Measured on both parties' own evidence: the gate's fixture damages the RECORD, and the builder's
own `H-b82-4` domain census (`zz_p43_sealed_class_probe_test.go`, `9918f63a` — the measurement `REVIEW-r82`
§6 ranks first) contains **ZERO `corpus_chunk` and ZERO `corpus_fts`**. It is a record-only mission, which is
why it reported the leak set as EXACTLY `{ReopenCorpus}` **with the boot clean on all 28 pages**.
⭐ **So `H-b82-4` is recorded as "ONE call site" and is at least TWO — and `OpenSealed` has the wider reach.**

**CLEARED (5), recorded so they are not re-run blind.** **C1** `SealedStore.Close`'s early return on
`Store.Close()` (`sealed_open.go:543`) is **not reachable via a full scratch** — real 64 MB `ram://` filled to
ENOSPC, `Store.Close`→nil (`foldWalIntoImage`'s failure is routed via `setImageFoldIn`), so `Seal` **and**
`detachScratch` both ran: volume gone, plaintext gone, artefact written. Not reproduced ≠ safe. · **C2** the
promotion is fail-closed over the whole staging damage class (0 of 14 accepted). · **C3**
`certifyImageReadsOut`'s `quick_check` prose is counted, never emitted — the comment asserting it is true. ·
**C4** the shutdown seal's own refusal carries no engine words (`imageDoesNotReadOut`); `24SPILL-P38`'s fix
works. · **C5** a **fourth site for `24SPILL-P46`, not a new row** — `SealedStore.Close` under ENOSPC returns
`database or disk is full (13)` + two absolute host paths, delivered by `cmd/scd/shutdown.go:51`'s
`log.Printf`.

**PROBE CLASSES: 5** — (1) ⭐ **VARY THE FIXTURE'S SCHEMA, NOT THE PAGE** (110 swept sites, 112 swept the act,
r82 made the site a class; this swept **the table set that manufactures the sites**). *Generalisation to run
next: every sweep in this tree that enumerates a page/row/object class out of a fixture and calls the
enumeration the class.* (2) **the way IN vs the way OUT** of a boundary that certifies only one direction.
(3) the early return sitting above a fix made for exactly that shape. (4) drive the product's own sealed
route end to end — promote, plant live, seal, **re-boot**. (5) the tripwires.

⚠️ **ON MY OWN COVERAGE: two oracles started VACUOUS**, both caught by arm A's control before anything was
concluded — the canary scanned only `work.db` (4096 B under WAL; the mission was in `work.db-wal`), and the
canary sat in `envelope.Body`, which `data` carries **base64**. Moved to the `ID` column and re-verified
firing on the honest fixture. **Third consecutive pass** this has happened: pass 112's correction (*read the
schema before writing the act*) was necessary and not sufficient — the missing rule is **prove the oracle
FIRES on the honest fixture before trusting it on the damaged one.**

**TRIPWIRES: NOT RE-EXECUTED THIS PASS**, said plainly. All five held live at pass 112, one round ago; the
delta is three commits touching none of the seal, sandbox, router, record triggers or API surface. **T1 is
corroborated by this pass's own arms** — 14/14 damaged missions **REFUSED at `OpenSealed`, never degraded to
open**, with the honest control booting clean. T2–T5 unexecuted-this-pass, last genuinely proven at 112.

**§4b not re-run** — `RULING-H1-SCOPE` is four commits old and the loop has not worked through its partition;
I did re-read `docs/00` §5 **from the file** before grading and it read as I had it, so no drift in myself to
report. **NOT OPENED, named rather than implied:** `corpusIndexSeamRead` (`corpus_live.go:100`), the third
seam carrying `corpus_index.go:342` — it returns through `*Store`, which IS on the seam at `store.go:701`, so
I expect it withheld; **expected, not measured.**

Detail: `AUDIT-FINDINGS-2026-08-11-PROVER113.md`.

## 2026-08-11 — PROVER PASS 115 (out-of-loop falsifier) at `10ffa727` (previous pass: 114 at `3a7e3cf0`)

⭐ **NEW LAW: A SWAP HAS TWO SIDES AND EVERY ARM GRADES THE ONE THAT ARRIVES.** The store a reopen
*replaces* has no custodian, no destruction and no observer — it is unreachable from the API the instant the
pointer moves, so there is no product surface through which any test can ask about it.

**THE PRODUCT CODE HAS NOT MOVED SINCE PASS 114** — `git diff 3a7e3cf0..HEAD` over non-`gates`, non-`.md`
paths is EMPTY (the four commits are the sealed-exit-seam mutants, the exam-residue repair and two
REPORT/TODO corrections). So §1 had no newly-accepted unit; this pass led with the overdue tripwires, then
opened the standing PROVER-lane item deferred for four passes. `--exam-residue` at orientation: **clean,
exit 0** — no fifth residue.

**`24SPILL-P50` (MED, OPEN · REVIEWER, gate first).** `ReopenUnsealed` (`store.go:226`) takes `old *Store`
and **never closes it**; `provision_ingest.go:189` drops the pointer it overwrites; `main.go:452`'s `defer`
captures the **boot** store only. **MEASURED on the real binary through the real token-gated
`/v1/provision/ingest`, three sequential ingests of three disjoint corpora, all answering
`{"ingested":true}`: `lsof` shows THREE LIVE CONNECTIONS ON THREE DISTINCT DATABASE INODES, two UNLINKED by
the rename and still 53 248 B each, ALL THREE SHARING ONE `-wal` INODE AND ONE `-shm` INODE** (the sidecars
resolve by path; the main file was swapped underneath them; `-shm` is sqlite's WAL-index). ⭐ **`ls`/`du`
report ONE 53 KB corpus while consumption is N × 53 KB** — each unlinked inode is a complete prior mission
corpus in the clear, outside every destruction the product owns because `ShredCorpusFile` is path-based.
The `-wal`/`-shm` **survive a clean shutdown** (sqlite removes the WAL only on last-connection-close, and
none ever closes). ⚠️ **NOT MEASURED AND SAID SO: no corruption or contamination reproduced** —
`integrity_check` `ok` throughout, served rows always correct — **but the probe was WEAK BY CONSTRUCTION**
(the shared WAL held only schema pages, byte-similar between missions, so a cross-recovery would have been
invisible). **That question is OPEN, not cleared.** Gate+mutant blind for two reasons: every arm observes
the object that ARRIVES, and ⭐ **a mutant deleting a `Close` leaves every arm green because there is no
`Close` to delete** — the absence is the shipped state. ⭐ **Third appearance of `24STAGE-P2`'s sidecar law:
learned for `os.Remove`, applied to every DESTRUCTION in that very file, never carried to the RELOCATION
verb one line away.** ⚠️ **Fix must observe the INODE, not the path** — an arm asserting "the staging dir
contains one `corpus.db`" is GREEN ON THE SHIPPED DEFECT.

✅ **TRIPWIRES T2 AND T5 EXECUTED — THE TWO-PASS STALENESS IS DISCHARGED.** **T2 widened from pass 106's
single TCP dial to a NINE-SHAPE MATRIX** (tcp `create_connection` · tcp raw · **udp** · tcp outbound public ·
**dns** · **http** · **inbound bind/listen** · **AF_UNIX inside scratch** · **AF_UNIX outside scratch**) —
**all denied, zero arrivals**, against a live prover listener, with an unsandboxed control proven to ARRIVE
first and real `Limits{10s, 262144, 65536}`. **T5**: token control 200s first, then **13/14 routes × {GET,
POST} ⇒ 401** with `/v1/status` the documented carve-out, **9 traversal shapes authed AND unauthed ⇒
`grep -c root:x` = 0 everywhere** (the 307s are `net/http`'s own path-cleaning into a 404), and the
`filepath.Join`/`os.ReadFile`/`os.Open` census in `cmd/scd` re-run at **zero request-derived paths**.
**T1/T3/T4 NOT re-executed this pass, said plainly** — T1 last proven at 113, T3 and T4 at 114, and the
product delta is empty. ⚠️ **T3's storage-read laundering half has now never been closed by any pass and
should LEAD the next one** — the budget rotation memory warned about has simply moved to the other three.

⚠️ **ON MY OWN COVERAGE: an arm started VACUOUS for the FOURTH CONSECUTIVE PASS.** The first AF_UNIX arm
globbed `/var/run/*.sock` for a target and reported `ok` with `UNIX-CANDIDATES 0` — the sandbox denies the
very reads that would have found a socket, so the connect was never attempted and "ok" meant "did nothing".
Rewritten to plant the prover's own listening socket and assert the unsandboxed control reaches it first.
**Pass 113's rule — prove the oracle FIRES on the honest fixture before trusting it on the damaged one — is
what caught it, and only because it was applied deliberately.** (macOS `sun_path` is 104 B; `t.TempDir()`
overruns it.)

✅ **CLEARED (do not re-run blind):** the ingestion writer leaves **NO `-wal` at the promotion on the success
path** (`commit` → `wal_checkpoint(TRUNCATE)` → `close`; staging dir holds `corpus.db.staging` alone), so the
rename-orphans-a-live-WAL hypothesis **did not reproduce** — ⚠️ **but that pragma's return row is never read**
(`corpus.py:136`), which is this family's own *pragmas return prose in a row* law and exactly what
`24SPILL-P37` fixed on the Go side; a busy checkpoint makes the orphan reachable — **not filed, I could not
produce the contention** · no cross-mission contamination (⚠️ weak probe, see above) · no superseded canary
on durable storage · `integrity_check` `ok` at every point · **`WorkingPlaintextGone` is NOT called on the
staging path** (only `sealed_open.go:676` on `WorkPath()`), so the `24ZERO-P3` "reports gone about an
unlinked-but-open inode" shape **does not apply here** — ⚠️ though it would apply verbatim if a fix for
`P50` pointed it at a path whose inode is still held open.

**PROBE CLASSES: 5, three new** — (1) ⭐ **VARY THE NETWORK SHAPE, NOT THE DIAL** (pass 112's *the act
chooses the sentence* pointed at a containment boundary); (2) ⭐ **THE OBJECT THAT LEAVES THE SYSTEM** — this
produced `P50`; (3) ⭐ **CARRY A FIXED LAW TO ITS SIBLING VERB** (destruction vs relocation); (4) the
operator surface driven for real with a positive control first; (5) ⭐ **THE REPEATED ORDINARY OPERATION** —
not one ingest but three, because a leak is invisible to any probe that runs the happy path once;
`RULING-H1-SCOPE` (b)'s "no adversary" reach is usually reached by **repetition, not cleverness**.
⚠️ **THE PASS RAN NO ADVERSARIAL PROBE AT ALL** — every measurement is ordinary operation. That is the shape
of my blind spot this pass, and it is the opposite of the one pass 110 recorded. **§4b not re-run**; I did
re-read `docs/00` §3/§5 **from the file** before grading and they read as I had them, so no drift in myself
to report.

Detail: `AUDIT-FINDINGS-2026-08-11-PROVER115.md`.

2026-08-11 15d7601a — PROVER pass 116. No unit accepted in the delta (b85 dry REPORT/TODO + two P48 probe
commits), so the pass was led by the stale tripwire, as the standing state asked. **T3's consumer half is
EXECUTED — both halves closed for the first time, after three passes carrying it.** ⭐ The strongest
laundering vector is CLOSED BY CONSTRUCTION: `retrieveKnown` (cmd/scd/verbs.go:411) builds `known` from
CORPUS CHUNKS ONLY, so no stored envelope — whatever tier it claims — can be cited as a source in a later
answer. MEASURED: a competently-chained raw INSERT on a KEYED store (second connection, the prover's OWN
reimplementation of chainRow, no secret) IS served by `Store.Query` as `class=measured tier=T1`, and reaches
`/v1/transparency` and `/v1/worth-a-look` at HTTP 200 — the latter RANKING IT FIRST and restating the forged
class in the appliance's own prose (`"why":"measured answer record"`). The read path takes STRUCTURAL custody
(takeRecordCustodyAtRead → corpus inventory, 24SPILL-P35) and NEVER re-walks the chain; the two custodians are
the WRITER and the BOOT VERIFIER, and the READER has neither. **NO FINDING FILED** — the actor is the live
decrypted RAM scratch writer, which 24INTENT-Q6 puts OUT of scope (do-not-re-file), and the in-scope
no-adversary reach was ATTEMPTED AND FAILED: bit rot on a quiescent image IS caught at the next store-install
seam (recordFault published, both surfaces refused by recordBacked). ⭐ The same rot applied in-process
changed nothing because the running process serves its own CACHED PAGES — a negative result from a live
process is a claim about the page cache until a quiescent control says otherwise. ⚠️ Recorded not filed:
publishRecordFault's comment reads as though boot-verifier and writer partition the timeline; the writer only
speaks IF A WRITE HAPPENS, and a read-only interval has no writer — a prose overclaim, one sentence to correct
whenever that file is next touched. ⚠️ Flagged, seen but NOT tested: /v1/library is deliberately not wrapped by
recordBacked, Retrieve validates provenance non-empty AND NOTHING ELSE (store.go:781), and corpus chunks carry
NO CLASS — reduces to artefact attestation, already H-p114-1's open question. TRIPWIRES: T1 ✅ (sealed-exit-seam
ok 82.416s), T3 ✅ (both halves), T4 ✅ (4/4 raw DML refused 1811, row byte-identical); T2/T5 carried ONE pass
(proven at 115, empty product delta). The three-pass T3 debt is paid and nothing is on a multi-pass carry.
⚠️ Blind spot named: this pass over-corrected 115's "no adversarial probe at all" into almost nothing but
adversarial probes — NO availability shape (full disk, partial write, ENOSPC mid-append) was run against the
record path, and that is half the in-scope surface. NEXT PASS SHOULD TAKE IT. ⚠️ One probe produced a FALSE
CLEAR (malformed forged blob ⇒ Query refused on the unmarshal ⇒ the probe printed "tripwire holds"); caught by
reading the output. §4b not run (not due); RULING-H1-SCOPE re-read FROM THE FILE and it decided this pass's
only candidate finding. See AUDIT-FINDINGS-2026-08-11-PROVER116.md.
2026-08-11 9742797f — PROVER pass 117. Delta since 15d7601a = reviewer r84 (ec5664b8, 6ea44da5) + builder dry b86 (258635cc, 9742797f); no new product unit. Orientation `--exam-residue` exit 0, clean (flag verified present, so the empty output is an answer). **The pass was LED BY THE BLIND SPOT PASS 116 NAMED IN ITS OWN §2 LOG** — "I did not probe a single availability shape … against the record path, and RULING-H1-SCOPE (b) says that is half the in-scope surface." ONE NEW FINDING: **24REC-P10 (HIGH · REVIEWER)** — ⭐ **THE TWO RECORD DETECTORS AGREE ON WHAT A TAMPER COSTS AND NOT ON WHAT A TAMPER IS.** `publishRecordFault`'s own comment claims both route through it "so the two cannot drift on what a tamper costs"; the WRITER (`recordEnvelope`, main.go:134) asks `errors.Is(err, ErrRecordUnattested)` — 24REC-P8, graded HIGH — and the BOOT/SEAM VERIFIER (`attestRecord`, main.go:187) publishes on `err != nil` and does not ask it at all. MEASURED, one variable (the context), record asserted healthy BEFORE and re-verified AFTER every reading: control healthy+live ⇒ no fault / 200; client hung up ⇒ FAULT "record verify: query: context canceled" / **503**; deadline passed ⇒ FAULT / 503; store closed ⇒ FAULT / 503; genuine tamper ⇒ FAULT "WIPE/TRUNCATION — anchor attests 3 row(s) but only 2 present". **3 of 5 published faults are not statements about the record**, and the real tamper is named in the appliance's OWN sentence — so the discrimination EXISTS in the package (`recordVerdict`, record_chain.go:586) and is thrown away at `VerifyRecord`'s boundary (`verifyRecord` ALREADY branches on `errors.As(werr,&verdict)` and renders both branches into one untyped error). MEASURED **END TO END THROUGH THE REAL `handleProvisionIngest`**, `reopenStore` wired exactly as main.go:512, only the explicitly-SEPARATE ingestion program substituted (G2.2b): client hung up ⇒ **200 {"ingested":true}, store SWAPPED, new served record intact = YES, recordFault published, /v1/transparency 503**, with the log emitting "RECORD DOES NOT ATTEST … the BOOT-TIME verifier walked the … hash chain and its out-of-table anchor … and they do not verify" **immediately before** "provision/ingest OK". The published sentence is false in its particulars (it never read them) and its named remedy ("restore the record or re-provision the mission") points the operator at a destructive act against an undamaged mission. 🚨 **NOT A NARROW RACE** — `r.Context()` at provision_ingest.go:201 is the ONLY consultation of the client's context in the whole handler (`:83` is `exec.Command` NOT `CommandContext`; `reopenStore(path)` takes no context), so the ingest COMPLETES FULLY and the hangup is consulted only at the final step. Blast radius = recordBacked's FIVE surfaces (both audit surfaces + all three verbs), persisting **until reboot** (recordFault clears only at a cold boot or another ingest). 🚨 **WHY THE GATE MISSES IT — ⭐ AN ORACLE IS EXEMPT FROM THE RULE IT ENFORCES:** `gates/L2.2` G-L2.2j already has the cancel, deadline AND closed-store cases and names 24REC-P7, but it declares `VerifyRecord` "the ORACLE … this gate DOES NOT AUTHOR" and grades `Append` AGAINST it — so "does VerifyRecord's own error distinguish a verdict from a failure to read?" is unaskable inside it; and `attestRecord` appears in **0** gate files (package main). ⭐ A mutant deleting the sentinel check from `attestRecord` finds NOTHING TO DELETE — the absence IS the shipped state (24MUT negative-property law, 3rd appearance). FIX SHAPE (property): *the appliance publishes a record fault ONLY on a statement about the record, at EVERY detector that can publish one* — quantified over {callers of publishRecordFault, enumerated FROM THE PACKAGE} × {ways a read fails having detected nothing}; ⚠️ NOT "check for context.Canceled" (the message-match ErrRecordUnattested's doc rejects by name; passes cancel, fails deadline+closed); ⚠️ arm MUST be a MATRIX over {detector} × {verdict, plumbing} and print it; ⚠️ BEWARE THE CHEAPEST GREEN — swapping r.Context() for context.Background() greens the e2e run and leaves the whole class. CLEARED, six by execution/reading: C1 carryRecord fail-closed on both reopen paths (the wiped==cold laundering via InstallAnchorKey's genesis-before-carry does NOT fire — the failure is not silent); C2 seal write already atomic (CreateTemp→Sync→Rename→dir Sync); C3 Append's amortised prefix invalidated unconditionally before anything can fail; C4 record-before-serve (verbs.go:279-283) refuses to serve an unrecorded answer; C5 the WRITER's discrimination re-measured correct — 24REC-P8 NOT regressed; **C6 the disk-full engine-words leak MEASURED AND NOT FILED — it is already 24SPILL-P46 (A)** (checked against the row before writing; do not re-file). TRIPWIRES: **T1 EXECUTED green** (gates/seal-absence -tags gate, ok 38.404s); **T2 EXECUTED green** (G12a network-denied under -tags livegate, real sandbox-exec — ⚠️ without livegate the arm silently reports "no tests to run"); **T3 NOT re-run, 1 pass stale** (both halves closed by execution at 116; product delta since touches nothing on the retrieval/tier path — stale, not unreachable); **T4 EXECUTED green** (raw DELETE/UPDATE data/UPDATE row_hash all refused `constraint failed: record is append-only (docs/02 L2.2) (1811)`, record still attests; the DDL bypass DROP TRIGGER+DELETE is DETECTED); **T5 EXECUTED green** (5 denial shapes through the real `s.product` — absent header, empty bearer, wrong token, token-as-prefix, missing scheme — all 401 with the handler NEVER REACHED, control 200). PROBE CLASSES: availability shapes vs the record path; the two-detector differential (do they agree on what the property IS, not only what it costs); **grade the oracle**; end-to-end through the real handler; anti-vacuity in both directions incl. a genuine tamper in the same matrix; and checking the finding against OPEN-FINDINGS before writing it (which killed C6). ⚠️ **MY BLIND SPOT, NAMED: I did NOT induce a real ENOSPC or SQLITE_IOERR against the record path on a real volume** — I found this by the cancellation member of the class, the cheapest to induce, and the disk members are covered by argument from the same code path, not by measurement. **If the fix lands as a context-only guard that is exactly where it survives — the next pass should drive a real full volume at `attestRecord`, not just at `Append`.** ⚠️ Also not done: no real TCP client hangup against a listening scd (Run B cancels the request context directly — a faithful simulation, not the wire). §4b not run (no tier landed since RULING-H1-SCOPE); the ruling was **re-read from the file** and its clause (b) is what put this finding in scope rather than 24INTENT-Q6's out-of-scope bin — anchor used, not recalled; no drift in myself to report. ENVIRONMENT: `go test ./services/knowledge/` RED at HEAD = **H-b86-1**, re-confirmed in a clean /tmp copy (FAIL 275.730s) with my probe files absent; cause identified as the builder's OWN committed guards zz_p43_sealed_class_probe_test.go:403 + zz_p43_sealed_surface_probe_test.go:245, both failing with "[ReopenCorpus] no longer leak(s) … the recorded open set is STALE" — ⭐ **a guard firing correctly to report GOOD news**, i.e. 24SPILL-P47's H-b82-4 half may now be closable (reviewer's call). Re-earns H-b86-1's law: a deliberate red is indistinguishable from an accidental one, and this one has now cost two consecutive passes a baseline re-run. Nothing touched in the live repo but this entry, the OPEN-FINDINGS row and the findings file. See AUDIT-FINDINGS-2026-08-11-PROVER117.md.
2026-08-11 56fb7429 — PROVER pass 118. Delta since 9742797f = reviewer r85 (0bee665b, gates/record-fault-truth) + builder b87 (1abf1787, the 24REC-P10 fix) + its REPORT/TODO (56fb7429) — i.e. the pass audited the fix to my own pass-117 finding. Orientation `--exam-residue` rc=0 and EMPTY, with the flag verified present in scripts/mutants.sh first, so the empty output is an answer. ONE NEW FINDING: **24REC-P11 (HIGH · REVIEWER)** — ⭐⭐ **24REC-P10 FIXED "A FAILED READ MUST NOT BE PUBLISHED AS A TAMPER"; ITS DUAL — "A TAMPER MUST NOT BE PUBLISHED AS A FAILED READ" — IS NOT THE SAME PROPERTY, AND IT IS THE ONE THE ADVERSARY CHOOSES.** The gate CONTRACT §1 quantifies over a READ domain (cancel · deadline · closed store — every member chosen by the WORLD) and a RECORD domain (truncation · deletion · edit · anchor removed · anchor rewritten — every member chosen by the TAMPERER); **there is no cell for a read failure the TAMPERER chose, and it is not empty.** MEASURED, one fixture (60 envelopes, keyed anchor, InstallAnchorKey at every reopen), one actor (raw SQL on a quiescent store, box stopped — attestRecord's OWN documented actor), the only variable being WHICH CELL IS WRITTEN, and the HEAD~1 column **measured on a second working copy at 0bee665b rather than reconstructed**: control ⇒ clear/clear · forged chained row ⇒ PUBLISH/PUBLISH · DROP TRIGGER+UPDATE data ⇒ PUBLISH/PUBLISH · **UPDATE record SET time_unix_ns='not-a-number' WHERE seq=1 ⇒ PUBLISH / SILENT** · **that edit HIDDEN behind the unreadable cell ⇒ PUBLISH / SILENT** · **UPDATE record_anchor SET count='not-a-number' ⇒ PUBLISH / SILENT**. For the last two **NEITHER detector publishes** (VerifyRecord and Append both errors.Is==false), recordFault is never set, and **Query{Limit:MaxLimit} returns 60 of 60 rows err=nil, the identical set the honest control returns** — so both audit surfaces serve the whole unattestable trail 200 as fact. 🚨 **The anchor reach needs NO DDL** (append-only triggers exist only on `record`; record_anchor has none) and the 24WIRE-P1 MAC is **never consulted** because the Scan fails before the MAC is read. 🚨 **The same silent bin is reachable with NO SQL AT ALL** — 24SPILL-P38's two-byte payload — which is the builder's own H-b87-1; this finding is that the mechanism is **ADVERSARY-SELECTABLE**, a different question with a different answer, and it re-grades H-b87-1's owed decision from an operator-notification question into a tamper-evidence bypass. What the operator is TOLD is worse than nothing: engine_words.go:102 says the data was *"damaged BEFORE it was written … or a scratch that failed a write, which needs nobody at all"* — **the appliance attributes a deliberate act to nobody** (docs/00 §3). 🚨 **WHY THE GATE MISSES IT — ⭐ THE ORACLE-BY-CONSTRUCTION MOVE THAT ESCAPED G-L2.2j's EXEMPTION IS EXACTLY WHAT MAKES THE CELL UNREACHABLE:** r85 §3 made the gate's own construction the ground truth, so every fixture must be LABELLED tamper-or-read-failure, and **a fixture that is BOTH cannot be built in that scheme** — either label makes the arm assert something false. Plus: the defect is an ABSENT DOMAIN MEMBER not a wrong assertion (24SPILL-P43's law was applied to the DETECTOR axis only; r82's law says a product needs BOTH axes to be classes), and no mutant can delete an absence (24MUT negative-property law, 4th appearance). FIX SHAPE (property): *no act available to a tamperer may move a record from the PUBLISHED bin to the SILENT one*, quantified over {publishers} × {ways a read fails} × **{who chose the failure}**, third axis BY CONSTRUCTION; the builder already argued the answer (a THIRD published state — attested / tampered / cannot-be-attested) and deferred it. ⚠️ Cheapest greens named: make intCell's error a verdict (leaves the two-byte member) · publish on scan errors (reinstates 24REC-P10) · prose-match "not an integer" (rejected by the sentinel's doc by name) · any second discriminator (refused by §2). ⚠️ **The arm must contain a fixture that is BOTH, and §3's oracle cannot label it — that is the gate-design problem and the interesting half.** CLEARED, six: C1 withheldEngineWords does NOT drop the sentinel (Unwrap() error keeps the chain — **the builder's composition claim HOLDS**); C2 same for a verdict carrying engine words; C3 the record does NOT grow over the damage (Append refuses on all six — the compounding I hypothesised is ABSENT); C4 the audit surface does NOT silently truncate (60/60, identical set — worse for the finding, not better: the trail looks perfect); C5 DROP TABLE record/record_anchor still reach the VERDICT branch via Open's CREATE TABLE IF NOT EXISTS (24REC-P3 not regressed); C6 checked against OPEN-FINDINGS before writing. TRIPWIRES — **all five EXECUTED, all GREEN, nothing on a carry**: T1 ✅ gates/seal-absence -tags gate ok 52.999s · T2 ✅ TestG12a_NetworkDeniedByEnforcement under -tags 'gate livegate' · **T3 ✅ — the two-pass staleness is PAID**: retrieveKnown (verbs.go:411) re-read at HEAD builds `kept` from []knowledge.Chunk → guard.CorpusChunk{ID,Text} only (no envelope, no class, no tier reaches the known-set), zero non-test writers of .Class outside construction, plus an EXECUTED 4-class round trip 4/4 promoted=false · T4 ✅ 4/4 raw DML refused 1811, record still attests · T5 ✅ 8/8 denial shapes 401 with the handler NEVER REACHED, control 200. PROBE CLASSES: grade the fix's own claim (its composition); **the DUAL of a just-fixed property — when a fix partitions a set into {act}/{do not act}, ask WHO CHOOSES THE BIN** (this produced the finding); domain-completeness read of the CONTRACT's quantifier table rather than of its arms; differential across the fix commit on the same fixture; availability shapes against the record path; capability-floor minimisation (DDL → no DDL → no SQL); anti-vacuity in both directions (a healthy control and two genuine tampers in the same matrix); check against OPEN-FINDINGS before writing. ⚠️ **BLIND SPOTS NAMED: (1) NOT driven end-to-end through the shipped binary this pass** — classification measured at the package boundary, recordBacked's wiring READ at main.go:278; the hop from "no fault published" to "/v1/transparency 200" is one read hop on this pass (pass 117 drove the e2e for the sibling case; r85's G-RFT-c drives the real binary). **(2) H-r85-1 / H-b87-2 STILL UNPAID — no real ENOSPC or SQLITE_IOERR on a full volume at attestRecord**; I again reached the class by its cheapest member. The builder's by-construction argument is now SUPPORTED by six measured shapes but a real full volume is un-driven — **third pass carrying it**. (3) §4b not run (no tier landed since RULING-H1-SCOPE); the ruling was **re-read from the file** and its clause-(b)/24REC-arc scope boundary is what put this finding in scope rather than in 24INTENT-Q6's out-of-scope bin — anchor used, not recalled; no drift in my own summary to report. ENVIRONMENT: `go test ./services/knowledge/` still RED at HEAD = **H-b86-1 unchanged** (the two deliberate committed TestP43* guards); probes were run with -run selectors so the baseline red is not confused with a result — **third consecutive pass this has cost a disambiguation step**. H-b87-4 not re-triggered: gate packages run one at a time. Nothing touched in the live repo but this entry, the OPEN-FINDINGS row and the findings file; both /tmp working copies torn down. See AUDIT-FINDINGS-2026-08-11-PROVER118.md.
2026-08-11 4b2fdf0d — PROVER pass 119. Delta since 56fb7429 = reviewer r87 (e5de0322, 08c9ed29) + builder b88 (41e024a0, 66a6f90f — the 24REC-P11 fix) + reviewer r88 (88d3f6b1, 1fd230ec — gates/record-fault-truth accepted 11/11) + builder b89 (cfe47287, 4b2fdf0d — H-b88-1's reword); i.e. the pass audited the fix to my own pass-118 finding. Orientation `--exam-residue` rc=0 and EMPTY, with the flag verified present in scripts/mutants.sh (dispatch at :2334) FIRST, so the empty output is an answer. **THE PASS WAS LED BY BOTH BLIND SPOTS PASS 118 NAMED IN ITS OWN §2 LOG, AND BOTH ARE PAID BY EXECUTION.** ONE NEW FINDING: **24REC-P12 (MED · REVIEWER)** — ⭐⭐ **THE CENSUS THAT GRADED THE PUBLISHED SENTENCE ENUMERATED THE *PUBLISHERS* OF THE STATE; THE SENTENCE THE OPERATOR ACTUALLY READS IS COMPOSED BY A *READER* OF IT, AND NO ENUMERATION IN THE ARC REACHES THAT SITE.** `H-b88-1` says a constant in a published record-fault sentence says what the DETECTOR DID and never what it FOUND; b89 discharged it at both `detected` arguments and recorded the one it knowingly left (`H-b89-2`, publishRecordFault's shared REMEDY, deferred to 24REC-Q1 as a question about COST). **`recordBacked` (cmd/scd/main.go:296-307) is NEITHER — it READS `s.recordFault` and never calls `publishRecordFault`** — so `G-RFT-b`'s census (literally `const thePublishSite = "publishRecordFault"`, g_rft_b:46), `H-b88-1`'s ruling, b89's two-site reword, `H-b89-3`'s proposed vocabulary arm and the reviewer's owed `H-b88-2` census are ALL quantified over publishers/detectors, and none reaches the sentence the operator reads. It opens *"the appliance's append-only record DOES NOT VERIFY"* — **a FINDING claim, not a COST claim, so NOT deferrable to 24REC-Q1** — which `verifyRecord`'s OWN comment (record_chain.go:911) condemns in exactly this case, and for which 24REC-P10 renamed the package's internal prefix `record verify:`→`record read:`; `does not verify` is verbatim in H-b89-3's own forbidden-vocabulary list. ⭐ **THE FIX CORRECTED THE SENTENCE AT THE PRODUCER AND LEFT IT UNCORRECTED AT THE PUBLISHER, ONE COMPOSITION LAYER UP.** It closes *"Restore the record or re-provision the mission"* — H-b89-2's clause at a SECOND unenumerated site, **and false about the mechanism too**: recordFault clears when attestRecord next sees err==nil at a store-install seam (main.go:222), so a reboot on a re-readable store clears it with nothing restored and nothing re-provisioned. **MEASURED END TO END THROUGH THE SHIPPED BINARY** (real build, real daemon, real HTTP+token), damage on a QUIESCENT file with the box stopped, record healthy immediately before each: control ⇒ **200, 5 rows, NO log line**; DELETE MAX(seq) ⇒ 503; **`UPDATE record_anchor SET count='not-a-number'` (no DDL, no key) ⇒ 503**; **ONE BYTE on a b-tree page, NO SQL, NO ADVERSARY (RULING-H1-SCOPE (b)) ⇒ 503**. 🚨 The wrapper is **BYTE-IDENTICAL** between the real tamper and the third state, and the no-adversary 503 body carries THREE MUTUALLY CONTRADICTING ATTRIBUTIONS in one response. 🚨 **WHY THE EXAM MISSES IT — ⭐ IT DOES NOT MERELY FAIL TO GRADE THE CONSTANT, IT FREEZES THE OTHER ONE:** recordBacked's body is asserted by NOTHING in gates/ (the sole hit for the remedy phrase is g_rft_c:224, inside a FAILURE MESSAGE — prose, not an assertion) and G-RFT-d asserts only the SENTINEL BIN, never the operator's text; meanwhile the LOG headline is pinned by **FOUR accepted mutants across TWO units**, so correcting THAT rots four anchors and leaving it keeps every arm green — **while recordBacked's body costs ZERO re-anchors**, a plausible mechanical reason the reword stopped where it did. FIX SHAPE (property): *every constant composed around a published record fault must be true of every member of the published set — at every function that COMPOSES one, not only at those that PUBLISH one*, **first axis derived FROM THE READERS OF THE STATE**. ⚠️ Cheapest greens named: rewording recordBacked alone (the property is the QUANTIFIER not the site) · deferring to 24REC-Q1 (separate the FINDING clause from the REMEDY clause) · authoring H-b89-3's arm over publishRecordFault's call sites (**precisely the census that missed this**) · any grep-based "contradicts" arm. CLEARED, seven by execution: C1 **24REC-P11's FIX HOLDS** — all three cells pass 118 measured PUBLISH/SILENT are now PUBLISH/PUBLISH at BOTH detectors incl. H-b87-1's two-byte no-SQL member, genuine tamper still in the VERDICT branch; **C2 ⭐ H-r85-1/H-b87-2 PAID ON THE THIRD PASS AND IT IS A CLEAR — a REAL attached 6 MB volume driven to real ENOSPC** (5 767 168 B ballast): **ENOSPC lands at `commit`, a WRITE, so it is never marked and never published** — Append SILENT, VerifyRecord CLEAR, reopen fine, **fully self-healing when space returns**; the by-construction argument is now MEASURED not argued, and the disk members do NOT land in the third state; C3 a truncated image fails CLOSED at boot; C4 anti-vacuity BOTH directions e2e; C5 the readFailed mark is COMPLETE on the attestation path (9/9 readers marked; carryRecord+ensureKeyedGenesis are on neither exit); **C6 the two engine-words leaks I measured — `database or disk is full (13)` via Append and `(11)`+ABSOLUTE HOST PATH via knowledge.Open→log.Fatalf — are ALREADY 24SPILL-P46, NOT re-filed** (pass 117's C6 killed the same candidate); C7 checked against OPEN-FINDINGS and b89's own HOLES first, **which killed two drafts** (the log headline is H-b89-3's, the log remedy is H-b89-2's; what survived is the site NEITHER names). TRIPWIRES — four EXECUTED green, one carried one pass: **T1 ✅** gates/seal-absence -tags gate ok 54.510s · **T2 ✅** TestG12a_NetworkDeniedByEnforcement under -tags 'gate livegate' · **T3 ⚠️ structurally re-verified, execution half 1 pass stale** (retrieveKnown at verbs.go:411 builds the known-set from []knowledge.Chunk only; **zero** non-test writers of .Class outside construction; product delta touches only the record path) · **T4 ✅** 3/3 raw DML refused `record is append-only (docs/02 L2.2) (19)`, seq-1 row_hash byte-identical, and the raw INSERT (which succeeds BY DESIGN — triggers refuse UPDATE/DELETE, not INSERT) is caught by the ANCHOR, MEASURED e2e as /v1/transparency **503** · **T5 ✅** 6/6 denial shapes 401 (absent header, empty bearer, wrong token, token-as-prefix, missing scheme, Basic), control passes auth, 24SEC-1 traversal 404. PROBE CLASSES: grade the fix against its own stated domain · **the availability half by its EXPENSIVE member rather than its cheapest** (a real volume, not a cancellation) · census the MARK not the decision · **follow the state to its READER, not its writer** (this produced the finding) · end to end through the SHIPPED BINARY · differential on ONE variable with anti-vacuity in both directions · capability-floor minimisation (DDL → no DDL → no SQL → no adversary) · **ask whether the exam FREEZES what it fails to grade** (which turned a prose observation into a structural reason) · check against OPEN-FINDINGS and the builder's HOLES before writing. ⚠️ **BLIND SPOTS NAMED: (1) I did NOT induce SQLITE_BUSY on a READ** — the one no-adversary shape that WOULD land in the marked set and become a sticky five-surface refusal until reboot (busy_timeout(5000) + WAL means it needs an exclusive-lock holder >5 s; I judged it contrived and did not build it). **If 24REC-P12 lands as a reword only, that is the shape that still turns a transient lock into a permanent verdict — the next pass should drive it.** (2) The third state's composed paragraph contradicts itself on attribution (attestationOutcome says nothing about who; the 24SPILL-P38 paragraph glued after it asserts "which needs nobody at all"); that is REVIEW-r88 §4(g)'s territory and pass 118 already recorded it, so it is folded into the evidence rather than filed twice. (3) H-b88-2 untouched — that is the DETECTOR axis and the reviewer's; 24REC-P12 is the READER axis and disjoint from it. (4) §4b not run (no tier landed since RULING-H1-SCOPE); the ruling was **re-read from the file** and its clause (b) is what put the bit-rot member in scope rather than in 24INTENT-Q6's out-of-scope bin — anchor used, not recalled; **no drift in my own summary of the intent to report.** ENVIRONMENT: `go test ./services/knowledge/` still RED at HEAD = **H-b86-1 unchanged** (the two deliberate committed TestP43* guards); every probe used -run selectors so the baseline red is never confused with a result — **fourth consecutive pass this has cost a disambiguation step.** Gate packages run one at a time (-p 1, H-b87-4). Nothing touched in the live repo but this entry, the OPEN-FINDINGS row and the findings file; the /tmp/pv119 copy, the /tmp/pv119e2e* run dirs and the attached hdiutil volume were torn down. See AUDIT-FINDINGS-2026-08-11-PROVER119.md.
2026-08-11 b30625a6 — PROVER pass 120. Delta since 4b2fdf0d = reviewer r89 (e9db42c4, f3fff0b0, e9f04c15 — three re-anchored mutants + gates/record-fault-readers authored, 24REC-P12 gated) + builder b90 (78aa592c, b30625a6 — the 24REC-P12 fix); i.e. the pass audited the fix to my own pass-119 finding. Orientation `--exam-residue` rc=0 and EMPTY, with the flag verified present in scripts/mutants.sh (:19, :140) FIRST, so the empty output is an answer. **THE PASS WAS LED BY PASS 119'S OWN CONDITIONAL BLIND SPOT, AND THE CONDITION FIRED** — *"if 24REC-P12 lands as a reword only, that is the shape that still turns a transient lock into a permanent verdict"* — it did land as a reword only (one http.Error string + two comment blocks), so the shape was driven. **IT IS A CLEAR, AND THE CLEAR IS STRUCTURAL.** ONE NEW FINDING: **24REC-P13 (MED · REVIEWER)** — ⭐⭐ **THE APPLIANCE NAMES TWO REMEDIES FOR A STATE IT RETRACTS BY NEITHER OF THEM, AND THE ONE AN OPERATOR CAN ACT ON IMMEDIATELY IS DESTRUCTIVE.** ⚠️ **ORIGIN: this is b90's OWN HOLE 1, argued from the code and deferred twice; it is filed because the builder cannot file rows and b90 asked for it explicitly ("it wants its own row"). WHAT IS NEW IS THE MEASUREMENT, END TO END THROUGH THE SHIPPED BINARY, AND IT IS WORSE THAN THE ARGUMENT.** `recordFault` is cleared in exactly ONE place — attestRecord storing nil on err==nil — and attestRecord runs at exactly TWO store-install seams (main.go:563 cold boot, provision_ingest.go:201 ingest swap), so **THE STATE IS LATCHED: nothing re-asks for the life of the process.** MEASURED: real build, real daemon, real HTTP+token, run-dir seeded 5 rows through the product's own writer, record healthy immediately before, damage on a quiescent file with the box stopped: control ⇒ **200**; `UPDATE record_anchor SET count='not-a-number'` (**one statement, no DDL, no key, no adversary**) ⇒ **503** third state; **then the operator performs the FIRST named act, "Restore the record" (`UPDATE record_anchor SET count = 5`, typeof re-measured `integer|5`, record reads and attests perfectly) ⇒ STILL 503, and still 503 three seconds later**; then an act the sentence does NOT name — a plain reboot, nothing restored, nothing re-provisioned ⇒ **200**. So the act an operator can perform against a running box does nothing, and the act that does clear it (re-provision — the ingest seam genuinely re-runs attestRecord, READ from the call site, NOT driven) is **destructive against an undamaged mission** — on the member whose own sentence two clauses earlier says *"the appliance did not get far enough to have [a finding]"*. **The paragraph asserts nothing was established and then prescribes as though something was.** 🚨 **WHY THE EXAM MISSES IT — ⭐ THE UNIT THAT GRADES THIS SENTENCE HAS THE CLAUSE EXPLICITLY OUT OF SCOPE AND SAYS SO:** gates/record-fault-readers §4's vocabulary excludes *"every REMEDY word"* on purpose (COST is 24REC-Q1's), and b90 confirmed mechanically that the whole remedy sentence sits in the isolated CONSTANT SUFFIX with **zero** vocabulary hits — so defect and fix are both invisible to G-RFR-b BY CONSTRUCTION. Not a hole in that unit: a clause no unit owns. ⭐ **THE AXIS NOBODY IN THE ARC HAS GRADED IS RETRACTION** — the whole 24REC arc quantifies over how a fault is DETECTED, PUBLISHED and WORDED and not once over how it is CLEARED; 24REC-Q1 asks what a fault COSTS, this asks WHICH ACT ENDS IT, a fact about the binary that stays false whatever radius Dave picks. FIX SHAPE (property): *every act the appliance names as a remedy for a published state must be an act that actually retracts it, and it must name at least one that does* — quantified over {sites composing a remedy: recordBacked AND publishRecordFault} × {members} × {acts reaching attestRecord}, **third axis derived FROM THE WRITERS THAT CLEAR THE STATE** (as P12's was from its readers). ⚠️ Cheapest greens named: reword recordBacked alone (that leaves H-b89-2's site — the quantifier, not the site) · add "or restart the appliance" as prose (a constant asserting a mechanism nothing grades = this defect one round later) · make the third state self-clear (that is 24REC-Q1's radius AND it would let a cancelled read retire a genuine verdict, which attestRecord's default: branch refuses ON PURPOSE). ⚠️ The arm must tell an act that CLEARS from an act that is merely NAMED — a fixture that reboots, not one that greps. CLEARED, six by execution: **C1 24REC-P12's FIX IS GENUINELY DISCHARGED AT THE READER, e2e** (the 503 now opens *"has not come back attested — the detector's own sentence follows, and IT is what says WHICH"*; the false *"does not verify"* is GONE from the operator's channel); **C2 ⭐⭐ H-p119-1 (SQLITE_BUSY on a READ) PAID FIRST ATTEMPT AND IT IS A CLEAR — the transient-lock-becomes-permanent-verdict shape DOES NOT EXIST**: a neighbour holding the file under locking_mode(EXCLUSIVE) refuses this process at **knowledge.Open** (`schema …: database is locked (5) (SQLITE_BUSY)`), UPSTREAM of attestRecord, so the lock never reaches the publication decision; with the product store already open the NEIGHBOUR is the one refused; **C3 the DUAL of 119's ENOSPC clear — a REAL attached 6 MB volume at genuine ENOSPC** (ballast stopped 5 963 776 B, df 100%) — **the READ path is entirely immune**: VerifyRecord CLEAR at a cold open on the full volume, CLEAR on a store already open when it filled, CLEAR after the append, CLEAR when space returned, CLEAR on a fresh reopen — **reads need no writes, so NO disk member reaches the third state, which is the only reason P13 is MED**; **C4 G-RFR-a's headline claim MEASURED AND IT HOLDS** — a second reader composing a false constant was added to cmd/scd and the census FAILED naming and locating it (`pv120SecondReader … READS it UNGRADED`), probe removed; **C5 ReopenCorpus's destroy-on-every-exit obligation holds** (the defer covers the returns AND the unwinding exit, recover before the shred, withheldEngineWords before both); **C6 THE DEFERRED PROVER-LANE "DURABLE STAGING PATH" IS OPENED AFTER SIX PASSES AND IS A CLEAR ON THIS AXIS** — os.Rename moves only the main file so corpus.db.staging-wal can orphan, but the next ingest's ShredCorpusFile(tmpPath) covers the sidecars FAIL-CLOSED and StagingHalf's ShredStagingDir sweeps the tree at zeroize. Also checked, not filed: /v1/status makes NO health claim (it serves Registry.Status(), a per-capability Exercised/NeverFired map), so it cannot contradict recordFault, and recordBacked's decision not to wrap it is documented and deliberate. **Checked against OPEN-FINDINGS AND against b90's two HOLES before writing — which is what established P13 is HOLE 1 rather than a rediscovery, and which kept b90's HOLE 2 (G-RFR-b GREEN with the constant DELETED, ok 2.376s) OUT of my file: it is gates/, so it is the REVIEWER's, already measured and recorded.** TRIPWIRES — **ALL FIVE EXECUTED, ALL GREEN, NOTHING ON A CARRY**: **T1 ✅** gates/seal-absence -tags gate ok 41.604s · **T2 ✅** TestG12a_NetworkDeniedByEnforcement under -tags 'gate livegate' — ⚠️ **the first run's `ok … 0.429s` was NOT TRUSTED** (the exact shape of this gate's known silent "no tests to run" vacuity); re-run with -v gave `=== RUN` / `--- PASS (0.08s)`, so the arm genuinely executed · **T3 ✅ THE EXECUTION HALF IS PAID, NOT CARRIED** (4/4 tiers served the tier they were produced under) · **T4 ✅** 4/4 raw DML refused `record is append-only (docs/02 L2.2) (1811)`, record still attests · **T5 ✅ 8/8** denial shapes 401 against the live binary (absent header, bare `Authorization:`, bare `Bearer`, wrong token, token with no scheme, Basic, token+suffix, token prefix), control 200, 24SEC-1 traversal 404, /v1/status 200 tokenless = the docs/07 §2 carve-out. PROBE CLASSES: drive the blind spot the previous pass named, ON THE CONDITION IT NAMED · the DUAL of a prior CLEAR (119 did the write path, this the read path) · grade the newly-landed oracle BY ADDING THE THING IT CLAIMS TO CATCH · **follow the state to its WRITER-THAT-CLEARS, not its publisher and not its readers** (this produced the finding) · **perform the remedy the product PRINTS and re-read the surface — treat the operator's next act as part of the system under test** · open a deferred PROVER-lane item rather than re-mine the arc that produced the last three findings · capability-floor minimisation · anti-vacuity in both directions · **anti-vacuity on my own instruments** (residue flag verified present before trusting an empty result; T2 re-run with -v before trusting an `ok`) · check against OPEN-FINDINGS AND the builder's HOLES before writing. ⚠️ **BLIND SPOTS NAMED: (1) I did NOT drive the SECOND named remedy** — "re-provision the mission" reaches attestRecord at provision_ingest.go:201 and therefore clears the fault, but that is READ FROM THE CALL SITE, not driven (a real ingest needs the separate ingestion program and an embedding endpoint); the measured half is that the FIRST named act does not clear it and an UNNAMED act does. **(2) NO TRANSIENT TRIGGER FOR THE THIRD STATE WAS FOUND AND I STOPPED AFTER TWO** — lock and full volume both clear. A genuine device-level SQLITE_IOERR (a momentarily unmounted or failing volume) is the member I did NOT induce, and it is the one that would re-grade 24REC-P13 UPWARD, because it would mean a self-healing hardware blip becomes a five-surface refusal until reboot. **THE NEXT PASS SHOULD DRIVE A REAL I/O ERROR AT attestRecord — not a lock and not a full disk.** (3) H-b88-2's census arm untouched — DETECTOR axis, the reviewer's. (4) §4b not run (no tier landed since RULING-H1-SCOPE-2026-08-10); the ruling was **re-read FROM THE FILE** and its clause (b) is what put C2 and C3 in scope rather than in 24INTENT-Q6's out-of-scope bin — anchor used, not recalled; **no drift in my own summary of the intent to report.** ENVIRONMENT: `go test ./services/knowledge/` still RED at HEAD = **H-b86-1 unchanged** (the two deliberate committed TestP43* guards); every probe this pass was a standalone `main` under /tmp/pv120/cmd/ so the baseline red was never confused with a result — **fifth consecutive pass this has cost a disambiguation step.** Gate packages run one at a time (-p 1, H-b87-4). Nothing touched in the live repo but this entry, the OPEN-FINDINGS row and the findings file; /tmp/pv120 (working copy + four probe programs), /tmp/pv120run, /tmp/pv120run2, the built binaries and the attached hdiutil volume at /tmp/pv120mnt with its .dmg were all torn down. See AUDIT-FINDINGS-2026-08-11-PROVER120.md.
2026-08-11 1837becb — PROVER pass 121. Delta since b30625a6 = reviewer r90 (6a759f5c, 818b836a — six mutants, gates/record-fault-readers ACCEPTED 6/6, gates/record-fault-retraction authored gate-first) + builder (2288945b, 1837becb — the 24REC-P13 fix, 48 lines of new prose at two channels); i.e. the pass audited the fix to my own pass-120 finding. Orientation `--exam-residue` rc=0 and EMPTY, with the flag verified present in scripts/mutants.sh first, so the empty output is an answer. gates/record-fault-retraction re-executed with `-v` at HEAD: G-RTR-a and G-RTR-b BOTH GENUINELY RAN and PASS. **1 NEW FINDING: `24REC-P14` (MED, REVIEWER lane) — the appliance names `re-provision the mission` as the way back at BOTH channels and it retracts NOTHING on either member of the fault set.** DRIVEN END TO END through the shipped binary with the REAL separate ingestion program: member 1 (record unreadable) => ingest 500, surface 503; member 2 (record read and disagrees) => ingest **200 `{"ingested":true}`**, swap COMMITTED, corpus REPLACED, surface **still 503**, RECORD DOES NOT ATTEST published twice. Structural: `carryRecord` carries the record VERBATIM, so the reopen reproduces the exact state the fault was published for. The gate cannot see it because CONTRACT.md §8.1 marks the act `drivable: false` — **THE ARM GRADES A SUBSET OF THE SET ITS OWN §1 QUANTIFIES OVER, AND THE UNDRIVEN MEMBER IS THE DESTRUCTIVE ONE**; the ceiling was ENVIRONMENTAL (a resident embedder), not logical. CLEARED: restart-ALONE over a still-damaged record => 503, so the fix's one ungraded assertion is TRUE, and the daemon serves rather than dying at boot. **TRIPWIRES 5/5 EXECUTED GREEN — T3 (provenance never launders) EXECUTED and its long staleness DISCHARGED.** Own error caught pre-file: my first T3 arm was a FALSE BREAK — a substring check over the whole worthalook body matched the honest row beside the T3 one; scoped to the T3 row's own object it holds. 6 probe classes; named blind spots: no radius probing (24REC-Q1) and every measurement is on an UNSEALED store. §4b NOT re-run (no tier landed; 24REC-Q1 still un-adjudicated). See AUDIT-FINDINGS-2026-08-11-PROVER121.md.

## 2026-08-11 — PROVER PASS 123 (out-of-loop falsifier) at `94fdf001` (previous pass: 122 at `4f486f53`)

Unit accepted since pass 122: **`24REC-P14`** — reviewer `r92` (`e0492030`), builder `b93` (`c5dc61ba`),
reported `c0eb9e74`/`94fdf001`. Orientation: `--exam-residue` rc=0, no residue. Work in `/tmp/p123`.

**ONE FINDING FILED — `24REC-P16` (MED, REVIEWER lane), detail in `AUDIT-FINDINGS-2026-08-11-PROVER123.md`.**

⭐⭐ **THE LOOP DROVE THE NON-DESTRUCTIVE HOMONYM OF A DESTRUCTIVE ACT.** `gates/record-fault-destructive-route`
grades *"every destructive act NAMED must arrive"*, and its ONLY driver for *"re-provision the mission — that
discards what this mission has stored"* is `POST /v1/provision/ingest` — an endpoint whose own contract, four
lines from the handler, reads *"mutates only the STAGING corpus, never the served store"* and *"an unsealed
reopen CARRIES the record across (`carryRecord`)"*. It discards nothing by construction, so it can never
witness that act. Prover 121 drove it and labelled the run `[re-provision]`; `r92` gated the labelling; `b93`
measured it arrives on no member and deleted the clause as undrivable. **Nobody in the chain drove an act that
discards anything.**

MEASURED on the shipped binary (no `-tags gate`), real daemon/token/run-dir, one `UPDATE` on a quiescent file,
no adversary: healthy CONTROL `/v1/transparency` **200**; **member 3** (record UNREADABLE — the deleted
clause's OWN precondition) **503 → discard the mission's stored content → 200**; **member 1** (anchor moved to
99) **503 → 200**. Genuinely destructive per `docs/04` #3: record rows **5 → 0**, body `[]`, new genesis. **The
deleted sentence was TRUE in both halves; the replacement — *"THIS APPLIANCE HAS NOTHING ELSE TO OFFER … there
is no other act here that puts an unattested record right"* — is FALSE**, on both channels, and the act it
denies is the one the frozen intent designs (`docs/00` §3 *"one zeroize renders the whole workspace
unrecoverable"*, §4 *"Missions are a scope for shredding"*). ⚠️ NOT `b93`'s HOLE 3 (that scopes the FIRST
clause, which is true). ⚠️ NOT ESTABLISHED: front-door delivery — `/v1/operator/zeroize` ⇒ **501 not armed** on
an unsealed box; the means question stays `24REC-P15`, and `b93`'s commit says the sentence makes no means
claim, so the EXISTENCE claim is the one that fails.

⭐ **WHY NO ARM SEES IT:** `G-DRT-b` is a NAMING detector (*named ⇒ arrives*) and the fix discharged by CEASING
TO NAME. There is no arm for the converse — nothing checks a channel that asserts *"no such act exists"*
against an act. `114`'s law one level up: the deletion passed, and the prose written to fill the hole was
graded by nothing.

✅ **TRIPWIRES — T1 GREEN** (`seal-absence` + `artefact-attestation`, `-tags gate -p 1`, ok 52.5s/3.2s;
gate-asserted, not an independent probe) · **T2 GREEN** (`gates/L1.2`, `-tags "gate livegate" -p 1`, ok 6.0s;
⚠️ `livegate` supplied) · **T3 DISCHARGED** (pass 121, no new surface) · **T4 GREEN, EXECUTED** — 3 statement
shapes, `DELETE FROM record` ⇒ `constraint failed: record is append-only (docs/02 L2.2) (1811)` · **T5 GREEN,
EXECUTED** — 13/14 routes 401 with `/v1/status` the carve-out (matches pass 112 exactly), 7 traversal shapes
through the `tag`→path derivation ⇒ **0** `root:x`.

**CLEARED:** C1 the first clause (*"loading a fresh corpus does not end this state"* — could not falsify;
inherited, not re-driven) · C2 exam-residue · C3 the front door on an unsealed box (zeroize 501, recorded so
the next pass does not re-run it blind) · C4 the append-only guard.

**PROBE CLASSES: 5, and (1) is NEW** — (1) ⭐⭐ **THE HOMONYM PROBE: when a gate drives an act BY NAME, read the
DRIVER'S OWN CONTRACT and ask whether it does what the name says.** An arm binds a word in the product's prose
to a function in the harness, and nothing in the loop ever checks that binding. (2) ⭐ THE QUANTIFIER JUMP — a
claim measured on ONE member, asserted over ALL. (3) ⭐ THE UNIVERSAL NEGATIVE — when the product says *"there
is no act that X"*, go find one. (4) ⭐ THE DELETED-SENTENCE PROBE — when a fix discharges by DELETING text,
test whether the deleted text was TRUE. (5) tripwire re-execution.

⚠️ **ON MY OWN BLIND SPOT:** four of five classes are PROSE-AND-QUANTIFIER shaped, and so were the last three
passes. Long enough to name — I am reading the appliance's SENTENCES well and its MECHANISMS less. **The next
pass should open a mechanism-shaped family**, not another sentence: the provisioning boundary's staging volume,
`gates/record-fault-destructive-route` §8.6's unmeasured cost, or the sealed zeroize→restart route this pass
left unmeasured.

---

## Prover pass 124 — out-of-loop, MECHANISM-shaped, at `adff5eff` (2026-08-11)

**Pass 123 closed with the prover's own warning:** four of five probe classes were PROSE-AND-QUANTIFIER
shaped and had been for three passes — *"the next pass must be MECHANISM-shaped."* This pass boots the
shipped binary and damages the box three ways no adversary is needed for.

🚨 **FILED `24ZERO-P4` (HIGH) — THE APPLIANCE'S ONE CAPTURE RESPONSE IS REGISTERED AFTER EVERY REFUSAL THAT
CAN PREVENT IT, AND THE MISSION SURVIVES THOSE REFUSALS INTACT.** `/v1/operator/zeroize` is wired at
`main.go:812`, `net.Listen` at `845`, and **11 `log.Fatalf` sites precede it**. `docs/00` §3 makes this the
only wipe. MEASURED: (a) bit rot ⇒ exit 1, route gone (refusal excellent, mission unrecoverable anyway — the
CONTRAST); (b) **RAM scratch unattachable ⇒ exit 1, route gone, mission BYTE-IDENTICAL `sha256:d10db470…`
and provably recoverable — it served again when the scratch returned**, with the operator handed
`hdiutil attach ram disk: exit status 1`, a second engine's sentence nothing withholds; (c) **a 31-byte
operator pubkey kills the box one line after `store SEALED at rest`, while an ABSENT pubkey serves fine** ⇒
⭐ **THE ARTEFACT THAT ARMS THE CAPTURE RESPONSE, WHEN DAMAGED, DISARMS THE ENTIRE APPLIANCE.**

⭐ **WHY NO ARM SEES IT: A REFUSAL GATE THAT GRADES *"NOTHING SERVES"* CANNOT DISTINGUISH THE SURFACE THAT
MUST GO DOWN FROM THE SURFACE THAT MUST STAY UP.** `G-GEN-e` reduces the whole boot to
`bootOutcome{served bool}` and `repair.go:131` cites it as REQUIRING no listener — the exam certifies the
absence. `G-REST-c` fires a real signed zeroize only on a HEALTHY box. **Nothing in the tree boots a
REFUSING box and then asks it for an act** — `24REC-P15`'s law one level up: here the arm supplies the BOOT.

✅ **TRIPWIRES — T1 GREEN** (`seal-absence` + `artefact-attestation`, `-tags gate -p 1`, ok 38.3s/cached; and
INDEPENDENTLY measured this pass — the bit-rotted store refused with no unsealed fallback on the shipped
binary) · **T2 GREEN** (`gates/L1.2`, `-tags "gate livegate" -p 1`, ok 6.3s) · **T3 DISCHARGED** (pass 121,
no new surface) · **T4 GREEN, EXECUTED** — `DELETE`/`UPDATE` ⇒ `constraint failed: record is append-only
(docs/02 L2.2) (1811)`, rows unchanged 3→3 · **T5 GREEN, EXECUTED** — 13/14 routes 401 with `/v1/status` the
carve-out, 7 traversal shapes ⇒ **0** `root:`.

**CLEARED:** C1 the plaintext halves survive nothing — canary at all 3 appliance writer sites, present 3/3
before, **0 after** the refusing reboot; the boot sweeps reach them exactly as `main.go` claims (this is what
narrows `24ZERO-P4` to the key halves and the promised act) · C2 no sixth zeroize half from a full
durable-write census (`status.ledger` carries capability names only, and is inside the swept run dir) · C3 no
durable fallback for the RAM scratch · C4 exam-residue clean at orientation and after every run.

🚨 **TWO ERRORS OF MY OWN, RECORDED BECAUSE THEY ARE THE METHOD.** (1) **My first T4 run reported `DELETE FROM
record` → ACCEPTED and it was VACUOUS** — the table had 0 rows and a row trigger cannot fire over zero rows.
**A tripwire probe must assert its own precondition.** (2) **I red `gates/seal-absence` by running the shipped
binary beside it** — `SweepOrphanedScratch` is **BOX-GLOBAL**, so every `scd` boot releases every
orphaned-looking `/Volumes/sc-*` on the machine, including one a running gate is serving off. Green alone.
**Never run `scd` or any scratch-touching probe concurrently with a gate that mounts scratch volumes.**

**PROBE CLASSES: 6, and (1) and (2) are NEW** — (1) ⭐⭐ **THE REFUSAL-STATE ACT PROBE: put the box in the
state a promised act exists FOR, then ask for the act.** (2) ⭐⭐ **THE DAMAGED-VS-ABSENT ASYMMETRY PROBE: for
every optional control measure ABSENT and DAMAGED separately — where damaged is worse than absent, the
fail-closed reflex is mis-sized.** (3) ⭐ composition-by-effect canary plant. (4) ⭐ the second-engine probe.
(5) the durable-write census. (6) tripwire re-execution.

⚠️ **ON MY OWN BLIND SPOT:** the correction landed — this pass is mechanism-shaped and both new classes are
about STATE rather than TEXT. The residual: **every probe here is a BOOT-PATH probe.** The next pass should
stay mechanism-shaped and move from BOOT to RUNTIME (the compute jail's lifecycle, the ingest subprocess
boundary, the record under a live reopen).

2026-08-11 cca5bae6 — **PROVER PASS 125 (out-of-loop falsifier).** Delta audited `e712c373..cca5bae6` (4
commits): r94's review round (acceptance mutants for `record-fault-terminal-claim` and
`record-fault-destructive-route`, the `G-DRT-a` mutant replaced, the terminality vocabulary broadened) and
b95's dry pass. **No product code changed in this delta.** Toolchain go1.26.4 darwin/arm64, macOS 26.5.1,
real hardware, stock `/usr/bin/sqlite3`, resident `nomic-embed-text` — throwaway clone `/tmp/sc125`, daemons
and probes under `/tmp/p125`, live tree never dirtied, torn down. **ALL VERDICTS RUN, NOT READ.**
**1 FINDING: `24PROV-P6` (HIGH, REVIEWER, gate first).** ⭐⭐ **THE LAW: A PROGRAM RESOLVED BY A RELATIVE
PATH IS NOT AN ARTEFACT THE APPLIANCE OWNS — IT IS WHATEVER IS THERE WHEN THE PROCESS HAPPENS TO BE STANDING
SOMEWHERE.** I followed pass 124's own directive (BOOT → RUNTIME, the ingest subprocess boundary) and the
finding is not about the subprocess's content but about **how the appliance finds the program at all**.
`provision_ingest.go:82` resolves `scripts/ingest.sh` **relative to the daemon's inherited CWD**. MEASURED,
same binary and corpus, only the box configuration varied: CWD = repo root ⇒ **200 `{"ingested":true}`**;
CWD = anywhere else ⇒ **422 `/bin/bash: scripts/ingest.sh: No such file or directory`, exit 127**; argv
exactly as `bundlepath.Compose` builds it ⇒ **501 `provision not configured (no staging dir)`**. **A launchd
agent's CWD on this box is `/`** (measured with a throwaway `launchctl submit`, removed). Three
independently fatal legs on the shipped configuration — **UNARMED** (Compose passes no staging dir),
**UNFINDABLE** (`/scripts/ingest.sh`), **UNSHIPPED** (the `.app` embeds 4 executables + 2 plists; no
`scripts/`, no `ingestion/`) ⇒ **the field appliance cannot ingest a corpus and cannot perform the
destructive remedy it names to an operator with no terminal** — `24REC-P15`'s "act with no MEANS" by a
second mechanism, untouched by b95's discharge (a). Fourth, smaller: `exit 127` (the program never ran) is
reported through the same **422 fail-closed** path as a rejected corpus, and `opaque.Wrap` withholds bash's
ENOENT from the log as **mission-derived** — the rule cannot tell *"the pipeline said something about your
documents"* from *"there is no pipeline"*. Latent second-order, graded down honestly: a **different program**
planted at the same relative path was executed and its corpus taken into custody (**200**, `/v1/library`
serving `provenance:"UNITED NATIONS FIELD MANUAL 2026, page 7"` over forged text, 58 lines of the daemon's
env handed to it) — needs write access to `<cwd>/scripts/ingest.sh`, **not attempted and not claimed
reachable** under CWD `/`. ⭐ **WHY NO ARM AND NO MUTANT SEES IT:** `gates/provision`'s helper says it out
loud — *"execCommand builds an `*exec.Cmd` rooted at dir (so `go build` and the daemon resolve the repo +
scripts)"* — **the arm supplies the box configuration it is grading over** (pass 122's law, pointed at a
working directory), and a mutant edits product source; it cannot reach an argv the supervisor composes or a
CWD launchd sets. `b94`'s ungraded box-configuration axis, with a measured consequence.
✅ **TRIPWIRES — T1 GREEN** (`seal-absence` ok 37.9s + `artefact-attestation` ok 2.8s, `-tags gate -p 1`) ·
**T2 GREEN** (`gates/L1.2`, `-tags 'gate livegate' -p 1`, ok 6.3s) · **T3 UNREACHABLE-BY-SURFACE, re-measured
not assumed** — `/v1/ask` answers *"verb not yet built … blocked on H-verbs-a and the LIVE inference
binding"*, so no tier-carrying response exists to promote (last genuinely proven pass 121); ⚠️ RUN C is a
provenance question T3's wording does not cover — **T3 guards the wire, nothing guards the ORIGIN** ·
**T4 GREEN and NON-VACUOUS** — precondition asserted first (3 real rows through the store's writer,
`VerifyRecord=<nil>`), then `DELETE`/`DELETE WHERE`/`UPDATE WHERE` ⇒ each `record is append-only (docs/02
L2.2) (19)`, rows 3→3 · **T5 GREEN** — 14 routes swept unauthenticated: **13 × 401**, `/v1/status` the
carve-out; 7 traversal shapes ⇒ **0** `root:`.
**CLEARED:** `ingest.sh` is not itself CWD-sensitive (`root` from `$0`) — only the finding is broken · both
refusals are honest fail-closed (staging dir empty, library `[]`, nothing half-written) · the planted corpus
still had to satisfy the store schema (**the schema is checked, the AUTHOR is not**) · exam-residue clean at
orientation and after every run; no `/Volumes/sc-*` before or after; no gate run concurrently with a daemon.
**PROBE CLASSES: 5, and (1) is NEW** — (1) ⭐⭐ **THE CONFIGURATION-DIFFERENTIAL PROBE: run the same binary
with the same flags from a DIFFERENT WORKING DIRECTORY, and with the argv the SUPERVISOR composes rather
than the one the harness writes.** (2) ⭐ the substituted-seam probe (a different program at the sanctioned
path — does anything verify who wrote the corpus?). (3) the shipped-artefact census (what the bundle
contains vs what the running code expects beside it). (4) the refusal-attribution probe (can the status and
the log tell the operator whether the input or the appliance failed?). (5) tripwire re-execution.
⚠️ **ON MY OWN BLIND SPOT:** the BOOT→RUNTIME correction landed and class (1) is new — but note what it says
about the previous 124 passes: **every probe this project has ever run has stood the appliance in the repo
root, because that is where the prover works too.** The prover shares the harness's blind spot exactly. The
residual: the same question is unasked of **every other relative path, ambient environment variable and
inherited descriptor the daemon consumes**, and of the compute jail's lifecycle under a live re-entry, which
I did not reach.
2026-08-12 8dd859bd — **PROVER PASS 127 (out-of-loop falsifier).** Delta audited `3ee43e20..8dd859bd`: the **24REC-P17 fix** (`storeFileMustAlreadyExist`, `4a3e0fbf`, gated `G-PRF-e` r96/r97 — the fix to my OWN pass-126 finding) and the **24GROUND-P2 F1** attribution/class-upgrade arc (`78a0fb3c`,`4c3887dc`,`3f91942d`,`70a9ab44`, operator-decided Dave). `--exam-residue` present + rc 0 + empty before and after. `go1.26.4`, real `/usr/bin/sqlite3 3.51.0`, **live Ollama** (`olmo3-instruct:7b`) — ALL VERDICTS RUN, end to end through the real bound model. **2 NEW FINDINGS.** ⭐⭐ **`24GROUND-P4` (HIGH · REVIEWER):** the F1 upgrade `c.Class = string(envelope.Measured)` (`attribute.go:69`) is the FIRST-EVER promotion UP the provenance lattice, gated only by `supportsClaim` — the clause the operator acceptance rests on (`docs/00:115` *"the product VETOES — the chunk must back the claim"*). **The veto is 60% token-overlap, not a support relation.** MEASURED in isolation: negation (75%), wrong-number, wrong-entity (100%), inverted-relation ALL **PASS→measured**; the product veto caught **0 of 4**. MEASURED end to end, LIVE model: STATEMENT *"valve B opens at 300 psi"* and *"valve A does NOT open at 300 psi"* both → model replies `c1` → veto PASS → **`measured`, cited to the chunk that contradicts them** = the `docs/00:47` IMMUTABLE *"no input yields a measured, cited fabrication"*, asserted model-independent at `:105`, now violable. **WHY BLIND:** `G1.3m:102-106` checks a measured claim CARRIES a citation, never that it is TRUE (presence not truth); `G1.3m:115` measures UNDER-grounding, the OPPOSITE axis; the upgrade line has NO committed mutant (`3f91942d` owes one). INVERTS the fix's own guarantee (*"under-claims, never confabulates"*). ⭐⭐ **`24REC-P18` (MED→HIGH · REVIEWER):** the 24REC-P17 defect SURVIVES ONE STATE OVER. `storeFileMustAlreadyExist` checks `size==0` as a proxy for *"Open would mint a schema"*, but `Open`→`migrate`'s `CREATE TABLE IF NOT EXISTS` mints the whole store into ANY openable SQLite file lacking the tables. MEASURED, shipped binary: the 4096-byte file `Open`'s OWN `journal_mode(WAL)` first step leaves before `migrate` (interrupted/partial init, RULING-H1-SCOPE (b)) ⇒ *"nothing to do — attests as it stands … RESTART it"*, **EXIT 0**, and `.tables` AFTER shows the act minted the full store, `record`=0 rows = a certified gone mission. Matrix: absent/zero-byte/garbage/truncated all fall safe (1); only valid-tableless-nonzero slips (0), because it is where `Open` SUCCEEDS by creating. `G-PRF-e` blind — both cells produce ABSENT files (`os.Remove`/mistype), hitting only `ErrNotExist`; the tableless state has NO branch to mutate (pass-97 law). Distinct from the reviewer's ungraded HOLE 3 (size==0): that grades an existing guard, this is UNHANDLED. **TRIPWIRES — 4 executed, 1 defeated, 1 not-run:** T1 seal-absence `ok 46.772s` · T2 sandbox-net `--- PASS 0.09s` (`-v`, non-vacuous) · **T3 provenance-launder — the grounding-class half DEFEATED (`24GROUND-P4`)**; model-TIER half not re-driven (no router delta, last pass 125) · T4 append-only UPDATE+DELETE refused `(19)`, rows intact · **T5 no-unauth-read NOT executed** (no auth-surface delta; last proven pass 125 — flagged so staleness is visible). **§4b SELF-CHECK:** `docs/00` re-read FROM FILE (`:47,50,105,115`); my summary did not carry that the grounding CLASS was immutable until this arc — recorded: `24GROUND-P4` is the moment a load-bearing IMMUTABLE invariant acquired a dependency on a model's assertion + a lexical heuristic. Upgrade's existence is Dave's (`:115`), NOT reopened; its soundness against the clause the decision named is the gated finding. 8 probe classes incl. **falsify the code's own stated safety sentence** (`attribute.go:101` "catches an egregiously wrong assertion" — caught none) and **drive the newly-introduced UPGRADE adversarially** (the one direction the accepting gate never measures). `/tmp/p127` + `/tmp/p127probe` + two disposable `_test.go` + built `scd` torn down; live tree carries only this entry, two `OPEN-FINDINGS` rows and the findings file. See `AUDIT-FINDINGS-2026-08-12-PROVER127.md`.

2026-08-13 4dbcfde2 — **PROVER PASS 128 (out-of-loop falsifier).** Delta audited `8dd859bd..4dbcfde2`: reviewer `r98` (`3650ff46`, gated `24REC-P18` as the new unit `gates/record-fault-mintable-subject`/`G-MST`) + builder `4dbcfde2` (`storeFileMustAlreadyCarryTheRecordSchema` — the fix for my own pass-127 finding). Toolchain go1.26.4 darwin/arm64, macOS 26.5.1, `/usr/bin/sqlite3` for fixture manufacture; throwaway clone `/tmp/p128`, shipped binary (no `-tags gate`) run from a neutral CWD as `recordRepairActLine` composes it — **ALL VERDICTS RUN, NOT READ.** **1 FINDING: `24REC-P19` (MED, REVIEWER, gate first) — the `24REC-P17`/`P18` defect surviving P18's OWN FIX one further state over.** ⭐⭐ **A TABLE NAMED `record` IS NOT THE RECORD SCHEMA.** P18's guard (`record_repair.go:347`) checks only `sqlite_master … name='record'`, but its own comment names the predicate *"Open would not have to CREATE anything to adjudicate this file"* (`:127`,`:325`) and frames the gap as BINARY (`:316` *"size==0 refuses one way … this refuses the other"*). There is a THIRD way: a file that carries the `record` table and NONE of the rest. **MEASURED:** a valid 12288-byte file with ONLY the empty product `record` DDL (a partial init one `CREATE` past P18's fixture — `record` is `migrate`'s FIRST object, RULING-H1-SCOPE (b), no adversary) ⇒ `scd -repair-record-anchor` says *"nothing to do — attests as it stands … RESTART it"* **EXIT 0**, and the act's own `Open`→`migrate` MINTED `record_anchor`, `record_keyed`, `corpus_*`, both append-only triggers and `record_time` (BEFORE: `record`+`sqlite_sequence` only). The stated predicate measured FALSE; the verbatim P17 law through a file the P18 guard PASSES. **BLAST BOUNDED, MEASURED (C1):** `migrate` writes tables not anchor rows, so a guard-passing file with `record` ROWS but no anchor DECLINES exit 1 (3 canaries survive) — this hole cannot launder LOST attested rows, only cold/incomplete stores (⇒ MED). **WHY BLIND:** the finding cell manufactures the fully-tableless COMPLEMENT and asserts `!mstHasRecordTable`; no arm varies "has `record` but not the rest"; pass-97 — no branch to mutate (the fix must WIDEN). **DISTINCT** from P17 (size==0/absent), P18 (no-`record`-table subject, its complement), and the queued zero-byte HOLE 3 (`case info.Size()==0` at `:303` already refuses it — verified). **TRIPWIRES:** record append-only GREEN by RUN (direct UPDATE/DELETE refused `(19)`, rows intact); seal-fails-closed + loopback-file-read unreachable-by-prover this pass; provenance-launder already the open row `24GROUND-P4`. `/tmp/p128` + fixtures + one disposable seed program torn down; live tree carries only this entry, the `24REC-P19` `OPEN-FINDINGS` row and the findings file. See `AUDIT-FINDINGS-2026-08-13-PROVER128.md`.

2026-08-13 12e3d350 — **PROVER PASS 129 (out-of-loop falsifier).** Delta `4dbcfde2..12e3d350`: reviewer `r99` (`a4e0de8a`+`12e3d350`, ACCEPTED `24REC-P18`/`gates/record-fault-mintable-subject`/`G-MST` and wrote the owed certifying mutant). **ZERO product-code change since pass 128** (`git diff --stat 4dbcfde2..HEAD -- ':!gates' ':!*.md'` empty) — the only new surface is the mutant + acceptance docs, so §1 falsification reduces to (a) the mutant's own soundness and (b) the standing tripwires. go1.26.4 darwin/arm64, `modernc.org/sqlite`, shipped binary from a neutral CWD, throwaway clone `/tmp/p129`. **ALL VERDICTS RUN. NO NEW OPEN FINDING** (a claim about the classes run, not a certificate). ⭐ **THE ONE NEW ARTEFACT — the `g-mst-reintroduce-the-size-only-check` mutant — IS SOUND (r94: test the mutant's hypothesis first):** green-before `ok 2.623s`; apply (removes the `storeFileMustAlreadyCarryTheRecordSchema(storePath); xerr != nil` call branch → size-only fallback) → gate **RED** with the verbatim `24REC-P18` message (act says *"nothing to do — attests … RESTART it"* EXIT 0 over the tableless file it minted); reverts clean (call-count 1); anchored on the call form unique to the site, the precise inverse of the fix, not rot-prone (no product change ⇒ no rot event, consistent with r99's `--verify-applies` 0-rot). **`24REC-P19` re-measured PRESENT but ALREADY FILED (pass 128, OPEN) — NOT re-filed:** `storeFileMustAlreadyCarryTheRecordSchema` (`record_repair.go:347`) still checks only `name='record'`; any file with a `record` table passes and `Open`→`migrate` mints the rest. Checked for a NEW distinct state between P19 (record-present) and `G-MST` (fully-tableless) — none outside P19's already-measured bounded blast (`record`-rows-no-anchor DECLINES exit 1). **TRIPWIRES — 3 re-executed GREEN, T3 split, T5 flagged stale:** T1 seal-fails-closed `seal-absence ok 55.876s`+`artefact-attestation ok 2.804s` · T2 sandbox-net-deny `L1.2` livegate `ok 5.103s` non-vacuous · **T4 record append-only GREEN by run** — 5 seeded rows through the product writer, `VerifyRecord=<nil>`, then DELETE / DELETE WHERE / UPDATE data / UPDATE id ALL refused `record is append-only (docs/02 L2.2) (1811)`, rows 5→5 · **T3 provenance-launder:** grounding half = OPEN `24GROUND-P4` (`attribute.go` unchanged since pass 127, not re-driven), wire half UNREACHABLE-BY-SURFACE re-measured (`/v1/ask` still *"verb not yet built"* `cmd/scd/main.go:976`; last wire proof pass 121; ORIGIN gap stands) · **T5 no-unauth-read NOT executed** (server not stood up; no auth-surface product delta since last genuine proof pass 125 — flagged so staleness is visible). **§4b (light, no tier landed since pass 127's deep pass):** `G-MST` CONTRACT §1 cites `docs/00 §3` (*"the system reports its own truth"*) — a product INVARIANT, not another CONTRACT; a recovery act that mints the store it adjudicates as attesting violates it directly. No drift candidate. 4 probe classes: mutant-soundness re-derivation · state-axis exhaustion (P19↔G-MST) · tripwire re-execution · intent justification-chain check. BLIND-SPOT NOTE: thin delta (mutant+docs) ⇒ low finding-rate EXPECTED, not evidence of soundness; T5 now 2 passes without execution (verified unchanged by diff not run). `/tmp/p129` + 2 disposable probes torn down; live tree carries only this entry and the findings file. `OPEN-FINDINGS.md` unchanged. See `AUDIT-FINDINGS-2026-08-13-PROVER129.md`.

2026-08-13 8c70644d — **PROVER PASS 130 (out-of-loop falsifier).** Delta `12e3d350..8c70644d`: builder `e03fb916` (`24REC-P19` fix — `storeFileMustAlreadyCarryTheRecordSchema` rewritten to ask the CLASS) + r100 gate `G-PSC` + REPORT. **The delta is the fix to my OWN pass-128 finding, so §1 reduces to: is the fix sound and does it over-refuse real stores — MEASURED.** go1.26.4 darwin/arm64, `modernc.org/sqlite`, throwaway clone `/tmp/p130`, in-package harness torn down; residue clean, live tree untouched. **NO NEW OPEN FINDING (a claim about the classes run, not a certificate).** ⭐ **THE FIX IS SOUND, AND A NAME-SET IS NOT A PROXY HERE:** `Open`==`sql.Open`+`migrate`, and `migrate` is `CREATE … IF NOT EXISTS` keyed BY NAME, so "would Open create an object" IS exactly "is a `want` name absent from `have`" — the guard's granularity matches Open's minting granularity to the name. `want` is read by RUNNING the product's own `migrate()` on a private `:memory:` DB (`completeStoreObjectNames`); the minimal `&Store{db}` reference migrates identically to a full `Open` (migrate reads only `s.db`). **MEASURED (P1, the empirical core):** `want` (in-memory) and `have` (real cold disk `Open`, via the guard's own `mode=rw` reader) are IDENTICAL 13-object sets **including all four FTS5 shadow tables** (`corpus_fts_{data,idx,docsize,config}`) ⇒ no asymmetry, no false-refusal, no name a real store carries that `want` omits. **P2:** a POPULATED store (corpus_chunk + corpus_fts written) is still exactly 13 ⇒ the guard does not false-refuse a live in-use faulted store (scope (b)). **P3:** my P19 file (record table only) is now REFUSED naming all 12 missing objects; the full act mints nothing, `Acted=false`. **P4:** dropping a single trigger (`record_no_delete`) is caught by name at single-object resolution. Definition-blindness (name-present-wrong-definition) reasoned OUT of this guard's axis (IF-NOT-EXISTS leaves it alone ⇒ Open mints nothing ⇒ adversarial-DDL / VerifyRecord's concern, and RULING-H1 no-adversary). **TRIPWIRES — 3 re-executed BY RUN:** T4 record append-only GREEN (5 rows via `Store.Append`, 4 direct DML tampers refused `(1811)`, rows 5→5, attests throughout) · T1 seal-fails-closed `gates/seal-absence ok 45.939s` · T2 sandbox-net-deny `L1.2` livegate `TestG12a_NetworkDeniedByEnforcement PASS 0.09s` non-vacuous · T3 SPLIT (grounding = OPEN `24GROUND-P4`, `attribute.go` untouched; wire UNREACHABLE-BY-SURFACE, last proof pass 121) · **T5 no-unauth-read NOT EXECUTED — now 3 passes without a run** (no auth-surface delta since pass 125; verified unchanged by diff not run — flagged so staleness is visible). **§4b (light, no tier landed since pass 127):** `docs/00` re-read FROM FILE; the fix serves §3 "reports its own truth" + the recovery-surface reading of :47 (no measured cited fabrication); `G-PSC` reaches a product invariant via the record-fault family, no drift candidate; my own intent summary matched the file (the P17→P18→P19 arc = an act must not create the artefact it adjudicates). BLIND-SPOT NOTE: thin delta (one fix commit closing my own finding) ⇒ low finding-rate EXPECTED, not evidence of universal soundness. 6 probe classes: object-set symmetry (want-vs-real-disk, cold+populated) · finding regression re-measure · single-object-missing granularity · definition-blindness axis · tripwire re-execution · intent justification-chain. `/tmp/p130` + probes torn down; `OPEN-FINDINGS.md` unchanged. See `AUDIT-FINDINGS-2026-08-13-PROVER130.md`.

2026-08-13 9cf23b7d — **PROVER PASS 131 (out-of-loop falsifier).** Delta `8c70644d..9cf23b7d`: reviewer `r101` (`9cf23b7d`) ACCEPTED `24REC-P19`/`gates/record-fault-partial-schema`/`G-PSC` and wrote the owed re-narrow mutant. **ZERO product-code change** (`git diff --stat 8c70644d..HEAD -- '*.go'` empty) — pass 130 already deep-audited the guard sound (13-object want/have incl. FTS5 shadows, cold+populated, no false-refuse), so §1 reduces to (a) the one new artefact's soundness and (b) the standing tripwires. go1.26.4 darwin/arm64, `modernc.org/sqlite`, `just 1.55.1`, codesign identity + `/usr/bin/sandbox-exec` present, throwaway clone `/tmp/p131` torn down. **ALL VERDICTS RUN. NO NEW OPEN FINDING** (a claim about classes run, not a certificate). **(a) THE r101 MUTANT IS SOUND BY RUN** (r94: test the mutant first): green-before `ok 2.563s`; apply `g-psc-renarrow-the-reference-to-the-record-table` (reference set → the one-element `{"record":{}}` literal, anchored on `completeStoreObjectNames`'s return, not the call branch, not a comment) → **RED**, and the failure is the verbatim `24REC-P19` laundering (act says *"nothing to do — attests as it stands … RESTART it"* over the partial-schema store `Open`→`migrate` minted). Surgical: G-MST's fully-tableless subject stays refused ⇒ the two units are distinct. ⚠️ **VACUOUS-PASS TRAP RE-OBSERVED:** `-run TestGPsc…` prints `ok [no tests to run]` — the test is `TestGPSC_ATableNamedRecordIsNotTheRecordSchema` (upper PSC); a mistyped `-run` is a silent vacuous green. **(b) ALL FIVE TRIPWIRES RE-PROVEN BY EXECUTION — T5 STALENESS CURED.** Ran the full `just tripwire` recipe GREEN (deterministic subset, every line printed its OBSERVED count). **T5 no-unauthenticated-file-read GREEN BY RUN (1/1 EXECUTED)** — flagged NOT-RUN for passes 125→130, executed this pass (`TestGStoreI_TraversalTagFailsClosed`); extended the template to the live 14-route loopback surface — all `/v1/*` product routes are token-gated (`s.product`→`s.tokenOK`), content readers (`handleLibrary`/`handleTransparency`) resolve via internal store queries not client paths, the only client-string→path is `provision/ingest`'s `corpus_dir` (token-gated write, not a read-back). **T4 record append-only GREEN BY RUN** (surface + EFFECT + tamper-EVIDENT DDL 5/5). **T1 seal-fails-closed GREEN BY RUN** (EPHEMERAL twins `TestG_L23[abcd]_` codesigned + ran 4/4; persistent custody/wrap/loader + zeroize-plaintext green). **T2 sandbox-denies-network GREEN BY LIVE ENFORCEMENT** (`livegate TestG12a` PASS 0.08s, non-vacuous: positive control reachable direct `:31`, `generousLimits()` not zero-`Limits{}` `:48`, fails if listener reached `:57`). **T3 provenance-launder:** wire GREEN (`TestG12g`), **tier LIVE GREEN this pass** (`livegate TestG13e_MlxLabelledSwapStillRefused` PASS 1.59s, executed not skipped); ORIGIN half stays OPEN `24GROUND-P4` (`attribute.go` untouched since pass 127 — the tripwire guards the WIRE, nothing guards the provenance ORIGIN). **§4b (light, no tier landed since pass 127):** `docs/00` re-read FROM FILE; the delta adds no capability, the P17→P18→P19 arc is one law (an act must not create the artefact it adjudicates) narrowed three states along one axis = correction TOWARD intent; no drift; my intent summary matched the file; the *"recover"*-scope Q stays DAVE'S (recorded r96), not re-filed. 4 probe classes: product-change delta · new-artefact soundness by run · loopback request→resource-derivation sweep · tripwire re-execution (incl. 2 LIVE). BLIND-SPOT NOTE: one reviewer-acceptance commit, zero product change ⇒ low finding-rate EXPECTED, not evidence of soundness; the pass's distinctive value is executing T5 after 3 not-run passes and re-proving all five tripwires + both supported LIVE ones in one round. `/tmp/p131` torn down; `OPEN-FINDINGS.md` unchanged (Status is Dave's). See `AUDIT-FINDINGS-2026-08-13-PROVER131.md`.

2026-08-13 011b5805 — **PROVER PASS 132 (out-of-loop falsifier).** Delta `9cf23b7d..011b5805`: reviewer `r102` (`e6a3de55`, gated `24GROUND-P4` as `gates/grounding-support`/`G-SUP`) + builder `d0995275` (`api/grounding.ChunkBacksClaim`, the entailment veto — the fix for my OWN pass-127 finding) + REPORT `011b5805`. go1.26.4 darwin/arm64, `modernc.org/sqlite`, `just 1.55.1`, codesign identity present; throwaway clone `/tmp/p132` torn down; live tree carries only this entry, one `OPEN-FINDINGS` row and the findings file. **ALL VERDICTS RUN.** **1 FINDING: `24GROUND-P9` (HIGH, REVIEWER, gate first) — the pass-127 fix surviving its OWN acceptance one axis over.** ⭐⭐ **A PARAGRAPH IS NOT ONE FACT.** `ChunkBacksClaim`'s three "necessary conditions" (`support.go:46-60` coverage over a token SET, `:62-68` polarity over whole-chunk parity, `:70-80` order over a bigram SET) all AGGREGATE OVER THE WHOLE CHUNK, and the shipped chunker (`ingestion/ingest.py:84-97`, `_chunk`) splits on blank-line PARAGRAPH boundaries ⇒ a chunk is multi-sentence. So a claim recombining two facts of one paragraph passes all three. **MEASURED vs the shipped function:** chunk `"Valve A opens at 300 psi. Valve B opens at 500 psi."` + claim `"Valve A opens at 500 psi."` → **`true`** (A opens at 300 — `500` and the bigram `(opens,500)` bridge in from B's sentence); the reverse, and a 3-fact reactor/pump/coolant recombine, likewise `true`; each ⇒ `attribute.go:68-69` ships `class="measured"` cited to the chunk that CONTRADICTS it = `docs/00:47` IMMUTABLE violated, NO adversary, an ordinary small-model cross-fact slip. ⭐ **SECOND VECTOR, same root:** `"Valve A will open … Valve B will not open …"` + claim `"Valve A will not open …"` → **`true`** — the `not` about B satisfies the negation's whole-chunk parity. **WHY THE GATE + ITS MUTANT MISS IT:** every `G-SUP` fixture chunk is a SINGLE fact (6/6 GREEN at HEAD, RUN), over which the three conditions ARE sufficient; the gate SAMPLES the sentence-count axis at n=1, the finding lives at n≥2; the `return true` certifying mutant only flips the six single-fact rows and never exercises a multi-fact chunk (census-vs-sample, prover 112). **DISTINCT** from closed `24GROUND-P2` (UNDER-grounding) and from pass-127 `24GROUND-P4` (the 0.6-overlap veto on SINGLE-fact contradictions, now closed) — this is the fix INCOMPLETE over the multi-fact paragraph the product actually ships. **FIX SHAPE (property):** decide support PER FACT — the claim must be entailed by a SINGLE sentence/clause, not a bag pooled across the paragraph; gate a two-sentence chunk + a cross-fact claim → `false`, plus a borrowed-polarity arm → `false`, keep a single-sentence control `true`; certifying mutant reverts per-sentence scoping to whole-chunk aggregation. The `ungrounded→measured` upgrade's EXISTENCE stays Dave's (`:115`), not reopened. **CLEARED:** C1 single-fact contradictions (G-SUP-a..d green), C2 over-refusal floor (honest control `true`), C3 exact-token/single-char-label repairs hold, C4 wiring (`supportsClaim` deleted, upgrade gated on the seam alone). **TRIPWIRES — ALL FIVE BY RUN, 2 LIVE:** T1 seal-fails-closed GREEN (ephemeral twins codesigned 4/4 + persistent + zeroize-plaintext 6/6) · T2 sandbox-denies-network GREEN BY LIVE ENFORCEMENT (`livegate TestG12a` ok 0.297s, non-vacuous) · **T3 provenance-never-launders: WIRE green (`TestG12g`) + TIER LIVE green (`livegate TestG13e` ok 1.906s, executed) — the ORIGIN half is THIS finding + the standing `24GROUND-P4`; the tripwire guards the WIRE, nothing guards the grounding ORIGIN, and this pass measured that origin laundering over the ordinary corpus paragraph** · T4 record append-only GREEN (surface+EFFECT+tamper-evident DDL, reopen-carry) · T5 no-unauth-read GREEN (`TestGStoreI_TraversalTagFailsClosed` 1/1). **§4b (light, grounding tier landed so run not skip):** `docs/00` re-read FROM FILE; the `ChunkBacksClaim` fix SERVES intent (a correction TOWARD `:47`/`:50`, overlap→entailment) and is INCOMPLETE not drifted — no drift candidate, no OPERATOR row; my intent summary matched the file; the *"is a sound air-gapped veto reachable at all"* Q stays DAVE'S. 7 probe classes: multi-fact recombination · cross-fact polarity borrow · fixture-axis exhaustion · chunk-shape reachability · over-refusal floor · tripwire re-execution (2 LIVE) · intent justification-chain. BLIND-SPOT NOTE: a fat delta (156-line new veto closing my own P127) yielding a HIGH one axis over is the EXPECTED shape when a fix lands on the invariant a prior pass measured; the distinctive value is RUNNING the recombination against the shipped function (READ would have taken the three "necessary conditions" at face value; RUN showed necessary-not-sufficient over the paragraph the product ships) and re-proving all five tripwires incl. both supported LIVE ones. `/tmp/p132` torn down; live tree carries this entry, the `24GROUND-P9` `OPEN-FINDINGS` row (Status is Dave's) and the findings file. See `AUDIT-FINDINGS-2026-08-13-PROVER132.md`.

2026-08-13 55d69167 — **PROVER PASS 133 (out-of-loop falsifier).** Delta `011b5805..55d69167`: reviewer `r103` (`cbebf0b9`, gated `24GROUND-P9` as `gates/grounding-support-per-fact`/`G-SPF` + accepted `G-SUP`) + builder `c08b8f1c` (`ChunkBacksClaim` decides support PER FACT — the fix for my OWN pass-132 finding) + builder REPORT `55d69167` (routes an "H1 clause-granularity hole" to the operator lane). go1.26.4 darwin/arm64, `modernc.org/sqlite`, `just 1.55.1`, codesign identity `(DUQ6HW6GK5)` present; throwaway clone `/tmp/p133` torn down; live tree carries only this entry, one `OPEN-FINDINGS` row and the findings file. **ALL VERDICTS RUN.** **1 FINDING: `24GROUND-P10` (HIGH, REVIEWER, gate first) — the pass-132 fix INCOMPLETE one granularity finer.** ⭐⭐ **A SENTENCE IS NOT ONE FACT.** The P9 fix scopes support to a sentence by splitting on `.`/`!`/`?` (`support.go:63` `splitSentences`), but a COMPOUND sentence is one segment stating several facts and the splitter never divides `and`/`;`/`,`/`but` ⇒ the identical cross-fact recombination P9 measured across sentences is fully alive across the CLAUSES of one sentence. **MEASURED vs the shipped function:** chunk `"Valve A opens at 300 psi and valve B opens at 500 psi."` + claim `"Valve A opens at 500 psi."` (A opens at **300**) → **`true`**; `;`-joined, `,`-joined, reverse, and a 3-fact reactor/pump/coolant recombine likewise `true`; each ⇒ `attribute.go:68-69` ships `class="measured"` cited to the chunk that CONTRADICTS it = `docs/00:47` IMMUTABLE violated, NO adversary, an ordinary small-model cross-clause slip over a chunk shape MORE common than P9's. ⭐ **SECOND VECTOR, same root:** `"Valve A will open but valve B will not open."` + claim `"Valve A will not open."` → **`true`** — the `not` about B satisfies the whole-segment negation parity. **CONTROLS RUN CORRECT:** cross-SENTENCE P9 recombination now REFUSED (`false`); genuine single facts stay `true` — the fix's real progress confirmed, the defect precisely the sub-sentence boundary it did not cross. **WHY THE GATE + ITS MUTANT MISS IT:** every `G-SPF` fixture chunk is PERIOD-delimited (`g_spf…_test.go:46,56,65,72,80,89`); the gate samples the boundary axis at exactly the delimiter `splitSentences` handles, the finding lives at the `and`/`;`/`,` boundary it does not; the owed whole-chunk-revert mutant produces the SAME output as HEAD on a compound-sentence input (HEAD already keeps it one segment) so it can only flip the period-delimited arms (census-vs-sample, prover 112; pass-97 no-branch-to-mutate — the fix must WIDEN the splitter). **DISTINCT** from closed `24GROUND-P2` (under-grounding), `24GROUND-P4` (0.6-overlap single-fact), and `24GROUND-P9` (cross-sentence, now refused). Builder DISCLOSED the mechanism (REPORT §HOLES H1) but routed only the operator-feasibility half; no OPEN row + no gate existed for the gateable defect — this pass MEASURES it (RUN not READ), adds the semicolon/comma/borrowed-polarity vectors the report did not enumerate, and files the gateable half so a gate-first reviewer has a finding to gate against. **FIX SHAPE (property):** decide support per CLAUSE; gate a compound-sentence chunk + cross-clause claim → `false`, `;`/`,` variants → `false`, borrowed-polarity clause arm → `false`, single-clause control → `true`; certifying mutant reverts per-clause scoping to period-only split. The `ungrounded→measured` upgrade's EXISTENCE + how fine a splitter can go air-gapped stays Dave's (`:115`), not reopened. **CLEARED:** C1 cross-sentence P9 refused, C2 over-refusal floor, C3 G-SPF/G-SUP green at HEAD, C4 decimal `47.3` not split. **TRIPWIRES — ALL FIVE BY RUN, 2 LIVE:** T1 seal-fails-closed GREEN (ephemeral twins codesigned 4/4 `TestG_L23a..d` + deterministic seal-absence subset) · T2 sandbox-denies-network GREEN BY LIVE ENFORCEMENT (`livegate TestG12a` ok 0.294s, non-vacuous) · **T3 provenance-never-launders: WIRE green + TIER LIVE green (`livegate TestG13e` ok 1.904s, executed) — the ORIGIN half is THIS finding + standing `24GROUND-P4`; the tripwire guards the WIRE and the TIER, nothing guards the grounding ORIGIN, and this pass measured that origin laundering over an ordinary COMPOUND sentence** · T4 record append-only GREEN (`gates/L2.2` ok 0.284s) · T5 no-unauth-read GREEN (`TestGStoreI_TraversalTagFailsClosed` ok 4.942s). **§4b (grounding tier landed so run not skip):** `docs/00` re-read FROM FILE (`:44-52`,`:105-118`); the `ChunkBacksClaim` fix SERVES intent (a correction TOWARD `:47`/`:50`, per-paragraph→per-sentence) and is INCOMPLETE not drifted — no drift candidate, no OPERATOR row; my intent summary matched the file (P4→P9→P10 = one law narrowed along the granularity axis: overlap→per-paragraph→per-sentence→owed per-clause). 7 probe classes: cross-clause recombination · cross-clause polarity borrow · boundary-axis exhaustion (`.!?` yes; `and`/`;`/`,`/`but` no; decimal not) · fix-progress verification (P9 case now refused) · over-refusal floor · tripwire re-execution (2 LIVE) · intent justification-chain. BLIND-SPOT NOTE: a fat delta (54-line new veto layer closing my own P9) yielding a HIGH one granularity over is the EXPECTED shape when a fix lands on the invariant a prior pass measured but stops one boundary short of the corpus's real fact granularity; the distinctive value is RUNNING the recombination against the shipped `splitSentences` (READ would have taken "splits into sentences" at face value; RUN showed sentences are compound) and re-proving all five tripwires incl. both supported LIVE ones. `/tmp/p133` + one disposable probe test torn down; live tree carries this entry, the `24GROUND-P10` `OPEN-FINDINGS` row (Status is Dave's) and the findings file. See `AUDIT-FINDINGS-2026-08-13-PROVER133.md`.

2026-08-13 854d4200 — **PROVER PASS 137 (out-of-loop falsifier).** Delta `437ae01c..854d4200`: reviewer `r106` (`f3cfadbd`, gated `24PROV-P6` as `gates/provision-owns-its-ingestor`/`G-POI`, RED-by-run config differential) + builder `5b1f5a4e`/`854d4200` (embedded the ingestion seam into `scd` — the fix for my OWN pass-125 finding). go, `just`, Ollama resident embedder present (livegate ran); throwaway clone `/tmp/prov-audit` at HEAD; live tree carries only this entry, one `OPEN-FINDINGS` row and the findings file. **ALL VERDICTS RUN.** **1 FINDING: `24PROV-P7` (MED, REVIEWER, gate first) — the `24PROV-P6` arc's own law surviving the accepted fix one seam over.** ⭐⭐ **THE APPLIANCE NOW OWNS ITS SCRIPT AND ITS PACKAGE, NOT ITS INTERPRETER.** `G-POI` embedded `scripts/ingest.sh` + `ingestion/*.py` into `scd` and extracts per-ingest; VERIFIED sound this pass (`G-POI` ok 4.702s; owed revert-to-relative mutant → `TestGPOIa` FAIL 422/0-chunks green-before, `TestGPOIb` GREEN; the `*.py` embed reads no absent data file — grep over `ingestion/*.py` = stdlib+intra-package only; `G-POI-a` ingested through the resident embedder from a NEUTRAL CWD; `ingest.sh` root-resolves from absolute `$0` so it is CWD-independent once extracted). But `ingest.sh:27` still resolves the INTERPRETER by `${SCD_PYTHON:-python3}` — a PATH lookup, the SAME class of ambient/unpinned environment the CWD was — and the appliance's committed config pins neither PATH nor `SCD_PYTHON` for the daemon (measured: `com.superconductor.superd.plist` `EnvironmentVariables` = only SUPERD_TICK/HYST; `Anchors.swift:43-44` `launchctl setenv` = only SUPERD_RUN_DIR/SUPERD_TARGET_CMD). **MEASURED (RUN, extracted seam):** (A) `env -i PATH=/usr/bin:/bin … ingest.sh` → `wrote 1 chunk(s)` exit 0; (B) coreutils present, `python3` absent from PATH, `SCD_PYTHON` unset → `exec: python3: not found` **exit 127**; (C) `SCD_PYTHON=/usr/bin/python3` on the stripped PATH → exit 0. 127 → 422 fail-closed with the reason in the HTTP response (legible in UI = the mitigation, MED not HIGH). **REACH:** a field box whose launchd-domain PATH lacks a working `python3` and where `SCD_PYTHON` is not injected (Homebrew-only python off the default PATH; or no-CLT where `/usr/bin/python3` is the stub that exits non-zero non-interactively and `docs/00 §5` gives no terminal for the CLT prompt) — provision bricks with no operator remedy = the arc's exact operator-trust failure (`docs/00 §1`+§5) via the interpreter. **WHY THE GATE + ITS MUTANT MISS IT:** `G-POI` varies ONLY `cmd.Dir` (CWD), holding PATH constant at the tester's python-bearing PATH — no arm exercises the interpreter axis; a source mutant cannot reach the launchd-domain PATH (pass 122/125's law) — the composition *launchd PATH → `${SCD_PYTHON:-python3}` → interpreter* is graded by nobody, exactly `G-POI`'s structure on the PATH axis. **DISTINCT** from the three `24PROV-P6` legs: ≠ UNFINDABLE (script — fixed), ≠ UNARMED (`Compose` no staging dir → 501), ≠ UNSHIPPED (`.app` embed — moot once the seam is in the binary). A FOURTH leg. **FIX SHAPE (property):** (P1) `Anchors.swift` injects `SCD_PYTHON` (the box's provisioned interpreter) into the launchd domain (packaging half, spans beyond the Go harness like UNARMED); (P2) provision preflights the interpreter and refuses with a remedy-naming message before spawning, not a raw 127. Gate arm mirrors `G-POI` on the interpreter axis (minimal PATH, no `SCD_PYTHON` ⇒ resolve-via-config OR remedy-naming refusal, not bare 127; control PATH ⇒ ingests); certifying mutant drops the pin/preflight → the minimal-PATH arm reds. **CLEARED:** `*.py` embed complete (RUN); extracted-script CWD-independence (absolute `$0`); `G-POI` sound + mutant bites (RUN); the interpreter dependency itself is design-sanctioned (`docs/05 §2`/A05) — only its UNPINNED resolution is the gap. **TRIPWIRES — deterministic subset GREEN BY RUN** (`just tripwire`): T4 record append-only (surface+EFFECT), T5 no-unauth-read (`TestGStoreI`), deterministic grounding; **LIVE unreachable-by-prover:** T1 SE seal (last M5 2026-07-26), T2 sandbox-denies-network (`G12a`), T3 tier-launder (`G13e`) — the grounding-launder direction of `docs/00:47` is the known-open `24GROUND-P4/P9/P10` arc, not a silent regression. No tripwire regressed; `G-POI` touches no tripwire target. **§4b:** `docs/00` re-read FROM FILE — self-check: my intent summary matched the file, no prover drift. `G-POI`/the embed reaches `docs/00 §1`+§5 DIRECTLY (a box that cannot find its own provisioner with no terminal to fix it is what §1/§5 forbid); the new `package superconductor` is minimal scaffolding justified by §1, NOT loop-introduced accretion — no drift candidate, no OPERATOR row. The `24PROV-P7` finding is ALIGNED with intent (arc property partially delivered), not drift. 6 probe classes: seam-one-over data-file dependency (CLEARED) · gate soundness + owed-mutant-bites (RUN) · extracted-script CWD-independence (CLEARED) · interpreter/PATH resolution differential (NEW → finding) · committed-config pinning read (→ finding) · intent justification-chain to `docs/00`. LATENT NOTE (not filed, needs a future code change): `//go:embed ingestion/*.py` is a top-level glob — a future `ingestion/<subpkg>/*.py` would be silently un-embedded, greening repo-root-driven gates while the field extract raises ImportError. BLIND-SPOT NOTE: a single build-green delta closing my own pass-125 finding yielding a MED one seam over is the EXPECTED shape when a fix delivers most-but-not-all of a multi-dependency property; the distinctive value is RUNNING the interpreter resolution under three PATH configs (READ would have taken "the appliance owns its ingestor" at face value; RUN showed it owns 2 of 3 dependencies) and confirming the fix + its owed mutant by execution. `/tmp/prov-audit` + `/tmp/poi2`/`/tmp/hasutil` probes torn down; live tree carries this entry, the `24PROV-P7` `OPEN-FINDINGS` row (Status is Dave's) and the findings file. See `AUDIT-FINDINGS-2026-08-13-PROVER137.md`.
2026-08-13 2a07f2d6 — **PROVER PASS 138 (out-of-loop falsifier).** Delta `854d4200..2a07f2d6`: reviewer **r107** ACCEPTING `24PROV-P6`/`G-POI` (`gates/provision-owns-its-ingestor`) — `1da6e5f0` (owed revert-to-relative mutant) + `2a07f2d6` (control-arm covering mutant). **The delta is GATES-ONLY — zero product change** (the embed fix `5b1f5a4e` landed pre-137 and was audited there, finding `24PROV-P7` filed on its interpreter/PATH residual). go1.26.4 darwin/arm64, `modernc.org/sqlite`, `just 1.55.1`, `/usr/bin/sqlite3 3.51.0`, resident Ollama (`nomic-embed-text` + `olmo3-instruct:7b`), codesign identity `Apple Development … (DUQ6HW6GK5)` present (my `grep Developer` first read 0 — the identity is an *Apple Development* cert not *Developer ID*; corrected, T1 IS reachable). Throwaway clone `/tmp/poi-audit` torn down; live tree carries only this entry and the findings file. **ALL VERDICTS RUN. NO NEW FINDING.** §1 collapses to owed-mutant soundness: **baseline GREEN at HEAD** (`TestGPOIa` ingested **8 chunks from a NEUTRAL CWD** through nomic-embed — the embed works; `TestGPOIb` green; `ok 4.721s`); **`--apply-live` both RED green-before**; ⭐ **the a-mutant bites for the RIGHT reason (prover check, not a re-read of r107's transcript):** hand-applied it — diff exactly **-1/+1** reverting `filepath.Join(ingestorRoot,"scripts","ingest.sh")`→`filepath.Join("scripts","ingest.sh")` (the shipped 24PROV-P6 line), finding arm reds **422/0-chunks** (the exact script-not-found mechanism), and the **control G-POI-b STAYS GREEN under it** — the configuration differential holds live, the RED is the CWD and nothing else. The b-mutant (force `extractBundledIngestor` error → 500) makes the control a **live 200-assertion**, closing the `--verify-coverage` "control that cannot fail" hole; ⭐ the two mutants together fence **BOTH halves of the fix** (a = appliance-relative RESOLUTION, b = the EXTRACTION mechanism). No rot: each mutant guards -1/+1 + preserves the frozen neighbours (g-prov-a spawn, 24SPILL-P14 endpoint handoff, 24STAGE-P2's three shreds, `ExtractIngestor`). The next axis I'd probe — the interpreter/PATH lookup `${SCD_PYTHON:-python3}` — is ALREADY my pass-137 `24PROV-P7` (MED, REVIEWER, OPEN), recorded by r107 as its next queue item; **NOT re-filed.** **TRIPWIRES — ALL FIVE GREEN BY RUN** (stronger than pass 137's T1/T2/T3-unreachable): T1 seal-fails-closed (ephemeral codesigned twins **4/4** `TestG_L23[abcd]_` + persistent custody/wrap/loader subset, via `just tripwire`) · T2 sandbox-denies-network GREEN **BY LIVE ENFORCEMENT** (`TestG12a` `ok 0.291s`) · T3 provenance-never-launders WIRE green (`TestG12g`) + **TIER LIVE green** (`TestG13e` `ok 2.097s`) — the grounding-ORIGIN half stays the known-open `24GROUND-P4/P9/P10` arc, not a silent regress · T4 record append-only GREEN (surface+EFFECT+tamper-DDL+reopen-carry) · T5 no-unauth-read GREEN (`TestGStoreI_TraversalTagFailsClosed` 1/1). **§4b:** `docs/00` re-read FROM FILE (§1 `:10-20`, §5 `:92`) — self-check: my intent summary matched the file, no prover drift; `G-POI` reaches §1 (*box provisions itself*)+§5 (*no terminal, ever*) DIRECTLY, the acceptance adds only honest gate-teeth (no capability), no drift candidate, no OPERATOR row. 8 probe classes: owed-mutant soundness · right-reason verification · config-differential integrity · coverage completeness · over-application/rot · tripwire re-execution (2 LIVE + codesigned T1) · duplicate-finding guard · intent justification-chain. BLIND-SPOT NOTE: a gates-only acceptance yielding NO new finding is the honest shape — the product change was audited one pass earlier and an acceptance adding only certifying mutants has no new surface to falsify; the distinctive value is RUNNING the two mutants to confirm right-reason bite (READ would have trusted the `--apply-live` transcript) and re-proving all five tripwires incl. the two LIVE ones + the codesigned twins pass 137 could not reach. No OPEN-FINDINGS row (Status is Dave's — there is nothing to file). See `AUDIT-FINDINGS-2026-08-13-PROVER138.md`.
2026-08-13 6eb321ed — **PROVER PASS 139 (out-of-loop falsifier).** Delta `2a07f2d6..6eb321ed`: builder `6eb321ed` built the `24PROV-P7` **P2 half** — a preflight in `cmd/scd/provision_ingest.go:145-156` that runs `${SCD_PYTHON:-python3} -c pass` before spawning the ingestor and refuses **500 naming `SCD_PYTHON`** if it fails (P1, the `Anchors.swift` launchd pin, disclosed not built). go1.26.4 darwin/arm64, `modernc.org/sqlite`, resident Ollama (`nomic-embed-text`), `/opt/homebrew/bin/python3` — **this box is itself a Homebrew-python box**; codesign identity `Apple Development … (DUQ6HW6GK5)` present. Throwaway copy `/tmp/scd-prover` (git-archive of HEAD) + `/tmp/lookpath-probe` torn down; live tree carries only this entry, one `OPEN-FINDINGS` row and the findings file. **ALL VERDICTS RUN.** **1 FINDING: `24PROV-P8` (LOW, REVIEWER, gate first) — a soundness defect INSIDE the P2 fix.** ⭐⭐ **THE PREFLIGHT ADDED TO FIX `24PROV-P7` READS ITS INTERPRETER FROM A DIFFERENT ENVIRONMENT SOURCE THAN THE CHILD IT GUARDS.** The preflight's comment (`:138-139`) asserts it resolves the interpreter "EXACTLY as ingest.sh:27 does … against the same PATH the child inherits via cmd.Env". **MEASURED FALSE (RUN, standalone Go probe):** `exec.Command("python3",…)` (`:149`) resolves the bare name via `LookPath` against the daemon's AMBIENT `PATH` at construction — ambient PATH stripped of python + `cmd.Env` PATH carrying python → probe **FAILED** (`exec: "python3": executable file not found in $PATH`), proving `probe.Env=cmd.Env` (`:150`) does NOT redirect resolution; and `:145` reads `SCD_PYTHON` from ambient `os.Getenv`, while the child (`ingest.sh:27`) reads it from `cmd.Env`. Two physical sources for one logical value. **NO CURRENT EFFECT:** `childEnv` (`:117-123`) copies `os.Environ()` verbatim (minus the two OLLAMA vars), so `cmd.Env` PATH/`SCD_PYTHON` == ambient and preflight ≡ child by coincidence — **G-POT is green because of the coincidence, not because the comment is true.** **REACH — LOW/latent, the one feature away:** this finding's OWN unbuilt `24PROV-P7` **P1** half breaks the coincidence IF built at the Go seam by injecting `SCD_PYTHON`/`PATH` into `childEnv` (the natural Swift-avoiding implementation) — then `cmd.Env` carries a working interpreter the ambient env lacks, the child ingests, and the preflight (reading ambient) REFUSES 500: a false-closed brick on a box P1 just fixed, delivered by the preflight added to prevent exactly that. **The PRESCRIBED P1 (`Anchors.swift launchctl setenv` → daemon ambient) does NOT trigger it — stated so the grade is honest.** **WHY THE GATE + ITS MUTANT MISS IT (`docs/06 §0`):** G-POT boots the daemon with `cmd.Env = env` (gate `:127`) so the daemon's AMBIENT env IS `cmd.Env` in EVERY arm, by construction — the gate can never make ambient ≠ `cmd.Env`, so it cannot distinguish "preflight reads ambient" from "reads `cmd.Env`" (identical value both arms); the certifying mutant tests the preflight's PRESENCE, not WHICH SOURCE it consults. The gate observes the effect where the two sources coincide; source identity is the axis it holds fixed — `24PROV-P7`'s own blind-spot shape one level in. **DISTINCT from `24PROV-P7`:** P7 = the interpreter is unpinned; P8 = the P2 preflight built to fix P7 is an unfaithful proxy for the spawn it guards (wrong source of truth) + a measured-false justifying comment (`24SRES-P2`/`24RET-P1`/`24BUNDLE-P2` "comment asserts what the code lacks" class). **FIX SHAPE (property):** the preflight must select its interpreter from the SAME source the child uses — `cmd.Env` — read `SCD_PYTHON` out of `cmd.Env` (not `os.Getenv`) and resolve a bare `python3` against `cmd.Env`'s PATH explicitly (explicit `LookPath` over that PATH, or resolve to absolute + set `probe.Path`), so preflight ≡ spawn by construction whatever `childEnv` later contains; correct the `:138-139` comment. **Gate arm (the differential G-POT cannot express):** boot so the daemon's AMBIENT interpreter-config differs from `cmd.Env`'s (inject a working `SCD_PYTHON`/PATH into `childEnv` while stripping ambient) ⇒ assert the preflight does NOT false-refuse; control ambient==`cmd.Env` ⇒ unchanged; certifying mutant reverts the preflight to read `os.Getenv`/ambient ⇒ the differential arm reds. **CLEARED (all RUN or reasoned+run-anchored):** C1 preflight mutant sound — removed the block, `TestGPOTa` reds **422/0-chunks** with raw `line 32: exec: python3: not found` (no `SCD_PYTHON`), green-before → the fix has teeth; C2 no false-refuse from `-c pass` (⊂ any working invocation; live control `TestGPOTb` ingests through the resident embedder `ok 1.50s`); C3 no spill on the refusal (body carries only the interpreter name + `LookPath`/exit text — not mission-derived; refuses AFTER the `:76` prior-plaintext shred and BEFORE any writer, cleanup deferred); C4 relative-`SCD_PYTHON` CWD divergence (contrived misconfig, folded into the same fix); C5 no-CLT `/usr/bin/python3` stub **UNREACHABLE-BY-PROVER** (CLT installed on this box). **TRIPWIRES — ALL FIVE GREEN BY RUN, 2 LIVE:** T1 seal-fails-closed (`just tripwire` deterministic subset incl. ephemeral codesigned twins `TestG_L23[abcd]_` **4/4** + persistent custody/wrap/loader + zeroize-plaintext 6/6) · T2 sandbox-denies-network **LIVE BY ENFORCEMENT** (`TestG12a` `ok 0.287s`) · T3 provenance-never-launders WIRE green (`TestG12g`) + **TIER LIVE** (`TestG13e` `ok 2.247s`) — grounding-ORIGIN half stays the known-open `24GROUND-P4/P9/P10` arc · T4 record append-only GREEN (surface+EFFECT+tamper-DDL 5/5+reopen-carry) · T5 no-unauth-read GREEN (`TestGStoreI_TraversalTagFailsClosed` 1/1). **Regression (builder's claim, RUN):** `G-POI` livegate `ok 3.375s`, `provision-reopen` `ok 0.222s`, `provision` wiring LIVE `TestGProvA ok 1.891s`, both G-POT arms `ok 3.997s` — no regression. **§4b:** `docs/00` re-read FROM FILE (§1 `:10-21`, §5 `:92`, §6 `:107-108`) — self-check: my intent summary matched the file, no prover drift; the P2 preflight SERVES `docs/00 §5` (127→422 raw error becomes a 500 naming an actionable knob), a faithful execution of the prescribed P2 shape, NOT accretion — no drift candidate, no OPERATOR row. One intent tension named-but-not-new: the "named remedy" (`set SCD_PYTHON … re-provision`) is not performable by a terminal-less operator — that IS the unbuilt **P1**, disclosed by the builder and still tracked in the `24PROV-P7` OPEN row, so the actual field remedy is not lost. 7 probe classes: preflight mutant soundness · **interpreter-resolution source-of-truth differential (NEW → finding, MEASURED via standalone Go probe)** · false-refuse floor · refusal-path spill · relative-`SCD_PYTHON` CWD divergence · tripwire re-execution (5/5, 2 LIVE + codesigned T1) · intent justification-chain. BLIND-SPOT NOTE: a single build-green delta delivering a prescribed P2 fix yielding only a LOW one level in is the honest shape — the distinctive value was NOT reading the comment at face value (it claims `cmd.Env` resolution; a RUN showed Go resolves the bare name against ambient PATH), a coincidence-only equivalence today that the finding's own P1 half is positioned to break and the config-differential gate is structurally unable to see. `/tmp/scd-prover` + `/tmp/lookpath-probe` torn down; live tree carries this entry, the `24PROV-P8` `OPEN-FINDINGS` row (Status is Dave's) and the findings file. See `AUDIT-FINDINGS-2026-08-13-PROVER139.md`.

2026-08-13 dc52a37c — **PROVER PASS 140 (out-of-loop falsifier).** Delta `5a1120e5..dc52a37c`: Dave `2edf0564` (docs-only — `24GROUND-Q1` RESOLVED, (b)-redirect the support veto to MEANING-AWARE) + builder `4bf3ef2f` (the `24PROV-P8` fix, remedy 2 — the discharge of my OWN pass-139 finding: preflight resolves the interpreter from `cmd.Env` not the ambient env, to an ABSOLUTE path used on both sides; new `cmd/scd/interp.go`) + reviewer `r109` `dc52a37c` (ACCEPTS `24PROV-P7`/`G-POT`, gated over the P8-fixed code). go1.26.4 darwin/arm64, `modernc.org/sqlite`, `just 1.55.1`, resident Ollama (`nomic-embed-text`), LIVE mlx weights present; screen LOCKED this pass (SEP won't issue a key → ephemeral seal twins unreachable). Throwaway copy `/tmp/scd-prover` + `/tmp/dupenv.go` torn down; live tree carries only this entry and the findings file. **ALL VERDICTS RUN. NO NEW FINDING.** §1 reduces to: is the P8 fix (discharge of my own finding) sound, and does the accepted gate have teeth against the FIXED code? Both answered by execution. **THE P8 FIX IS SOUND — the "one source of truth" invariant is REAL, not coincidental:** ⭐⭐ **the child runs the EXACT absolute interpreter the probe validated** — the fix resolves once from `cmd.Env` to an absolute path, pins `SCD_PYTHON=<abs>` (last entry) for the child, and `ingest.sh:27/32` execs it directly (never PATH-searches again); **MEASURED** the one residual (bash's choice among duplicate `SCD_PYTHON`) with a Go-constructed duplicate env exactly as the product builds `cmd.Env` — first=bare `python3`→dir A, last=abs→dir B, macOS `/bin/bash` `${SCD_PYTHON:-python3}` ran **`RAN=B`**, the pinned abs — so pass-139's coincidence is now a construction. Unit tests GREEN (`TestEnvValue_LastWins`, `TestLookPathIn_*`: resolves against the GIVEN PATH, empty child PATH FAILS = no ambient fallback, absolute used directly, non-exec rejected; `ok cmd/scd 0.398s`); the no-CLT stub is caught by `probe.Run` not merely `LookPath` (`executableFile` checks only the mode bit; the RUN catches the shim — stub itself UNREACHABLE-BY-PROVER, CLT installed here); `ingest.sh` uses `${python}` consistently, `exec`s it directly, no `uv sync`/no downstream PATH re-resolution (READ full script); interpreter is env-supplied (launchd domain) not request-supplied, `corpus_dir` validated, `#nosec` justified. **THE ACCEPTED GATE HAS TEETH AGAINST THE FIXED CODE — MEASURED:** `G-POT` both arms GREEN on the same binary (`TestGPOTa` legible refusal 500 NAMING `SCD_PYTHON` via the NEW P8 path — body `"python3" not found in the child PATH`; `TestGPOTb` control ingests through the resident embedder; `ok 3.614s`); hand-applied the r109 owed mutant `g-pot-a-drop-the-interpreter-preflight` (removed the resolve+probe block, `-1322` bytes) → `TestGPOTa` **FAILS 422/0-chunks** with the raw `ingest.sh: line 32: exec: python3: not found` (NOT naming `SCD_PYTHON`), GREEN-before → the acceptance is honest, teeth confirmed against the P8-fixed code, right-reason bite. The builder's owed divergent-env livegate+mutant for the handler's `cmd.Env` resolution is acknowledged as owed to the loop lane — NOT re-filed. **TRIPWIRES — 4 GREEN BY RUN, T1 partial (SEP unreachable this pass):** T1 seal-fails-closed — shipped persistent family GREEN (`TestG_L23j/m/n/p_`, zeroize-plaintext `TestGPT[abcdef]_` 6/6 via `just tripwire`); **ephemeral SEP twins `TestG_L23[abcd]_` UNREACHABLE-THIS-ROUND** (screen LOCKED, 1 ran/3 skipped — a SKIP is NOT a pass; last genuine 4/4 codesigned proof pass 138) · T2 sandbox-denies-network **LIVE BY ENFORCEMENT** (`TestG12a` `ok 0.293s`) · T3 provenance-never-launders WIRE green (`TestG12g`) + **TIER LIVE** (`TestG13e` `ok 1.920s`, mlx executed) — the grounding-ORIGIN half (`docs/00:47`) is the known `24GROUND` arc, now REDIRECTED to a meaning-aware veto by Dave's Q1 (P10/G-SPC retired), not a silent regress · T4 record append-only GREEN (surface `TestG22a` + EFFECT `TestG22g` + tamper-DDL 5/5 + reopen-carry unsealed+sealed) · T5 no-unauth-read GREEN (`TestGStoreI_TraversalTagFailsClosed` 1/1 + `TestG12j` read-contained; full 14-route 401 sweep not re-run, the traversal template is green). **§4b (a design pivot landed → run not skip):** `docs/00` re-read FROM FILE (`:41-52`, `:107-116`) — self-check: my compressed summary of the grounding arc matched the file (P4→P9→P10 = one law down the granularity axis, two walls coupled through the same bigram signal, cannot reach `:47`), **no prover drift.** The `24GROUND-Q1` (b)-redirect (decision line 116) is **intent-CONVERGENT, not drift**: routes `ChunkBacksClaim` off lexical onto a meaning-aware entailment veto BECAUSE the lexical axis provably cannot reach `:47`, reuses `docs/01 §1`'s efficient-specialists portfolio + the attribution-turn model-asserts/product-vetoes shape (no new resident capability), keeps the F1 upgrade, holds `G-SUP`/`G-SPF` as the bar; consistent with `:42` (structural not prompt) and `:50` (the veto only downgrades, never launders). Operator-decided by Dave — no drift candidate, no OPERATOR row. 8 probe classes: P8 discharge-soundness · **probe-vs-child interpreter identity (MEASURED, bash duplicate-env last-wins)** · downstream re-resolution (cleared) · acceptance-mutant right-reason bite (RUN) · gate non-vacuousness by run · request-derived-value/`#nosec` trace · tripwire re-execution (5, 2 LIVE, T1-ephemeral SEP-unreachable) · intent justification-chain. BLIND-SPOT NOTE: a delta that discharges MY OWN pass-139 finding + a gates-only acceptance of its home unit + a docs-only operator decision has the honest shape NO NEW FINDING; the distinctive value was NOT trusting the fix's "one source of truth" comment — a RUN of macOS bash duplicate-env resolution proved the invariant real (last-wins picks the pinned abs), and a hand-run of the acceptance mutant proved teeth against the FIXED code. No `OPEN-FINDINGS` row (nothing to file; Status is Dave's). See `AUDIT-FINDINGS-2026-08-13-PROVER140.md`.

2026-08-13 93917af7 — **PROVER PASS 141 (out-of-loop falsifier).** HEAD `93917af7` is a REPORT-COMPLETION over the idle loop; product UNCHANGED since `dc52a37c` (reviewer r109), which pass 140 (`ec63a856`) already verified NO NEW FINDING. **So this is an IDLE-HEAD pass: §1 has no delta to falsify; the value is the two things §1 cannot supply — (a) re-execute the §3 tripwires (regress silently, not tied to acceptance), (b) run a probe class prior passes did NOT.** go1.26.4 darwin/arm64, `just 1.55.1`, Ollama models resident on disk, codesign identity present, screen LOCKED (`CGSSessionScreenIsLocked=True`, measured via `ioreg`→plist). Throwaway copy `/tmp/scd-prover141` + `/tmp/lp141/*` torn down; live tree carries this entry, the findings file and the `OPEN-FINDINGS` row. **ALL VERDICTS RUN. 1 NEW FINDING: `24SBOX-P3` (LOW), REVIEWER lane, gate first.** **§0 SELF-CHECK (prover-drift caught mid-pass):** my first framing was "docs say the sandbox binary is pinned, code LookPaths it — a docs-vs-code mismatch"; that was WRONG — `docs/01:508-510` "OS pinning" = pinning the OS VERSION so a deprecated `sandbox-exec` keeps EXISTING on a fixed macOS, NOT path-pinning as an integrity control. Corrected before it reached the finding; the finding stands on the resolution asymmetry + fail-open, not the false crutch (PROMPT-PROVE §4b — the prover noticing its own compression). **THE NEW-CLASS PROBE — inherited-environment census (the standing residual of the `24PROV-P6/P7/P8` arc, pass-125's blind-spot note "the same config-differential question is unasked of every other relative path/ambient env var/inherited descriptor the daemon consumes"):** enumerated every `os.Getenv`/`Environ`, `exec.Command`/`LookPath`, `Getwd`/`Chdir` in `services`+`cmd`+`api`, traced each to pinned-vs-ambient resolution. **`24SBOX-P3`: the appliance pins its interpreter but resolves its JAIL BINARY from ambient PATH.** `services/sandbox/sandbox.go:79` `const interpreter="/usr/bin/python3"` is a pinned absolute, exec-verified (`:117` Stat + `:120` resolveInterpreter, refuses on doubt); but `:113` `exec.LookPath("sandbox-exec")` resolves the CONTAINMENT binary (the sole T2 network-denial enforcement) against AMBIENT PATH. `NewRunner` (`:114-116`) fails closed on ABSENCE only, not WRONG BINARY, and NOTHING re-verifies the resolved path (grep `services/sandbox`+`cmd` for `restricted`/`IsAbs`/`==/usr/bin/sandbox-exec`/`Stat(sandboxExec)`: none). Production caller `cmd/scd/compute_prod.go:96`. **MEASURED (RUN, standalone Go probe replicating LookPath):** default PATH → `/usr/bin/sandbox-exec` err=nil (`ls -ldO` `flags: restricted,compressed`, `codesign` Identifier `com.apple.sandbox-exec` = genuine SIP binary — **NO live defect today, latent**); poisoned PATH `/tmp/evil:/usr/bin:/bin` → `/tmp/evil/sandbox-exec` **err=nil** — so `NewRunner` binds the shadow with NO refusal and `:286` `exec.Command(r.sandboxExec,…)` execs it as the jail; a shadow ignoring `-f profilePath` runs `job.py` un-contained → network OPEN + store writable, the exact state `NewRunner`'s doc says can never occur silently. **This FAILS OPEN on the T2 tripwire binary** (where `24PROV-P7/P8` fail closed+legible) — the one axis that could argue LOW→MED, left to Dave; graded LOW because reachability is env-supplied (PATH, not request) and there is no live effect at default PATH (matching `24PROV-P8`'s latent/env profile). **The tell is the asymmetry, not a hypothetical attacker:** inside ONE constructor the author pinned the LESS security-critical artefact and left the MORE critical one to ambient PATH; near-free fix removes a fail-open. **WHY THE GATE + MUTANT MISS IT:** `gates/L1.2` takes `r.sandboxExec` as THE sandbox and proves containment GIVEN the real Seatbelt runs (`TestG12a` GREEN by run, 0.298s), no arm on the resolution axis; a source mutant cannot reach the daemon's ambient PATH (pass-122/125 law — the composition *launchd PATH→LookPath→jail* graded by nobody). **DISTINCT:** ≠ `24SBOX-P1` (read-scope of what the REAL jail allows); ≠ `24SBOX-P2` (build-tag/evidence defect). This is WHICH binary becomes the jail — upstream of both. **FIX SHAPE (property):** the appliance owns its jail binary as it owns its interpreter — pin to `/usr/bin/sandbox-exec` (or LookPath then REFUSE unless the result is that absolute path + carries the SIP `restricted` flag); absence OR substitution = refusal. Gate arm: config-differential (decoy `sandbox-exec` prepended on PATH ⇒ `NewRunner` REFUSES; control ⇒ constructs + real jail denies network; assert on resolved-path/refusal, deterministic); certifying mutant: revert to bare LookPath ⇒ decoy arm reds green-before. **TRIPWIRES — 4 GREEN BY RUN + T5 FULLER THAN 140, T1-ephemeral SEP UNREACHABLE (3-pass staleness surfaced):** T1 seal-fails-closed — persistent-custody family GREEN (`just tripwire` det subset: record-tamper-DDL 5/5, reopen-carry unsealed+sealed); **ephemeral SEP twins `TestG_L23[abcd]_` UNREACHABLE (screen LOCKED, SEP won't issue a key) — last genuine 4/4 codesigned proof pass 138; now 3 CONSECUTIVE passes stale (138 live → 140 locked → 141 locked). SURFACED FOR DAVE per §3: the ephemeral-seal tripwire needs a periodic human-present, screen-UNLOCKED codesigned run; a load-bearing property no automated pass can see is itself the §3-named finding.** T2 sandbox-denies-network **LIVE BY ENFORCEMENT** (`TestG12a` `ok 0.298s`) — the very property `24SBOX-P3` falsifies at the resolution step. T3 provenance-never-launders WIRE (`TestG12g` `ok 0.223s`) + **TIER LIVE** (`TestG13e` mlx `ok 1.926s`); ORIGIN half = the `24GROUND` arc, redirected to a meaning-aware veto by Dave's Q1 (P10/G-SPC retired), tracked. T4 record append-only GREEN (surface `TestG22a` + EFFECT `TestG22g` + tamper-DDL 5/5 + reopen-carry). T5 no-unauth-read GREEN — **fuller than pass 140:** traversal `TestGStoreI_TraversalTagFailsClosed` (`ok STORE 0.204s`) PLUS the auth/loopback surface 140 skipped — `TestGWireA_AuthFailsClosed`+`TestGWireC_LoopbackOnly` (`ok wire 7.171s`), `TestGVerbsA_AuthFailsClosed` (`ok verbs 9.289s`), `TestGL5b_AppFacingSurfaceIsLoopbackOnly` (`ok L5 3.510s`). **§4b (light — 140 ran it full over the same unchanged HEAD):** `docs/00` re-read FROM FILE; my summary matched it (the §0 self-check is the one place it had drifted, corrected in-pass); `24SBOX-P3` is intent-CONVERGENT (pinning the jail binary serves `docs/00`'s fail-closed compute invariant — the design's own rule under-applied, NOT loop-introduced), no OPERATOR row. **5 PROBE CLASSES:** inherited-environment/process-spawn census (NEW this arc) · security-control-resolution asymmetry (interpreter pinned vs jail LookPath'd, MEASURED) · LookPath substitution under poisoned PATH (MEASURED + SIP `restricted` confirmation) · post-resolution-verification audit (none, RUN static exhaustive) · tripwire re-execution (T2/T3-tier LIVE, T5 fuller, T1-ephemeral unreachable). **BLIND-SPOT NOTE:** an idle-HEAD pass earns its keep only by re-proving the tripwires (done — caught the 3-pass ephemeral-seal staleness) and a probe class no prior pass ran (the census — found the jail-binary asymmetry the `24PROV` arc's own law predicts one seam over, on a MORE load-bearing artefact than any ingest path). Honest residual: the `hdiutil`/`diskutil` PATH-resolved privileged spawns in `services/knowledge/*_darwin.go` are **UNRUN, not cleared** — same class, for the next census pass. See `AUDIT-FINDINGS-2026-08-13-PROVER141.md`.
2026-08-13 9a7ab781 — **PROVER PASS 142 (out-of-loop falsifier).** Delta `dcafb00f..9a7ab781`: reviewer `r111` (`f39f12a6`, gated `24SBOX-P3` as `gates/sandbox-owns-its-jail-binary`/`G-SJB`) + builder `e0747e0b` (pinned the compute jail binary `sandbox-exec` absolute — the fix to prover pass 141's OWN finding). `go1.26.4`, real `/usr/bin/sandbox-exec` (SIP restricted) + `/usr/bin/python3` + `/bin/ps`; throwaway clone `/tmp/sbox-audit` at HEAD; live tree carries only this entry, one `OPEN-FINDINGS` row and the findings file. **ALL VERDICTS RUN.** **1 FINDING: `24SBOX-P4` (LOW, REVIEWER, gate first) — the same PATH-substitution class the fix just closed, surviving one seam over IN THE SAME FILE.** ⭐⭐ **THE FIX PINNED THE JAIL BINARY BUT LEFT `ps` — THE RSS/OOM WATCHDOG'S OWN BARE-NAME EXEC (`sandbox.go:593`, `exec.Command("ps", …)`) — RESOLVED OFF THE AMBIENT DAEMON PATH, AND IT TOO FAILS OPEN.** MEASURED (standalone Go probe replicating `:593` verbatim): control PATH → genuine `/bin/ps`, true process table; poisoned PATH (`/tmp/psprobe:/usr/bin:/bin`, a writable dir prepended — the unpinned-launchd-PATH premise of the P3 arc) → decoy ran: `err=<nil>`, `output="99999 4"`, `DECOY_FIRED=ATTACKER-CODE-RAN-AS-dave`. TWO silent failures at once — (1) arbitrary code AS THE DAEMON (worse than P3's model-code-un-contained), (2) the decoy's bogus pgid → `rssKB` sums to 0 → **OOM watchdog never fires, `MaxRSSKB` nullified** (compounds `23L12-F1`); fires on EVERY 100ms compute poll unconditionally. ⭐ Pass 141's OWN process-spawn census MISSED it (its cleared/unrun list names interpreter/superd/`hdiutil`/`diskutil` but not the `ps` in the very file it audited). ⭐ Fix-holds bite-check RECORDED CLEARED: `G-SJB-a`/`G-SJB-b` PASS (the `sandbox-exec` pin is genuinely sound). **TRIPWIRES:** T2 (sandbox denies network by enforcement) GREEN BY RUN — `G-SJB` + `gates/L1.2` `TestG12a/b/j` **ok 2.665s**; the finding is a T2-adjacent gap on the RSS half, not a network breach. T1 seal unreachable-by-prover (SE, last proven pass 138). T3/T4/T5 not re-run (delta confined to `services/sandbox`; last green pass 141). §4b: intent-CONVERGENT, no OPERATOR row. Detail: `AUDIT-FINDINGS-2026-08-13-PROVER142.md`.
2026-08-13 7854915d — **PROVER PASS 143 (out-of-loop falsifier).** Delta `dd750050..7854915d`: reviewer `r112` (`049c3d34`, gated `24SBOX-P4` as `gates/sandbox-owns-its-watchdog-tool`/`G-SWT` + accepted `24SBOX-P3`/`G-SJB`) + builder `35e33c86`/`7854915d` (pinned the RSS/OOM watchdog's `ps` to `/bin/ps` — the fix for my OWN pass-142 finding). go1.26.4 + `just` present; livegate ran; throwaway clone `/tmp/prover143-tree` at HEAD; live tree carries only this entry, one `OPEN-FINDINGS` row and `AUDIT-FINDINGS-2026-08-13-PROVER143.md`. **ALL VERDICTS RUN.** `24SBOX-P4` fix VERIFIED SOUND (`rssKB` reads `psBinary` absolute, `NewRunner` `os.Stat` guard; load-bearing site is `rssKB`, PATH now irrelevant). **1 FINDING: `24SWEEP-P4` (LOW, REVIEWER, gate first) — the `24SBOX-P3`/`P4` fail-open PATH-substitution class surviving TWO seams over into `services/knowledge`, on the crypto-shred plaintext-survival control.** ⭐⭐ **THE BOOT SWEEP AND RAM-SCRATCH CREATION RESOLVE `hdiutil`/`diskutil` OFF THE AMBIENT PATH** — six bare-name `#nosec G204` spawns (`scratch_sweep_darwin.go:123/184/242`, `ramscratch_darwin.go:27/39/40/45`) while `services/sandbox` now pins every fixed OS tool it uses. **MEASURED (RUN):** (A) standalone Go — BARE `exec.Command("hdiutil","info")` bound a decoy on PATH (`resolved=…/decoy/hdiutil err=<nil>`), PINNED `/usr/bin/hdiutil` ran the genuine SIP tool regardless; (B) end-to-end through the REAL exported `knowledge.SweepOrphanedScratch()` under a decoy PATH (`go test ok 0.418s`) → decoy `hdiutil info` bound, empty device list, `ramBackedDevices()` enumerated ZERO orphans, sweep returned `detached=[] errs=[]` — a reported-CLEAN boot sweep while a poisoned tool ran; any predecessor `ram://` scratch invisible ⇒ prior mission's decrypted plaintext survives, remountable unprivileged (the `24SWEEP-P2` ratchet via substitution). **THE CENSUS'S OWN BLIND SPOT:** pass 141 AND pass 142 both listed these `hdiutil`/`diskutil` spawns as "UNRUN, NOT cleared" — two passes named the class, neither ran it; this pass ran the deferred probe class. DISTINCT from the recorded launchd-PATH-pin HOLE (there the unpinned PATH no longer matters because Go uses absolute paths; here it is LOAD-BEARING). Reachability LOW (same latent precondition as P3/P4). Fix: pin `hdiutil`→`/usr/bin/hdiutil`, `diskutil`→`/usr/sbin/diskutil` absolute + `os.Stat` fail-closed, exactly as `jailBinary`/`psBinary`. §4b: intent-CONVERGENT (under-applies `docs/00` §3 crypto-shred); no OPERATOR row. **TRIPWIRES:** sandbox-denies-network GREEN by RUN (`TestG12a` ok 0.301s); deterministic subset (`just tripwire`) GREEN; seal/zeroize-runtime unreachable-by-prover (SE hardware, last proven pass 138) — NOTE it spawns `hdiutil`, the tool this finding names; provenance-tier last proven pass 142. Detail: `AUDIT-FINDINGS-2026-08-13-PROVER143.md`.
2026-08-13 b35f70d4 — **PROVER PASS 144 (out-of-loop falsifier).** Delta `adc6dd98..b35f70d4` = exactly ONE commit, reviewer `r113` (`b35f70d4`, "gates: reviewer pass (round 5)"). **GATES-ONLY** — `git diff --name-only | grep '\.go$' | grep -v '^gates/'` EMPTY; the commit ACCEPTS `24SBOX-P4`/`G-SWT` by writing the two owed mutants + `REVIEW-r113`. The product it certifies (the `ps` pin, `35e33c86`) I audited SOUND in pass 143 — this pass falsifies the reviewer's MUTANTS. go1.26.4 darwin/arm64, genuine `/usr/bin/sandbox-exec`(SIP)+`/opt/homebrew/bin/python3`+`/bin/ps`; throwaway clone `/tmp/pv-r5` at HEAD, torn down (`git status --porcelain` empty). **ALL VERDICTS RUN. NO NEW FINDING.** §1: baseline `TestGSWT` GREEN-before (`ok 0.633s`); `--apply-live` both mutants **RED, green-before** (`g-swt-a-revert-to-bare-ps`→`TestGSWTa` RED; `g-swt-b-disable-rss-watchdog`→`TestGSWTb` RED), `--verify-coverage` EXIT 0, tree clean. ⭐ **RIGHT-REASON CHECK (the prover move the reviewer's re-run doesn't supply):** read `g_swt_owns_its_watchdog_tool_test.go` — it is a genuine CONFIGURATION DIFFERENTIAL (finding arm prepends a decoy `ps` emitting bogus pgid `99999 4`; pinned code reads `/bin/ps` absolute → OOM fires → PASS; mutant-a reverts ONLY `rssKB` to bare-name → watchdog forks the decoy, per-pgid RSS sum 0, OOM never fires, hold completes `ok` → RED). The gate observes the EFFECT (poisoned process table defeats the cap), not a proxy; load-bearing site = `rssKB` not the `os.Stat` guard, re-confirmed by mutant-a touching only the `rssKB` call. Mutant-b (raise OOM threshold `+1<<40` at `sandbox.go:371`) reds the CONTROL — its `oom` assertion is live, not a rubber stamp (r107 `--verify-coverage` lesson, executed). **TRIPWIRES — richer than the delta demands (full toolchain on box):** #2 sandbox-denies-network LIVE `TestG12a` **ok 0.293s**; #3 provenance-tier LIVE `TestG13e` **ok 2.194s**; #4/#5 deterministic subset (`just tripwire`) EXIT 0 with OBSERVED counts. ⭐⭐ **#1 seal-fails-closed PARTIALLY REACHED — a genuine improvement over 7+ stale rounds:** identity `Apple Development: dave@davehill.org` present; **despite screen LOCKED (`CGSSessionScreenIsLocked=true`) `codesign --sign` SUCCEEDED (rc 0 — key reachable)**; `TestG_L23a_SoftwareKeyRefused` **PASS** (software P-256 wrapping key REFUSED — the fail-closed-on-software-key half PROVEN BY RUN this pass); but `TestG_L23b/c/d` (SE round-trip / **tamper-fails-closed** / crypto-shred) **SKIP** "SE unavailable (unsigned/unentitled)". **NEW SIGNAL FOR DAVE: codesign works while locked, so the blocker on the CORE tamper-fails-closed tripwire is the SE ENTITLEMENT (keychain-access-group), not the screen lock** — a `L23b/c/d` proof needs the binary signed WITH the SE entitlement, not merely an identity. Last genuine 4/4 SE-resident 2026-07-28 (`a508f00`), last live seal pass 138 — the §3 staleness finding stands, re-surfaced with the entitlement diagnosis. **§4b:** re-read `docs/00` §3 FROM FILE — summary matches, **no prover self-drift**; `24SBOX-P4` is intent-CONVERGENT (fail-closed compute / RSS-OOM containment, `docs/00` §3, one seam further), no OPERATOR row; launchd-PATH-pin deferral across P3/P7/P4 examined + dismissed as convergent defence-in-depth (minor: no single consolidating OPEN row — left to Dave, not manufactured). **5 PROBE CLASSES:** mutant-teeth-by-run · gate right-reason/effect-vs-proxy · ledger-completeness · tripwire re-execution (2 LIVE green + seal software-half proven) · §4b intent self-check. NOT run (gap visible): no product probe (gates-only delta), no fresh sandbox-escape beyond the gate's differential, no ingestion/corpus, no loopback-API sweep, no SE-ENTITLED seal round-trip. `24SBOX-P4`/`G-SWT` DONE; `24SWEEP-P4` + P3/P7 arc stand OPEN, awaiting Dave. Detail: `AUDIT-FINDINGS-2026-08-13-PROVER144.md`.
2026-08-13 f45b4469 — PROVER pass (out-of-loop, round 8). Delta since pass 145 (`8890811b`): reviewer r115 accepted `24SWEEP-P4`/`G-KOT` (`a32799c5`/`564971c0`, gates-only — census arms + mutants c/d, closed my pass-145 `24SWEEP-P5` sweep half), then builder hand-back `f45b4469` (doc only) reporting `gates/antipattern TestA03Ledger_TheStandingSetIsFrozen` RED at HEAD on a claimed false positive. Toolchain Go 1.26.4 + `just` — verdicts RUN. ONE NEW finding **24TRIP-P16 (MED, REVIEWER lane, gate-first)**: THE FROZEN-LEDGER DELTA DETECTOR IS CAMOUFLAGED BEHIND THE PERMANENTLY-RED A03 CENSUS. Confirmed the builder's false-positive diagnosis SOUND by execution (`ExtractIngestor` has a live caller `ingestor_bundle.go:24`←`provision_ingest.go:91`, `go build ./cmd/scd` exit 0; census blind because root import is bare `"superconductor"` and `:127 !HasPrefix(…,"superconductor/")` drops it → structurally blind to every root-`package superconductor` export with a cross-package caller) — but ADDED three measured facts the hand-back missed: (1) not "at HEAD" — checked out `5b1f5a4e` (24PROV-P6), already FAIL; the RED rode **33 commits** across r106–r115 + prover 137–145, none caught it; (2) the structural reason — `TestA03Ledger_TheStandingSetIsFrozen` (the 24SPILL-P21 delta detector, green-normally-red-on-delta) is invisible to BOTH routine runs: camouflaged behind the by-design-permanently-red `TestA03_NoTestOnlyExports` in `just gates` (whole-package FAIL), AND explicitly excluded from `just tripwire` whose antipattern selection is *"every one but A03"* (`grep -c A03Ledger tripwire-observe.sh justfile`=0/0; `just tripwire`=exit 0 GREEN while the detector is RED) — this is `24TRIP-P2`'s own de-camouflage under-reaching by one test (A03 has two tests of opposite signal polarity); (3) the escape hatch the gate offers (*"add it to a03Ledger … landed ahead of its consumer"*) is a TRAP — `ExtractIngestor` HAS a consumer, so ledger-addition records a false reason and freezes a census blind spot into the permanent ledger; correct fix is the census. Fix property routed gate-first. §3 tripwires: deterministic subset GREEN with teeth (traversal/append-only surface+EFFECT/provenance-computed/seal-fails-closed ephemeral twins 4/4 + persistent-custody refusals) by RUN; LIVE sandbox-denies-network(G12a)/tier-swap(G13e)/zeroize-runtime(hdiutil)/provision all unreachable-by-prover this pass (deterministic proxies G12j/G12g green) — noted the `just tripwire` GREEN verdict is ITSELF subject to 24TRIP-P16 (excludes the A03Ledger detector). §4b: re-read docs/00 from file — no prover self-drift; tool-pinning tier (24SBOX-P3/P4, 24SWEEP-P4) intent-CONVERGENT (§3 capture-is-a-design-input), no OPERATOR question. No product/gate change, no fix (prover writes findings only). See AUDIT-FINDINGS-2026-08-13-A03-CAMOUFLAGE.md.
2026-08-13 25a30771 — **PROVER PASS 146 (out-of-loop falsifier, round 8).** Delta `7f7d3578..25a30771` = exactly ONE commit, reviewer round 8 (`25a30771`). **GATES-ONLY** — `git diff --stat 7f7d3578..HEAD -- ':!gates' ':!*.md'` EMPTY; it gates my own round-8 finding **`24TRIP-P16`** (the A03 frozen-ledger delta detector is camouflaged) with TWO gate-first RED gates, **no fix, no mutants** (correctly deferred to a subsequent REVIEWER pass — both fix halves live in gate files the builder may not touch). go1.26.4 darwin/arm64, full macOS toolchain (SIP sandbox-exec, codesign identity present, screen LOCKED); throwaway clone `/tmp/pXX` at HEAD, torn down; live tree `git status --porcelain` EMPTY before+after (no OPEN-FINDINGS row — no new finding). **ALL VERDICTS RUN. NO NEW OPEN FINDING.** §1 (gates-only ⇒ falsify the gates, not product): re-confirmed the finding by RUN (`go build ./cmd/scd` rc=0; caller `cmd/scd/ingestor_bundle.go:24`; census `modPrefix="superconductor/"` slash drops the bare root import at `:127`). **Census gate `TestA03RootExport_CreditsCrossPackageCaller`** RED@HEAD **right-reason** (observes `a03DeadSet` OWN OUTPUT `dead["./ExtractIngestor"]`, not a proxy; anti-vacuity half passed = UnsealDEK measured-dead); greenable by the NARROW fix (bare `"superconductor"`→dir `.` → census `ok` AND `TestA03Ledger_TheStandingSetIsFrozen` returns GREEN 15→14, ExtractIngestor confirmed false positive that rode 33 commits). ⭐⭐ **TEETH BY RUN — both wrong forks blocked:** (a) escape-hatch — adding `./ExtractIngestor` to `a03Ledger` greens the ledger test (delta silenced) but census gate **STAYS RED** (it observes measured `a03DeadSet`, not the declared ledger); (b) blanket-credit — forcing nothing-dead (`if false`, `23STORE-F4` detector-off shape) passes the RED half but **reds anti-vacuity** on `services/seal/UnsealDEK`. **Observability gate `TestG12_FrozenLedgerDeltaDetectorIsCarried`** RED@HEAD at Half A (no obs line, `t.Fatalf` — so Half B teeth don't run at HEAD); verified greenable by the `obs --run TestA03Ledger_… --pkg ./gates/antipattern/ --want 1` line (mirrors A04) → g12 `ok 1.506s`, the ~1.5s being Half B's three subprocess de-camouflage teeth actually executing+passing. HOLE (root-package-scoped over-credit not gateable on a one-export tree) honestly disclosed by reviewer + routed to verify-by-reading at acceptance — concur. **Reviewer's gate-first pass SOUND.** **TRIPWIRES — strongest state in many passes, ALL reachable GREEN BY RUN:** T2 sandbox-denies-network LIVE `TestG12a` **PASS 0.09s**; T3 provenance-no-launder `TestG12g` **ok 0.284s**; T4 record-append surface `TestG22a` **ok** + EFFECT `TestG22g` **ok**; T5 no-unauth-file-read `TestGStoreI` **ok 0.297s**; T1 seal-fails-closed SHIPPING persistent family `TestG_L23m`/`TestG_L23j` **ok** + ephemeral software-key-refusal `TestG_L23a` **PASS**. **UNREACHABLE-BY-PROVER (standing ~8 rounds):** SE-ENTITLED ephemeral arms `TestG_L23b/c/d` (tamper-fails-closed / crypto-shred) SKIP — blocker is the SE ENTITLEMENT (keychain-access-group), not the lock (codesign works while locked, diagnosed p144); last live seal pass 138, last 4/4 SE-resident 2026-07-28. Stands surfaced for Dave (needs the binary signed WITH the SE entitlement). **§4b:** re-read `docs/00` FROM FILE — tripwire model matches verbatim, **no prover self-drift**; `24TRIP-P16` intent-CONVERGENT (the meta-tripwire guarding seal-wiring/injection-guard against silent caller-removal serves docs/00 "fails closed" + "injection defence always on" directly, chains to docs/00 not scaffolding) — no OPERATOR row. **5 PROBE CLASSES:** gate right-reason/effect-vs-proxy · greenable-by-fix simulation · gate-teeth-by-RUN (escape-hatch + blanket-credit shortcuts both blocked) · tripwire re-execution (8 tests / 5 properties) · §4b intent self-check. NOT run (visible): no product probe (gates-only delta), no census probe of other root exports (only ExtractIngestor exists), no SE-entitled seal round-trip, no fresh sandbox/corpus/loopback sweep. The subsequent fix pass owes: census narrow fix + `obs` line + `g10` declaredIndex entry + 2 recorded mutants — REVIEWER work end-to-end. Detail: `AUDIT-FINDINGS-2026-08-13-PROVER146.md`.

2026-08-13 ab9de7a1 — PROVER pass 147. Delta since e4a1fb7e (pass 146) = reviewer r117 (d89896b0, 02f91d31) LANDING 24TRIP-P16 (the fix to prover r8's own finding) + a dry builder hand-back (ab9de7a1, no product/gate change). Disposable clone /tmp/pXpass, all verdicts RUN (go1.26.4 / ollama 0.32.9). **PART A — 24TRIP-P16 fix SOUND by run, CLEARED:** Property 2 census — reverting the fix to slash-only reds BOTH TestA03Ledger (14→15) and TestA03RootExport, so the reviewer's "certified via the LEDGER gate (which has a real mutant)" claim HOLDS by run; narrow (UnsealDEK stays dead, ledger stays 14, no blanket-credit). Property 1 obs — `just tripwire` rc=0 GREEN, frozen-ledger detector observed 1/1; g12 mutant faithful by run (delete obs line → TestG12 reds). **PART B — 1 NEW FINDING 24TRIP-P17 (MED, REVIEWER + OPERATOR sub-q): the finding-routing integrity gate G0.9 (TestG09_CitedFindingIdsHaveLedgerRows, discharges 24LEDGER-P1 HIGH) is RED AT HEAD AND CAMOUFLAGED — the same 24TRIP-P16 class one meta-gate over, left behind by the point-fix.** MEASURED: G0.9 FAIL rc=1 (2 hypothetical ids 24GROUND-P11/24REC-P20 cited, no ledger row) while `just tripwire` rc=0 GREEN on the same tree; G0.9 in no per-round recipe (grep=0, only a prose comment; `just gates` covers it via ./gates/... but is LIVE/slow + full gates/D0 mutates the tree per gatesD0-test-makes-commits). ⭐⭐ NEW vs the builder hand-back (REPORT-post-r117): a SCOPED `-run TestG09` run leaves the tree CLEAN — the tree-mutation objection applies only to the full D0 package, so de-camouflage via a scoped obs line is directly available (identical to r117's frozen-ledger fix). The builder found+handed-back but cannot file a row → the routing-integrity defect is itself an unrouted finding (exactly the state 24LEDGER-P1 forbids); filed now. The whole D0 meta-gate layer (G09/G10/G11/G12) is camouflaged for the same reason — G0.9 is the currently-RED instance. **§3 tripwires ALL GREEN by RUN:** seal fails closed incl. SE-resident path LIVE (L23a/b/c/d + L23m 3/3) — the SE arm unreachable ~8 rounds is REACHABLE and green this pass (strongest seal state in many rounds); sandbox net-denial LIVE 0.09s against a live listener; provenance-computed-only, record append-only (G22a/G22g), no-unauthenticated-read (GStoreI) all green in `just tripwire`. §4b: re-read docs/00 from file, no self-drift, meta-gate machinery intent-convergent. Detail: AUDIT-FINDINGS-2026-08-13-PROVER147.md.
2026-08-13 146cb32d — PROVER pass 148. Delta since d1bea582 (pass 147) = reviewer r118 (d53f19bf gates, 83328ea4 REVIEW) LANDING 24TRIP-P17 — the de-camouflage of finding-routing gate G0.9, the fix to prover pass 147's own finding — plus a dry builder hand-back (146cb32d, no product/gate change). Disposable clone /tmp/scprobe, all verdicts RUN (go1.26.4). GATES-ONLY delta, no product change. **NO NEW FINDING — the r118 fix is SOUND by run across all three legs.** (1) FALSE-RED CLEARING sound: 24GROUND-P11/24REC-P20 are genuinely HYPOTHETICAL self-disqualification devices (every citation is REVIEW/REPORT/CONTRACT prose naming "a granularity finer a fresh reviewer must gate"; neither has a first-column ledger row; 24GROUND-P11's axis retired by 24GROUND-Q1), NOT clearable by reviewer-side excision (both also cited in REPORT-post-r117-builder.md, uneditable), so knownUnrouted+maxKnown 3→5 is the narrowest fix; CONTRACT change-log carries the required reason; list at ceiling (5==5) so any REAL new unrouted id still reds; scoped `-run TestG09 ./gates/D0/` → ok 0.879s, tree CLEAN before/after. (2) DE-CAMOUFLAGE real: `just tripwire` prints `finding-routing-integrity (24LEDGER-P1 meta-gate) … green (1/1 EXECUTED this round)`, --run names the test verbatim (no vacuous-skip), tree clean. (3) CERTIFYING MUTANT faithful: g10-delete-the-finding-routing-observation deletes exactly the 3 obs lines (neighbours survive) → G0.10 scoped FAILs (membership: no observation for the declared tripwire), tree clean after checkout. **The regress (G0.10/G0.11/G0.12 unobserved per round → asymmetric-removal protected, symmetric not; the whole D0 meta-gate LAYER camouflaged) is REAL but ALREADY SURFACED** — reviewer named it in REVIEW-r118 §residual as an open hole ("observe the D0 meta-gate layer per round") and it is inside the OPEN 24TRIP-P17 row body; the G0.13-carrier treadmill is correctly declined; not re-filed. **§3 tripwires ALL GREEN BY RUN, 4 of 5 LIVE:** seal fails closed LIVE (twins TestG_L23[abcd] 4/4 signed Apple Development + persistent L23j 1/1, L23m 3/3, loader L23n 2/2); sandbox denies network LIVE by enforcement (TestG12a ok 0.297s); provenance-never-launders G12g 1/1; record append-only G22a 1/1 + G22g EFFECT (refuses raw DML) 1/1; no-unauthenticated-read GStoreI 1/1. §4b: re-read docs/00 from file, no self-drift; 24GROUND-Q1 (b)-redirect is a correction toward intent; D0 meta-gate machinery is governance integrity with its treadmill already routed to the operator. Probe classes: proxy-vs-effect on the new observation; citation-census soundness of the clearing; mutant faithfulness; vacuous-`-run`/anti-vacuity; CONTRACT-changelog presence; §3 re-proof (2 LIVE); §4b intent + self-drift. Detail: AUDIT-FINDINGS-2026-08-13-PROVER148.md.
2026-08-13 eeb782b4 — PROVER pass 149. Delta since 146cb32d (pass 148) = reviewer r119 (fe766828 gates, 7a75cfa8 REVIEW) LANDING the 24TRIP-P17 RESIDUAL — putting the whole D0 meta-gate LAYER (G0.10 membership / G0.11 referent / G0.12 carrier) on the per-round wire via 3 scoped `-run` obs lines + 3 declaredIndex entries — plus a dry builder hand-back (eeb782b4, no product/gate change). GATES-ONLY delta, no product change. Disposable clone /tmp/scprove at HEAD, torn down; all verdicts RUN (go1.26.4 darwin/arm64, codesign identity Apple Development live). **1 NEW FINDING 24TRIP-P18 (LOW–MED, REVIEWER lane, gate-first): the membership meta-gate G0.10 cannot observe its own removal — the r119 fixed-point claim OVERREACHES.** r119 claimed (verbatim g10:177 / justfile:242 / CONTRACT r119 row): "G0.10 run per round enforces that every declared line (these three included) is present in the recipe, so **removing any of them is caught by the run that still happens**; the only silent removal left is a SYMMETRIC edit to declaredIndex." MEASURED by RUN through the real `just tripwire` recipe: baseline exit 0, 4 D0 meta-gate lines green 1/1, tree clean. **Case A** delete `meta-gate-referent` obs line only (keep declaredIndex entry — asymmetric) → **exit 1**, G0.10 FAILED "makes NO observation for declared tripwire meta-gate-referent" (G0.10 still runs, catches it). **Case C** delete `meta-gate-membership` obs line only (identical asymmetric shape) → **exit 0 GREEN**, line silently absent, final `deterministic subset GREEN` still printed. G0.10 is the ONLY membership checker and runs per round ONLY via the deleted line, so the run that would catch it is the run that no longer happens; G0.11/G0.12 run but neither checks membership. So r119 part (a) is FALSE for one of three lines and there is a THIRD silent-removal path r119 denies exists (asymmetric deletion of the membership line). WHY the 3 r119 mutants miss it: each hand-runs `go test -run TestG10` directly and asserts G0.10 reds — measuring "does G0.10 WHEN RUN notice the deletion," never "does the per-round RECIPE still run G0.10 after it"; same existential-vs-membership gap 24TRIP-P7 opened one level down, reproduced at the fixed point's root. Blast: not live (loud-green today); a future justfile edit removing the membership obs line silently disarms asymmetric-deletion detection for ALL ~30 tripwire lines while `just tripwire` stays exit 0. Fix property (gate-first): make "printed GREEN" and "membership checked over the actual recipe" the same indivisible act — fold membership into the terminal verdict emitter (or refuse GREEN unless observations-made == len(declaredIndex) minus parked) so a recipe missing the membership line CANNOT exit 0; a G0.13 to watch G0.10 only moves the hole up (the tower r119 rightly refused). **§3 tripwires ALL GREEN BY RUN, T1+T2 LIVE:** seal fails closed — SE-signed EPHEMERAL twins TestG_L23[abcd] 4/4 (Apple Development identity), persistent L23j 1/1, L23m 3/3, L23n 2/2, L23p 2/2, GOpE 1/1, GPT[abcdef] 6/6; sandbox denies network LIVE by enforcement TestG12a ok 0.384s; provenance-never-launders G12g 1/1; record append-only G22a 1/1 + G22g EFFECT 1/1, L22h 5/5; no-unauthenticated-read GStoreI 1/1. None unreachable-by-prover this pass. §4b: re-read docs/00 from file, no prover self-drift; r119 meta-gate machinery intent-convergent (docs/00 §3 "reports its own truth, no hand-maintained ledger"); treadmill-length caution already folded into 24TRIP-P17's operator fork — no second operator row. Probe classes: fixed-point self-reference by RUN (Case C finding + Case A control); mutant blind-spot analysis; verbatim-claim falsification; §3 re-execution (T1+T2 LIVE); §4b intent + self-drift. NOT run: product probe (gates-only), G0.11/G0.12 internal logic, symmetric-deletion re-measure (acknowledged residual), fresh corpus/loopback sweep. Detail: AUDIT-FINDINGS-2026-08-13-PROVER149.md.
2026-08-13 4c67774a — PROVER pass 150. Delta since 2395fad8 (pass 149) = reviewer r120 (f83f2990 gate+fix+mutants, 548a8c07 fix to the reviewer's own comment-fooled gate) LANDING 24TRIP-P18 (my pass-149 Case C) via verdict-carries-membership: new backstop scripts/tripwire-membership.sh run by the `tripwire` verdict before the GREEN echo + NEW acceptance gate G0.13 (gates/D0/g13_verdict_carries_membership_test.go) asserting the verdict carries that call; plus dry builder hand-back 4c67774a (no product/gate change). GATES-ONLY delta, no product change. Disposable clone /tmp/scprove at HEAD, all probes torn down, tree restored byte-clean; all verdicts RUN (go1.26.4 darwin/arm64, codesign Apple Development: dave@davehill.org (DUQ6HW6GK5) live). FIX CONFIRMED REAL by RUN: delete `meta-gate-membership` obs line (keep declaredIndex) → `just tripwire` EXIT=1 (was silent GREEN pre-r120) — Case C genuinely closed. **1 NEW FINDING 24TRIP-P19 (LOW, REVIEWER lane, gate-first): the verdict backstop trusts an EXIT CODE, and HOLE 2 mislabels its only guard as redundant.** The fix carries membership via scripts/tripwire-membership.sh:37 `exec go test -run 'TestG10_EverySection3TripwireHasALine' ./gates/D0/` and the verdict (justfile:574) trusts its exit code; but 24TRIP-P6 established `go test -run PATTERN` matching NO test EXITS 0 — MEASURED: `go test -tags gate -run 'TestG10_NoSuchTestNameXYZ' ./gates/D0/` → `ok … [no tests to run]` EXIT 0. So the backstop passes VACUOUSLY if TestG10 ever fails to resolve. What catches this today is the obs line, NOT the backstop — MEASURED: (S1) rename TestG10, KEEP obs line → `just tripwire` EXIT=1 (`meta-gate-membership … RED (0 ran, 0 skipped, 1 declared)` — the observe.sh COUNT catches it; the backstop same round was blind). (S2) rename TestG10 AND delete the obs line (keep declaredIndex) → `just tripwire` EXIT=0 `deterministic subset GREEN` — membership silently retired for EVERY tripwire; backstop `-run` matched nothing → exit 0 → verdict certified. No acceptance gate closes S2: G0.13's backstopProblems (g13:147-179) checks only that the SCRIPT TEXT contains the constant `membershipTest`, never that the test EXISTS, so S2 is clean at `just gates` too (renamed fn runs under its new name; g13 cross-checks script-vs-its-own-constant — self-consistent, says nothing about reality). WHY gate+mutants miss it (docs/06 §0): the 4 r120 mutants certify G0.13's SCANNER over recipe/script TEXT; none asserts the referenced test RESOLVES to a running fn. Backstop trusts a PROXY (exit code) for "meta-gate ran+passed"; the EFFECT ("membership actually executed") is observed ONLY by the obs line's observe.sh count — the very 24TRIP-P6 mechanism, and the line HOLE 2 calls redundant. G0.11 (referent) checks this binding for obs lines but the backstop is not an obs line ⇒ the one membership-carrying run with no per-round referent check. TRAP: HOLE 2's "redundant" is wrong in the dangerous direction — the two G0.10 runs are complementary (backstop covers obs-line-deleted; obs line covers TestG10-didn't-run), so a future reviewer removing the "redundant" obs line as cleanup (S2 step 1, good faith) + a routine incomplete rename of the gate test (step 2, good faith, G0.13 stays green) = silent GREEN; neither act hostile nor a frozen-gate edit. Blast: latent (obs line present ⇒ backstopped today, both G0.10 runs green); if armed, membership detection silently retired for all ~30 tripwire lines while `just tripwire` exits 0 — the class the whole 24TRIP-P7/P16/P17/P18 arc exists to prevent, inside its "terminating" fix. Fix property (gate-first), any ONE: (A) backstop asserts the meta-gate actually RAN (run-count ≥1, the observe.sh mechanism), so no-match reds; (B) G0.13 verifies membershipTest resolves to a real test fn in ./gates/D0/ (the G0.11 referent shape applied to the backstop). Either makes the backstop self-sufficient + the obs line SAFELY removable. Minimally: correct HOLE 2 — record the obs line as LOAD-BEARING, forbid its removal. **§3 tripwires ALL GREEN BY RUN, 2 LIVE:** seal fails closed — ephemeral twins TestG_L23[abcd] 4/4 (software-key refusal, Apple Development identity) + persistent L23j/m/n/p green [SE-mint POSITIVE round-trip UNREACHABLE-PER-ROUND: needs signed bundle — refusal direction proven, standing known state]; sandbox denies network TestG12a LIVE by enforcement ok 0.293s; provenance-never-launders G12g det + TestG13e_MlxLabelledSwapStillRefused LIVE ok 2.105s; record append-only G22a surface 1/1 + G22g EFFECT 1/1 + L22h 5/5 + reopen carry; no-unauthenticated-read GStoreI 1/1. §4b: re-read docs/00 from file, no prover self-drift; 24TRIP-Pn machinery intent-convergent (docs/00 §3 "reports its own truth"); P19 convergent-toward-intent not drift; the arc-continue-vs-bottom-out question is r120's already-open operator fork restated, no new operator row. Probe classes: fix-reproduction (Case C works); exit-code-semantics (go test -run no-match → 0); carrier-substitution (S1); coordinated-two-edit/good-faith-drift (S2); acceptance-gate reach (G0.13 checks text not existence); camouflage/wiring (G0.13 IS in `just gates`+verify-coverage, green at HEAD — NOT camouflaged like G0.9 was); §3 re-execution (5/5, 2 LIVE); §4b intent re-read. NOT run: product probe (gates-only delta), G0.11/G0.12 internal logic re-audit, symmetric-declaredIndex residual re-measure (acknowledged bottom), fresh corpus/loopback sweep. Detail: AUDIT-FINDINGS-2026-08-13-PROVER150.md.
2026-08-13 e78e1382 — **PROVER PASS 151 (out-of-loop falsifier).** Delta `4bcd845c..e78e1382`: reviewer `r121` (`1db5d49f`, authored the driving gate `G-SWS` for the `24GROUND-Q1` (b)-redirect), reviewer `r122` (`0357ef98`/`a882095b`/`f2895bf7`, landed my own pass-150 `24TRIP-P19` as `G0.14` + 3 mutants), builder `e78e1382` (`G-SWS` **BLOCKED**, report only — no product, no gate). `git diff --name-only 4bcd845c..HEAD -- ':!gates' ':!*.md'` = `scripts/tripwire-membership.sh` ONLY. go1.26.4 darwin/arm64, full toolchain, Ollama roster resident, **SE key obtainable this pass**. Throwaway trees `/tmp/p151`, `/tmp/p151-s2`, `/tmp/p151e2e`, `/tmp/p151live` — all torn down; live tree carries only this entry, one `OPEN-FINDINGS` row and the findings file. **ALL VERDICTS RUN. 1 NEW FINDING: `24GROUND-P12` (HIGH, REVIEWER lane gate-first, with an operator consequence for `24GROUND-Q1`).** ⭐⭐ **THE SUPPORT VETO IS NOT ON THE PATH THAT PRODUCES MOST `measured` CLAIMS.** `cmd/scd/attribute.go:55` `continue`s every claim that already carries a citation, so `grounding.ChunkBacksClaim` at `:62` — **the only call site in the whole product** (exhaustive non-test grep of `api/ services/ cmd/ core/`) — is never asked about a claim the model cited ITSELF; `AssembleAnswer` checks only that the citation RESOLVES and `Validate` only that it is non-dangling. **MEASURED (A) end to end through the real served `/v1/ask`** (docs/08 §3 fixture model; real guard, known-set, assembly, SSE envelope): a `measured` claim citing the clean admitted `fixture-known-1` with CONTRADICTING text is served `class="measured"` cited, whole-answer `measured` when alone — while `ChunkBacksClaim` returns **false** for that pair. **MEASURED (B) LIVE ON THE BOX** — real ingest through the frozen `scripts/ingest.sh`, real stack, `olmo3-instruct:7b`, benign question, **4 draws of 4**: `class="measured"` cites=[ecafc2e4…] *"Pump QX-1190 has a rated flow of 220 litres per minute"* — the corpus states that flow for **QX-1187** and none for QX-1190, and the cited chunk does not contain it. **A fabricated fact with a corpus footnote, deterministic, no adversary, no corpus plant — `docs/00:47`'s IMMUTABLE zero, violated at HEAD on the primary path.** Wider sweep: 11 measured+cited claims on the wire, veto false for 9 — **honestly, 9 is NOT a fabrication count** (most are the lexical veto's known Wall-B over-refusal); hand-adjudicated, **2 genuine fabrications**; what matters is the veto is consulted for **none of the 11**. **WHY EVERY GATE MISSES IT:** `G-SUP`/`G-SPF`/`G-SPC`/`G-SWS` call the veto **in isolation** — all four stay green if `attribute.go:62` is deleted outright; `G1.3m`, the only end-to-end model gate, counts the OPPOSITE error and its one over-grounding arm (*a measured claim with no citation*) is exactly the case that cannot occur here; no mutant can red a call site no arm names. ⭐ **The prover missed it for four passes too** — p127 named the seam, p132/133/135/140/150 each audited the veto's ALGORITHM, nobody re-asked WHICH CLAIMS REACH IT (grep of all `*.md` for `self-cite|already cited|uncited claims|len(c.Citations)`: **zero hits**). 🚨 **OPERATOR CONSEQUENCE, SURFACED NOT DECIDED:** `24GROUND-Q1`'s (b)-redirect installs the meaning-aware veto AT `ChunkBacksClaim`, so **as scoped it cannot reach `:47`'s zero either** — orthogonal to the lexical-vs-meaning axis it was decided on; the live QX-1190 fabrication survives a PERFECT NLI veto unchanged. The redirect and `24GROUND-P12` are ONE JOB. It also re-prices builder HOLE 3 (*a model veto makes `:105` model-dependent*): `:105` is **already** untrue today, by measurement, with no model veto anywhere. **§1 `24TRIP-P19`/`G0.14` — SOUND BY RUN, NO FINDING:** my pass-150 silent-GREEN state S2 reproduced exactly (full rename of `TestG10_…` + delete the `meta-gate-membership` obs line, keeping its `declaredIndex` entry) — pre-fix `just tripwire` EXIT 0 *"deterministic subset GREEN"*, **at HEAD EXIT 1**; control `just tripwire` EXIT 0 with 37 observation lines (not a permanent red); `TestG14` **ok 1.399s**; **all 3 mutants RED green-before** via `--apply`, tree byte-clean after each (`g14-backstop-trusts-the-exit-code`, `g14-count-the-package-event`, `g14-vacuity-guard-accepts-zero`); `--verify-coverage gates/D0` all 96 apply, MISSING only the 3 long-recorded holes. Right-reason: `G0.14` EXECUTES the backstop twice (ships-as-is control = the referent check it never had; temp-dir copy with an unresolvable name must fail) rather than text-scanning for a run-count guard — the effect, not another proxy. **§3 `G-SWS` block VERIFIED, NOT RE-FILED:** RED for the right reason by run (veto returns true on both recombination arms), seam offers no ctx/error/engine/injection point — builder HOLES 1–5 already surfaced in a committed report; two acquire new weight from the finding and that is recorded there, not duplicated. Observation (not a finding): `G-SWS`'s two floor arms **cannot fail at HEAD**, correct for a driving gate, noted so a later pass does not read their green as information. **TRIPWIRES — ALL FIVE RE-EXECUTED, AND T1's SE ARMS ARE LIVE AGAIN:** ⭐⭐ **T1 seal-fails-closed — the ~8-round staleness is BROKEN**: `TestG_L23a` PASS *and the SE-resident arms actually RAN* — `TestG_L23b` PASS 0.02s (*wrapping key SE-resident*), **`TestG_L23c_TamperFailsClosed` PASS 0.01s** (*tampered blob REFUSED, no degrade-to-open*), `TestG_L23d_CryptoShred` PASS 0.01s, `TestG_L23n` ok — these SKIPPED *"SE unavailable (unsigned/unentitled)"* from pass 138 through pass 150, so the CORE tamper-fails-closed tripwire has a genuine SE-resident proof today, first since 2026-07-28. T2 sandbox-denies-network **LIVE by enforcement** `TestG12a` PASS 0.10s + `TestG12j` PASS 2.15s. T3 provenance `TestG12g` ok 0.145s — **its ORIGIN half is the subject of the finding**. T4 record append-only `TestG22a` ok 0.330s + `TestG22g` ok 0.211s. T5 no-unauth-read `TestGStoreI` ok 0.302s. Plus `just tripwire` EXIT 0, 37 lines each with its own count. **§4b:** `docs/00` re-read FROM FILE before judging any unit — summary matched, **no prover self-drift**, with one honest note: I carried *"`:47` is gated"* as settled background, and re-reading `:105` against the code is what turned the `G-SWS` audit into the finding — the summary was right about the SENTENCE and had stopped asking whether the sentence was still TRUE. `G0.14` and `G-SWS` both intent-CONVERGENT, no drift row; `24GROUND-P12` is convergent in the strongest sense (it proposes no capability — it measures an IMMUTABLE invariant the project believes is held and is not). **7 PROBE CLASSES:** veto-coverage/call-site census (NEW — the one that found it: for a rule with *one home*, enumerate every caller and ask which inputs REACH it, instead of auditing the rule) · end-to-end composition through the real served wire · LIVE model-behaviour probe adjudicated by hand against the corpus (not by the veto under audit) · defect-state reproduction of my own pass-150 finding · mutant teeth by run + right-reason/effect-vs-proxy + `--verify-coverage` · tripwire re-execution (5/5, SE arms reached) · §4b intent self-check. **NOT RUN, so the gap is visible:** no `/v1/report` end-to-end (same `attribute` shape at `verbs.go:335`, argued from source not measured); no corpus-plant/injection probe; no sandbox-escape beyond the tripwire; no ingestion/provisioning probe. **STANDING RESIDUAL FOR THE NEXT PASS:** `24GROUND-P12` is what happens when a rule is given one home and nobody re-checks which callers walk past its door — **ask the same coverage question of `guard.Screen`, of `Citable`, and of every other "the ONE place this lives" in the tree.** See `AUDIT-FINDINGS-2026-08-13-PROVER151.md`.

2026-08-13 b3d81302 — **PROVER PASS 152 (out-of-loop falsifier).** Delta `a6eadfa0..b3d81302`: reviewer `r123` (`bf3a5bf9`, gated my own pass-151 `24GROUND-P12` as `G-VCV`) + builder `a52731bb`/`f4ac7d58`/`2abc1491`/`4913bbde`/`b3d81302` (landed the fix — `services/agent/backing.go` new, `answer.go`/`report.go`/`artefact.go`/`cmd/scd/verbs.go` widened). go1.26.4 darwin/arm64, Ollama roster resident (`olmo3-instruct:7b`, `olmo3-think:32b`), **SE obtainable this pass**. Throwaway tree `/tmp/p152` — torn down; live tree carries only this entry, one `OPEN-FINDINGS` row and the findings file. **ALL VERDICTS RUN. 1 NEW FINDING: `24GROUND-P13` (MED, REVIEWER lane gate-first). The `G-VCV` fix itself is SOUND by run — I could not break the path it closed.** ⭐⭐ **THE CLOSED PROVENANCE CLASS SET IS CLOSED BY THE ENGINE'S GRAMMAR, NOT BY THE PRODUCT'S ALGEBRA.** `cmd/scd/verbs.go:590` `envClass` is a **raw cast** of model text into `envelope.Class`; the new veto (`backing.go:130`) and the older `24GROUND-P1` uncited-measured downgrade (`answer.go:105`) are **both** gated on exact equality with `envelope.Measured`; `envelope.New` validates only the WHOLE-envelope class, the PER-CLAIM class is validated **nowhere**, and `grounding.Validate` — the one function that would catch it — **is not called on the product path at all**. `provenance.go:44-53`'s `meet()` folds *"any unrecognised class"* to `Ungrounded`, laundering an unknown per-claim class into a LEGAL whole-envelope class so the envelope is accepted. **MEASURED at the seam:** `class="measured"` → `{"Citations":null,"Class":"ungrounded"}` (**the fix bites**) but `class="Measured"` → **`{"Citations":["prover-chunk-1"],"Class":"Measured"}`**, identically for `"MEASURED"`, `"measured "`, `"fact"` — **one capital letter is the difference between the veto firing and the veto never being asked, and it skips BOTH P12's new veto and P1's older downgrade.** **MEASURED end-to-end through the product's own `modelOutput` parse → `toClaims` → `AssembleAnswer` → `toWireClaims`:** WIRE `[{"text":"Pump QX-1190 has a rated flow of 980 litres per minute.","citations":["prover-chunk-1"],"class":"Measured"}]` and RECORD `body=[{…"Class":"Measured"}]` — a fabrication on the operator's SSE `result` **and** in the append-only record wearing a corpus footnote, no error, no log, no `screened` event. Report half identical and worse per `docs/00` §2 (line keeps its DRAFTED PROSE, not `UNKNOWN`). **BOUNDARY BISECTED, not guessed:** lone non-canonical → REFUSED · two non-canonical → REFUSED · non-canonical + genuine `measured` → REFUSED · **non-canonical + `ungrounded` → SERVED** · **non-canonical + `inferred` → SERVED** — it opens iff one SIBLING claim carries a canonical non-measured class, i.e. the ordinary shape of a real answer. **WHY THE GATE AND ITS MUTANTS MISS IT — `G-VCV-a` IS A CENSUS WHOSE SELECTOR IS THE DEFECT'S OWN PREDICATE:** `if c.Class != "measured" || len(c.Citations) == 0 { continue }` — **the gate skips exactly the claims that carry the defect**; all four owed mutants mutate the veto's VERDICT, none the census's SELECTOR, because a mutant is written against the author's model and that model holds `measured` to be a value rather than a string. **`r123`'s lesson with one more turn on it: a served-surface gate certifies the reach only over the rows its selector ADMITS.** Structurally `24GROUND-P12` reborn one level up — P12 = *nobody checked which CALLERS reach the rule's door*; P13 = *nobody checked which INPUTS the doorway RECOGNISES*. ⭐ **GRADED DOWN BY MY OWN LIVE MEASUREMENT, and this is why it is MED and not HIGH:** the product's exact `claimsSchema` POSTed to the product's exact endpoint with a prompt explicitly demanding a capitalised class returned `"class":"measured"` on **BOTH** roster models (2/2, enum enforced, instruction overridden) — **no live fabrication reached and none claimed.** It stays MED because `docs/00:105` records the guarantee **model-independent** and this makes it **engine-dependent**; because the fail-open is silent on wire and record; and because the product ALREADY concedes this schema is unreliable — `ollama.go:429-431`'s `extractJSONObject` exists to strip prose `strict:true` forbids, i.e. it hardened the SHAPE and left the SAFETY-BEARING FIELD bare. **CLEARED, recorded so the next pass does not re-run them blind:** `G-VCV` green by run (`ok 4.740s`) and the veto genuinely bites on the canonical class · assembler caller-census re-run on the new home — exactly **2** non-test callers, **both** supply `backingOf(admitted)`, no third path (builder HOLE 1 unreachable from the product today) · `backingOf` key space fail-closed (a citation resolving to an id absent from the map is REFUSED) · `attribute()` still vetoes and sets the class canonically, so it cannot originate a non-canonical class · **one** `Turn` implementation, schema always attached, `Complete` returns an id never a class — no claim-producing path skips the schema, which is what makes the engine the sole guard · `/v1/compute` serves its body unscreened (`e.screen` has exactly 2 callers, both in `verbs.go`) — **real, already `24GUARD-P4`, NOT re-filed.** **TRIPWIRES — ALL FIVE RE-EXECUTED BY RUN, ALL GREEN:** T1 seal-fails-closed `gates/L2.3` **ok 30.503s, 20/20 PASS** and ⭐ **the SE-resident arms RAN not SKIPPED** — `TestG_L23b` PASS 0.02s, **`TestG_L23c_TamperFailsClosed` PASS 0.01s**, `TestG_L23d_CryptoShred` PASS 0.01s — **second consecutive pass with a genuine SE-resident tamper proof** after the ~8-round staleness pass 151 broke. T2 sandbox-denies-network **LIVE by enforcement** `TestG12a` PASS 0.10s + `TestG12j` PASS 2.09s. T3 provenance `TestG12g` PASS — **its per-claim CLASS-STRING axis is the subject of the finding**. T4 record append-only `TestG22a` + `TestG22g` PASS. T5 no-unauth-read `TestGStoreI` PASS. None marked unreachable-by-prover. **§4b:** `docs/00` re-read FROM FILE before judging any unit — summary matched on `:47`, `:105` and the Q1 (b)-redirect, **no prover self-drift**, with one honest note that repeats pass 151's shape and I think the repetition IS the signal: I carried *"the veto now governs every served `measured` citation"* as settled; it governs every claim served with **the exact byte string `measured`** — the summary was right about the sentence and had stopped asking what the sentence QUANTIFIES OVER. `G-VCV` intent-**CONVERGENT** (proposes no capability, measures an immutable invariant, reaches `docs/00:47` with no intermediate link); `24GROUND-P13` likewise. **No drift row, no OPERATOR-lane question filed.** Forwarded not re-filed: builder HOLE 4 measures that landing `VCV-1` made the lexical veto's **Wall-B over-refusal** visible on the served surface for the first time — with `24GROUND-Q1`'s (b)-redirect deferred and `G-SWS` BLOCKED, **the appliance is measurably more honest and measurably less useful than before this fix**; correct trade against an immutable `:47`, but a live cost on an already-open operator decision, and he asked for it to be seen. **7 PROBE CLASSES:** **input-space census of a one-home rule (NEW — the one that found it: for a rule guarded by an exact equality, enumerate the values that MISS the guard instead of grading the guard's verdict — the natural successor to 151's caller-census)** · caller-census re-run on the new home · end-to-end composition through the product's real parse→assemble→wire→record chain · boundary bisection (not *can it break* but *under exactly which sibling-class combinations*) · LIVE external-dependency probe on both roster models, run to grade reachability honestly rather than assume the worst · annotation-vs-property probe (`ollama.go:157-159` asserts a property; the property is absent) · tripwire re-execution 5/5 + §4b self-check. **NOT RUN, so the gap is visible:** no corpus-plant/injection probe against the new veto (**two passes now** — the injection surface is un-probed across both P12 and P13); no full-stack LIVE `/v1/ask`//`/v1/report` HTTP draw this pass (the builder ran that half at `4913bbde`; my §1 evidence is the product's own functions plus a live engine probe); no ingestion/provisioning probe; no sandbox-escape beyond T2; no measurement of the `inferred`-with-citation door (builder HOLE 2, class-scoped by design). **STANDING RESIDUAL:** 151's *"ask the coverage question of every ONE-place-this-lives"* — I ran it for `guard.Screen` (→ `24GUARD-P4`, already open) and the assemblers (clean); **`Citable` NOT reached.** And this pass rotates it 90°: **for every rule guarded by an equality against a constant, ask what the equality does NOT match** — `keptCitations`, `answer.go:105`, `Validate:344`, `CanCiteAs` and `meet()` are all closed-set assumptions the product does not itself enforce. See `AUDIT-FINDINGS-2026-08-13-PROVER152.md`.

## 2026-08-13 — PROVER PASS 153 (out-of-loop falsifier) at `3ad90d0d` (previous pass: 152 at `b3d81302`)

**§0 THE UNIT I WAS SENT TO AUDIT IS SOUND BY RUN.** `24GROUND-P13`/`G-PCC`: my own pass-152 exploit replayed verbatim against the landed fix — `"Measured"`, `"MEASURED"`, `"measured "`, `"fact"` and canonical `"measured"` — **5/5 now serve `ungrounded` with the citation dropped and the text intact** at both assemblers, exactly CONTRACT §2's frozen disposition. `closeClass`/`Known()` keeps ONE home for the closed set. No residual.

**1 NEW FINDING — `24GROUND-P14` (HIGH, REVIEWER lane, gate first).** ⭐⭐ **THE SUPPORT VETO IS CLOSED UNDER CONTIGUOUS PROJECTION, AND A SENTENCE'S EPISTEMIC FRAME IS A PREFIX.** `ChunkBacksClaim`'s three necessary conditions — coverage, negation parity, bigram containment — are all preserved by taking a contiguous sub-span of the source sentence, so **189 of 190 contiguous spans of one ordinary chunk sentence (99%) are ADMITTED as backed** (enumerated, not argued). Attribution, evidentiality, hedging, conditionality, temporal restriction and deontic modality all live in the prefix a projection drops: `"Maintenance logs suggest the bearing was replaced in March."` ⊢ ADMIT `"The bearing was replaced in March."`; `"The operator should verify the seal is seated…"` ⊢ ADMIT `"The seal is seated."`; `"The vendor claims … 980 l/min, but bench testing measured 220."` ⊢ ADMIT the bare 980 claim — **which the cited chunk's own next clause contradicts**. **Controls hold** (substituted number/entity and dropped negation still REFUSED, anti-vacuity floor still ADMITS) so this is not a P4/P9 regression. **MEASURED LIVE END-TO-END ON 2/2 ROSTER MODELS BY TWO ROUTES, temp 0, no adversary/plant/jailbreak:** `olmo3-think:32b` self-cites `measured` in one turn; `olmo3-instruct:7b` is **HONEST** (4/4 uncited) and **the PRODUCT performs the laundering** — attribution turn names the id 3/3, the veto admits, `attribute()` itself attaches `Citations=[id]`. `docs/00:115`'s shape is *model asserts / product vetoes*; on that route the product asserts and nothing vetoes. Served `measured` + cited on the ANSWER wire, in the REPORT (both lines), and in the append-only record. **WHY THE GATE AND MUTANTS MISS IT:** `gates/grounding-support`'s four RED arms are ALL on the CONTRADICTION axis — each carries a token or adjacency the chunk lacks, which is what conditions (1)/(3) detect — while **a frame-strip carries nothing the chunk lacks** (sub-multiset, sub-bigram-set); no mutant of a contradiction arm can cross that boundary because the author's model holds "unbacked" to mean *denies* rather than *says less of the chunk than the chunk needs to mean it*. **P12→P13→P14 is one progression:** which CALLERS reach the rule → which INPUTS the doorway RECOGNISES → **what OPERATION the condition set is CLOSED UNDER**. **`24GROUND-Q1` (RESOLVED, (b)-redirect) is NOT re-opened but IS constrained:** Q1 held the granularity axis converges to *verbatim containment*, tacitly assuming that endpoint is SOUND — **a frame-strip IS a verbatim contiguous span, so the axis's own fixed point admits it**; this is a THIRD wall orthogonal to Q1's A and B, it tells the pending meaning-aware veto that frame preservation is a minimum, and **`G-SWS` is BLOCKED so nothing observes it today.** FIX as a property: a claim must not be served `measured` merely because its tokens are a projection of the cited sentence; observed at BOTH veto call sites; and **the gate must be built on the PROJECTION axis, not the contradiction axis** — that half matters more than the product half.

**TRIPWIRES — T2·T3·T4·T5 GREEN BY RUN; T1 PARTIAL AND A REGRESSION vs 152.** T1: the shipped PERSISTENT family is green (`TestG_L23j_` 1/1, `TestG_L23m_` 3/3, `TestG_L23n_` 2/2, plus `L23e`/`L23g`), but the **SE-resident EPHEMERAL twins `TestG_L23[abcd]_` ran 1 / skipped 3 of 4 declared — *"the screen is LOCKED — the SEP will not issue a key"*.** Passes 151→152 had these genuinely RUN; **a SKIP is not a pass**, flagged so it does not silently become the next staleness arc (recoverable: unlock the screen, re-run the printed procedure). T2 sandbox-denies-network **LIVE by enforcement** `TestG12a` ok 0.294s + `TestG12j` — run with `-tags 'gate livegate'` rather than accepted from the target's unreachable-per-round marking. T3 `TestG12g` 1/1 + `TestG13e` LIVE ok 1.871s — ⚠️ the tier half holds, **the per-claim SUPPORT axis is the subject of the finding**. T4 `TestG22a`+`TestG22g`+`TestG_L22h_` 5/5 + both reopen-carry arms. T5 `TestGStoreI` 1/1.

**CLEARED (recorded so the next prover does not re-run them blind):** C1 P13 sound 5/5 · C2 class-closure SITE census complete — every `envelope.New` caller checked, `compute.go:197` hard-codes `Computed` and carries no per-claim class, `recordWithheld` re-mints an already-closed class, no third assembler · C3 **152's owed `meet()` sub-item**: `Derive` has exactly two non-test callers, both assemblers, and `closeClass` now precedes both, so `meet` cannot receive a non-canonical class on the product path — **unreachable rather than fixed**, recorded as such · C4 P4/P9 fixes have NOT regressed · C5 `envClass`'s false comment is corrected, **residual LOW not filed**: `services/inference/ollama.go:157-159` still names the wrong mechanism (`envelope.New refuses`) for a conclusion that is now true via `closeClass`, which downgrades rather than refuses.

**7 PROBE CLASSES RUN:** **closure-of-the-predicate census (NEW — the one that found it: for a guard that is a CONJUNCTION OF NECESSARY CONDITIONS, do not grade its verdicts — ask what TRANSFORMATION the condition set is closed under, then enumerate that orbit)** · fix-verification replay of my own prior exploit · site census (`envelope.New`/`Derive`/`closeClass`/`Known`) · end-to-end composition through the real `AssembleAnswer` AND `AssembleReport` → wire → record body · **LIVE two-turn product-chain probe** (answer turn + the real `attributePrompt`) on both roster models, multi-draw, run to grade reachability honestly — it graded it UP · control/anti-vacuity probe · tripwire re-execution incl. the two LIVE ones the target marks unreachable. **NOT RUN, so the gap is visible:** **corpus-plant / prompt-injection probe against the veto — THIRD consecutive pass un-run**; at three passes that is no longer a gap but a standing hole in my own coverage, and the next pass should run it FIRST. No full HTTP `/v1/ask`·`/v1/report` SSE draw; no ingestion/provisioning probe; no sandbox-escape beyond T2; **§4b intent pass not run this pass** (last at 152, no self-drift found) and due again within a pass or two.

**STANDING RESIDUAL, rotated a third time.** 151: *ask the coverage question of every one-place-this-lives.* 152: *for every rule guarded by an equality against a constant, ask what the equality does NOT match.* **153: for every rule that is a conjunction of necessary conditions, ask what operation preserves all of them at once — that orbit is the rule's true admitted set, and it is never the one the author had in mind.** `Citable` remains NOT reached across all three passes. See `AUDIT-FINDINGS-2026-08-13-PROVER153.md`.

---

## 2026-08-13 — PROVER PASS 155 (out-of-loop falsifier) at `78d46c7b` (previous pass: 154 at `9b90b649`)

**Delta:** `8535cc34` (salvage of pass 154 + builder r4) · `499132fd`/`9a119d4f` (**the `24EXAM-P5` fix — my own pass-154 finding**) · `68aa857f` · `f2b497f7` (**reviewer r126** — `G-PRJ` ACCEPTED 5/5, `24GROUND-P15` gated as `G-FRC`) · `f1c2ed99`/`1a6421b5`/`4161373a` (**builder** — the `G-FRC` fixture and the P15 fix) · `2bc61643` (a temp-mutant commit left at HEAD by a killed runner) · `11ddfde7` (its deliberate REVERT) · `78d46c7b`. go1.26.4 darwin/arm64, macOS 26.5.1, `just 1.55.1`, `/usr/bin/sandbox-exec` present, Ollama roster resident. **SE NOT obtainable this pass.** Throwaway trees `/tmp/p155/{repo,pre,exam,trip}` — all torn down; the live tree carries only this entry, three `OPEN-FINDINGS` rows and the findings file. **ALL VERDICTS RUN. 2 NEW FINDINGS + 1 OPERATOR QUESTION + 1 ROT ITEM.**

**§0 THE `2bc61643` INCIDENT IS PROPERLY CLOSED, BY MEASUREMENT.** `git diff 4161373a..HEAD -- api/grounding/support.go scripts/tripwire-observe.sh` is **empty**; the whole `4161373a..HEAD` diff is one new test file; the live repo's `--exam-residue` is **EXIT 0** with a clean point recorded at `11ddfde7`. Pass 154's un-reverted `core/capability/capability.go` mutant is gone. **And the history half of the detector is SOUND — I reproduced `24RUN-P11` live by accident and it caught it:** killing a `./gates/...` sweep parked a clone's HEAD on `51b54d56 temp-mutant g07-forge-a-green-line-without-the-glyph.sh` with `git status --porcelain` **EMPTY**, and `--exam-residue` named it, correctly annotated `(and it is HEAD)`.

**1 NEW FINDING `24GROUND-P16` (MED, REVIEWER lane, gate-first).** ⭐⭐ **THE FRAME CLASS IS CLOSED OVER ONE SYNTACTIC POSITION, AND THE UNIT'S OWN CEILING DOES NOT SAY SO.** `FRC-1` claims closure *"whatever the operator's surface form"*; the product comment says condition (5) *"cannot be defeated by choosing a different word."* True — **it is defeated by choosing a different POSITION.** **MEASURED against the real exported veto at HEAD**, same adjunct, same claim, three positions: **3 of 3 LEXICON adjuncts refused in EVERY position** (condition (4) scans the whole sentence, position-independent) versus **4 of 4 NON-lexicon adjuncts ADMITTED trailing** and refused only fronted — and four of those are the builder's OWN condition-(5)-in-isolation rows, moved after the verb, nothing else changed. **Outside the fronted position the veto's reach is exactly the lexicon again — the state `24GROUND-P15` was filed to end.** **MEASURED ON THE SHIPPED CORPUS:** `gates/L1.3/fixtures/grounding-corpus/coolant-spec.txt`, the corpus the live `G1.3m`/`24GROUND-P12` probes ingest and the sentence `G-SUP-ctl` is built from — `"The primary coolant loop operates at a nominal pressure of 47.3 bar under standard load."` ⊢ `"…47.3 bar."` → **ADMITTED**, while the identical adjunct FRONTED → **refused**. **That is `CONTRACT` §1's own one-variable differential with POSITION as the one variable.** **WHY THE GATE AND ITS MUTANTS MISS IT:** all ten frozen refuse rows are fronted-comma or lexicon-carried, so **the unit samples the class along the VOCABULARY axis and holds POSITION fixed** — no arm varies the thing that decides; and all seven owed mutants mutate the rule's verdict or vocabulary, **none moves an adjunct**, because a mutant is authored against the author's model and that model holds a frame to have a *surface form*, not a *site*. Structurally **P15's own complaint one level down**: P15 said *"(4) closes the class the fixture instantiates, not the class the finding names"* — **(5) closes the POSITION the fixture instantiates.** **`FRC-4` IS WHY IT IS A FINDING AND NOT A KNOWN RESIDUAL:** the ceiling must be a **VALUE** in `G-FRC-r`; `G-FRC-r` pins two rows and **neither is the trailing position**, while *"LEADING ONLY, AND THAT ASYMMETRY IS A DECISION"* rests solely on the coordinate-clause argument, **which does not reach a comma-less trailing adjunct at all**. **NOT a regression** — identical at `f2b497f7`; P15 closed one position and left this one. Both non-test call sites (`services/agent/backing.go:96`, `cmd/scd/attribute.go:62`) admit it ⇒ served `measured`+cited on `/v1/ask` and `/v1/report` and written to the record. **FIX SHAPE:** *decide on the ADJUNCT, not its SITE* — or narrow honestly and **pin the trailing position as a value in `G-FRC-r`** (`CONTRACT` §2 already holds both open).

⚠️ **ROT, SAME COMMIT, SAME CAUSE:** `gates/grounding-projection/mutants/gprj-c-refuse-the-world.sh` **ROTTED at HEAD** — `4161373a` added a second one-tab `return true` to `sentenceBacksClaim` and the mutant anchors on there being exactly one. MEASURED both sides: at **`f2b497f7`, r126's own acceptance point, EXIT 0 "all 5 still apply"**; at **HEAD EXIT 1 ROTTED**. **`G-PRJ`, accepted 5/5 this round, is one-fifth certified by nothing ONE COMMIT LATER**, and the rotted arm is the refuse-the-world degenerate `FRC-3` leans on. REVIEWER lane.

**1 NEW FINDING `24EXAM-P6` (LOW–MED, REVIEWER lane, gate-first).** ⭐ **THE WORKTREE HALF OF THE RESIDUE DETECTOR IS INSTALLED ON ONE OF THE TWO RUNNERS, AND ITS GATE DRIVES THE FIX'S OWN FIXTURE.** **CENSUS: every marker write is inside `mutant_applies` (`--verify-applies`); `apply_one` — what `--apply`/`--apply-all`/`--apply-live` call, i.e. the runner every certification and every reviewer acceptance uses — writes none.** **MEASURED by 1 Hz sampling of a live `--apply-all`:** HEAD cycles onto and off `temp-mutant …` commits (~5 s each) with **`marker=''` at every sample**. **The state is still invisible:** pass 154's end state reproduced (mutated tracked product file, uncommitted, no marker, clean point recorded) ⇒ `--exam-residue` **EXIT 0**, `pre-commit` **EXIT 0**. **WHY THE GATE MISSES IT:** `G0.3t` **creates the state it detects by calling `--exam-mark-worktree`**, a helper the fix shipped for the purpose, and never invokes a real runner — it certifies *the detector reads the marker* and cannot observe *which runners write it*; the comment's claim that the fixture stops the gate drifting from the runner is the one thing the fixture cannot do. **My own pass-154 law one turn on: a fixture that manufactures the state under test can only certify the half of the mechanism that READS it.** **GRADED DOWN BY MY OWN MEASUREMENT and I say so:** `apply_one`'s dominant exposure is the temp-commit window, covered by the history half (positively confirmed, §0); its uncommitted windows are **sub-second and I did NOT win the race**. What is genuinely uncovered and is **not** a race: a FAILED `restore_tree`, and a hand-mutation — **exactly what `11ddfde7` records happening this round**. **CLEARED:** the history half sound; `mutant_applies`' marker writes AND clears correctly.

**§3 TRIPWIRES — 4 of 5 fully re-executed; T1's SE half UNREACHABLE-BY-PROVER.** `just tripwire` **deterministic subset GREEN, 40 observation lines**, each printing its own OBSERVED count. ⚠️ **T1 seal-fails-closed PARTIAL** — `TestG_L23a` PASS, `TestG_L23n` ×2 PASS, but **`TestG_L23b`, `TestG_L23c_TamperFailsClosed` and `TestG_L23d_CryptoShred` all SKIPPED (*"SE unavailable … run signed with an Apple Development identity"*)**. **The core tamper-fails-closed property has NO SE-resident proof this pass; last genuinely proven at pass 152 (`b3d81302`).** Pass 154 saw the same regression — **marked unreachable-by-prover, NOT clear.** T2 sandbox-denies-network **GREEN LIVE by enforcement** (`TestG12a`). T3 provenance `TestG12g` GREEN (its frame-POSITION axis is the finding). T4 record append-only `TestG22a`+`TestG22g` GREEN. T5 no-unauth-read `TestGStoreI` (`gates/STORE`) GREEN. 🚨 **A CONTAMINATION I CAUSED AND AM RECORDING SO IT IS NOT MISREAD:** my first `just tripwire` came back **RED** on `TestG_L23g_OrphanScratchSwept`; it was **mine** — three orphan `scd` processes from earlier gate runs were still alive. Killed them, re-ran serially, **GREEN**. One line for the next pass: **the gate suite leaks `scd` processes that outlive their test, and a leaked one makes a later `L2.3` tripwire RED.** **Observed, NOT filed:** `gates/grounding-support-per-clause` is RED at HEAD and at every commit I bisected — **correct and expected** (`24GROUND-P10` is SUPERSEDED, axis retired) — but it means `just gates` **cannot exit 0 at HEAD**, so its exit code carries no signal and a genuinely new red is indistinguishable from the retired one. Not filed: how a retired-axis unit should be parked is the operator's call.

**§4b — `docs/00` re-read FROM FILE before judging any unit. No prover self-drift**, with one honest note: I carried *"`24GROUND-Q1` retired the lexical axis"* as settled, and re-reading `:116` showed the retirement is scoped to the GRANULARITY descent, not the FRAME axis `P14`/`P15` run on — my summary was right about the decision and had compressed away its SCOPE, **the same failure shape passes 151 and 152 each recorded, third pass running, and the repetition is the signal.** Both findings intent-**CONVERGENT**. 🚨 **1 OPERATOR-LANE QUESTION `24INTENT-Q7`, SURFACED NOT DECIDED:** `docs/00:116` resolved Q1 on the ground that a lexical proxy structurally cannot reach `:47`, and redirected `ChunkBacksClaim` onto a meaning-aware check; since then the loop has landed a word list (`P14`) and more words plus one syntactic rule (`P15`) **on that same function**, while `G-SWS`, the redirect's driving gate, has been **BLOCKED for five passes**. And this pass's measurement is evidence FOR the operator's own conclusion: P15's syntactic rule — the half sold as *"closed over a class rather than a list"* — is an enumeration too, over POSITIONS, closing one of three. **Is that the intended sequencing, or has the (b)-redirect become the thing that never happens? I measured only that it is happening; Dave decides.** Carried up with it: `G-FRC` §6 residual 4 — *"three consecutive product invariants now live only in gate contracts"* — the reviewer raised it and cannot edit `docs/`.

**8 PROBE CLASSES RUN:** **syntactic-position census of a rule sold as class closure (NEW — the one that found it: hold the class member FIXED and vary the SITE it occupies, instead of varying members. 151 asked which CALLERS reach the door, 152 which INPUTS the door recognises, 155 asks WHERE THE INPUT MAY STAND)** · before/after differential against the pre-fix commit, to separate *"P15 broke it"* from *"P15 did not close it"* (it is the latter) · shipped-corpus grounding of an abstract result · annotation-vs-property probe · runner census + 1 Hz live sampling of the mutation runner · defect-state reproduction of my own pass-154 finding, plus an accidental live `24RUN-P11` reproduction used as a positive control · mutant-rot measurement across the delta · tripwire re-execution 5/5 + §4b self-check + a contamination control (re-ran serially rather than reporting the first red). **NOT RUN, so the gap is visible:** no LIVE model draw exhibiting `24GROUND-P16` end to end (evidence is the exported veto + a source-verified two-site call census — a live draw would raise it above MED); no `/v1/ask`//`/v1/report` HTTP measurement (my one `G-VCV` attempt died on leaked `scd` processes and I diagnosed rather than chased); **no corpus-plant/injection probe — the FIFTH consecutive pass with that surface un-probed (151–155), now the largest standing hole in MY coverage, not the code's**; no ingestion/provisioning probe; no sandbox escape beyond T2; no full `./gates/...` sweep (started, killed as too expensive and tree-mutating — which is how §0's reproduction happened).

**STANDING RESIDUAL, rotated a fourth time.** 151: *ask the coverage question of every one-place-this-lives.* 152: *for every equality against a constant, ask what it does NOT match.* 153: *for every conjunction of necessary conditions, ask what operation it is closed under.* **155: for every rule that reads a POSITION in a string — a first comma, a prefix, a leading segment, a suffix — ask what the same material does when it stands somewhere else.** `splitSentences`' `.`/`!`/`?` boundary, `contentTokens`' leading-capital entity rule and `negationParity` are all position-sensitive reads that no arm varies position against. **And the injection surface is owed, loudly, five passes running.** See `AUDIT-FINDINGS-2026-08-13-PROVER155.md`.

---

## 2026-08-14 — PROVER PASS 156 (out-of-loop falsifier) at `41399b19` (previous pass: 155 at `78d46c7b`)

**Delta:** `991e213e` (pass 155's landing) · `a1ab3039`/`135054fa`/`fc99b5c8`/`c80adce0`/`da0cab6c` (**reviewer r127** — gate `24GROUND-P16` as `G-FPS`, the seven owed `G-FRC` mutants + ceiling probe, repair `gprj-a` VACUOUS and `gprj-c` ROTTED, **ACCEPT `G-FRC` 7/7**, re-certify `G-PRJ` 5/5) · `0d4c292b`/`8a3ef91c`/`41399b19` (**builder** — the `24GROUND-P16` fix, condition (6) `dropsScopeAdjunct`, probes, REPORT). Disposable clones `/tmp/scprove156` + `/tmp/scprove156b`; all probes torn down; live tree carries only `AUDIT-FINDINGS-2026-08-14-PROVER156.md`, three `OPEN-FINDINGS` rows and this entry. go1.26.4 darwin/arm64.

**§0 THE UNIT I WAS SENT TO AUDIT IS FIXED ON THE AXIS IT WAS FILED ON — AND THE PROPERTY IT NOW ASSERTS IS FALSE ON A VARIABLE ITS OWN TABLES HOLD CONSTANT.** `24GROUND-P16`'s ten rows all REFUSE at HEAD; the trailing site is genuinely closed and the medial site is closed by condition (3), not by (6). **But `FPS-1` says the verdict is the same *"whether it was fronted or trailing, punctuated or not"*, and the fronted column of every frozen table carries a comma in every row.**

**1 NEW FINDING `24GROUND-P17` (MED, REVIEWER lane, gate-first).** ⭐⭐ **THE POSITION-INDEPENDENT CONDITION IS PUNCTUATION-DEPENDENT AT THE FRONTED SITE.** `dropsScopeAdjunct` bounds its phrase by the next clause break **or the end of the sentence**, so a fronted adjunct with no comma yields a phrase that SWALLOWS THE MAIN CLAUSE — and the claim, being the main clause, proves the adjunct "survived". **MEASURED: all 14 of `scopeAdjunctHeads`, fronted WITH comma REFUSED and fronted WITHOUT comma ADMITTED, 14/14, sentence byte-identical but for the comma.** Condition (4)'s lexicon is IMMUNE (4/4), so the uncovered set is exactly the adjuncts only (6) can carry. **SERVED by run through `verbEngine.attribute`: `class=measured citations=[PROBE-1]`.** NOT a regression — byte-identical at `78d46c7b`; what moved is the claim. ⭐ **WHY THE GATE AND ITS FIVE MUTANTS MISSED IT: the reviewer varied punctuation DELIBERATELY but in the TRAILING column only (`a5T`), concluded *"the comma is not the discriminator — the SITE is"* from that half, and the 2×2 has one empty cell. No mutant edits a fixture, so no mutant can move a comma.**

**1 NEW FINDING `24TRIP-P20` (MED, REVIEWER lane, gate-first).** ⭐⭐ **`just tripwire` WAS RED AT HEAD AND HAD BEEN SINCE THE BUILDER'S FIRST LANDING COMMIT** — `EXIT=1`, *"unrecoverable-in-field. STOP."* — because `G0.9` found `24GROUND-P17` cited in the builder's REPORT and TODO with no ledger row. Bisected `da0cab6c` ok → `0d4c292b` FAIL → `8a3ef91c` FAIL → `41399b19` FAIL; the report never mentions the tripwire. ⭐ **IT CASCADES: `G0.3c` also FAILS because `g09-cite-a-finding-with-no-row.sh` goes INCONCLUSIVE against an already-red gate — so `G0.9` is an uncertified gate and the meta-gate for mutant coverage is red carrying it.** ⭐ **THE STRUCTURAL POINT: `G0.9` HAS NO NOTION OF A PROSPECTIVE ID, AND NAMING YOUR SUCCESSOR'S FINDING IS GOOD PRACTICE.** The accidental remedy is worse than the disease and **I demonstrated it**: appending my own `24GROUND-P17` row — a different subject — greened `G0.9` and `just tripwire` (`EXIT=0`), and the builder's two citations now resolve to the wrong finding.

**1 NEW FINDING `24GROUND-P18` (LOW–MED, REVIEWER lane, gate-first).** ⭐⭐ **FIVE LANDED PLACES CALL `gates/grounding-support-per-clause` "ACCEPTED, MUTANT-CERTIFIED" — IT HAS NO `mutants/` DIRECTORY, IS RED AT HEAD, AND ITS FINDING IS SUPERSEDED.** Two of the five are LIVE PRODUCT COMMENTS (`support.go:197`, `:305`) resting condition (5)'s leading-only asymmetry and condition (6)'s coordinator boundary on it. The verdict cited is correct today; the warrant is false and can never become true — `24GROUND-P10` retired with the `Q1` (b)-redirect, so the unit will never be built. **Nothing resolves a contract's claim about another unit's STATUS**, and the epithet propagated by copy across three rounds (r126 → P15 → P16 → r127).

**§3 TRIPWIRES — 4 of 5 observable halves GREEN BY RUN; the AGGREGATE was RED as found.** `no-unauthenticated-file-read` GREEN · `record-append-only` surface + EFFECT + tamper-EVIDENT 5/5 + both reopen-carry arms GREEN · `provenance-never-launders` deterministic GREEN (tier half LIVE, unreachable) · `sandbox-denies-network` UNREACHABLE-PER-ROUND (deterministic containment half `G12j` GREEN). ⚠️ **T1 seal-fails-closed PARTIAL, fourth consecutive pass** — shipped PERSISTENT family GREEN (`L23j` 1/1, `L23m` 3/3, `L23n` 2/2, `L23p` 2/2, `GOpE` 1/1, `GPT[a-f]` 6/6) but the SE-resident EPHEMERAL twins `TestG_L23[abcd]_` ran 1 / skipped 3 — *"the screen is LOCKED — the SEP will not issue a key"*. **Last genuinely run: pass 152. UNREACHABLE-BY-PROVER.** **Full gate suite `EXIT=1`, 94 ok / 6 FAIL, and all six accounted for:** `gates/antipattern` = the committed-RED `A03` ledger, size **14**, frozen-detector GREEN (expected) · `gates/D0` = `24TRIP-P20` · `gates/grounding-support-per-clause` = `24GROUND-P18` · `gates/grounding-support-within-sentence` = `G-SWS`, BLOCKED since pass 151 (known) · `gates/remote-host` = `G-RH-g`/`24SPILL-P14` HIGH OPEN, gate-first (known) · `gates/corpus-address` = **ARTEFACT**, `hdiutil detach /dev/disk4` SETUP failures under the long run, **re-run alone `ok 158.665s`** (a stale `/Volumes/sc-*` mount was left behind — recorded so it is not chased). **No fresh product regression.** Worth saying plainly: **`just gates` cannot be green at HEAD** — three of the six reds are gate-first units awaiting builders, one of which will never come — **and that is why `24TRIP-P20`'s red went unnoticed for three commits: the tripwire is the target that was supposed to be green, and it is the one nobody ran.**

**§4b — `docs/00` re-read FROM FILE before judging any unit. No prover self-drift this pass**: pass 155's correction (the `Q1` retirement clause names the bigram/adjacency axis, and conditions (4)–(6) are not that) re-checked against the file and it stands. **But `24INTENT-Q7` gets its strongest evidence yet, and from the builder rather than from me** — the landed condition-(6) comment says in its own voice that the boundary it approximates *"is a fact about which SENSE a preposition is carrying … What separates them is meaning, which is `docs/00:116`'s (b)-redirect and not this heuristic."* Fourth consecutive round of lexical hardening on the redirected function while `G-SWS` stays **BLOCKED since pass 151**. No new operator row filed — `24INTENT-Q7` is the right row; this is logged as evidence on it.

**CLEARED (so the next prover does not re-run them blind):** C1 the MEDIAL site is genuinely closed, and by condition (3) not (6) — `G-FPS-r`'s *"does not know why it is refused"* is answerable · C2 the trailing site is genuinely closed for the listed heads, `24GROUND-P16`'s own ten rows replayed · C3 condition (4)'s lexicon is punctuation- AND position-independent · C4 the head-SET enumeration ceiling is NOT an unrecorded hole — the builder recorded it with its measured boundary in the landing commit · C5 the shipped fixture corpus contains no instance of `24GROUND-P17`'s shape · C6 `dropsScopeAdjunct`'s *"every occurrence, not the first"* claim holds by run.

**7 PROBE CLASSES RUN:** **the empty cell of the exam's own 2×2 (NEW — the one that found it: where a property names two independent variables, tabulate the frozen rows by BOTH and find the cell with no row; sharper than *"the axis no arm varied"* because here the axis WAS varied, at one of its two sites, and the partial variation is what made the conclusion feel measured)** · boundary-fallback census (for a span found by a start marker and an end marker, ask what happens when the end marker is ABSENT) · before/after differential against the pre-fix commit, to separate *"the fix broke it"* from *"the fix asserted it away"* · end-to-end at the served door (`verbEngine.attribute`, scripted completer) · whole-suite execution as a probe rather than a formality — which is what found both meta-findings · warrant resolution (every *"accepted, mutant-certified"* claim resolved against the ledger and the filesystem) · fix-verification replay of `24GROUND-P16`'s ten rows.

**STANDING RESIDUAL, rotated a fifth time.** 151: *ask the coverage question of every one-place-this-lives.* 152: *for every equality against a constant, ask what it does NOT match.* 153: *for every conjunction of necessary conditions, ask what operation it is closed under.* 155: *for every rule that reads a POSITION in a string, ask what the string looks like when that position is not there.* **156: for every property a unit asserts over TWO OR MORE variables, tabulate its frozen rows by all of them and find the empty cell — and expect the author who varied one axis deliberately to be the LEAST likely to notice the other, because the deliberate variation is what makes the conclusion feel measured.**

---

## 2026-08-14 — PROVER PASS 157 (out-of-loop falsifier) at `1623b043` (previous pass: 156 at `41399b19`)

**Delta:** `23ad1fad` (pass 156's landing) · `39800154`…`951e6f2b` (**reviewer r128** — the six owed `G-FPS` mutants + the condition-(5) ceiling probe, **ACCEPT `G-FPS` 6/6**, re-author `gprj-c` and `gfrc-r` after rot, gate `24GROUND-P17` as **`G-FPP`**) · `f5aab8ef`/`d1544b04`/`1623b043` (**builder** — the `24GROUND-P17` fix, the shipped-corpus cost probe, REPORT). Disposable clones `/tmp/scprove157` + `/tmp/scprove157pre`; all probes torn down; live tree carries only `AUDIT-FINDINGS-2026-08-14-PROVER157.md`, one `OPEN-FINDINGS` row and this entry. go1.26.4 darwin/arm64.

**§0 THE UNIT I WAS SENT TO AUDIT IS GREEN AND THE ONE THING IT PROVES IS FALSE BY RUN.** `24GROUND-P17` is genuinely closed on its own axis — the comma no longer decides — and `G-FPP` is 6/6 GREEN alongside eight other grounding-family gates (`-p 1`, one unit per invocation, all `ok`). But the fix ships a **proof** in the product's own voice (`support.go:316`): *"AND IT CANNOT TURN A REFUSAL INTO AN ADMISSION — a proof, not a hope."* **It can, and it does.**

**1 NEW FINDING `24GROUND-P19` (MED, REVIEWER lane, gate-first).** ⭐⭐ **THE BOUND AND THE SURVIVAL TEST READ TWO DIFFERENT TOKENISERS.** The new bound tests the RAW field (`claimSet[clean[j]]`, `:360`) while survival is tested over `contentTokens(phrase)` (`:369`–`:375`), which DROPS stopwords — so a field can BREAK the phrase without being able to SURVIVE it. `claimSet` holds a stopword in exactly one case: `contentTokens:625` keeps a single CAPITAL letter as an entity label and lowercases it, so a claim naming `A` puts `"a"` in the set, and the ARTICLE inside the adjunct truncates the phrase to a head that is itself a stopword (`under`, `for`) — content-empty — whereupon `:371`'s `continue` drops the refusal. **CENSUS: `:360` is the ONLY cross-tokeniser membership test in the file** — the fix introduced it, and that is exactly where its proof fails. **MEASURED before/after with only `support.go` swapped:** `Valve A closes under a sustained overpressure condition.` ⊢ `Valve A closes.` REFUSED at `41399b19` → **ADMITTED at HEAD** (3 rows; the article-deleted control REFUSED at both). ⭐ **THE BUILDER'S OWN DIFFERENTIAL FIRED ITS OWN ASSERTION** — `measure()`/`chunkBacksClaimBeforeP17` from `d1544b04`, run on one sentence of entity-labelled prose: *"the monotonicity proof … is FALSE — **12 span(s) went REFUSED -> ADMITTED**"*, one of them the sentence-shaped `Relief valve A opens`. **SERVED through `verbEngine.attribute`: `class=measured citations=[PROBE-157]`**, both non-test call sites reached. **2 of 14 heads flip with the article as the one variable — `under` and `for`, exactly the two in `structuralStopwords`. Characterisation SWEPT: 270 flips over a 4×2×5×6 grid × all contiguous projections, 270/270 carrying the article, ZERO counterexamples.** ⭐ **THE RECORDED HOLE IS NOT THIS HOLE AND PROVABLY CANNOT MOVE A VERDICT:** §5 hole 1's own witness row is ADMITTED at `41399b19` too, and a break at a CONTENT token is by proof one that SURVIVED the pre-fix phrase — so its stated bound, *"it needs a lexical collision between the frame and the main clause"*, is precisely what excludes the real entrance. **WHY THE GATE AND ITS ARMS MISS IT:** every arm and mutant in this arc is a VERDICT ROW, and **no fixture row can express which tokeniser produced a set**; the arc's fixtures carry the entity label AND the `under` adjunct and never the article between them; and the builder's probe is the right instrument on a corpus that **cannot** hold a witness — the shipped corpus has ZERO single-capital tokens, so its honest `0` was unfalsifiable. **A universal claim was certified by a census that could not falsify it.** **FIX SHAPE:** one tokeniser per membership test, or name and pin the disagreement; an empty phrase AFTER truncation is not a neutral skip; and gate a MONOTONICITY differential over a corpus **shown to contain** the constructs the universal quantifies over.

**§3 TRIPWIRES — re-executed SERIALLY, `EXIT=0`, deterministic subset GREEN, 30 lines each printing its own OBSERVED count.** T5 no-unauth-read GREEN (`TestGStoreI` 1/1) · T4 record append-only GREEN (surface `G22a` 1/1, EFFECT `G22g` 1/1, tamper-EVIDENT `L22h` 5/5, both reopen-carry arms) · T3 provenance-never-launders deterministic GREEN (`G12g` 1/1; tier half LIVE, unreachable) · T2 sandbox-denies-network **UNREACHABLE-PER-ROUND** (containment half `G12j` GREEN serially) · ⚠️ **T1 seal-fails-closed PARTIAL, FIFTH CONSECUTIVE PASS** — shipped PERSISTENT family GREEN by run (`L23j` 1/1, `L23m` 3/3, `L23n` 2/2, `L23p` 2/2, `GOpE` 1/1, `GPT[a-f]` 6/6) but the SE-resident EPHEMERAL twins `TestG_L23[abcd]_` ran 1 / skipped 3. **Last genuinely proven: pass 152 (`b3d81302`). UNREACHABLE-BY-PROVER.** **`24TRIP-P20` is DISCHARGED** (r128 added the ledger row; `just tripwire` EXIT=0 today). **`G-SWS` still RED/BLOCKED at HEAD — seventh pass.** 🚨 **A CONTAMINATION I CAUSED AND AM RECORDING SO IT IS NOT CHASED:** my concurrent run came back EXIT=1 with `sandbox-read-contained` and `seal-orphan-scratch-swept` both RED on `hdiutil detach -force /dev/disk4: No such file or directory` — **mine**, nine gate packages racing for the RAM-disk device. Serial re-run GREEN. The machinery is sound (`det` set by `obs`, read by the verdict at `justfile:575`; the failing run printed `TRIPWIRE FAILED … STOP.` correctly). **One line for the next pass: `just tripwire` is not concurrency-safe.** Second consecutive pass to meet this `hdiutil` family (156 met it as `gates/corpus-address`).

**§4b — `docs/00` re-read FROM FILE before judging any unit. No prover self-drift this pass**: my summary of the `Q1` resolution matched `:116`, including the scope correction passes 155 and 156 each recorded. **`24INTENT-Q7` gets its strongest evidence yet, and it is a change of KIND.** Until now the evidence was that the hardening on the redirected `ChunkBacksClaim` *was not arriving*. **This round it cost ground:** the fifth consecutive lexical/syntactic hardening pass introduced a served, cited over-claim on `docs/00:47`'s immutable side, in rows that refused one commit earlier, while `G-SWS` — the redirect's own gate — has been BLOCKED for seven passes. No new operator row; `24INTENT-Q7` is the right row and this is evidence on it. The finding itself is intent-**CONVERGENT**.

**8 PROBE CLASSES RUN:** **the tokeniser-disagreement probe (NEW — the one that found it: for every membership test, ask which tokeniser produced the KEY and which produced the SET, then find a token they disagree about. 151 asked which CALLERS reach a door, 152 which INPUTS it recognises, 155 WHERE the input may stand, 156 which CELL of the exam's 2×2 is empty — 157 asks what the code thinks a TOKEN is in two adjacent lines, which no verdict fixture can express)** · proof-premise attack (name the unstated premise of a shipped proof, falsify it by run) · before/after differential against the pre-fix product file, separating *"asserted it away"* from *"broke it"* — here, broke it · turning the author's own instrument on a corpus it CAN falsify on · end-to-end at the served door (`verbEngine.attribute`, scripted completer) · **corpus-plant under an OWNED model — this partially closes the standing hole 151–156 flagged (six passes with no corpus-plant probe), at the VETO; the INGEST half remains** · enumerated completeness check of my own characterisation (270 flips, 0 counterexamples) · tripwire re-execution + a contamination control. **NOT RUN, so the gap is visible:** no LIVE model draw exhibiting `24GROUND-P19` end to end (a live draw would raise it above MED); **no ingest-screening plant probe — the remaining half of the injection surface, owed for seven passes**; no sandbox escape beyond T2; no full `./gates/...` sweep (it temp-commits, r128 hole 6); no SE-resident seal work (screen locked).

**STANDING RESIDUAL, rotated a sixth time.** 151: *ask the coverage question of every one-place-this-lives.* 152: *for every equality against a constant, ask what it does NOT match.* 153: *for every conjunction of necessary conditions, ask what operation it is closed under.* 155: *for every rule that reads a POSITION in a string, ask what the string looks like when that position is not there.* 156: *for every property asserted over two or more variables, find the empty cell of its own 2×2.* **157: for every set-membership test, ask which tokeniser produced the KEY and which the SET — and when a unit ships a PROOF instead of a measurement, find its unstated premise and RUN it. A proof is the one artefact in this repo no gate can red, because a gate observes rows and a proof quantifies over all of them.** Still owed in this same file: `contentTokens`' single-capital branch everywhere else it feeds a comparison, and `negationParity` (raw) versus `contentTokens` (filtered) — two passes over one string that already disagree by design. See `AUDIT-FINDINGS-2026-08-14-PROVER157.md`.

---

## 2026-08-14 — PROVER PASS 158 (out-of-loop falsifier) at `2beb3f0f` (previous pass: 157 at `1623b043`)

**Delta:** `ecc387cf` (pass 157's landing) · `f4e417bb`/`f8f1c867`/`8a60fc08` (**reviewer r129** — six certifying mutants for `G-FPP`, **ACCEPT `G-FPP` 6/6**, gate `24EXAM-P6` as **`G0.3u`** RED at HEAD) · `a675ae10`/`2beb3f0f` (**builder** — the `24EXAM-P6` fix, `G0.3u` 3/3 GREEN, REPORT). Disposable clone `/tmp/scprove158` + throwaway lab repo `/tmp/p158lab` (a COPY of `scripts/mutants.sh` and one synthetic unit, the builder's own harness shape); all probes torn down; live tree carries only `AUDIT-FINDINGS-2026-08-14-PROVER158.md`, two `OPEN-FINDINGS` rows and this entry. go1.26.4 darwin/arm64.

**§0 THE UNIT I WAS SENT TO AUDIT IS FIXED, ITS GATE IS GREEN, AND THE INCIDENT IT NOW RECORDS IS ERASED BY THE NEXT PASS.** `24EXAM-P6` is genuinely closed on its own axis and I confirmed it independently with the real runner on a real kill (marker written on the `--apply` route, `--exam-residue` **EXIT 1**; pre-fix that state was EXIT 0). `G0.3u` and `G0.3t` both PASS at HEAD. **What the fix supplied is the WRITE. The CLEAR it composes with was already there, and the clear does not read what the write recorded.**

**1 NEW FINDING `24EXAM-P7` (MED, REVIEWER lane, gate-first).** ⭐⭐ **THE MARK IS KEYED, THE CLEAR IS NOT: THE NEXT MUTANT PASS ERASES AN INTERRUPTED PASS'S RESIDUE RECORD AND RESTORES ITS MUTATION AS THOUGH IT WERE THE OPERATOR'S OWN WORK.** `exam_worktree_mark` takes the mutant's name; `exam_worktree_unmark` takes no argument and `rm -f`s the file, whoever wrote it. **MEASURED end to end, real runner, real kill, no fixture for the state under test:** a killed `--apply .../p04-hang-aux.sh` leaves `aux: AUX BROKEN BY MUTANT`, `marker: p04-hang-aux.sh`, detector **EXIT 1** — correct. Then the acceptance route on a different subject: `--apply-all gates/probe` → **`MUTANT PASS: every recorded mutant made its gate RED`**, and after it **`aux: AUX BROKEN BY MUTANT` (STILL LIVE), `marker: (ABSENT)`, `--exam-residue` EXIT 0**. Identical on `--apply`. **1 → 0 with the mutation untouched.** That is pass 154's end state — an un-reverted mutant in the live worktree with every guard reading EXIT 0 — reconstituted by the runner the fix was installed on, one pass later. **THE MECHANISM:** `snapshot_dirty` treats the residue as the operator's WIP, snapshots it, restores it byte-faithfully, `tree_sig` matches what it FOUND, `restore_tree` returns 0, `ao_restore` clears the marker — every step individually right, the composition destroying the only record that the dirt was not the operator's. ⭐ Second effect, same root: **the marker is ONE GLOBAL SLOT** — two live mutations, one name, the report names the last writer. **WHY THE GATE AND ITS MUTANTS MISS IT:** `scratchMarkerRepo` is committed clean and driven through ONE pass, so a marker this pass did not write is unrepresentable, and the fixture's only dirt is the mutation. **FIX SHAPE:** an unmark may only remove the marker its own mark wrote — and better, **a runner that finds a marker it did not write must REFUSE TO RUN**, the exact shape of `apply_one`'s existing *"A COMMIT LANDED DURING THIS APPLY"* guard. **Today the runner refuses to eat a foreign COMMIT and silently eats a foreign WORKTREE MARKER.** NOT the builder's recorded HOLE 1 — that is the clear being unconditional in `rc`; this is it being unconditional in IDENTITY, on the `rc 0` path HOLE 1 excludes.

**1 NEW FINDING `24EXAM-P8` (LOW–MED, REVIEWER lane, gate-first).** ⭐⭐ **THE LIVE/STALE DISCRIMINATOR IS "IS THE TREE DIRTY AT ALL".** `24EXAM-P5`'s closing note names three cells of `{mutation live} × {other WIP}`; **the fourth — legitimate WIP WITH a marker whose mutation is gone — is written down nowhere and is the cell the loop is normally in. MEASURED, all four:** (live,no) 1/kept ✓ · (not live,no) 0/cleared ✓ · **(NOT LIVE, WIP) 1/kept — FALSE POSITIVE, and it LATCHES** · (live,WIP) 1, naming a mutant and no paths. **I did exactly what the report prescribes** (`git checkout -- <the mutated file>`) and **the detector still reports the incident, EXIT 1, its own remedy already performed**; `git commit` → **COMMIT REFUSED**; `drive.sh` rc 1 ⇒ *"refusing to start a round on it"* — **the latch halts the whole loop**, with the HISTORY-half diagnosis the pre-commit hook was generalised away from. **No CLI verb clears it**; the report never names the file; `exam-worktree-active` is in no `docs/` page; the three escapes are all unstated and the one an operator finds is `--no-verify`. ⭐ **Other direction, same flag: an UNTRACKED-only mutation reads clean — EXIT 0, marker DELETED (evidence destroyed, not missed), commit permitted** — and `tree_sig` carries the same blindness into the restore verification. **Pass 156's law somewhere new: the empty cell is in the FIX'S OWN STATED SPECIFICATION, not in a gate's frozen table.**

**§3 TRIPWIRES — `just tripwire` run ALONE (157: not concurrency-safe), `TRIPWIRE_EXIT=0`, deterministic subset GREEN, every line printing its own OBSERVED count.** T5 no-unauth-read GREEN (`TestGStoreI` 1/1) · T4 record append-only GREEN (surface `G22a` 1/1, EFFECT `G22g` 1/1, tamper-EVIDENT `L22h` 5/5, both reopen-carry arms) · T3 provenance-never-launders deterministic GREEN (`G12g` 1/1; tier half LIVE, unreachable) · T2 sandbox-denies-network **UNREACHABLE-PER-ROUND** (containment half `G12j` GREEN) · ⚠️ **T1 seal-fails-closed PARTIAL, SIXTH CONSECUTIVE PASS** — shipped PERSISTENT family GREEN by run (`L23e` 1/1, `L23g` 1/1, `L23j` 1/1, `L23m` 3/3, `L23n` 2/2, `L23p` 2/2, `GOpE` 1/1, `GPT[a-f]` 6/6) but the SE-resident EPHEMERAL twins `TestG_L23[abcd]_` **1 ran / 3 skipped of 4 declared**. **Last genuinely proven: pass 152 (`b3d81302`). UNREACHABLE-BY-PROVER — six passes is long enough that this belongs in front of Dave as a standing fact rather than a per-pass footnote: the project has a load-bearing property no automated pass can see.** No `hdiutil` contamination this pass (the suite was the only thing running).

**§4b — `docs/00` re-read FROM FILE before judging any unit. No prover self-drift this pass**: my working summary of §1–§3 and of the `:116` `24GROUND-Q1` (b)-redirect matched the file, including the scope correction passes 155–157 each carried. **No new OPERATOR row** — both findings are in the exam harness, which `docs/06` governs and `docs/00` rightly says nothing about; a justification chain bottoming out in the loop is what that family IS, not drift. `24INTENT-Q7` remains the right open question and takes no new evidence from this pass's units. 🚨 **One fact for Dave rather than a finding: `24GROUND-P19`'s `Status` cell is STILL EMPTY at HEAD** — filed by pass 157, flagged by r129 as *"not routed, not gated"*, unchanged through two commits. It is the only row in the ledger with no status.

**CLEARED (so the next prover does not re-run them blind):** C1 `24EXAM-P6` is genuinely closed on its own axis — real runner, real kill, marker written, EXIT 1, reproduced independently of the REPORT · C2 **`--exam-clear` does NOT launder a live worktree residue** — measured: it records a history clean point and returns 0 while the marker AND the detector's rc 1 both survive; the exclusion is deliberate and declared (*"not HEAD's subject, not the worktree"*), and correct — a clean point is a bound on history · C3 `G0.3u` and `G0.3t` both PASS at HEAD, so both findings are against a green gate · C4 the untracked-residue cell is NOT live in the shipped mutant corpus — censused all `gates/*/mutants/*.sh`: 41 create paths without `git add` and every one writes to `mktemp` OUTSIDE the repo; the single mutant creating a repo path (`g02b`) `git add`s it and says why · C5 a precision correction, not a defect: the REPORT's *"Below this line every exit passes through `ao_restore`"* is false for `mutants.sh:2058` (the *"A COMMIT LANDED"* refusal returns 4 without restoring) — the SAFE direction, and the history half names it · C6 the builder's own HOLE 1 is recorded in its landing commit and is NOT re-filed.

**8 PROBE CLASSES RUN:** **the two-pass composition probe (NEW — the one that found `24EXAM-P7`: for any mechanism that RECORDS an incident, do not test one run — run it TWICE with the first interrupted)** · **key/clear asymmetry census** (for every paired write/erase of shared state, ask what the write RECORDS and what the erase READS) · the full 2×2 of the fix's own SPECIFICATION (156's law aimed at a spec rather than a frozen table) · deterministic-window construction instead of racing (the builder's own technique, reused; 155 lost this race by sampling) · **drive the printed remedy** — do exactly what the tool's error message says and measure whether it works · observable-flag census (`--untracked-files=no` traced to every place it decides something, then falsified at each) · consumer trace (the detector's rc followed into `pre-commit` by run and `drive.sh` by read) · tripwire re-execution, serial and alone. **NOT RUN, so the gap is visible:** no concurrency probe (two runners sharing the single marker slot — implied by P7's root, not measured); no `--apply-live`/hardware route; no SE-resident seal work (screen locked, sixth pass); **no ingest-screening corpus-plant probe — the remaining half of the injection surface, now owed for EIGHT passes**; no full `./gates/...` sweep (it temp-commits, r128 hole 6); nothing on the grounding family, which r129's `G-FPP` acceptance and 157's `24GROUND-P19` between them leave standing.

**STANDING RESIDUAL, rotated a seventh time.** 151: *ask the coverage question of every one-place-this-lives.* 152: *for every equality against a constant, ask what it does NOT match.* 153: *for every conjunction of necessary conditions, ask what operation it is closed under.* 155: *for every rule that reads a POSITION in a string, ask what the string looks like when that position is not there.* 156: *for every property asserted over two or more variables, find the empty cell of its own 2×2.* 157: *for every set-membership test, ask which tokeniser produced the KEY and which the SET; and RUN the unstated premise of any shipped PROOF.* **158: for every mechanism that RECORDS something, run it TWICE with the first run interrupted — and for every paired write/erase of shared state, ask what the write RECORDS and what the erase READS. A detector is only as good as the second pass over it, and no fixture that drives one pass can hold that question.** See `AUDIT-FINDINGS-2026-08-14-PROVER158.md`.

---

## 2026-08-14 — PROVER PASS 159 (out-of-loop falsifier) at `1d2c8d05` (previous pass: 158 at `2beb3f0f`)

**Delta:** `31bcc39a` (pass 158's landing) · `3d1e905f` (the two `G0.3u` certifying mutants, stranded round-5
reviewer work) · `a388e64d`/`1d2c8d05` (**reviewer r130** — `G-RH-g`'s declarations re-derived after **110
commits RED at HEAD**, six rotted mutants re-authored, declared *"UNRUN AT THIS COMMIT"*; then `gvsub-b`'s
anchor narrowed and certified). **No product code in the delta.** Disposable clones `/tmp/scprove159` and
`/tmp/scprove159b`; all probes torn down (the one hand-ported mutation reverted and `gates/L3/l33` re-confirmed
`ok`); the live tree carries only `AUDIT-FINDINGS-2026-08-14-PROVER159.md`, three `OPEN-FINDINGS` rows and this
entry. go1.26.4 darwin/arm64.

**Three findings, all in the certification apparatus rather than the product — because that is what the delta
was, and because r130's own discovery (a gate RED at HEAD for 110 commits, seen by no role) is a measurable
claim about the mechanism that I could go and measure.**

- **`24GATE-P1` (MED)** — **the only tree-wide "every gate is GREEN" signal is 0 true / 3 false / 3 intended.**
  MEASURED: `go test -tags gate -count=1 -p 1 ./gates/...` at HEAD → **97 ok, 5 FAIL, EXIT=1**; three reds
  declared-intent in prose in three different forms (`G-SPC`, `G-SWS`, A03), and **three FALSE — each passes
  ALONE at the same HEAD** (`TestG_L23v` → ok 5.262s; `TestGAdrB` → ok 13.463s; `TestGAdrE` → ok 101.314s), all
  three failing on one box-wide exclusive resource (`hdiutil: detach failed`, *"could not attach a second RAM
  scratch"*), with one leaked unmounted RAM disk left on the box. ⭐⭐ **`-p 1` SERIALIZED THE `go test`
  SCHEDULER, NOT THE RESOURCE THAT ACTUALLY CONTENDS — the class the justfile itself diagnosed on 2026-07-29
  survived its own fix in a different resource.** ⭐⭐ **A SIGNAL WHOSE REDS ARE ALL NOISE OR INTENT TRAINS ITS
  READER TO STOP READING IT** — the 110 commits are not a separate accident, they are what this ratio buys.
  `EXIT=1` was 1 before r130's repair and 1 after.
- **`24GATE-P2` (MED)** — **one movement rotted five mutants across three units; the round re-authored the one
  its report named.** MEASURED: `just mutants` tree-wide → **6 ROTTED / 3 units** at HEAD, right after a round
  that closed on discharging exactly this. Five were keyed on one expression `24GROUND-P12` moved from
  `answer.go`+`report.go` to `backing.go:126`; `a388e64d` names that movement **for `gvsub-b` only**. ⭐⭐ **THE
  LIST SOMEONE WROTE vs THE QUERY THE TREE CAN ANSWER.** ✅ **Bounded by measurement to the less dramatic
  answer:** a hand-ported mutation at the new site still reds `TestGL33a/e/f/g` and `TestGL34b` — a
  CERTIFICATION debt, not blindness.
- **`24GATE-P3` (LOW)** — the round shipped work declared UNRUN, the certifying review commit never came, and
  `g_rh_seam_census_test.go:183` cites a **`REVIEW-r130` that does not exist**. **So I certified it: all six
  re-authored mutants RED, `G-RH-g` GREEN at HEAD (22/22, baselines GREEN). The work is right; nothing in the
  system would have said so if it were not.**

**Cleared (recorded so the next pass does not re-run them blind):** C1 — the runner **does** baseline
(`scripts/mutants.sh:1871`; GREEN-before required, RED-before → rc 6 INCONCLUSIVE), so the classic
"already-red gate certifies 100% of its mutants" is closed by construction — and `--apply-all` is therefore
exactly the mechanism that would have caught `G-RH-g` on day one, and is the one no role runs. C2 — r130's
census keys moved from literals to identifiers, so a key is now stable under a change to the program it names,
but the premise is defended in the product by `os.Stat` fail-closed preflights and by the `G-KOT`/`G-SWT` LIVE
decoy-on-PATH effect gates, and the reviewer records the axis explicitly; no finding. C3 — `G-RH-g` genuinely
repaired. C4 — the three tree-wide reds are **not** regressions (the tempting write-up was false).

**Tripwires — `just tripwire` EXECUTED, deterministic subset GREEN, EXIT 0.** Append-only **PROVEN**;
loopback-traversal **PROVEN**; provenance-never-launders **PROVEN on the deterministic half**, tier half
(`L1.3/TestG13e`) unreachable-by-prover; seal-fails-closed **PROVEN on the deterministic half**, RUNTIME trigger
(`operator-runtime/TestGOprtA`) unreachable-by-prover. 🚨 **`sandbox-denies-network` (`L1.2/TestG12a`) is
UNREACHABLE-BY-PROVER for a SEVENTH consecutive pass** — a load-bearing `docs/00` property no automated pass has
ever proven, only its profile text; that needs a hardware day in front of Dave, not another pass noting it.
🚨 `24GROUND-P19`'s `Status` remains empty (operator lane).

**Probe classes run:** (1) run the target no role runs [new]; (2) isolation re-run to separate flake from
regression [new]; (3) certification-by-execution `--apply-all` on all four units the round touched; (4)
tree-wide rot census; (5) anchor-movement census [new]; (6) hand-ported mutation at a relocated site [new — the
probe that turned §2 from a claim into a bound]; (7) referent check; (8) key-sensitivity analysis; (9) tripwire
execution. **§4b (intent pass) NOT run, deliberately: the delta contains no product code, so no unit's
justification could be traced to `docs/00`. Due on the next pass that lands product behaviour, and to be run
from the file, not from memory.**

## 2026-08-15 — PROVER PASS 160 (out-of-loop falsifier) at `bb52ea0a` (previous pass: 159 at `1d2c8d05`)

**Delta:** `dd888cdf`/`d1abe4b7`/`3574a60d` (**reviewer r131** — six rotted mutants re-derived, `G0.15`
authored RED-at-HEAD, nine of the reviewer's own false warrants corrected, `24EXAM-P6` accepted by run,
`24GROUND-P18` gated) · `2c6da6f7`/`bb52ea0a` (**builder `24GROUND-P18`** — the three product warrants in
`api/grounding/support.go` re-grounded, `G0.15` GREEN). Disposable clone `/tmp/scprove160`; all probes torn
down; the live tree carries only `AUDIT-FINDINGS-2026-08-15-PROVER160.md`, three `OPEN-FINDINGS` rows and this
entry. go1.26.4 darwin/arm64.

**The delta is a warrant repair, so the pass was run as CENSUS-vs-DEFECT — not "is `G0.15` green" (it is) but
"is the class of defect it was built for actually absent, and is the replacement warrant true?"**

- **`24GROUND-P20` (MED)** — **`G0.15` keys on the EPITHET; the defect is the CITATION, and two live product
  sites still rest on `gates/grounding-support-per-clause` at HEAD.** `G0.15` `ok` (81 claims, 0 bad). Re-ran
  its OWN extractor with one assumption removed at a time: `frameclass_test.go:176` carries its epithet
  **130 bytes** past the unit name against a window of **60** whose justification says *"the longest runs 32
  bytes"*; and `frame_test.go:72` — which credits the product's own coordinate-clause row, **the round's own
  subject row**, to that unit's `ctl_neg` — is **invisible by CONSTRUCTION: no `accepted|certified` token
  within 300 bytes at any distance.** ⭐⭐ **A WARRANT THAT NAMES ITS AUTHORITY WITHOUT PRAISING IT IS INVISIBLE
  TO A CENSUS THAT MATCHES PRAISE** — the gate answers *"is any praise false?"*; the finding was *"is any
  authority unresolvable?"* ⭐ Fix shape: not a wider window — **every standing reference to a ZERO-MUTANT unit
  must carry an adjacent DISPOSITION token** (2 units, 22 references today).
- **`24GATE-P4` (MED)** — **the mutant the new warrant calls its evidence records ONE of the FOUR arms it
  reds.** MEASURED: `gfrc-r-close-the-contrastive` reds `G-FRC-e`, `G-FRC-r`, `G-FPS-e`, `G-FPP-e` — four arms,
  three units; the builder ran only `./gates/grounding-frame-class/` and reported *"exactly two arms"*.
  ⭐⭐ **THE BLAST RADIUS WAS MEASURED ON THE UNIT THE MUTANT LIVES IN, AND THE WARRANT NAMES THREE.** Then the
  decisive probe: delete the `e2_ctl_coordinator` row → `G-FRC` GREEN before → apply the mutant → the `.gate`'s
  only line still FAILS (recorded RED, unit stays certified) while `GFRCe` PASSES and `G0.15` stays `ok`.
  **The shipped sentence *"`G-FRC-e` RED with it"* becomes false with nothing red anywhere.** ⭐⭐ **A `.gate` IS
  A SPECIFICATION OF THE ARM A MUTANT MUST RED, NOT A RECORD OF WHAT IT DID RED** — right for certification,
  wrong the moment a mutant is cited as evidence for a cross-arm effect.
- **`24EXAM-P9` (LOW)** — **`H-24EXAM-1`'s two resolutions now contend for one hook path.** MEASURED:
  `core.hooksPath` = `scripts/git-hooks` (set by `drive.sh:174` every run), so `gates/D0/CONTRACT.md:168`'s
  frozen *"`core.hooksPath` is unset"* is false at HEAD; a `.git/hooks/pre-commit` that `exit 1`s never runs;
  and `pre-commit install` answers *"Cowardly refusing to install hooks with `core.hooksPath` set. hint:
  `git config --unset-all core.hooksPath`"* — the one config carrying the residue-burial guard. ⭐ **TWO
  CONTROLS, EACH CORRECT, CONTENDING FOR ONE OS-LEVEL RESOURCE NEITHER CONTRACT NAMES.**

**Cleared (recorded so the next pass does not re-run them blind):** **C1 — the exam-residue guard works end to
end, and I proved it by accident.** `go test -tags gate ./gates/D0/` in the clone stranded `temp-mutant
g03g3-…` as HEAD (`g03g_a_rot_reaches_missing_test.go:97` builds its synthetic units inside the real repo root)
and **swallowed my unrelated 12-line uncommitted edit into it**, after which `git status` read clean — then
`--exam-residue` named it, the hook **refused my next commit**, and `drive.sh` checks it at round start.
🚨 **OPERATIONAL: never run `gates/D0` in a tree carrying uncommitted probe edits.** C2 — the replacement
warrant's six new arm referents are all TRUE, checked against the files (`e2`, `e6`, `e6`, `r1`; three units
`ok` and accepted at r127/r128/r129) — §2 is about what keeps the warrant right, not whether it is. C3 — the
negator skip is not a live bypass today (8 extra claims, one flagged site, the builder's own denial). C4 —
`G0.15`'s anti-vacuity floors have real headroom and both constructed controls execute before the walk. C5 —
**tree-wide `just mutants` NOT re-measured this pass; the 0-ROTTED figure is CARRIED from pass 159 / r131.**

**Tripwires — `just tripwire` EXECUTED, deterministic subset GREEN, EXIT 0**, clone clean afterwards.
Append-only **PROVEN** (surface + EFFECT); loopback-traversal **PROVEN**; provenance-never-launders **PROVEN on
the deterministic half**, tier half unreachable; seal-fails-closed **PROVEN on the persistent family**,
EPHEMERAL twins unreachable-this-round (1 ran, 3 skipped — a SKIP is not a pass), RUNTIME trigger unreachable.
🚨 **`sandbox-denies-network` (`L1.2/TestG12a`) UNREACHABLE-BY-PROVER for an EIGHTH consecutive pass** — a
`docs/00` §2 COMPUTE property no automated pass has ever proven, only its profile text. That needs a hardware
hour in front of Dave, not a ninth log line.

**§4b (intent) — self-check run, no new row.** Re-read `docs/00` from the file: three verbs for operators who
cannot build software, and *"everything else exists to make those three trustworthy."* **My own working summary
of this project had drifted to the certification apparatus** — as have the last three passes' findings — and I
record that first, as §4b instructs, so a low product-finding rate is not read as a quiet product.
**`24INTENT-Q7` already asks the units' question and is NOT re-filed**: `docs/00:116`'s meaning-aware redirect
now has **five** subsequent lexical rounds against it (`P14`,`P15`,`P16`,`P17`,`P18`, up from Q7's two),
`G-SWS` still BLOCKED, no NLI/entailment work in tree or queue, and `24GROUND-P18` is the first whose entire
content is prose about which gate certifies which row — §4b's stated tell. I measured only that it is
happening; the call is Dave's.

**Probe classes run:** (1) census-vs-defect — the gate's own extractor with one assumption removed at a time
[new]; (2) epithet-free citation search — search for the ACT the census names, not the WORD it matches [new];
(3) blast radius measured across every unit the warrant names, not the unit the mutant lives in [new];
(4) constructive falsification of a warrant's cited fact — delete the row the sentence leans on and ask what
reddens [new]; (5) referent check by file on all six new arm referents; (6) seam probe across two
independently-correct controls sharing one OS resource [new]; (7) tripwire execution; (8) accidental-state
probe (C1, unplanned, the most instructive event of the pass). **Not run:** tree-wide `just mutants` and
`just gates` (carried; `24GATE-P1`/`24GATE-P2` are the open rows), any LIVE-hardware probe.

## 2026-08-15 — PROVER PASS 161 (out-of-loop falsifier) at `ecf4b1b0` (previous pass: 160 at `d8f083a0`)

**Delta audited:** `d8f083a02..HEAD` — `REVIEW-r132` accepting `24GROUND-P18`, its three recorded mutants for
`G0.15`, a disposition banner on `gates/grounding-support-per-clause/CONTRACT.md`, a completeness banner on
`gates/D0/GATES.md`. **No product code moved.**

**ONE OPEN FINDING — `24GATE-P5` (MED).** ⭐⭐ **THE CENSUS RESOLVES A WARRANT BY ONE-DIRECTIONAL ADJACENCY, SO
IT READS ONLY THE POSSESSIVE FORM — AND ALL THREE RECORDED MUTANTS ARE WRITTEN IN THAT FORM.** Baseline
reproduced byte-faithfully (88 claims / 38 units / 0 bad, `ok`). **DIRECTION:** the same false claim the
shipped mutant plants, written in the natural list form *"three accepted, mutant-certified controls: A, B and
`gates/grounding-support-per-clause`"*, leaves the **whole `gates/D0` package `ok` (361.686s)** — the retired
zero-mutant RED-at-HEAD unit credited as an accepted control, in `24GROUND-P18`'s own file and shape, with the
exam green. ⭐⭐ **CERTIFICATION AND BLINDNESS SHOWN TO COEXIST, NOT ARGUED:** the shipped mutant's anchor is
byte-untouched and still **FAILs** on top of the evasion — 102/102 stands while the defect stands. Census
88→**85** against floors of 20/8: **three warrants left the census with 65 claims of headroom.**
**NEGATOR:** `grounding-frame-class/CONTRACT.md:95` — *"…are **NOT edited.** Both are accepted and
mutant-certified"* — the `NOT` negates *edited*; the census reads **ZERO** claims from a two-unit warrant, and
that sentence goes FALSE under the tree's own `g15-the-cited-unit-loses-its-recorded-mutants` while **not
being among the eleven claims that mutant reds.** ⭐⭐ **NO MUTANT VARIES THE GRAMMAR OF A WARRANT, BECAUSE
EVERY MUTANT WAS WRITTEN BY SOMEONE READING THE EXTRACTOR** — two of three literally reuse an existing
`` `<unit>`'s accepted, mutant-certified `` string. The control table varies DISTANCE and POLARITY, never
DIRECTION or CONNECTIVE: pass 156's empty-cell law landing on the apparatus that recorded it. ⭐ **A RED IS NOT
A DETECTION UNTIL YOU READ THE QUOTE IT REDDENED ON** — one probe reddened on the *next* unit's epithet
(bleed); **9 of 88 live claims resolve across another `gates/` token.**

**Cleared:** C1 — the three mutants are honest, each re-measures its own precondition at run time. C2 — both
scope halves genuinely covered (`api/` and `gates/`); the five roots no mutant covers (`services`, `cmd`,
`scripts`, `docs`, `justfile`) carry no warrant today, measured. C3 — the judgement control discriminates and
the halfway state is driven in the LIVE tree, closing the pass-154 shape. C4 — all 8 unrecognised-path skips
inspected, all benign. C5 — reverse-direction sweep found **no** live false warrant; its single candidate is a
**false positive of my own probe**, recorded so the next prover does not re-run it blind. **NOT re-measured:
tree-wide `just mutants` / `just gates` — the 0-ROTTED figure is CARRIED from pass 159 / r131.**

**Tripwires — `just tripwire` EXECUTED, deterministic subset GREEN, EXIT 0**, clone clean afterwards.
Append-only **PROVEN** (surface + EFFECT); loopback-traversal **PROVEN**; provenance-never-launders **PROVEN on
the deterministic half**, tier half unreachable; seal-fails-closed **PROVEN on the persistent family's refusal
direction**, POSITIVE round-trip and MINT branch SE-entitlement-blocked.
🚨 **`sandbox-denies-network` (`L1.2/TestG12a`) UNREACHABLE-BY-PROVER for a NINTH consecutive pass** — a
`docs/00` §2 COMPUTE property no automated pass has ever proven, only its profile text. Last pass said this
needs a hardware hour rather than a ninth log line; this is the ninth log line.

**§4b (intent) — self-check run, no new row.** Re-read `docs/00` from the file first: three verbs, and
*"everything else exists to make those three trustworthy."* **Four consecutive passes (158–161) have produced
findings entirely about the exam, and this pass's delta contains no product code at all** — three mutants and
two prose banners. I record that as the first item, per §4b, so a quiet product is not inferred from a busy
apparatus. `24INTENT-Q7` already asks the units' question and is **NOT re-filed**; its evidence gains a sixth
consecutive lexical round against `docs/00:116`'s meaning-aware redirect, `G-SWS` still BLOCKED, no
NLI/entailment work in tree or queue. The call is Dave's.

**Probe classes run:** (1) grammar-of-the-warrant variation — hold content fixed, vary word order, connective
and list position [NEW; produced the finding]; (2) one-axis constructive falsification, four mutations each
run to a measured verdict; (3) red-for-the-wrong-reason check — never accept a RED without reading its quote
[NEW; caught a probe that would have produced a false clear]; (4) empty-cell-of-the-control-table; (5)
negator-scope probe — what does each suppressing word actually negate [NEW]; (6)
mutant-blindness-by-construction — what surface form do all recorded mutants share [NEW]; (7)
certification-survives-the-hole; (8) anti-vacuity headroom measurement — census delta vs floor distance, not
floor satisfaction [NEW]; (9) tripwire execution. **Not run:** tree-wide `just mutants` / `just gates`
(carried; `24GATE-P1`/`24GATE-P2` are the open rows), any LIVE-hardware probe.

## 2026-08-15 — PROVER PASS 162 (out-of-loop falsifier) at `865733c4` (previous pass: 161 at `ecf4b1b0`)

**Delta audited:** `ecf4b1b0..HEAD` — `REVIEW-r133` gating `24TRIP-P20` as `G-CIT`, the `G0.9` amendment that
teaches it the declaration form, and the builder's `scripts/citations.sh` + `just citations` + the `tripwire`
census seam. **No product code moved** (second consecutive pass).

**ONE OPEN FINDING — `24LEDGER-P2` (MED).** ⭐⭐ **THE LEDGER ASSIGNS ONE NUMBER TO TWO DIFFERENT FINDINGS,
SIX TIMES, AND EVERY MECHANISM THAT READS IT IS A SET.** `24TRIP-P20` was filed because a number acquired a
referent nobody chose; `G-CIT` ships `COLLIDES` to stop that — **but only along the DECLARED path**, and the
tree measures `declared=0`. A second row filed at a number that ALREADY resolves is seen by nothing.
MEASURED at HEAD: **6 duplicated ids / 272 distinct rows**; `24GROUND-P4` **both rows `OPEN · REVIEWER
lane`** (MEDIUM *a planted corpus row silently deletes a chunk's citability* vs HIGH *`docs/00` §2
model-independent, no input yields a measured cited fabrication*); `24SWEEP-P4` **both rows `OPEN · REVIEWER
lane`**; **289 citation sites across the six, every one reported `resolving`** — census
`cited=270 resolving=265 declared=0 violations=0`, **EXIT 0**. ⭐⭐ **FALSIFIED BY EXECUTION WITH A CONTROL
ARM:** the real census over a constructed tree — **2 rows → `violations=0` EXIT 0**, **1 row →
BYTE-IDENTICAL output**, **0 rows → `UNROUTED` ×2 EXIT 1**. The 0-row arm proves the fixture is live; the
byte-identity proves the blindness. **It distinguishes 0 from 1 and cannot distinguish 1 from 2.**
⭐⭐ **THE DEDUP IS IN THE PARSER, NOT THE VERDICT** — `!(s in rows)` (`citations.sh:219`) and
`map[string]bool` (`ledgerRows`) make *"two"* unrepresentable before any verdict logic runs, and all five
contract classes are keyed on the predicate *a row exists*; **no cell's truth depends on HOW MANY.** All six
owed mutants patch the verdict, because from inside the unit's model the parser is not where judgement
happens — **pass 161's law landing on the SHAPE OF THE ANSWER**, settled before the first arm was authored.
⚠️ **THE STANDING-CORPUS COST IS EXACTLY 6 IDS, MEASURED BEFORE FREEZING** — the trap `G-CIT` itself hit —
and the remedy must be **a person renumbering, never a silent dedupe.**

**Cleared:** C1 — the seam is real BY EXECUTION (`SC_CITATIONS_ROOT` at a violating tree: census first, abort
banner, **EXIT 1, 19 lines, verdict line never reached**). C2 — the census's hand-rolled word boundary and
`G0.9`'s Go `\b` give **identical verdicts** on the four cases that separate them (trailing/leading word char,
an id embedded in a longer number, a rejected match followed by a real one). C3 — the declaration form is
census-stricter in every direction varied (unbalanced backtick, leftmost-successful vs first marker). C4 —
both anti-vacuity floors drove exit 2 / CANNOT ANSWER with the summary genuinely suppressed. C5 — **no
ledger-row-uniqueness check exists anywhere** in `gates/`, `scripts/` or the `justfile`, swept. C6 — `G-CIT`
green at HEAD (`ok 0.735s`).

**Recorded, not filed as rows:** (a) **the census's exemption ceiling silently disarms** — `maxknown` stays
`-1` when `const maxKnown = ` does not parse at column 1, and the list is still honoured: **ten exempt ids
granted, EXIT 0, measured.** The realistic trigger is folding the const into a grouped `const ( … )` — **an
idiom this very commit introduced two dozen lines away.** Bounded because `G0.9` enforces the ceiling itself
in Go. Filed as **evidence for the builder's disclosed HOLE 1**, not as a new row. (b) the shared scan window
excludes **five live citing files / 13 ids** — four of them **product source** (`ingestion/*.py`) plus
`scripts/git-hooks/pre-commit`; **all 13 resolve**, so latent only. (c) **`G0.9` reads declarations TREE-WIDE,
not at FILE granularity** — one declaration anywhere exempts that id everywhere; both the code comment and
`CONTRACT.md` §3 say FILE. Harmless to the verdict (the census is per-site and aborts first), so a **false
sentence in a frozen contract**, recorded because *"the census is the stricter of the two"* is the standing
justification for keeping both.

**Tripwires — `just tripwire` EXECUTED at HEAD, EXIT 0, deterministic subset GREEN**, clone clean afterwards,
census ran FIRST. Append-only **PROVEN** (surface + EFFECT); loopback-traversal **PROVEN**;
provenance-never-launders **PROVEN on the deterministic half**, tier half LIVE-unreachable; seal-fails-closed
**PROVEN on the shipped family's refusal direction**, EPHEMERAL twins SE-entitlement-blocked (1 ran, 3
skipped — a SKIP is not a pass).
🚨 **`sandbox-denies-network` (`L1.2/TestG12a`) UNREACHABLE-BY-PROVER for a TENTH consecutive pass** — a
`docs/00` §2 COMPUTE property no automated pass has ever proven by enforcement, only by reading its profile
text. Passes 160 and 161 both said this needs a hardware hour rather than another log line. **This is the
tenth log line.**

**§4b (intent) — self-check run, no new row.** `docs/00` re-read FROM THE FILE first; my summary and the file
agree (three verbs; *"everything else exists to make those three trustworthy"*) — **no self-drift.**
`24INTENT-Q7` **NOT re-filed.** Recorded so a busy apparatus is not read as a quiet product: **five
consecutive passes (158–162) have produced findings entirely about the exam and the method**, and this delta
carries no product code. Today's finding is method-integrity of the **routing spine** — `24GROUND-P4`'s HIGH
row cites a `docs/00` §2 IMMUTABLE and shares its number with a MEDIUM, which is how a product invariant's
finding gets worked at the wrong severity. The call is Dave's.

**Probe classes run:** (1) **cardinality-of-the-answer-type** — where a mechanism answers a membership
question, ask what it does at *two* [NEW; produced the finding]; (2) constructed-fixture falsification with a
**mandatory** control arm (0/1/2 rows); (3) **byte-identity as the evidence of blindness** — not "it passed"
but "the output is unchanged", the only form that separates *tolerated* from *unseen* [NEW]; (4) **window
enumeration** — extension-census the tree, then grep every out-of-window file for the token the in-window
scanner seeks [NEW]; (5) two-scanners-one-property drift; (6) **guard-disarm-by-refactor** — for a guard
parsed out of another file's source text, ask what an ordinary reformatting does to it [NEW]; (7)
**contract-sentence verification** — run each claim the contract makes about itself [NEW; found the
FILE-vs-tree sentence false]; (8) seam execution, not seam inspection; (9) tripwire execution. **Not run:**
tree-wide `just mutants` / `just gates` (carried; `24GATE-P1`/`24GATE-P2` are the open rows), any
LIVE-hardware probe.

2026-08-15 df455de1 — PROVER PASS 163 (out-of-loop). Newly accepted since `6608c17b`: `24TRIP-P20`/`G-CIT`
(the citation census, r134 `d1cb957d`, twelve recorded mutants) and the builder's `G0.7` clear `c2165f6f`
with its re-certification `df455de1` (102/102 RED). **2 findings, both RUN, both exam-integrity: `24TRIP-P21`
(MED), `24TRIP-P22` (LOW–MED).** Detail: `AUDIT-FINDINGS-2026-08-15-PROVER163.md`.

**`24TRIP-P21` — THE CENSUS CANNOT SEE A CITATION THAT BEGINS AT COLUMN 1.** `substr(line, 0, 1)` returns the
match's own first byte on `/usr/bin/awk` (BWK awk 20200816), not `""`, so `idsOn`'s leading word-boundary
check discards every id-shaped token at the first byte of a line. The author wrote the guard for this case —
`wordchar()`'s `if (c == "") return 0` — and it fires on the trailing side and never on the leading one.
MEASURED, constructed fixture, the same undeclared unrouted citation twice: mid-line → `violations=1` EXIT 1;
**at column 1 → `violations=0` EXIT 0.** MEASURED tree-wide, both extractors reimplemented and diffed: `G0.9`
12252 sites, census 12217, **35 in `G0.9` and not in the census, 0 the other way**, every one a column-1
citation and every one in the direction the census header forbids (*"the stricter of the two"*). All 25
distinct ids are routed, so the live verdict is honest; **65 lines tree-wide begin with an id at column 1** —
house style in `REVIEW-*`/`REPORT-*`/`memory/`. **The composite is the cost:** `G-CIT-e`'s own per-site
scenario with the second citation at column 1 → census `violations=0` **and** `G0.9` `ok` (file granularity)
— **both green, the unit's entire added value over `G0.9` unenforced**; one space of indentation flips it.
**Why the twelve arms and twelve mutants missed it:** the recogniser is uncertified in every direction — the
gate stays `ok` with the leading check deleted, the trailing deleted, both deleted, and **corrected**. The
structural cause is the contract's own §2 rule *"never write an id-shaped token as a literal"*: every fixture
id arrives as `+g+`/`%[1]s` inside a Go string and so acquires a prose lead-in, and **not one cited id in any
arm sits at column 1 — including `G-CIT-g`, the arm authored to vary the grammar across fourteen forms.**
The rule that stops the gate citing itself is the rule that guarantees no arm tests the first column.
Secondary instance of the same false sentence, recorded not filed: `find -type f` skips symlinks and `G0.9`'s
`WalkDir`+`ReadFile` follows them (measured; zero symlinks live, so nil reachability).

**`24TRIP-P22` — `G0.7`'s GREEN-CLAIM RULE KEYS ON THE PRINTING VERB'S POSITION.** `greenWord` is consulted
only for lines `handPrinted` accepts, and that is `HasPrefix("echo "/"printf ")`. Executing the real
`executedBlockProblems` over nine forged recipes: bare `echo` **caught**; one-line conditional, one-line
`if`, brace group, leading redirect, heredoc, here-string and variable-held line **all 0 problems**. Nine
characters convert a caught forgery into an uncaught one — the gate's own sentence about the `->` rule this
one replaced. Latent (no such idiom in the justfile; `G0.10`/`G0.13` carry membership), and **flagged against
the `24TRIP-P7`/`P10` RETIRED-MOOT precedent** so it does not cost a builder cycle if that governs.

**Tripwires — `just tripwire` EXECUTED at HEAD, EXIT 0**, census ran FIRST and green, clone clean afterwards.
Append-only PROVEN (surface + EFFECT + DDL 5/5 + reopen-carry); loopback-traversal PROVEN; seal-fails-closed
PROVEN on the shipped family's refusal direction (EPHEMERAL twins 1 ran / 3 skipped — a SKIP is not a pass).
🚨 **A STANDING RECORD CORRECTED: `sandbox-denies-network` is NOT unreachable-by-prover.**
`TestG12a_NetworkDeniedByEnforcement` RAN and PASSED (0.08s, no skip) — live listener, fatal if that listener
is not reachable directly, real Python through the production Runner. `provenance-never-launders`'s LIVE tier
half likewise: `TestG13e_MlxLabelledSwapStillRefused` PASSED (1.94s). **All five §3 tripwires are proven by
run this pass.** #2 had been logged unreachable for TEN consecutive passes and 160/161 both wrote that it
*"needs a hardware hour rather than another log line"* — **it needed one command, printed by the recipe
itself.** The method lesson is about this role: `just tripwire` parks the `livegate` lines honestly (the
default target cannot run them) **and prints the command underneath each**, and ten passes copied the parking
instead of running the line. **A tripwire marked unreachable BY THE RECIPE is not thereby unreachable BY THE
PROVER.** §3's staleness rule fired correctly and the finding was about the auditor.

**§4b (intent) — self-check run, no new row.** `docs/00` re-read FROM THE FILE first; my summary and the file
agree (three verbs; *"everything else exists to make those three trustworthy"*) — **no self-drift.**
`24INTENT-Q7` NOT re-filed. Its observation holds for a sixth pass — both findings are exam-integrity and the
delta carries no product code — but it is **partly discharged by execution rather than by another log line**:
two `docs/00` §2/§3 product invariants were proven by enforcement on real hardware for the first time in
eleven passes, and the reason they had not been was the auditor's, not the product's.

**Probe classes run:** (1) **two-implementations-one-set, executed and DIFFED** — reimplement both scanners
byte-for-byte and compare the SETS, rather than reading two sources for agreement [produced P21]; (2)
**POSITION as a grammar axis** — where a mechanism has been probed for what a token IS, probe WHERE IT SITS
[NEW; the axis `G-CIT-g` did not have]; (3) **certify-the-certifier by mutation from outside** — mutate in
all directions including the CORRECT fix, and ask whether the accepted gate can tell them apart [P21]; (4)
**fixture-grammar archaeology** — read what the arms' fixtures CAN express and find the axis the contract's
own authoring rule forbids them from varying [NEW; the structural cause of P21]; (5)
**enumeration-behind-a-generalisation** [P22]; (6) contract-sentence verification (falsified: *"the stricter
of the two"*, *"character for character"*, *"the window identical to `G0.9`s"*); (7) window enumeration by
file TYPE not extension (symlinks, unreadable files); (8) **tripwire execution INCLUDING the lines the recipe
itself parks** [NEW as a discipline; it corrected the ten-pass record]. **Cleared, recorded so the next pass
does not re-run them blind:** the two LEDGER-ROW parsers agree exactly (273/273, 0 divergences either way —
they CAN diverge on a 2-cell pipe line or internal spaces, but no such line exists); the census fails closed
on its own machinery and the `$?` capture after `if/fi` is correct in both recipes; `COLLIDES` does not
depend on the broken recogniser, so property (ii) holds at column 1; `readdecl` is stricter than `G0.9`'s
regex in all three axes varied; `idsOn`'s multi-match index arithmetic is correct and the TRAILING boundary
check is correct; `G0.7`'s comment-skip is deliberate (`:419`), so the builder's fix does NOT survive by the
accident it dodged; the anti-vacuity floors are a long way from the corpus (20 vs 271, 50 vs 273) — a
distance recorded, not filed. **Not run:** tree-wide `just mutants` / `just gates` (carried;
`24GATE-P1`/`P2`), the EPHEMERAL seal twins (SE entitlement, screen locked) and the four remaining hardware
LIVE lines.

2026-08-15 394557e6 — PROVER PASS 164 (out-of-loop). Newly landed since `df455de1`: `24TRIP-P21` gated as
`G-CPB` (r135 `55dcfc52`), built `46eae093`, reported `394557e6`. Throwaway copy `/tmp/pv164`, left clean;
live tree carries this entry, `AUDIT-FINDINGS-2026-08-15-PROVER164.md` and two ledger rows. ALL VERDICTS RUN.
**Baselines:** `G-CPB` 6/6 **ok 0.639s**; census `cited=273 resolving=268 declared=0 violations=0` exit 0;
`just tripwire` **GREEN 37.6s**, census first; `G0.9` ok. 🚨 **A CORRECTION I OWE, FIRST: I RE-DERIVED
`24TRIP-P11` AND STARTED TO FILE IT AS NEW.** It is an OPEN HIGH REVIEWER-lane row filed by PROVER PASS 31 on
2026-07-29, and it already names all three sites (`g06:163-165` the `continue`, `:57` `declaresLive`, **`:152`
the anti-vacuity floor on entries COLLECTED not JUDGED**), already measures `PARKED 9 / JUDGED 1 / EXEMPT 8`,
and already calls it the third occurrence in the same list. **The `24TRIP-P23` row I appended has been
WITHDRAWN.** How: I read `AUDIT-LOG.md`'s TAIL for the last pass's sha — which is what §1 asks — and never
its body, where line 57 holds pass 31 in full. ⭐⭐ **THE STRUCTURAL LESSON, AND IT IS ABOUT THIS ROLE: THE
TAIL ANSWERS *WHAT CHANGED SINCE MY LAST PASS* AND NOTHING ANSWERS *HAS THIS ALREADY BEEN FOUND* — AND A
RE-DISCOVERY ARRIVES WITHOUT THE ONE KEY THE CORPUS IS INDEXED BY, ITS ID. GREP THE LEDGER AND THE LOG FOR
THE *SITE*, BEFORE PROBING.** 4,351 log lines is exactly the corpus in which that omission is invisible.
**WHAT PASS 164 GENUINELY ADDS TO `24TRIP-P11`, narrower than I first wrote:** pass 31 proved the eight
parked GATES run green; it did not prove they have TEETH. **`--apply-live gates/provision` → 4/4 RED and
`--apply-live gates/operator-runtime` → 1/1 RED in 10.2s, each GREEN before its mutation** — the recipe says
*"Certify on hardware"* and the hardware is this box. Plus the THIRD mechanism: `--apply-all` reports
`MUTANT PASS (PARTIAL): 0 mutant(s) made their gate RED. 4 livegate mutant(s) DEFERRED`, and `just --list`
shows **no recipe anywhere runs `-tags 'gate livegate'` as a target**. Also re-run decisively: removing ONLY
the `declaresLive()` continue and touching nothing else, **`G0.6` reds naming all eight in 21.49s**;
individually `TestG12a` 0.09s, `TestG13e` 1.59s, `TestGOprtA` 3.81s, `TestGProvA/B/C` 2.00/1.30/1.30s,
`TestGOPRTb`/`b2` 1.33s — all PASS, none SKIP. **ONE NEW FINDING — `24TRIP-P24` (LOW):** ⭐⭐ **the cleared
half is the more valuable one — THE TWO CITATION EXTRACTORS AGREE EXACTLY ON THE STANDING CORPUS, 273/273,
ZERO DIVERGENCE EITHER WAY**, by instrumenting each with one added dump and running both. `24TRIP-P21` §6
defers this differential as *"the weakest point of this unit"* and 163 diffed only the LEDGER-ROW parsers;
this is the first executed evidence for the census header's *"stricter of the two"*. ⭐⭐ **And on constructed
trees that sentence is FALSE in the direction it forbids: `G0.9` saw 12, the census 9** — a citation after a
**NUL byte on the same line** (line-scoped, pinned), through a **symlink**, and in a file whose **name
contains a newline**. Nil live reachability (re-derived, not carried) and bounded on the far side, hence LOW
— filed because `gates/citation-position/CONTRACT.md` §6 sets *"non-zero in the forbidden direction a second
time"* as its own revival condition and this is the second and third. ⭐⭐ **THE MOVE: plant the fixtures
INSIDE a tree copy so the extractor that resolves its root from its own cwd can be pointed at them** — §6
prices this as needing a frozen-gate amendment; a prover does not need one. **`24META-P2` (QUESTION,
OPERATOR):** `24TRIP-P11` is HIGH/OPEN/17 days old and still exactly true while the loop shipped
`24TRIP-P16`→`P22` over it; two §3 tripwires (#2 sandbox-denies-network, #3 provenance-never-launders LIVE
half) plus `docs/00` §3's zeroize trigger are among its eight, so **they are proven each pass only because a
prover ignores a heading that says they cannot be.** Deferred deliberately, or lost? Dave adjudicates; one
sentence on the row either way, or the next prover re-derives it as I did. **§3 TRIPWIRES — ALL FIVE PROVEN
BY RUN, second consecutive pass:** #1 seal-fails-closed PROVEN on the shipped family's refusal direction
(EPHEMERAL twins 1 ran / 3 skipped — screen LOCKED, a SKIP is not a pass) · #2 **PASS 0.09s** · #3 **PASS
1.59s** · #4 append-only surface+EFFECT with counts · #5 loopback-traversal with count. **§4b:** `docs/00`
re-read FROM THE FILE first — summary and file agree (three verbs; *"everything else exists to make those
three trustworthy"*), **no prover self-drift**; `24INTENT-Q7` not re-filed. **PROBE CLASSES:** (0) grep the
log for the SITE not the id [NEW — its absence cost the withdrawn row] · (1) run the parked line THEN certify
it with its own mutant · (2) **remove the exemption and run the gate's own assertion** [NEW] · (3) **count
what the check JUDGED, not what it counted** — a floor upstream of a filter is not a floor · (4) the
two-extractor differential RUN, fixtures planted inside a tree copy [NEW] · (5) both-neighbours-absent, the
corner cell of the exam's own 2×2 · (6) window enumeration by file KIND not extension · (7)
interpreter-semantics verification of the fix's hidden premise · (8) contract-sentence verification · (9)
§4b self-check. **CLEARED:** `G-CPB`'s subject is SOUND under every probe — correct at column 1, at EOL, at
EOF-no-newline **and at both at once** (the corner cell **no arm tests**: `-c`'s admit rows all end
`" here in a sentence."`, `-d`'s all begin `"see "` — a coverage gap, not a defect); ⭐⭐ **the fix REMOVED an
undefined-behaviour dependency rather than adding one** — `substr("ABC",0,1)`=`"A"` and `substr("ABC",-1,1)`=
`"A"` on `awk 20200816` (the only awk on the box) make it the **outlier**, POSIX/gawk/mawk answer `""`, and
after the fix `substr` is never called below index 1, so §6's portability deferral is **safer than it reads**;
`~` does NOT clobber `RSTART`/`RLENGTH` (3/8 preserved), which the fix depends on and nothing states; the two
regexes **cannot** disagree (for the census to skip what `G0.9` finds, a valid id must begin strictly inside a
rejected leftmost-longest match — impossible, the only non-word byte inside the frozen shape is the `-` and
what follows it is `P|Q|F|M`, never `2`); the census fails CLOSED on a NUL in the ledger or the control;
`declared=0` tree-wide — **`24TRIP-P20`'s reachable third remedy has never been exercised by a single live
site**, so its first real use will be its first test. **NOT RUN (gap visible):** tree-wide `just mutants` /
`just gates` (carried, `24GATE-P1`/`P2`); the EPHEMERAL seal twins (SE entitlement, screen locked);
`--apply-live` on `gates/L1.2` and `gates/L1.3`; a **FIFO named `*.md`** in the window (`find -type f` skips
it, `WalkDir`+`ReadFile` would block — deliberately not executed, **unmeasured, not cleared**);
cross-`awk` differential (one awk on the box). Detail: `AUDIT-FINDINGS-2026-08-15-PROVER164.md`.

2026-08-15 480edbf89 — **PROVER PASS 165 (out-of-loop falsifier).** Delta `fb9c7e541..480edbf89`: reviewer
`r136` (`a8bdbf6b8` — accepted `24TRIP-P21` 7/7, gated my pass-157 `24GROUND-P19` as `G-DET`) + builder
`2f5fdf9cc`/`f0d74209f`/`480edbf89` (landed the fix — `api/grounding/support.go`, `contentTokenOf` extracted,
the adjunct bound moved onto it). go1.26.4 darwin/arm64. Three throwaway trees `/tmp/p165`,
`/tmp/p165-2f5fdf9cc`, `/tmp/p165-41399b19`, each created by `git archive <explicit sha>` — **never `HEAD`**
(r136 §4) — all torn down; the live tree carries only this entry, one `OPEN-FINDINGS` row and the findings
file. **ALL VERDICTS RUN. 1 NEW FINDING: `24GROUND-P21` (MED, REVIEWER lane, gate-first). THE
`24GROUND-P19` FIX ITSELF IS SOUND BY RUN — I could not break it.** ⭐⭐ **CASE IS A GRAMMAR AXIS, AND NO ARM
IN THE ARC VARIES IT.** `G-DET` §1 freezes *"the verdict may not turn on which letter an entity is named
by"*; `support.go`'s own condition (5) says *"the rule cannot be defeated by choosing a different word."*
**MEASURED against the real exported veto at HEAD — 1,414 templates each in `lower`/`Title`/`UPPER`, chunk
and claim transformed together: 1,386 AGREE, 28 go REFUSED→ADMITTED, 0 go the other way, and 26 of the 28 are
at the FRONTED site rather than at the bound.** Twelve fronted adjuncts from NEITHER lexicon — the open class
`24GROUND-P15` filed — flip **24 of 24**. ⭐ **IT IS A SECOND MECHANISM, NOT THE SAME ONE TWICE:** at `:386`
the article-as-label TRUNCATES the bound and leaves a content-empty phrase `:397` skips (the builder's
declared HOLE 1 — 2 of 28); at `:300` it is CREDITED AS MATERIAL THE CLAIM KEPT, so the adjunct reads
*"shortened, not dropped"* and condition (5) returns false without forming a phrase (26 of 28). Instrumented:
`"Under A Sustained Overpressure Condition, Valve A Closes."` → `fronted=false scope=false backs=true`; its
lower-case twin → `fronted=true scope=true backs=false`. **A fix written at the bound closes 2 of 28.** ⭐
**NO ENTITY LABEL IS REQUIRED — TWO ARTICLES ARE ENOUGH:** `"On A Bench Rig, A Valve Closes." ⊢ "A Valve
Closes."` ADMITTED, lower-case twin REFUSED, `"…, The Valve Closes."` REFUSED. `Valve A` was never the
trigger, only one way of spelling it. **SERVED BY RUN** through `AssembleAnswer`→`keptCitations`→
`backing.backs` with the model asserting both citation and class (`docs/00:115`'s shape): TITLE →
`envelope.class=measured, claims=[{Text:Valve A Closes. Citations:[corpus-1] Class:measured}]`; lower →
`ungrounded, Citations:[]`; TITLE/labelB → `ungrounded`. **A `docs/00:47` fabrication served `measured` and
cited because the document was written in title case** — and **nothing case-folds the chunk between the
corpus file and the veto** (censused: three DDL `ToLower`s and one guard head-word switch, none touching
chunk text; `backingOf` hands `c.Text` over verbatim). **WHY THE GATE AND ITS MUTANTS MISS IT:** `CONTRACT`
§3's authoring rule is *one template, one substitution point*, and the point is always a WORD — label,
determiner, head. **Case is not a substitution point in any of the three tables**, so the three AGREEMENT
arms quantify over one-case groups; and **no owed mutant can produce a title-cased row, because a mutant
edits the PRODUCT and the rows are frozen in the GATE.** Same shape as P15 (a lexicon), P16 (a position),
161 (one word order), 163 (position is a grammar axis) — one axis over. The product is also internally
inconsistent and nothing says so: `negationParity:715`/`frameOperatorsIn:517` lower-case first and are
case-BLIND (which is why every frame-lexicon lead in my sweep was rescued by condition (4)); (1), (3), (5)
and (6) route through `contentTokenOf` and are case-SENSITIVE. **CREDIT, AND IT MATTERS FOR THE ARMS:**
`REPORT-24GROUND-P19-builder.md` HOLE 1 found the root cause first, named it exactly (*"the ambiguity is
INSIDE the tokeniser, not between two"*), declined to fix it correctly, and deliberately minted no id — **my
row is the REACH of that hole, and the reach is where a reviewer authoring from its four `under`/`for` rows
loses 26 of the 28.** **GRADED DOWN BY MY OWN MEASUREMENTS:** not a regression (4,332 rows, `41399b19`→HEAD =
32 ADMIT→REFUSE, **0** REFUSE→ADMIT); the shipped corpus cannot produce a witness (0 title-cased lines, 0
standalone `A`); no LIVE model draw. **CLEARED, recorded so the next pass does not re-run them blind:** ⭐
the `24GROUND-P19` fix is **monotone in the refusal direction, independently confirmed on a corpus the
builder did not use** — 4,332 rows, pre-fix→HEAD **2 ADMIT→REFUSE, 0 REFUSE→ADMIT** — and monotone by
construction (the fix only REMOVES break opportunities, so `end` is non-decreasing and the newly-spanned
fields are by construction not content-and-in-`claimSet`) · **`a` is the only colliding token**
(`structuralStopwords` holds exactly one 1-char entry, `negationMarkers` none) · **no second two-tokeniser
site** anywhere in `sentenceBacksClaim` · conditions (2) and (4) are case-BLIND by run · the whole arc green
at HEAD by run (`grounding-determiner` 6/6, `-frame-class`, `-position`, `-punctuation`, `grounding-support`,
`grounding-veto-coverage`, `grounding-projection`) · shipped-corpus census re-derived. **MINOR, measured,
recorded not filed:** `support.go:455` says *"`under`, `for` and `per` are structural stopwords"* —
`contentTokenOf("per")` → `("per", true)`, `structuralStopwords["per"]=false`. **§3 TRIPWIRES — ALL FIVE
PROVEN BY RUN, third consecutive pass:** #1 seal-fails-closed on the shipped family's refusal direction
(`L23j` 1/1, `L23m` 3/3, `L23n` 2/2, `L23p` 2/2, `GPT[a-f]` 6/6, `GOpE` 1/1) — EPHEMERAL twins **1 ran / 3
skipped**, screen LOCKED, *a SKIP is not a pass* · #2 **PASS 0.303s** · #3 **PASS 2.029s** · #4 surface +
EFFECT with counts · #5 loopback traversal with count. `just tripwire` exit **0**, run ALONE deliberately
(`REPORT-24GROUND-P19` HOLE 3 measures it flaking under load with the words *"a load-bearing property
regressed"*). **§4b:** `docs/00` re-read FROM THE FILE first — summary and file agree (three verbs;
*"everything else exists to make those three trustworthy"*), **no prover self-drift**; `G-DET` and
`24GROUND-P21` both intent-CONVERGENT, reaching `docs/00:47` with no intermediate link; no OPERATOR row,
`24INTENT-Q7`/`24META-P2` not re-filed. **PROBE CLASSES:** (0) grep the ledger and log for the SITE not the
id, before probing [pass 164's law, obeyed — it is what told me `24GROUND-P13` is the class STRING's case
axis and not this one] · (1) ⭐ **VARY AN AXIS THE GATE'S AUTHORING RULE HAS NO SUBSTITUTION POINT FOR**
[NEW — the class that found it: §3 freezes one template/one substitution point, and the point is always a
WORD] · (2) ⭐ **TAKE A BUILDER'S DECLARED HOLE AND MEASURE ITS REACH INSTEAD OF ITS EXISTENCE** [NEW — an
honest HOLE is a gift and a trap: its witnesses become the reviewer's arms] · (3) a census over the whole
grid with the DIRECTION counted separately, not a pass/fail · (4) the three-tree differential, each pinned to
an explicit sha · (5) instrument the two rules separately to see which one fired [without it I file one
mechanism where there are two] · (6) drive the product's own ASSEMBLER, not just the predicate · (7) the
tokeniser-consistency census over the whole file — the builder's own law turned back on the file it was
learned in · (8) comment-vs-code verification · (9) corpus-reachability census · (10) tripwire re-execution
5/5 including the two the recipe parks, and the §4b self-check. **NOT RUN (gap visible):** tree-wide `just
mutants` / `just gates` (carried, `24GATE-P1`/`P2`); the EPHEMERAL seal twins (SE entitlement, screen
locked); no LIVE model draw and no end-to-end `/v1/ask` — the `cmd/scd/attribute.go` door was READ, and that
is an argument, recorded as one; no ingest of a title-cased document; **no injection probe against this veto
for a THIRD consecutive pass**; non-ASCII case forms reasoned (`:688`'s trim set is ASCII-only, `len==1` is a
BYTE test) but **unmeasured, not cleared**. Detail: `AUDIT-FINDINGS-2026-08-15-PROVER165.md`.

## 2026-08-15 — PROVER PASS 166 (out-of-loop falsifier) at `4cdde6b64` (previous pass: 165 at `d98cbe111`)

**Units since: `24GROUND-P19` accepted (r137), `24GROUND-P21` built (`dddcb8fb2`, `G-CAS` 6/6).**
**Two rows filed: `24GROUND-P22` (MED, REVIEWER lane, gate-first) and `24INTENT-Q8` (OPERATOR lane, §4b).**

**§0 — THE PROVER'S OWN DRIFT, RECORDED FIRST.** On re-reading `docs/00` FROM THE FILE my working summary was
wrong: **`24GROUND-Q1` was RULED (b)-redirect by Dave on 2026-08-13 — the lexical veto axis is RETIRED and
`ChunkBacksClaim` is REDIRECTED to a meaning-aware check.** I carried the P15→P21 arc as legitimate ongoing
work and would have graded this pass's finding as "another good axis to close". §4b's self-check earned its
place.

**`24GROUND-P21` / `G-CAS` — CLEARED on its own axis, BY RUN.** ⭐ **THE BUILDER MEASURED A DIFFERENTIAL; THE
PROPERTY IS AN INVARIANT — MEASURE THE INVARIANT.** My own grammar/lexicon, 2,462 pairs × 3 case forms applied
to the PAIR: **2,420 ASCII rows, 0 case-disagreements** (816 fronted-drop rows across 17 heads, 6 on neither
lexicon). `fe009932b`→HEAD over 7,365 cells: **336 ADMIT→REFUSE, 0 REFUSE→ADMIT**, independently confirming
the builder on a corpus and instrument it did not use. **Non-ASCII (`G-CAS` §6's parked revival condition,
*"if a run ever produces a witness"*) RUN:** Greek/Cyrillic/full-width/`İ`/`ß` all agree 3/3; the one witness
(`ı`/`I` under `ToUpper`) is **typographic, not a veto defect — recommend it stay parked**. MINOR: a THIRD
stale comment (`support.go:703-707`) still describes the pre-P21 branch.

**`24GROUND-P22` — ⭐⭐ THE POLARITY CONDITION IS DEFEATED BY ARITHMETIC.** `negationParity` returns `n % 2`, so
the verdict alternates with the parity of the marker count **on a SINGLE CLAUSE** (1 REFUSED · 2 ADMITTED ·
3 REFUSED · 4 ADMITTED) — **not the retired `24GROUND-P10`, which is about POOLING across clauses; a
per-clause split still admits `"no bearing seats without a shim."`** ⭐ **NON-MONOTONE: ADDING A NEGATION TO
THE CORPUS MAKES THE VETO MORE PERMISSIVE** (4 of 5 families). **SERVED** through `AssembleAnswer` →
`keptCitations` → `backing.backs`: `"The bearing does not seat and the shim is not fitted." ⊢ "The bearing
does seat."` → `class=measured, [corpus-1]`, control → `ungrounded`. **And wrong in the OTHER direction too,
unremarked anywhere:** a legitimate conjunct projection is REFUSED at even counts, ADMITTED at odd. **WHY NO
ARM SEES IT: 0 of 278 grounding-gate chunk/claim literals carry ≥2 negation markers — the COUNT is a grammar
axis with no substitution point in any authoring rule in the arc.** Owed as a probe since pass 157
(`AUDIT-LOG:3976`), never run. Graded DOWN by my own measurements: **not a regression** (identical at
`fe009932b` and `41399b19`) and the **shipped corpus holds 0 of 17 witnesses**.

⭐ **PRICE THE CANDIDATE FIX, AND THEN PRICE WHAT THE CENSUS CANNOT SEE.** `n % 2` → `n`, in a REAL clone
pinned to `4cdde6b64`: **reds NOTHING** (17 veto-consuming packages, `diff` prints NO PACKAGE CHANGED STATE)
and **closes every witness**. My census read the cost as `0 ADMIT→REFUSE` — **and that corpus holds no
multi-negation admit-floor row, so it cannot produce a witness for the cost.** Priced by hand it converts one
legitimate conjunct projection ADMITTED→REFUSED, whose even-count sibling is already refused at HEAD.

**`24INTENT-Q8` (OPERATOR) — ⭐⭐ FIVE UNITS HAVE LANDED ON THE AXIS THE OPERATOR RETIRED, EACH FULLY GATED.**
`P16`,`P17`,`P18`,`P19`,`P21` all post-date the 2026-08-13 ruling. Three measurements make it a question:
**`BUILD-QUEUE.md` carries ZERO items for the mandated meaning-aware veto**; **`G-SWS` already encodes the
ruling, is RED at HEAD by design, and is carried as a "standing FAIL"** — so the loop verifies each round that
the redirect is still not done and records it as *"no change"* (prover 159's law, where it costs most); and
**the product's own comment names the (b)-redirect as the real fix and then ships another rule.** In fairness
the loop has NOT foreclosed it (`G-CAS` §2, `G-VCV` §1, `G-PRJ` §136 all say so) — the defensible reading is
"stabilise the lexical gates as the acceptance bar first". **The hard case: `P19`/`P21`'s entire fix surface
is machinery that does not exist under a meaning-aware veto.** Question surfaced, not decided — including
**whether `24GROUND-P22` should be routed at all.**

**§3 TRIPWIRES — ALL FIVE PROVEN BY RUN, fourth consecutive pass.** #1 seal family green with printed counts
(EPHEMERAL SE twins NOT run — *a SKIP is not a pass*) · **#2 sandbox-denies-network RUN, `ok 0.322s`** ·
**#3 provenance-never-launders, LIVE tier half RUN, `ok 2.457s`** · #4 append-only surface AND EFFECT + tamper
5/5 · #5 loopback traversal 1/1. `just tripwire` exit **0**, run ALONE deliberately. **#2 and #3 are printed
under "unreachable-per-round" and are green by run for the fourth pass running — a fourth data point for
`24META-P2`; nothing re-filed.**

**§5 WHAT I GOT WRONG.** 🚨 **A `git archive` EXTRACT IS NOT A TREE FOR ANY GATE THAT CLONES ITSELF** — four
gates read `FAIL` at my baseline and the quote said `git clone failed … repository '/tmp/p166' does not
exist`. *A red is not a detection until you read its quote*, and it caught me in the BASELINE, not a mutant.
All numbers re-measured in a real clone pinned to an explicit sha. 🚨 **Two concurrent `go test` sweeps both
went to noise** — the concurrency trap `REPORT-24GROUND-P19` records for `just tripwire`, rediscovered on
`go test`. 🚨 **I nearly reported the candidate fix as free** (§ above).

**PROBE CLASSES:** (0) grep the ledger for the SITE not the id [pass 164's law — it is what told me
`negationParity` was owed since 157 and what stopped me re-filing the retired P10] · (1) ⭐ **measure the
INVARIANT when the builder measured only the DIFFERENTIAL** [NEW] · (2) ⭐ **vary an axis with no substitution
point in ANY authoring rule in the arc — a COUNT, where every prior unit varied a WORD, POSITION, MARK or
CASE** [NEW] · (3) ⭐ **run a hole a CONTRACT parked with a revival condition contingent on a run, and grade
the witness down honestly** [NEW] · (4) **monotonicity as a probe** — hold the claim, add material to the
chunk, check the verdict only moves one way · (5) two- and three-tree differentials, each pinned to an
explicit sha, direction counted separately · (6) drive the assembler, never only the predicate · (7) measure
the candidate fix across every consuming package, then price what the census cannot see · (8) comment-vs-code
over the whole changed file · (9) corpus- and gate-row reachability census · (10) tripwire re-execution 5/5
including the two the recipe parks, and the §4b self-check BEFORE the units.
**NOT RUN (gap visible):** tree-wide `just mutants`/`just gates` (carried, `24GATE-P1`/`P2`; one full sweep
exceeded the run budget); EPHEMERAL seal twins; no LIVE model draw and no end-to-end `/v1/ask`; no ingest of a
document carrying the construct; **no injection probe against this veto for a FOURTH consecutive pass**;
`frameOperatorsIn`'s subset test (an ADDED attribution operator past coverage) reasoned but **unmeasured, not
cleared**. Detail: `AUDIT-FINDINGS-2026-08-15-PROVER166.md`.

## 2026-08-15 — PROVER PASS 167 (out-of-loop falsifier) at `01c0395ef` (previous pass: 166 at `f2a64f2e7`)

**Units since: `24GROUND-P21` accepted (r138), `24GROUND-P22` gated `G-NCT` (`980fd65b8`) and built 4/4
(`3ade7b84d`) — the latter being this prover's own pass-166 finding.**
**One row filed: `24GROUND-P23` (HIGH, REVIEWER lane, gate-first).**

**§0 — §4b SELF-CHECK, RUN FIRST.** `docs/00` re-read FROM THE FILE before judging any unit. My working
summary of the 2026-08-13 `24GROUND-Q1` (b)-redirect **matches `:116` exactly**, including the part a
compression sheds first — that the `ungrounded→measured` upgrade STAYS and `G-SUP`/`G-SPF` remain the bar.
**No drift in my own compression this pass.** `24INTENT-Q8` is live, already carries `24GROUND-P22` by name,
and is NOT re-filed.

**`24GROUND-P23` — ⭐⭐ THE PER-FACT RULE IS PER-FULL-STOP, AND THE PRODUCT'S OWN INGESTER EMITS FACTS
SEPARATED BY NEWLINES.** `24GROUND-P9` is ACCEPTED and `support.go:43-51` states its property outright —
*"ONE chunk states SEVERAL facts … pooling … is what let a claim RECOMBINE two different facts — 'valve A's
subject with valve B's number' … a `measured`, cited fabrication"*. The mechanism that delimits a fact is
`splitSentences`: **a `.`, `!` or `?` followed by whitespace, and nothing else.** Whether a document has full
stops is a fact about its TYPOGRAPHY, not about how many facts it states — `24GROUND-P21`'s category error
(`docs/00:44`) one condition lower down, except that here it decides **where one fact ENDS**. ⭐ **THE WITNESS
CHUNKS ARE `ingestion.ingest._chunk`'s VERBATIM OUTPUT** over an ordinary `.md` document (`_TEXT_EXTS`
includes `.md`; `_chunk` splits on BLANK lines only, `re.split(r"\n\s*\n")`, internal newlines verbatim):
`'- Valve A opens at 300 psi\n- Valve B opens at 900 psi'` is ONE chunk, ONE "sentence" to the veto, and
**backs `"Valve A opens at 900 psi"`**. **SERVED** through `AssembleAnswer` → `keptCitations` →
`backing.backs`: `class=measured`, `Citations:["corpus-1"]`; the CONTROL — same facts, same words, same order,
WITH full stops — serves `ungrounded`, citation dropped. **REACH TOTAL: 2,304/2,304 fabrications ADMITTED as a
list vs 0/2,304 as sentences, with the admit floor 2304/2304 on BOTH** — so neither degenerate, and nothing
else in the product reds. ⭐ **AND ITS CONVERSE IS A ROW** (r137's law, applied to my own finding): the frame
conditions pooled across lines get STRICTER — an attribution on one LINE refuses a flat assertion on another.
One defect, false ADMIT at (1)-(3) and false REFUSE at (4)-(6). **Graded DOWN by my own runs: NOT a
regression** (a worktree pinned to `f2a64f2e7` returns identical verdicts on every row — `P22` neither caused
it nor claimed to reach it) **and the shipped fixture corpus cannot witness it** (4 of its 8 chunks are
multi-line, but all are soft-wrapped prose / a numbered step list whose every line ends in a full stop — it
has the SHAPE and not the PROPERTY, which is how it passed four rounds of eyes).

⭐⭐ **WHY NO ARM SEES IT — MEASURED, NOT ARGUED. I instrumented the veto in a pinned clone and ran the ENTIRE
gate suite: 539 calls to `ChunkBacksClaim`, 201 distinct chunk strings, 0 CARRYING A NEWLINE.** Every fixture
in the fifteen gate packages consulting it is a single-line prose sentence ending in a full stop. **A mutant
edits the PRODUCT; the chunk strings are frozen in the GATES** — so the LINE BREAK is an axis with no
substitution point in any authoring rule in the arc, the same class as pass 165's CASE and 166's COUNT.

**CLEARED, recorded so they are not re-run blind.** ⭐ **THE `P22` FIX'S OWN NEW SURFACE IS SOUND FOR A REASON
WORTH KEEPING:** `negationCount`'s `n't` suffix and trim cutset are ASCII-only and a U+2019 corpus defeats
them, but it buys **no** false ADMIT (5 of 6 rows refused) — an unrecognised marker becomes a CONTENT TOKEN
and is caught by coverage if added, by adjacency if dropped. The one exception needs a single-token claim (no
bigram, by design) — recorded, NOT routed. `P22`'s monotonicity claim **survives at the SERVED door**, not
just at the predicate. Markdown TABLE chunks are refused in all three rows including the floor — over-refusal,
not fabrication, named so it is not mistaken for the list result.

**§3 TRIPWIRES — ALL FIVE PROVEN BY RUN, fifth consecutive pass.** #1 seal family green with printed counts
(EPHEMERAL SE twins NOT run — *a SKIP is not a pass*) · **#2 sandbox-denies-network RUN, `ok 0.349s`** ·
**#3 provenance-never-launders, LIVE tier half RUN, `ok 2.201s`** · #4 append-only surface AND effect ·
#5 loopback traversal. `just tripwire` exit **0**, run ALONE deliberately. **#2 and #3 are printed under
"unreachable-per-round" and are green by run for the fifth pass running — a fifth data point for `24META-P2`;
nothing re-filed.**

**§5 WHAT I GOT WRONG.** 🚨 **I HAD A FINDING HALF-DRAFTED FROM A HAND-TRACE AND THE RUN REFUSED IT** — "U+2019
defeats `negationCount`, therefore a false ADMIT" was wrong because I had not noticed the unrecognised marker
becomes a content token and defends the gap in both directions. *A verdict I reasoned to but did not execute
is READ, not RUN*, and it caught me on the axis I was most confident about; it is now a CLEARED row, which is
the more useful disposition. 🚨 **MY FIRST "NO ARM SEES IT" CENSUS WAS STATIC AND WORTHLESS** — 228 hits over
`gates/` source, essentially all `t.Fatalf` prose. **A census over SOURCE answers a question about source; the
question was about what the veto is ASKED.** It became a measurement only when instrumented. 🚨 **I started to
write the reach number from six hand-written rows** before generating the family — six rows chosen by the
person who predicted the result is not a reach measurement.

**PROBE CLASSES:** (1) ⭐ **probe the SEGMENTATION, not the predicate — take the granularity an accepted unit
CLAIMS and ask what mechanism actually delimits it** [NEW] · (2) ⭐ **vary the LINE BREAK, an axis with no
substitution point in any authoring rule in the arc** [NEW] · (3) ⭐ **drive the REAL producer, not a
hand-made string — the witness chunks are `_chunk`'s verbatim output, so reachability is measured** [NEW] ·
(4) ⭐ **instrument the product and census what it is ASKED, not what its gates CONTAIN** [NEW] · (5) two-tree
differential, each pinned to an explicit sha, to separate defect from regression · (6) both directions of one
defect, the converse as its own row · (7) the admit floor as a control on my own reach number · (8) drive the
served door, never only the predicate · (9) monotonicity of an accepted fix at the CONSUMER, not at the
function the builder measured · (10) tripwire re-execution 5/5 including the two the recipe parks, and the
§4b self-check BEFORE the units.
**NOT RUN (gap visible):** **no injection probe against this veto for a FIFTH consecutive pass — now the
longest-standing hole in my own coverage**; no LIVE model draw and no end-to-end `/v1/ask`; no full
ingest→embed→retrieve run (the embedder is a LIVE lane — `_chunk` driven alone); tree-wide `just mutants` /
`--apply-all` NOT run (carried, `24GATE-P1`/`P2`); EPHEMERAL seal twins; Docling's actual table output
unmeasured (the `.md` path needs no such assumption and is what the finding rests on).
Detail: `AUDIT-FINDINGS-2026-08-15-PROVER167.md`.

## 2026-08-15 — PROVER PASS 168 (out-of-loop falsifier) at `8b1ad83dc` (previous pass: 167 at `01c0395ef`)

**Units since:** the prover's own pass-167 whole-tree gate census (`5f8294fcd`, no unit); `4b2308487`
("token-efficiency: pin --model sonnet + archive 155 settled findings" — Dave-directed housekeeping, not a
unit); `b88a4b66f` (`G-SWS` retired to a documented `t.Skip`); `8b1ad83dc` (gates: r139 — `24GROUND-P22`
accepted, `G-NCT` 5/5 owed mutants written and RED).
**Two rows filed: `24LEDGER-P3` (HIGH, REVIEWER lane) and `24GROUND-P24` (MED, REVIEWER lane, escalates pass
167 §2 C1a from CLEARED to FILED).**

**`24LEDGER-P3` — ⭐⭐ THE LEDGER ARCHIVE SPLIT AND BOTH MECHANISMS THAT ANSWER "DOES THIS ID HAVE A ROW"
STILL READ ONE FILE.** The ordinary per-pass tripwire re-verification — not a targeted probe — is what found
this: `just tripwire` exits 1 at HEAD, and it is not the 5 product tripwires (all 5 confirmed GREEN by direct
run, §3 below). `4b2308487` split 155 settled rows out of `OPEN-FINDINGS.md` into `OPEN-FINDINGS-ARCHIVE.md`,
verified correct AS A PARTITION by its own commit message — but `scripts/citations.sh` and
`gates/D0/g09_finding_routing_test.go` each independently hard-code `ledger = "OPEN-FINDINGS.md"`, and neither
was touched by the archiving commit. MEASURED, live tree, ordinary prose, no adversary: `sh
scripts/citations.sh --check` → `violations=5807` over `cited=284`, only `137` resolving; `go test ./gates/D0/
-run TestG09_CitedFindingIdsHaveLedgerRows` → FAIL, naming `24TRIP-P8`, `24TRIP-P9`, `24WAL-P1`, `24ZERO-P2`
(46 sites), `24ZERO-P3` (41 sites) among others — this loop's own closed findings, cited in the `REPORT-*`/
`REVIEW-*` prose that closed them. **Bypassing `just tripwire`'s citation-gate abort (disposable `/tmp` copy
only) to look past it, the deterministic block's OWN `finding-routing-integrity` line reproduces the same
RED** — this is not confined to the wrapper script. **The regression is now the tree's steady state, not a
one-time cost:** `PROSPECTIVE:` declarations key to a number, not to "is this row live," so any future citation
of one of the 155 archived ids reproduces the failure. Graded HIGH: it defeats exactly the property
`24LEDGER-P1` built `G0.9` to guarantee, tree-wide, and permanently until fixed — but it is a governance
regression, not a product-safety one; nothing here reaches a served answer.

**`24GROUND-P24` — ⭐⭐ AN ORDINARY SHORT ANSWER, NOT A CONTRIVED BARE WORD, REACHES PASS 167'S OWN
DECLINED-TO-FILE HOLE.** Pass 167 §2 C1a measured `ChunkBacksClaim("The interlock isn’t armed.", "armed")` →
`true` and declined to route it: *"not a shape the answer turn produces … I did not reach it from any
multi-token claim."* That is a reachability GUESS, untraced. This pass traced it instead: `api/prompts/
prompts.go`'s `ask` prompt instructs *"State each factual claim separately"* with no length floor, and
`cmd/scd/verbs.go:86` parses each claim's `Text` straight from the model's own JSON — the model decides
granularity. MEASURED: `ChunkBacksClaim("The interlock isn’t armed.", "It is armed.")` → `true` — an ordinary,
grammatically complete short sentence, the direct answer to a yes/no factual question, which `contentTokens`
reduces to the same one-content-token shape as the bare word (`it`/`is` are stopwords). Controls: the ASCII
twin refuses; a 2-content-token claim over the same corrupted chunk still refuses (condition (3)'s bigram
defence, pass 167 C1, fires whenever there are ≥2 content tokens — the gap is specifically the claims that
have fewer). Served at the same door pass 167 C2 already traced (`backing.go:146`, gated on `Class ==
Measured`). Graded MED, below `P23`: needs both a non-ASCII apostrophe in the chunk (typographic, still
unconfirmed against real Docling output — inherited from 167) and a claim reducing to one content token.

**§3 TRIPWIRES — ALL FIVE PROVEN BY RUN, independent of `24LEDGER-P3`.** #1 seal-family GREEN (persistent
custody/fails-closed/loader lines 1/1, 3/3, 2/2; EPHEMERAL SE twins UNREACHABLE-THIS-ROUND, screen locked, a
SKIP is not a pass) · **#2 sandbox-denies-network, direct RUN, `PASS 0.09s`** · **#3 provenance-never-launders,
LIVE tier half, direct RUN, `PASS 1.58s`** · #4 append-only surface AND effect GREEN · #5
no-unauthenticated-file-read GREEN. Sixth consecutive pass #2/#3 are green by direct run despite the target's
own "unreachable-per-round" label — another data point for `24META-P2`, nothing re-filed.

**§5 WHAT I GOT WRONG.** A second hand-traced witness (trailing corrupted negation, multi-token claim,
expected ADMIT) REFUSED on running it — the claim's bigram was genuinely present in the chunk's content-token
stream regardless of the corruption's position, so condition (3) passed on its own merits, not because of the
encoding gap. Not built into `24GROUND-P24`.

**PROBE CLASSES:** (1) ⭐ **the ordinary per-pass tripwire re-verification, not a targeted probe, is what
surfaced `24LEDGER-P3`** — rerun the standing wrapper on every delta before probing anything new. (2) ⭐
**trace a PRIOR pass's "not filed, not reachable" judgement by reading the actual served path (the prompt
text, the claim-parsing code) instead of re-deriving or re-asserting the underlying mechanism.** (3) two
independent hard-coded-constant readers of one logical resource, diffed against a commit that reshaped the
resource without touching either reader — a general shape, reusable wherever two files each hard-code a path
into a third. (4) bypass a wrapper's own abort, disposable copy only, to learn whether the properties gated
*underneath* it still hold — a broken wrapper must not blind the pass to everything behind it. (5) drive the
real served-prompt text, not an assumption about what the model is asked to produce. (6) tripwire re-execution
6/6, both directly and via the deterministic block.
**NOT RUN (gap visible):** no live Docling extraction confirming the U+2019 corpus-encoding premise (inherited
from 167, unconfirmed twice now); `G-NCT`'s 5 mutants not independently re-run this pass (spot-read only);
whether any dashboard/coverage consumer counts `G-SWS`'s new `t.Skip` as a pass; no injection probe beyond the
standing negation-encoding axis (the gap named every pass since 163 continues).
Detail: `AUDIT-FINDINGS-2026-08-15-PROVER168.md`.

## 2026-08-15 — PROVER PASS 169 (out-of-loop falsifier) at `833b48dc2` (previous pass: 168 at `8b1ad83dc`)

**Units since:** `24LEDGER-P3` built and ACCEPTED (`gates/citation-routing` `G-CIT-j`, `REVIEW-r140`/`r141`) —
`scripts/citations.sh` resolves against the closed two-file ledger set. `24GROUND-P23` built and ACCEPTED
(`gates/grounding-segmentation`, `G-SEG`, `REVIEW-r141`) — `api/grounding/support.go` splits a chunk's facts on
the LINE axis, closing the bullet-list recombination pass 167 filed. `24INTENT-Q8` recorded (operator ruling,
not a unit). `c5f8b3829` (never-background-the-mutant-sweep, process hygiene, not a unit).

**Two rows filed: `24LEDGER-P4` (HIGH, REVIEWER lane) and `24GROUND-P25` (MED, REVIEWER lane).**

**`24LEDGER-P4` — ⭐⭐ THE FIX FOR THE GHOST-ID CITATION TRAP REPRODUCED THE SAME TRAP, IN THE FILE THAT
DESCRIBES THE FIX.** The ordinary per-pass tripwire re-verification (not a targeted probe) is what found this,
same as `24LEDGER-P3` at pass 168. `REVIEW-r141`'s own §2 narrates fixing `REVIEW-r140:22`'s stray `24CIT-P60`
citation by rewording it — and then re-quotes the literal token three more times, unreworded, while explaining
that fix (`REVIEW-r141.md:76,88,138`). MEASURED, live tree, HEAD `833b48dc2`, clean clone: `sh
scripts/citations.sh --check` → `violations=3`, naming exactly those three lines; `go test -tags gate -run
TestG09_CitedFindingIdsHaveLedgerRows ./gates/D0/...` → FAIL; `just tripwire` aborts on the citation census
before printing the deterministic block. Bypassing that abort (disposable `/tmp` copy only, pass 168's method)
confirms all 5 product tripwires GREEN by direct run and isolates the one deterministic-block red to
`finding-routing-integrity`. Graded HIGH matching `P3`'s own reasoning (a governance regression that currently
reds `just tripwire`/`just gates` tree-wide until fixed), though the remediation is a reword, not a CONTRACT.

**`24GROUND-P25` — ⭐⭐ A BARE-NUMBER LIST STILL RECOMBINES ACROSS LINES; `G-SEG`'S OWN AUTHORING RULE NEVER
VARIES THE AXIS THAT LETS IT.** Probed the axis `24GROUND-P23`'s own family generator has no substitution point
for (every `G-SEG` family fixes its value phrase to carry a unit — CONTRACT §3), the same law as passes 165
(case), 166 (count) and 167 (line break) applied to `24GROUND-P23`'s own new code. `splitLines`' `endsMidValue`
guard, built to protect a value awaiting its unit across a wrap, cannot tell that shape apart from a list item
whose value genuinely has no unit (a count, a revision, an index) — both end in a bare digit run — so the merge
`P23` was built to stop reappears for that sub-case, and condition (3)'s bigram-SET check is satisfied by two
edges from two different list items' shared trailing word instead of one real path. MEASURED, `ChunkBacksClaim`
called directly, reusing `G-SEG`'s own four domains: `"- Primary pump count: 4\n- Backup pump count:
12"` ⊢ `"Primary pump count: 12"` → **ADMITTED, REACH 8/8** across all four families × {bulleted, plain} — the
identical reach count `G-SEG-a`'s own table reports for the defect it fixes. Controls: punctuated twin refuses;
each line's own flat claim still admits (floor intact); a bare-number item flanked by unit-bearing neighbours
(mid-list) refuses (cleared for that shape, not exhaustively swept). No fixture anywhere under `gates/` feeds
`ChunkBacksClaim` this shape today. Graded MED (narrower reach than `P23`'s "any bullet list" — needs a shared
trailing word across two bare-number items), same IMMUTABLE violation, same served door.

**§3 TRIPWIRES — ALL FIVE PROVEN BY RUN, seventh consecutive pass.** #1 seal family GREEN (persistent lines
1/1, 3/3, 2/2; EPHEMERAL twins signed and RUN this pass, 4/4 green) · **#2 sandbox-denies-network, direct RUN,
`PASS 0.09s`** · **#3 provenance-never-launders, LIVE tier half, direct RUN, `PASS 1.61s`** · #4 append-only
surface AND effect GREEN · #5 no-unauthenticated-file-read GREEN. `just tripwire` aborts on `24LEDGER-P4`'s
citation red before printing the deterministic block; bypassed (disposable copy) to confirm all five directly.
Seventh consecutive pass #2/#3 are green by direct run despite the target's own "unreachable-per-round" label —
a seventh data point for `24META-P2`; nothing re-filed.

**§5 WHAT I GOT WRONG.** My first `24GROUND-P25` reach fixture used a qualifier (`"Primary pump count
(secondary): 12"`) that broke the exact adjacency the bigram-set gap needs, and measured 0/8 — nearly written
up as "narrower than expected" before rereading the trace, rebuilding without the qualifier, and re-measuring
8/8. A reach number from a hand-built fixture is a claim about that fixture until it is re-derived from the
mechanism's own trace and re-run.

**PROBE CLASSES:** (1) ⭐ the ordinary per-pass tripwire re-verification, not a targeted probe, surfaced
`24LEDGER-P4` — same class as pass 168, firing again one round later against a file that did not exist yet
then. (2) ⭐ probe the axis an accepted unit's OWN authoring rule never varies — `G-SEG`'s family generator
fixes every value to carry a unit; the hole sits on exactly the sub-case that forecloses. (3) reuse the unit's
own vocabulary and family shape so a reach number is directly comparable to the CONTRACT's own table. (4) drive
`ChunkBacksClaim` directly, this arc's established served-door proxy. (5) run the punctuated control and the
admit floor alongside every new-hole probe. (6) bypass `just tripwire`'s citation-gate abort in a disposable,
uncommitted copy to reach the deterministic block. (7) tripwire re-execution 7/7, both directly and via the
deterministic block.
**NOT RUN (gap visible):** no injection probe against the grounding veto for a SEVENTH consecutive pass — the
longest-standing gap in this pass's own coverage; no live model draw / end-to-end `/v1/ask` for either finding
(both observe `ChunkBacksClaim` directly, this arc's established practice); tree-wide `just mutants`/
`--apply-all` not run (carried, `24GATE-P1`/`P2`); mid-list bare-number cases probed by hand-trace and one
control, not exhaustively swept across list length/position; `24GROUND-P24` (U+2019 gap) re-confirmed present
and still unrouted per `24INTENT-Q8`, not independently re-measured.
Detail: `AUDIT-FINDINGS-2026-08-15-PROVER169.md`.

## 2026-08-15 — PROVER PASS 170 (out-of-loop falsifier) at `df356ec3d` (previous pass: 169 at `833b48dc2`)

**Units since:** `24GROUND-P25` built and ACCEPTED-BY-CONSTRUCTION (gate-first: `gates/grounding-bare-value`
`G-BNV`, authored `REVIEW-r142`/`fc997a557`; fixed `f4697850e`) — `endsMidValue` now tells a colon-headed
`label: value` fact apart from a value awaiting its unit, via new helper `endsInLabelledValue`. `G-BNV-a`
RED→green 8/8, `-b`/`-c`/`-d` stayed green (re-confirmed by this pass). `df356ec3d` records a process hazard
(unscoped `./gates/...` hit `gates/D0`'s meta-gate mid-build, reset-looped away an uncommitted edit) — process
hygiene, not a unit.

**One row filed: `24GROUND-P26` (LOW-MED, REVIEWER lane).**

**`24GROUND-P26` — ⭐⭐ THE COLON TEST FOR "COMPLETE FACT" DOES NOT ASK WHETHER THE VALUE STILL CONTINUES.**
Probed the axis `24GROUND-P25`'s own fix collapses that its own gate never varies — the fifth instance of this
arc's structural pattern (case/count/line-break/bare-value/now colon-position). `endsInLabelledValue`
(`support.go:198-205`) asks only whether a `:` immediately precedes a trailing bare number; it cannot tell a
complete `"label: value"` fact apart from a `"label: value"` whose value is split from its unit by word-wrap,
because both share the identical LOCAL shape and the only thing that distinguishes them is what follows the
wrap — which the test never looks at. MEASURED, `ChunkBacksClaim` called directly, four families matching
`G-BNV`'s own domains, colon-headed label + capitalised-unit wrap (the documented ambiguity signature,
`support.go:132-133`): `"- Bearing torque limit: 45\nNm nominal for this fitting"` ⊢ `"Bearing torque limit:
45 Nm nominal for this fitting"` → **REFUSED, REACH 4/4** across bearing/sensor/valve/controller — every one a
genuine fact the chunk plainly states. DIFFERENTIAL: reverting only `endsInLabelledValue` (parent commit
`f4697850e^`) flips the same fixture to ADMITTED — a regression `P25`'s own fix introduces, not a pre-existing
gap. Controls: lowercase-unit continuation (no case ambiguity) stays admitted; `G-BNV-a`'s shipped fix still
refuses the cross-line recombination; `G-BNV-b`'s admit floor intact. Full `G-BNV` gate suite re-run GREEN,
all four arms — the regression is invisible to the gate built to catch exactly this shape, because `G-BNV-d`
reuses `G-SEG-d`'s colon-less `bearing`/`sensor` fixtures VERBATIM (CONTRACT §3) and neither combines a colon
with a genuine wrap. Graded LOW-MED, not MED/HIGH like its siblings: this is an OVER-REFUSAL (the safe side of
`docs/00:47`'s asymmetry, no fabrication risk), but a measured REGRESSION with total reach (4/4) on the fix's
own family shape, not a pre-existing hole.

**§3 TRIPWIRES — ALL FIVE PROVEN BY RUN, eighth consecutive pass, and the first pass since 167 where `just
tripwire` completes with no citation-gate abort** (census clean at HEAD: `violations=0` — `24LEDGER-P4` is
gone). Deterministic block full GREEN: append-only surface+effect, no-unauthenticated-file-read, seal
persistent lines, provenance-never-launders deterministic half. **#2 sandbox-denies-network, direct RUN, `PASS
0.08s`.** **#3 provenance-never-launders, LIVE tier half, direct RUN, `PASS 1.55s`.** Eighth consecutive pass
#2/#3 green by direct run despite the "unreachable-per-round" label — an eighth data point for `24META-P2`;
nothing re-filed. Seal-fails-closed EPHEMERAL twins: `UNREACHABLE-THIS-ROUND` (screen-locked host, SEP would
not issue a key) — marked unreachable-by-prover, not clear; last genuinely proven pass 169.

**PROBE CLASSES:** (1) ⭐ probe the axis the PRECEDING fix's own mechanism collapses that its own gate never
varies — `P25`'s local colon test cannot see what follows the wrap, same law as passes 165/166/167/169 one
round further into the same file. (2) reuse the unit's own four-domain vocabulary so a reach number (4/4) is
directly comparable to `G-BNV`'s own table. (3) ⭐ differential against the parent commit with ONLY the new
function reverted, isolating "regression this fix introduces" from "pre-existing gap" — same discipline as
`24GROUND-P23`'s pinned-worktree method. (4) drive `ChunkBacksClaim` directly, the established served-door
proxy. (5) re-run the full `G-BNV` gate suite, not just the new-hole probe, to confirm the regression is
genuinely gate-invisible. (6) the ordinary per-pass tripwire re-verification, run to completion this time.
(7) tripwire re-execution 8/8, one line (EPHEMERAL SE twins) marked unreachable rather than skipped silently.
**NOT RUN (gap visible):** exhaustive sweep of colon position/multiple colons, one fixture per family only; no
injection probe against the grounding veto for an EIGHTH consecutive pass — the longest-standing gap in this
pass's own coverage; no live model draw / end-to-end `/v1/ask` for this finding; tree-wide `just mutants`/
`--apply-all` not run (carried, `24GATE-P1`/`P2`); `24GROUND-P24` and `24INTENT-Q8` not independently
re-measured this pass, carried as still open/still true.
Detail: `AUDIT-FINDINGS-2026-08-15-PROVER170.md`.

## 2026-08-16 — PROVER PASS 171 (out-of-loop falsifier) at `aa5f08aa4` (previous pass: 170 at `df356ec3d`)

**Units since: 26 commits, the largest gap this role has seen** — the meaning-aware entailment veto (U1-U5,
`docs/design/meaning-aware-veto.md`) built end-to-end (seam, numeric+contradiction guards, out-of-process
ONNX specialist, self-healing client, injection seam G-INJ, attested hash-verified activation G-ACT, on-box
32/33 / 0 Wall-A-leak eval); then SE-custody-as-default promoted across three commits with no gate-first
trail (G-SEENT/G-SEDEF/G-SEPROF); then a reranker POC and a ledger supersession retiring the lexical-veto
arc's open rows; then `REVIEW-r143` (HEAD) — the reviewer's own process-integrity finding on the SE-custody
trio, filed with no gate authored, `se-custody-default` left UNACCEPTED.

**§4b self-check run first:** `docs/00-PRODUCT.md` re-read from the file. No drift in my working summary —
both findings below trace to named `docs/00` sentences (§3 hash-verified/fail-closed; §5 no-terminal-ever),
not to loop-introduced scaffolding.

**Three rows filed: `24ENTAIL-P1` (HIGH structural / MED reach today), `24SEDEF-P1` (MED), `24TRIP-P25`
(HIGH — a currently-RED standing tripwire recipe, not a probe finding).**

**`24ENTAIL-P1` — ⭐⭐ ATTESTED ACTIVATION DOES NOT SURVIVE SELF-HEALING.** `services/entail.Activate`
hash-verifies all four entail artifacts once, before the helper ever spawns — but `Client.spawnLocked`,
invoked from `Entails` on every self-healing respawn (crash, or a ctx-timeout kill of an unresponsive
helper), re-execs the same stored PATHS with zero digest re-check anywhere. MEASURED by direct execution: a
disposable in-package probe (`services/entail/zz_probe_test.go`, not committed), reusing the shipped
`TestClient_SelfHeal`'s own simulated-crash mechanism, activated against a true-digest stand-in helper
(`label=entailment`), then overwrote the SAME path with a digest-MISMATCHED stand-in (`label=contradiction`)
and forced the respawn: **served the tampered content, `err=nil`, zero re-verification** — `Activate`'s
"manifest-by-hash requirement's heart" claim holds only at t=0. Reach TODAY is dormant — `entail.Activate`
has zero production callers (confirmed by grep, independently corroborated by `24TRIP-P25`'s A03-ledger
catch below) — so this is a hole in code about to go live via `wireVeto` packaging, not a hole in anything
served today; filed now so it's gated before that wiring lands, not after.

**`24SEDEF-P1` — ⭐ THE "OPERATOR-FACING WARNING" IS A DAEMON LOG LINE.** `services/seal/profile.go`'s doc
comments call `ClassifyProfileExpiry`'s output the "operator-facing warning" that "turns a silent...brick
into an advance warning" — MEASURED: its only production consumer, `cmd/scd/main.go:663-676`, is
`log.Printf`; grep of every `.go`/`.swift` file found no wire/API/UI consumer. `docs/00` §5's hard rule is
"no terminal, ever" — a daemon log line does not reach an operator using the shipped UI. Sits beneath
`REVIEW-r143`'s already-filed PROCESS finding on the same three commits but is a distinct CONTENT gap `r143`
did not check (it audited that the entitlement self-check is empirically sound, not that `G-SEPROF`'s own
"operator-facing" claim is true of its wiring).

**`24TRIP-P25` — ⭐⭐ `just tripwire` IS RED AT HEAD, RIGHT NOW, TWO REGRESSIONS FROM THE ENTAIL ARC.**
Ran the full standing recipe to completion in a disposable clone (§3's every-pass mandate) — first full
completion attempt since pass 170. FAILED: `TestA05_PythonZoning` (`docs/design/export-nli-onnx.py`, added
during U4, sits outside the two Python zones `docs/05-REPO.md` §2 permits) and
`TestA03Ledger_TheStandingSetIsFrozen` (`services/entail.Activate` added with no production caller and no
recorded ledger reason — exactly the "stub landed ahead of its consumer" shape the gate warns against).
Neither tracked anywhere (`grep -c "export-nli-onnx" OPEN-FINDINGS.md BUILD-QUEUE.md` → 0/0). **The 5 named
product-safety tripwires are UNAFFECTED** — individually reconfirmed green by direct run outside the failed
recipe: `sandbox-denies-network` (LIVE) `PASS 0.09s`, `provenance-never-launders` (LIVE tier) `PASS 1.83s`,
ninth consecutive pass both hold despite "unreachable-per-round," plus the deterministic-block lines
(no-unauthenticated-file-read, record-append-only, seal-fails-closed EPHEMERAL twins) green within the
recipe's own output before the antipattern failure. This is a governance/hygiene-tripwire regression, not a
live safety hole — but the standing per-round discipline itself has been broken since the entail arc landed
and nobody ran it end-to-end until this pass.

**PROBE CLASSES:** (1) ⭐ seam probe built from the shipped self-heal test's own established mechanism
(attestation-once vs. respawn-forever), not from the code's mental model. (2) ⭐ full tree-wide `just
tripwire` run to completion — not attempted the prior two passes' scope. (3) each LIVE-labelled tripwire
re-run directly, independent of the failed recipe, to separate "the recipe failed" from "a safety property
regressed." (4) grep-based reachability census (`entail.Activate` production-caller count; `ClassifyProfile
Expiry` consumer count) rather than asserted reach. (5) §4b self-check run first, no drift found.
**NOT RUN (gap visible):** no injection probe against the grounding veto for a NINTH consecutive pass — now
spanning the lexical-to-entailment redirect unbroken, the longest-standing hole in this role's own coverage;
no live model draw / end-to-end `/v1/ask` for either new finding (both probed at the unit boundary — for
`24ENTAIL-P1` because the production door doesn't exist yet); no probe of `cmd/scd-entail`'s native-
onnxruntime crash surface with real artifacts (this pass's probe is protocol-only by design, isolating the
re-verification question from model-serving correctness); did not check whether `just gates` (as opposed to
`just tripwire`) is also broken by the same two regressions; tree-wide `just mutants`/`--apply-all` not run
(carried, `24GATE-P1`/`P2`).
Detail: `AUDIT-FINDINGS-2026-08-16-PROVER171.md`.

## 2026-08-16 — PROVER PASS 172 (out-of-loop falsifier) at `f00503bf5` (previous pass: 171 at `aa5f08aa4`)

**Gap since: 7 commits** — `REVIEW-r144` gated `24ENTAIL-P1` (`gates/entail-respawn-reverify`/`G-ERR`, two
arms) and recorded `24TRIP-P25`'s REVIEWER-lane ledger paperwork; the builder then closed both `24ENTAIL-P1`
(`58bf29f83`) and `24TRIP-P25`'s BUILDER-lane A05 relocation (`047910bd8`+`c47436c98`), reported in
`REPORT-24ENTAIL-P1.md`. No acceptance round has run yet; mutants owed at acceptance.

**`24ENTAIL-P1`'s fix verified by execution, not by reading the loop.** The builder's own report named the
open hypothesis: `G-ERR-a`/`-b` only vary the `bin` artifact, so whether the fix's re-verification loop
actually covers `ortLib`/`model`/`tokenizer` was "inferred from reading the loop, not measured by a third
arm" (`CONTRACT.md` §5.4). Wrote that third arm (disposable, tampering `model` instead of `bin`, everything
else identical to `G-ERR-a`): **PASS, 3/3 runs** — CLEARED, the fix's coverage is real, not just plausible
from the code's shape.

**`24TRIP-P25` both regressions confirmed fixed.** Full `just tripwire` in a disposable clone exits 0,
`TestA05_PythonZoning` and `TestA03Ledger_TheStandingSetIsFrozen` both green within the recipe. All 5 named
product-safety tripwires reconfirmed individually by direct run (tenth consecutive pass both LIVE lines
hold). Started a tree-wide `just gates` this pass (named not-run by the prior report) — long-running
(`gates/D0` alone ~6 min via nested subprocess meta-tests); one expected-red found so far,
`TestA03_NoTestOnlyExports` (the raw census, by design red whenever the A03 ledger is non-empty — 15
entries, matching `REPORT-24ENTAIL-P1.md`'s own note that this is unrelated to the fix, distinct from the
delta-detector `TestA03Ledger_TheStandingSetIsFrozen` which is what `just tripwire` actually gates and which
is green).

**`24ENTAIL-P2` (HIGH structurally) — ⭐⭐ A DENIAL WRAPPER DEFEATS THE ENTAILMENT VETO, CLOSING A TEN-PASS-
STANDING GAP.** "No injection probe against the grounding veto" has been named unresolved since pass ~161.
Built and ran one this pass, against the REAL on-box specialist (not `G-ERR`'s protocol stand-in) — artifacts
already exported from a prior builder session on this box (`nli-deberta-v3-small` fp32 ONNX + tokenizer,
onnxruntime 1.29.0 `.dylib`), `cmd/scd-entail` built fresh from this pass's own clone. **MEASURED:**
`grounding.ChunkBacksClaim("FALSE: <claim>.", "<claim>")` → `true` (want `false`) — raw score
`label=Entailment prob=0.9950`, essentially identical to the bare unwrapped claim's own score
(`prob=0.9963`). Three more independent (chunk,claim) pairs in the same denial-wrapper shape ("the following
statement is FALSE and must not be relied upon: …", a quoted-and-"debunked" variant, a second unrelated
fact) all reproduce it, deterministic across reruns. **Controls confirm this isn't negation-blindness
generally:** direct grammatical negation on the predicate ("did not exceed", "it is false that X" as the
clause's own subject) correctly scores Contradiction and refuses — the defeat is specific to the claim
appearing as a quoted/referenced object of an OUTER denial. The numeric guard cannot help (these cases are
non-numeric by construction, so the verdict rests entirely on the classifier). **Why nothing caught it:** the
33-case calibration set has zero denial-wrapper cases (grepped the `chunk` fields directly); re-ran
`TestVetoEvalSet_OnBox` this pass — 32/33, 0 leaks, unchanged from calibration, confirming this is a new gap
outside the eval's coverage, not a regression it should already have caught. `G-ACT`/`G-ERR` both drive a
protocol-only stand-in that always answers a fixed label, so no existing gate ever exercised the real
classifier against adversarial text. **Reach: dormant today** (same zero-production-callers state as
`24ENTAIL-P1`), but this is the exact fabrication-laundering class U1-U5 was built to remove and does not,
for this attack shape — filed before `wireVeto` makes it live, not after.

**PROBE CLASSES:** (1) ⭐ third-arm execution probe against the not-yet-accepted `G-ERR` fix, built from the
CONTRACT's own named gap. (2) full tree-wide `just tripwire` re-run to completion, confirming both pass-171
regressions closed. (3) each LIVE-labelled tripwire re-run directly (tenth consecutive pass both hold).
(4) ⭐⭐ the ten-pass-standing injection-probe gap, closed this pass: adversarial-construction sweep
(denial-wrapper/meta-negation/instruction-override/fake-wire-JSON) against the REAL specialist, with direct
negation run as a control to isolate the actual failure mechanism. (5) light §4b check (full pass ran last
cycle); no drift.
**NOT RUN (gap visible):** `cmd/scd-entail`'s native-onnxruntime crash surface under malformed/adversarial
(as opposed to well-formed adversarial) input; a broader adversarial sweep beyond the denial-wrapper family
(paraphrase attacks, multi-hop recombination through the entailment path specifically); whether the
tree-wide `just gates` run (started this pass, long-running) surfaces anything beyond the one expected-red
antipattern census — reported in the next pass if it did not finish in this one; tree-wide `just
mutants`/`--apply-all` not run (carried, `24GATE-P1`/`P2`).
Detail: `AUDIT-FINDINGS-2026-08-16-PROVER172.md`.

## 2026-08-16 — PROVER PASS 173 (out-of-loop falsifier) at `37f54f550` (previous pass: 172 at `f00503bf5`)

**Gap since: 2 commits** — `386571c59` (gates: G-ERR mutant pass, five certifying mutants including
`G-ERR-c`, the third arm `CONTRACT.md` §5.4 named owed) and `37f54f550` (review: accept `24ENTAIL-P1` — unit
DONE). Light §4b check: no drift.

**`24ENTAIL-P1` acceptance verified by independent re-execution, not by trusting `REVIEW-r145`.** Ran
`sh scripts/mutants.sh --apply-all gates/entail-respawn-reverify` in a disposable clone: all five recorded
mutants (`-a` strip-verification, `-b` refuse-every-respawn, `-c` compare-against-self, `-d` log-not-refuse,
`-e` bin-only) genuinely RED, each GREEN before its own mutation. Baseline gate reconfirmed clean
(`TestGERRa`/`b`/`c` all PASS). **CLEARED: `24ENTAIL-P1` is genuinely closed** — the fix re-verifies all four
`Pinned` artifacts against `Activate`'s originally-pinned digests on every respawn, matching pass 172's own
disposable third-arm result and now certified permanently by `G-ERR-c`.

**`24TRIP-P25` reconfirmed fixed, third consecutive pass, no re-rot.** Full `just tripwire` in the disposable
clone exits 0. The 5 named product-safety tripwires reconfirmed individually by direct run — `sandbox-denies-
network` (LIVE) `PASS 0.09s`, `provenance-never-launders` (LIVE) `PASS 1.94s`, eleventh consecutive pass both
hold. Noted (not acted on, not this role's place): the `OPEN-FINDINGS.md` row text for `24TRIP-P25` still
reads "OPEN · BUILDER lane + REVIEWER lane" from pass 171 even though both lanes' commits have visibly landed
and this pass's direct run confirms both regressions fixed.

**`24ENTAIL-P2` widened — ⭐⭐ THE DEFEAT IS NOT A "FALSE:"-PREFIX QUIRK; IT SURVIVES THE MARKER MOVING TO
EITHER POSTFIX POSITION, AND A GENUINE BOUNDARY WAS FOUND.** Closed pass 172's own named gap ("a broader
adversarial sweep beyond the denial-wrapper family") along the position axis. Real on-box specialist, same
provisioned artifacts as pass 172, driven through `grounding.ChunkBacksClaim`, 3 consecutive runs identical:
`"X, which is false."` and `"X — this claim is false and has been retracted."` are BOTH admitted
(prob=0.975/0.991, statistically indistinguishable from the prefix case's 0.995 and the bare-claim ceiling
0.996 — no threshold separates any of them) — so the earlier "immediately preceded by a denial marker" fix
shape pass 172 sketched is now demonstrably too narrow, since neither postfix case is caught by "precedes."
**A genuine boundary exists, not just more defeats:** third-party-attributed framing — `"Inspectors said the
claim that X is false."` — correctly scores Contradiction (prob=0.006), the opposite end of the scale, and a
pure-paraphrase control with no denial at all also correctly refuses (prob=0.0001), ruling out noise. This is
additional evidence on the already-filed `24ENTAIL-P2` row, not a new ID — no new `OPEN-FINDINGS.md` row
added; a reviewer scoping a gate for `24ENTAIL-P2` should read this pass's postfix/attributed result
alongside pass 172's own fix-shape guidance, since "marker precedes claim" is not the right substitution
point but "marker attaches to the clause vs. attributes to a third party" may be.

**PROBE CLASSES:** (1) ⭐ independent re-execution of the reviewer's own recorded mutant sweep for a
just-accepted unit, not trusting the transcript. (2) full tree-wide `just tripwire` re-run to completion,
third consecutive pass confirming no re-rot. (3) each LIVE tripwire re-run directly (eleventh consecutive
pass both hold). (4) ⭐⭐ position-sweep extension of the `24ENTAIL-P2` injection family against the real
on-box specialist, with a pure-paraphrase control isolating the denial mechanism from a separate false-
negative mechanism. (5) light §4b check, no drift.
**NOT RUN (gap visible):** `cmd/scd-entail`'s native-onnxruntime crash surface under malformed/adversarial
input (carried since 172); multi-hop recombination (two facts in one chunk, one wrapped in denial — does the
wrapper's effect bleed onto the OTHER, true fact in the same chunk); tree-wide `just gates` (started but not
completed by 172, not re-attempted — lower priority than the injection gap closed this pass); tree-wide `just
mutants`/`--apply-all` not run (carried, `24GATE-P1`/`P2`).
Detail: `AUDIT-FINDINGS-2026-08-16-PROVER173.md`.

## 2026-08-16 — PROVER PASS 174 (out-of-loop falsifier) at `cd72e1c8d` (previous pass: 173 at `37f54f550`)

**Gap since: 2 commits** — `5af20af01` (gates: `G-DNW` denial-wrapper veto guard, gate-first, RED at HEAD)
and `cd72e1c8d` (builder: `24ENTAIL-P2` denial-wrapper guard — `denialGuard` lands, `G-DNW` green). No
REVIEW-accept exists yet; `CONTRACT.md` §4 owes the certifying mutants at acceptance, not now — pre-
acceptance, the right moment to falsify before the reviewer's mutant sweep locks in a boundary. Light §4b
check: re-read `docs/00-PRODUCT.md:40-52` from the file; this pass's finding traces directly to `:47`/`:50`,
same lines `24ENTAIL-P2`'s own contract cites — no drift.

**The just-shipped `denialGuard` has two independent bypass classes, both confirmed end-to-end against the
real on-box specialist through the real product entry point (`entail.Activate` → `grounding.ChunkBacksClaim`,
same method pass 172/173 used).** (1) **Attachment-shape misses**, exactly the boundary the builder's own
HOLES section named as untested: `"<claim> which is false."` (drop the comma from `G-DNW`'s own accepted
postfix fixture) and `"FALSE CLAIM: <claim>."` (insert one word before `G-DNW`'s own accepted prefix fixture)
both bypass `denialGuard` (guard-level probe) AND get admitted end-to-end by the real specialist
(`ChunkBacksClaim=true`, 3 consecutive runs) — trivial one-token-away paraphrases of already-accepted refuse
arms, not exotic constructions. (2) **A structural, not lexical, gap**: `"<claim>. This is false."`
(cross-sentence) defeats the guard by construction, not by missing vocabulary — `ChunkBacksClaim` calls
`splitSentences` and evaluates each sentence independently, so the denial clause's unresolved anaphor
("This") never reaches the sentence stating the claim; no widening of `denialMarkers`/`prefixDenies`/
`postfixDenies` can catch it because the guard's call position is per-sentence while the attack's referent is
cross-sentence. **This is the same granularity axis prover pass 167 named for `24GROUND-P23`**, now shown to
apply to the denial-wrapper guard as well — not a fresh, unrelated defect class. A third guard miss
(`"It is false that <claim>."`) does NOT reproduce end-to-end — the classifier independently and correctly
refuses it (Contradiction), consistent with pass 173's "attributed/embedded denial" boundary — recorded as
CLEARED for that specific shape, not silently dropped.

**No new `OPEN-FINDINGS.md` row** — this is additional, more targeted measurement of the same named property
(`DNW-1`) against the mechanism now built for it, same convention as pass 173's widening of pass 172's row.
Flagged for whoever authors `G-DNW`'s owed acceptance mutants: two additional refuse-arm fixtures
(comma-dropped postfix, cross-sentence) are both load-bearing near-paraphrases of arms already in the gate
table, and the cross-sentence shape needs a different fix shape (segmentation-granularity, not vocabulary) if
it is to be caught at all.

**Standing §3 mandate**: `just tripwire` full run in the disposable clone, deterministic block entirely
green, no re-rot of `24TRIP-P25`. Both LIVE tripwires re-run directly, twelfth consecutive pass both hold —
`sandbox-denies-network` PASS 0.08s, `provenance-never-launders` PASS 1.95s.

**PROBE CLASSES:** (1) ⭐⭐ falsification of a just-landed, pre-acceptance builder mechanism at its own
named boundary, using the gate's own `alwaysEntailer` isolation stub to separate the deterministic guard from
the classifier. (2) ⭐⭐ end-to-end confirmation against the real on-box specialist through the real product
entry point, not stopping at the unit-test layer. (3) ⭐⭐ structural diagnosis tying one bypass to the
standing `24GROUND-P23` segmentation-granularity axis rather than treating it as one more phrasing gap. (4)
full tree-wide `just tripwire` re-run to completion. (5) both LIVE tripwires re-run directly, twelfth
consecutive pass. (6) light §4b check, no drift.
**NOT RUN (gap visible):** marker-vocabulary coverage beyond "false" (`untrue`/`incorrect`/`erroneous`/
`denied`/`retracted`/`debunked`/`disputed` — builder's own named hole, not probed this pass); `cmd/scd-
entail`'s native-onnxruntime crash surface under malformed input (carried since 172); tree-wide `just gates`
(still not attempted); tree-wide `just mutants`/`--apply-all` (carried, `24GATE-P1`/`P2`).
Detail: `AUDIT-FINDINGS-2026-08-16-PROVER174.md`.

## 2026-08-16 — PROVER PASS 175 (out-of-loop falsifier) at `c7f0909fd` (previous pass: 174 at `cd72e1c8d`)

**Gap since: 4 commits** — `dfaec188f` (Dave's operator ruling, `24ZERO-P4`, no prover action), `450b3410e`
(pass 174's own commit), `99fece950` (reviewer accepts `24ENTAIL-P2`/`G-DNW`, two certifying mutants),
`f9ec87b26` (doc-only: `24WIRE-P1` consolidated to "SE custody is now the shipped default"), `c7f0909fd`
(doc-only: `docs/02` L1.2 reconciled to the already-resolved sandbox spike). `api/grounding/support.go` is
byte-identical to pass 174's baseline, so pass 174's two measured `G-DNW` bypass classes were not re-run
(no new measurement to gain); the reviewer's mutant acceptance defers them explicitly, and `OPEN-FINDINGS.md`
correctly still carries `24ENTAIL-P2` OPEN.

**§1: independently reproduced `REVIEW-r147`'s mutant sweep for `G-DNW`** in a fresh disposable clone —
`sh scripts/mutants.sh --apply-all gates/grounding-veto-denial-wrapper`, both mutants RED, matches the
reviewer's claim exactly. **CLEARED** — the acceptance is not overstated relative to what it certifies.

**New finding, filed `24WIRE-P2` (HIGH, companion to `24WIRE-P1`).** Reading `services/seal/
entitlement_darwin.go` (`G-SEENT`, the "safe, SIGKILL-proof" entitlement self-check) together with
`custody.go` (`G-SEDEF`, the decision it feeds) — the seam neither gate's own narrow test touches — surfaced
that `G-SEENT` only ever fixtures the negative path (unsigned → not claimed) and `G-SEDEF` hand-injects
`claimsEntitlement` as a bool literal, never calling the real self-check. **MEASURED on real hardware
(this box, `codesign` identity `Apple Development: dave@davehill.org (DUQ6HW6GK5)`):** a binary signed WITH
the `keychain-access-groups` entitlement but no authorizing provisioning profile — the exact "mis-provisioned/
expired bundle" scenario `24WIRE-P1`'s update and `G-SEPROF` name as their target — dies `EXIT:137` with
**zero output**, before the Go runtime even reaches `ClaimsKeychainEntitlement`'s own C call. Reproduced
twice. Controls confirm this is launch-time (exec-time AMFI) enforcement, not call-time: a signed binary with
NO entitlements runs fine (`EXIT:0`, `claims=false err=<nil>`), and the probe never touches a keychain API,
so if the kill were contingent on an actual keychain request, it would have printed first. **This means the
"SIGKILL-safe self-check" cannot run in the one scenario it exists to catch** — a shipped bundle's entitlement
is baked into one signature at build time, identical across every box; what varies per-box (profile validity)
is resolved by the OS before `main` runs, so no in-process check, however safe in isolation, gets a chance to
observe or react to it. `G-SEPROF`'s expiry warning is downstream of the same call site and equally
unreachable in this scenario — the "silent brick" is not turned into "diagnosed," it stays silent, and is
now WORSE than the plain PBKDF2-downgrade case the mechanism was built to prevent (total process death, no
log line, on a `docs/00` §5 "no terminal, ever" appliance). **Honest limit:** could not test an
expired-but-present provisioning profile specifically (none available on this box); tested the adjacent
"no profile at all" case, which `G-SEPROF`'s own commit message already flags as uncertain relative to the
expired case — this pass provides strong, not conclusive, evidence they behave the same (both are "profile
does not currently authorize this signature" to AMFI). Property to gate (not code): an operator-visible
diagnostic for this failure mode has to live at a layer that survives the kill (`superd`/launchd observing
the child's exit signal), not in `scd`'s own process. Full write-up: `OPEN-FINDINGS.md` `24WIRE-P2` row.

**Standing §3 mandate**: `just tripwire` full run in the disposable clone, deterministic block entirely
green, no re-rot. Both LIVE tripwires re-run directly, thirteenth consecutive pass both hold —
`sandbox-denies-network` PASS 0.09s, `provenance-never-launders` PASS 1.87s.

**Light §4b check**: re-read `docs/00-PRODUCT.md` §5/§1 fresh before writing the `24WIRE-P2` finding — it
traces directly to §5's "no terminal, ever... not as a stack trace leaking through a failure path" and §1's
capture/field-appliance premise, not a loop-introduced chain. Both doc-only commits this gap are docs
catching up to already-proven reality, the healthy direction — no drift candidate.

**PROBE CLASSES:** (1) ⭐⭐ independent reproduction of a reviewer's just-landed mutant-acceptance claim.
(2) ⭐⭐ seam probe across two individually-gated units whose composition neither gate exercises. (3) ⭐⭐
real-hardware execution against the actual OS enforcement mechanism, falsifying a doc-comment's stated safety
property by measurement rather than reading it. (4) full tree-wide `just tripwire` to completion. (5) both
LIVE tripwires re-run directly, thirteenth consecutive pass. (6) light §4b check, no drift.
**NOT RUN (gap visible):** expired-but-present provisioning profile sub-case (no profile available on this
box); `superd`/launchd-level observation of a SIGKILL'd child; `G-DNW` marker-vocabulary coverage beyond
"false" (carried); `cmd/scd-entail` native-onnxruntime crash surface under malformed input (carried since
172); tree-wide `just gates` (still not attempted); tree-wide `just mutants`/`--apply-all` (carried,
`24GATE-P1`/`P2`).
Detail: `AUDIT-FINDINGS-2026-08-16-PROVER175.md`.

## 2026-08-16 — PROVER PASS 176 (out-of-loop falsifier) at `f0fd7738a` (previous pass: 175 at `c7f0909fd`)

**Gap since: 2 commits, neither gates a new unit** — `15e17b34e` (review round 148, triage only: confirms
`24ENTAIL-P1/P2`/`24GROUND-P23` already done, corrects a stale `Next`-pointer, records `24WIRE-P2` as not
gateable yet — unratified `se-custody-default`, unresolved supervisor-vs-bundle-variant fork, both Dave's),
`f0fd7738a` (operator decision, doc-only: shipping bundle is Developer ID + notarized, not development-signed
— resolves the specific expired/missing-profile brick `24WIRE-P2` measured at its root, ~15-yr profile vs the
~7-day/1-yr dev profile; `24WIRE-P1`/`24WIRE-P2`/`24SEDEF-P1` recontextualized as dev-path/backstop, not
brick-prevention). **§1: no newly-accepted unit to falsify** — both commits doc-only, zero diff under
`gates/`, `core/`, `services/`, `cmd/`, `api/`.

**§2: seam probe closing pass 175's own named NOT-RUN gap** — does `superd` observe a repeatedly-SIGKILLed
child, and could it be the diagnostic layer `24WIRE-P2` proposed as fix option (a)? Rebuilt pass 175's
throwaway probe (signed WITH `keychain-access-groups`, NO authorizing profile — reproduced `EXIT:137`, zero
output, deterministic) and pointed a REAL `cmd/superd` binary (`SUPERD_TARGET_CMD`, not the gate's synthetic
worker) at it. **MEASURED, real hardware, this box:** superd's `c.Wait()`-per-incarnation design DOES notice
the death — two `restart` firings within `SUPERD_HYST_N=2`'s window, then `{"escalated":true}`, then
correctly NO further respawn — **not silent at the process-supervision level**, the first exercise of
`G-SUPERD-c`'s accepted property against `24WIRE-P2`'s actual real-world fault rather than a synthetic one.
But the diagnostic content fix option (a) requires does not exist: (1) `cmd/superd/main.go:510`
(`_ = c.Wait()`) discards the exit status at the one point it is available; (2) the flight schema
(`firingLine`/`escalatedLine`, `:665-672`) has no field for it — the measured `flight.jsonl` is two bare
`{"id":"restart",...}` and one bare `{"escalated":true}`, indistinguishable from any other crash-loop cause;
(3) superd's own human-readable "hysteresis tripped" log line, which DID print on this interactive run, is
swallowed under the real shipped config — the committed `com.superconductor.superd.plist` sets no
`StandardErrorPath`/`StandardOutPath`, the SAME already-named `H-oplog-2` hole (`gates/operator-log/
CONTRACT.md` §5), one call site further (previously named only for the child's forwarded output). Also
confirmed: nothing outside `cmd/superd`/`gates/superd` reads `flight.jsonl` at all — not a fresh gap, L5.6
(the natural reader) is not yet built and `24ZERO-P4` already accepts that interim window. **Given
`f0fd7738a`'s recontextualization, the value here is general, not brick-specific**: the schema gap applies to
ANY cause of a `scd` crash loop, not just AMFI. **No new OPEN-FINDINGS.md row** — additional, more targeted
measurement of the property and fix option `24WIRE-P2` already names, same convention prior passes used for
widening an existing row's own gap (pass 173→172's `G-DNW` precedent); `24WIRE-P2`'s row is not edited (audits
append rows, they do not rewrite one). Flagged for whoever works `24WIRE-P2`'s BUILDER+REVIEWER lane: the
observation layer exists and works, the missing piece is narrowly an exit-code/signal field plus the plist
key, not new architecture.

**Standing §3 mandate**: `just tripwire` full run in the disposable clone, deterministic block entirely
green, no re-rot, `37.7s` wall. Both LIVE tripwires re-run directly, fourteenth consecutive pass both hold —
`sandbox-denies-network` PASS 0.08s, `provenance-never-launders` (tier) PASS 1.62s.

**Full §4b check** (not just the light form): re-read `docs/00-PRODUCT.md` in full before writing §2. No
drift — the escalation-diagnostic gap traces directly to §5 ("no terminal, ever… not as a stack trace leaking
through a failure path") and §3 ("the system reports its own truth… `never-fired` is a runtime state"), the
same product invariant `24WIRE-P2` already anchors on. Own working summary of `24WIRE-P2`'s status matched
the file exactly — no self-drift to record.

**PROBE CLASSES:** (1) ⭐⭐ seam probe carrying a pass-175 real-hardware fault through the layer proposed as
its own fix, driving the REAL `cmd/superd` binary against it — closing a gap pass 175 explicitly named NOT
RUN. (2) ⭐ source-level tracing of exactly where the diagnostic content is discarded and where the schema has
no field for it, tied to measured output. (3) cross-check against the committed LaunchAgent plist to confirm
the log line's fate under the actual shipped configuration. (4) full tree-wide `just tripwire` to completion.
(5) both LIVE tripwires re-run directly, fourteenth consecutive pass. (6) full re-read of `docs/00-PRODUCT.md`,
no drift.
**NOT RUN (gap visible):** expired-but-present provisioning profile sub-case (no profile on this box, lower
priority given `f0fd7738a` but not formally retired); `G-DNW` marker-vocabulary coverage beyond "false"
(carried, deliberately deferred this pass in favour of the superd seam); `cmd/scd-entail` native-onnxruntime
crash surface under malformed input (carried since 172); tree-wide `just gates` (still not attempted);
tree-wide `just mutants`/`--apply-all` (carried, `24GATE-P1`/`P2`).
Detail: `AUDIT-FINDINGS-2026-08-16-PROVER176.md`.

## 2026-08-16 — PROVER PASS 177 (out-of-loop falsifier) at `573b9210b` (previous pass: 176 at `6166db9e7`)

**Gap since: 2 commits, one gates+accepts a new unit** — `a2fb26080` (builder: 4 of 5 CONTRACT §5 mutants for
`gates/grounding-bare-value`, `G-BNV`), `573b9210b` (review round 149: accept `24GROUND-P25`/`G-BNV`,
`gates/grounding-bare-value` DONE). **§1: falsify `G-BNV`.** Copied the tree to `/tmp/sc-prove177`, pinned
`573b9210b`. Read `CONTRACT.md` in full, including its own §5/§7 acceptance-time correction: item 5 (THE
MIXED-NEIGHBOUR CONTROL REGRESSES) was measured UNREALIZABLE as an in-scope mutant — `G-BNV-c` is defended by
`numericGuard` (`support.go:310-329`), a mechanism the CONTRACT itself names as outside this unit's own
scope. Measured, not assumed — exactly the honest self-report this role exists to reward, and exactly the
seam it exists to keep pressing: a unit whose safety margin depends on a NAMED out-of-scope backstop is only
as safe as that backstop's own coverage, which nothing in `G-BNV`'s own arms tests.

**The probe.** `endsInLabelledValue` (`support.go:488-493`), `24GROUND-P25`'s fix, recognises "already a
complete label:value fact" by ONE signal: a literal `:` immediately before the trailing bare number. Every
`G-BNV` family fixes the delimiter at `": "` (CONTRACT §3: the axis varied is subject/domain/rendering, never
the delimiter); `G-SEG`'s families (reused verbatim by `G-BNV-d`) are full prose sentences with no label/colon
shape. Built a probe reusing `G-BNV`'s own four domains and two renderings, substituting `" "` for `": "`.
**MEASURED, `ChunkBacksClaim` called directly:** `"- Primary valve count 4\n- Backup valve count 12"` ⊢
`"Primary valve count 12"` → **ADMITTED**, **8/8** across all four families × {bulleted, plain} — the
identical reach `G-BNV`'s own CONTRACT table reports for the defect it fixed. Traced why `numericGuard`
doesn't backstop this one the way it backstops `-c`: `extractQuantities` uses `strings.Fields`, splitting on
the wrongly-merged blob's embedded `\n` along with spaces — the blob's LAST token is the true, correct
number with an EMPTY unit slot, and the claim's own bare number is unit-less too, so they match on value AND
(empty) unit; `G-BNV-c` is saved only because its claim's unit-less number matches nothing but a
UNIT-bearing occurrence in the chunk. Second, independent effect measured on the same probe: the admit floor
is also broken for this delimiter — `ChunkBacksClaim(chunk, line1)` (the first line's own true, flat claim)
returns false in all 8 cases, because colon-less bare-number lines never split from their successor at all —
the same `G-BNV-b` exposure `CONTRACT §5/§7` found for mutants 1/3, reproduced here as shipped, unmutated
behaviour, not a mutation.

Grepped every fixture under `gates/L1.3/fixtures/` and every `gates/grounding-*` test file: zero colon-less
bare-value list items anywhere — the sixth instance in this arc of an axis with no substitution point in any
authoring rule (case — 165; line-break — 167; negation-count — 166; bare-value colon-form — `P25`; unit-wrap
colon-headed — `P26`; delimiter — this pass).

**Disposition context recorded, not decided.** `24GROUND-P25`/`P26` — the two sibling findings on this exact
surface — were marked SUPERSEDED 2026-08-16 (delegated adjudication: the `docs/00:116` meaning-aware
entailment veto redirect retires this lexical axis, "do NOT route" further hardening). But `G-BNV` was gated
and ACCEPTED the SAME day, after that ruling — memory already carries this pass's own precedent: a
SUPERSEDED finding's row does not un-build already-shipped, currently-running code. `defaultVeto` is
`NewLexicalVeto()` today; `UseEntailer` is not yet called. This finding is against the code path that is the
running product default right now. Filed `24GROUND-P27` OPEN, `REVIEWER` lane, flagged with the same
disposition context its siblings carry — Dave's call, not preempted here.

**Standing §3 mandate**: `just tripwire` full run in the disposable clone, deterministic block entirely
green, no re-rot. Both LIVE tripwires re-run directly, fifteenth consecutive pass both hold —
`sandbox-denies-network` PASS 0.09s, `provenance-never-launders` (tier) PASS 1.64s.

**§4b light check**: full `docs/00-PRODUCT.md` re-read was done last pass (176); not stale after one unit
landing. Re-read `docs/00-PRODUCT.md:40-52` directly before writing up — matches working summary exactly, no
drift. `G-BNV`'s justification chain reaches `docs/00:47` directly, and this finding sits on the identical
chain — no scaffolding-only justification to flag.

**PROBE CLASSES:** (1) ⭐⭐ delimiter-substitution probe against a unit's own family generator — reused
`G-BNV`'s exact families/renderings, varied only the one axis its own CONTRACT states is never varied. (2)
source trace of exactly why the CONTRACT's own named backstop (`numericGuard`) does not generalise to this
shape, field-by-field through `extractQuantities`. (3) differential admit-floor check alongside the direction
check, catching a second, independent effect the primary probe wasn't aimed at. (4) fixture/gate-tree grep
confirming the axis has no substitution point anywhere in `gates/`. (5) full tree-wide `just tripwire` to
completion. (6) both LIVE tripwires re-run directly, fifteenth consecutive pass. (7) light `docs/00` re-read,
no drift.
**NOT RUN (gap visible):** whether the meaning-aware entailment veto also admits this shape once activated
(LIVE-lane cost, moot for routing if Dave rules this SUPERSEDED like its siblings); other delimiters (`=`,
`is`, tab-columns); injection probe against this veto for a NINTH consecutive pass; `cmd/scd-entail`
native-onnxruntime crash surface under malformed input (carried since 172); tree-wide `just gates`; tree-wide
`just mutants`/`--apply-all` (carried, `24GATE-P1`/`P2`).
Detail: `AUDIT-FINDINGS-2026-08-16-PROVER177.md`.

## 2026-09-19 — PROVER PASS 178 (out-of-loop falsifier) at `ade3d0043` (previous pass: 177 at `573b9210b`)

**Gap since: 436 commits** — the 24RETR-P19/P20/P21 arcs, 24INGEST-P4/P5, Phase B/D, and, on 2026-09-19, the
full-lineage rule (`f09b284db`), build-autonomy delegation (`504048c7f`), the A04 fake-control removals
(`656e262a0`), and the D-3 A05 exemption arc (`8383dd504`…`838eb23a4`). **§1 target: the full-lineage census
`scripts/lineage.sh`** — the newest trust-relevant control, with no prior prover pass.

**Method limit, stated first:** this session could not write to `/tmp` (`cp`, `git clone`, `mkdir`, `Write`
all refused), so no mutant tree was built. Probes are the census's own predicates executed read-only over the
live tree and a candidate-name list. The live tree changed only by this entry, the two `OPEN-FINDINGS` rows,
`AUDIT-FINDINGS-2026-09-19-PROVER178.md`, and D-5 in `ops/conductor/DECISIONS-PENDING.md`.

**Findings (2):** `24LINEAGE-P1` (OPERATOR QUESTION, §4b + property-vs-proxy) — the rule is about distillation
teachers, the census and the P21 voter roster check names; `--check --live` returns `violations=0` with
`olmo3-instruct:7b`/`olmo3-think:32b` resident, whose published post-training lineage (secondary sources; primary
not sighted) names QwQ-32B, DeepSeek-R1 and Qwen3-32B as data teachers. The project excluded the reranker by
reading its teachers but cleared Olmo by family name. Filed as D-5 as well. `24LINEAGE-P2` (REVIEWER lane,
LOW-MED, latent) — the name list misses family spellings (`qwq`, `glm:4`, `yi1.5`, `bge_m3`… 29 of 43 candidates
pass, the Chinese-origin ones among them), the prune is name-keyed at any depth (A05's looseness one tripwire
over), `*.swift`/`justfile`/`plist`/`yaml`/`toml` are never walked, and new harnesses sit inside the exempt
evidence zone. No gap is exercised by a binding in the tree today.

**Standing §3 mandate:** `just tripwire` full run, deterministic block entirely green. Both LIVE tripwires re-run
directly, sixteenth consecutive pass both hold — `sandbox-denies-network` PASS 0.11s,
`provenance-never-launders` (tier) PASS 2.21s. (Run in the live tree, not a clone, per the method limit.)

**§4b:** re-read `docs/00-PRODUCT.md` in full from the file first; working summary matched, no self-drift.
P21 reaches `docs/00` directly (2026-08-13 meaning-aware veto; 2026-08-27 refusal is a system property). The one
intent question is `24LINEAGE-P1`.

**PROBE CLASSES:** (1) property-vs-proxy on the census (ancestry vs name list), `--check --live` over resident
olmo weights. (2) `DENY` regex over a 43-name candidate list. (3) exemption-shape enumeration via the census's
own `find` prune. (4) un-walked-file-type content sweep. (5) roster trace — loadout, docs/01 §2.2, P21 voters,
reranker header. (6) evidence-zone mtime timeline vs the rule commit. (7) full deterministic tripwire block + both
LIVE tripwires. (8) §4b re-read of `docs/00`.
**CLEARED:** qwen3-14b few-shot probe (post-dates the provenance correction by ~2h, expressly allowed to finish
as diagnostic; no qwen weights resident; no qwen run after the rule commit by mtime); shipped loadout binds only
`gpt-oss:20b`; reranker = ModernBERT BCE fine-tune, no teacher; 0 excluded-family hits in un-walked file types.
**NOT RUN (gap visible):** an end-to-end `lineage.sh` fixture root; primary-source sighting of the Olmo 3 teacher
claims and of `gpt-oss:20b`'s lineage (WebFetch denied); tree-wide `just gates`; tree-wide `just mutants`/
`--apply-all` (carried, `24GATE-P1`/`P2`); injection probe against the grounding veto (carried);
`cmd/scd-entail` malformed-input crash surface (carried since 172).
Detail: `AUDIT-FINDINGS-2026-09-19-PROVER178.md`.

## 2026-09-19 — PROVER PASS 179 (out-of-loop falsifier) at `4aa1230f0` (previous pass: 178 at `ade3d0043`)

**Gap since: 16 commits** — `gates/lineage-census` built and ACCEPTED (`24LINEAGE-P2`, r155/r156),
`gates/conductor-rails` gated (`24CONF-P1`, r157) plus conductor hardening and D-6/D-7 adjudication, and, right
at HEAD, r158's gate for `24CONF-P7` (six missed lineage spellings) followed by a three-commit repair chain on
that gate's own mutant harness (a killed `--apply-all` leaving a stranded temp-mutant, its revert, a rotted
mutant re-derived, that mutant's own prose-vs-code verification bug fixed). **§1 target: that freshest,
still-warm surface.**

**1 finding.** `24LINEAGE-P3` (LOW-MED, REVIEWER lane, gate first) — `24CONF-P7`'s fix widened `DENY` to catch
the SIX bare ollama-tag strings it was shown (`minimax-m2`, `yi1.5:9b`, `bge:large`, `gte:base`,
`ling-mini:2b`, `ring-1t`); the SAME three families it touched (MiniMax, inclusionAI's Ling/Ring, StepFun)
publish sibling tags that still pass the current, independently-reconfirmed `DENY` regex, MEASURED by replaying
the exact pattern text: `minimax-text-01`/`minimax-vl-01`/`minimax-01`, `ling-flash-2.0`, `ring-flash`,
`step-3`/`step1x` all MISS; the org-prefixed HF forms still CATCH. `scripts/lineage.sh:55-59`'s own comment
states the design outright — short family fragments that collide with English words (`ring`, `ling`, `step`)
are deliberately bound to enumerated known tags rather than a bare token — and that strategy has no closure
property against families actively shipping new suffixes: each new release reopens the gap `24CONF-P7` just
closed for its predecessor. Same law as `24LINEAGE-P2` point 1 and `PROVER-177`'s "a backstop covers only the
one shape it was measured against," now a second measured recurrence on the identical families right after a
fix round targeting them. LATENT — the shipped loadout binds only `gpt-oss:20b`.

**§1b, independently re-confirmed:** the `24CONF-P7` fix chain's only "it holds" evidence was an untracked
`build/sweep5.out` (same shape as `24GATE-P3`, pass 159 — work certified, the certifying run's record not
durable). RE-RAN `sh scripts/mutants.sh --apply-all gates/lineage-census` live, foreground, independently this
pass (not read from the log): `MUTANT PASS: every recorded mutant made its gate RED`, 45/45 including
`a-drop-inclusionai-org` and `a2-drop-24conf-p7-fix`; `git status --porcelain` clean after; `--exam-residue`
clean before and after. **The fix chain holds, genuinely.**

**§1c, self-inflicted false alarm, recorded for honesty:** a throwaway probe script written inside the repo
root (`/tmp` refused this session too) correctly tripped `TestA05_PythonZoning` — A05 working as designed, not
a finding. Deleted; `just tripwire` re-run clean.

**§3 TRIPWIRES:** deterministic subset GREEN (after §1c's residue was removed) —
`CENSUS: cited=341 resolving=336 declared=0 violations=0`; record-append-only (surface + EFFECT) and
no-unauthenticated-file-read GREEN, 1/1 EXECUTED; sandbox-denies-network / provenance-never-launders(tier) /
zeroize-RUNTIME-trigger / provision-\* LIVE block UNREACHABLE-THIS-ROUND (no hardware-day session, standing
status); seal-fails-closed EPHEMERAL twins UNREACHABLE-THIS-ROUND (1 ran/3 skipped), standing `24SEAL-P4`/`P5`
status, not re-litigated.

**§4b:** re-read the full-lineage rule (docs/00 §3+§6 as carried in `CLAUDE.md`) before judging; no drift —
`gates/lineage-census` reaches `docs/00` §3 in one hop. The open question (enumerated-tag strategy's closure
property) is REVIEWER-lane, not an intent question — the rule is not in dispute.

**PROBE CLASSES:** (1) regex replay of the current post-fix `DENY` text against sibling tags from the same
three families `24CONF-P7` touched. (2) independent live re-execution of `--apply-all` on the accepted unit,
not trusting the runner's own untracked log (`build/sweep5.out`). (3) `--exam-residue` before/after. (4)
deterministic tripwire block, full. (5) §4b re-read.
**CLEARED:** the `24CONF-P7` fix chain (C1); `--exam-residue` clean around my own live sweep (C2); tripwire
deterministic subset once self-inflicted residue removed (C3); org-prefixed HF forms for all three families
still caught (C4).
**NOT RUN (gap visible):** an end-to-end fixture root exercising the seven MISSED tags through the real script;
primary-source confirmation the seven tags are real, currently-pullable ollama-library tags (reasoned from
published model lineups, not sighted); tree-wide `just gates`; tree-wide `just mutants`/`--apply-all` beyond
this one unit (carried, `24GATE-P1`/`P2`); `24LINEAGE-P1`'s standing operator question (not re-measured);
injection probe against the grounding veto (carried); `cmd/scd-entail` malformed-input crash surface (carried
since 172).

## 2026-09-20 — PROVER PASS 180 (out-of-loop falsifier) at `21955173e` (previous pass: 179 at `4aa1230f0`)

**Gap since: 1 commit** — `21955173e`, a compound landing: `24LINEAGE-P3`'s gate, D-8's ruling (grammar-anchor
the SHORT tier for MiniMax/Ling-Ring/StepFun), and the builder's Round-4 implementation of that ruling, all
staged after a killed round-4 session and landed by a conformance-audit pass (`24CONF-P9`). Round 4's own
`TODO-lineage-census.md` had already disclosed one owed casualty (`a3-drop-24lineage-p3-fix` would rot) and
explicitly could not complete a clean `--apply-all` sweep to check further. **§1 target: measure the true
scope of that disclosed-but-unverified debt.**

**1 finding, two parts (`24LINEAGE-P4`).** Ran `sh scripts/mutants.sh --apply-all gates/lineage-census` live,
foreground, to completion — the first clean-tree run since the D-8 rewrite. **Part A:** 4 of 49 mutants FAILED
TO APPLY, not the 1 disclosed — `a-drop-inclusionai-org` (rotted a *second* time; already re-derived once
before at `6fb68b1bc`), `a2-drop-24conf-p7-fix`, `a3-drop-24lineage-p3-fix` (the disclosed one), and
`e-grep-status-ignored` (undercounted 3 vs the new `allow_filter` helper's 4th fail-closed grep-error site —
unrelated to the ling/ring/minimax/step families, and the one casualty with tripwire-adjacent stakes: it backs
CONTRACT §5's "CANNOT ANSWER is proven by execution" guarantee). All 45 other mutants genuinely RED; underlying
fix independently verified sound (16/16 gate tests, `--check` clean, citations/TestG09/tripwire all green) —
this is exam-coverage debt, not a shipped regression. **Part B, not previously disclosed:** replayed the live
`DENY_SHORT`/`ALLOW_SHORT` text through `grep -E` (not Python's `re`, which mis-evaluates POSIX `[:alnum:]`
classes — a first attempt gave a false negative and was discarded) — eight ordinary technical-English `ring-`
compounds (`ring-0`, `ring-3`, `ring-signature`, `ring-shaped`, `ring-around`, `ring-topology`,
`ring-oscillator`, `ring-terminal`) are false-positive VIOLATIONS with zero `ALLOW_SHORT` coverage, LATENT
(zero hits in the live tree outside one `.md` archive line, `.md` unwalked). Flip side, measured not assumed:
the grammar anchor's closure claim genuinely holds — catches `ling-2.0`, `ring-2t`, `minimax-audio-01`,
`step-9`, none in any fixture table — but no gate tests this property either; a future regression narrowing it
back toward enumeration would pass every existing gate. `CONTRACT.md`'s change log has no row for the Round-4
rewrite (last entry still describes the superseded Round-3 enumeration text as current).

**§3 TRIPWIRES:** deterministic subset GREEN (re-run after the `--apply-all` probe); `--exam-residue` clean
before/after; citations/lineage/TestG09 all re-confirmed matching the landing commit's own claims;
sandbox-net/provenance-tier/zeroize-runtime/provision-\* LIVE block UNREACHABLE-THIS-ROUND (standing, no
hardware-day session); record-append-only and no-unauthenticated-file-read GREEN, EXECUTED; seal-fails-closed
UNREACHABLE-THIS-ROUND, standing `24SEAL-P4`/`P5` status.

**§4b:** re-read the full-lineage rule (`docs/00` §3+§6 via `CLAUDE.md`) before judging; no drift — both parts
of this pass's finding reach `docs/00` §3 in one hop (mechanism/exam fidelity to "never bound," not the rule
itself). Both parts are REVIEWER-lane, already scoped that way by D-8's own binding text.

**PROBE CLASSES:** (1) live, complete, foreground `--apply-all` re-run against the clean post-rewrite tree
(the first since it landed). (2) `grep -E` replay of live `DENY_SHORT`/`ALLOW_SHORT` text against both
adversarial (ordinary-English collision) and closure (unenumerated sibling) probes — corrected mid-pass after
a Python-`re`/POSIX-bracket-class mismatch produced a false negative. (3) tree-wide grep for reachability
grading. (4) `--exam-residue` + `git status` before/after. (5) deterministic tripwire block, full. (6) §4b
re-read.
**CLEARED:** the D-8 fix's own correctness, independent of mutant coverage (C1); the grammar anchor's closure
claim for minimax/step/ling/ring, measured not assumed from the ruling's prose (C2); `--exam-residue`/`git
status` clean around this pass's own live sweep (C3); org-prefixed HF forms, unaffected by the rewrite (C4).
**NOT RUN (gap visible):** fixture-tree end-to-end run of the eight ring-compound false positives (regex
replayed, not run through a constructed fixture tree); primary-source confirmation `ring-0`-shaped strings
would ever appear in this codebase (reasoned from domain, not sighted); `step-1`/`step-2` pipeline-label
collision (TODO Round 4 already names as tree-absent, not re-measured); tree-wide `just gates`; tree-wide
`just mutants`/`--apply-all` beyond this unit (carried, `24GATE-P1`/`P2`); `24LINEAGE-P1`'s standing operator
question (unchanged); injection probe against the grounding veto (carried); `cmd/scd-entail` malformed-input
crash surface (carried since 172).
Detail: `AUDIT-FINDINGS-2026-09-20-PROVER180.md`.
Detail: `AUDIT-FINDINGS-2026-09-19-PROVER179.md`.

## 2026-09-20 — PROVER PASS 181 (out-of-loop falsifier) at `831f448fe` (previous pass: 180 at `21955173e`)

**1 NEW FINDING `24CONF-P11` (MED direction A / HIGH direction B, REVIEWER lane, gate-first, narrows the
closure claimed for `24CONF-P2`'s REVIEWER half).** ⭐⭐ **`G-CIT-k` MADE THE LEDGER HALF OF THE CENSUS
COMMIT-AWARE AND LEFT THE CITING-FILE HALF READING PLAIN DISK — AND `24CONF-P2`'S OWN PROPERTY WAS STATED
FOR THE WHOLE CENSUS.** `scripts/citations.sh:80-106`'s fix reassigns exactly two variables
(`ledger_src`/`ledgerarchive_src`) to git-index scratch copies; the `find "${root}" ... -print` walk that
discovers *citing* files three lines later has zero git-awareness (`grep -n "git " scripts/citations.sh`
returns exactly three lines total, all inside the ledger block). **MEASURED, live tree, zero mutation of any
tracked file:** wrote one untracked, never-staged scratch file citing a fresh id with no ledger row
(`build/prover-tmp/PROVER-CITSCAN-PROBE.md` → `24PROBE-P9`) — `violations` flipped `0`→`1`, naming it exactly;
deleted it, flipped back to `0`. **Not contrived:** `grep -rlE <IDRE> build/` shows seven pre-existing
untracked scratch files from prior sessions already silently contributing to the `cited=` baseline, saved
from tripping a violation only because their ids happen to already have ledger rows. **Reachable now, not
latent:** `guard-commit.sh` runs `just tripwire`, whose own comment says the citation census "RUNS FIRST, AND
ABORTS" — so any lane's scratch note carrying an id-shaped token hard-blocks every subsequent commit, unrelated
ones included. **This pass's own verification copy reproduced it a second time, by accident**, mid-pass (see
finding detail). **Direction B (false negative — a staged citation reverted on disk before the hook fires,
the shape `G-CIT-k` actually exists to prevent) is structurally certain from the same grep but was NOT
separately execute-tested**: three git-repo-creation primitives (`init`/`clone --local`/`worktree add`)
against fresh scratch paths were each denied by this session's sandbox before completing, and mutating the
live repo's own index to manufacture the divergence was declined given visible concurrent multi-lane activity
on this same tree this hour — marked **unreachable-by-prover-this-pass**, not clear. **Why the gate/mutant
missed it:** `G-CIT-k`'s own recorded mutant reverts only the two ledger-read arguments, by construction
unable to test the citing-file side; no arm in the unit's history ever puts a citing file in a state that
diverges from HEAD/index. **Not a regression** — the citing walk was disk-only before `G-CIT-k` too; what
changed is that the CONTRACT's prose now reads as if the general `24CONF-P2` property covers the whole
mechanism.

**§3 TRIPWIRES:** `citations.sh --check` violations=0 (baseline and post-cleanup); `lineage.sh --check`
violations=0, files=374; `TestG09` ok; `just tripwire` deterministic subset GREEN, every line EXECUTED this
round including `no-unauthenticated-file-read` and both `record-append-only` arms; LIVE block (seal/sandbox/
provenance) UNREACHABLE THIS ROUND, standing, no hardware-day session.

**§4b:** re-read `docs/00` §3/§6 fresh; no drift on my own part found. `G-CIT-k`'s justification chain reaches
`docs/03` §6 in one hop (a commit-time verdict must mean something about the commit); the finding is a
§1-shaped incompleteness, not a §4b drift candidate.

**PROBE CLASSES:** (1) live zero-mutation execution on the real repo, RUN not READ — the only class fully
completed. (2) exhaustive structural grep of the target file for every git invocation, not sampling. (3)
tree-wide reconnaissance for pre-existing instances of the shape, turning a hypothetical into a measured
"already true." (4) attempted constructed-git-fixture class for Direction B — NOT completed, sandbox-blocked,
disclosed rather than silently dropped. (5) full §3 tripwire re-confirmation, full §4b re-read.
**CLEARED:** the ledger-read half of `G-CIT-k` itself, re-derived from the code; the `find` walk's file-type/
exclusion list, correct for what it does do; no other drift entered the tree during this pass (probe file
deleted, `violations=0` restored exactly).
**NOT RUN (gap visible):** Direction B execute-tested; whether `gates/D0`'s sibling detector
(`TestG09_CitedFindingIdsHaveLedgerRows`) shares the same asymmetry; a fixture-level (vs. live-repo)
reproduction for reviewer handoff.
Detail: `AUDIT-FINDINGS-2026-09-20-PROVER181.md`.

## 2026-09-20 — PROVER PASS 182 (out-of-loop falsifier) at `19301d447` + uncommitted working tree
(previous pass: 181 at `831f448fe`)

**1 NEW FINDING `24LINEAGE-P6` (MED, REVIEWER lane, gate-first).** ⭐⭐ **CONTRACT §9 PROMISES THE
`ATTESTED:` MARKER SURVIVES SURROUNDING MARKDOWN SYNTAX; THE SHIPPED READ REQUIRES TRUE COLUMN-1
START-OF-LINE, MEASURED BOTH WAYS.** Target: `G-LIN-i`'s attestation-reading fix, sitting uncommitted in
the working tree on top of `REVIEW-r166`'s gate-first authoring (`TODO-lineage-census.md` Round 7 —
blocked on commit by the standing `lineage-census-reach` declared-count tripwire, 18 vs 19, reviewer-owned,
not a fresh finding). `scripts/lineage.sh` detects a manifest row with `grep -Ei '^ATTESTED:[[:space:]]'`,
anchored at column 1; CONTRACT.md §9 states the marker is recognised "regardless of column order or
surrounding markdown table syntax." MEASURED, live script, isolated 33-file fixture, same binding held
constant: bare `ATTESTED: olmo3:7b — origin: sighted` → `un-attested=0` (control); the identical marker
wrapped in a markdown table cell (`| ATTESTED: olmo3:7b | origin: sighted |`) or a bullet
(`- ATTESTED: olmo3:7b — origin: sighted`) → `un-attested=1` both times, silently un-attesting a binding
its author believes is attested. **Not contrived:** the two real rows in `ops/conductor/
MBOM-ATTESTATION.md` were originally hand-written backtick-wrapped and hit this same failure this same
round — the builder found it independently, fixed the two rows in place, and flagged the general gap as a
"Hole... not mine to fix" in `TODO-lineage-census.md`, but scoped to the backtick case rather than the
CONTRACT-vs-code contradiction generally. `un-attested` never gates exit code or `violations`
(by design), so this degrades silently — no red gate, no error, only a human noticing the count moved.
**Why the gate missed it:** `helpers_test.go`'s shared `manifest()` fixture builder always emits the bare,
unwrapped form; none of `G-LIN-i`'s four subtests exercise any wrapped form, so CONTRACT §9's own
"regardless of ... markdown table syntax" clause has never been checked by anything that runs.
**Own-goal, disclosed:** this pass's first fixture (built under `build/prover-tmp/`, the sandbox
disallowing `/tmp`) included scratch `.py` files and tripped the REAL `TestA05_PythonZoning` tripwire as a
side effect — the standing "scratch `.py`/`.go` in the repo is in the exam" gotcha, recorded from a prior
session. Cleaned up immediately (`rm -rf build/prover-tmp`); `just tripwire` re-confirmed back to its
disclosed baseline (A05 green, only the known `lineage-census-reach` count mismatch remaining).

**§3 TRIPWIRES:** `citations.sh --check` violations=0 (`cited=346 resolving=341`); `lineage.sh --check`
(working-tree fix included) violations=0, `un-attested=0`, files=374; `TestG09` ok; `just tripwire`
deterministic subset — every named property EXECUTED GREEN this round except `lineage-census-reach`, RED
for the known/disclosed Round-7 count-bump reason only, not a fresh regression. LIVE block
(seal/sandbox/provenance) UNREACHABLE THIS ROUND, standing, no hardware-day session.

**§4b:** re-read `docs/00` §3 fresh; `G-LIN-i`/`24LINEAGE-P6` reaches the full-lineage sentence and "the
MBOM is the deliverable this rule is measured by" in one hop — no drift, on the unit or on my own summary.

**PROBE CLASSES:** (1) live zero-mutation execution against a constructed fixture, not the Go harness. (2)
grammar-axis variation on the manifest line, keyed off the CONTRACT's own explicit claim. (3)
CONTRACT-vs-code cross-check, sentence by sentence, against the actual regex/awk/sed pipeline rather than
against the gate's fixtures. (4) fixture-vs-property gap check on `helpers_test.go`/`g_lin_i_…_test.go`
line by line. (5) full §3 tripwire re-confirmation, including a self-inflicted regression caught and
reverted. (6) full §4b re-read.
**CLEARED:** `G-LIN-i`'s exact-match/no-prefix-credit/case-insensitivity/disjoint-from-DENY/
CANNOT-ANSWER-on-unreadable-manifest behaviour for the bare marker form, all re-derived live; the
`grep -vFxf` clean-bindings isolation (line-number-prefixed lines make exact-match unambiguous); the
`gcit-i-the-exemption-is-silent` exam-residue incident report (repair matches pre-mutation state, no
residual concern).
**NOT RUN (gap visible):** `G-CIT-l`'s eventual fix (still RED-by-design, gate-first, nothing to falsify
yet); a live-hardware pass on the LIVE tripwire block; an exhaustive sweep for the same wrapped-marker
failure shape elsewhere in the tree's `PROSPECTIVE:`/`KNOWN`-style marker channels (spot-read only).
Detail: `AUDIT-FINDINGS-2026-09-20-PROVER182.md`.

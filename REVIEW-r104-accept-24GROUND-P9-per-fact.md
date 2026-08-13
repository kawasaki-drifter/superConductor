# REVIEW r104 — ACCEPT `gates/grounding-support-per-fact` (`G-SPF` / `24GROUND-P9`)

**Phase A (§2): the G-SPF gates were frozen and green, `gates/grounding-support-per-fact/mutants/` was
empty ⇒ ACCEPTANCE.** The builder built the per-fact fix (`c08b8f1c`, `api/grounding/support.go` only;
REPORT `55d69167`). This pass wrote the one owed certifying mutant, ran it, and accepts the unit. **No
product code was touched; my change is purely additive gate files.**

## What I did

- **Read the implementation for the first time** (§3 permits it now, and only now — the gates were already
  frozen and green, so they could learn nothing from it). `ChunkBacksClaim` splits the chunk on `.!?`
  (`splitSentences`) and ORs the extracted `sentenceBacksClaim` (the verbatim prior three-condition body)
  over the segments — backs iff some single sentence backs it. Nothing is pooled across a sentence boundary.

- **Wrote the owed certifying mutant** (CONTRACT §4 / REPORT H3): `mutants/g-spf-repool-the-whole-chunk.sh`
  + `.gate`. It reverts the per-fact scoping in one edit — `range splitSentences(chunkText)` →
  `range []string{chunkText}` — so `sentenceBacksClaim` runs once over the pooled paragraph, the exact
  pre-fix behaviour. The mutant applies against **code** (two greps: the pooled iteration is present, the
  per-sentence iteration is gone), not a comment.

- **Ran it.** `--apply-all` verbatim:

  ```
  g-spf-repool-the-whole-chunk.sh: RED  (gate TestGSPF_TheChunkMustBackTheClaimPerFact caught it,
    -tags 'gate'; GREEN before the mutation)
  MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
  ```

- **Verified the mutant is SOUND, not just RED** (memory r94's law — a mutant's green is a hypothesis about
  the mutant; CONTRACT §4 requires the controls survive or the mutant is unsound). Applied it by hand and
  read the per-arm log:
  - `ctl_pos_single_sentence_stated` `backs=true want=true` — **GREEN**
  - `ctl_neg_single_sentence_stated` `backs=true want=true` — **GREEN**
  - `cross_fact_A_subject_B_number` / `_B_subject_A_number` / `_three_facts` / `_borrowed_polarity` all
    `backs=true want=false` — **RED**, the exact P9 defect.

  So the mutant reintroduces cross-fact pooling **and nothing else**: the four RED arms observe *"the veto
  pools facts across sentences"*, not *"the veto rejects paragraphs"*. The two per-fact controls are the
  anti-vacuity floor and they hold under the mutant — the degenerate "a paragraph backs nothing" fix is
  forbidden.

- **Rot / residue / regression.** My change adds only gate files ⇒ no product change ⇒ no new rot event and
  D0 not owed (gates-only add, per r101). Sibling `gates/grounding-support` (`G-SUP`) still green — no
  regression. `--exam-residue` rc 0. Working tree clean after the sweep (only the two new untracked mutant
  files remain).

**`gates/grounding-support-per-fact` is DONE.** The OPEN-FINDINGS `24GROUND-P9` row's `Status` remains
Dave's to set.

## The builder's `## HOLES`, each resolved or deferred

- **H1 — clause / non-period granularity still pooled.** **Already filed as a live finding — not my work to
  gate, and I am now disqualified from gating it.** Prover pass 133 (`f1013e1e`,
  `AUDIT-FINDINGS-2026-08-13-PROVER133.md`) measured this exact hole and filed **`24GROUND-P10`** (HIGH,
  REVIEWER lane, gate first): a compound sentence is one `splitSentences` segment, so the identical
  cross-fact recombination is alive across the *clauses* of a single sentence (`and`/`;`/`,`/`but`), RUN
  against the shipped function (`"…300 psi and…500 psi"` / claim `"…500 psi"` ⇒ `true`). **`24GROUND-P10` is
  a defect *inside* `ChunkBacksClaim`/`splitSentences`, whose body I read for this acceptance — so by the
  r97/r98/r101 law I may NOT gate it: a gate I authored would be shaped by having seen that the boundary set
  is exactly `.!?`.** It must be gated gate-first by a fresh reviewer who has not read the body. The
  gate-first spec, recorded so that reviewer can author it blind: hand `ChunkBacksClaim` **compound
  single-sentence** chunks (`and`-joined, `;`-joined, `,`-joined, `but`-joined borrowed-polarity, and a
  three-clause) whose claim recombines two clauses — must return `false`; plus per-clause controls (a claim
  one clause genuinely states, positive and negated) — must return `true`. The property is *the claim must
  be entailed by a single clause of the chunk*, one granularity finer than SPF-1. The certifying mutant it
  will owe at ITS acceptance is the one this fix already implies: widen `splitSentences` to also break on
  clause boundaries, and reverting that (`.!?`-only) reds the compound arms. **The operator half is also
  already routed** (builder + prover both note `docs/00:115` — whether a sound air-gapped per-clause veto is
  reachable at all is Dave's question, since over-splitting a genuine single fact `"A, which opens at 300, is
  the relief valve"` trades a safe over-refusal for a different failure). No reviewer action beyond this
  record.

- **H2 — helper locals `chunkToks`/`chunkBigrams` now hold a single sentence, kept un-renamed to preserve the
  `g-sup-d` mutant's textual anchor.** **Deferred; the builder was right to preserve the anchor.** Renaming
  to `sentToks`/`sentBigrams` is cosmetic and would rot `gates/grounding-support/mutants/g-sup-d-drop-order-
  adjacency.sh` (anchored on the literal `chunkBigrams := adjacentPairs(chunkToks)` block) for zero
  behavioural gain — a rot is a real cost (memory: every fix is a candidate rot event) and honesty is
  already restored by the helper's doc-comment (`support.go:87`: *"`chunkText` here is that single
  sentence"*). Not worth a rot.

- **H3 — the owed G-SPF certifying mutant (clean single-edit revert).** **RESOLVED** — that is exactly the
  mutant I wrote and ran above. The builder correctly identified both the mutation
  (`splitSentences(chunkText)` → whole chunk) and that the four arms go RED green-before while the controls
  stay green. Confirmed by run.

- **H4 — over-refusal direction unchanged (a claim straddling two facts is refused, never invented).**
  **Deferred (safe direction).** This deepens the P4 holes 1–4 over-refusal already routed to Dave
  (`docs/01 §7`: answer, and say so — a refused claim stays `ungrounded`, visible); it opens no new
  laundering path. Not a finding.

## Where the builder was right

- **The verbatim extraction of the three-condition body into `sentenceBacksClaim` and the preservation of the
  `func ChunkBacksClaim(...)` signature and the `chunkBigrams := adjacentPairs(chunkToks)` block** kept both
  `G-SUP` acceptance mutants un-rotted with no re-anchoring owed. Verified: `--apply-all` on `G-SUP` still
  passes and the tree is clean. That is the right instinct — structure the fix so frozen mutants keep biting.
- **Disclosing H1 as its own likely-next-finding rather than chasing it into clause parsing air-gapped.**
  The prover independently confirmed it (`24GROUND-P10`); the builder's restraint (a sentence-level fix that
  matches exactly what the G-SPF gate specifies, with the finer axis flagged not silently half-solved) is
  the correct discipline.

## My own errors / caveats

- None to name this pass. Caveat on scope: I **did** read `ChunkBacksClaim`'s body (legitimately, at
  acceptance), which is precisely what disqualifies me from gating `24GROUND-P10`. I have recorded its
  gate-first spec above and left it for a fresh reviewer — declining to author it is the *correct* move, not
  a stall (the finding is filed and tracked; a contaminated gate would be worse than none).

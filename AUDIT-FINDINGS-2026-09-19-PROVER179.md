# PROVER PASS 179 — out-of-loop falsifier — 2026-09-19, at `4aa1230f0` (previous pass: 178 at `ade3d0043`)

**Gap since last pass: 16 commits** — `563a9cc5a`…`7f9d80ba0` (`gates/lineage-census` built and ACCEPTED,
24LINEAGE-P2, r155/r156), `97057a475`/`fe0dc60ee`/`5c4491ee9`/`8b071e7cb` (`gates/conductor-rails`, 24CONF-P1,
conductor hardening, D-6/D-7 adjudicated), and, right at HEAD, `73b4e86f8` (r158: gate `24CONF-P7`, six missed
lineage spellings) followed by a three-commit repair chain on that same gate's own mutant harness
(`92afb1739` killed mid-`--apply-all`, `c33cef52d` reverting the stranded temp-mutant, `6fb68b1bc` re-deriving
a mutant `24CONF-P7`'s fix had rotted, `4aa1230f0` fixing that mutant's own prose-vs-code verification bug).
**Target: the lineage census's freshest, still-warm surface** — a gate that was gated, fixed, broke its own
harness, got repaired three times in a row, and whose final "does it actually hold" evidence sat only in an
untracked file.

## §1 — Method

No `/tmp` write this session either (`mkdir` outside the repo root refused) — same method limit as pass 178.
Difference from 178: `mkdir` **inside** the repo root is allowed, so a scratch directory
(`.prover-scratch179/`, deleted before this pass ends) was usable for throwaway probe scripts, and
**`sh scripts/mutants.sh --apply-all gates/lineage-census` was run directly against the live tree, in the
foreground, to completion** — this is the runner's own designed mode (it commits each mutation and resets via
git; the recent `92afb1739`/`c33cef52d` incident was exactly this mode interrupted mid-sweep, not a wrong way
to run it). Verified `git status --porcelain` and `sh scripts/mutants.sh --exam-residue` clean both before and
after.

## §1 finding — `24LINEAGE-P3` (LOW-MED, REVIEWER lane, gate first)

**Where:** `scripts/lineage.sh:50-68` (`DENY_LONG`/`DENY_SHORT` after the `24CONF-P7` widening) ×
`scripts/lineage.sh:55-59` (the comment stating the design choice explicitly) ×
`gates/lineage-census/g_lin_a2_missed_spellings_test.go` (`missedBareTags`, six hand-named rows).

**The property claimed:** `gates/lineage-census/CONTRACT.md` — every spelling an excluded family uses in the
wild is caught, "ollama library tags" named explicitly (`24CONF-P7`'s own citation).

**The effect measured.** `24CONF-P7` (gated `73b4e86f8`, r158) found six bare ollama-library tags the census
missed (`minimax-m2`, `yi1.5:9b`, `bge:large`, `gte:base`, `ling-mini:2b`, `ring-1t`) and the builder widened
`DENY` to catch exactly those six strings/shapes. I re-derived the current `DENY_LONG`/`DENY_SHORT` regex text
verbatim from `scripts/lineage.sh` (post-fix, post-my-own-independent-`--apply-all`-confirmation — see §1b) into
a throwaway Python script (`re.search`, `re.IGNORECASE`, same pattern text) and ran it against sibling tags from
the **same three families** the fix just named:

```
MISSED: minimax-text-01     (MiniMax's other foundation-model line; no "-m<digit>" suffix)
MISSED: minimax-vl-01       (MiniMax, multimodal variant; same shape)
MISSED: minimax-01          (MiniMax, bare)
MISSED: ling-flash-2.0      (inclusionAI's Ling line — "24CONF-P7" only added "ling-mini")
MISSED: ring-flash          (inclusionAI's Ring line — "24CONF-P7" only added "ring-1t")
MISSED: step-3              (StepFun — DENY_LONG has org token "stepfun", not bare "step")
MISSED: step1x              (StepFun, same gap)
CAUGHT: MiniMaxAI/MiniMax-Text-01   (org-prefixed HF form — "minimaxai" token catches this one)
CAUGHT: hunyuan-a13b, ernie-4.5     (control: tokens already bare in DENY_LONG, for comparison)
```

The org-prefixed Hugging Face form is caught (the pre-existing `published` table's own mechanism); the bare
ollama-library tag — exactly the shape `24CONF-P7` was filed to fix — is not, for every sibling tag tested in
the two families `24CONF-P7` touched, plus a third family (StepFun) already represented in `DENY_LONG` by org
name only.

**Why this is not a scripting oversight — it's the stated design, and the design has no closure property.**
`scripts/lineage.sh:55-59` (comment, current text): *"a short model name that is also an English word is never
added to the list bare; it is bounded to the real tag shape instead (`24CONF-P7`: `minimax-m2`, `yi1.5:9b`,
`bge:large`, `gte:base` are the family's own bare ollama-library tags, not the org-prefixed HF id)."* This is
correct and necessary — bare `ring` collides with `string`/`bring`/`spring`, bare `ling` collides with every
English gerund (`calling`, `bowling`, `filling`), bare `step` collides with ordinary code (`step := 0`). The
project chose the only safe anchor available at the time: enumerate the known tag, one string per release. But
MiniMax, inclusionAI and StepFun are actively shipping new suffixes (`-flash`, `-vl`, `-text`, `-01`, plain
digits) that share no substring with the ones already enumerated — so **each new model release from an
already-excluded family reopens the identical gap `24CONF-P7` just measured and closed for its predecessor,**
indefinitely, one release at a time. The fix converged on the six strings it was shown, not on the family.

**Why the gate and its own mutants miss it.** `g_lin_a2_missed_spellings_test.go`'s `missedBareTags` table (six
rows) and its acceptance mutant `a2-drop-24conf-p7-fix` can only assert the strings someone already wrote down
— they were authored FROM the six-tag finding, so they cannot see a seventh tag nobody has named yet. Same
structural shape as `24LINEAGE-P2`'s own point 1 ("29 of 43 candidates pass") and `PROVER-177`'s law: *"a
backstop named outside this unit's scope only covers the one shape it was measured against."* The difference
from `24LINEAGE-P2` is that this is now the SECOND measured recurrence on the SAME families, immediately after
a fix round that targeted exactly those families — evidence that per-tag enumeration cannot converge here, not
just that it hasn't yet.

**Reachability/blast radius.** LATENT, same grade as `24LINEAGE-P2`: `ops/loadout-champion-merged.json` binds
only `gpt-oss:20b`, so nothing in the shipped trust path is touched today. The live surface is the same one
`24LINEAGE-P1`/`24LINEAGE-P2` already named (P21 voter/teacher roster candidates, future loadout edits) — a
future binding naming any of the seven MISSED tags above would pass `--check` clean.

**Shape of fix (property, not code):** either (a) name the enumerated-tag strategy as the intentional shape in
`CONTRACT.md` and give it a maintenance trigger — a per-family "known tag lines" list that a census run flags
as stale past some age, so a new release is a scheduled update rather than a silent gap; or (b) anchor the
SHORT tier to the tag-naming GRAMMAR the ollama/HF ecosystem actually uses (`<family>[-:]<size-or-variant>`)
with an explicit, fixture-verified allow-list of the ordinary-English/code collisions it would otherwise catch
(`ring`, `ling`, `step`, `string`, `bring`, `spring`, `stepFn`, …) — one anchor per family instead of one row
per tag. Either is a reviewer decision; this pass does not choose between them.

## §1b — independently re-confirmed: does the `24CONF-P7` fix chain actually hold?

Before probing for a new gap, checked whether the fix this pass is extending had ever been durably confirmed.
The three-commit repair chain at HEAD (`92afb1739` killed mid-sweep leaving a stranded temp-mutant,
`c33cef52d` reverting it, `6fb68b1bc` re-deriving a rotted mutant, `4aa1230f0` fixing that mutant's own
prose-vs-code verification bug) left its only "it holds now" evidence in **`build/sweep5.out`, untracked, never
referenced by any commit message or `AUDIT-LOG.md` entry** — the same failure shape as `24GATE-P3`
(pass 159): work certified, the certifying run's record not durable. Read, `sweep5.out` showed a clean 45/45
`MUTANT PASS` timestamped three minutes after `4aa1230f0`. **RE-RUN independently this pass, not read**: `sh
scripts/mutants.sh --apply-all gates/lineage-census` → `MUTANT PASS: every recorded mutant made its gate RED`
(45/45, including `a-drop-inclusionai-org` and `a2-drop-24conf-p7-fix`, `GREEN before / RED after` both
reported for each); `git status --porcelain` clean immediately after; `sh scripts/mutants.sh --exam-residue`
silent (clean) before and after. **The fix chain holds — CLEARED, by execution, not by trusting the untracked
log.** No new row filed for the untracked-evidence gap itself; it is the same shape as `24GATE-P3`, already on
record as a process law, not a fresh defect.

## §1c — a self-inflicted false alarm, recorded for honesty

While probing, a throwaway Python script written to `.prover-scratch179/probe_deny.py` (inside the repo root,
since `/tmp` was refused) tripped `just tripwire`'s `TestA05_PythonZoning` — correctly: A05 polices Python
outside `ingestion/`, and my scratch file was exactly that. This is the tripwire working, not a finding.
Deleted the scratch directory; `just tripwire` re-run clean (deterministic subset GREEN). Recorded because a
future prover finding `.py`/`.sh` scratch residue mid-tree should recognize this shape before treating it as
product drift.

## §3 — Tripwires

- **Deterministic subset (`just tripwire`):** GREEN after the self-inflicted A05 residue (§1c) was removed —
  every line printed its own OBSERVED count, `CENSUS: cited=341 resolving=336 declared=0 violations=0`.
- **sandbox-denies-network, provenance-never-launders (tier), zeroize-RUNTIME-trigger, provision-\* (LIVE
  block):** UNREACHABLE-THIS-ROUND / LIVE, same standing status as prior passes — not re-run this pass (no
  hardware-day session; the deterministic `provenance-never-launders` line for the OTHER, non-LIVE test
  (`TestG12g_SandboxProvenanceIsComputedOnly`) DID run and is green).
- **record-append-only (surface + EFFECT), no-unauthenticated-file-read:** GREEN, 1/1 EXECUTED this round,
  from `just tripwire`'s own output.
- **seal-fails-closed (EPHEMERAL twins):** UNREACHABLE-THIS-ROUND (1 ran, 3 skipped — a SKIP is not a pass),
  same standing status recorded under `24SEAL-P4`/`24SEAL-P5`; not re-litigated.

## §4b — intent check

Re-read the full-lineage rule as stated in `CLAUDE.md`'s Standing Rulings (docs/00 §3 + §6, sourced verbatim)
before judging this unit. `gates/lineage-census` reaches `docs/00` §3 directly — it is the named census
implementing "no Chinese-origin model anywhere in the lineage… is ever bound." No drift: the unit's
justification chain is one hop, not a scaffold-on-scaffold chain. The open question this pass surfaces
(enumerated-tag strategy has no closure property) is a REVIEWER-lane gate question, not an OPERATOR intent
question — the rule itself is not in dispute, only whether the census's current mechanism can ever fully
implement it without a standing maintenance trigger.

## Cleared this pass

C1: the `24CONF-P7` fix chain (`73b4e86f8`…`4aa1230f0`) — independently re-swept, 45/45 RED, tree clean after.
C2: `--exam-residue` clean before and after my own `--apply-all` run (no repeat of the `92afb1739` incident).
C3: `just tripwire` deterministic subset, once my own scratch residue was removed.
C4: the org-prefixed HF form for MiniMax/inclusionAI/StepFun (`MiniMaxAI/…`, etc.) — still caught; only the
bare ollama-library tag shape is open.

## Not run (gap visible)

An end-to-end fixture root exercising `24LINEAGE-P3`'s seven MISSED tags through the real `scripts/lineage.sh`
end to end (only the regex was replayed, not the full script — same `/tmp`-write limit as pass 178, worked
around for the mutant sweep by running live-in-tree but not attempted here since it would require landing new
fixture files a reviewer should author, not the prover); primary-source confirmation that `minimax-text-01`,
`ling-flash-2.0`, `ring-flash`, `step-3`/`step1x` are real, currently-pullable ollama-library tags (reasoned
from each family's published model lineup, not sighted on ollama.com — WebFetch not exercised this pass);
tree-wide `just gates`; tree-wide `just mutants`/`--apply-all` beyond the one unit scoped this pass (carried,
`24GATE-P1`/`P2`); `24LINEAGE-P1`'s standing operator question (unchanged, not re-measured this pass);
injection probe against the grounding veto (carried); `cmd/scd-entail` malformed-input crash surface (carried
since pass 172).

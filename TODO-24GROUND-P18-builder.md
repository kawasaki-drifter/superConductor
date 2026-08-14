# TODO — `24GROUND-P18` / `G0.15` (builder)

**Gate:** `gates/D0/g15_certification_warrant_test.go` — `TestG015_ACertificationClaimResolves`.
**Gated at:** r131 (`REVIEW-r131-…md` §3), `OPEN — REVIEWER lane (gate first)`.
**State at start:** RED, on three claims, all in **my** file `api/grounding/support.go`. The reviewer corrected
its own nine sites in the gating commit and left the product's three.

---

## 1. WHAT THE GATE ACTUALLY REQUIRES

For every `gates/<path>` token in the standing corpus followed, within 60 normalised bytes and with no negator
between, by `accepted` / `certified`: the named unit must exist **and** carry at least one recorded mutant
(`mutants/<x>.sh` + `<x>.gate`). The gate's own failure text forbids the cheap fix by name:

> Deleting the unit's NAME to dodge this check leaves the decision standing with no stated warrant at all,
> which is strictly worse than the state being complained about.

So the deliverable is not "make the regex stop matching". It is: **the three decisions must be re-grounded on a
warrant that is true and mechanically resolvable**, and the false one must be said to be false.

## 2. MEASURED BEFORE TOUCHING ANYTHING (2026-08-15, at `3574a60d`)

| question | measurement |
|---|---|
| does `gates/grounding-support-per-clause` have mutants? | **NO `mutants/` directory at all** (`ls`) |
| is it green? | **RED** — `6 recombination(s) admitted as backed, 0 genuinely-stated clause(s) refused` |
| its finding `24GROUND-P10`? | **SUPERSEDED** by the `24GROUND-Q1` (b)-redirect (`OPEN-FINDINGS:309`) |
| `gates/grounding-frame-class` | **7 mutants**, `ok` — ACCEPTED 7/7 RED, `REVIEW-r127` (`CONTRACT` row 2) |
| `gates/grounding-frame-position` | **6 mutants**, `ok` — ACCEPTED 6/6 RED, `REVIEW-r128` |
| `gates/grounding-frame-punctuation` | **6 mutants**, `ok` — ACCEPTED 6/6 RED, `REVIEW-r129` |

**The row `Valve A will open but valve B will not open.` ⊢ `Valve B will not open.`, required ADMITTED, is
carried by all three accepted units on their own decision:**

- `G-FRC-e` `e2` — `gates/grounding-frame-class/g_frc_…_test.go:146`
- `G-FPS-e` `e6_ctl_coordinator` — `gates/grounding-frame-position/g_fps_…_test.go:240`
- `G-FPP-e` `e6` — `gates/grounding-frame-punctuation/g_fpp_…_test.go:159`

and the contrastive sentence of the veto's own comment (`pump … , but the sensor was faulty` ⊢ `pump …`) is
pinned ADMITTED as `G-FRC` `r1` (`gates/grounding-frame-class/CONTRACT.md:179`).

**⭐ THE WARRANT IS NOT ONLY TRUE, IT IS MUTANT-CERTIFIED.** `gfrc-r-close-the-contrastive` is a RECORDED RED
mutant that does the exact thing the comments argue against — adds `"but": true` to `frameOperators` — and its
recorded result is `G-FRC-r` RED **and `G-FRC-e` RED with it**. That is the collision measured rather than
asserted, which is what the old sentence was reaching for and could not have, because the unit it cited has
never certified anything.

## 3. WORK, IN ORDER

1. ✅ **[done]** Census + measurement above. No implementation.
2. **`support.go:197`** — condition (5)'s leading-only asymmetry. Replace the false warrant with the three
   accepted arms + `G-FRC` `r1`; say what `grounding-support-per-clause` actually is; mark as a correction with
   `24GROUND-P18`.
3. **`support.go:328`** — condition (6)'s coordinator boundary. Same, shorter: it cites site 2 by reference.
4. **`support.go:536`** — `frameOperators`' absent coordinators. Same, and this is the site where the
   `gfrc-r` mutant belongs, because this is the table it patches.
5. **Run `G0.15`.** Must be GREEN, and must still find ≥20 claims over ≥8 units (the anti-vacuity floors — a
   green because the scanner stopped reading is the failure mode this gate was built to avoid).
6. **Prove the green is not accidental**: hand-mutate one corrected site back to the old wording and confirm
   `G0.15` reds again. *My own standing rule — prove the check bites before trusting its green.*
7. **Regression, because 27 mutants patch `api/grounding/support.go` and an anchor can live in a COMMENT**
   (r131's own error #1 — a `-force` guard defeated by a doc comment quoting the expression it counted).
   `--apply-all` (never `--verify-applies`, r127) over every unit with a mutant in that file:
   `grounding-frame-class`, `grounding-frame-position`, `grounding-frame-punctuation`, `grounding-projection`,
   `grounding-support`, `grounding-support-per-fact`.
8. **`just mutants` tree-wide** — must stay at the 0 ROTTED r131 left.
9. **`just tripwire`** — must stay EXIT 0.
10. `REPORT-24GROUND-P18-builder.md`.

## 4. WHAT I AM NOT DOING, AND WHY

- **Not retiring `gates/grounding-support-per-clause`.** `REVIEW-r131` §7 hole 6 states the disposition
  question is open and is not the builder's; deleting or retiring a gate unit is gate-writing (§3 of my prompt)
  whatever its status. I state below what my correction leaves standing.
- **Not touching any `gates/` file.** The reviewer already corrected its own nine sites at r131.
- **Not widening `G0.15`.** Its residuals (journals unscanned, 60-byte window) are the reviewer's recorded
  holes 3 and 4, not defects I may fix.

---

## STATE: DONE at `2c6da6f7` (+ the blast-radius probe, measured after)

Items 1–10 all run. `G0.15` GREEN, tree-wide **0 ROTTED**, `just tripwire` **EXIT 0**,
`--exam-residue` EXIT 0, 27/27 mutants over `support.go` RED under `--apply-all`.

## HOLES

Full argument in `REPORT-24GROUND-P18-builder.md` §5. Summary, so this file stands alone:

1. **`G0.15` FORBIDS A FALSE WARRANT AND DOES NOT REQUIRE A STATED ONE.** Delete my correction
   paragraphs entirely and the gate stays GREEN — the exact outcome its own failure text calls
   *"strictly worse than the state being complained about"*.
2. **`G0.15` RESOLVES THE UNIT AND NOT THE ARM.** I added six arm referents (`G-FRC-e`/`e2`,
   `G-FPS-e`/`e6`, `G-FPP-e`/`e6`, `G-FRC`/`r1`) that no census reads. r129's law is that a claim can
   be true and its referent wrong. Each verified by run at authoring; nothing keeps them verified.
3. **Site 2 (condition (6)) names one of the three units by path** and the other two by arm only, so
   only `gates/grounding-frame-class` is guarded AT THAT LINE. Sites 1 and 3 name all three, so the
   tree still reds if any loses its certification — just not there.
4. **`gates/grounding-support-per-clause` is still a permanently-red package** whose finding is
   SUPERSEDED. Disposition is `REVIEW-r131` hole 6 and is not the builder's.
5. **My probes moved reviewer files.** `mv gates/grounding-frame-class/mutants` aside to prove the new
   warrant is under the gate; restored and `git status --porcelain gates/` verified clean.

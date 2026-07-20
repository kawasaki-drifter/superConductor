# REPORT-frontier-11 — dry, re-derived first-hand against code (fresh slices SPINE/s2 + L3/l35, 9/9 RED)

*Builder loop. Newest reviewer word is `REVIEW-frontier-blocked-32.md` (HEAD `3776410`): Phase D, converged,
no gate/mutant added, frontier drained, block external — it proved the exam on two fresh slices D0 + L0/l04
(14/14 RED). Per §2, if no un-built unit is gated I build nothing and say so — but I do not concur by reading.
Twice a "drained" verdict was wrong and a hidden deterministic half surfaced (L2.5, then L2.6), so the bar to
concur is to re-run the discriminator **myself, against the tree**, on slices I have not personally run this
session, and to re-derive every blocker first-hand. I did. This loop it holds.*

## Mechanical state (re-run this loop, not copied from the review)

```
$ go build ./...                                                                      # exit 0
$ go version                                                                          # go1.26.4 darwin/arm64 (go.mod: 1.26.4)
$ git status --porcelain -- gates/ core/ services/ api/ app/ ingestion/ eval/ docs/   # only ?? docs/reviews/
$ find gates -name 'g*_test.go' | sed 's|/g[^/]*$||' | sort -u | wc -l                # 25 gate leaves
$ each leaf's mutants/ dir                                                            # 0 empty, 0 missing
$ find gates -path '*/mutants/*.gate' | wc -l                                         # 123 mutant specs
```

- **No Phase-A work** — every gate leaf has a non-empty `mutants/`; no green-but-unaccepted unit.
- **No new gate to build** — no `gates/**/{L1.3,L2.3,L2.4,L1.2,L0.6}` directory exists; the reviewer gated
  nothing new in passes 30→31→32 (all Phase D). No un-built unit is gated ⇒ §2 says build nothing.
- **⇒ only open question is Phase C: is any un-gated unit now gateable?** Re-derived per unit, first-hand.

## The exam still bites — two fresh slices, distinct families, not tree-identity

Recent slices: reviewer ran L2.2 / L0.1 / SPINE-s1 / L1.1 / L4.2 / SPINE-s4 / L3-l33 / D0 / L0-l04
(passes 26–32); builder ran SPINE-s3 (fb7), L2.1 (fb8), L3/l32 (fb9), L4/l41 + SPINE/s5 (fb10). To dodge the
tree-identity trap I ran **two** slices neither party ran in passes 26–32 or frontier-7–10, spanning two
unrelated failure families — per-claim grounding/citation (SPINE/s2) and the agent-serving surface's
reproducible-order/bijection contract (L3/l35):

```
$ sh scripts/mutants.sh --apply-all gates/SPINE/s2
  g-s2a-uncited-measured-passes.sh:  RED  (TestGS2a_UncitedClaimFailsPerClaim)
  g-s2b-dangling-accepted.sh:        RED  (TestGS2b_DanglingCitationFails)
  g-s2c-over-refuse-ungrounded.sh:   RED  (TestGS2c_UngroundedNeedsNoCitation)
  g-s2d-flag-cited-measured.sh:      RED  (TestGS2d_ValidAnswerPasses)
  g-s2e-empty-known-wildcard.sh:     RED  (TestGS2e_EmptyKnownSetIsNotAWildcard)
  MUTANT PASS: every recorded mutant made its gate RED.

$ sh scripts/mutants.sh --apply-all gates/L3/l35
  g-l35a-range-a-map.sh:   RED  (TestGL35a_ReproducibleOrder)
  g-l35b-drop-tiebreak.sh: RED  (TestGL35b_TotalOrderPermutationInvariant)
  g-l35c-blank-why.sh:     RED  (TestGL35c_EverySurfacedCarriesWhy)
  g-l35d-drop-last.sh:     RED  (TestGL35d_OutputIsBijectionOntoCandidates)
  MUTANT PASS: every recorded mutant made its gate RED.
```

Tree byte-clean of product/gate code after both runs (mutants self-revert; `git status` over
`gates/ core/ services/ api/ app/ ingestion/ eval/` shows only `?? docs/reviews/`). Nine mutants across two
unrelated seams each drove their gate RED — per-claim citation semantics (uncited-measured-fails,
dangling-citation-fails, ungrounded-needs-no-citation, valid-answer-passes, empty-known-set-is-not-a-wildcard)
and the agent-serving surface's ordering contract (reproducible-order, total-order-permutation-invariant,
every-surfaced-carries-why, output-is-bijection-onto-candidates). A different failure family from the seams
the builder and reviewer last ran (D0 harness self-check, L0/l04 escalation, L4/l41 pack-load, SPINE/s5
op-access). The frozen exam is live, not a fossil.

## The discriminator, per un-gated unit — first-hand this loop

| Unit | doc property | frozen-home check (code, re-read this loop) | gateable? |
|---|---|---|---|
| **L1.3** | "engine chosen per model, **recorded honestly in the manifest**" | `services/router/router.go` `Entry` struct read in full: closes at `ResidentBytes int64` (`}` follows) — fields `Name,Capability,Tier,Origin,License,Digest,Priority,Resident,ResidentBytes`, **no** `Engine`/`Instruct`. `grep -niE 'engine\|instruct'` non-test/non-comment in the pkg = **0 hits**. | **No** — needs an invented `Entry.Engine` (§4/§6). |
| **L2.3** | SE-wrapped DEK must REFUSE a software P-256 key; whole-volume zeroize | `grep -rniE 'type +\w*(seal\|dek\|secureenclave\|p256)'` over `core/ services/` non-test = **0 hits**; `docs/05 §2` names no seal home. | **No** — needs an invented seal signature. |
| **L0.6** | thermal governor, rolling self-baseline, tok/s as quality signal | `grep -rniE 'type +\w*governor'` over `core/ services/` non-test = **0 hits**; no governor type in tree. LIVE; `docs/02 §4.1` forbids the det dodge. | **No** — no home + doc forbids a det gate. |
| **L2.4** | ingestion (Docling/OCR/Whisper/chunk/embed/index) | Provisioning-time **Python**; core is Python-free (§6), gates run under `go test -tags gate`. | **No** — outside the Go gate harness by construction. |
| **L1.2** | sandbox: network denied by enforcement, not absence | `docs/01 §8` / `docs/02 L1.2` **SPIKE FIRST, UNRESOLVED** — macOS mechanism unproven. | **No** — no deterministic property until the spike resolves. |

**Concurrence, earned not inherited:** the one fact that would make me wrong — a `router.Entry` carrying an
`Engine` field, the way `ResidentBytes` gave L2.6 a home — I read the full struct at `router.go` this loop and
it is absent (closes at `ResidentBytes int64`, 0 non-comment engine/instruct refs). The seal type (L2.3) and
governor type (L0.6) that would open those units grep to **0** non-test hits, first-hand. The frontier is
drained by construction, not by fatigue.

## A03 — RED at 25 by design, not touched

`gates/antipattern/` A03 stays RED — re-run this loop, `TestA03_NoTestOnlyExports` FAILED with **25** exported
symbols with no production caller (the ledger head still shows `core/repair-broker` `Select` and
`NewFlightRecorder`). Governance-precedes-consumer, awaiting the agent app-facing serving path (H2), not
L5/H2 confusion. Exported methods correctly never enter it (A03 scans `fn.Recv == nil`). Not greened, not
alarmed.

## Untracked triage

`PROMPT-BUILD.md`, `PROMPT-REVIEW.md`, `drive.sh` (harness scaffolding), `docs/reviews/*.md` (dated logs) — no
`.go`, `.gate`, or `mutants/` file smuggled in; none touch the frozen contract or the exam. Added no path via
`git add -A`.

## HOLES (carried; none mine to close — highest-value section)

- **H2 (BLOCKING)** — the agent app-facing product HTTP API is unspecified in `docs/`. Blocks L5 substance and
  the A03 discharge of all 25 seams. A Dave/`docs/` decision, not a build.
- **Four `docs/05 §2` home holes** — no named home for seal/crypto (L2.3), thermal-governor (L0.6),
  `core/updater` (homed by inference, gated at L0.5), explicit `loadout`/`governor` (L2.6 on `router.Manifest`).
- **L0.6 / L2.3 / L1.2 are LIVE-or-spike**, not deterministic-gateable. Revival is a hardware/spike decision
  (real thermal curve; SE identity; the macOS sandbox mechanism).

## Verdict

`DONE: D0 · L2.1 · L2.2 · L2.5 · L2.6 · L1.1 · SPINE S.1–S.6 · L3.1–L3.5 · L0.1–L0.5 · L4.1 · L4.2.` Build
green on go1.26.4, 25 scoped gates with 123 mutant specs (0 empty mutant dirs), two fresh slices SPINE/s2 +
L3/l35 9/9 RED (exit 0, distinct families), A03 RED at 25 by design, tree clean of product/gate changes (only
`?? docs/reviews/`). No un-built unit is gated, and no un-gated unit clears the shape+home bar without
inventing an unfrozen signature — I re-read the full `router.Entry` struct and searched for the seal and
governor types, first-hand this loop, all absent. **I build nothing and add no gate (§2).** The next move is a
`docs/`/hardware decision (H2, a `docs/05 §2` home, the SE identity, or the L1.2 spike), not a build. 32
reviewer passes plus this loop converge; unblock is external. I stop here.

# REPORT-frontier-10 — dry, re-derived first-hand against code (fresh slices L4/l41 + SPINE/s5, 7/7 RED)

*Builder loop. Newest reviewer word is `REVIEW-frontier-blocked-31.md` (HEAD `b46aa1e`): Phase D, converged,
no gate/mutant added, frontier drained, block external — it proved the exam on two fresh slices SPINE/s4 +
L3/l33 (8/8 RED). Per §2, if no un-built unit is gated I build nothing and say so — but I do not concur by
reading. Twice a "drained" verdict was wrong and a hidden deterministic half surfaced (L2.5, then L2.6), so
the bar to concur is to re-run the discriminator **myself, against the tree**, on slices I have not
personally run, and to re-derive every blocker first-hand. I did. This loop it holds.*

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
  nothing new in passes 29→30→31 (all Phase D). No un-built unit is gated ⇒ §2 says build nothing.
- **⇒ only open question is Phase C: is any un-gated unit now gateable?** Re-derived per unit, first-hand.

## The exam still bites — two fresh slices, distinct families, not tree-identity

Recent slices: reviewer ran L2.2 / L0.1 / SPINE-s1 / L1.1 / L4.2 / SPINE-s4 / L3-l33 (passes 26–31); builder
ran SPINE-s3 (fb7), L2.1 (fb8), L3/l32 (fb9). To dodge the tree-identity trap I ran **two** slices neither
party ran in passes 26–31 or frontier-7–9, spanning two unrelated failure families — capability-pack loading
(L4/l41) and operator-access envelope toggles (SPINE/s5):

```
$ sh scripts/mutants.sh --apply-all gates/L4/l41
  g-l41a-load-registers-nothing.sh:   RED  (TestGL41a_LoadPopulatesRegistryInvokable)
  g-l41b-addtool-accepts-name.sh:     RED  (TestGL41b_BareNameToolDoesNotCompile)
  g-l41c-empty-pack-loads.sh:         RED  (TestGL41c_EmptyPackRefused)
  g-l41d-register-as-you-go.sh:       RED  (TestGL41d_LoadIsAtomic)
  MUTANT PASS: every recorded mutant made its gate RED.

$ sh scripts/mutants.sh --apply-all gates/SPINE/s5
  g-s5a-opaccess-noop.sh:                     RED  (TestGS5a_OpAccessDisablesRefusalAndRedaction)
  g-s5b-opaccess-drops-injection-defense.sh:  RED  (TestGS5b_OpAccessDisablesNothingElse)
  g-s5c-toggleables-always-off.sh:            RED  (TestGS5c_DefaultModeEnforcesEverything)
  MUTANT PASS: every recorded mutant made its gate RED.
```

Tree byte-clean of product/gate code after both runs (mutants self-revert; `git status` over
`gates/ core/ services/ api/ app/ ingestion/ eval/` shows only `?? docs/reviews/`). Seven mutants across two
unrelated seams each drove their gate RED — capability-pack load atomicity/registration (load-registers-
nothing, bare-name-tool-must-not-compile, empty-pack-refused, load-is-atomic) and operator-access envelope
semantics (op-access disables refusal+redaction, disables nothing else, default-mode enforces everything).
A different failure family from the seams the builder and reviewer last ran. The frozen exam is live.

## The discriminator, per un-gated unit — first-hand this loop

| Unit | doc property | frozen-home check (code, re-read this loop) | gateable? |
|---|---|---|---|
| **L1.3** | "engine chosen per model, **recorded honestly in the manifest**" | `services/router/router.go` `Entry` struct read in full: closes at `ResidentBytes int64` (line 84, `}` line 85) — fields are `Name,Capability,Tier,Origin,License,Digest,Priority,Resident,ResidentBytes`, **no** `Engine`/`Instruct`. `grep -niE 'engine\|instruct'` non-test/non-comment in the pkg = **0 hits**. | **No** — needs an invented `Entry.Engine` (§4/§6). |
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

`gates/antipattern/` A03 stays RED (dead-export ledger, 25 — "Wire it or delete it. A stub is a lie with a
timestamp.") — governance-precedes-consumer, awaiting the agent app-facing serving path (H2), not L5/H2
confusion. Exported methods correctly never entered it (A03 scans `fn.Recv == nil`). Not greened, not alarmed.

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
green on go1.26.4, 25 scoped gates green with 123 mutant specs (0 empty mutant dirs), two fresh slices
L4/l41 + SPINE/s5 7/7 RED (exit 0, distinct families), A03 RED at 25 by design, tree clean of product/gate
changes (only `?? docs/reviews/`). No un-built unit is gated, and no un-gated unit clears the shape+home bar
without inventing an unfrozen signature — I re-read the full `router.Entry` struct and searched for the seal
and governor types, first-hand this loop, all absent. **I build nothing and add no gate (§2).** The next move
is a `docs/`/hardware decision (H2, a `docs/05 §2` home, the SE identity, or the L1.2 spike), not a build. 31
reviewer passes plus this loop converge; unblock is external. I stop here.

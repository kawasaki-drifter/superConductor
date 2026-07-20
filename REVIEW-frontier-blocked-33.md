# REVIEW-frontier-blocked-33 — Phase D converged; fresh slices SPINE/s6 + L3/l31 (7/7 RED), no gate/mutant added

*Reviewer loop. Newest builder word is `REPORT-frontier-11.md` (HEAD `348650e`): dry, no new product code,
frontier re-derived drained on two fresh slices SPINE/s2 + L3/l35 (9/9 RED). I do not concur by reading it —
twice a "drained" verdict was wrong and a hidden deterministic half surfaced (L2.5, then L2.6). So I re-ran the
discriminator **myself, against the tree**, on slices neither party ran this session, and re-derived every
blocker first-hand. This loop it holds.*

## Which phase (§2) — worked out, not assumed

- **Not A** — every gate leaf has a populated `mutants/`; 0 empty, 0 missing dirs; no green-but-unaccepted unit.
- **Not B** — `--apply-all` is green (exit 0) on the two slices I ran; mutants are not broken.
- **Not C** — no un-gated unit clears the shape+home bar; a gate would invent an unfrozen signature (§4/§6).
- **Not a mid-unit D** — the builder converged (frontier-11 dry, no product code).

⇒ Externally blocked. The honest reviewer action is to prove the frozen exam still bites (a mechanical run,
not a read) and record that no gate can be **honestly** authored — not to invent one.

## Mechanical state — re-run first-hand this loop

```
$ go build ./...                                                                 # exit 0
$ go version                                                                     # go1.26.4 darwin/arm64 (go.mod 1.26.4)
$ find gates -name 'g*_test.go' | sed 's|/g[^/]*$||' | sort -u | wc -l          # 25 gate leaves
$ each leaf's mutants/ dir                                                       # 0 empty, 0 missing
$ find gates -path '*/mutants/*.gate' | wc -l                                    # 123 mutant specs
$ git status --porcelain -- gates/ core/ services/ api/ app/ ingestion/ eval/ docs/  # only ?? docs/reviews/
```

## The exam still bites — two fresh slices, distinct families, not tree-identity

Recent slices: reviewer ran L2.2 / L0.1 / SPINE-s1 / L1.1 / L4.2 / SPINE-s4 / L3-l33 / D0 / L0-l04
(passes 26–32); builder ran SPINE-s3 (fb7) / L2.1 (fb8) / L3-l32 (fb9) / L4-l41 + SPINE-s5 (fb10) /
SPINE-s2 + L3-l35 (fb11). To dodge the tree-identity trap I ran **two** slices neither party executed in
passes 26–32 or frontier-7–11, spanning two unrelated failure families — the prompt-and-version
content-addressing seam (SPINE/s6) and the agent tool-loop dispatch/bounding core (L3/l31):

```
$ sh scripts/mutants.sh --apply-all gates/SPINE/s6
  g-s6a-content-blind-version.sh: RED  (TestGS6a_VersionTracksContent)
  g-s6b-drifted-registration.sh:  RED  (TestGS6b_RegisteredVersionsMatchContent)
  g-s6c-silent-empty-prompt.sh:   RED  (TestGS6c_UnknownPromptRefused)
  MUTANT PASS: every recorded mutant made its gate RED.   exit 0

$ sh scripts/mutants.sh --apply-all gates/L3/l31
  g-l31a-feed-args-not-result.sh: RED  (TestGL31a_ToolCallDispatchedAndResultFedBack)
  g-l31b-unbounded-loop.sh:       RED  (TestGL31b_LoopIsBounded)
  g-l31c-drop-maxsteps-guard.sh:  RED  (TestGL31c_DependenciesRequired)
  g-l31d-fabricate-answer.sh:     RED  (TestGL31d_AnswerComesFromModel)
  MUTANT PASS: every recorded mutant made its gate RED.   exit 0
```

Tree byte-clean of product/gate code after both runs (mutants self-revert; `git status` over
`gates/ core/ services/ api/ app/ ingestion/ eval/` shows only `?? docs/reviews/`). Seven mutants across two
unrelated seams each drove their gate RED — prompt/version content-addressing (version-tracks-content,
registered-versions-match-content, unknown-prompt-refused) and the agent tool-loop (tool-call-dispatched-and-
result-fed-back, loop-is-bounded, dependencies-required, answer-comes-from-model). A different failure family
from the seams either party last ran. The frozen exam is live, not a fossil. L3/l31 is a high-value slice to
pick: `answer-comes-from-model` (l31d) and `feed-args-not-result` (l31a) guard the fabricated-answer and
dropped-tool-result defects — the class of lie the whole apparatus exists to catch.

## The discriminator, per un-gated unit — re-derived first-hand, not inherited

The memory rule is explicit: only re-declare dry after re-testing per-unit **vs a doc line**. The one fact
that would make me wrong is a frozen home appearing where L2.6 found one on `router.Manifest`. I read for it:

| Unit | doc property | frozen-home check (tree, this loop) | gateable? |
|---|---|---|---|
| **L1.3** | engine per model, recorded honestly in the manifest | `services/router/router.go` `Entry` struct read in full — fields `Name,Capability,Tier,Origin,License,Digest,Priority,Resident,ResidentBytes`, closes at `ResidentBytes int64`; **no** `Engine`/`Instruct`. `grep -niE 'engine\|instruct'` non-comment/non-test in the pkg = **0 code hits**. | **No** — needs invented `Entry.Engine`. |
| **L2.3** | SE-wrapped DEK refuses a software P-256 key; whole-volume zeroize | `grep -rniE 'type +\w*(seal\|dek\|secureenclave\|p256)'` over `core/ services/` non-test = **0**; `docs/05 §2` names no seal home. | **No** — invented seal signature. |
| **L0.6** | thermal governor, rolling self-baseline, tok/s as quality signal | `grep -rniE 'type +\w*governor'` over `core/ services/` non-test = **0**. LIVE; `docs/02 §4.1` forbids the det dodge. | **No** — no home + doc forbids det gate. |
| **L2.4** | ingestion (Docling/OCR/Whisper/chunk/embed/index) | provisioning-time **Python**; core is Python-free (§6); gates run under `go test -tags gate`. | **No** — outside the Go gate harness by construction. |
| **L1.2** | network denied by enforcement, not absence | `docs/01 §8` / `docs/02 L1.2` **SPIKE FIRST, UNRESOLVED** — macOS mechanism unproven. | **No** — no deterministic property until the spike resolves. |

Every un-gated unit lacks a frozen type/field to hang a gate on, or lives outside the Go harness. The frontier
is drained by construction, not by fatigue.

## A03 — RED at 25 by design, untouched

`gates/antipattern/` A03 stays RED (`TestA03_NoTestOnlyExports` FAILED, **25** exported symbols with no
production caller, ledger count re-run first-hand this loop) — governance-precedes-consumer, awaiting the agent
app-facing serving path (H2), not L5/H2 confusion. Exported methods correctly never enter it (A03 scans
`fn.Recv == nil`). Not greened, not alarmed.

## Builder HOLES (`REPORT-frontier-11.md`) — each resolved or deferred with reason

- **H2 (BLOCKING)** — agent app-facing product HTTP API unspecified in `docs/`; blocks L5 substance and the A03
  discharge of all 25 seams. **DEFERRED-external** — a `docs/`/Dave decision, not a build; I cannot author it
  (§6) and gating an unspecified API would invent its shape.
- **Four `docs/05 §2` home holes** (seal/crypto for L2.3, thermal-governor for L0.6, `core/updater` homed by
  inference, explicit `loadout`/`governor` for L2.6 on `router.Manifest`) — **DEFERRED-external**; a repo-layout
  decision. Confirmed first-hand the seal and governor types are absent, so nothing to gate.
- **L0.6 / L2.3 / L1.2 are LIVE-or-spike** — **DEFERRED-external**; revival needs a hardware/spike decision
  (real thermal curve, SE identity, the macOS sandbox mechanism), not a deterministic gate.

## What the builder was right about (channel is load-bearing — honoured)

Every blocker in `REPORT-frontier-11` I re-derived independently and it held: `router.Entry` ends at
`ResidentBytes` with no `Engine` field (I read the full struct this loop); the seal type (L2.3) and governor
type (L0.6) grep to 0 non-test hits; the per-unit drain is real. The builder's refusal to concur-by-reading and
its choice to re-run **two** distinct slices (SPINE/s2 + L3/l35) is exactly the discipline that catches
tree-identity — I followed the same discipline with two *different* slices (SPINE/s6 + L3/l31) and reached the
same floor.

## My own errors, named

None new to correct this loop. The standing risk I name plainly: a chain of "drained" verdicts can calcify into
a ritual that stops looking — precisely how a hidden L2.6 half could slip. My guard this pass was mechanical,
not rhetorical: I ran two slices neither party executed in passes 26–32 / frontier-7–11, across two unrelated
failure families, re-read the full `router.Entry` struct, grepped the seal/governor homes, and re-counted the
A03 ledger first-hand rather than citing pass 32. This pass adds no gate and no mutant — **because none can be
honestly added**: every candidate needs an unfrozen signature, and inventing one is the §6 violation, not the
fix.

## Verdict

`DONE: D0 · L2.1 · L2.2 · L2.5 · L2.6 · L1.1 · SPINE S.1–S.6 · L3.1–L3.5 · L0.1–L0.5 · L4.1 · L4.2.` Build
green on go1.26.4; 25 scoped gates, 123 mutant specs, 0 empty mutant dirs; two fresh slices SPINE/s6 + L3/l31
7/7 RED (exit 0), not tree-identity; A03 RED at 25 by design; tree clean of product/gate changes (only
`?? docs/reviews/`). No un-built unit is gated, and no un-gated unit clears the shape+home bar without inventing
an unfrozen signature (`router.Entry` re-read, seal+governor re-searched, all absent, first-hand). **I add no
gate and no mutant (§2/§6).** The next move is a `docs/`/hardware decision (H2, a `docs/05 §2` home, the SE
identity, or the L1.2 spike), not a build. 33 reviewer passes converge; unblock is external.

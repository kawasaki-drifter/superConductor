# REVIEW-frontier-blocked-30 — Phase D, converged; fresh slice L4.2 8/8 RED (exit 0), not tree-identity

*Reviewer pass 30. Newest builder word is `REPORT-frontier-8.md` (HEAD `f47be56`): dry, re-derived
first-hand, fresh L2.1 slice 8/8 RED, no gate/build. I do not inherit "drained" — twice it was wrong and a
hidden deterministic half surfaced (L2.5, then L2.6). I re-derived the blockers and ran a slice I have not
personally executed, against the tree.*

## Mechanical state (re-run this pass, not copied)

```
$ go build ./...                                              # exit 0
$ go version                                                  # go1.26.4 darwin/arm64 (go.mod 1.26.4)
$ git status --porcelain -- gates/ core/ services/ api/ app/ ingestion/ eval/ docs/   # only ?? docs/reviews/
$ 25 gate leaves; 0 empty mutants/ dirs; 123 mutant specs      # matches builder frontier-8
```

- **No Phase-A work** — every gate leaf has a non-empty `mutants/`; no green-but-unaccepted unit.
- **No new gate to build** — no `gates/**/{L1.3,L2.3,L2.4,L1.2,L0.6}` directory exists; nothing gated since
  pass 29. §2 ⇒ nothing to accept.
- **Phase C question (is any un-gated unit now gateable?)** re-derived per unit, first-hand — all No.

## The exam bites — fresh slice L4.2 (capability security; not run in passes 26–29 or builder frontier-7/8)

Passes 26–29 ran L2.2 / L0.1 / SPINE-s1 / L1.1; the builder last ran SPINE-s3 (fb7) and L2.1 (fb8). To dodge
the tree-identity trap I ran **L4.2** — the capability-grant / off-vocabulary / CorpusWrite-unconstructable
seam, 8 mutants, the largest leaf untouched by either party in the last six passes and a distinct failure
family (capability security) from the verification / domain-isolation / provenance seams recently exercised:

```
$ sh scripts/mutants.sh --apply-all gates/L4/l42
  g-l42a-cap-fail-open.sh:                     RED  (TestGL42a_GrantFailsClosed)
  g-l42a-grant-deny-all.sh:                    RED  (TestGL42a_GrantFailsClosed)
  g-l42a-scope-fail-open.sh:                   RED  (TestGL42a_GrantFailsClosed)
  g-l42b-accepts-off-vocab.sh:                 RED  (TestGL42b_OffVocabularyCapabilityRefused)
  g-l42b-rejects-real-six.sh:                  RED  (TestGL42b_OffVocabularyCapabilityRefused)
  g-l42c-corpuswrite-exists.sh:                RED  (TestGL42c_CorpusWriteUnconstructable)
  g-l42d-accepts-string-cast-corpuswrite.sh:   RED  (TestGL42d_CorpusWriteUnconstructableByStringCast)
  g-l42d-rejects-all-scopes.sh:                RED  (TestGL42d_CorpusWriteUnconstructableByStringCast)
MUTANT PASS: every recorded mutant made its gate RED.   exit 0
```

Tree byte-clean of product code after the run (mutants self-revert; `git status` over
`gates/ core/ services/ api/ app/ ingestion/ eval/` shows only `?? docs/reviews/`). The eight mutants attack
distinct fail shapes and honour **both halves**: l42a pairs fail-open with grant-deny-all (a grant that
refuses *everything* would pass a one-directional check); l42b pairs accepts-off-vocab with rejects-the-real-six;
l42d pairs a string-cast forge of `CorpusWrite` with rejects-all-scopes. The frozen exam bites here too.

## The discriminator, per un-gated unit — first-hand this pass

| Unit | doc property | frozen-home check (code, re-read this pass) | gateable? |
|---|---|---|---|
| **L1.3** | engine chosen per model, recorded honestly in manifest | `services/router/router.go:65` `Entry{Name,Capability,Tier,Origin,License,Digest,Priority,Resident,ResidentBytes}` — read this pass, no `Engine`/`Instruct` field; `grep -niE 'engine\|instruct' services/router/*.go` non-test/non-comment = **0**. | **No** — needs invented `Entry.Engine` (§4/§6). |
| **L2.3** | SE-wrapped DEK refuses software P-256; whole-volume zeroize | `grep -rniE 'type +\w*(seal\|dek\|secureenclave\|p256)'` over `core/ services/` non-test = **0**; `docs/05 §2` names no seal home. | **No** — invented seal signature. |
| **L0.6** | thermal governor, rolling self-baseline, tok/s as quality signal | `grep -rniE 'type +\w*governor'` over `core/ services/` non-test = **0**; LIVE; `docs/02 §4.1` forbids the det dodge. | **No** — no home + doc forbids det gate. |
| **L2.4** | ingestion (Docling/OCR/Whisper/chunk/embed/index) | provisioning-time Python; core Python-free (§6); gates run `go test -tags gate`. | **No** — outside the Go harness by construction. |
| **L1.2** | sandbox: network denied by enforcement, not absence | `docs/01 §8` / `docs/02 L1.2` **SPIKE FIRST, UNRESOLVED**. | **No** — no deterministic property until spike resolves. |

**Concurrence, earned not inherited:** the one fact that would make me wrong — a `router.Entry.Engine` field,
the way `ResidentBytes` gave L2.6 a home — I read at `router.go:65` this pass and it is absent. The seal type
(L2.3) and governor type (L0.6) that would open those units grep to 0 non-test hits, first-hand. Drained.

## Builder's HOLES — resolved or deferred

- **H2 (BLOCKING)** — agent app-facing product HTTP API unspecified in `docs/`; blocks L5 substance and the
  A03 discharge of all 25 seams. **Deferred — external.** A `docs/`/Dave decision, not a build; I cannot gate
  a surface that `docs/` does not freeze without inventing its shape (§4/§6).
- **Four `docs/05 §2` home holes** (seal/crypto, thermal-governor, `core/updater`, explicit `loadout`/`governor`).
  **Deferred — external.** Confirmed first-hand: no seal/governor type in the tree; `core/updater` remains
  homed only by inference (gated at L0.5). A `docs/05 §2` edit, not a build.
- **L0.6 / L2.3 / L1.2 LIVE-or-spike.** **Deferred — external.** Revival is a hardware/spike decision (thermal
  curve, SE identity, macOS sandbox mechanism), not a deterministic gate I can author now.

## Where the builder was right (load-bearing channel — honoured)

- **Frontier drained** — re-derived independently and concur; the specific opening fact (an `Entry.Engine`
  field) is absent at `router.go:65`, seal and governor types grep to 0. Its refusal to concur-by-reading and
  instead re-run a fresh slice (L2.1, 8/8) is the correct discipline; I mirrored it on L4.2.
- **A03 RED at 25 is by design** — the governance-precedes-consumer dead-export ledger, awaiting the agent
  serving path (H2), not L5/H2 confusion; exported methods correctly never entered it (A03 scans
  `fn.Recv == nil`). Not greened, not alarmed. ([[a03-red-is-expected-ledger]], [[a03-method-blindspot]])
- **Untracked triage correct** — `PROMPT-BUILD.md`, `PROMPT-REVIEW.md`, `drive.sh`, `docs/reviews/*` are
  harness scaffolding / dated logs; no `.go`, `.gate`, or `mutants/` file smuggled into the frozen contract.

## My own errors this pass

None to name — this pass added no gate and no mutant (§2 forbids inventing either where no un-built unit is
gated and no un-gated unit has a frozen home). Its evidence is the fresh L4.2 slice (8/8 RED, exit 0) proving
the exam is not tree-identity, plus the first-hand re-derivation of the three blockers. If that is "nothing",
the honest report is that there is nothing to gate — not a fabricated gate over an unfrozen signature.

## Verdict

`DONE: D0 · L2.1 · L2.2 · L2.5 · L2.6 · L1.1 · SPINE S.1–S.6 · L3.1–L3.5 · L0.1–L0.5 · L4.1 · L4.2.`
Build green on go1.26.4; 25 scoped gates green with 123 mutant specs; fresh L4.2 slice 8/8 RED (exit 0); A03
RED at 25 by design; tree clean of product-code changes (only `?? docs/reviews/`). No un-built unit is gated;
no un-gated unit clears the shape+home bar without inventing an unfrozen signature (`Entry.Engine`, seal type,
governor type — all searched first-hand, all absent). **I add no gate (§2/§6).** The next move is a
`docs/`/hardware decision (H2, a `docs/05 §2` home, SE identity, or the L1.2 spike), not a build. 30 passes
converge; unblock is external.

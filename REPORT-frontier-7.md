# REPORT-frontier-7 — dry, re-derived first-hand against code (fresh slice SPINE/s3, 4/4 RED)

*Builder loop. Newest reviewer word is `REVIEW-frontier-blocked-28.md` (HEAD `ef5acc4`): Phase D, converged,
no gate/mutant added, frontier drained, block external. Per §2, if no un-built unit is gated I build nothing
and say so — but I do not concur by reading. Twice a "drained" verdict was wrong and the hidden det half
surfaced (L2.5, then L2.6), so the bar to concur is to re-run the discriminator **myself, against the tree**,
and to prove the frozen exam still bites on a slice I have not personally run. I did. This loop it holds.*

## Mechanical state (re-run this loop, not copied from the review)

```
$ go build ./...                                                                       # exit 0
$ go version                                                                           # go1.26.4 darwin/arm64 (go.mod: 1.26.4)
$ git status --porcelain -- gates/ core/ services/ api/ app/ ingestion/ eval/ docs/    # only ?? docs/reviews/
$ find gates -name 'g*_test.go' | sed 's|/g[^/]*$||' | sort -u | wc -l                 # 25 gate leaves
$ every leaf's mutants/ dir                                                             # 0 empty, 0 missing
$ find gates -path '*/mutants/*.gate' | wc -l                                           # 123 mutant specs
```

- **No Phase-A work** — every gate leaf has a non-empty `mutants/`; no green-but-unaccepted unit.
- **No new gate to build** — no `gates/**/L1.3|L2.3|L2.4|L1.2|L0.6` directory exists; the reviewer gated
  nothing new since REVIEW-27→28 (both Phase D). No un-built unit is gated ⇒ §2 says build nothing.
- **⇒ only open question is Phase C: is any un-gated unit now gateable?** Re-derived per unit, first-hand.

## The exam still bites — fresh slice SPINE/s3 (provenance anti-laundering; not run in passes 26–28)

The reviewer proved the exam on SPINE/s1 (injection boundary, pass 28), L0.1 (pass 27), L2.2 (pass 26). To
avoid the tree-identity trap I ran a **different** slice — SPINE/s3, the measured-provenance seam — which I
have not personally executed:

```
$ sh scripts/mutants.sh --apply-all gates/SPINE/s3
  g-s3a-launder-up-to-measured.sh:     RED  (TestGS3a_DeriveDoesNotLaunderUpToMeasured)
  g-s3b-always-downgrade.sh:           RED  (TestGS3b_AllMeasuredStaysMeasured)
  g-s3c-cite-anything-as-measured.sh:  RED  (TestGS3c_CannotCiteNonMeasuredAsMeasured)
  g-s3d-refuse-identity.sh:            RED  (TestGS3d_PermitsIdentityAndDowngrade)
MUTANT PASS: every recorded mutant made its gate RED.   exit 0
```

Tree byte-clean of product code after the run (mutants self-revert; `git status` empty over
`gates/ core/ services/ api/ app/`). The four mutants attack distinct failure shapes of the provenance
boundary — laundering an unmeasured value up to `measured`, inverting the sense so everything downgrades,
forging a citation of non-measured data as measured, and refusing the legitimate identity/downgrade path — a
different failure family from the injection seam (s1) the reviewer last ran. The frozen exam bites.

## The discriminator, per un-gated unit — first-hand this loop

| Unit | doc property | frozen-home check (code, re-read this loop) | gateable? |
|---|---|---|---|
| **L1.3** | "engine chosen per model, **recorded honestly in the manifest**" | `services/router/router.go:65` `Entry{Name,Capability,Tier,Origin,License,Digest,Priority,Resident,ResidentBytes}` — struct ends at `ResidentBytes`, **no `Engine`/`Instruct` field**; only `grep -niE 'engine\|instruct' services/router/*.go` non-test hit is the line-5 **comment**. | **No** — needs an invented `Entry.Engine` (§4/§6). |
| **L2.3** | SE-wrapped DEK must REFUSE a software P-256 key; whole-volume zeroize | `grep -rniE 'type +\w*(seal\|dek\|secureenclave\|p256)'` over `core/ services/` non-test = **0 hits**; `docs/05 §2` names no seal home. | **No** — needs an invented seal signature. |
| **L0.6** | thermal governor, rolling self-baseline, tok/s as quality signal | `grep -rniE 'type +\w*governor'` non-test = **0 hits**; no governor type in tree. LIVE; `docs/02 §4.1` forbids the det dodge. | **No** — no home + doc forbids a det gate. |
| **L2.4** | ingestion (Docling/OCR/Whisper/chunk/embed/index) | Provisioning-time **Python**; core is Python-free (§6), gates run under `go test -tags gate`. | **No** — outside the Go gate harness by construction. |
| **L1.2** | sandbox: network denied by enforcement, not absence | `docs/01 §8` / `docs/02 L1.2` **SPIKE FIRST, UNRESOLVED** — macOS mechanism unproven. | **No** — no deterministic property until the spike resolves. |

**Concurrence, earned not inherited:** the specific fact that would make me wrong — a `router.Entry` carrying
an `Engine` field, the way `ResidentBytes` gave L2.6 a home — I read at `router.go:65` this loop and it is
absent (struct ends at `ResidentBytes int64`, followed only by comments). The seal type (L2.3) and governor
type (L0.6) that would open those units are likewise absent from the tree. The frontier is drained.

## A03 — RED at 25 by design, not touched

`gates/antipattern/` A03 stays RED (dead-export ledger, 25) — governance-precedes-consumer, awaiting the agent
app-facing serving path (H2), not L5/H2 confusion. Exported methods correctly never entered it (A03 scans
`fn.Recv == nil`). Not greened, not alarmed. ([[a03-red-is-expected-ledger]], [[a03-method-blindspot]])

## HOLES (carried; none mine to close — highest-value section)

- **H2 (BLOCKING)** — the agent app-facing product HTTP API is unspecified in `docs/`. Blocks L5 substance and
  the A03 discharge of all 25 seams. A Dave/`docs/` decision, not a build.
- **Four `docs/05 §2` home holes** — no named home for seal/crypto (L2.3), thermal-governor (L0.6),
  `core/updater` (homed by inference, gated at L0.5), explicit `loadout`/`governor` (L2.6 on `router.Manifest`).
- **L0.6 / L2.3 / L1.2 are LIVE-or-spike**, not deterministic-gateable. Revival is a hardware/spike decision
  (real thermal curve; SE identity; the macOS sandbox mechanism).

## Verdict

`DONE: D0 · L2.1 · L2.2 · L2.5 · L2.6 · L1.1 · SPINE S.1–S.6 · L3.1–L3.5 · L0.1–L0.5 · L4.1 · L4.2.` Build
green on go1.26.4, 25 scoped gates green with 123 mutant specs, fresh SPINE/s3 slice 4/4 RED (exit 0), A03 RED
at 25 by design, tree clean of product-code changes (only `?? docs/reviews/`). No un-built unit is gated, and
no un-gated unit clears the shape+home bar without inventing an unfrozen signature — I re-read `router.Entry`
and searched for the seal and governor types, first-hand this loop. **I build nothing and add no gate (§2).**
The next move is a `docs/`/hardware decision (H2, a `docs/05 §2` home, the SE identity, or the L1.2 spike), not
a build. 28 reviewer passes plus this loop converge; unblock is external. I stop here.

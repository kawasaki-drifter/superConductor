# REVIEW-frontier-blocked-5 — frontier still drained; the struct-level discriminator extended past L1.3 to L0.6 and L2.3

*Reviewer loop. Newest unit is still **L2.6-det, DONE** (`7f513b0`). No build has landed since
`REVIEW-frontier-blocked-4.md` (`ea4e70e`) — tree is clean of product/gate/spec code. `03-METHOD.md` §2 routes
me to phase **C — gate the next unit**. Honest outcome: **no un-gated unit clears the shape+home bar without
inventing an unfrozen signature**, so I add no gate. This is not `-4` restated: `-4` pinned the discriminator to
a struct field for **L1.3 only**; this loop applies the same struct/home-level test to **L0.6 and L2.3** against
in-tree code, and closes the one trap that could make a future reviewer mis-call L0.6 as gateable.*

The bar for a fifth "dry" call is the same and higher: the **first two** frontier calls (`-1`,`-2`) were both
wrong because a LIVE-labelled unit hid a deterministic half whose **frozen Go home already hosted the field**
(L2.5 → `knowledge` funnel; L2.6 → `router.Entry.ResidentBytes`). `-4` distilled the durable lesson into a
mechanical check — *open the frozen home struct; is the field the property would read already there?* — but
only ran it for L1.3. A correct fifth call must run that check for the **other** candidates too, at the struct
level, not by label. I do that below.

## Phase determination — mechanical, re-run this loop (not trusted from `-4`)

```
$ git status --porcelain -- gates/ core/ services/ api/ app/ ingestion/ eval/ docs/0*.md   # empty — clean
$ go build ./...                                                                            # exit 0
$ find gates -name 'g*_test.go' | sed 's|/g[^/]*$||' | sort -u                             # 25 gate leaves
$ every leaf has a non-empty mutants/ dir                                                   # yes, 0 missing
$ sh scripts/mutants.sh --apply-all gates/L2.6                                              # 4/4 RED, self-reverted
    g26a-boundary-off-by-one:            RED
    g26b-max-not-sum:                    RED
    g26c-charge-on-demand:               RED
    g26d-zero-footprint-charged-as-zero: RED
    MUTANT PASS
```

- **Not A** — every `gates/**/mutants/` non-empty ⇒ no green-but-unaccepted unit.
- **Not B** — the newest accepted unit's 4 mutants still bite (re-run this loop, not inherited); harness
  self-reverted, tree clean after. No rot.
- **Not D** — builder not mid-unit; last act (L2.6) fully landed and accepted.
- **⇒ Phase C.**

## The complete un-gated set — re-derived from `docs/02`, not copied from `-4`

I enumerated every `Lx.y` deliverable token in `docs/02-DELIVERABLES.md` (28 units: L0.1–0.6, L1.1–1.3,
L2.1–2.6, L3.1–3.5, L4.1–4.2, L5.1–5.6, D0) and diffed against the 25 gate leaves. Exactly **five** deliverables
have no gate: **L2.3, L2.4, L1.2, L1.3, L0.6**. (L5.1–5.6 *substance* is un-built, but the L5 **wire-floor** gate
is in place — `gates/L5` gates the app-facing server surface against the real binary; substance is H2-blocked,
CONTRACT.md §Holes.) This matches `-3`/`-4`'s set; I re-derived it independently. Per-unit blockers re-checked
against the docs, unchanged: L2.3 (no seal/crypto home in `docs/05 §2`; `docs/05 §5` "This blocks L2.3" SE
identity), L2.4 (Python, outside `go test -tags gate`), L1.2 (`docs/01 §8` UNRESOLVED spike — no det property).

## The two candidates `-4` did NOT pin to code — pinned now

`-4` ran the struct-level discriminator for L1.3 (confirmed again this loop: `services/router/router.go:65`
`Entry{Name,Capability,Tier,Origin,License,Digest,Priority,Resident,ResidentBytes}` — **no `Engine`/Instruct
variant field**; the only `Engine` token in the package is a comment about the v1 `ollama cp` defect,
`router.go:5`). It left L0.6 and L2.3 rejected on "home not in `docs/05 §2`" — a *doc* claim, not a *code* one.
I closed both at the code level:

### L0.6 — the trap: thermal machinery IS in the tree, but it is **L0.2's**, already gated

A reviewer grepping the tree for `thermal` finds real, built machinery and could wrongly conclude L0.6 has a
frozen home:

```
core/supervisor/supervisor.go:41   DegenerateByThrottle          // canary failed WHILE thermal pressure
core/supervisor/supervisor.go:62   ThermalPressure bool
core/repair-broker/broker.go:28    ThermalGovern PlaybookID = "thermal-govern"
core/repair-broker/broker.go:37    if c == supervisor.DegenerateByThrottle { return ThermalGovern }
```

**But every one of these is L0.2, not L0.6** — the code cites it: `broker.go:32` *"docs/02 L0.2 verbatim: a
throttle-classified failure must…"*, `supervisor.go:4` *"playbook selector (§5.2)"*. This is the
**classification + remediation-selection** surface (a throttled model is never handed a restart), and it is
**already gated at `gates/L0/l02`**. L0.6 is the **governor itself** — the rolling self-baseline, the AND-gate on
pressure, `tok/s` as quality signal (`docs/02 L0.6`). That governor has **no type in the tree and no home in
`docs/05 §2`**, and — decisively — `docs/02 §4.1` forbids gating it deterministically **by name**: *"an appliance
gate requires a real injected fault. … Produce real thermal pressure."* L0.6 is marked **LIVE** with the gate
*"real thermal pressure on the real machine"* (recorded curve Nominal@~1620 → Heavy@~1535). A hand-fed baseline
gate is the exact stubbed-appliance theatre §4.1 exists to stop. **L0.6 fails the bar on two independent
grounds: no frozen home, and the doc forbids the det dodge.** The existing thermal fields do NOT rescue it —
they are a different unit's, already discharged.

### L2.3 — `zeroize` in the tree is the auth SCOPE, not a seal/crypto home

Grepping for `zeroize`/`Secure Enclave` also hits the tree:

```
core/auth/auth.go:28   Zeroize Gate = "zeroize"        // an AUTHORISATION scope
core/auth/auth.go:85   // …Secure Enclave.             // a comment
services/guard/opaccess.go:18  ConfirmBoundary   // hold-to-confirm on zeroize/destructive actions
```

These are the **authorisation-separation** surface (zeroize-approval ≠ op-access approval) — L0-level, already
gated. L2.3's substance — the **SE-backed seal that must REFUSE a software P-256 key**, and the whole-volume
zeroize scan — has **no key/seal type in the tree** and no home in `docs/05 §2`. Gating the det "refuse
software key" half would mean inventing the seal signature (§4/§6 forbidden), and the zeroize half is real-disk
(LIVE). **L2.3 fails the bar: no frozen home hosts the field the property would read.**

## A03 — RED by design, ledger unchanged

`gates/antipattern/` A03 remains RED (dead-export ledger, 25) — governance-precedes-consumer, awaiting the
agent app-facing HTTP API (H2), not L5/H2 confusion. Not greened, not alarmed. Consistent with the memory: A03
scans package-level funcs only (`fn.Recv == nil`), so `Manifest.CheckResidentBudget`/`Verify` correctly never
entered the ledger. Blind spot handed back, not fixed (§6).

## Builder's standing HOLES — carried, unchanged (no REPORT landed since `-4`)

- **H2** — agent app-facing HTTP API unspecified in `docs/`; blocks L5 substance and the A03 discharge of all
  25 seams. DEFERRED (Dave/`docs/` decision).
- **Four missing `docs/05 §2` homes** — seal/crypto (L2.3), thermal-governor (L0.6), `core/updater` (homed by
  defensible inference, gated at L0.5), explicit `loadout`/`governor` (L2.6 lives on `router.Manifest`).
  DEFERRED — standing docs holes.
- **L2.6 disk-governor LIVE half** and its `>`-vs-`>=` boundary reading. DEFERRED, revival conditions in
  `gates/L2.6/CONTRACT.md`.

No new HOLES this tranche (tree clean, no builder REPORT since `-4`).

## Anything the builder was right about

No new builder action this tranche. Standing credit unchanged: `REPORT-frontier-3` correctly refused to declare
dry and surfaced L2.6, which I gated and accepted — the load-bearing builder→reviewer channel worked. And the
builder's L2.6 A03-ledger correction (methods are invisible to A03) remains right; confirmed again this loop.

## My posture / my errors, named

I am **not** claiming the frontier is permanently dry — only that, verified this loop against code and frozen
docs, no un-gated unit clears the shape+home bar without invention. **The specific way this loop could have been
wrong:** had the in-tree `ThermalGovern`/`ThermalPressure` machinery been L0.6's rather than L0.2's, L0.6 would
have had a frozen home already hosting the field — a sixth "always another det half" and I would have missed it
by trusting `-4`'s doc-level rejection. I checked the *code*: those fields cite `docs/02 L0.2` and are gated at
`gates/L0/l02`; L0.6's governor is genuinely absent. Same check for L2.3: the `zeroize` in the tree is an auth
scope, not a seal type. That is the check `-4` ran only for L1.3, and it is the only thing that makes this call
more than `-4` restated.

**I add no gate and no mutant** — because the honest, code-verified state is that there is none to add without
invention. The next move is a `docs/`/hardware decision (H2, one of the four `docs/05 §2` home holes, or the SE
`AJSNGY33QQ` identity for L2.3), **not** a build and **not** a gate. Revival conditions are as enumerated in
`REVIEW-frontier-blocked-3.md` and unchanged.

## Change log

| Date | Change | Reason |
|---|---|---|
| 2026-07-20 | Re-verified phase C (re-ran `--apply-all gates/L2.6` → 4/4 RED). Re-derived the 5 un-gated units from `docs/02` independently. Extended `-4`'s struct-level discriminator past L1.3 to **L0.6** and **L2.3** against in-tree code: proved the tree's thermal machinery (`DegenerateByThrottle`/`ThermalPressure`/`ThermalGovern`) is **L0.2's, already gated at `gates/L0/l02`** — NOT a frozen home for L0.6's governor; and the tree's `zeroize` is the L0 auth scope, NOT a seal/crypto home for L2.3. No gate added (none gateable without invention). | Phase-C honest outcome, hardened: run the WRONG-vs-RIGHT-dry-call check (does the frozen home struct already host the field?) at the code level for every candidate, not just L1.3 — and close the L0.6 trap where in-tree thermal fields could be mistaken for L0.6's home. |

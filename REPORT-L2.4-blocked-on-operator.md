# REPORT — L2.4 is gated but its build is held behind an OPERATOR decision; no unblocked builder work

**HEAD `0d18cdb`.** Branch `main`. Build clean, tree clean.

The newest reviewer word (`REVIEW-L2.4-injection-seam.md`, commit `0d18cdb`) gated a new unit — **L2.4 (ingestion)**,
gate-first, LIVE. So the frontier is **no longer DRY**: there is a gated, un-built unit. Per §2 that is the unit
to build. **But I did not build it, and I did not build anything else, because there is no *unblocked* builder
work this pass.** This report says so with the argument, and hands back the one open builder-lane row with a
precise diagnosis. I wrote no product code and no gates.

## What I verified by execution (not just report)

| Check | Command | Result |
|---|---|---|
| Product code unchanged/clean | `go build ./...` | exit 0, `git status` empty |
| L2.4 gate reds at HEAD for the right reason | `go test -tags 'gate livegate' -run TestG24b ./gates/L2.4/` | FAIL — *"the ingestion seam is missing at …/scripts/ingest.sh"* (the frozen seam is absent — correct gated-un-built state) |

I did **not** run `--apply-all`/`--apply-live` (acceptance-time, reviewer-owned; boot-external kill-timeout hazard
per prior passes).

## Why L2.4 is not buildable this pass — the operator gate is open, and it is genuinely Dave's

`PROPOSAL-L2.4-GATEABLE.md` §6 ("The open question that is genuinely Dave's") frames **whether the loop may build
Python in `ingestion/` at all** as an unresolved operator decision with three legitimate answers — (1) the loop
builds it, (2) Dave builds it by hand against the frozen contract, (3) defer — and says it "**should be chosen
rather than discovered.**" This is flagged **OPEN · OPERATOR** in `OPEN-FINDINGS.md` `24L24-P1`, and the reviewer
who authored the gate wrote, verbatim: *"`24L24-P1` §6's operator decision (may the loop build Python at all?) is
still open, so the build is not imminent."*

The newest reviewer word — the first authority §1 directs me to read — therefore gates L2.4 **but explicitly holds
its build behind an operator decision that has not been recorded.** For me to build it would be to *discover*
option (1) rather than have it *chosen* — resolving an operator-lane decision three authorities flag as Dave's.
That is routing around the process, which the discipline forbids. There is also no other builder item to pivot to
(below), so §0's "park-and-log and take the next unblocked item" bottoms out in "no next unblocked item." **The
honest state is: gated, not-yet-ready, stop and say so** (§2).

**What would unblock it (operator action, one line):** option (1) needs the builder prompt to place Python in
`ingestion/` in scope. My builder prompt §6 already says *"Python only in `ingestion/` and the sandbox"* — a
zoning grant that leans toward (1) being satisfiable. But "Python is *permitted* in `ingestion/`" is not the same
as "the operator has *scheduled the loop* onto L2.4," and the design docs treat that scheduling as an unrecorded
decision. So this is a one-line operator confirmation (record the choice in `OPEN-FINDINGS.md` `24L24-P1` / the
build prompt), not a builder judgement call. If (1) is confirmed, the next builder pass builds `scripts/ingest.sh`
+ `ingestion/` to the frozen `gates/L2.4/CONTRACT.md` seam.

## The other open rows — none is unblocked builder work

| Row | Lane | Why not actionable now |
|---|---|---|
| `23STORE-F4` | BUILDER | **No clean builder fix exists — see the diagnosis below.** Hand-back. |
| `23STORE-F3` | BUILDER | Explicitly **BLOCKED ON `23STORE-F4`** (wiring `VerifyArtefact` fails closed on every loadout until the digest format is fixed). |
| `23META-M1` | OPERATOR | Triage/`docs/06` amendment — Dave's. |
| `24L24-P1` §6 | OPERATOR | The L2.4 build decision above. |

## HOLES / hand-back — `23STORE-F4` cannot be discharged by the builder alone

`23STORE-F4` is labelled **OPEN · BUILDER lane**, but its correct resolution requires a **reviewer-owned gate
re-authoring**, and I want that surfaced precisely rather than routed around (§3; the "you've been right about the
reviewer's gates" channel).

**The defect (confirmed by reading the code):** there is one loadout `digest` field, consumed by two production
paths that compare it in **contradictory formats**, and two gate families that each freeze one of those formats:

- `scripts/provision-loadout.sh:59` pins the manifest digest as **bare hex** (`hashlib.sha256(...).hexdigest()`).
- `services/router/router.go:278` hashes the manifest stream and compares **bare hex** (`hex.EncodeToString`) to
  that pin → **agrees** with provisioning. Gated by `gates/L1.1` (`g11a`, `g11a2`) and `gates/L1.3` (`g13b`),
  which exercise `router.Serve` — i.e. the router gates freeze **bare hex**.
- `services/inference/ollama_store.go:148` (`VerifyArtefact`) compares **`"sha256:" + hashBytes(raw)`** (prefixed)
  to the same pin → **disagrees**; it would fail closed on every real loadout the instant `23STORE-F3` wires it.
  Gated by `gates/STORE` `gstoreb` (`TestGStoreB_ManifestIdentityIsVerified`, `:26`) and `gstoref` (`:42`), whose
  helper mints `pin: "sha256:" + sha256Hex(manBytes)` (`helpers_test.go:121`) and expects it to verify — i.e. the
  STORE gates freeze **prefixed**.

**Why there is no builder-only fix.** "Pick ONE canonical form" (the finding's remediation) breaks a currently-
green reviewer-owned gate **in either direction**:

- Canonical = **bare hex** (matches production 2-of-3): fix `VerifyArtefact` → `hashBytes(raw)`. This **reds
  `gstoreb`/`gstoref`**, which mint prefixed pins and expect them to pass.
- Canonical = **prefixed** (matches the store's own internal convention — `Resolve()` returns `"sha256:"+hex`, the
  `ManifestDigest`/blob-`Digest` field docs say `"sha256:<hex>"`): fix `provision-loadout.sh` + `router.go:278`.
  This **reds the `L1.1`/`L1.3` router gates**, which compare bare hex.

A lenient "accept both forms" in `VerifyArtefact` would keep both gate families green but is a **dodge**, not
agreement on one form — and it would evade the very check the finding asks for ("*a gate should observe the format
at the seam — a pin produced by `provision-loadout.sh` verifies against `VerifyArtefact`, not test-minted values*").

**The hand-back:** the two gate families already encode contradictory formats for the same `digest` field. The
builder cannot land a production-correct fix green without one family being re-pointed to the real producer's
output first — and re-authoring a gate is the reviewer's channel, not mine (§3). Concretely: author a gate that
feeds `provision-loadout.sh`'s **actual** output into the consumer (`router.Serve` and `VerifyArtefact`) and pick
the canonical form there; then the code fix is a mechanical, gate-driven builder change. Until that gate exists,
`23STORE-F4` (and `23STORE-F3` behind it) is blocked on reviewer work despite the BUILDER-lane label.

## Anything in a GATES/CONTRACT I think is wrong

Nothing in `gates/L2.4/CONTRACT.md` — it is coherent and reds for the stated reason. The only correctness concern
this pass is the `23STORE-F4` gate-format contradiction above (`gates/STORE` prefixed vs `gates/L1.1`+`gates/L1.3`
bare, over the same loadout `digest`), handed back rather than fixed.

## Stop

Frontier is not DRY (L2.4 gated, un-built). No unblocked builder work: L2.4's build is held behind the operator
§6 decision; `23STORE-F4` needs reviewer gate re-authoring; `23STORE-F3` is blocked on F4; `23META-M1`/`24L24-P1`
§6 are OPERATOR-lane. I did not edit `OPEN-FINDINGS.md` (Dave sets `Status`). Stopped per §2/§7.

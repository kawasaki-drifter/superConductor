# PROVER PASS 171 — out-of-loop falsifier, at `aa5f08aa4` (previous pass: 170 at `df356ec3d`)

**Gap since last pass: 26 commits**, not the usual 1-3 — the meaning-aware entailment veto (U1-U5 per
`docs/design/meaning-aware-veto.md`) went from lexical-stub to a full ONNX/onnxruntime specialist, an
out-of-process helper, a self-healing client, attested (hash-verified) activation, and an injection seam
(`c6dc46f24` through `c157fd121`); then, separately and without the usual gate-first paper trail, SE-custody
was promoted to the shipped default across three commits (`489f3fc83`, `59cccfe1e`, `39343bc05`); then a
reranker POC (`3724a6e3c`) and a ledger supersession (`407ef763c`); then `REVIEW-r143`
(`aa5f08aa4`, HEAD) — the reviewer's own process-integrity finding on the SE-custody trio, filed with no
gate authored, `se-custody-default` left UNACCEPTED.

Re-read `docs/00-PRODUCT.md` fresh before probing (§4b self-check): my working summary of the product's
intent (ANSWER/REPORT/COMPUTE, grounding+citation structural, hash-verified loadout, no terminal ever,
bounded self-healing = roll-back-to-known-good never repair-in-place) matched the file. No drift to report
this pass. Both new findings below (`24ENTAIL-P1`, `24SEDEF-P1`) trace directly to named `docs/00` sentences
(§3's hash-verified/fail-closed line; §5's no-terminal-ever line) — not scaffolding-only justifications.

## §1 — `24ENTAIL-P1` (HIGH structurally, MED reach today): attested activation does not survive self-healing

**Property claimed:** `docs/00-PRODUCT.md` §3 — *"The tier is bound to the weights, not the name. A
hash-verified loadout, fail-closed on mismatch."* `services/entail/activate.go`'s own comment: *"Any
mismatch or read error returns WITHOUT activating, so a tampered or substituted model can never govern the
veto."* The design doc's BUILD STATUS section calls `Activate` *"the manifest-by-hash requirement's HEART."*

**The seam:** `Activate()` (`activate.go:26-43`) verifies all four artifact digests once, then calls
`NewClient`, which calls `spawnLocked()` (`client.go:60-81`) to exec the helper. `Client.Entails`
(`client.go:100-145`) is **self-healing**: on a dead helper (crash, or a ctx-timeout kill of an unresponsive
one, `client.go:129-134`) the NEXT call re-invokes `spawnLocked()` — which re-execs `c.bin`/`c.ortLib`/
`c.model`/`c.tokenizer`, the STORED PATHS, with **no digest check anywhere in `spawnLocked` or any caller of
it other than the original `Activate`**. Two individually-correct units — attestation-once, respawn-forever —
compose into a gap neither's own gate can see, because `Activate`'s gate (`G-ACT`) never constructs a second
respawn, and `Client`'s only respawn test (`TestClient_SelfHeal`) asserts availability (does it come back and
answer correctly), never attestation (is what came back still the attested artifact).

**MEASURED, direct execution.** Copied the tree to `/tmp/sc-prover-171` (`git archive HEAD | tar -x`), wrote
a throwaway in-package probe test `services/entail/zz_probe_test.go` (not committed anywhere, package
`entail`, same access pattern the shipped `client_test.go` already uses — `c.mu.Lock(); c.markDeadLocked()`)
because `spawnLocked`/`c.dead` are unexported and the shipped `TestClient_SelfHeal` already establishes this
exact simulated-crash mechanism as legitimate.

The probe: a trivial two-line shell script stands in for `scd-entail` (the `Client` only speaks the
newline-JSON protocol to whatever is at the path; it never inspects the binary's actual provenance beyond
the digest check `Activate` performs once). V1 always answers `entailment`; V2 (written to the SAME path
after activation, simulating a substitution) always answers `contradiction`, chosen so the tamper's effect
on the served label is unambiguous.

```
go test ./services/entail/ -run TestProbe_RespawnDoesNotReverifyDigest -v
```
```
pre-tamper: label=1 prob=0.99 (helper V1, digest=2a5b7f03...)
attacker overwrote .../scd-entail -- new digest=ce7b8144... (differs from attested V1 digest=2a5b7f03...)
post-respawn (NO re-verification anywhere): label=2 prob=0.01
FINDING: self-healing respawn served the TAMPERED, digest-mismatched binary's output with NO
re-verification. Activate()'s attested guarantee held only at t=0 (first spawn); every subsequent
respawn re-execs the stored path blindly.
--- FAIL: TestProbe_RespawnDoesNotReverifyDigest (0.22s)
```

`label=2` is `grounding.LabelContradiction` — the tampered content's own answer, served through the exact
`Entails` call site production code uses, with `err=nil`. Not a hypothetical: this is the identical
`markDeadLocked` mechanism the shipped `TestClient_SelfHeal` uses to simulate a crash, driving the real
(unmodified) `spawnLocked`/`Entails` code.

**Reach today: dormant, not live.** `grep -rn "entail\.Activate\b" --include="*.go" .` (excluding `_test.go`)
returns nothing — `Activate` has zero production callers at HEAD. This is independently confirmed by the
`24TRIP-P25` A03-ledger regression this same pass (below): the ledger detector flags `Activate` as an added
symbol with no production caller, the exact "stub landed ahead of its consumer" shape it exists to catch.
So today the shipped default is still the lexical veto (`grounding.NewLexicalVeto`/the free `ChunkBacksClaim`
shim), and this gap cannot be reached until `wireVeto` (the packaging step `f38d013d3` names as remaining)
calls `Activate` at provisioning. **That is exactly why this is the right time to file it** — before, not
after, packaging wires the vulnerable path live.

**Threat-model fit, not a contrived scenario.** `activate.go`'s own comment names the defense as being
against *"a planted link reaching a substituted file"* — file-system substitution IS this mechanism's stated
threat model — and `docs/00` §1: *"It can be captured; that is a design input, not an edge case."* The
design doc (`docs/design/meaning-aware-veto.md`) itself records `onnxruntime-purego` as *"unstable"* during
U4 development, so a crash-triggered respawn is not a rare tail event on this stack. An attacker does not
even need to wait for a natural crash: the ctx-deadline kill path fires on any caller-side timeout, so an
attacker who can influence request size/latency can force a respawn on their own schedule immediately after
a substitution.

**Fix, as a property:** the client must re-verify each artifact's digest against its originally-pinned value
on EVERY respawn, not only at first construction — `Pinned` (or its digests) needs to be threaded through
`spawnLocked`, and a mismatch there must refuse exactly as `Activate` does today (leave the veto at its safe
default), never silently serve new content. This is `docs/00` §3's own "bounded self-healing... roll-back-to-
known-good, never repair-in-place" language, applied literally: a blind re-exec of "whatever is at this path
now" is repair-in-place, not roll-back-to-known-good.

## §2 — `24SEDEF-P1` (MED): the SE-custody "operator-facing warning" is a daemon log line

**Property claimed:** `services/seal/profile.go:62,71-73` doc comments — `ProfileStatus` "classifies a
profile's expiry for the **operator-facing warning**"; `ClassifyProfileExpiry` "is the ops signal that turns
a silent expired-profile brick into an **advance warning**." `docs/00-PRODUCT.md` §5 (hard rule): *"no
terminal, ever. Not in the recovery UI, not in an error message, not as a stack trace leaking through a
failure path."*

**MEASURED:** `grep -rn "ClassifyProfileExpiry\|ProvisioningProfileExpiry\|ProfileNearExpiry\|ProfileExpired
\|ProfileStatus" --include="*.go" --include="*.swift" .` excluding `_test.go` returns exactly one production
site: `cmd/scd/main.go:663-676`, and its entire action on `ProfileExpired`/`ProfileNearExpiry` is
`log.Printf(...)`. No wire/API field, no System-screen consumer — grepped every `.swift` file in
`superConductor/` for any of these symbols or a plausible synonym; nothing. On the shipped appliance
(SwiftUI shell talking to `scd` over the app wire, `scd` supervised by `superd`, no attached terminal per the
2026-07-27 vehicle decision) a daemon `log.Printf` is not something the product's own UI surfaces — it turns
a *totally* silent brick into a brick that is silent unless someone is independently tailing the daemon log,
which the shipped UI (L5.1-L5.6) does not provide.

**Why the gate doesn't catch it:** `gates/se-custody-default/g_seprof_expiry_test.go` (`G-SEPROF`) tests only
`ParseProfileExpiry`/`ClassifyProfileExpiry` in isolation — accurate about the two functions, silent about
whether the wiring around them fulfills the doc comment's "operator-facing" claim. This sits underneath
`REVIEW-r143`'s already-filed PROCESS finding on the same three commits (self-graded exam, no `CONTRACT.md`,
unqueued scope) but is a distinct CONTENT gap: `r143` explicitly did not check this ("the entitlement
self-check itself is empirically sound... even though the process... was not" — it did not similarly audit
`G-SEPROF`'s own claim). It would survive even a properly re-derived gate unless someone specifically asks
what "operator-facing" cashes out to.

**Severity note:** the custody-mode DECISION itself (`ChooseSECustody`, `custody.go`) is unaffected — it
still fails toward PBKDF2 on any signing-info read error, so the "never silent" custody-MODE property holds.
This finding is about diagnosability of an impending failure, not a bypassed boundary — hence MED, not HIGH.

## §3 — `24TRIP-P25` (HIGH): `just tripwire` is RED at HEAD, two regressions, neither tracked

Ran the full standing tripwire suite in the disposable `/tmp` copy, to completion, per §3's mandate
("checked EVERY pass, regardless of what was accepted"):

```
cd /tmp/sc-prover-171 && just tripwire
```

It FAILED — the first `just tripwire` failure since pass 170 (which completed clean at `df356ec3d`). Full
output saved; the failure isolates to the `antipattern` package, two independent tests:

1. **`TestA05_PythonZoning` FAILS.** `docs/design/export-nli-onnx.py` (added during U4) sits outside
   `ingestion/`/`sandbox`, the two zones `docs/05-REPO.md` §2 permits, per the gate's own message: *"THE CORE
   IS PYTHON-FREE and docs/01 §5.3 depends on it — a recovery path that needs a Python environment is a
   recovery path that fails when the environment is what broke."*
2. **`TestA03Ledger_TheStandingSetIsFrozen` FAILS.** `services/entail.Activate` is a new exported symbol
   with a test-only caller (confirmed: zero non-test references anywhere) and the frozen 14-entry
   `a03Ledger` was not updated with a recorded reason, exactly the shape the gate warns against: *"AN
   ADDITION HERE IS USUALLY NOT A NEW STUB — IT IS AN EXISTING SYMBOL WHOSE CALLER WAS REMOVED... If the
   addition is intended... add it to `a03Ledger`... WITH the reason in the REVIEW that does it."* The
   addition here IS intended (packaging hasn't wired `Activate` in yet, `f38d013d3`) but no REVIEW records
   that against the ledger itself.

Neither is tracked anywhere: `grep -c "export-nli-onnx" OPEN-FINDINGS.md BUILD-QUEUE.md` → 0/0; the A03
delta is unrecorded outside this pass. `REVIEW-r143` (same HEAD, immediately prior commit) ran a scoped
`sh scripts/mutants.sh --apply-all gates/se-custody-default` for its own process finding but not the full
`just tripwire`/`just gates` sweep across the whole 35-commit span — this pass's run is the first
whole-recipe execution since pass 170, pre-arc.

**The 5 named product-safety tripwires are unaffected — reconfirmed individually, by direct run, this pass:**

- `no-unauthenticated-file-read` — green within the recipe's deterministic block (line 10 of the log).
- `record-append-only` (surface + effect) — green within the recipe (lines 11-12).
- `seal-fails-closed` EPHEMERAL twins — green within the recipe (line 64); the persistent-SE POSITIVE
  round-trip stays `UNREACHABLE-PER-ROUND` as in every prior pass (needs the signed bundle).
- `sandbox-denies-network` (LIVE) — run directly, outside the failed recipe:
  `go test -tags 'gate livegate' -count=1 -run TestG12a_NetworkDeniedByEnforcement ./gates/L1.2/` →
  **PASS 0.09s**.
- `provenance-never-launders` — deterministic half green within the recipe (line 16); LIVE tier half run
  directly: `go test -tags 'gate livegate' -count=1 -run TestG13e ./gates/L1.3/` → **PASS 1.83s**.

Ninth consecutive pass both LIVE-labelled lines (`sandbox-denies-network`, `provenance-never-launders`)
hold by direct run despite their standing `unreachable-per-round` label — another `24META-P2` data point,
nothing re-filed.

**Fix, as a property:** (1) relocate or delete `docs/design/export-nli-onnx.py`, or extend
`docs/05-REPO.md` §2's zoning to a documented third exemption for one-off, non-shipping provisioning-artifact
scripts if that's the real intent — a reviewer scope call, not this role's; (2) record `services/entail/
Activate`'s ledger addition with its reason in a REVIEW, per the gate's own instruction, or treat its
production-caller absence as confirmation the entail arc is not "built" in the sense the design doc's BUILD
STATUS section currently claims, until `wireVeto` lands.

## Probe classes run this pass

(1) direct execution of a new, targeted seam probe (attestation-once vs. respawn-forever), built from the
shipped self-heal test's own established mechanism, not from the code under test's mental model. (2) full
tree-wide `just tripwire` run to completion (not attempted in the prior two passes' scope; last full
completion was pass 170, pre-arc). (3) each of the 5 named tripwires' LIVE-labelled halves re-run directly,
independent of the failed recipe, to separate "the recipe failed" from "a safety property regressed" —
these are not the same claim and conflating them would either under- or over-state this pass's finding.
(4) grep-based reachability tracing (`entail.Activate` production-caller census; `ClassifyProfileExpiry`
consumer census) rather than asserting reach from the code's shape alone. (5) §4b self-check: `docs/00`
re-read from the file before judging any unit; no drift found in my own working summary this pass.

**NOT RUN, gap named:** no injection probe against the (now entail-based) grounding veto for a **NINTH**
consecutive pass — the longest-standing gap in this role's own coverage, inherited unbroken across the
lexical-to-entailment redirect; no live model draw / end-to-end `/v1/ask` for either `24ENTAIL-P1` or
`24SEDEF-P1` (both probed at the `services/entail`/`services/seal` unit boundary, this pass's chosen level —
`24ENTAIL-P1` specifically because the production door doesn't exist yet to drive end-to-end); did not probe
`cmd/scd-entail`'s own native-onnxruntime crash surface with real model/lib artifacts (the probe's stand-in
helper is protocol-only, chosen because it isolates the digest-reverification question from model-serving
correctness, which U4's own on-box eval already covers); did not check whether `just gates` (as opposed to
`just tripwire`) is also broken by the same two regressions; tree-wide `just mutants`/`--apply-all` not run
(carried, `24GATE-P1`/`P2`); `24GROUND-P24` lexical-arc residual not re-measured (superseded by the redirect,
per `OPEN-FINDINGS.md`, not this pass's concern).

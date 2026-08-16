# AUDIT FINDINGS — PROVER PASS 175 (out-of-loop falsifier), 2026-08-16

At HEAD `c7f0909fd` (previous pass: 174 at `cd72e1c8d`).

## Gap since pass 174

4 commits: `dfaec188f` (Dave's operator ruling on `24ZERO-P4`, no prover action), `450b3410e` (pass 174's
own commit), `99fece950` (reviewer accepts `24ENTAIL-P2`/`G-DNW` — two certifying mutants), `f9ec87b26`
(doc-only: `24WIRE-P1` status consolidated to "SE custody is now the shipped default"), `c7f0909fd`
(doc-only: `docs/02` L1.2 sandbox row reconciled to match the already-resolved spike).

`api/grounding/support.go` (the file `24ENTAIL-P2`'s `denialGuard` lives in) is **byte-identical** to what
pass 174 measured end-to-end against the real on-box specialist — confirmed by `git diff cd72e1c8d..HEAD --
api/grounding/support.go` (empty). Pass 174's two measured bypass classes (attachment-shape near-paraphrases;
the cross-sentence structural gap) therefore stand unchanged; re-running the identical probe against
identical code would not be new measurement, so it was not repeated this pass. The reviewer's acceptance
(`REVIEW-r147`) explicitly defers marker-vocabulary/attachment-shape/paraphrase widening as out of `DNW-1`'s
frozen scope, not silently — consistent with pass 174's own framing, and `OPEN-FINDINGS.md`'s `24ENTAIL-P2`
row (unedited since pass 172) correctly remains OPEN.

## §1 — falsification of the unit newly ACCEPTED this gap: `24ENTAIL-P2` / `G-DNW`

**Independently reproduced the reviewer's mutant sweep in a fresh clone (`/tmp/scd-prover175`, disposable,
torn down after).** `sh scripts/mutants.sh --apply-all gates/grounding-veto-denial-wrapper`, foreground, to
completion:

```
g-dnw-disable-guard.sh: RED  (GREEN before the mutation)
g-dnw-marker-anywhere.sh: RED  (GREEN before the mutation)
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
```

Matches `REVIEW-r147`'s claim exactly. Tree clean after (`git status --short` empty). Both mutants are honest
narrow-direction probes (disable the call site; widen the attachment requirement to whole-sentence scan) —
neither claims to address, and neither does address, the two bypass classes pass 174 measured end-to-end.
**CLEARED: the reviewer's acceptance of `G-DNW` is not overstated relative to what it certifies.**

## §2 — `24WIRE-P2` (new): the entitlement self-check cannot run in the scenario it exists for

This is the substantive finding this pass. Full detail is in the `OPEN-FINDINGS.md` row (`24WIRE-P2`); this
section is the audit trail behind it.

**Why I looked here.** `f9ec87b26` updated `24WIRE-P1`'s ledger entry to declare SE-custody-as-default now
the shipped default, "closed-for-the-mechanism," with only bundle packaging remaining. That is a
security-relevant default-behavior claim landing the same day, resting on three commits
(`489f3fc83`/`59cccfe1e`/`39343bc05`) that, while chronologically older than pass 174's baseline (confirmed
via `git log --graph`, linear history, no merge — they predate even pass 172), had never been probed by this
role under §1's seam discipline: "where two functions are each correct, probe them together." Reading
`services/seal/entitlement_darwin.go` and `custody.go` together with their gates surfaced exactly that shape.

**The two gates, read together, have a hole neither owns.** `gates/se-custody-default/g_seent_...test.go`
(`G-SEENT`) calls `seal.ClaimsKeychainEntitlement()` from the unsigned `go test` binary and asserts it reads
`claims=false` — the negative path only; there is no fixture anywhere for the positive path.
`gates/se-custody-default/g_sedef_...test.go` (`G-SEDEF`) tests `seal.ChooseSECustody` as a pure function,
injecting `claimsEntitlement` as a literal `true`/`false` — it never calls the real
`ClaimsKeychainEntitlement`. So the actual composition wired in `cmd/scd/main.go:662-663` (real self-check
feeding the real decision) has never been exercised by any gate, in either direction.

**Measured, real hardware, this box.**

```
$ cat packaging/seent-probe/main.go   # throwaway, /tmp clone only, not committed
package main
import ("fmt"; "superconductor/services/seal")
func main() { claims, err := seal.ClaimsKeychainEntitlement(); fmt.Printf("claims=%v err=%v\n", claims, err) }

$ CGO_ENABLED=1 go build -o /tmp/seent-probe ./packaging/seent-probe

# Control 1 — unsigned (arm64 kernel refuses to exec an unsigned Mach-O; unrelated to entitlements)
$ codesign --remove-signature /tmp/seent-probe && /tmp/seent-probe; echo EXIT:$?
EXIT:137   (no output)

# Control 2 — signed, no entitlements: the self-check works fine
$ codesign --force --sign "Apple Development: dave@davehill.org (DUQ6HW6GK5)" /tmp/seent-probe
$ /tmp/seent-probe; echo EXIT:$?
claims=false err=<nil>
EXIT:0

# The named scenario — signed WITH keychain-access-groups, NO authorizing provisioning profile
# (a shipped bundle on an unprovisioned/mis-provisioned box — exactly what G-SEPROF is for)
$ cat > /tmp/seent-ent.plist <<ENT
<key>keychain-access-groups</key><array><string>AJSNGY33QQ.com.superconductor.app</string></array>
ENT
$ codesign --force --sign "Apple Development: dave@davehill.org (DUQ6HW6GK5)" \
    --entitlements /tmp/seent-ent.plist /tmp/seent-probe
$ /tmp/seent-probe; echo EXIT:$?
EXIT:137   (no output)
```

Reproduced twice, deterministic. **Zero output** on the third case means the process died before the Go
runtime printed anything — before `ClaimsKeychainEntitlement`'s own C call executed. Since the probe binary
never calls a keychain API (only `SecCodeCopySelf`/`SecCodeCopySigningInformation` on itself), a call-time
enforcement model would have let it run and print `claims=true`. It did not: this is launch-time (`exec`-time)
AMFI enforcement, unconditional on what the process's own code does.

**This directly contradicts the safety framing in the code itself**, though it does not contradict anything
that was measured before — it fills in a gap the existing comments left open. `entitlement_darwin.go:5-6`:
*"WITHOUT touching the keychain... no keychain access, so no SIGKILL."* True of the C function's own body;
false as a description of what protects the process, because the SIGKILL is triggered by the *code
signature's entitlement claim itself*, evaluated before that function — before any function — runs.
`seal_darwin.go:273-276` already documents the adjacent fact for `LoadOrCreatePersistentKey` ("the UNSAFE
case... is an AMFI SIGKILL that no Go error can catch... the caller must gate on being bundled, never
try/catch") — but nothing in the tree connects that warning back to asking whether `ClaimsKeychainEntitlement`
itself, offered as exactly that gate, can ever run in the scenario where it would matter. It cannot: a shipped
bundle's entitlement is baked into one code signature at build time, identical on every box: the thing that
varies per-box (a valid vs. missing/wrong provisioning profile) is resolved by the OS before any of `main`
runs, so no in-process self-check — however "safe" in isolation — gets a chance to observe or react to it.

**Reach.** `24WIRE-P1`'s own update says the only remaining residual is the signed `.app` bundle packaging.
The instant that lands, every field box's provisioning-profile validity is exactly the variable this
measurement shows kills the process silently — no daemon log (`G-SEPROF` cannot fire either, same reason),
no operator-visible diagnostic, on a `docs/00` §5 "no terminal, ever" appliance. This is a worse failure mode
than the silent-PBKDF2-downgrade the whole self-check mechanism was built to prevent.

**Not run / honest limit.** Could not test an *expired-but-present* provisioning profile specifically (no
Apple-issued profile on this box — `~/Library/MobileDevice/Provisioning Profiles/` is empty). I tested the
adjacent, simpler "no profile at all" case. `G-SEPROF`'s own commit message already names the expired-case
mechanism (SIGKILL vs. catchable error) as "uncertain" — this pass does not resolve that sub-case, only the
absent-profile one, and reports it as strong-but-not-conclusive evidence for the same answer, not a
certification. Did not check whether `superd`/launchd observes a repeatedly-SIGKILLed child and could itself
be the diagnostic layer (a mitigation at a different layer, not a rebuttal).

**Filed as `24WIRE-P2`, HIGH, companion to `24WIRE-P1`** (same relationship `24SEAL-P1` had to it) — see the
`OPEN-FINDINGS.md` row for the full write-up and the property-not-code fix shape.

## §3 — standing tripwire mandate

Deterministic block: `just tripwire` in the disposable clone, full green, no re-rot (all named tripwire lines
printed their own observed count; the two `NO RUNNABLE MUTANT — 24MUT-P3/P4` markers and the
`seal-persistent POSITIVE round-trip UNREACHABLE-PER-ROUND` note are unchanged from prior passes, not fresh).

Both LIVE tripwires re-run directly, outside the recipe, **thirteenth consecutive pass** both hold:
`TestG12a_NetworkDeniedByEnforcement` (sandbox-denies-network) PASS 0.09s; `TestG13e_MlxLabelledSwapStillRefused`
(provenance-never-launders, tier) PASS 1.87s (loadout absent on this clone/fresh box — DERIVED from the
resident `olmo3-instruct:7b` manifest, same as prior passes' note).

## §4b — light intent check

Re-read `docs/00-PRODUCT.md` §5 ("no terminal, ever... not as a stack trace leaking through a failure path")
and §1 (capture/field-appliance premise) fresh before writing §2 above — the finding traces directly to those
two lines, not to a chain through loop-introduced scaffolding. Both doc-only commits this gap (`f9ec87b26`,
`c7f0909fd`) are docs *catching up to* already-proven reality (SE custody's mechanism status; the L1.2 spike
resolution), the healthy direction pass 166's carry-up law names — not accretion of undocumented capability.
No drift candidate this pass.

## Probe classes run this pass

(1) ⭐⭐ independent reproduction of a reviewer's just-landed mutant-acceptance claim, fresh clone, foreground
to completion. (2) ⭐⭐ seam probe across two individually-gated units (`G-SEENT`'s self-check,
`G-SEDEF`'s decision function) — the composition neither gate exercises. (3) ⭐⭐ real-hardware execution
against the actual OS enforcement mechanism (codesign + exec), not a read of the code's own safety claims —
falsifying a doc-comment's stated property by measurement, `docs/06 §0`'s named highest-value class.
(4) full tree-wide `just tripwire` to completion. (5) both LIVE tripwires re-run directly, thirteenth
consecutive pass. (6) light §4b check against `docs/00`, no drift found.

**NOT RUN (gap visible, carried):** expired-but-present provisioning profile sub-case (§2, no profile
available on this box); `superd`/launchd-level observation of a SIGKILL'd child; marker-vocabulary coverage
beyond "false" for `G-DNW` (builder's own named hole, carried since `24ENTAIL-P2` acceptance); `cmd/scd-
entail`'s native-onnxruntime crash surface under malformed input (carried since 172); tree-wide `just gates`
(still not attempted); tree-wide `just mutants`/`--apply-all` (carried, `24GATE-P1`/`P2`).

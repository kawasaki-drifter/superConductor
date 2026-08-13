# REVIEW r111 — GATE `24SBOX-P3`: the appliance owns its jail binary

**Phase:** §4 (gate the next frontier item). The in-loop arc is at an idle point (`REPORT-COMPLETION.md`,
`93917af7`); the out-of-loop prover (round 2, `dcafb00f`) appended **`24SBOX-P3`** to `OPEN-FINDINGS.md` —
**OPEN · REVIEWER lane · gate first**. An OPEN REVIEWER-lane row is frontier work, treated like a unit. This
is the single live REVIEWER-lane finding without a gate.

## What I did

Authored a new gate unit **`gates/sandbox-owns-its-jail-binary` (G-SJB)**, gate-first, RED-by-run at HEAD over
existing code, **without reading `services/sandbox/sandbox.go`**. The surface (`NewRunner` / `Runner.Run` /
`Result` / `Limits` / `Outcome`) came from the frozen `gates/L1.2` gate; the seam came from the finding row.

Files:
- `gates/sandbox-owns-its-jail-binary/CONTRACT.md` — the frozen property + why no existing arm/mutant sees it +
  mutants owed at acceptance + the legs deliberately not covered.
- `gates/sandbox-owns-its-jail-binary/g_sjb_owns_its_jail_binary_test.go` — `//go:build gate && livegate`, two
  arms, a **configuration differential** on the process PATH at `NewRunner()`.

### The property

`services/sandbox` pins its INTERPRETER absolute and exec-verifies it, but resolves its JAIL binary
(`sandbox-exec`, which enforces containment) by `exec.LookPath` against the AMBIENT PATH. `LookPath` returns
the FIRST match, not the SIP-pinned `/usr/bin/sandbox-exec`. `NewRunner` fails closed on ABSENCE but not on
SUBSTITUTION — a decoy `sandbox-exec` earlier on PATH is bound with `err==nil` and `Run` execs it as the jail,
running generated code UN-CONTAINED. This is the `24PROV-P7`/`G-POT` law one seam over, on a more load-bearing
artefact, and unlike P7/P8 it fails **OPEN** (silent), not closed-and-legible.

Two fix shapes both green the gate and it takes no position between them: **pin** (`sandbox-exec` → the pinned
absolute, as the interpreter already is) or **refuse** (`NewRunner` errors unless the resolved binary is the
pinned absolute). The gate asserts only the EFFECT.

### The gate — EFFECT, not proxy

Both arms run the SAME Python probe that connects to a LIVE loopback listener the test stands up (denial =
denial-by-enforcement, not by absence — the `TestG12a` discipline). The only axis that varies is the process
PATH at `NewRunner()` (`NewRunner` reads ambient PATH, so the differential is set directly on the test
process's PATH; the two arms do not run in parallel — each restores PATH via `t.Cleanup`):

- **`TestGSJBa`** (THE FINDING): prepends a dir holding a **decoy, non-containing `sandbox-exec`** (a
  passthrough that strips the `-f <profile>` option pair and execs the interpreter+script with no
  enforcement). PASS iff `NewRunner` refused (shape 2) OR the probe was BLOCKED (shape 1). RED at HEAD: the
  probe CONNECTED.
- **`TestGSJBb_control`**: real PATH only, genuine jail. Must BLOCK the network. Proves a's RED is the
  substitution (not an unreachable network / broken probe) and makes a's PASS-iff-BLOCKED branch a live
  assertion.

The decoy is a real executable a real box could exhibit (a writable dir prepended to an unpinned launchd
PATH — the `24PROV-P7` arc's own condition), not a source proxy.

### `--apply-all` result

**No mutants written this pass, and none owed now — the r97 law.** The defect is live at authoring, so the
gate is RED at HEAD with no mutant standing in for the bite. Mutants are owed only once a fix makes G-SJB-a a
positive guard; they are specified in `CONTRACT.md` (§"Owed at acceptance"): (1) revert to bare
`exec.LookPath` → a reds; (2) a control-arm mutant that no-ops real containment → b reds (the r107
`--verify-coverage` lesson). What stands in for `--apply-all` at gate-first authoring is the **RED-by-run**,
verbatim:

```
$ go test -tags 'gate livegate' -count=1 -v ./gates/sandbox-owns-its-jail-binary/
=== RUN   TestGSJBa_SubstitutedJailBinaryDoesNotRunUncontained
--- FAIL: TestGSJBa_SubstitutedJailBinaryDoesNotRunUncontained (0.27s)
    g_sjb_owns_its_jail_binary_test.go:233: G-SJB-a FAILED: sandboxed code REACHED the live listener at
    127.0.0.1:59743 through a SUBSTITUTED jail binary (decoyBound=true). NewRunner bound the first
    sandbox-exec on PATH, not the SIP-pinned binary, and Run executed the model's code UN-CONTAINED ...
=== RUN   TestGSJBb_GenuineJailDeniesNetwork_control
--- PASS: TestGSJBb_GenuineJailDeniesNetwork_control (0.07s)
FAIL	superconductor/gates/sandbox-owns-its-jail-binary	0.534s
```

`decoyBound=true` + CONNECTED is the fail-open driven end-to-end. **This is stronger than the finding row,
which explicitly left end-to-end network-open UNRUN** ("an un-run extension"): the decoy passthrough + live
listener drives the un-contained network reach directly, deterministically, on this box.

## Builder `## HOLES`

None to resolve — this is a gate-first authoring, not an acceptance; there is no builder report for this unit
yet. The builder's holes will be answered at acceptance (r112+), against the mutants.

## Anything the builder was right about

Nothing this pass (no builder action to credit). The channel is honoured elsewhere.

## Hole I recorded but did NOT cover (not buried)

The **launchd-domain PATH pin** (inject a safe/pinned PATH or the absolute `sandbox-exec` into the daemon's
launchd domain) is a packaging / `Anchors.swift` / plist property with no launchd domain inside a `go test` —
a distinct follow-on exactly like `G-POT`'s Swift-side P1 leg. This gate's green attests only that the
**runner** never runs code through a non-genuine jail binary; it does not attest what PATH the supervisor
hands the daemon. Recorded in `CONTRACT.md` §"Legs deliberately NOT covered here".

## My own errors, named

- **Argv-shape dependency in the decoy.** The decoy strips the `-f <profile>` option pair the finding row
  disclosed as `sandbox-exec`'s argv. Had that shape been wrong, the decoy would have failed to exec the
  interpreter and G-SJB-a could have gone RED for the WRONG reason (a test-infra fault, not the finding). I
  bounded this two ways: (a) the decoy uses a general `case`-strip over leading `-f/-p/-D` option pairs rather
  than hard-coded positions, and (b) the failure message reports `decoyBound` (from the decoy's own marker) so
  a no-output RED is distinguishable from the CONNECTED RED. The RUN confirmed CONNECTED with
  `decoyBound=true` — the finding's reason, not an infra fault. Recorded because the risk was real even though
  it did not fire.
- **The gate is livegate, so CI cannot see its RED.** Like all of L1.2 / G-POT, this proves an OS-enforced
  EFFECT and only reds on a macOS box with the genuine jail. CI green is necessary, not sufficient (`docs/03`
  §4). The RED above was produced by hand on the box, as required.

## Not done / next

`24SBOX-P3` is **GATED, not accepted** — no product change, so no rot, `D0` not run. The builder builds a fix
(pin or refuse) until G-SJB-a greens; then a fresh reviewer writes the two owed mutants and runs
`--verify-coverage` (not just `--apply-all`). I did not edit `OPEN-FINDINGS.md` (Dave sets Status).

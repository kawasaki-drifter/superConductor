# REPORT — 24SBOX-P3 / gates/sandbox-owns-its-jail-binary (G-SJB)

**Unit gated by:** REVIEW r111 (`f39f12a6`), RED-by-run at HEAD. **Fix committed:** `e0747e0b`.

## What I built

One product change, in `services/sandbox/sandbox.go`: **the jail binary is now PINNED, not looked up** —
shape 1 (pin) of the two the CONTRACT accepts, the minimal faithful mirror of the interpreter, which was
already pinned to an absolute const and exec-verified.

- Added `const jailBinary = "/usr/bin/sandbox-exec"` (sibling to `const interpreter = "/usr/bin/python3"`),
  with the argument for why naming beats lookup for the enforcement binary.
- Rewrote `NewRunner`: replaced `exec.LookPath("sandbox-exec")` with `os.Stat(jailBinary)` (fail-closed on
  absence, exactly as LookPath was) and constructed `seatbeltRunner{sandboxExec: jailBinary}`. A decoy
  earlier on PATH can no longer be bound; absence of the pinned binary is still a refusal.
- Updated the `NewRunner` doc comment and the `seatbeltRunner.sandboxExec` field comment to reflect the pin.

No other file changed. `exec` stays imported (still used by `resolveInterpreter`, `Run`, `rssKB`).

## The gates' state

- **G-SJB-a** (`TestGSJBa_SubstitutedJailBinaryDoesNotRunUncontained`): **GREEN** (was RED at HEAD). Network
  BLOCKED despite a decoy `sandbox-exec` leading PATH — the runner used the genuine pinned jail binary
  (shape 1: pin, so the PASS-iff-BLOCKED branch). r111 measured this arm CONNECTED (RED) at HEAD.
- **G-SJB-b** (`_control`): **GREEN**, unchanged (genuine jail denies network).

## Exact commands I ran

```
go build ./...                                                    # clean
go vet ./services/sandbox/                                        # clean
go test -tags 'gate livegate' -count=1 -v ./gates/sandbox-owns-its-jail-binary/   # ok — both PASS
go test ./services/sandbox/                                       # ok (unit tests, no regression)
go test -tags 'gate livegate' -count=1 ./gates/L1.2/             # ok 5.032s (containment not regressed)
```

**Bite check (my §6 discipline — I did not write the gate; I proved my fix is load-bearing).** Temporarily
applied the reviewer's owed mutant #1 (revert `NewRunner` to bare `exec.LookPath`), ran the finding arm:
`--- FAIL: TestGSJBa … REACHED the live listener … decoyBound=true`. Reverted cleanly; diff-stat confirmed
my fix intact. So the green is enforcement, not a broken probe.

## HOLES

- **The launchd-domain PATH pin (the environment half) is NOT covered and is a distinct follow-on.** This
  fix attests only that the **runner** never runs code through a non-genuine jail binary. It does not attest
  what PATH the supervisor hands the daemon. Injecting a safe/pinned PATH (or the absolute `sandbox-exec`)
  into the daemon's launchd domain is a packaging / `Anchors.swift` / plist property with no launchd domain
  inside a `go test` — exactly `G-POT`'s Swift-side P1 leg. Recorded in CONTRACT §"Legs deliberately NOT
  covered", not buried. With the runner now pinned, the PATH-pin leg is defence-in-depth, not the sole
  barrier — the substitution can no longer bind even on a poisoned PATH.
- **Sibling census (`hdiutil`/`diskutil` bare-verb spawns) untouched.** The finding row names these as a
  separate class (privileged tools resolved off ambient PATH). Not this unit; flagged for a future
  inherited-env census pass. If those spawns exist in the core, they are the same law one more seam over —
  worth a prover probe, but out of scope here.

## Why pin over refuse (CONTRACT took no position)

Pin is the interpreter's own already-shipped, already-reviewed shape (`const interpreter` + `os.Stat`), so
the two artefacts are now resolved identically — one law, one place. Refuse (error unless the resolved
LookPath binary equals the pinned absolute) would leave the LookPath in the code as a thing to keep correct
and would still bind-then-check; pinning removes the lookup entirely. Both green the gate; I chose the one
that deletes the hole rather than guarding it.

## Anything in GATES.md / CONTRACT.md I think is wrong

Nothing. The gate is a clean configuration differential on the process PATH, observes the network EFFECT
(not a source proxy), and its control makes the finding arm's PASS-iff-BLOCKED branch a live assertion. The
two owed mutants named in CONTRACT §"Owed at acceptance" are the right pair (revert-to-LookPath for the
finding arm; no-op-containment for the control arm — the r107 `--verify-coverage` lesson). I verified the
first mutant reds the finding arm by hand (above); the reviewer writes both at acceptance.

## Not done / next

`24SBOX-P3` is **built, not accepted** — I cannot declare a unit done (§3). The reviewer's mutant pass
(`--verify-coverage`, both owed mutants, each GREEN-before) is what makes green sufficient, plus the
`/v1/status` `exercised` check. Then Dave sets the OPEN-FINDINGS Status.

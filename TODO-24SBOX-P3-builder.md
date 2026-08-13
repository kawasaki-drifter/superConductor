# TODO — 24SBOX-P3 / gates/sandbox-owns-its-jail-binary (G-SJB)

Gated RED-by-run at HEAD by REVIEW r111 (`f39f12a6`). Builder builds a fix until G-SJB-a greens;
G-SJB-b (control) stays green. No mutants owed at build (r97 law); reviewer writes them at acceptance.

## The seam
`services/sandbox/sandbox.go:113` — `NewRunner` pins the INTERPRETER (`const interpreter = "/usr/bin/python3"`,
os.Stat-verified + resolveInterpreter) but resolves the JAIL binary by `exec.LookPath("sandbox-exec")` off the
AMBIENT PATH. LookPath returns the FIRST match → a decoy earlier on PATH is bound with err==nil and `Run` execs
it as the jail → generated code runs UN-CONTAINED (fail-OPEN). `NewRunner` fails closed on ABSENCE, not on
SUBSTITUTION.

## The fix — shape 1 (PIN), mirroring the interpreter
The contract accepts either pin or refuse; pin is the interpreter's own already-shipped shape and the minimal
faithful mirror. Add `const jailBinary = "/usr/bin/sandbox-exec"` (SIP-pinned absolute), replace the LookPath
with an `os.Stat(jailBinary)` fail-closed-on-absence check, and construct `seatbeltRunner{sandboxExec: jailBinary}`.
No decoy earlier on PATH can be bound; absence is still a refusal (fail-closed preserved).

## Steps
1. [x] Plan (this file).
2. [x] Add `jailBinary` const + comment sibling to `interpreter`.
3. [x] Rewrite `NewRunner` to pin+Stat the jail binary; update its doc comment.
4. [x] Update the `seatbeltRunner.sandboxExec` field comment (pinned, not resolved).
5. [x] `go build ./...` + `go vet ./services/sandbox/` — clean.
6. [x] Gate GREEN on the box: G-SJB-a PASS (network BLOCKED despite decoy — genuine pinned binary used),
   G-SJB-b PASS. `go test -tags 'gate livegate' ./gates/sandbox-owns-its-jail-binary/` → ok.
7. [x] Bite check: applied reviewer owed-mutant #1 (revert to LookPath) → G-SJB-a RED (decoyBound=true,
   CONNECTED); reverted cleanly. No regression: `services/sandbox` unit tests + `gates/L1.2` livegate green.
8. [ ] Commit at green; write REPORT.

## HOLES
- The launchd-domain PATH pin (Swift/plist/Anchors.swift half) is the environment leg — out of scope for the
  Go gate, recorded in CONTRACT §"Legs deliberately NOT covered". A fix at the runner (this) attests only that
  the runner never runs code through a non-genuine jail; it does not attest what PATH the supervisor hands the
  daemon. Not this unit.
- Sibling census (`hdiutil`/`diskutil` bare-verb spawns resolved off ambient PATH) is a separate class per the
  finding row — not this unit.

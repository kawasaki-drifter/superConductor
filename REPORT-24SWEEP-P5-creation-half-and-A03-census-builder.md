# REPORT — builder pass after r115: no gated unit; two coupled hand-backs to the reviewer

**No unit was built this pass, and that is the correct outcome — there is no RED gate waiting for a build.**
`REVIEW-r115` was an ACCEPTANCE (`24SWEEP-P4`/`G-KOT` done, `24SWEEP-P5` sweep half closed). The only
builder-lane item on the frontier is the creation-half observable seam r115 filed, and it turns out to be
**reviewer-coupled, not pure builder-lane** — the reviewer's BUILDER-lane note missed a coupling I measured.
Along the way I found **a gate that is RED at HEAD on a false positive**. Both are hand-backs; I changed no
product code and left the tree clean.

## Orientation done

- Branch `main`, tree clean.
- Read: `REVIEW-r115`, the frontier note (sweep half of `24SWEEP-P5` CLOSED, creation half filed BUILDER-lane;
  pass-40 `24SWEEP-P4` liveness row is REVIEWER-lane, distinct), `BUILD-QUEUE.md` (loop retired to
  scheduled-only; QUEUED items are Track-B attended/human-led, not for the unmanned builder), and
  `OPEN-FINDINGS.md` rows `24SWEEP-P4`/`24SWEEP-P5`.
- **No un-built unit has a fresh RED gate.** r115 gated nothing new for the builder. Per `PROMPT-BUILD.md` §2,
  the correct action when no unit is gated is to stop and say so. I did not start an ungated unit.

## Hand-back 1 (the one I went looking for) — the creation-half seam cannot be landed builder-only

`REVIEW-r115` filed this as BUILDER-lane:

> add an exported test seam that runs the RAM-scratch creation under the *current* process PATH and reports
> whether the working DB landed on a `ram://`-backed device (or expose `scratchIsRAMBacked`) … With that seam
> a fresh reviewer can gate the creation half's four pins.

Two things make it **not** a pure builder-lane item:

### (a) A new exported test seam moves the FROZEN A03 ledger, which is a gate file I cannot edit — MEASURED

I designed the genuine observable (below) and dropped it in as `services/knowledge/ramverify_testseam.go`,
then ran the antipattern gates:

```
$ go test -tags gate -run 'TestA03Ledger_TheStandingSetIsFrozen|TestA03_NoTestOnlyExports' ./gates/antipattern/
--- FAIL: TestA03_NoTestOnlyExports
    A03 FAILED — 16 exported symbol(s) with no production caller:
      services/knowledge/ramverify_testseam.go:18 CreateRAMScratchUnderCurrentPATHForTest
--- FAIL: TestA03Ledger_TheStandingSetIsFrozen
    ADDED
      services/knowledge/CreateRAMScratchUnderCurrentPATHForTest
    The ledger went from 14 to 16.
```

`gates/antipattern/g_a03_ledger_test.go` is `//go:build gate` — a gate, so **the builder may not edit it in
its entirety** (`PROMPT-BUILD.md` §3). The ledger itself instructs that an intended addition is recorded
"in `a03Ledger` in this file WITH the reason **in the REVIEW that does it**" — i.e. the ledger update is the
reviewer's act, in a gate file, at the gating pass. So the seam-add (builder, product code) and the
ledger-update (reviewer, gate file) are one coupled action. The builder cannot land the seam alone without
leaving `gates/antipattern` RED, which it cannot fix — a red gate is a hard stop, not a thing to commit over.

I removed the file; the tree is clean again.

### (b) Building the seam ahead of its gate inverts gate-first discipline

There is no creation-half gate yet (the reviewer authors gates first). The reviewer explicitly can't author it
until the seam exists — the chicken-and-egg r115 documented. Resolving it by having the builder ship the seam
first is the exact inversion `PROMPT-BUILD.md` §2 warns against ("a unit you build before its gate exists is a
unit whose gate learns its shape"). The reviewer authoring the gate against a seam *I* designed is that shape.

**Recommended flow (reviewer + builder, coordinated in one pass):** the reviewer authors the creation-half
gate AND, in the same review, (1) tells the builder the seam CONTRACT to implement and (2) adds the seam's
symbol to `a03Ledger` with the reason. The builder lands the seam to that contract. This keeps gate-first
intact (the reviewer fixes the observable's *contract*, black-box, before the impl) and keeps `gates/antipattern`
green. It is the `docs/04 #11/#12` "symbol landed ahead of its consumer as a recorded governance decision"
path the ledger already anticipates.

### The observable must be GENUINE — `scratchIsRAMBacked` as-is would enable only a VACUOUS gate

r115 offered "or expose `scratchIsRAMBacked`" as an alternative. **Do not take that one.** `scratchIsRAMBacked`
is `strings.HasPrefix(dir, "/Volumes/sc-")` (darwin) — and `newRAMScratch` ALWAYS returns
`/Volumes/sc-<mission>-<hex>` by construction (`ramscratch_darwin.go:54`). So the prefix test is **true no
matter what created the dir**, including a decoy `hdiutil`/`diskutil` that landed nothing RAM-backed there. A
gate built on it would be the `23STORE-F4` "gate mints its own agreeing inputs" antipattern — green while
testing nothing.

The seam I built for the measurement verifies backing INDEPENDENTLY with the genuine pinned tool, so the decoy
can fool the CREATION but not the CHECK. It's ready for the reviewer to adopt as the seam contract (verbatim):

```go
//go:build darwin
package knowledge

// CreateRAMScratchUnderCurrentPATHForTest creates a mission RAM scratch through the SAME product path a
// mission uses (newRAMScratch), under whatever PATH the caller set, then INDEPENDENTLY verifies with the
// genuine SIP-pinned tool (ramBackedDevices) that the dir is a mount point of a real ram:// image.
func CreateRAMScratchUnderCurrentPATHForTest(t *testing.T, missionID string) (dir string, ramBacked bool, err error) {
	t.Helper()
	d, cleanup, cerr := newRAMScratch(missionID, 32)
	if cerr != nil {
		return "", false, cerr // fail-closed: the SAFE outcome the pin also produces
	}
	t.Cleanup(func() { if _, e := os.Stat(d); e == nil { _ = cleanup() } })
	imgs, verr := ramBackedDevices()
	if verr != nil {
		return d, false, fmt.Errorf("verify ram-backing of %s: %w", d, verr)
	}
	for _, im := range imgs {
		if im.mountPoint == d {
			return d, true, nil
		}
	}
	return d, false, nil
}
```

Gate arm logic it supports: creation-under-decoy-PATH must return `ramBacked==true` (pin holds) OR `err!=nil`
(fail-closed); the DEFEAT is `ramBacked==false && err==nil` (a decoy landed a non-RAM dir silently). At HEAD
(pins absolute) → `ramBacked==true`. Certifying mutant = revert a creation-half pin (`ramscratch_darwin.go`
`hdiutil attach` / `diskutil erasevolume`) to bare name → decoy binds → `ramBacked==false, err==nil` → RED.
Note: `//go:build darwin`; a `!darwin` counterpart is needed to mirror the untagged `scratch_testseam.go`
compile story (its verify would use the `/dev/shm` discriminator).

## Hand-back 2 (found while measuring #1, and the bigger one) — a gate is RED at HEAD on a FALSE POSITIVE

On a **clean HEAD tree** (my seam removed), `TestA03Ledger_TheStandingSetIsFrozen` is RED by itself:

```
$ git status --short            # clean
$ go test -tags gate -run 'TestA03Ledger_TheStandingSetIsFrozen' ./gates/antipattern/
--- FAIL: TestA03Ledger_TheStandingSetIsFrozen
    ADDED
      ./ExtractIngestor   (embedded_ingestor.go:37 ExtractIngestor)
    The ledger went from 14 to 15.
```

`ExtractIngestor` (root `package superconductor`, the `go:embed` ingestion seam built for `24PROV-P6`) is
flagged as a new zero-production-caller export. **It is not.** It has a real production caller:

- `cmd/scd/ingestor_bundle.go:24` — `package main`, non-test — `superconductor.ExtractIngestor(dir)`
- called by `extractBundledIngestor()`, called by `cmd/scd/provision_ingest.go:91` — the live provision path.

**Root cause — a census blind spot in `a03DeadSet` (`gates/antipattern/antipattern_test.go`):**

```go
const modPrefix = "superconductor/"                 // line 88 — trailing slash
...
if !strings.HasPrefix(p, modPrefix) { continue }    // line 127 — drops the import
targetDir := strings.TrimPrefix(p, modPrefix)       // line 130
```

The module path IS `superconductor` (see `go.mod`), so the ROOT package's import path is exactly
`"superconductor"` — **no trailing slash**. It fails `HasPrefix(p, "superconductor/")` at line 127 and is
dropped, so NO call to ANY root-package export is ever credited. `ExtractIngestor` is currently the only
exported func in the root package, so it is the first symbol to expose the bug; every future root-package
export inherits it. (Second latent layer even if line 127 were relaxed: root funcs are keyed by dir `"."`,
while the import path `"superconductor"` would `TrimPrefix` to `"superconductor"`, not `"."` — the
importpath→dir map needs the root special-cased to `"."` too.)

**This has been RED since `24PROV-P6` landed the root package (~2026-08-13, `5b1f5a4e`)** — the membership
gate whose entire job is to surface "a new zero-caller export" fired on a false positive and has sat red
through r106–r115. It is exactly the failure mode the gate's own docstring flags ("AN ADDITION HERE IS USUALLY
NOT A NEW STUB — find what stopped calling it"): I looked, and nothing stopped calling it — the census can't
see the caller.

**This is a GATE bug. I did not touch it** (`PROMPT-BUILD.md` §3: "If a gate is wrong: say so with the
argument, in your report, and stop. Do not route around it"). Remediation is REVIEWER-lane:

1. In `a03DeadSet`, credit callers of root-package (`superconductor`) exports: treat import path
   `p == "superconductor"` as `targetDir == "."`, and `p` with prefix `"superconductor/"` as
   `TrimPrefix(p, "superconductor/")` (the current behaviour). Both the drop at line 127 and the dir keying
   need the module-root case.
2. After the census fix, `ExtractIngestor` is correctly credited and drops out → the standing set returns to
   the frozen 14 and `TestA03Ledger_TheStandingSetIsFrozen` goes GREEN. No `a03Ledger` edit is needed for it
   (it has a caller; it was never a real ledger member).
3. Worth a covering mutant so the blind spot can't come back: a root-package export WITH a production caller
   must NOT appear in `a03DeadSet` (revert the census fix → this reds).

## Commands I ran

```
git symbolic-ref --short HEAD            # main
go build ./services/knowledge/           # clean
go test -tags gate -run 'TestA03Ledger_TheStandingSetIsFrozen|TestA03_NoTestOnlyExports' ./gates/antipattern/
  # with the trial seam present: both RED (16; ADDED CreateRAMScratchUnderCurrentPATHForTest)
  # clean HEAD (seam removed):  membership gate RED (15; ADDED ./ExtractIngestor) — the false positive
git status --short                       # clean after removing the trial file
```

## HOLES

1. **The creation-half of `24SWEEP-P5` is blocked on a coordinated reviewer+builder pass**, not on builder
   work alone — because the enabling seam necessarily moves the frozen A03 ledger (a gate file). It cannot
   advance in an unmanned builder-only step. Filed as Hand-back 1.
2. **`gates/antipattern` `TestA03Ledger_TheStandingSetIsFrozen` is RED at HEAD on a false positive**
   (`ExtractIngestor`, root-package census blind spot). A live broken gate. Filed as Hand-back 2. If the
   tripwire/exam suite treats this membership gate as expected-green, that red has been masking real
   ledger movement for the whole `24PROV-P6…24SWEEP` arc — the very signal r60 built it to carry.
3. **`scratchIsRAMBacked` is a name-prefix proxy, vacuous as a gate observable.** Recorded so a future
   reviewer does not adopt r115's "or expose `scratchIsRAMBacked`" alternative and ship a green-testing-nothing
   gate. The genuine observable (verify via `ramBackedDevices`) is in Hand-back 1.
4. **No `/v1/status` `exercised` entry applies** — nothing new was wired; this pass changed no product code.

## Anything in GATES.md / CONTRACT.md I think is wrong

- Not GATES/CONTRACT, but the **`a03DeadSet` census** (`gates/antipattern/antipattern_test.go`) is wrong for
  root-package (`superconductor`) exports — Hand-back 2, with the exact lines and fix. Handed back, not routed
  around.

## Stop

No gated unit; two precise hand-backs to the reviewer; product code and gates untouched; tree clean. The
reviewer's next pass should (a) fix the A03 census + re-green the membership gate, and (b) if it wants the
creation half gated, author that gate and land the seam + its ledger entry together per the recommended flow.

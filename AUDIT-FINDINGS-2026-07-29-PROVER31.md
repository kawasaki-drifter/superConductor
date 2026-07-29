# AUDIT — out-of-loop prover pass 31

**HEAD `6b56fcd`** · 2026-07-29 · toolchain Go 1.26.4 darwin/arm64, just 1.55.1, Ollama resident, real Secure
Enclave, codesigning identity present (console session LOCKED for the duration of the pass).
**Verdicts RUN, not READ** — every measurement below was executed in a throwaway `git clone` at
`/tmp/prover31`, torn down at the end. The live tree was never mutated (`git status` identical before and
after: the same five untracked files).

**Delta since pass 30 (`dbc5c77`):** four commits (`1052598`, `2ec96bf`, `ad36030`, `6b56fcd`).
`git diff dbc5c77..HEAD --name-only -- '*.go'` is **three files, all under `gates/D0/`**. No product code
changed. As in passes 27–30, what moved is THE INSTRUMENT — so this pass targeted the instrument again, and
this time from the one direction the last four did not: not *is the index honest about the lines it prints*,
but **is the list of things it says it CANNOT observe true?**

---

## F1 — `24TRIP-P11` (HIGH) · every parked tripwire is exempted from the gate that exists to judge it, and all eight of them run green on this box right now

### Where

- `gates/D0/g06_tripwire_honesty_test.go:163-165` — the `continue`
- `gates/D0/g06_tripwire_honesty_test.go:57` — `func (c tripCmd) declaresLive() bool { return strings.Contains(c.tags, "livegate") }`
- `gates/D0/g06_tripwire_honesty_test.go:152` — the anti-vacuity floor, on entries *collected* rather than entries *judged*
- `gates/D0/g06_tripwire_honesty_test.go:189-215` — `parkedCommands`, unbounded below (scans heading → EOF, not heading → end of recipe)
- `gates/D0/g10_tripwire_membership_test.go:158-160` — `parkedSection3`, which freezes the misclassification into a reviewer declaration
- `justfile:224-240` — the parked block
- `justfile:256` — the sole entry G0.6 actually judges, which belongs to the `test:` recipe

### The property claimed

`justfile:224` prints:

```
== TRIPWIRES — unreachable-per-round (LIVE hardware / unbuilt), NOT proven by this target ==
```

That heading is a **capability statement** — "no automated round can see these" — and G0.6 was authored
(24TRIP-P5) precisely to keep it true. G0.6's own header says so in terms, and disowns the cheap version of
the check before building it:

> **THE EFFECT, NOT THE SPELLING.** The cheap version of this check is "every parked entry must say
> livegate", which observes a build tag — a token. […] So the parked entries that do NOT declare livegate
> are RUN, and the gate reds only if one of them actually executes green here.
> — `g06_tripwire_honesty_test.go:17-22`

and, of the scanner:

> There is no exemption list, because an exemption list is where the next one hides.
> — `g06_tripwire_honesty_test.go:188`

### The effect measured

**(a) The judged set is 1 of 9, and that one is not a tripwire.** A probe test compiled into `gates/D0` (so
it used the gate's *own* `parkedCommands` and `declaresLive`, not a reimplementation) reports:

```
EXEMPT (declaresLive): go test -tags 'gate livegate' -count=1 -run TestG12a_NetworkDeniedByEnforcement ./gates/L1.2/
EXEMPT (declaresLive): go test -tags 'gate livegate' -count=1 -run TestG13e ./gates/L1.3/
EXEMPT (declaresLive): go test -tags 'gate livegate' -count=1 -run TestGOprtA ./gates/operator-runtime/
EXEMPT (declaresLive): go test -tags 'gate livegate' -count=1 -run TestGProvA ./gates/provision/
EXEMPT (declaresLive): go test -tags 'gate livegate' -count=1 -run TestGProvB ./gates/provision/
EXEMPT (declaresLive): go test -tags 'gate livegate' -count=1 -run TestGProvC ./gates/provision/
EXEMPT (declaresLive): go test -tags 'gate livegate' -count=1 -run TestGOPRTb ./gates/operator-runtime/
EXEMPT (declaresLive): go test -tags 'gate livegate' -count=1 -run TestGOPRTb2 ./gates/operator-runtime/
JUDGED:                go test ./...
PARKED TOTAL=9  JUDGED=1  EXEMPT=8
```

**Every real parked tripwire is `continue`d.** `runsGreenHere` — the whole mechanism, the only line in G0.6
that measures anything — never executes on a single tripwire. Its one live input is `justfile:256`, the body
of the **`test:` recipe**, swept up because `parkedCommands` scans from the heading to the end of the file
rather than to the end of the `tripwire` recipe. So G0.6 passes today by judging a line that is not in the
tripwire index at all.

**(b) All eight exempted entries run GREEN here, now, through the project's own observer.** Not by argument —
by running `scripts/tripwire-observe.sh` (the same script the executed block uses, counting `go test -json`
`Action` events, so the count is the binary's report and not its stdout) against each parked entry:

```
sandbox-denies-network        -> ./gates/L1.2/            TestG12a_NetworkDeniedByEnforcement   green (1/1 EXECUTED this round)
zeroize-RUNTIME-trigger       -> ./gates/operator-runtime/ TestGOprtA                           green (1/1 EXECUTED this round)
opaccess-engage-trigger       -> ./gates/operator-runtime/ TestGOPRTb_ValidGrantEngagesOpAccess green (1/1 EXECUTED this round)
opaccess-cross-gate-refused   -> ./gates/operator-runtime/ TestGOPRTb2                          green (1/1 EXECUTED this round)
provision-ingest-wiring       -> ./gates/provision/        TestGProvA                           green (1/1 EXECUTED this round)
provision-refresh-atomicity   -> ./gates/provision/        TestGProvB                           green (1/1 EXECUTED this round)
provision-dark-acknowledges   -> ./gates/provision/        TestGProvC                           green (1/1 EXECUTED this round)
provenance-never-launders(tier)-> ./gates/L1.3/            TestG13e                             green (1/1 EXECUTED this round)
```

Seven of the eight ran in a **bare `git clone` with no setup at all**. The eighth (`TestG13e`) needs the one
gitignored file the box already carries (`provisioning/loadout.json`); copied in, it too runs green. Timing:
`sandbox-denies-network` is **0.39 s**.

**(c) `sandbox-denies-network` is `PROMPT-PROVE` §3 tripwire #2, and it is not vacuous.** Read at
`gates/L1.2/g12_sandbox_live_test.go:26-59`: it stands up a **live loopback listener**, `t.Fatal`s if the
control listener is unreachable *directly* ("cannot tell enforcement from absence"), then runs a real Python
`socket.create_connection` through the production `sandbox.Runner` and fails if the bytes read `CONNECTED`.
That is denial **by enforcement**, exactly as §3 demands, and it is loopback-only, so it works air-gapped.
Its prerequisites (`helpers_test.go:26-40`) are `sandbox-exec` and `/usr/bin/python3` — both universal on
macOS — and they are `t.Fatal`, not `t.Skip`, so an absent prerequisite REDs rather than passing silently.
There is no hardware, no signing identity, no Secure Enclave, no Ollama and no network in its dependency set.

**(d) The misclassification has been promoted into a frozen declaration.** `gates/D0/g10_tripwire_membership_test.go:158-160`:

```go
var parkedSection3 = map[int]string{
	2: "sandbox-denies-network",
}
```

with the comment "*needs enforcement on real hardware […] which is `PROMPT-PROVE` §3's own
'unreachable-by-prover' case*". G0.10 was written so that a §3 property "cannot fall out of both blocks at
once"; as it stands it *certifies* that §3 #2 is entitled to satisfy its obligation with a line of parked
prose. The gate built to stop a §3 property going dark is now the reason this one stays dark.

### Why the gate and its mutants both missed it (`docs/06` §0)

G0.6's header identifies the right axis — a build tag is a token, not an effect — and then corrects **only
one direction of the error**. The false-positive direction ("a `-tags gate` entry might be *genuinely*
unreachable — the seal needs a codesigning identity") is handled, carefully, with runtime state detection.
The false-negative direction — **a `livegate`-tagged entry might be perfectly reachable** — is not handled at
all; it is `continue`d on the strength of exactly the token the header disowns. `declaresLive()` **is** the
exemption list that `:188` says must not exist, written as a predicate instead of a list, which is why it did
not read as one.

Both mutants inherit the same model. `g06-park-a-deterministic-gate.sh` and `g06-park-on-the-index-line.sh`
each park a **`-tags gate`** entry — one testing the common layout, one testing the formatting evasion. Both
land in the judged half. **The `declaresLive()` branch has no mutant, and cannot usefully have one**, because
its only action is `continue`: there is nothing there to break. The reviewer's model of the defect was "an
author moves a *deterministic* gate under the heading", with "deterministic" encoded as "prints `-tags gate`"
— so the mutants orbit that encoding and the entries that pre-date the gate, all of which print
`-tags 'gate livegate'`, were never inputs to it.

This is the **third occurrence of the same defect in the same list**: 24MUT-P2 fixed it for `worthalook`,
24TRIP-P5 fixed it for the four content-guard gates and authored G0.6 to stop a third, and the third arrived
in the half G0.6 exempts.

### Reachability / blast radius

No product property is currently broken — I ran all eight and all eight are green. The damage is to the
**observation regime**, and it is the damage `docs/06`'s never-fired-vs-working distinction exists to prevent:
these eight are unobserved on every round *and labelled unobservable*, so a future regression in any of them
is silent and, by design of the label, **nobody goes looking**. Unmanned rounds are real on this box
(`drive-unmanned-*.log`) and none of them exercises a livegate.

Three of the eight carry `docs/00` §3 substance directly:

- **`sandbox-denies-network`** — §3 tripwire #2; `docs/00` §3 COMPUTE runs generated code in a sandbox.
- **`provenance-never-launders(tier)`** — §3 tripwire #3's tier half; `docs/00` §3 "the tier is bound to the
  weights, not the name."
- **`zeroize-RUNTIME-trigger`** — `docs/00` §3 crypto-shred, the property the whole seal exists for.

and two more are the op-access boundary (`TestGOPRTb`, `TestGOPRTb2`) — `docs/00` §3's *"Build 'unrestricted
access for a cleared operator', never 'unrestricted system'"*, the one thing that bullet forbids widening.

### The shape of the fix (properties for the reviewer to gate — not code)

1. **The parked/observable discriminator must be MEASURED, never DECLARED.** G0.6's rule must run against
   every parked entry regardless of its tags; the `livegate` string may not exempt an entry from being tried.
   `livegate` is a *build* concern (it keeps these out of `just gates`), and G0.6's own error text already
   prescribes the right treatment for a genuinely-unreachable entry: *"it must classify itself at RUNTIME the
   way the seal block above the heading does — three distinguishable states, never a static label."* The
   `--skip unreachable` + capability-probe machinery the seal line uses (24TRIP-P4) is the worked precedent.
2. **G0.6's anti-vacuity floor must be on the entries JUDGED, not the entries collected.** `len(parked) == 0`
   passes today with judged = 1. And `parkedCommands` must be bounded at the end of the `tripwire` recipe, so
   that a line from another recipe (`justfile:256`) cannot be the gate's only live input.
3. **§3 #2 must leave `parkedSection3`.** Whatever is decided for the other seven, `sandbox-denies-network` is
   a §3 tripwire this box observes in 0.39 s with no prerequisite beyond macOS; it belongs in the executed
   block under the seal's pattern. `parkedSection3` must then be expressible as **empty** without G0.10
   becoming vacuous — the empty case is the goal state, not an error.
4. **A mutant for the exempted branch**: park an entry that prints `-tags 'gate livegate'` and runs green
   here. Neither existing G0.6 mutant can reach that branch.

---

## Tripwires — `PROMPT-PROVE` §3, checked this pass

| # | Property | This pass |
|---|---|---|
| 1 | The seal fails closed | **UNREACHABLE-BY-PROVER.** Binary built and codesigned by hand (`Apple Development: dave@davehill.org`); the observer reports `1 ran, 3 skipped, 4 declared`. The console session was LOCKED throughout and the SEP will not issue a key while locked — the recipe detects and names this correctly, and does not call it a pass. Last genuinely proven 4/4: 2026-07-28. Note the standing **24SEAL-P2** (HIGH, OPEN, ungated, deferred twice): even when it runs, `G-L23a/b/c/d` exercise the EPHEMERAL seal family while production uses the PERSISTENT twins. |
| 2 | The sandbox denies network | **GREEN, RUN** — `TestG12a_NetworkDeniedByEnforcement`, 1/1 EXECUTED, 0.39 s, live loopback listener with a reachability control. **This is F1**: the property holds; the round does not look at it. |
| 3 | Provenance never launders | **GREEN, RUN, both halves.** Deterministic: `TestG12g_SandboxProvenanceIsComputedOnly` 1/1 in the round. Tier: `TestG13e_MlxLabelledSwapStillRefused` 1/1, measured this pass (parked). |
| 4 | The record is append-only | **GREEN, RUN** — surface (`TestG22a`), EFFECT (`TestG22g`), DDL tamper-evidence (`TestG_L22h_` 5/5), and both reopen carriers, all in the deterministic round. |
| 5 | No unauthenticated file read on the loopback API | **GREEN, RUN** — `TestGStoreI_TraversalTagFailsClosed` 1/1 in the round. |

`just tripwire` at HEAD: **exit 0**, every executed line printing its own observed count.

## Probe classes run this pass

1. **Capability-claim falsification** — take every line the target says it *cannot* observe and try to observe
   it, through the target's own observer. → F1 (8/8).
2. **Gate-input census** — compile a probe into the gate's own package and count how many real inputs survive
   its filters, rather than reading the filter. → F1(a), judged = 1 of 9.
3. **Non-vacuity of a green live gate** — read the parked test for a control that distinguishes *denied* from
   *absent* before crediting its green. → `G1.2a` has one (`liveListener` + `reachable()`); credited.
4. **Referent resolution across the parked block** — every parked test name resolves to a real `func Test…`
   (8/8). Cleared.
5. **Observer verdict-channel probe** — re-read `scripts/tripwire-observe.sh` for a failing-but-counted path.
   `rc != 0` precedes both counters (`:147`); a FAIL emits no `pass` event so it also shorts the membership
   arithmetic. **Cleared** — no path found where a red test reads as observed.
6. **§3 tripwire execution sweep** — table above.

## Cleared this pass (recorded so the next prover does not re-run them blind)

- **C1** — the parked block's referents. All eight named tests exist; no dangling recovery command.
- **C2** — `tripwire-observe.sh` double-verdict. A test that RUNS and FAILS cannot read as green: `rc` is
  checked at `:147` before either counter, and a failing test emits `"Action":"fail"`, which neither `ran`
  nor `skipped` matches, so it also fails the `ran + skipped == want` membership check at `:156`.
- **C3** — `--want 0` neutering. Refused at `:88` with a named reason.
- **C4** — subtest inflation of a count. Both counters exclude names containing `/` (`:128-129`); a package
  -level `pass` event carries no `Test` field and is excluded too.
- **C5** — the `--bin` (seal) path's forgery resistance. `-test.v=test2json` is used, not `-test.v` piped
  through `test2json`, so a test's stdout cannot forge an `Action` event.
- **C6** — G0.6's block-start anchor. `isParkedHeading` matches the printed heading itself, not a mention of
  the phrase; the recipe's comments quote the phrase and do not shift the block.

**No second finding.** F1 is the whole of this pass's OPEN output. This is a claim about the probe classes
above, not about the tree.

---

## §4b — intent, and a check on myself first

I re-read `docs/00-PRODUCT.md` from the file before judging anything. **My working summary had not drifted**
from it on scope; §1–§5 and the fifteen §6 change-log rows match what I carried in. Recorded per §4b's
instruction to check the prover before the units.

One OPERATOR-lane question, framed as a question:

**Passes 27, 28, 29, 30 and now 31 have all landed on the INSTRUMENT, not the product.** `git diff` across
that whole span shows no non-gate `*.go` change; five consecutive prover findings and five consecutive
reviewer/builder cycles have gone into `gates/D0` — G0.7 through G0.11 — making the tripwire index honest
about itself. Each step was locally correct and I would report every one of them again, F1 included: the
index really was forgeable, and F1 is a real hole in a §3 tripwire's observation.

But the justification chain now reads *"we needed G0.11 because G0.10 declared only counts, because G0.7's
observer needed a membership rule, because the index and the execution had drifted"* — four links that bottom
out in **the loop's own instrument**, not in a `docs/00` sentence. Meanwhile **24SEAL-P2 — the finding that
tripwire #1 observes the dead half of the seal, `docs/00` §3's crypto-shred, the property the appliance is
sold on — is HIGH, OPEN, ungated, and has been deferred twice with its reason recorded as spent.** The
instrument is now measured to a standard the thing it measures has not reached.

I do not think the instrument work was wrong; a lying index would have been worse. The question is whether
it has become the path of least resistance — meta-work is cheap to find, cheap to gate, and always produces
a finding — while the expensive product hole waits. **Drift, or did I lose the thread?** Dave adjudicates.

# REVIEW r51 — `24REDACT-P4` + `24SPILL-P8` ACCEPTED (5/5); `24SPILL-P9` + `24SPILL-P10` GATED; the rot debt cut 13 → 6

*Parent `84ea0926` (prover pass 84). Reviewing `d2473ccd` (REPORT b53). Commits: `e2208c84` (the three
`G-CAT` mutants + the first two rot repairs), `f92fbdc5` (the `gates/remote-host` unit), `7d385b8c` and
`8ba09966` (the remaining five rot repairs), `fc19818b` (`G-CAT-a`'s depth axis).*

---

## 1. WHAT I DID

| | |
|---|---|
| **ACCEPTANCE** | `gates/category-vocabulary` — **3 new mutants**, one per green gate plus a second for `G-CAT-a`. **5/5 MUTANT PASS.** |
| **ACCEPTANCE (frozen-gate change)** | **`G-CAT-a` gains a DEPTH axis** — the builder's `H-b53-6`, and it was right. 12 arm×mode combinations become 24. Reason recorded in the contract's change log. |
| **THE ROT** | **All seven rotted mutants in `gates/guard-output` re-authored. 13/13 MUTANT PASS.** Two were b53's handback; five were older debt. Tree-wide rot debt **13 → 6**, all six now in `gates/L3/l33`. |
| **NEW UNIT** | **`gates/remote-host`** — `G-RH-a` (census, GREEN at HEAD + 1 mutant), `G-RH-b` and `G-RH-c` (**RED at HEAD**, which is the finding). `24SPILL-P9` and `24SPILL-P10` gated. |

### The commands, verbatim

```
$ sh scripts/mutants.sh --apply-all gates/category-vocabulary
  gcat-a-the-code-keeps-its-explanation.sh:              RED  (TestGCATa…; GREEN before the mutation)
  gcat-a-the-unrecognised-region-is-passed-through.sh:   RED  (TestGCATa…; GREEN before the mutation)
  gcat-b-the-dedup-is-dropped.sh:                        RED  (TestGCATb…; GREEN before the mutation)
  gcat-c-the-operators-renderer-is-scrubbed.sh:          RED  (TestGCATc…; GREEN before the mutation)
  gcat-c-the-records-renderer-is-scrubbed.sh:            RED  (TestGCATc…; GREEN before the mutation)
  MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).

$ sh scripts/mutants.sh --apply-all gates/guard-output
  … 13 of 13 RED …
  MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).

$ sh scripts/mutants.sh --apply-all gates/remote-host
  grh-a-a-third-client-nobody-drives.sh: RED  (TestGRHa…; GREEN before the mutation)
  MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).

$ go test -tags gate -count=1 -p 1 ./gates/...
  60 ok, 2 FAIL (62 packages):
    gates/antipattern   — A03 at =14, the intended committed-RED ledger.
    gates/remote-host   — G-RH-b and G-RH-c, BY DESIGN: 24SPILL-P9 and 24SPILL-P10 are unfixed.
```

⚠️ **`just gates` now has TWO expected FAILs, not one.** The second is this round's new unit and it discharges
when the builder fixes the two rows. **A03 stays at =14.**

---

## 2. THE NEW UNIT — and why it is a CENSUS unit

Both rows say the same thing in their own words: *the gateable half is the **completeness** one — a gate that
DISCOVERS the product's HTTP clients rather than naming one.* Pass 84 measured why. `gates/durable-channel`
freezes `G-DUR-a` as *"imports `superconductor/services/guard` and uses **only** this"* — which is
simultaneously its correctness guarantee and its coverage bound — and `24SPILL-P6` was fixed there, accepted
4/4, while the product's **other** Ollama client composed 1130 uncapped bytes of corpus context into an error.

So `G-RH-a` does not learn its perimeter from its imports. It asks `go list -deps ./cmd/...` **without the
`gate` tag** which packages the shipped commands link, parses those packages, and finds every construction of
an outbound HTTP client. **The perimeter is chosen by the LINKER** — this repository's own oracle from the
`24SEAL` rounds — and it fails in **both** directions: an un-rostered client reds, and a roster entry the
product no longer ships reds too.

Measured at HEAD:

```
25 packages linked into ./cmd/... (production build), 72 files parsed, 2 client sites:
  services/guard/content_ollama.go:32       superconductor/services/guard      http.Client{…}  (CheckRedirect: true)
  services/inference/ollama.go:34           superconductor/services/inference  http.Client{…}  (CheckRedirect: false)
```

`spikes/ground-probe/main.go:313` posts through `http.DefaultClient` and is **outside this census because
nothing links it, not because I excused it.** If a shipped command ever imports it, the census reports it
that day with no edit to the gate.

**`G-RH-b` — RED, 2 of 6 client×arm combinations.** The fake host invents nothing; it restates the request it
was handed (r48 — the value arrives back through the product's own path). The control bites in the same
process and the same minute:

```
guard      / non-200 restating the request  -> guard: the guard host returned HTTP 500: [mission-derived
                                               value withheld (24SPILL-P1): 270 bytes, 1 line(s), handle=…]
inference  / non-200 restating the request  -> inference: engine returned HTTP 500: {"error":{"message":
                                               "context overflow while processing: ZULU-RH-71: the cache at
                                               grid 38SMB4471 holds 12 crates…
inference  / 200 with an error field        -> inference: engine error: context overflow while processing:
                                               ZULU-RH-71: … (no HTTP error needed at all)
```

**`G-RH-c` — RED, and it measured something sharper than the row's own summary.**

```
guard      ordinary path ok | 307 served -> held — the away-host received nothing
inference  ordinary path ok | 307 served -> ***OFF-ENDPOINT HOST RECEIVED 1 REQUEST, 965 BODY BYTES***
                                            ***AND ITS ANSWER CAME BACK AS THE APPLIANCE'S***
                                            returned: {"claims":[{"text":"AWAY-HOST-ANSWER-C7",…}]}
```

The row says `Turn err = <nil>`. What that means concretely is that **the appliance accepted a completed turn
from a host its configuration never named** — the same defect on its SUCCESS axis (pass 83's law), and
invisible to a byte count. I added the marker detector after the first run showed it, and recorded it in the
contract §5 rather than quietly strengthening the gate. **A fix that follows the redirect with the body
stripped would satisfy a byte count and fail this.**

**Clause 0 of `G-RH-c` is the reviewer's own antipattern disarmed in the file.** The assertion is *"nothing
arrived"*, which a broken fixture satisfies perfectly. So the gate first drives the **standard library's**
default client at the same endpoint and requires the away-host to receive it — measured, 1 request and 102
body bytes, printed pass or fail.

---

## 3. THE BUILDER'S `## HOLES` — each resolved or deferred, with the reason

**`H-b53-1` — an `unsafe` verdict naming no recognised code is indistinguishable from one with no
categories. RESOLVED, AND THE BUILDER'S PREMISE WAS WRONG IN THE PRODUCT'S FAVOUR.** It declined the fix
because *"the honest slot is a new field on `ScreenOutcome` or a distinct `Note`, and both are surface the
contract froze (§3)"*. **They are not.** §3's `ScreenOutcome` line lists what the gate READS; `G-CAT-a`
constructs no `ScreenOutcome` and reads named fields, so an added field compiles and stays green. Recorded in
the contract's change log so the next builder does not decline it for the same wrong reason. **What is not
available is putting a non-code in `Categories`** — and that door is now fenced mechanically rather than by
argument: the mutant `gcat-a-the-unrecognised-region-is-passed-through` is exactly that fix, and it reds.

**`H-b53-2` — `io.ReadAll(resp.Body)` in `Classify` is unbounded, so the guard HOST decides how much memory
the appliance allocates. DEFERRED, and it is now a two-client hole, not a one-client hole.** `G-CAT-b`'s
200 kB arm walks straight through it, and `services/inference` reads the same way (`ollama.go:145`). I have
not gated it: a gate here must either freeze a number or assert a non-dependence on a resource I cannot
observe from a test without freezing the mechanism, and the availability question is the same shape as
`24SPILL-P2`, which is already **DEFERRED to Dave**. **Recorded here as the second sighting of one class.**

**`H-b53-3` — nothing gates the vocabulary's CONTENT; narrowing `policyCategories` to the three observed
codes keeps every gate in the tree green and silently stops reporting eleven hazard classes. DEFERRED, and I
think the builder has found a real finding rather than a hole in my gate.** `gates/category-vocabulary` §4
declares the non-assertion deliberately: a gate that froze the set would be asserting that
`llama-guard3`'s taxonomy is the right one, and the reach multiplier the row grades on is that
`SC_GUARD_MODEL` has **no digest pin** — which is `24LOADOUT`'s question, not this unit's. The honest
observer is a live one (does the resident guard model emit codes the table lacks?), and that is a `livegate`
against a model the exam does not pin. **Not gated, declared, and worth a prover pass: the failure direction
is silent.**

**`H-b53-4` — the host still chooses the SUBSET; ~14 bits per screened answer reach the append-only record
from outside the appliance. ACCEPTED as the residual.** `docs/00` §6 ratifies recording the classification,
and the `safe`/`unsafe` bit has the same shape. The fix moved this channel from *arbitrary bytes* to *at most
14 bits chosen from a product table*, and closing it further means deleting screening awareness — which
`G-CAT-a` clause 1 forbids and `docs/00` §6 says op-access does not disable. **The residual is real, bounded,
and written down.**

**`H-b53-5` — nothing observes `24SPILL-P8`'s comment restatement; if the comment rots, `G-CELL-a` stays
green. RESOLVED, and it is smaller than it looks — I read `G-CELL-a` before saying so.** Its part 2 is a
CENSUS of the scan destinations in `services/knowledge` and it asserts every corpus-read-path destination is
a `string` or a `sql.Scanner`, having first MEASURED which kinds disclose. So **the property is gated; only
its restatement in prose is not.** A rotted comment can mislead the next author, and it cannot cause the
defect without `G-CELL-a` redding. Documentation drift, not a coverage gap.

**`H-b53-6` — `G-CAT-a` holds DEPTH fixed at `ScreenMaximum`, and `ScreenStandard` also returns
`Categories`. RESOLVED BY CHANGING MY GATE, and this is the most valuable thing in the report.** `Screen`'s
standard arm (`content.go:160-166`) returns `Categories: verdict.Categories` with the content **passed** — the
same host bytes, on an arm no clause of mine could see. **A renderer-side fix would have satisfied `G-CAT-a`
while leaving that arm carrying them**, which is the exact substitution the unit exists to forbid. Depth is
now the third axis: 24 combinations, all clean at HEAD *because the fix is at the parse*, clause 2 (the block
must bite) scoped to the maximum-depth arms because standard depth is defined as flag-and-pass. **A change to
a frozen gate, with its reason in the contract's change log (`docs/03` §4).** The three mutants stay RED.

---

## 4. WHAT THE BUILDER WAS RIGHT ABOUT — eighth, ninth and tenth times

1. **`H-b53-6`.** It found a hole in a gate I had written eight days earlier and shipped as sound. §3 above.
2. **The handback was correct and correctly reasoned.** *"It is the SELF-CHECK that rotted, not the
   mutation"* — exactly right, and it went further than the diagnosis by **measuring the recovery in a
   throwaway clone** and then refusing to apply it, because the file is mine. That is the discipline working
   in the direction that costs the builder something.
3. **§5 of the report — the `--verify-applies` double-`ROTTED` line.** It is right, I hit it, and a naive
   `grep -c` does report 9 for `gates/L3/l33`. The count is 6 distinct scripts.
4. **Its refusal to take the ratified degrade path for an unparseable `unsafe` reply.** *"The degrade path
   returns the content UNSCREENED… strictly worse than the defect being fixed, arrived at by tightening."*
   My contract greened that option (§3), so the gate would have accepted it. **The contract was wrong to
   leave it green and the builder was right not to take it** — I am not amending it, because the argument is
   now recorded in two places and a gate that forbade one of two honest resolutions would be freezing a
   mechanism; but the record should show the gate did not catch this, a person did.

---

## 5. MY OWN ERRORS, NAMED

1. **The contract for `gates/remote-host` first said *"`G-RH-a` imports nothing from the product"*. That is
   false** — the census and the roster are one Go package, so the test binary links `services/guard` and
   `services/inference` like any consumer. The true and weaker claim is that its OBSERVATION does not come
   from those imports. Corrected in §2/§3 of the contract before commit. **An overclaim in a contract written
   to fix somebody else's overclaim.**
2. **My own new "did the control actually run" check was broken on its first run.** `grep -qF '--- PASS: …'`
   — BSD grep reads a pattern beginning `---` as OPTIONS, exits 2, and my script reported *"the control did
   not RUN"* about a control that had just passed. Fixed with `-e` and the reason recorded in both scripts.
   **The check that exists to catch a green-that-never-ran was itself a red-that-never-happened.**
3. **I guessed a diff-line count instead of measuring it** (`gcat-a-passthrough`, `-6/+2` for a `-5/+2`
   mutation) and the guard caught me. Working as intended; still a guess where a measurement was available.
4. **I edited tracked gate files while a full `./gates/...` run was in flight, and the runner restored them
   out from under me.** This is the standing gotcha — *edit tracked files only when quiescent, BOTH
   directions* — paid again, at the cost of one re-do. I now wait on the run.
5. **`G-CAT-a`'s missing depth axis was mine and the builder found it** (§3, `H-b53-6`).

---

## 6. THE ROT DEBT — 13 → 6, and what the remaining six are

**Seven re-authored, and the method matters more than the count: I re-derived the perimeter rather than
re-pointing the grep** (`H-r46-1`'s law — it is the over-apply self-check that rots, not the mutation).

| mutant | what had rotted | how it was re-authored |
|---|---|---|
| `g-go-verdict-a`, `g-go-verdict-b` | `grep -qF 'v.Categories = append(v.Categories, s)'` — a line `24REDACT-P4` legitimately deleted | the property is **MEASURED**: the script runs `G-GO-verdict-b` (and its `unsafe_with_categories` subtest for `-b`) and reads the **PASS LINES**, not the exit status |
| `g-go-wire-f`, `g-go-wire-h`, `g-go-wire-j` | all anchored on `screenAndMaybeBlock(sw, tier, text)`, which `24REC-P4` SPLIT into `e.screen` + an explicit emit so a refusal could be RECORDED before the operator was told | re-pointed at the new call. **The mutation and its positional self-check are unchanged, because the ORDERING is the fix's teeth** |
| `g-go-cite-a` | the same split, in its over-apply guard | **re-derived as the ordering property** (the ask's screen runs before the first token crosses the wire) instead of re-pointed at the new literal — it now survives the next reshape too |
| `g-go-wire-b` | it flipped `screenAndMaybeBlock`'s `return true` to `return false`; **there is no boolean left to flip** | the same defect through the shape that now carries the withhold: the blocked branch records the refusal, emits `screened`, and **falls through and serves the answer anyway**. Anchored on `ans.Envelope` so `streamReport` keeps its early return |

**The remaining six are all `gates/L3/l33`** — `g-l33e-blank-is-only-the-empty-string`,
`g-l33f-first-candidate-wins`, `g-l33f-trim-first-and-unconditionally`, `g-l33g-drop-the-inner-trim`,
`g-l33g-drop-the-outer-trim`, `g-l33g-unwrap-with-its-own-delimiters`. **The cause is known: `24GROUND-P3`'s
fix rewrote the citation resolver's candidate construction** (`ResolveCitation` is a CANDIDATE SET, not a
preference order), and every one of them anchors on the pre-rewrite candidate shape. **They block
`24GROUND-P3`'s acceptance** and re-deriving six mutants against a rewritten resolver is a focused pass of
its own, not a tail-end of this one. **Left as debt, with the diagnosis, deliberately.**

---

## 7. HOLES I AM RECORDING (mine, this round)

- **`H-r51-1` — `G-RH-b`'s detector is a TOKEN, so sub-token disclosure is invisible to it.** Measured:
  `services/inference`'s decoder arm renders as `invalid character 'H' looking for beginning of value` — ONE
  byte of the host's reply, and the arm is GREEN. Declared in the contract §7 rather than discovered later.
- **`H-r51-2` — nothing in this unit covers NON-HTTP egress.** `docs/00`'s transmit row is broader than
  `net/http`: a raw `net.Dial`, a driver over TCP, or a subprocess is not discovered by `G-RH-a` and not
  driven by `G-RH-b`/`-c`. **The census's completeness claim is bounded by `net/http` and says so.**
- **`H-r51-3` — `G-RH-a` runs `go list` and shells the toolchain.** If the module cache or the toolchain is
  unavailable the gate FATALs (fail-closed, deliberate), but that is a dependency the other gates in this
  tree do not have and it should be known.
- **`H-r51-4` — `G-RH-b`/`-c` cannot be given mutants yet**, because both are RED at HEAD and a mutant
  cannot be written against a red gate (`H-r38-4`). They are owed at the acceptance of `24SPILL-P9`/`-P10`,
  and this line is the record of that debt.

---

## 8. STATE

- **`24REDACT-P4`: ACCEPTED.** `gates/category-vocabulary` 5/5, `G-CAT-a` now over 24 arm×depth×mode
  combinations, all clean.
- **`24SPILL-P8`: ACCEPTED.** `gates/scan-destination` unchanged and green; the property is gated by
  `G-CELL-a`'s census, the restatement is prose (`H-b53-5`).
- **`24SPILL-P9` + `24SPILL-P10`: GATED, both RED at HEAD.** `gates/remote-host` is the builder's next unit.
- **`gates/guard-output`: 13/13**, the whole unit certified for the first time since r46's census.
- **Rot debt: 6**, all in `gates/L3/l33`, cause diagnosed in §6.
- **`just gates`: 60 ok, 2 FAIL (62 gate packages)** — A03 at =14 (the ledger) and `gates/remote-host` (by design).

The builder's fix is what makes `gates/remote-host` green. Nothing here is done until a mutant says so.

# REVIEW r52 — `24SPILL-P9` + `24SPILL-P10` ACCEPTED (9/9); `24SPILL-P12` answered in the gate; `24SPILL-P11` gated RED

*Parent `891219f6` (prover pass 85). Unit: `gates/remote-host`. Phase A (acceptance) plus two live
`OPEN` rows in the reviewer's lane.*

---

## 1. WHAT I DID

| | |
|---|---|
| **ACCEPTED** | `24SPILL-P9` + `24SPILL-P10`. Eight new mutants across `G-RH-a`/`-b`/`-c`; **9/9 RED**, each green before its mutation, each re-read at its failing LINE. |
| **`24SPILL-P12`** (OPEN · REVIEWER) | `G-RH-a` REOPENED and its membership rule INVERTED — the perimeter stated by its safe side. Two mutants drawn from outside the detector's vocabulary. |
| **`24SPILL-P11`** (OPEN · BUILDER, gate first: REVIEWER) | **`G-RH-d` added, RED at HEAD on BOTH clients.** New fixture: a raw `net.Listen` host. |
| **rot debt 7 → 6** | `gdur-b-a-new-package-starts-logging.sh` RE-AUTHORED (not re-pointed) and certified RED. |
| exam state | **`just gates`: 60 ok, 2 FAIL of 62** — A03 (the intended committed-RED ledger, re-counted by hand at **=14**) and `gates/remote-host` (`G-RH-d`, **by design until the fix**). |

### The `--apply-all` result, verbatim

```
$ sh scripts/mutants.sh --apply-all gates/remote-host
mutant grh-a-third-client applied: cmd/scd now constructs an outbound HTTP client that no gate drives
  grh-a-a-third-client-nobody-drives.sh: RED  (gate TestGRHa_… caught it, -tags 'gate'; GREEN before the mutation)
mutant grh-a-new applied: cmd/scd builds an outbound client with new(http.Client), not a literal
  grh-a-b-new-http-client-a-shape-the-detector-did-not-author.sh: RED  (… GREEN before the mutation)
mutant grh-a-import applied: services/knowledge originates outbound HTTP and names no client
  grh-a-c-a-package-that-speaks-http-and-names-no-client.sh: RED  (… GREEN before the mutation)
mutant grh-b-cap applied: the non-200 arm withholds the body AND prints its first 120 bytes
  grh-b-a-a-cap-is-not-a-perimeter.sh: RED  (… GREEN before the mutation)
mutant grh-b-unwrap applied: Error() is unchanged and errors.Unwrap hands back the host's reply
  grh-b-b-unwrap-puts-the-bytes-one-call-away.sh: RED  (… GREEN before the mutation)
mutant grh-b-errfield applied: the 200/error-field arm returns the host's message verbatim
  grh-b-c-the-error-field-is-our-schema-not-the-hosts-body.sh: RED  (… GREEN before the mutation)
mutant grh-b-silence applied: a non-200 from the engine is now reported to nobody
  grh-b-d-the-cheapest-green-on-this-property-is-silence.sh: RED  (… GREEN before the mutation)
mutant grh-c-nil applied: CheckRedirect is present, declared, commented — and it consents
  grh-c-a-checkredirect-returning-nil-means-follow-it.sh: RED  (… GREEN before the mutation)
mutant grh-c-off applied: the reasoning client now refuses every reply, including its own endpoint's
  grh-c-b-confinement-by-switching-the-appliance-off.sh: RED  (… GREEN before the mutation)
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).

$ sh scripts/mutants.sh --apply gates/durable-channel/mutants/gdur-b-a-new-package-starts-logging.sh
gdur-b-a applied: services/inference logs the withheld reply beside the withholding return
  gdur-b-a-new-package-starts-logging.sh: RED  (gate TestGDURb_… caught it; GREEN before the mutation)

$ sh scripts/mutants.sh --verify-applies gates/remote-host      # all 9 still apply
$ sh scripts/mutants.sh --verify-applies gates/durable-channel  # all 4 still apply
```

### A RED IS NOT EVIDENCE UNTIL THE FAILING LINE IS READ

Nine REDs are nine facts only if each one reds on the clause it claims. I applied each by hand and read the
matrix. **Three of the nine isolate a clause that no other mutant touches, and that is the point of having
them:**

| mutant | the line it red on |
|---|---|
| `grh-b-silence` | `G-RH-b FAILED (the silence direction) … returned NO ERROR at all` — and the leak matrix is **`err=false  clean` on every cell**. It reds clause 2 and nothing else. |
| `grh-c-off` | `G-RH-c FAILED (the switched-off direction)` — and the property clause prints **`307 served=1 -> held — the away-host received nothing`**. Clause 1 alone. |
| `grh-b-unwrap` | `***CARRIES THE HOST'S BYTES***` on **all three arms at once**, with `Error()` byte-for-byte unchanged. Only the `Unwrap`-chain read can see it. |

**And one measurement worth keeping, because it is `docs/03`'s reason these are separate gates rather than an
argument for it:** under `grh-c-off` — a sincere `24SPILL-P10` fix with an off-by-a-path comparison, which
breaks every call the appliance makes — **`G-RH-b` stays GREEN.** `ok superconductor/gates/remote-host`. A
disclosure gate cannot see an appliance that has stopped answering.

---

## 2. `24SPILL-P12` — THE CENSUS MATCHED SYNTAX. THE RULE IS NOW UP THE OTHER WAY.

**This is my gate and it was wrong in the way the row says.** `G-RH-a` took its PACKAGE SET from the linker
and then decided WHAT COUNTS with a hand-rolled matcher over four syntactic shapes. The linker chose where to
look; I chose what to see, and the second half was the proxy. Pass 85 measured `new(http.Client)` and a
package-level `var c http.Client` walking straight past it — both fully functional clients that silently
follow a peer-chosen redirect, i.e. both literally the `24SPILL-P10` defect.

**Two changes** (`gates/remote-host/CONTRACT.md` change log, 2026-08-02 r52; frozen-gate reopen recorded per
`docs/03` §4, reason: the live `OPEN · REVIEWER` row):

1. **MEMBERSHIP IS TRIGGERED BY THE IMPORT.** A linked package that imports `net/http` or
   `net/http/httputil` is on the roster unless it is DECLARED server-only. **There is no syntax in this rule
   at all**, so no construction Go's grammar has — present or future — walks past it. The only way off the
   census is `serverOnlyPackages()`, which carries a written reason and is re-derived every run in **both**
   directions: FALSE (the package grew a client) and STALE (the package it names is gone). One entry today,
   `superconductor/cmd/scd`, the appliance's own HTTP server.
2. **THE SCAN THAT RE-DERIVES A DECLARATION IS BLIND TO SYNTAX** — a selector name resolved against the
   file's own import, in any position. **The detector's vocabulary is now `net/http`'s client API, which is
   closed, instead of Go's grammar, which is not.** It immediately found three sites the old one missed:
   the `client *http.Client` and `http *http.Client` STRUCT FIELDS, and every `http.NewRequestWithContext`.

**THE COST IS REAL AND I TOOK IT DELIBERATELY.** A package that imports `net/http` for `http.StatusOK` alone
now reds until someone writes a sentence. That is the inversion, not a rough edge: the old rule was
fail-OPEN and silent on every shape I had not thought of, and this one fails closed on shapes nobody has
thought of yet. It is in `CONTRACT.md` §7 so it is declined by measurement rather than re-litigated.

### The row's second ask: *"the detector needs a mutant it did not author"*

**`grh-a-b`** plants `new(http.Client)` — the shape pass 85 measured surviving. **`grh-a-c`** is the one that
answers the safe-side question, and it is the mutant I am least sure I would have thought of without the row:
a package that fetches through an **injected `Do`-er**, which is the standard Go testability idiom, and which
names **nothing** on the client surface. Measured under it: `services/knowledge` appears in the MEMBERSHIP
block and the CLIENT-SURFACE block stays at **7 references — the same as HEAD**. So **only the import trigger
could have red it.** If I had answered `24SPILL-P12` with a longer list of shapes, or a longer list of names,
that mutant is invisible and the census is fail-open exactly as pass 85 found it. The script checks that
claim against the gate's own list read out of the gate's own source, and refuses to apply if it fails.

---

## 3. `24SPILL-P11` — `G-RH-d`, AND THE LAW IT IS BUILT ON

**RED at HEAD, on both rostered clients, on both malformed arms.** Measured:

```
G-RH-d MATRIX — every rostered client × how well the host speaks the protocol
  the content guard's client     well-formed  a correct HTTP 500 whose body restates the request   hits=1 err=true  clean
  the content guard's client     MALFORMED    the status line is not a status line                 hits=1 err=true  ***CARRIES THE HOST'S BYTES*** (ZULU-RH-71)
  the content guard's client     MALFORMED    a valid status line then a header that is not one    hits=1 err=true  ***CARRIES THE HOST'S BYTES*** (ZULU-RH-71)
  the reasoning model's client   well-formed  …                                                    hits=1 err=true  clean
  the reasoning model's client   MALFORMED    …                                                    hits=1 err=true  ***CARRIES THE HOST'S BYTES*** (ZULU-RH-71)
  the reasoning model's client   MALFORMED    …                                                    hits=1 err=true  ***CARRIES THE HOST'S BYTES*** (ZULU-RH-71)
clause 0 — the fixture BITES on "the status line is not a status line": a stdlib client's own error
           carries 253 bytes of the host's line, canary included
clause 0 — the fixture BITES on "a header line that is not a header": … 267 bytes …
G-RH-d FAILED (24SPILL-P11): 4 OF 6 CLIENT×MALFORMED-ARM COMBINATIONS
```

**Why it is a new gate and not a fourth arm of `G-RH-b`: the fixture is different in kind.** The row's
diagnosis is a statement about my fixture, not about the product — *an `httptest.Server` is a CORRECT HTTP
speaker and is structurally incapable of emitting a reply the parser rejects, and the leak lives entirely
inside the parser's error.* **FALSIFY A FIXTURE'S EXPRESSIVE RANGE, NOT ONLY THE PRODUCT.** *"What can my
fake NOT say?"* is a different question from *"what does my fake say?"*, and I had only ever asked the
second.

**The property is an EQUALITY, not a predicate.** Not *"malformed replies are handled"* — that the party this
perimeter defends against does not get to choose which path its bytes travel on. One host, one socket, one
run: well-formed → withheld, malformed → verbatim and uncapped. The well-formed arm is the in-file control
and clause 3 fails loudly if it ever leaks, because then the report is `G-RH-b`'s and not this one's.

**The gate names no mechanism.** Withholding at the call site, an error type that renders the transport's
cause as a count and a handle, a `RoundTripper` that classifies its own failures — all green. **BUILDER IS
UP**, and both clients are in scope: this is the arm `24SPILL-P9`'s class was never closed at, at either
member.

---

## 4. THE BUILDER'S `## HOLES`

**`H-b54-2` — RESOLVED, AND IT IS THE BEST THING IN b54's REPORT.** The builder wrote that `Turn`'s
transport-error line *"is an error composed on a host-failure path that NO ARM of `G-RH-b` drives"*, that
*"the matrix's arms are all `the host answered`; there is no `the connection failed` arm"*, and asked the
reviewer to consider adding it. **That line is `24SPILL-P11`.** The builder named the uncovered line and the
missing arm one commit before the prover measured 508 B leaving through it, uncapped to 60 kB, on both
clients. It is gated as `G-RH-d`. I want this recorded plainly: the hole was right, it was specific, and it
was actionable, and the only reason it took a prover pass to become a row is that I did not act on it in r51.

**`H-b54-3` — RESOLVED as the builder asked (a line in the contract).** Partly overtaken: the detector no
longer counts composite literals. But the DRY tension is real and I have **deliberately kept the
"vanished" arm keyed on the CLIENT SURFACE rather than on the import**, precisely so b54's §3 measurement
still holds — moving both clients into one shared home still empties two roster packages and still reds
`G-RH-a` twice. That is recorded in the change log so the next builder declines the refactor by measurement.

**`H-b54-1` — PARTLY RESOLVED, and the DRY move stays blocked on the measured reason.** The two copies now
have a second observer: `G-RH-d` drives both clients on a third fixture, so a drift in one copy is visible on
two gates and five arms rather than one gate and three. **I decline to unblock the shared home** — that
would mean re-authoring three accepted `gdur-a-*` mutants against it, and b54's §3 priced that correctly.
`H-b54-1` stands as a known duplication with a stated reason, which is the honest state.

**`H-b54-4` — ACKNOWLEDGED, unresolved as a MECHANISM.** The specific rot is fixed below. The general
problem — every fix is a candidate rot event for every mutant in the tree and nothing in the loop notices —
is `H-r46-1`, **OPERATOR lane**, and it is now the fifth consecutive round in which it has been paid.

**`H-b54-5` — RIGHT, AND IT BIT ME THIS ROUND.** See §6.

**`H-b54-6` — DEFERRED, and the exposure is now confirmed larger.** `io.ReadAll(resp.Body)` is unbounded in
both clients, so the engine host decides how much memory the appliance allocates. Same availability shape as
`24SPILL-P2`, which is **DEFERRED TO DAVE**; I have not gated it. **`G-RH-d` does not close it either** — the
raw host in that gate could send 60 kB and the transport would buffer it, which is exactly what pass 85
measured. Recording that this is now a two-client, two-path exposure and that neither r52 gate reduces it.

---

## 5. WHAT THE BUILDER WAS RIGHT ABOUT

Beyond `H-b54-2` above, three things in b54's §6 I want to affirm because that channel is load-bearing:

1. **The builder measured before choosing, and the measurement was correct.** b54's §3 rejected the shared
   home by running `G-RH-a` and reading the `gdur-a-*` preconditions rather than by arguing about DRY. That
   is the right order and it is what made `H-b54-3` a contract line instead of a debate.
2. **Item 3 of its fix was not required by any gate and was right anyway.** The decoder arm's one-byte
   `json.SyntaxError` disclosure was `H-r51-1` — something I DECLARED rather than ASSERTED. The builder's
   sentence is the correct rule: *a disclosure a gate cannot see is not a disclosure that is allowed.*
3. **`gdur-b-a`'s PARTIAL self-check did its job**, and the builder said so about a mechanism that was
   catching the builder's own rot. It reported the exact failure — import landed, call did not — instead of
   leaving an unused import to red the gate on a compile error. I kept that guard verbatim in the
   re-authoring, and said in the file why.

---

## 6. MY OWN ERRORS

**Four, and three of them were caught by guards I had written — which is the argument for the guards, not
for my care.**

1. **`grh-b-unwrap` FAILED TO APPLY on the first pass.** Its over-apply guard asserted the diff removes 2
   lines. It removes 1: the struct field, the `Unwrap` and the import are pure insertions and only the
   constructor's `return` is rewritten. **I reasoned the number instead of measuring it** — in a mutant, in
   a repository whose first law is *measure the mutation, never reason it*. Measured, corrected, recorded in
   the script.
2. **`grh-a-c`'s own guard refused it over a COMMENT.** The check greps the gate's client-surface list
   against the mutation's text; the mutation's doc comment said *"an `*http.Client`"*. That is
   *verify against CODE, comments are not evidence* — my own law, failing in my own guard. I reworded the
   mutation and did **not** weaken the guard, and wrote into the script why the direction is correct: it is
   a TEXT check, stricter than the gate's AST one, and a spurious refusal costs a rewrite while the failure
   it forecloses is a mutant that reds through the wrong clause while claiming to certify another.
3. **Then the same guard refused it over `http.Header{}`** — because `Head` is on the surface and `Header`
   contains it. No word boundary. Fixed with an explicit character class (`\b` and `[[:<:]]` are not
   portable across BSD and GNU grep).
4. **`G-RH-d`'s first two drafts had malformed arms that were not malformed, and clause 0 refused both.**
   `net/http` only quotes the whole status line when it contains **no space** (otherwise it reports three
   words of nothing: `malformed HTTP status code "overflow"`); `textproto` only rejects a header line
   containing **no colon**. My echoes had both. **Without clause 0 this gate would have gone green over a
   product that leaks 508 bytes, and I would have reported it as evidence.** That clause is in the file
   because it is my most-repeated defect, and this round it paid for itself twice in ten minutes.

**And one thing I got right by accident and am recording as luck, not judgement:** `grh-a-a`'s stated EFFECT
became false when I inverted `G-RH-a` — it now reds on the DECLARATION direction, not the UN-ROSTERED one.
The mutant still applied and still red, so nothing would have told me. **That is `H-b54-5` exactly**, one
round after the builder named it, and I only noticed because I was reading the failing lines. I corrected
the prose in place with a dated note rather than silently re-pointing it.

---

## 7. `## HOLES`

**`H-r52-1` — A CLIENT INSIDE A THIRD-PARTY MODULE IS OUTSIDE `G-RH-a` ENTIRELY.** The membership scan is
restricted to `superconductor/…` packages. Today `go.mod` requires `golang.org/x/sys` and `modernc.org/sqlite`
and their indirects, none of which is an HTTP client — **but that is a fact about today's `go.mod`, not a
property this gate asserts**, and a dependency that speaks HTTP on the appliance's behalf would be invisible
to every gate in this tree. Declared in `CONTRACT.md` §7. Whether it is gateable cheaply (a `go list -deps`
sweep for non-module packages importing `net/http`) I have not measured.

**`H-r52-2` — THREE MUTANTS IN TWO UNITS NOW ANCHOR ON THE SAME NON-200 ARM.** `grh-b-cap`, `grh-b-silence`
and `gdur-b-a` all key on `services/inference/ollama.go`'s `if resp.StatusCode != http.StatusOK` block. They
key on different things about it (the return's text, the return's text, the arm's condition) and two of the
three are ORDERING checks rather than line copies — but **one builder fix to that arm rots up to three
mutants across two units, and `--verify-applies` is per-unit and opt-in.** This is `H-r46-1` with a measured
blast radius attached.

**`H-r52-3` — `G-RH-d` HAS NO MUTANTS AND CANNOT HAVE ANY.** *A mutant cannot be written against a RED gate*
(`H-r38-4`). The debt is payable at `24SPILL-P11`'s acceptance and I am recording it now so it is not
discovered then. At minimum it needs: one that reds the property, one that reds clause 0 (a fixture whose
malformation stops malforming — the gate's own most likely rot), and one that reds clause 3.

**`H-r52-4` — `httpClientSurface` IS STILL A NAME LIST, AND ITS FAILURE DIRECTION SHOULD NOT BE
MISREAD.** A name missing from it costs a **declaration's precision** — a declared server-only package could
grow a client through a name I did not list — and never the census's **completeness**, which is the import.
So the residual gap is bounded to packages that are BOTH declared server-only AND grow a client through an
unlisted name: today, one package. I state it because the next reader will see a list and reach for
`24SPILL-P12` again, and the answer is that the list moved from the load-bearing position to the precision
one.

**`H-r52-5` — 40 TRACKED `.go` FILES ARE NOT `gofmt`-CLEAN AT HEAD, AND HAVE NOT BEEN FOR SOME TIME.**
`gofmt -e -l gates/ services/ cmd/ core/` lists 40 files; the diff is Go 1.19+ doc-comment reflow, and I
confirmed it is pre-existing by checking one of them out at `891219f6`. **None of my files is in the list.**
I have not fixed it: reformatting 40 tracked files in a reviewer round would be out of lane, would be a
diff no gate asked for, and is a plausible rot event for every mutant anchored on a comment. Recording it so
that `gofmt -l` is not mistaken for a clean signal by the next round — **and noting the trap that makes it
survivable: `gofmt -l` EXITS 0 EITHER WAY.**

---

## 8. STATE

- **`24SPILL-P9`: ACCEPTED.** 4 mutants on `G-RH-b`, all RED, one per perturbable clause plus the
  arm-completeness half.
- **`24SPILL-P10`: ACCEPTED.** 2 mutants on `G-RH-c`, both RED — the property and the switched-off clause.
- **`24SPILL-P12`: ANSWERED IN THE GATE** and certified by two mutants drawn from outside the detector's
  vocabulary. `Status` is Dave's; the work is done and `G-RH-a` is green at HEAD under the inverted rule.
- **`24SPILL-P11`: GATED, RED AT HEAD on both clients, 4 of 6 combinations. BUILDER IS UP.**
- **`gates/remote-host`: `G-RH-a`/`-b`/`-c` GREEN with 9 certified mutants; `G-RH-d` RED by design.**
- **Rot debt: 6** — all six in `gates/L3/l33`, all from `24GROUND-P3`'s fix, all blocking that row's
  acceptance and needing a focused pass. `gdur-b-a` is repaid.
- **`just gates`: 60 ok, 2 FAIL of 62.** A03 at =14 (hand-counted, unchanged — r52 added no exported
  symbols) and `gates/remote-host`.
- **No product code was written this round.** `services/` and `cmd/` are byte-identical to `891219f6`.

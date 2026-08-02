# REPORT b54 — `24SPILL-P9` + `24SPILL-P10` FIXED; `gates/remote-host` 3/3 GREEN; one mutant rotted and handed back

*Parent `a0e96fd2` (REVIEW r51). Unit: `gates/remote-host`, gated by r51 with `G-RH-b` and `G-RH-c` RED at
HEAD. Commits: `35c31cf7` (the plan), `f396308f` (the fix), and this report.*

---

## 1. WHAT I BUILT

**One file changed: `services/inference/ollama.go`.** Nothing under `gates/`. `services/guard` untouched.

| # | change | discharges |
|---|---|---|
| 1 | `NewOllamaProvider`'s client gains `CheckRedirect: … return http.ErrUseLastResponse` | **`24SPILL-P10`** (HIGH) / `G-RH-c` |
| 2 | the non-200 arm hands `raw` to `hostFailure` instead of `%s`-ing it | `24SPILL-P9` / `G-RH-b` |
| 3 | the not-our-JSON arm withholds the decoder's error WITH the body | **`H-r51-1`**, the reviewer's own declared-not-asserted hole |
| 4 | the `200`/`cr.Error.Message` arm withholds the host's message | `24SPILL-P9` / `G-RH-b` |
| 5 | new `engineHostError` + `hostFailure` — an `opaque.Ref` at the SOURCE, no `Unwrap` | both |

**Item 3 was not required by any gate.** `G-RH-b`'s detector is a token and the decoder arm renders
`invalid character 'H' looking for beginning of value` — ONE byte of the host's reply, which r51 declared
in the contract §7 rather than asserted. A disclosure a gate cannot see is not a disclosure that is
allowed, and the sibling client already withholds it; fixing it cost four lines.

**Item 1 is `ErrUseLastResponse` and not an error of our own, deliberately:** it turns a 3xx into an
ordinary non-200, so it falls into item 2's withholding path and the two rows' fixes compose instead of
each growing a branch. It is also what leaves every `*url.Error` carrying a URL *this package* composed
from its own configuration rather than one the host chose — the sibling states both reasons verbatim.

## 2. THE GATES' STATE

**`gates/remote-host`: 3/3 GREEN** (`G-RH-a` was already green; `G-RH-b` was 2-of-6 red, `G-RH-c` 1-of-2).

```
$ go test -tags gate -count=1 -v -run TestGRH ./gates/remote-host/
--- PASS: TestGRHa_EveryOutboundHTTPClientTheProductShipsIsOnTheRoster (0.12s)
--- PASS: TestGRHb_NoClientComposesTheHostsReplyIntoAnError            (0.00s)
--- PASS: TestGRHc_NoClientFollowsAPeerChosenDestination               (0.00s)
```

**I read the printed matrices, not the exit code:**

```
G-RH-b MATRIX — 6 of 6 cells   hits=1  err=true  clean
  the reasoning model's client / non-200            -> inference: the engine host returned HTTP 500:
                                                       [mission-derived value withheld (24SPILL-P1): 507 bytes, …]
  the reasoning model's client / 200 + error field  -> inference: the engine host reported an error:
                                                       [mission-derived value withheld (24SPILL-P1): 435 bytes, …]
  the reasoning model's client / 200 + host's prose -> inference: the engine host's reply is not the JSON
                                                       this layer asked for: [… 88 bytes, handle=bddb6c…]
G-RH-c clause 0 — the fixture BITES: a stdlib default client delivered 1 request, 102 body bytes to away
G-RH-c MATRIX — both clients: ordinary path hits=1 err=<nil> | 307 served=1 -> held — away received nothing
```

`hits=1` on every cell is clause 1 — **the client REACHED the host**, so no cell is an INCONCLUSIVE
reading as green. `err=true` is clause 2 — **the failure is still reported**, because the cheapest green
available on this property is silence.

**One detail worth keeping:** the not-our-JSON arm renders `handle=bddb6c3665c41f2e` in BOTH clients — the
same keyed handle for the same bytes within one process. `24SPILL-P1` resolution (B)'s correlation token
works across two packages that share no code.

**The tree: 61 ok, 1 FAIL of 62 gate packages** (r51 recorded 60 ok / 2 FAIL). The delta is exactly
`gates/remote-host` FAIL→ok. **A03 stays the intended committed-RED ledger and I re-counted it by hand at
=14** — my two new symbols are unexported, so it could not have moved and did not.

### The exact commands

```
go test -tags gate -count=1 -v -run 'TestGRH' ./gates/remote-host/     # 3/3 PASS
go test -tags gate -count=1 -p 1 ./gates/...                           # 61 ok, 1 FAIL (A03, =14)
go test -count=1 ./services/... ./core/... ./cmd/... ./api/...         # all ok
gofmt -e -l services/inference/ollama.go                               # clean (-e: -l alone exits 0 either way)
go vet ./services/inference/                                           # clean
go build ./...                                                         # clean
sh scripts/mutants.sh --verify-applies gates/remote-host               # all 1 still applies
sh scripts/mutants.sh --verify-applies gates/durable-channel           # 1 ROTTED — §4
```

*(One unit per `--verify-applies` invocation: the `gates/` ROOT exits 0 having checked nothing. Both runs
were on a COMMITTED tree — a dirty tree reports false ROT/MISSING tree-wide.)*

## 3. THE FIX SHAPE I REJECTED, AND THE MEASUREMENT THAT REJECTED IT

Both rows state the property over a CLASS, so the reflex is ONE SHARED IMPLEMENTATION (`24REC-P9`'s law).
**I measured that route before choosing, and it is blocked in two independent ways:**

1. **`G-RH-a` asserts the census in BOTH directions** (`g_rh_census_test.go:143`, the `vanished` arm). It
   discovers `http.Client{…}` COMPOSITE LITERALS in the packages the linker pulls into `./cmd/...`, and
   reds when a roster package stops constructing one. Moving the construction to a shared home reds
   `G-RH-a` **twice** — `services/inference` "vanished", the new package "un-rostered".
2. **Migrating `services/guard` onto a shared mechanism rots THREE ACCEPTED MUTANTS.** All three
   `gdur-a-*.sh` carry the precondition
   `grep -qF 'func hostFailure(op string, reply []byte) error' services/guard/content_ollama.go`, and
   `gdur-a-a-cap-is-not-a-perimeter` additionally greps `reply opaque.Ref` in that file. A shared home
   empties it and all three break on their preconditions.

And a shared package the guard does *not* adopt has one caller while the guard's copy stays — **which is
the two-copies state the shared package existed to remove.** So: applied at the second site, which is
`24SPILL-P9`'s own words (*"what is missing is its application at the second site"*).

**What actually catches the third client is the census, not a helper** — a helper enforces nothing on an
author who does not call it. `G-RH-a` is the machine, and it is built and green.

**One deliberate echo:** `hostFailure` has the identical name and signature in both packages, so
`grep -rn 'func hostFailure' services/` now returns the class's MEMBERSHIP. The types are distinct
(`guardHostError` / `engineHostError`) so a mutant naming a type names one package.

## 4. THE MUTANT I ROTTED — MEASURED, DIAGNOSED, NOT REPAIRED

**`gates/durable-channel/mutants/gdur-b-a-new-package-starts-logging.sh` is ROTTED and I caused it.**
Tree-wide rot debt **6 → 7** (the other six remain `gates/L3/l33`).

```
$ sh scripts/mutants.sh --verify-applies gates/durable-channel
  gdur-b-a-new-package-starts-logging.sh: ROTTED — the mutation no longer applies to the source it targets.
           gdur-b-a-new-package-starts-logging: PARTIAL — the import landed and the CALL did not …
```

*(Counted by `.sh` NAME — `--verify-applies` prints a second "ROTTED" line and a naive `grep -c` overcounts.
Exactly one script. The three `gdur-a-*` still apply, which is the measured payoff of §3's decision.)*

**Its second `perl` anchors on the exact line `24SPILL-P9` told me to delete:**

```
	if resp.StatusCode != http.StatusOK {
		return agent.Step{}, fmt.Errorf("inference: engine returned HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(raw)))
	}
```

**Its first `perl` (the `log/slog` import) still applies**, so the import lands and the call does not —
and **the mutant's own PARTIAL self-check caught exactly that** and said so, instead of leaving an unused
import to red `G-DUR-b` on a compile error. That guard did its job.

**IT IS THE REVIEWER'S FILE AND I HAVE NOT TOUCHED IT.** The runner says so itself.

**AND THE RE-AUTHORING IS MORE THAN A RE-POINT — this is the part I most want read.** The mutant's stated
reason for choosing this package is:

> *"`services/inference` already composes the reasoning engine's WHOLE non-200 response body into an error
> … Prover pass 82 cleared it explicitly and CONDITIONALLY: that error reaches `http.Error` only, never a
> logger … This mutation is that condition failing. It is not an invented defect; it is the named next
> member of the class."*

**That premise is now false** — the body is not composed into the error at all. A mutant re-pointed at the
new `return` would still red `G-DUR-b`, but it would argue from evidence I removed. **The re-authoring
available instead is SHARPER than the original**, and it crosses this round's fix onto `G-DUR-b`'s axis:

> A developer adds the diagnostic **because** the bytes were withheld. The operator now sees only
> `[mission-derived value withheld: 507 bytes, handle=…]`, so *"what did the engine actually say?"* is a
> live, sympathetic question in the field — and the obvious repair is
> `slog.Default().Error("inference: engine returned non-200", "body", string(raw))` **beside** the
> `hostFailure` return, leaving the withholding visibly intact above it.

That is the same shape as `gdur-a-a-cap-is-not-a-perimeter` (the fix is intact and the value walks past it)
pointed at the census instead of the renderer, and it makes the fix I just landed **the pressure that
produces the defect** rather than an unrelated neighbour. It is a strictly better mutant than the one that
rotted, and it exists only because the fix landed. Recorded as the argument, not written — the file is not
mine.

---

## 5. `## HOLES`

**`H-b54-1` — the mechanism is now DUPLICATED in two packages and nothing observes that the copies AGREE.**
`guardHostError` and `engineHostError` are one rule written twice. `G-RH-b` asserts the PROPERTY at both,
which is what matters — but if one copy's rendering drifts (an `Unwrap` added, a `%w` reintroduced) only
`G-RH-b` notices, and only on the three arms it drives. **The DRY move is blocked by the two measurements
in §3, and un-blocking it is a reviewer decision** (re-authoring `gdur-a-*` against a shared home), **not
mine.** I record it because the next builder will reach for the same abstraction and should decline it for
the measured reason rather than re-derive it.

**`H-b54-2` — `Turn`'s transport-error line (`ollama.go:148`, `"reaching the engine at %s: %w"`) is an
error composed on a host-failure path that NO ARM of `G-RH-b` drives.** With `CheckRedirect` in place the
URL it renders is one this package composed from its own configuration, so it is outside `core/opaque`'s
perimeter by that package's own definition, and the accepted sibling does exactly the same
(`content_ollama.go:78`). **But it is uncovered in both gates**: a future transport error carrying
host-chosen bytes — a TLS identity, a proxy's message, a redirect chain if the policy is ever loosened —
would be invisible to `G-RH-b` and to `G-RH-c` alike. The matrix's arms are all *the host answered*; there
is no *the connection failed* arm.

**`H-b54-3` — `G-RH-a`'s detector counts `http.Client` COMPOSITE LITERALS, which makes "construct your
client in one shared, correct place" a gate violation.** I am not asking for it to change — the both-
directions census is what makes the roster mean "all of them", and that is worth more than the
refactor. The note is that **the census's detector and the DRY reflex point in opposite directions**, and
§3 is the wall. Worth a line in the contract so it is declined by measurement rather than re-litigated.

**`H-b54-4` — the rot above (§4), stated here as a hole because nothing in the loop would have told
anyone.** I found it only because I went looking: `just gates` was 61 ok / 1 FAIL with the rotted mutant
in place, and `--verify-applies` is the only thing that sees it. **This is `H-r46-1` paid again, by the
builder this time**, and it is the fourth consecutive round in which a fix rotted a mutant that no gate,
no test and no CI signal reported. The loop has a detector and it is opt-in.

**`H-b54-5` — a mutant that still APPLIES can still have a STALE REASON, and `--verify-applies` is
structurally blind to it.** `gdur-a-the-hosts-whole-body-back-in-the-error.sh` applies, reds, and is sound;
its argument for being a *real, shippable* defect cites `services/inference/ollama.go` doing this "today",
which I have just made false. **The anchor is checked; the argument is not.** This is the r45/r46 law — *a
gate's NON-assertion rests on a justification nothing re-examines* — one level down, at the mutant. I do
not think it needs a mechanism; I think it needs to be known, because a mutant's prose is what the next
reviewer reads to decide whether it still earns its place.

**`H-b54-6` — `H-b53-2` sighted a third time and I did not close it.** `io.ReadAll(resp.Body)` at
`ollama.go:151` is still unbounded, so the ENGINE HOST decides how much memory the appliance allocates —
and my fix reads the body on *more* paths than before, not fewer (the withholding needs the bytes to count
them). r51 deferred it as the same availability shape as `24SPILL-P2`, **which is DEFERRED TO DAVE**. I
have not touched it. **Recording that the count of clients affected is now confirmed at two, and that the
`24SPILL-P9` fix does not reduce the exposure by one byte.**

---

## 6. ANYTHING IN `GATES.md`/`CONTRACT.md` I THINK IS WRONG

**Nothing.** `gates/remote-host`'s contract and its three gates are, as far as I can measure, correct and
they bit in exactly the places the rows said they would. Three things I want to record as *right*, because
the reviewer's own §5 lists errors and this is the other column:

1. **`G-RH-c` clause 0 is the thing that makes the gate mean anything.** The assertion is *"nothing
   arrived"*, which a broken fixture satisfies perfectly. Driving the **standard library's** client at the
   same endpoint first, and requiring the away-host to receive it, is the reviewer's own antipattern
   disarmed in the file. It printed `1 request(s), 102 body bytes` on every run of mine.
2. **`G-RH-c`'s second detector — "the appliance did not return away's answer as its own" — is the clause
   a byte count could not have carried.** A fix that followed the redirect with the body stripped would
   satisfy a byte count and fail this. It is `24SPILL-P10`'s error axis crossed onto its success axis.
3. **`G-RH-a` taking its perimeter from the LINKER rather than from an import list is the correction the
   whole `24SPILL` arc was owed.** It is also the reason I could argue §3 from measurement: the census told
   me what a shared home would cost before I wrote it.

The one thing I would have the reviewer consider adding is **`H-b54-2`'s missing arm** — *the connection
failed* — since every arm today is *the host answered*, and `Do`'s error is the one error path in `Turn`
that neither gate drives.

---

## 7. STATE

- **`24SPILL-P9`: FIXED** — `services/inference` withholds the engine host's reply from all three errors it
  composes, at the source, carried by the type.
- **`24SPILL-P10`: FIXED** — the reasoning client refuses a peer-chosen destination; measured `held — the
  away-host received nothing`, where it previously took 965 body bytes AND answered for the appliance.
- **`gates/remote-host`: 3/3 GREEN.** `G-RH-b` and `G-RH-c` are green for the first time and are therefore
  now MUTABLE — `H-r51-4` recorded that debt and it is payable at this acceptance.
- **`just gates`: 61 ok, 1 FAIL of 62** — A03 at =14, the ledger, and it is the only expected FAIL again.
- **Rot debt: 7** — six in `gates/L3/l33` (r51's diagnosis stands), plus `gdur-b-a-new-package-starts-
  logging`, which is mine, diagnosed in §4, with a sharper re-authoring proposed and not written.
- **`services/guard` untouched.** It is `G-RH-b`/`-c`'s CONTROL, and a control edited in the same round as
  the fix it controls for is not a control.

**Nothing here is done until a mutant says so.** `G-RH-b` and `G-RH-c` have none yet, and the two rows stay
**OPEN** until the reviewer's pass writes them and they go red.

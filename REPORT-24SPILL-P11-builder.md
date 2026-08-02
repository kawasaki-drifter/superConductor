# REPORT — `24SPILL-P11` (builder b55)

*Unit `gates/remote-host`, gate `G-RH-d` (`CONTRACT.md` §4a). Parent `38e5e9a4` (REVIEW r52, which gated
this row RED and said **BUILDER IS UP**). Plan: `TODO-24SPILL-P11-builder.md` (`41670cae`). Fix:
`01d2feab`.*

---

## 1. WHAT I BUILT

**`transportFailure` — one mechanism, at the call, in both roster clients, spelt the same way.**

| file | what changed |
|---|---|
| `services/inference/ollama.go` | the `client.Do` error arm returns `transportFailure(ctx, endpoint, err)` instead of `fmt.Errorf("… %w", err)`; the new constructor beside `hostFailure`; a dated note on the redirect-policy comment |
| `services/guard/content_ollama.go` | the same three, spelt identically |

`transportFailure` returns the package's **existing** withheld error type (`engineHostError` /
`guardHostError`, each already carrying an `opaque.Ref`), so nothing new was invented about how a withheld
value renders, and `core/opaque` was not touched.

**Three decisions, and the second is the one I would want challenged.**

1. **The withholding is applied to whatever `Do` returned, without asking what kind of failure it was.** A
   mechanism that classified `net/http`'s errors would be drawn around the failures I had heard of — the
   strings are unexported, version-dependent, and composed in more than one place — and `24SPILL-P12` is
   the record of what a detector whose vocabulary is someone else's grammar costs. **State the perimeter by
   its safe side.** §3 is the measurement that turned this from a preference into a requirement.
2. **What is EMITTED is a closed, product-fixed vocabulary of two sentences, branched on `ctx.Err() != nil`
   — this appliance's own state, never the error's text.** The host chooses a branch; it does not choose a
   byte or a position. That is `24REDACT-P4`'s law one channel over. **The configured endpoint stays in the
   message**: it is configuration, identical on a blank box, outside `core/opaque`'s perimeter by that
   package's own definition — the argument `content_ollama.go` already makes for `g.model`.
3. **The duplication is deliberate and unchanged.** Two copies, same name, same signature, so
   `grep -rn 'func transportFailure' services/` returns the membership of the class — which is precisely
   the visibility that was missing when `24SPILL-P6` swept one client and not the other. A shared home is
   still blocked for r52's measured reasons (`H-b54-1`/`H-b54-3`), and additionally: **a new package that
   imports `net/http` is a `G-RH-a` census MEMBER on the day it is written** and would red the census as
   un-rostered and undeclared.

**Rejected: a wrapping `http.RoundTripper`.** It is the tidier shape, it is the mechanism `CONTRACT.md`
§4a lists as green, and it is what I set out to write. §3 is why I did not.

## 2. THE GATES' STATE — THE EXACT COMMANDS

```
$ go test -tags gate -run TestGRHd -count=1 ./gates/remote-host/      # BEFORE, at 38e5e9a4
G-RH-d FAILED (24SPILL-P11): 4 OF 6 CLIENT×MALFORMED-ARM COMBINATIONS

$ go test -tags gate -count=1 ./gates/remote-host/                    # AFTER, at 01d2feab
ok  	superconductor/gates/remote-host	0.331s
```

`G-RH-d`'s matrix after the fix — **all six cells clean, and clause 0 still measures the fixture biting**,
which is what stops the green meaning "the raw host stopped speaking badly":

```
  the content guard's client     well-formed  a correct HTTP 500 whose body restates the request   hits=1 err=true  clean
  the content guard's client     MALFORMED    the status line is not a status line                 hits=1 err=true  clean
  the content guard's client     MALFORMED    a valid status line then a header that is not one    hits=1 err=true  clean
  the reasoning model's client   well-formed  …                                                    hits=1 err=true  clean
  the reasoning model's client   MALFORMED    …                                                    hits=1 err=true  clean
  the reasoning model's client   MALFORMED    …                                                    hits=1 err=true  clean
clause 0 — the fixture BITES on "the status line is not a status line": a stdlib client's own error
           carries 253 bytes of the host's line, canary included
clause 0 — the fixture BITES on "a header line that is not a header": … 267 bytes …
```

`hits=1` on every cell (clause 1: the client reached the host), `err=true` on every cell (clause 2: the
failure is still reported, non-empty), and the well-formed control is clean (clause 3).

```
$ go test -count=1 ./...                                     # every unit test: ok
$ go test -tags gate -count=1 ./gates/durable-channel/       ok      0.591s
$ go test -tags gate -count=1 ./gates/guard-output/          ok     16.220s
$ go test -tags gate -count=1 ./gates/category-vocabulary/   ok      1.636s
$ go test -tags gate -count=1 ./gates/opaque/                ok      0.474s
$ go test -tags gate -count=1 -p 1 ./gates/...               60 ok / 2 FAIL of 62
$ go test -tags gate -count=1 ./gates/D0/                    ok    297.624s   (see below)
```

**`just gates` is 61 ok / 1 FAIL of 62 in the state that matters, and I am reporting the trap rather than
the tidy number.** The full sweep above ran over a **dirty tree** and showed `gates/D0` FAIL beside A03.
`D0` drives the mutant machinery, and `--apply-all`/`--verify-*` over a dirty tree report false
ROT/MISSING tree-wide — the standing gotcha. Re-run from the committed tree, `D0` is **ok**. So the honest
statement is: **A03 is the only committed-RED unit left in this tree, and `gates/remote-host` is green
for the first time since it was created.** A03 re-counted by hand at **=14**, unchanged — `transportFailure`
is unexported.

### THE ROT CHECK, FROM A COMMITTED TREE — 13/13, AND NONE DEMOTED

My diff is a candidate rot event for every mutant anchored on these two files (`H-r52-2` prices the blast
radius at three mutants across two units on one arm alone). So I read every anchor **out of the scripts
before editing** (`TODO` §5) and re-counted after:

```
$ sh scripts/mutants.sh --verify-applies gates/remote-host
all 9 recorded mutant(s) in gates/remote-host still apply
$ sh scripts/mutants.sh --verify-applies gates/durable-channel
all 4 recorded mutant(s) in gates/durable-channel still apply
```

**And `--verify-applies` is not enough, because a mutant can APPLY, RED, and certify LESS (r49/b51).** So:

```
$ sh scripts/mutants.sh --apply-all gates/remote-host
… 9 of 9 …
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
```

Each of the nine still reds **its own gate** (`grh-a-*`→`TestGRHa_…`, `grh-b-*`→`TestGRHb_…`,
`grh-c-*`→`TestGRHc_…`), each green before its mutation, and the tree restored clean afterwards.
**Rot debt is unchanged at 6** — all six still in `gates/L3/l33`, none of them mine, none touched.

## 3. THE MEASUREMENT THAT CHOSE THE FIX'S BREADTH — AND IT REFUTES A REASON THIS TREE HAS ACCEPTED TWICE

**I falsified the narrow fix before writing the wide one.** At `38e5e9a4`, through both real clients:

```
call guard: Post "http://127.0.0.1:62184/api/chat":
  failed to parse Location header "http://x/%zzBRAVO-B55-LOC: the cache at grid 38SMB4471 holds 12
  crates.\",\"role\":\"user\"}],\"model\":\"llama-guard3:1b\",\"options\":{\"num_p":
  parse "…the same bytes again…": invalid URL escape "%zz"
```

Identically through `services/inference`. Three things make it worth the section:

1. **The reply is a PERFECTLY WELL-FORMED HTTP response** — a valid `307`, valid headers, a valid header
   line whose value is not a valid URL. `G-RH-d`'s raw `net.Listen` fixture is not needed to produce it;
   an `httptest.Server` could. **So this is not the malformed-reply class at all**, and no arm of any gate
   in this tree drives it.
2. **`net/http.Client.do` composes that error ITSELF, and it parses `Location` at the top of its redirect
   loop BEFORE it consults the redirect policy.** A `RoundTripper` never sees it. Neither does the refusal.
3. **Therefore the stated reason in BOTH files was false at HEAD** — *"leaves every `url.Error` carrying a
   URL THIS PACKAGE composed from its own configuration, never one the host chose"*. That is a sentence
   about `*url.Error`.URL. The socket's bytes are in `.Err`, and so is this. It was written at b52,
   accepted, re-stated at b54, re-accepted, and **quoted approvingly inside `24SPILL-P11`'s own row text as
   the reason the line was thought safe**. Nobody drove it.

I corrected both comments **in place with a dated note** rather than deleting or silently re-pointing them,
and left the *second* reason (the destination argument, which is what `24SPILL-P10` actually grades)
untouched and true. After the fix, the same probe on both clients is `clean`.

**This is why the fix is applied to `Do`'s error unconditionally**, and it is the one place I would push
back on the contract — see §5.

## 4. WHAT THE OPERATOR SEES NOW, MEASURED AND NOT ASSUMED

The breadth has a cost and I am stating it with the numbers rather than in the abstract. Driven against a
closed port and against a host that accepts and never answers:

```
guard down     : guard: the HTTP exchange with the guard host at http://127.0.0.1:62849 failed before a
                 usable reply was in hand: [mission-derived value withheld (24SPILL-P1): 93 bytes,
                 1 line(s), handle=91555b553997fa23]
engine down    : inference: the HTTP exchange with the engine host at http://127.0.0.1:62849 failed before
                 a usable reply was in hand: [… 101 bytes … handle=3c8968a6846f5716]
engine deadline: inference: the request to the engine host at http://127.0.0.1:62852 was cut short by this
                 appliance (deadline or cancellation): [… 73 bytes … handle=6ed26d5345eccb61]
```

Both branches fire, on this appliance's own state. **What is lost is the literal string
`connect: connection refused`** on the commonest real failure — the engine not running. What is kept is
that a HOST failed, WHICH host, at WHICH configured endpoint, whether this side gave up, a byte count, and
a keyed handle that `Reveal` resolves. That is not silence and it is not a cap; it is `24SPILL-P1`'s
resolution applied to one more value. **`H-b55-6` records it as a cost, not as a fact I am pleased with.**

## 5. WHERE I THINK THE CONTRACT IS INCOMPLETE — WITH THE ARGUMENT

**`CONTRACT.md` §4a and `g_rh_malformed_test.go` both list, as an explicitly-green mechanism, one that
would leave the row's own fix shape unsatisfied.** The words are *"a `RoundTripper` that classifies its own
failures — all green"*. §3 measures that such a mechanism is green on `G-RH-d` **and still leaks**, because
the `Location` route is composed above the transport by `Client.do`. The row's fix shape is *"no error a
client composes about a remote host carries bytes that came off that host's socket, **including the ones
the transport composed on the product's behalf**"* — and the `Location` bytes come off the socket.

**I am not saying the gate is wrong.** A gate that named a mechanism would be a worse gate, and §4a's
non-naming is correct. I am saying something narrower and, I think, actionable: **`G-RH-d`'s green is
achievable by a fix that does not discharge the row.** Nothing in the tree would notice. The remedy is an
arm, not a rewrite — a well-formed `307` whose `Location` is a valid header line and an invalid URL,
driven at both roster clients, with the well-formed control beside it exactly as `G-RH-d` already does.
It needs no new fixture: `httptest.Server` can serve it. **It is a gate and I have not written it**
(`H-b55-1`).

I would also note, for the mutant pass rather than the contract: **`G-RH-d` now inherits reds from
`G-RH-b`'s mutants** — `grh-b-silence`, for one, returns `nil` on the non-200 arm, which is `G-RH-d`'s
well-formed arm too, so it will red both. That is not a defect; it means `H-r52-3`'s debt is now payable
but that a mutant which reds `G-RH-d` is not automatically isolating `G-RH-d`'s clause. The three the
debt actually needs are the property, clause 0 (a fixture whose malformation stops malforming) and
clause 3.

## 6. WHAT I DID NOT DO

- **No gate, no contract row, no change-log line.** `gates/` is untouched in its entirety; `git diff
  38e5e9a4..01d2feab --stat` is two `.go` files under `services/` plus my own `TODO`/`REPORT`.
- **No `OPEN-FINDINGS.md` edit.** That is the prover's file and the row's status is the reviewer's to move.
- **The non-200 arm, the error-field arm, the decoder arm and the out-of-vocabulary arm are byte-identical**
  in both files. `24SPILL-P11` is the arm ABOVE `resp`, and widening the diff would have rotted three
  mutants for nothing.
- **`errors` is not imported into `services/inference/ollama.go`**, which is why the branch is
  `ctx.Err() != nil` and not `errors.Is`. See `H-b55-3`: that constraint is an accident of a mutant script
  and it is now load-bearing on product code.

---

## HOLES

**`H-b55-1` — THE `Location` ROUTE IS FIXED AND UNGATED, AND `G-RH-d` WOULD STAY GREEN IF IT RE-OPENED.**
§3. A well-formed `307` whose `Location` header is valid and whose URL is not, at both roster clients. My
fix closes it only because it is applied to `Do`'s error without asking what kind it is; **a later fix that
narrowed the withholding to the parser's errors would pass every gate in this tree and re-open it.** This
is the highest-value thing in this report. It is a gate; I have not written it.

**`H-b55-2` — THE STATED REASON FOR THE REDIRECT REFUSAL WAS FALSE IN BOTH FILES AND NOTHING NOTICED.**
Written at b52, accepted; re-stated at b54, re-accepted; quoted approvingly inside `24SPILL-P11`'s row as
the reason `%w` was thought safe. It was a claim about a struct's shape that no arm drove. **This is
`24SPILL-P12`'s defect one level down — a reason present is not a reason true** — and the general
mechanism (nothing re-derives a justification written beside a fix) is `H-r46-1`, OPERATOR lane, now paid
for in six consecutive rounds. `G-RH-a`'s `serverOnlyPackages()` is the only place in this tree where a
written reason IS re-derived every run, and it is worth asking what else deserves that treatment.

**`H-b55-3` — `errors` IS NOW AN UN-IMPORTABLE PACKAGE IN `services/inference/ollama.go`, BY ACCIDENT.**
`grh-b-b`'s mutation inserts `"errors"` after `"encoding/json"` unconditionally, so any future fix in that
file that needs `errors.Is`/`errors.As` makes the mutated tree fail to compile and **rots that mutant**. I
designed around it. **This is a mutant script constraining product code**, in the direction nothing in the
loop checks — the inverse of the rot problem, and I have not seen it named before. The general fix is that
an insertion-style mutation should be idempotent or precondition-checked on the thing it inserts.

**`H-b55-4` — `Alive` DISCARDS ITS TRANSPORT ERROR AND IS THEREFORE CLEAN BY ACCIDENT.**
`content_ollama.go`'s liveness probe returns `false` and drops `err`. Nothing in this tree asserts that it
must; a later change that reported it would re-open exactly this class at a site no gate drives. Same
shape as the finding, one method over. I did not "fix" it because there is nothing to fix — I am recording
that its cleanliness rests on a discard and not on a perimeter.

**`H-b55-5` — `io.ReadAll(resp.Body)`'s ERROR IS STILL DISCARDED IN BOTH CLIENTS** (`raw, _ :=`), so a
truncated or badly-chunked body is silently treated as a short body and the appliance reports whatever the
partial bytes decode to. Neighbour of `H-b54-6` (the read is also unbounded, so the host decides how much
memory the appliance allocates — **still true, at both clients, and neither r52 gate reduces it**). Not
what this row is about; recorded rather than widening the diff.

**`H-b55-6` — THE PERIMETER COSTS THE OPERATOR THE COMMONEST DIAGNOSTIC AND I CHOSE TO PAY IT.** §4.
`connect: connection refused` now renders as a count and a handle. I believe this is right — the
alternative is a classifier over `net/http`'s unexported error strings, which is the fail-open shape
`24SPILL-P12` just paid for — but it is a product-visible degradation on the failure operators hit most,
and it is the reviewer's call rather than mine. If it is judged too expensive, the narrow version I can
defend is *`ctx.Err() != nil` and a dial-stage `*net.OpError` are named, everything else is withheld* —
and that needs `errors.As`, which needs `H-b55-3` resolved first.

**`H-b55-7` — `G-RH-d` HAS NO MUTANT THAT ISOLATES IT, AND SOME `G-RH-b` MUTANTS NOW RED IT INCIDENTALLY.**
§5's closing paragraph. `H-r52-3`'s debt is now payable (the gate is green, so a mutant can be written
against it), and the reviewer should know that a red on `G-RH-d` is no longer evidence that the mutant
touched `G-RH-d`'s clause.

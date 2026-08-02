# TODO — `24SPILL-P11` (builder b55)

*Unit: `gates/remote-host`, gate `G-RH-d` (`CONTRACT.md` §4a). Parent `38e5e9a4` (REVIEW r52). Row is
**OPEN · BUILDER**, gate first: REVIEWER — `G-RH-d` is RED at HEAD, 4 of 6 client×malformed-arm
combinations, and r52 says **BUILDER IS UP**.*

---

## 0. THE PROPERTY, AS THE GATE STATES IT

Not *"malformed replies are handled"*. **`G-RH-d` asserts an EQUALITY**: the same host, over the same
socket, in the same run, sending the same mission fragment back two ways — well-formed and malformed —
must produce errors **equally free of the host's bytes**. The party the perimeter defends against does not
get to choose which path its bytes travel on.

**Fix shape (the row's own words):** *the withholding starts at the CALL, not at the response — no error a
client composes about a remote host carries bytes that came off that host's socket, including the ones the
transport composed on the product's behalf.*

## 1. BASELINE, MEASURED BEFORE ANY EDIT

```
$ go test -tags gate -run TestGRHd -count=1 ./gates/remote-host/
G-RH-d FAILED (24SPILL-P11): 4 OF 6 CLIENT×MALFORMED-ARM COMBINATIONS
```

Both clients, both malformed arms. The well-formed control arm is clean on both — so the difference is the
path the host chose, not the harness. Clause 0 reports the fixture biting on both malformations.

**The leak is one line, in each of two files, and it is the SAME line:**

| file | line | what it does |
|---|---|---|
| `services/inference/ollama.go:182` | `fmt.Errorf("inference: reaching the engine at %s: %w", …, err)` | wraps the `*url.Error` from `client.Do` |
| `services/guard/content_ollama.go:81` | `fmt.Errorf("call guard: %w", err)` | the same, in the swept sibling |

`*url.Error` carries `.URL` **and** `.Err`, and `net/http` fills `.Err` with what it read off the socket.

## 2. MY OWN MEASUREMENT — THERE IS A SECOND ROUTE, AND IT IS NOT A MALFORMED REPLY AT ALL

**Before choosing how wide the fix should be, I falsified the narrow version.** A fix that only classified
the HTTP *parser's* errors would leave this open, and I measured it at HEAD with a raw listener
(`scratch-b55/`, untracked, deleted after use):

```
call guard: Post "http://127.0.0.1:62184/api/chat":
  failed to parse Location header "http://x/%zzBRAVO-B55-LOC: the cache at grid 38SMB4471 holds 12
  crates.\",\"role\":\"user\"}],\"model\":\"llama-guard3:1b\",\"options\":{\"num_p":
  parse "…same bytes again…": invalid URL escape "%zz"
```

Identically on `services/inference`. Three things make this worth the paragraph:

1. **The reply is a PERFECTLY WELL-FORMED HTTP response** — a valid `307`, valid headers. `G-RH-d`'s raw
   listener is not needed to produce it; an `httptest.Server` could. So this is not the malformed-reply
   class, and no arm of any gate in this tree drives it.
2. **`net/http.Client.do` composes this error ITSELF, ABOVE `CheckRedirect`** — the `Location` header is
   parsed at the top of the redirect loop and `ErrUseLastResponse` is consulted after. **So the reason
   BOTH files give for why their `%w` is safe is false at HEAD**: *"leaves every `url.Error` carrying a URL
   THIS PACKAGE composed from its own configuration"* (`content_ollama.go:38`, and the same argument in
   `ollama.go:62`). It does not. A `RoundTripper` that classified transport failures would never see it.
3. Therefore **the withholding must be applied to WHATEVER `Do` RETURNS**, without asking what kind of
   failure it was. That is the safe side of this perimeter, and it is r52's own law: *state a census's
   perimeter by its safe side.*

## 3. THE FIX

**One mechanism, at the call, in both clients, spelt the same way** — `transportFailure`, beside the
existing `hostFailure`, returning the package's existing withheld error type (`engineHostError` /
`guardHostError`, both already carrying an `opaque.Ref`).

- **What is emitted is a CLOSED, PRODUCT-FIXED vocabulary of two sentences**, chosen on `ctx.Err() != nil`
  — nothing derived from the error's text. `24REDACT-P4`'s law, applied one channel over: the host chooses
  a branch, never a byte.
- **What is withheld is the whole of `err.Error()`**, into `opaque.Wrap`, so it renders as a count and a
  keyed handle and `Reveal` is the audited route to the bytes.
- **The configured endpoint STAYS in the message.** It is configuration, identical on a blank box, and
  outside `core/opaque`'s perimeter by that package's own definition — the same argument
  `content_ollama.go:113` already makes for `g.model`.

**Rejected: a wrapping `http.RoundTripper`.** It is the tidier shape and it is the one the gate's own text
lists first, but §2 measures that it cannot see the `Location` route, because that error is composed by
`Client.do` and not by the transport. A perimeter that the defended-against party can step around is the
finding, not the fix.

**Rejected: a shared home for `transportFailure`.** A new package importing `net/http` is a `G-RH-a`
census MEMBER on the day it is written and would red the census (un-rostered, undeclared) — and a shared
home that does NOT import `net/http` still re-opens `H-b54-1`/`H-b54-3`, which b54 priced and r52
deliberately kept priced. The duplication is the same deliberate duplication as `hostFailure`.

## 4. WORK ITEMS, IN ORDER

| # | item | blocks |
|---|---|---|
| 1 | `services/inference/ollama.go`: `transportFailure`, wired at `client.Do`'s error arm | 2 |
| 2 | `services/guard/content_ollama.go`: the same, spelt identically | 3 |
| 3 | dated note on both `CheckRedirect` comments — the stated reason is refuted by §2 and is no longer what makes the line safe | 4 |
| 4 | `go test -tags gate ./gates/remote-host/` — all four gates | 5 |
| 5 | the scoped regression set: `gates/durable-channel`, `gates/guard-output`, `gates/category-vocabulary`, `gates/L1.3`, `go test ./...` | 6 |
| 6 | `--verify-applies` on `gates/remote-host` and `gates/durable-channel` **from a committed tree** — my diff is a candidate rot event for 9 + 4 mutants (`H-r52-2`) | 7 |
| 7 | `REPORT-24SPILL-P11-builder.md` | — |

## 5. THE MUTANT ANCHORS MY DIFF MUST NOT MOVE

*Read out of the scripts before editing, not after. `H-r52-2` says three mutants in two units key on
`services/inference/ollama.go`'s non-200 arm alone.*

**`services/inference/ollama.go`**

- `grep -cF 'hostFailure('` **must stay 4** (`grh-c-a`, `grh-c-b`) → the new constructor must NOT be
  called `hostFailure` and must not contain that substring.
- `grep -cF 'CheckRedirect:'` **must stay 1** (`grh-c-a`) → the string `CheckRedirect:` must not appear in
  any comment I write.
- `grep -cF 'http.ErrUseLastResponse'` **must stay 1** (`grh-c-a` requires it GONE after its mutation
  removes the one line) → I must not write `http.ErrUseLastResponse` in a comment.
- **`"errors"` must NOT be imported** — `grh-b-b`'s mutation inserts `"errors"` after `"encoding/json"`
  unconditionally, so importing it here makes the mutated tree fail to compile and **rots that mutant**.
  This is why the classification is `ctx.Err() != nil` and not `errors.Is`/`errors.As`.
- `log/slog` and `"log"` must stay absent (`gdur-b-a`); `\t"net/http"` and `\t"encoding/json"` exact import
  lines must stay; `\treply opaque.Ref`, `func hostFailure(op string, reply []byte) error {`,
  `func (e *engineHostError) Error() string { … }` exact; no `func (e *engineHostError) Unwrap()`.
- exactly one `\tif resp.StatusCode != http.StatusOK {`; `resp.Request` must stay absent (`grh-c-b`);
  `\tdefer resp.Body.Close()` and `resp, err := m.provider.client.Do(req)` exact lines.
- the three `hostFailure(…)` return lines in the arms are `grh-b-a`/`-c`/`-d` anchors — **untouched.**

**`services/guard/content_ollama.go`**

- the `CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },` line
  is a PRECONDITION of both `grh-c-a` and `grh-c-b` (the control must still refuse) — untouched.
- `func hostFailure(op string, reply []byte) error` and `reply opaque.Ref` (`gdur-a-a`, `gdur-a-body`).
- the non-200 arm and the out-of-vocabulary arm are `gdur-a-*` anchors, including the `\t\t//` comment
  lines the `gdur-a-body` regex requires between `if resp.StatusCode != http.StatusOK {` and its return —
  **untouched.**

## HOLES

- **`H-b55-1` — THE `Location` ROUTE IS FIXED AND UNGATED.** §2 is a second, distinct disclosure route
  that no gate in this tree drives, and my fix closes it only because it is applied to `Do`'s error
  without asking what kind it is. **Nothing would notice if a later fix narrowed the withholding to the
  parser's errors** — `G-RH-d` would stay green and the `Location` route would re-open. It wants an arm:
  a well-formed `307` whose `Location` is a valid header and an invalid URL, driven at both roster
  clients. I cannot write it: it is a gate.
- **`H-b55-2` — THE STATED REASON FOR `CheckRedirect` WAS FALSE IN BOTH FILES AND NOTHING NOTICED.** It
  was accepted at b52, re-accepted at b54, and quoted approvingly by `24SPILL-P11`'s own row text. It was
  a sentence about `*url.Error`'s SHAPE that nobody drove. This is the same defect class as
  `24SPILL-P12` — a reason present is not a reason true — one level down.
- **`H-b55-3` — `errors` IS NOW A FORBIDDEN IMPORT IN `services/inference/ollama.go`, BY ACCIDENT.** Not
  by design: `grh-b-b`'s mutation adds the import unconditionally, so any future fix in this file that
  needs `errors.Is` rots that mutant with a compile failure. That is a real coupling between a product
  file and a mutant script, in the direction the loop does not check.
- **`H-b55-4` — `Alive` DISCARDS ITS TRANSPORT ERROR AND SO IS CLEAN BY ACCIDENT.**
  `content_ollama.go:55` returns `false` and drops `err`. Nothing in this tree asserts that; a later
  change that reported it would re-open the class at a site no gate drives. Same shape as the finding.
- **`H-b55-5` — `io.ReadAll(resp.Body)`'s ERROR IS STILL DISCARDED IN BOTH CLIENTS** (`raw, _ :=`), so a
  truncated or bad-chunked body is silently treated as a short body. That is `H-b54-6`'s neighbour and it
  is not what this row is about; recording it rather than widening the diff.

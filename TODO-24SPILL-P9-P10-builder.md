# TODO — `24SPILL-P9` + `24SPILL-P10` (unit `gates/remote-host`)

*Builder pass after REVIEW r51 (`a0e96fd2`). Gate: `gates/remote-host` — `G-RH-a` GREEN at HEAD,
`G-RH-b` and `G-RH-c` RED at HEAD, which is the finding. My memory for this round.*

---

## 0. THE MEASURED STARTING STATE (not reasoned — run at `a0e96fd2`)

```
$ go test -tags gate -count=1 -v -run TestGRH ./gates/remote-host/
--- PASS: TestGRHa_EveryOutboundHTTPClientTheProductShipsIsOnTheRoster (0.12s)
--- FAIL: TestGRHb_NoClientComposesTheHostsReplyIntoAnError            (2 of 6 client×arm)
--- FAIL: TestGRHc_NoClientFollowsAPeerChosenDestination               (1 of 2 clients)
```

**`G-RH-b`, the two red cells — both `services/inference`, both carrying `ZULU-RH-71`:**

| arm | line | what it composes |
|---|---|---|
| non-200 restating the request | `ollama.go:153` | `engine returned HTTP %d: %s` ← `strings.TrimSpace(string(raw))`, the WHOLE body, uncapped |
| 200 with an error field | `ollama.go:161` | `engine error: %s` ← `cr.Error.Message`, no HTTP error needed at all |

The third arm (`200` with prose the host invented, `ollama.go:158`) is reported CLEAN **only because the
detector is a token** and `json.SyntaxError` renders one byte — the reviewer's own `H-r51-1`. It is a real
disclosure the gate cannot see. **I am fixing it anyway** (below, item 3).

**`G-RH-c`, the one red client:** `ollama.go:34` is `&http.Client{}` with no `CheckRedirect`; measured
***965 body bytes at the away-host AND its answer came back as the appliance's*** (`err == nil`).

**The control bites in both gates** — `services/guard`, same process, same minute, clean on all three arms
and holds the redirect. So the difference is the fix, not the fixture.

---

## 1. THE FIX SHAPE I AM TAKING, AND THE ONE I MEASURED AND REJECTED

The findings' fix shape is a PROPERTY over a CLASS: *every client of a remote host withholds the host's
reply from every error it composes*, and *outbound HTTP goes where the configuration points*. The reflex
for a class is ONE SHARED IMPLEMENTATION (`24REC-P9`'s law). **I measured that route and it is blocked,
and the measurement is the reason rather than my taste:**

- **`G-RH-a` asserts the census in BOTH directions** (`g_rh_census_test.go:143` — `vanished`). It discovers
  `http.Client{…}` COMPOSITE LITERALS in the packages `go list -deps ./cmd/...` links, and reds if a roster
  package stops constructing one. **Moving the construction into a shared `core/` home would red `G-RH-a`
  twice over** — `services/inference` "vanished", the new package "un-rostered".
- **Migrating `services/guard` onto a shared mechanism ROTS THREE ACCEPTED MUTANTS.** All three
  `gates/durable-channel/mutants/gdur-a-*.sh` carry the precondition
  `grep -qF 'func hostFailure(op string, reply []byte) error' services/guard/content_ollama.go`
  (plus `grep -qF 'reply opaque.Ref'` in `gdur-a-a-cap-is-not-a-perimeter`). A shared home empties that
  file and all three go MISSING-precondition. **Rot debt is already 6; this would make it 9, and it would
  buy nothing** — the guard already HAS the property.
- And a shared package that `services/guard` does not adopt has exactly one caller while the guard's copy
  stays — which is the two-copies state the shared package existed to remove. **It costs a package and
  buys nothing.**

**So: apply the mechanism AT THE SECOND SITE, which is the finding's own words** (`24SPILL-P9`: *"The
mechanism already exists and is accepted (`opaque`/`hostFailure`); what is missing is its application at
the second site"*). The class-completeness half is `G-RH-a`'s census, which is built and green — a helper
would not have caught the third client either; **the census is what catches it.**

**One deliberate echo:** the constructor is named `hostFailure`, byte-identical in name and signature to
`services/guard`'s. `grep -rn 'func hostFailure' services/` now returns TWO, and the rule becomes greppable
across the tree — which is precisely the visibility that was missing when nobody could see the class. The
TYPE is `engineHostError`, distinct from `guardHostError`, so a mutant naming a type names one package.

**NO MECHANISM IS FROZEN BY THE CONTRACT** (§3: *"`core/opaque`, `guardHostError`, `hostFailure` and
`CheckRedirect` appear nowhere in the assertions"*). This choice is mine and it is argued, not assumed.

---

## 2. THE WORK — prioritised, with what blocks what

Nothing here blocks anything else; all four edits are in one file. Ordered by the row they discharge.

| # | item | file | discharges | state |
|---|---|---|---|---|
| 1 | `CheckRedirect` refusing the peer-chosen destination on the reasoning client | `services/inference/ollama.go:32-35` | **`24SPILL-P10`** / `G-RH-c` | **DONE** `f396308f` |
| 2 | the non-200 arm withholds the host's body | `ollama.go:152-154` | `24SPILL-P9` / `G-RH-b` | **DONE** `f396308f` |
| 3 | the not-our-JSON arm withholds the decoder error WITH the body | `ollama.go:157-159` | `H-r51-1` (below the gate's detector) | **DONE** `f396308f` |
| 4 | the `cr.Error` arm withholds the host's error message | `ollama.go:160-162` | `24SPILL-P9` / `G-RH-b` | **DONE** `f396308f` |
| 5 | `engineHostError` + `hostFailure` — the withholding carried by the TYPE, at the SOURCE | `ollama.go` (new) | both | **DONE** `f396308f` |
| 6 | prove each check bites: gate RED→GREEN, and the two OTHER gates over this file stay green | — | — | **DONE** — §4 |

## 4. THE MEASUREMENTS THAT CLOSED ITEM 6

**The gate, both directions.** RED at `a0e96fd2` on exactly the reasoning client's cells; GREEN at
`f396308f`. I read the printed MATRIX, not the exit code:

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

`hits=1` on every cell is clause 1 (**the client REACHED the host** — an INCONCLUSIVE must not read as
green) and `err=true` is clause 2 (**the failure is still REPORTED** — the cheapest green here is silence).
Both are the gate's own clauses, so a green that skipped them cannot happen; I read them anyway.

**A detail worth keeping:** the not-our-JSON arm now renders `handle=bddb6c3665c41f2e` in BOTH clients —
the same keyed handle for the same bytes within one process. That is `24SPILL-P1` resolution (B)'s
correlation token working across two packages that share no code.

**The tree.** `go test -tags gate -count=1 -p 1 ./gates/...` → **61 ok, 1 FAIL of 62** (was 60/2). The delta
is exactly `gates/remote-host` FAIL→ok; nothing else moved. **A03 re-counted by hand at =14**, unchanged —
my two new symbols are unexported. `go test ./services/... ./core/... ./cmd/... ./api/...` all ok.
`gofmt -e -l` clean, `go vet ./services/inference/` clean.

**The rot check, run on a COMMITTED tree** (a dirty tree reports false rot tree-wide):
`gates/remote-host` — all 1 still applies. `gates/durable-channel` — **1 ROTTED, and I caused it**
(`H-b54-4` below). The three `gdur-a-*` still apply, which is the measured payoff of not touching
`services/guard`.

**Item 1's mechanism, and why `ErrUseLastResponse` and not an error:** returning `http.ErrUseLastResponse`
turns a 3xx into an ORDINARY NON-200, which then takes the withheld path item 2 builds — so the two rows'
fixes compose instead of each needing its own branch. It is also what the accepted sibling does
(`content_ollama.go:44`), and its comment already carries the reasoning verbatim for BOTH halves (the
`*url.Error` would otherwise carry a URL the HOST chose; and the mission text would be posted off-box).

**Items 2/3/4 must NOT be `%w` of the host's error.** `24SPILL-P4`'s law: a perimeter over call sites is
blind to a value wrapped in an ERROR — and `G-RH-b` reads the whole `Unwrap` chain under
`Error()`/`%v`/`%s`/`%q`/`%+v`. The bytes are withheld AT THE SOURCE or they are not withheld.

**Item 6 is not optional and it is the rule I wrote:** *prove any check bites before trusting its green.*
Specifically — `G-RH-b`/`-c` are RED now, so their GREEN after the fix is only meaningful if I have also
confirmed the arms still REACH the host (clause 1) and the failure is still REPORTED (clause 2). Both are
clauses of the gate itself, so a green that skipped them cannot happen — but I will read the printed
matrix, not the exit code.

---

## 3. WHAT I MUST NOT DO

- **Not touch `gates/` — at all.** `G-RH-b`/`-c` are RED and that is the correct starting state.
- **Not touch `services/guard`.** It has the property, it is accepted 4/4, and editing it rots three
  mutants (§1). The guard is `G-RH-b`/`-c`'s CONTROL; a control I edited in the same round is not a control.
- **Not add a logger to `services/inference`.** `G-DUR-b`'s census (`g_dur_test.go:512` `declaredProducers`)
  is `cmd/scd` + `services/guard`; a new writer to the durable channel would red it, correctly.
- **Not add a `Timeout`** to the reasoning client. Neither row is about it, a real model turn is slow, and
  a number invented to look thorough is a frozen mechanism nobody measured.
- **Not fix `H-b53-2`** (`io.ReadAll` unbounded, `ollama.go:151`). DEFERRED by r51 §3 as the same shape as
  `24SPILL-P2`, which is DEFERRED TO DAVE. Recording the sighting, not closing it.
- **`git add` by explicit path.** Five untracked `drive-unmanned-*.log` files are in the tree and `git add -A`
  has swept the reviewer's untracked gates into a builder commit twice.
- **Commit only when quiescent** — no `./gates/...` run in flight (r51's own §5.4).

---

## HOLES

*(Filled as they are found. This section is the highest-value thing this pass produces.)*

- **`H-b54-1` — the mechanism is now DUPLICATED in two packages and nothing in the tree observes that it
  agrees.** `services/guard`'s `guardHostError` and `services/inference`'s `engineHostError` are the same
  rule written twice. `G-RH-b` asserts the PROPERTY at both, which is the thing that matters — but if one
  copy's rendering drifts (a `%w` added, an `Unwrap` exposed) only `G-RH-b` notices, and only for the arms
  it drives. **The DRY move is blocked by three mutant preconditions, measured in §1, and un-blocking it is
  a reviewer decision, not mine** (re-authoring `gdur-a-*` against a shared home).
- **`H-b54-2` — `Turn`'s transport-error line (`ollama.go:148`) renders `%w` of a `*url.Error`, and no arm
  of `G-RH-b` drives it.** With `CheckRedirect` in place the URL it carries is one this package composed
  from its own configuration, so it is outside `core/opaque`'s perimeter by that package's own definition —
  and the accepted sibling does exactly the same (`content_ollama.go:78`, `"call guard: %w"`). **But it is
  an error composed on a host-failure path that this unit's matrix does not cover**, and a future transport
  error carrying host-chosen bytes would be invisible to both gates.
- **`H-b54-3` — `G-RH-a`'s census counts `http.Client` COMPOSITE LITERALS, which makes "construct your
  client in one shared, correct place" a gate violation.** That is the right call for the roster's honesty
  and I am not asking for it to change; the note is that the census's detector and the DRY reflex point in
  opposite directions, and the next builder will hit the same wall. Worth stating in the contract so it is
  declined for the measured reason rather than re-derived each time.
- **`H-b54-4` — MY FIX ROTTED ONE MUTANT, MEASURED AND HANDED BACK:
  `gates/durable-channel/mutants/gdur-b-a-new-package-starts-logging.sh`.** Its second `perl` anchors on
  the exact line `24SPILL-P9` told me to delete. **Its own PARTIAL self-check caught it correctly** (the
  import lands, the call does not) rather than letting an unused import red `G-DUR-b` on a compile error.
  **It is the reviewer's file and I have not touched it** (`docs/03` §3; the runner says so itself).
  **And the re-authoring is more than a re-point — see `REPORT` §4, it is now a SHARPER mutant.**
- **`H-b54-5` — a mutant that still APPLIES can still have a STALE REASON, and nothing looks.**
  `gdur-a-the-hosts-whole-body-back-in-the-error.sh` applies and reds; its executable anchors are all in
  `services/guard`. But its justification for being *"a real, shippable defect"* is the prose *"`services/
  inference/ollama.go` composes the reasoning engine's WHOLE non-200 body into an error in exactly this
  shape, **today**, and prover pass 82 cleared it CONDITIONALLY"* — **which I have just made false.** The
  mutant is sound; the argument that earned it is now citing evidence that no longer exists. This is the
  r45/r46 law (*a gate's NON-assertion rests on a justification nothing re-examines*) one level down, at
  the mutant, and `--verify-applies` is structurally blind to it because it asks only whether the anchor
  matches.

# REPORT — builder round b51: `24SPILL-P5` and `24SPILL-P4` fixed, both gates GREEN

*Builder round b51, 2026-08-01. Parent `9a345b8d`. Commits `6b321488` (TODO), `e35470f8` (`24SPILL-P5`),
`a6d01dfb` (`24SPILL-P4`). Directed by `REVIEW-r48-24SPILL-P1-P3-accept-24SPILL-P4-P5-gate.md` §7.*

---

## 1. THE TWO FIXES

### `24SPILL-P5` — the value left the struct (`core/opaque`)

`fmt.Formatter` was **a wall exactly one method wide.** `fmt.printValue` consults `Formatter` only when
`value.CanInterface()`, which is false for a field reached through an unexported name; `fmt` then falls to
reflection, and `reflect.Value.String()` reads an unexported string field perfectly well. So whether a
mission-derived value was withheld depended on **the field visibility of somebody else's struct.**

A method cannot be the wall, so **the value is no longer in a field**: `Ref` holds it in a **closure**.
Reflection over a func yields a code pointer, and a closure's captured variables are not reachable through
`reflect` at all — the routes nobody enumerated are safe *by construction* rather than by `fmt`'s good
manners. This is the shape the prover measured as satisfiable; the choice of mechanism was left to me and I
took the one it measured, because "reflection cannot reach it" is a stronger sentence than "every printer
we thought of asks first".

Three decisions inside that, each of which could have gone the lazy way:

- **No derived counts are stored.** A `bytes int` field would be read by the same reflection that used to
  read the string, and the LENGTH of a document path is not nothing. `Format` computes the count at render
  time, so it exists only in the rendering that was asked for.
- **`Format` does not call `Reveal`.** Every caller of `Reveal` is a disclosure and the name is the audit; a
  `Reveal` inside the package's own renderer would make a grep for disclosures return a line that is not
  one. There is a private `plain()` with two callers.
- **`Format`/`String` stay, and are demoted in their own comment.** They are what makes the withheld form
  legible — the count and handle resolution (B) promises the operator. They are no longer the guarantee, and
  the comment now says so, because the next reader's mistake would be the one this round fixed.

**Declared cost:** `Ref` is now **NON-COMPARABLE** (`==`, map key → compile error). Checked before committing
to it: nothing in the tree compares a `Ref` or keys a map by one.

### `24SPILL-P4` — the corpus read path composes its failures where the identity is born (`services/knowledge`)

**A PERIMETER DEFINED OVER CALL SITES IS BLIND TO A VALUE THAT ARRIVES WRAPPED IN AN ERROR.** b50 (me,
last round) swept `cmd/scd` for mission-derived values passed as FORMAT ARGUMENTS and closed the class at
two sites. It could not see the third, because it is not a format argument — it is an error string built in
a library package and printed whole by a caller with no idea what is inside it.

So the fix is one package earlier, which is `H-b50-7`'s *"at their source types"*: **`chunkSources` composes
its own failures, because it is the function that HOLDS the chunk id**, and `Retrieve` returns them as they
came. The old shape had the caller naming the chunk with `out[i].ID` in scope and a `%q` to hand. The new one
gives the read path a single failure type (`corpusReadError`) whose only slot for an identity is one it
withholds — so the composed-by-hand form is now the odd one out.

**All three of `chunkSources`' exits are covered, not just the one the gate printed** (query, scan,
`rows.Err()`). A fix at one site is a hypothesis about a class, and the gate only exercised one of the three.

## 2. THE ORDER WAS LOAD-BEARING, AND HERE IS THE MEASUREMENT THAT PROVES IT

P5 first, P4 second. P4's fix puts an identity behind an `opaque.Ref` **inside an error struct's unexported
field** — which is precisely the container P5 is about. Fixing P4 first would have built the second floor on
the defect. Measured on the finished tree:

```
%#v -> &knowledge.corpusReadError{op:"loading the per-source locators of a chunk",
       ref:opaque.Ref{reveal:(func() string)(0x1046b4be0), handle:"c3bffdf3ff67c8c6"},
       err:(*errors.errorString)(0x7081a1a9c570)}
```

Reflection walks straight through `corpusReadError`'s unexported `ref` field into `Ref`'s own unexported
fields — **and finds a code pointer and a handle.** Before `e35470f8` that same route printed the value.
The production path is clean too, through the real wrapper `cmd/scd/verbs_prod.go:144` uses:

```
wrapped: scd: queryAwareRetrieve: knowledge: loading the per-source locators of a chunk
         [mission-derived value withheld (24SPILL-P1): 20 bytes, 1 line(s), handle=c3bffdf3ff67c8c6]:
         no such table
```

## 3. GATE STATE — AND THE ARMS, NOT THE PASS (r39)

| gate | at HEAD `9a345b8d` | now |
|---|---|---|
| `G-OPQ-a` | **RED** — 128 of 246 informative cells disclose | **GREEN** |
| `G-OPQ-b` | GREEN (control I had to not break) | **GREEN** |
| `G-KSP-a` | **RED** — 1 of 16 faults leaks | **GREEN** |

**`G-OPQ-a`: the denominator is unchanged.** 246 informative cells and 128 in the UNEXPORTED-field family,
**before and after**. The green is not bought by cells going uninformative — the control still bites in
exactly the cells it bit in when it was red. That is the number that matters and it is why I recorded it.

**`G-KSP-a`: the error count is unchanged.** 11 of 16 injected faults produced an error from the product
before the fix and **11 do after**, so the green is not bought by suppressing the error. The formerly-leaking
cell still says which operation failed and how (`no such table: corpus_chunk_source`); only the identity is
withheld. The gate's own control stayed green — 3 chunks, 4 harvested identities, the fixture document's
name among them — which is the clause that would have caught me making the error clean by making the chunk
anonymous.

## 4. ROT — MEASURED DIFFERENTIALLY, AND I INTRODUCED EXACTLY ONE

`--verify-applies` over all **58** units with a `mutants/` directory, at HEAD and again at the parent in a
clone, sets diffed:

```
parent 9a345b8d : 14 ROTTED lines (11 distinct mutants)
HEAD            : 15 ROTTED lines (12 distinct mutants)
diff            : gates/operator-log: goplog-c-opaque-renders-the-value.sh: ROTTED
```

The other 11 are the **r46 census's standing debt** — six in `gates/L3/l33`, five in `gates/guard-output` —
unchanged and still owed. **I did not repair them and they are not mine to repair.**

### The one I rotted, diagnosed to the line (⚠️ REVIEWER'S PEN, NOT MINE)

`gates/operator-log/mutants/goplog-c-opaque-renders-the-value.sh` makes two `perl -pi` substitutions:

| | targets | at HEAD |
|---|---|---|
| 1 | the `fmt.Fprintf` format-string line | **STILL MATCHES** (`opaque.go:141`, unchanged) |
| 2 | `\t\tlen\(r\.value\), r\.lines\(\), r\.handle\)` | **DOES NOT MATCH** — the line is now `len(v), lines(v), r.handle)` (`opaque.go:142`) |

**It is a PARTIAL application, which is worse than a clean rot**, and only the mutant's own `grep -qF`
self-check catches it: `perl -pi` does not fail on a non-matching substitution, so without that check the
file would have been left with a 4-verb format string and 3 arguments. The self-check did its job — the
fail-safe is sound, and I am reporting the rot rather than the runner.

### ⚠️ AND THE RE-AUTHORING IS NOT THE WHOLE OF WHAT IS OWED — THE MUTANT HAS BEEN DEMOTED

This is the part I most want read. **Before b51, `Ref.Format` WAS the wall, so a mutant that made `Format`
print the value was mutating the guarantee. After b51 it is not.** `Format` is the legible rendering on the
direct routes; the guarantee is the absence of a reflectable field. Consequences:

1. A re-authored `goplog-c-opaque-renders-the-value` **still earns its place** — "put the value back for
   diagnosability" is an unchanged and entirely realistic pressure, and it still reds `G-OPLOG-c`.
2. **But it no longer covers the class it used to headline.** The new way to break `core/opaque` is to put
   the value back into a struct field. That mutation leaves `G-OPLOG-c` **GREEN** — the two production call
   sites render a `Ref` directly, `Format` is consulted on that route, and the withheld form still prints.
   **Nothing in the exam would see it except `G-OPQ-a`.**
3. So `gates/opaque` needs mutants of its own, and it can have them now: **a mutant cannot be written
   against a RED gate (r38's law), and `G-OPQ-a` was red until this round.** The one that proves the unit
   earns its existence is `24SPILL-P5` as it shipped — revert `Ref` to a `value string` field with `Format`
   reading it — because it should make `G-OPQ-a` RED while leaving `G-OPLOG-c` GREEN. **That isolation is
   the argument for the unit, and it is currently asserted by nobody.** I have not written it.

## 5. THE COMMANDS I RAN

```sh
# baselines, BEFORE any edit
go test -tags gate -count=1 ./gates/opaque/            # FAIL: 128 of 246 informative cells disclose
go test -tags gate -count=1 ./gates/knowledge-spill/   # FAIL: 1 of 16 faults leaks

# after
go test -tags gate -count=1 -v ./gates/opaque/           # ok — 246 informative, 128 UNEXPORTED, 0 leaks
go test -tags gate -count=1 -v ./gates/knowledge-spill/  # ok — 16 cases, 11 errored, 0 leaks
go test -count=1 ./core/opaque/                          # ok (9 tests)

# rot, per unit over all 58 units with mutants/, HEAD vs a clone at the parent
for u in $(find gates -type d -name mutants | sed 's#/mutants$##'); do
    sh scripts/mutants.sh --verify-applies "$u"; done

# behavioural rot: every gate unit importing either changed package, plus the effect observer
go test -tags gate -count=1 -p 1 ./gates/{L1.2,L2.2,L2.4,SPINE/s6,bounded-read,knowledge-spill,opaque,\
provision-reopen,record-wiring,zeroize-plaintext,zeroize-staging,operator-log,L2.3,L1.3}/...   # all ok
go test -tags 'gate livegate' -count=1 -p 1 ./gates/L1.3/...   # FAIL: G1.3m — PRE-EXISTING, see §7
go test -tags gate -count=1 -p 1 ./gates/D0/                   # ok  287.633s
go test -tags gate -count=1 -p 1 ./gates/antipattern/          # A03 RED = 14 (expected); A04, A05 PASS
go build ./... && go vet ./core/opaque/ ./services/knowledge/  # clean
gofmt -e -l core/opaque/ services/knowledge/store.go           # clean
```

**A03 = 14, unchanged.** Nothing I added is exported: `corpusReadError`, `corpusReadFailure`, `plain` and
`lines` are all unexported, and the `Ref.lines()` method I removed was too.

## 6. THE CLASS SWEEP, SO IT IS NOT RE-DERIVED

Every `fmt.Errorf`/`errors.New` in `services/knowledge` that composes an identifier, traced:

- **`store.go:530` — the member. FIXED**, and moved into `chunkSources` where the id is born.
- **`store.go:290, 306, 314, 334, 343, 352, 359, 362`** — all `%q` of `e.ID`, and all on the **record append**
  path, not the corpus read path. **Measured, not assumed: an envelope ID is 16 bytes of `crypto/rand`
  (`cmd/scd/verbs.go:558`), with no content dependency at all**, so it is outside `core/opaque`'s perimeter
  by that package's own definition. Not touched, and the reason is a measurement rather than a scope call.
- **`Retrieve`'s other exits** (`:474` TopK, `:502` `retrieve:`, `:511` scan, `rows.Err()`) — no identifier in
  scope. `:502` has the operator's QUESTION in scope one frame up; that is `H-b51-1`.
- **`staged_read.go`, `sealed_open.go`, `staging_shred.go`, `seal_db.go`** — daemon-composed staging/scratch
  paths, exempt by the perimeter's own definition (they exist identically on a blank box). Unchanged.

---

## 7. HOLES

**`H-b51-1` — the operator's QUESTION reaches the same channel, and nothing has decided whether it should.**
`store.go:502` wraps a driver error produced from an FTS `MATCH` expression built out of `q.Text` — what the
operator asked. It is **not** in `G-KSP-a`'s detector (which searches identifiers harvested from returned
chunks) and **not** in `24SPILL-P1`'s enumeration ("paths, filenames, chunk and document IDs"). But
`core/opaque`'s own perimeter sentence covers a value *"determined by the operator's corpus **or mission**"*,
and a question about a classified corpus plainly is. **This is `H-r48-1` (the mission LABEL) one row over,
and it is the same undecided question with the same shape: the perimeter as WRITTEN and the perimeter as
ENUMERATED disagree.** I have not fixed it, because fixing it picks the answer, and an error that cannot say
which query it choked on is a real diagnostic cost. Operator's, alongside `H-r48-1` — and they should
probably be answered together, because one sentence governs both.

**`H-b51-2` — ⚠️ A SEVENTH ROUTE TO A GREEN VERDICT THAT NEVER RAN, and I hit it.**
`sh scripts/mutants.sh --verify-applies gates` prints `mutants: no mutants directory at …/gates/mutants` and
**exits 0**. The rot check over the whole tree reads as a clean pass while checking nothing. I only noticed
because I had already found a rot per-unit and the tree-wide run reported zero. The working form is one unit
per invocation. This belongs with the six in `operational-gotchas.md`, and it is the runner's, not mine.

**`H-b51-3` — the gate that closes the class has frozen the shape of the class's durable fix.**
`gates/knowledge-spill/CONTRACT.md` §3 freezes `Chunk{ID, DocID, Provenance string}`, and `gates/known-set`
§4 already froze the `DroppedChunk` half. `H-b50-7`'s durable fix — those identifiers becoming `Ref`s at
their source types — now requires **two** units to be reopened rather than one, and it was the same
identifiers both times. Not an objection to either gate: both freezes are right for what they own, and the
reviewer names the reshape as an operator/queue decision in `gates/opaque` §6. **Recorded because the
decision got more expensive this round and nothing else would say so.**

**`H-b51-4` — what I built for `24SPILL-P4` is a TYPED ERROR, NOT A WALL, and I will not describe it as one.**
`Chunk`'s identifiers are frozen `string`s, so the compiler does not carry this the way it carries
`opaque.Ref`. A contributor can still write `fmt.Errorf("... %q", c.ID)` in this package tomorrow and nothing
will stop them. What the fix buys is that the ordinary way to report a failure about a chunk no longer has a
slot for its name, so the leaking form is now the deviation rather than the default. **That is weaker than
`24SPILL-P1`'s mechanism and the difference is exactly `H-b51-3`.**

**`H-b51-5` — `Ref` is now non-comparable and no gate says whether that is allowed.**
`gates/opaque/CONTRACT.md` §3 freezes the surface as `Wrap`, `Handle`, `Reveal` and "no exported fields, at
any time, ever" — comparability is not mentioned in either direction. Nothing in the tree compares a `Ref`
today (checked), so this is not a live problem; it is a property a future caller could depend on and be
surprised by. The honest answer if one needs it is `Handle()`, which is equal within a process iff the
values are, and which is the audited route.

**`H-b51-6` — `corpusReadError` carries the identity in an unexported field with no accessor.**
`gates/knowledge-spill`'s contract explicitly allows "the identity in a typed field a caller must ask for by
name". I did not export one, because nothing needs it and a dead export is `24REC-P4`'s shape and an A03 row.
If a caller ever legitimately needs it, the export is the moment to re-read this line — **the seat is
deliberately empty rather than filled in advance.**

**`H-b51-7` — `G-OPQ-a`'s detector knows verbatim and hex, not base64.**
A route that base64s a struct's strings would be scored clean in both columns and the cell reported
UNINFORMATIVE, silently losing a route — the exact failure mode clause 2 exists to prevent, one encoding
over. No such route is in the matrix today (`json.Marshal` of a `Ref` is `{}` because it has no exported
fields, which is also what makes the "no exported fields, ever" clause enforced *in effect* by the
`json.Marshal × bare value` cell). It would start mattering the day a `Ref` held `[]byte`. Reviewer's.

**`H-b51-8` — three files in `services/knowledge` are not `gofmt`-clean, pre-existing and not mine.**
`record_chain.go`, `seal_crypto.go`, `sealed_open.go`, last touched by `2cf103d3`. `store.go` is clean. This
is `H-r48-6`'s 33 files under `gates/` with a sibling under `services/`; nothing in the exam looks at it, and
`gofmt -l` exits 0 either way.

**`H-b51-9` — `gates/L1.3` is RED under `livegate`, and it is `24GROUND-P2`, not my rot.**
`TestG13m_GroundingIsNotASingleDraw` — an OPEN·BUILDER row the reviewer gated deliberately red
(`REVIEW-24RUN-P13-accept.md` §4). The deterministic half of `gates/L1.3` is green. Naming it so the next
round does not spend a pass rediscovering that a red livegate gate is the finding rather than damage.

---

## 8. WHAT I THINK IS WRONG IN THE GATES — nothing, and that is worth one sentence rather than none

I looked for it, because both contracts were **authored after the code existed** and each says so in its own
§0, which is the condition under which a gate most often just re-describes what it read. Neither does:
`gates/opaque` derives its case list from the row's matrix and **deliberately omits `Format` and `String`
from the frozen surface** — had it asserted `Format` exists, it would have been green on the defect *and*
would have forbidden the fix I just landed, and I would have had to argue with it. `gates/knowledge-spill`
names no table, no function and no error string, and its "two whens" clause is the reason it is red at all.
**Both gates constrained me and neither described me**, which is the only test of an after-the-code contract
that means anything.

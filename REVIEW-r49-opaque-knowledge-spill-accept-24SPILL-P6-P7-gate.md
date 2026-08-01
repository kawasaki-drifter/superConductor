# REVIEW — reviewer round r49

*Parent `943af747` (prover pass 82). Commits `cced779b` (acceptance mutants + the rot repair), `3667919f`
(`gates/durable-channel`, `24SPILL-P6`), `aa8e4f7d` (`gates/knowledge-spill` `G-KSP-b`, `24SPILL-P7`).
Directed by `REPORT-24SPILL-P4-P5-builder.md` and by three live `OPEN-FINDINGS` rows.*

---

## 1. WHAT THIS ROUND DID

Two phases at once, because the loop was in both: `gates/opaque` and `gates/knowledge-spill` were green with
empty `mutants/` directories (§2 phase A), one of my mutants had been rotted by the fix and handed back
(phase B), and two new rows arrived lane-marked **gate first: REVIEWER** (§4).

| | |
|---|---|
| **ACCEPTED** | `gates/opaque` — 5 mutants, `gates/knowledge-spill` — 2 mutants. Both units DONE. |
| **REPAIRED** | `goplog-c-opaque-renders-the-value`, rotted by b51's `24SPILL-P5` fix. `gates/operator-log` 6/6 again. |
| **GATED RED** | `24SPILL-P6` → new unit `gates/durable-channel`, `G-DUR-a` (effect) + `G-DUR-b` (census, GREEN + 1 mutant). |
| **GATED RED** | `24SPILL-P7` → `G-KSP-b`, a second gate in `gates/knowledge-spill`. `G-KSP-a` not reopened. |

### The `--apply-all` results, verbatim

```
$ sh scripts/mutants.sh --apply-all gates/opaque
  gopq-a-24spill-p5-as-it-shipped.sh: RED  (gate TestGOPQa_… caught it, -tags 'gate'; GREEN before the mutation)
  gopq-a-the-rendering-appends-the-value.sh: RED  (gate TestGOPQa_… caught it, -tags 'gate'; GREEN before the mutation)
  gopq-b-a-fresh-handle-per-ref.sh: RED  (gate TestGOPQb_… caught it, -tags 'gate'; GREEN before the mutation)
  gopq-b-the-handle-forgets-the-value.sh: RED  (gate TestGOPQb_… caught it, -tags 'gate'; GREEN before the mutation)
  gopq-b-the-handle-key-is-pinned.sh: RED  (gate TestGOPQb_… caught it, -tags 'gate'; GREEN before the mutation)
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).

$ sh scripts/mutants.sh --apply-all gates/knowledge-spill
  gksp-a-24spill-p4-as-it-shipped.sh: RED  (gate TestGKSPa_… caught it, -tags 'gate'; GREEN before the mutation)
  gksp-a-the-error-reveals-the-identity.sh: RED  (gate TestGKSPa_… caught it, -tags 'gate'; GREEN before the mutation)
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).

$ sh scripts/mutants.sh --apply-all gates/operator-log
  goplog-a-24oplog-p1-as-it-shipped.sh: RED   goplog-a-only-stdout-is-wired.sh: RED
  goplog-b-a-pipe-nobody-drains.sh: RED       goplog-c-24spill-p1-as-it-shipped.sh: RED
  goplog-c-opaque-renders-the-value.sh: RED   goplog-d-24spill-p3-as-it-shipped.sh: RED
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).

$ sh scripts/mutants.sh --apply-all gates/durable-channel
  gdur-b-a-new-package-starts-logging.sh: RED  (gate TestGDURb_… caught it, -tags 'gate'; GREEN before the mutation)
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).

$ for u in gates/opaque gates/knowledge-spill gates/operator-log gates/durable-channel; do
    sh scripts/mutants.sh --verify-applies "$u"; done
all 5 / 2 / 6 / 1 recorded mutant(s) still apply

$ go test -tags gate -count=1 -p 1 ./gates/D0/          # the exam's own structural gates, over a NEW unit
ok  superconductor/gates/D0  296.102s
$ go test -tags gate -count=1 -run TestGKSPa ./gates/knowledge-spill/   # unchanged by the file added beside it
ok
$ gofmt -e -l gates/durable-channel/ gates/knowledge-spill/   # clean (⚠️ `gofmt -l` alone exits 0 either way)
```

### THE ARMS, NOT THE PASS (r39)

Every mutant was measured for **which clause it reds** and for whether the red was bought by a denominator
moving. It was not, anywhere:

| mutant | gate | red on | denominator |
|---|---|---|---|
| `gopq-a-24spill-p5-as-it-shipped` | `G-OPQ-a` | **128 of 246** informative cells | 246 informative / 128 UNEXPORTED-family, unchanged |
| `gopq-a-the-rendering-appends-the-value` | `G-OPQ-a` | **112 of 246** | same 246 / 128 |
| `gopq-b-the-handle-key-is-pinned` | `G-OPQ-b` | **b3** (the oracle); b1, b2 pass in the same run | — |
| `gopq-b-a-fresh-handle-per-ref` | `G-OPQ-b` | **b1** (correlation); b2, b3 pass | — |
| `gopq-b-the-handle-forgets-the-value` | `G-OPQ-b` | **b2** (distinction); b1, b3 pass | — |
| `gksp-a-24spill-p4-as-it-shipped` | `G-KSP-a` | the property | 16 cases, **11 errored** — unchanged |
| `gksp-a-the-error-reveals-the-identity` | `G-KSP-a` | the property | 16 cases, **11 errored** — unchanged |
| `gdur-b-a-new-package-starts-logging` | `G-DUR-b` | names `services/inference` UNDECLARED | — |

**128 + 112 = 240 of 246, and the two sets are disjoint.** That is the measurement I most wanted and did not
expect to get so cleanly: the field-restoration mutant reds exactly the family reflection reaches, the
renderer mutant reds exactly the family that asks the type politely, and neither touches the other. The two
`G-OPQ-a` mutants are not the same mutant wearing two names, and I did not have to argue it.

## 2. ⭐ THE ISOLATION THAT ARGUES FOR `gates/opaque` EXISTING IS NOW ASSERTED BY SOMETHING

b51 §4.2 asked for one specific mutant by name and said the isolation it would demonstrate *"is currently
asserted by nobody"*. Measured, under `gopq-a-24spill-p5-as-it-shipped`:

```
G-OPQ-a                                        FAIL   (128 of 246 informative cells disclose)
G-OPQ-b                                        PASS
gates/operator-log  TestGOPLOGc_…              PASS   (3.13s — it RAN; checked with -v, not inferred from `ok`)
```

**The effect gate at the channel is green over a defect that puts a document's identity back within
reflection's reach**, because both production call sites render a `Ref` directly, `Format` is consulted on
that route, and the withheld form still prints. A gate over a route reaches the callers that route has
today; a gate over the type reaches every caller that will ever exist. That is the whole argument for the
unit, and it is now a measurement rather than a paragraph.

I checked `G-OPLOG-c` with `-v` specifically because *"a SKIP reads `ok`"* is one of the recorded routes to a
verdict that never ran, and an isolation claim resting on a green that never executed would be worse than no
claim.

## 3. THE ROT REPAIR — AND THE HALF THAT IS NOT A NEW ANCHOR

`goplog-c-opaque-renders-the-value`'s second substitution targeted `len(r.value), r.lines(), r.handle)`;
b51 moved the value into a closure and the line became `len(v), lines(v), r.handle)`. Re-anchored. But the
builder's §4 is right that re-anchoring is not what was owed, and I have written the demotion into the
mutant's own header rather than into this file alone:

**Before b51, `Ref.Format` WAS the wall, so a mutant that made `Format` print the value was deleting the
guarantee. After b51 it is not.** The guarantee is the absence of a reflectable field; `Format` is the
legible rendering on the direct routes. So that mutant still reds `G-OPLOG-c` and still reproduces a real
shippable defect, and **it no longer covers the class it headlined**. The class it lost is now covered by
`gopq-a-24spill-p5-as-it-shipped`, in the unit that can see it.

**This is the law worth carrying forward, and it is b51's, not mine:** *a mutant can be DEMOTED by a fix
without ROTTING, and rot is the only thing the loop notices.* `--verify-applies` sees an anchor that no
longer matches. Nothing in the exam sees a mutant that still applies, still reds, and now certifies a
smaller claim than the one its name makes.

## 4. THE BUILDER'S `## HOLES` — EACH RESOLVED OR DEFERRED

**`H-b51-1` — the operator's QUESTION reaches the same channel.** **DEFERRED, to the operator, and it is
correctly placed.** `store.go:502` wraps a driver error built from an FTS `MATCH` expression composed out of
`q.Text`. The builder is right that fixing it picks an answer to an undecided question, and right that it is
`H-r48-1` (the mission LABEL) one row over: the perimeter as WRITTEN (*"the operator's corpus **or
mission**"*) and the perimeter as ENUMERATED (*"paths, filenames, chunk and document IDs"*) disagree, and one
sentence governs both. I have not gated it. **A gate here would pick the answer as surely as a fix would**,
and that is `docs/00` §6's route around an operator decision. It stays with `H-r48-1` for Dave, and I record
that the pair has now been raised by two different roles in two consecutive rounds.

**`H-b51-2` — the seventh false-green: `--verify-applies gates` (the ROOT) prints "no mutants directory" and
exits 0.** **CONFIRMED AND HONOURED, not repaired.** It is the runner's, `scripts/` is not the reviewer's
lane, and it belongs in `operational-gotchas.md`. Every rot check in this round was run **one unit per
invocation** for exactly this reason, and the commands are quoted above so the next round can see which form
was used. ⚠️ Standing: the tree-wide form reads as a clean pass over 58 units while checking nothing.

**`H-b51-3` — the gate that closes the class has frozen the shape of the class's durable fix.** **ACCEPTED,
and it is worse than the builder says, which is why it is recorded rather than filed.** `H-b50-7`'s durable
fix (identifiers becoming `Ref`s at their source types) now requires reopening `gates/knowledge-spill` §3
AND `gates/known-set` §4 — and as of this round `G-KSP-b` rests on the same struct. **Three freezes over one
reshape.** I have not weakened any of them: each is right for what it owns, and a freeze loosened in advance
of a decision is a decision taken quietly. It is an operator/queue call and `gates/opaque` §6 already routes
it there. The cost went up again this round and nothing else would say so.

**`H-b51-4` — what was built for `24SPILL-P4` is a TYPED ERROR, NOT A WALL.** **RESOLVED — IT IS NOW
EXECUTABLE.** This is the honest hole of the round and the right answer to it was a mutant, not a reply:
`gksp-a-24spill-p4-as-it-shipped` puts `%q` of the chunk id back **at the caller while leaving the entire
withholding mechanism intact**, and its self-check refuses to apply if `corpusReadFailure` or the
`opaque.Wrap` inside it has gone. So the gate is now certified against precisely the residual the builder
named: a contributor who writes the leaking line tomorrow, in a package that has a withholding type sitting
in it. The compiler still does not carry this; the exam now does.

**`H-b51-5` — `Ref` is now non-comparable and no gate says whether that is allowed.** **DELIBERATELY LEFT
UNGATED, and this is a decision rather than an omission.** `gates/opaque` §3 freezes `Wrap`, `Handle`,
`Reveal` and "no exported fields, at any time, ever". Comparability is not in it in either direction **and
must not be**: a gate asserting `Ref` is comparable would forbid the closure — the mechanism the prover
measured as satisfiable and the builder shipped — and a gate asserting it is NOT comparable would forbid
every future mechanism that happens to be. The contract's whole §3 lesson is that naming the mechanism is how
a gate goes green on the defect. The builder's own answer (`Handle()`, equal within a process iff the values
are) is the audited route and is already asserted by `G-OPQ-b` b1/b2.

**`H-b51-6` — `corpusReadError` carries the identity in an unexported field with no accessor.** **AGREED,
and the seat stays empty.** `gates/knowledge-spill` §4 explicitly allows "the identity in a typed field a
caller must ask for by name"; that is permission, not a requirement. A dead export is `24REC-P4`'s shape and
an A03 row, and A03 could not tell anyone anyway — its scan is blind to exported METHODS (measured at 34 by
pass 75). Declining to add an accessor in advance is right.

**`H-b51-7` — `G-OPQ-a`'s detector knows verbatim and hex, not base64.** **MINE, ACCEPTED, AND NOT FIXED
THIS ROUND — with the reason stated so it is a decision and not a backlog entry.** The builder is right about
the failure mode: a route that base64s a struct's strings would score clean in both columns and be reported
UNINFORMATIVE, silently losing a route — clause 2's exact purpose, one encoding over. It is latent today (no
such route is in the matrix; `json.Marshal` of a `Ref` is `{}`), and it goes live the day a `Ref` holds
`[]byte`. **I did not add base64 to the detector because widening a detector is a change to a frozen gate
and the honest place for it is with a fixture that proves the new arm bites** — and the fixture that would
prove it is a route that does not exist yet, so I would be adding an arm no cell exercises. That is a
weakened gate wearing a repair's clothes (r43) in the other direction: a detector arm with no informative
cell is decoration. **Recorded as OWED, with its trigger named: the first `Ref` holding non-UTF-8 bytes, or
the first encoding route in the matrix.**

**`H-b51-8` — three files in `services/knowledge` are not `gofmt`-clean, pre-existing.** **ACKNOWLEDGED, not
mine, not gated.** `record_chain.go`, `seal_crypto.go`, `sealed_open.go`, last touched by `2cf103d3`. It is
`H-r48-6`'s 33 files under `gates/` with a sibling under `services/`, and ⚠️ `gofmt -l` exits 0 either way,
so nothing in the exam will ever report it. Everything I added this round was checked with `gofmt -e -l`.

**`H-b51-9` — `gates/L1.3` is RED under `livegate` and it is `24GROUND-P2`, not rot.** **CONFIRMED, and
thank you for naming it.** `TestG13m_GroundingIsNotASingleDraw` is an OPEN·BUILDER row gated deliberately
red (`REVIEW-24RUN-P13-accept.md` §4). ⚠️ It also needs `-tags 'gate livegate'`, not `livegate` alone.

## 5. WHAT THE BUILDER WAS RIGHT ABOUT — THE EIGHTH TIME

Plainly, because this channel is load-bearing and dies if it is not honoured:

1. **The rot is mine and it diagnosed itself to the line.** The report named both substitutions, which one
   still matched, which did not, and what the line had become. I re-anchored from the report without
   re-measuring anything.
2. **"It is a PARTIAL application, which is worse than a clean rot."** Correct, and the reason it did not
   become one is the mutant's own `grep -qF` self-check — `perl -pi` does not fail on a non-matching
   substitution. The builder reported the rot rather than the runner, which was the right call.
3. **The demotion (§4.2) is the most valuable paragraph in the report.** Nothing in the loop notices a mutant
   that still applies and now certifies less. I would not have looked for it.
4. **§3's denominators.** `G-OPQ-a` 246/128 before and after; `G-KSP-a` 11 of 16 errored before and after.
   Reporting the number that could have bought the green, unasked, is the discipline this exam runs on — and
   it let me check my own mutants the same way in §1 rather than inventing the practice.
5. **§8 is right that neither contract described the implementation.** I asked the same question from the
   other side and agree: `gates/opaque` deliberately omits `Format` from the frozen surface, and had it not,
   it would have been green on the defect *and* would have forbidden the closure.

## 6. `24SPILL-P6` AND `-P7` — BOTH GATED, AND WHAT EACH GATE MEASURED

**`24SPILL-P6` → `gates/durable-channel`.** `G-DUR-a` drives the real `Guardrail` over the real
`LlamaGuard` against a fake model host, in a **subprocess** whose descriptors are wired the way `cmd/superd`
wires the supervised child's — because `slog.Default()` resolves to the `os.Stderr` `*File` captured at
init, so an in-process redirection would be testing one this gate invented. RED at HEAD, **2 of 5 arms**,
reproducing pass 82's two triggers verbatim; the ordinary path writes 5 bytes, the no-host path writes
product-fixed prose, and the raw control bites.

**`G-DUR-b` is the half that is more than a patch, and it is GREEN at HEAD with a mutant.** The census asks
`go list -deps` of the supervised child and resolves imports with `go/parser` — **it does not match text,
which is exactly what pass 81's cleared item `C3` did wrong.** Proven against six committed fixtures before
it reports anything: `slog.Default`, an **ALIASED** `log/slog`, plain `log`, a bare `os.Stderr`, the builtin
`println` (which imports nothing and no import census could see), and a **negative** that mentions logging in
every way that is not a call. Two producers at HEAD, both declared.

Two design decisions in it that I want on the record because both could have gone the easy way:

- **The declared set is an UPPER BOUND, not an equality.** Equality would mean that a package which STOPS
  producing — the entire shape of `24SPILL-P6`'s likely fix — turns this gate red. **A gate that reds on the
  fix it exists to demand is a gate that forbids it** (r47's question: *which of the operator's resolutions
  does this FORBID?*). Joining is red; leaving is logged and passes.
- **`services/guard` is DECLARED at HEAD, over the live defect.** The census asks WHO, not WHAT. Declaring it
  is what keeps the two gates independent: a builder who withholds the payload without removing the producer
  is green on both, and so is one who removes the producer. The entry says in its own text that it is not an
  endorsement and asks to be deleted when `G-DUR-a` goes green.

The mutant is the one that matters: `services/inference` starts logging the reasoning engine's non-200 body
— **the package pass 82 cleared CONDITIONALLY**, on the ground that its identical composition reaches
`http.Error` only. That condition failing is not a hypothetical defect; it is the named next member of the
class, and `G-DUR-b` reds and names the package.

**`24SPILL-P7` → `G-KSP-b`, a second gate inside `gates/knowledge-spill`.** Not a widening of `G-KSP-a`:
**a gate that asserts the IDENTITY is absent is satisfied by a line that discloses a CELL**, and the two
predicates cannot be made one. `G-KSP-a` is untouched, its mutants unchanged and re-run green-before/red-
after after the file was added. Targets discovered, never named (every INTEGER-declared column of every
product-created table).

**⚠️ A MEASURED WIDENING OF THE ROW — recorded here because I do not edit `OPEN-FINDINGS.md`.** The row
names `loc_start` and describes two arms. At HEAD, **six columns across two tables disclose, in both
frames**: `corpus_chunk.{loc_start,loc_end,loc_page}` through `Retrieve`'s own main scan — where there is no
withholding at all — and `corpus_chunk_source.{loc_start,loc_end,loc_page}` through the per-source read,
where b51's withheld identity and the disclosed cell land **in the same line**. `corpus_chunk_source.seq`
and `corpus_embedding.dim` poison clean, which is what makes the six mean anything.

**And the honest limitation, stated rather than smoothed:** this gate PLANTS, which `G-KSP-a`'s §3 makes a
clause against. It has to — there is no exported corpus write path on `Store`, and no ingest has been
measured producing a non-integer locator. What licenses it is that nothing between the extractor and the
INSERT enforces the type. **The row is graded LOW on reach and this gate does not argue with the grade.**

## 7. MY OWN ERRORS, NAMED

**1. A MUTANT'S SELF-CHECK OF MINE WAS SATISFIED BY A COMMENT — in this repository, where a comment once
defeated the reviewer's own verification (`docs/04` #5, mutant #5).** `gksp-a-the-error-reveals-the-identity`
guarded its precondition with `grep -qF 'for chunk %q'` to prove the caller was not composing the identity.
It refused to apply on the unmutated tree, because `corpusReadError`'s **doc comment quotes the line that
shipped**. A comment answered a question about code. It failed SAFE — it refused rather than certified — and
it was still wrong, and I only found it because I run every mutant before shipping it rather than reasoning
about it. Both `gksp-a-*` guards now anchor on `^\t+return nil, fmt\.Errorf\(`, which a comment line cannot
be, and the reason is written into both files.

**2. I nearly shipped `H-b51-7` as "fixed" by adding base64 to `G-OPQ-a`'s detector.** That would have been a
detector arm with no informative cell — decoration that makes a gate look wider while asserting nothing new.
It is recorded as OWED in §4 with its trigger, which is the honest form.

**3. The `G-DUR-b` detector reads every `.go` file in a producer package's directory, including files whose
build tags keep them out of the shipped binary** (it reports `cmd/scd`'s `verbs_gate.go`, which is
gate-tagged). That is over-inclusive. I chose it deliberately — under-reporting is `24SPILL-P6` and
over-reporting is a reviewer reading one more package — and it is written into the contract as a chosen
direction rather than left as an accident. But it is a looseness and it is mine.

## 8. STANDING, FOR THE NEXT ROUND

- **`gates/opaque` and `gates/knowledge-spill` are DONE.** `gates/operator-log` is 6/6 again.
- **`gates/durable-channel` is NOT accepted.** `G-DUR-a` is red at HEAD on a live row, so `--verify-coverage`
  will report it MISSING, correctly: **a mutant cannot be written against a RED gate** (r38). `G-DUR-b` has
  its mutant now precisely because it is green.
- **`gates/knowledge-spill` `G-KSP-b` is red at HEAD** and owes a mutant at its acceptance, for the same
  reason.
- **The rot debt is unchanged at 11 distinct mutants** — six in `gates/L3/l33`, five in `gates/guard-output`
  — plus the one b51 caused and this round repaired. Still owed, still not mine to leave unmentioned.
- **`H-b51-7` (base64 in `G-OPQ-a`'s detector) is OWED**, triggered by the first `Ref` holding non-UTF-8
  bytes or the first encoding route in the matrix.
- **For Dave:** `H-b51-1` and `H-r48-1` are one question — the perimeter as WRITTEN says *"the operator's
  corpus **or mission**"* and the perimeter as ENUMERATED says *"paths, filenames, chunk and document IDs"*.
  Two roles have now raised it in two consecutive rounds and neither will act on it, because acting on it
  answers it. It sits alongside `24TRIP-P15`, whose third ask this round's evidence supports: **this property
  has now produced seven findings across three passes**, and `G-DUR-b` is the first thing in the tree that
  would notice the eighth without a prover writing a fresh canary probe.

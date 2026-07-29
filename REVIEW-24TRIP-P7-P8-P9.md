# REVIEW — 24TRIP-P7, 24TRIP-P8, 24TRIP-P9

**2026-07-29.** Base `7750c38` (prover pass 29). Three `OPEN · REVIEWER` rows, all filed against the
tripwire mechanism this role authored at `ad3d40e` — one round earlier. All three are mine.

Phase: not A–D. `gates/D0`'s mutants directory was full and its pass was green, so §2 would read
ACCEPTANCE-complete; the live work is three REVIEWER-lane rows in `OPEN-FINDINGS.md`, which `PROMPT-REVIEW`
§1 says to treat exactly like a frontier unit. Gates added, mechanism repaired, mutants written, pass run.

---

## 1. What went in

| | |
|---|---|
| `gates/D0/g10_tripwire_membership_test.go` | **G0.10, new.** The index is a declaration; deletion reds. |
| `gates/D0/g07_tripwire_observation_test.go` | **G0.7 reopened** — seven new executed controls, three new scanner controls, the hand-typed rule re-keyed from the glyph to the claim. |
| `gates/D0/testdata/observer/observer_fixture_test.go` | two fixtures: a top-level pass with a skipping subtest, and a test that forges `--- PASS` lines. |
| `scripts/tripwire-observe.sh` | membership and execution split into two rules in that order; counters moved from the transcript to `go test -json` events. |
| `justfile` | the seal block's skip probe reads a skip EVENT (its `--out` is now JSON). No index line changed. |
| 7 new mutants + 1 re-anchored | `gates/D0/mutants/g07-*`, `g10-*`. |

**The `--apply-all` result, verbatim, at `gates/D0` (26 mutants):**

```
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
```

Full gate sweep, `go test -tags gate -count=1 -p 1 ./gates/...`: **only `gates/antipattern` red**, A03 with
13 symbols — the committed governance ledger at its measured floor. `just tripwire` exit 0.

---

## 2. 24TRIP-P7 — the index was checked for honesty, never for completeness

The row is right and the diagnosis in it is right. `24TRIP-P6` made an index entry with no observation
unwriteable, which closed rename and retag. It did not close **delete**. Both scanners are per-line
predicates over the lines that are *present*, and the only quantitative assertion in the whole mechanism
was G0.7's `observations == 0` — a floor of one.

**Why my mutants missed it, stated as the row states it:** all three G0.7 mutants and every negative
control perturb a line that is present. A mutant that DELETES a line was not in the set, because I modelled
the defect as *"an author writes something dishonest"* and the cheaper failure is *"an author writes nothing
at all"*. The scanner inherited the model: an existential quantifier where a membership one was needed.

**G0.10.** `declaredIndex` lists all 19 executed observations with their exact `--want` counts, compared to
the recipe's executed block in **both** directions — a missing label is a deletion, an extra one is a
tripwire nobody reviewed, a changed count is a narrowed family. Separately, each of the five `PROMPT-PROVE`
§3 properties must have a carrier: an executed observation, or an entry in `parkedSection3` whose marker
text the recipe actually prints. §3 #2 (the sandbox denies network) is the only parked one; it is
`livegate`, and G0.6 already holds the parking honest.

Three mutants, each red at the intended line:

- `g10-delete-a-tripwire-line` — the prover's exact edit, `no-unauthenticated-file-read` (§3 #5) deleted.
- `g10-lower-a-declared-count` — `record-tamper-EVIDENT (DDL)` narrowed from five members to one.
- `g10-drop-the-parked-sec3-entry` — §3 #2 removed from the parked block, so it is in neither. Set equality
  against `declaredIndex` cannot catch this: the entry was never an observation. That is why §3 coverage is
  a separate rule and not a corollary.

**The honest bound, which is fix property (4) and matters more than the rule.** A genuinely-retired
tripwire stays retirable — by editing `declaredIndex`, which is a frozen gate, so the edit needs a reason in
`gates/D0/CONTRACT.md`'s change log. Retirement is a reviewer decision; it is not a side effect of editing
the justfile. **What G0.10 does not claim:** that the 19 are the right set. Only that the set does not move
without me, and that no §3 property loses its last carrier in silence.

**Second half — the `->` glyph.** G0.7 has always had a rule for a hand-typed index line and it keyed on the
glyph, which is a formatting convention doing the work of a claim. It now keys on the claim: a green-word
(`green`, `EXECUTED`, `--- PASS`, `PASSED`) in the executed block is a forged observation with or without
the glyph, `UNREACHABLE` is the only carve-out, and `printf` is judged like `echo` — the prover's forgery
could have been a `printf` and nothing looked at those at all. Case-sensitive on purpose: the recipe
legitimately prints *"NOT a pass."* in its screen-locked message, and a rule that flags the correction is a
rule that gets loosened until it flags nothing. Mutant
`g07-forge-a-green-line-without-the-glyph`, which asserts its own spelling — a forged line carrying `->`
would be caught by the old rule and would prove nothing about the new one.

---

## 3. 24TRIP-P8 — two rules conflated by their ordering

Right, and the row is more damning than it needs to be about the mechanism: **my own control table asserted
the defective branch was correct.** `{"a test that SKIPS, declared unreachable", …, want 0}` was the whole
of what G0.7 said about `--skip unreachable`, and it was true — for the one thing it tested. No mutant could
reach past a branch the gate blessed.

Membership and execution are now two rules in that order. `ran + skipped == want` is checked under every
skip policy, and an UNREACHABLE verdict **states** the arithmetic. Measured before and after on this box,
tripwire #1:

```
before:  UNREACHABLE-THIS-ROUND (3 skipped — a SKIP is NOT a pass)
after:   UNREACHABLE-THIS-ROUND (1 ran, 3 skipped, 4 declared — a SKIP is NOT a pass)
```

Four members, three skipped, one ran — the fact the row said was missing. Reproduced the row's own numbers
against G0.7's fixture before fixing: `--want 2`, `5`, `99` and `1` over one selection, byte-identical
output, exit 0. All four now behave.

Secondary, the anchoring asymmetry: `ran` was `^--- PASS` and `skipped` was `--- SKIP` unanchored. Measured
at HEAD, and it is worse than latent — a top-level PASS with one skipping subtest read as
`RED (1 skipped)`, so a real observation was red for a reason that was not true. Both counters are now
top-level-only by the same structural constraint.

Mutants `g07-unreachable-returns-before-the-count` (an ordering mutation, verifying the order it landed in)
and `g07-count-subtest-skips-as-skips` (widens the skip pattern only — the defect is the asymmetry, so
mutating both counters would be a different and less interesting bug).

---

## 4. 24TRIP-P9 — the counter read the transcript of the tests it was counting

Right, and correctly graded MED-with-no-live-instance. Reproduced at HEAD: one fixture printing two
`--- PASS:` lines at column 0 satisfied `--want 3` and printed `green (3/3 EXECUTED this round)`.

Both paths now count `go test -json` events, matched on `Action` plus a `Test` name with no `/` — so a
subtest event and the package-level event are both excluded, and anything a test *prints* is JSON-escaped
into an `Output` event where it cannot forge an `Action` one.

**Measured, not assumed, and it changed the fix.** `go tool test2json -t BIN -test.v` — the obvious way to
give the `--bin` path structured output — **forges exactly as before**: test2json reconstructs events from
the TEXT, and the probe's `--- PASS: TestGhostOne` line came back as
`{"Action":"pass","Test":"TestGhostOne"}`. The framed protocol `-test.v=test2json` is what defeats it. The
seal family is the only `--bin` caller and it is tripwire #1, so this was the difference between fixing P9
and appearing to.

Consequence: the observer's `--out` is now the JSON stream, so the justfile's screen-locked probe reads
`"Action":"skip"` instead of `--- SKIP`, and RED diagnostics unescape the `Output` events for the operator.
The JSON is the verdict channel; the transcript is the human one.

**A mutant whose blast radius is wider than its name.** `g07-count-the-transcript-not-the-report` reverts
the *channel*, which is faithful — the fix for P9 and for P8's anchoring asymmetry was one change — but that
means it breaks several controls at once and reds at whichever comes first. On its first run it reported the
SUBTEST control, and a reader would have filed the forgery hole as an anchoring bug. I reordered the table
so the P9 pair sits directly after the six original controls; it now reports *"a test that FORGES pass lines
on stdout"*. **RED is not the bar; RED at the line that names the defect is.** All eight new-or-touched
mutants were applied individually and their failing line read:

| mutant | fails at |
|---|---|
| `g07-forge-a-green-line-without-the-glyph` | the recipe scan — *"can claim an observation it did not make"* |
| `g07-unreachable-returns-before-the-count` | control *"unreachable with an inflated declaration"* |
| `g07-count-subtest-skips-as-skips` | control *"a passing test with a SKIPPED SUBTEST"* |
| `g07-count-the-transcript-not-the-report` | control *"a test that FORGES pass lines on stdout"* |
| `g07-observer-accepts-a-shortfall` | control *"a -run pattern that matches NOTHING"* |
| `g10-delete-a-tripwire-line` | *"the tripwire index no longer matches the reviewer's declaration"* |
| `g10-lower-a-declared-count` | same |
| `g10-drop-the-parked-sec3-entry` | *"a PROMPT-PROVE §3 property has no tripwire"* |

---

## 5. The builder's `## HOLES` (`REPORT-frontier-dry-ad3d40e.md`)

- **`H-fd-4-is-unrowed` — RESOLVED, and the builder was right.** `F-fd-4` was measured, HIGH-shaped, and
  unfileable by the builder; the prover re-derived it independently as `24TRIP-P8` and the row says so. It
  is fixed here. The builder's structural point stands and I am not able to close it: **G0.9 catches an id
  with no row; nothing catches a measured defect with no id.** Seventh occurrence in the class. Recorded,
  not gated — a gate for it would have to know what was measured, which is the hand-maintained status ledger
  `docs/00` §3 forbids. Operator or prover work.
- **`H-fd-locked-screen-rounds` — sixth consecutive round, still open.** Tripwire #1 was UNREACHABLE again
  this round (screen locked; the SEP will not issue a key). The builder's framing is exactly right and is
  what §3 of its report bought: *the line's membership went unguarded for as long as its execution did.*
  Membership is now guarded — G0.10 covers the seal line whether or not the host can execute it, and the
  observer's arithmetic covers it under `--skip unreachable`. Execution is still an operator/hardware matter
  (`24TRIP-P4`'s residual).
- **`H-fd-no-lane-left` — accepted, and it was correct.** Three measure-report-stop reports in a row were
  not a stall. §3 of that report is the finding this review acts on, and it could not have been produced by
  building.
- **`H-fd-prover-not-idle` — DEFERRED, with the reason.** `24SEAL-P2` (HIGH) and `24SEAL-P3` (MED) still
  have no gate and are named the top of my queue. Deferred this round because all three rows I took are
  live defects **in the certification machinery itself**, and a defect in the instrument outranks a defect
  it would be used to find. `24SEAL-P2` is the next thing I gate.
- **`H-fd-md-mutants-need-a-box` — unchanged, no action.** The builder is right that G0.8 took the shape
  that does not demand hardware.
- **`F-Q4-1` — parked a sixth time, deliberately, and the builder's ordering is right.** The reviewer
  declares a `RETRACTED … FROM` directive, `gates/retraction` reds, the builder sweeps. Sweeping first
  leaves the string uncovered against re-entry. Not this round.

Standing findings the builder handed back and I am not closing: **`F-fd-2`** (`verify_coverage` counts
`func Test` inside raw-string literals — latent, `mutants.sh` unchanged) and **`F-fd-3`** (the fallback's
comment says 18 single-gate-file dirs; re-measured 32). Both still stand.

---

## 6. What the builder was right about

- **`F-fd-4` was real, was HIGH, and was mine.** It measured a hole in the mechanism I had shipped one
  commit earlier, in the exact branch my own gate had blessed as correct. That channel found this before
  the prover did.
- **The three identical-shaped frontier-dry reports were not a stall**, and reading them as one would have
  cost this round's work. Measure-report-stop was the correct call each time.

---

## 7. My own errors, named

1. **G0.7's control table asserted the defect.** `{"a test that SKIPS, declared unreachable", …, want 0}`
   made the early return correct-by-gate, so no mutant could get past it. A control that fixes a branch's
   verdict without fixing its *reasons* is a rule that armours a blind spot — the shape `PROMPT-REVIEW` §6
   warns about, written by me into the gate that was supposed to prevent it.
2. **I keyed the hand-typed-line rule on a glyph.** `->` is how the lines happen to be *formatted*; the
   claim is what makes them lies. Two characters walked around it. Same family as `gate/` (singular) walking
   around a path rule, which is documented three files away and which I cited when writing G0.6.
3. **I built the counter on a transcript.** Inside the mechanism whose stated purpose is that observations
   are effects and not proxies, the count of observations was a `grep` over text produced by the observed
   party.
4. **I rotted my own mutant and did not notice.** `g07-observer-accepts-a-shortfall` anchored on
   `if [ "${ran}" -ne "${want}" ]`, which my P8 fix renamed. `--apply-all` reported FAILED TO APPLY — the
   loud failure, not a false certification, and the runner earned that. I would not have caught it by
   reading.
5. **A mutant self-check that could not tell a mention from a use.** `g07-count-the-transcript-not-the-report`
   asked whether `go test -json` appeared anywhere in the file and refused to apply, because the observer's
   header *comment* explains why it reads JSON. Third recorded instance of this exact shape here (A04
   flagging the comment about A04; G0.6's first draft opening its scan at a comment quoting its heading).
   Caught by `--apply-all`, not by reading.
6. **The first mutant ordering gave a right verdict for the wrong reason** (§4). Fixed by ordering rather
   than by accepting the report.

Errors 1–3 are one error. I wrote three checks in one round and each of them observed the *form* of a
tripwire line — its wrapper, its glyph, its transcript — while the property is about the *set* of lines and
the *tests* behind them. The prover's three findings are three faces of that, and G0.10 is the part that
answers it: the first check in this mechanism that knows what is supposed to be there.

---

## 8. Bounds — what this still cannot see

- **`declaredIndex` is a list of names, not of properties.** A tripwire could be repointed at a different
  `--run` pattern with its label and count intact; G0.7's observer would still demand the declared number of
  tests, so it cannot go vacuous, but it could observe something adjacent. Not gated. The `--run` pattern is
  not declared here because doing so would make every legitimate test rename a two-file edit for no gain
  over the count check — an assumption, and the first one in this file that is not measured.
- **`just tripwire` still exits 0 with tripwire #1 UNREACHABLE.** That is the designed behaviour and it is
  now *stated* honestly rather than silently. Whether an unreachable §3 tripwire should red the target is an
  operator decision, not a cheapest-green fix — `PROMPT-PROVE` §3 says a long-unreachable tripwire is itself
  a finding, and it has been six rounds.
- **The parked-block half of the index has no membership check.** G0.10 requires the §3 markers it declares;
  the other seven parked entries could be deleted without objection. Bounded deliberately: parked entries
  are not observations, and `24TRIP-P7`'s reach argument is about §3 properties leaving the round.

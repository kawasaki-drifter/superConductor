# REVIEW r196 — `G-DISP-f` acceptance mutant pass, widen the census for `24DISP-P2`, record `24WALR-P1`'s hole

**HEAD at start:** `23fb78068` (PROVER PASS 190). Pinned unit per `ops/conductor/ADDENDUM.md` §4:
`H-L57-2` (the ask-dispatch seam) — `R3-1`/`R3-2` are blocked on the operator's next dogfood
observation, `H-L57-1` is blocked on the operator applying `D-15`'s prepared diff, `L5.7-R2` is
builder-lane (SwiftUI ROUND 2). `H-L57-2` was the only pinned finding with live reviewer-lane work
this round, and it is exactly what `gates/ask-dispatch` (r195's `G-DISP-f`) and the two fresh prover-190
findings continue.

## 1. `G-DISP-f` acceptance mutant pass (`24DISP-P1`'s own scheduled next step)

`OPEN-FINDINGS.md`'s `24DISP-P1` row named the two mutants owed at acceptance verbatim:
`census-narrowing-regresses` and `overfit-to-the-fifteen`. Wrote both against the 15-row census the
builder greened at `2704336fd`:

- **`mutants/g-disp-f-census-narrowing-regresses.sh`** — reverts `calculationSignal` to its pre-fix
  shape (`\s*` instead of `\s+` around the operator; unrestricted `\bcalculate\b`/`\bcompute\b` with no
  digit-proximity requirement). `sh scripts/mutants.sh --apply gates/ask-dispatch/mutants/g-disp-f-census-narrowing-regresses.sh`:
  **RED** — `GREEN (gate ... caught it ...; GREEN before the mutation)`. Certified.
- **`mutants/g-disp-f-overfit-to-the-fifteen.sh`** — reverts the SAME general clause AND adds a literal
  15-row lookup table (`overfitFifteen`) that special-cases exactly `G-DISP-f`'s fixture strings to
  `answer`. `sh scripts/mutants.sh --apply gates/ask-dispatch/mutants/g-disp-f-overfit-to-the-fifteen.sh`:
  **GREEN** — the gate stayed green under the mutation; the runner classifies this **VACUOUS**.

**This is not a failed mutant pass.** `CONTRACT.md` §3 pre-registered this exact outcome in writing
before the mutant was written: *"if this mutant is indistinguishable from a correct fix by `--apply-all`,
that is itself a recorded hole (§2), not a false pass."* I ran it, got the predicted result, and recorded
it as the finding it is — the runner's word, taken at face value, not argued around. It is also, measured
independently, the exact gap `24DISP-P2` (prover pass 190) found with fresh vocabulary the same day: a
15-row census only has to stop matching those 15 strings, not the underlying shape.

**Build note (recorded for whoever writes the next multi-line mutant on this box):** this box's `/bin/sh`
is bash 3.2.57 (2007, arm64-apple-darwin — Apple ships no newer bash for licensing reasons). It
mis-parses a single-quote character inside a heredoc body when that heredoc sits inside `$(...)` command
substitution (`X=$(cat <<'EOF' ... EOF)`) — confirmed by bisection, not assumed: a heredoc with no
apostrophe in its body parses fine in that position; the identical heredoc with one apostrophe throws
`unexpected EOF while looking for matching` `'`. The existing five mutants in this unit sidestep this
entirely by using single-line marker replacement instead of heredocs, which may be why the pattern never
surfaced before — but `overfit-to-the-fifteen`'s fixture table needed verbatim multi-line text including
apostrophes (`"what's referenced..."` is one of `G-DISP-f`'s own real rows). Fix used: redirect the
heredoc to a temp file (`cat > "$tmp" <<'EOF' ... EOF`) and read it back with `$(cat "$tmp")` — the plain
redirect form does not trip the bug. Not filed as a finding (it is a known-old-bash quirk, not a product
defect), but worth knowing before assuming a heredoc script "should just work" here.

## 2. Widened `G-DISP-f` for `24DISP-P2` (gate-the-next-round, not acceptance)

`24DISP-P2` (prover pass 190) measured that the narrowing fixed its own 15 rows but not the underlying
shape: 6/8 fresh, disjoint rows still misrouted (spaced-hyphen page/revision/build ranges satisfy the
new whitespace requirement; `compute`/`calculate` co-occurring with a hardware-ID digit satisfies the new
digit-proximity requirement without the digit being the verb's arithmetic object). `CONTRACT.md` §2 had
already named the fix shape for exactly this case: *"widen G-DISP-f's fixture set... rather than expect
one narrowing round to close an open-ended phrasing space in one pass."*

Widened `gates/ask-dispatch/g_dispatch_seam_test.go`'s `realisticPlainQuestions` from 15 to 21 rows,
adding `24DISP-P2`'s own 6 misrouted rows verbatim. Re-ran: **RED, 6/21 misrouted** — reproducing
`24DISP-P2`'s measurement exactly, the original 15 unaffected. This is a legitimate "gates frozen"
exception on the CONTRACT's own pre-registered terms (same shape as `G-DISP-f`'s own addition against
`24DISP-P1` — no mechanism named, only the observable outcome widened). `CONTRACT.md` §1/§1a/§3/§4
updated with the widening and its reasoning.

**Side effect worth naming:** the widened census also closes the exact blind spot
`overfit-to-the-fifteen` demonstrated — an implementation hardcoded to the original 15 now fails the 6
new rows by construction. I did not re-run either `G-DISP-f` mutant against the widened (now honestly
RED) census this round — a mutant pass against an already-RED gate is INCONCLUSIVE by the runner's own
baseline rule, and I confirmed that by trying it (`INCONCLUSIVE — the gate was already failing on the
UNMUTATED tree`) before recognizing the sequencing error and backing off. Both mutants will be re-run at
the next acceptance, once the builder greens the widened census, alongside at least one new mutant
targeting whichever residual cause the fix addresses structurally.

**Unit is now reopened, same as it was after `G-DISP-f`'s first authoring** — `G-DISP-a`–`e` and the
original 15-row half of `G-DISP-f` all stay green (confirmed unaffected by the widening); only the 6 new
rows are red. Builder work unblocked; `OPEN-FINDINGS.md` `24DISP-P2` moved to `OPEN · BUILDER lane`.

## 3. `24DISP-P1` — closed (delegated)

This row's own ask (author `G-DISP-f`, get it built, run its acceptance mutants) is done: gate authored,
builder greened it, mutants written and run with the predicted/licensed result. The underlying
misrouting AXIS is not fully closed — that is `24DISP-P2`'s job, tracked as its own row, not reopened
here. `Status` closure exercised under the standing `docs/00` §6 delegation (`OPEN-FINDINGS.md` rules
§, re-verified against the row's own evidence per that rule, not asserted from a report), labelled
`delegated`.

## 4. `24WALR-P1` — recorded, not gated

Lower severity (LOW-MED) than `24DISP-P2` (MED); per `ops/conductor/ADDENDUM.md` §4 work-selection rule
a lower-severity finding's continuation never outranks a higher-severity actionable one, so this was
worked second, after `24DISP-P2`'s gate was written and confirmed red. The finding: `chunkDocIDs`
inherits the pre-existing `Retrieve{TopK: MaxLimit}` (1000-chunk) cap shared with the ask-time resolver,
which `gates/worthalook-resolve/CONTRACT.md` §1's RESOLVES half promises unconditionally with no
corpus-size caveat. Not reproduced live (prover pass 190 named this explicitly — TRACED not DRIVEN,
constructing a >1000-chunk corpus was out of scope). Took the CONTRACT-documentation fix shape (option
(a) of the finding's own "shape of the fix") rather than the code-change shape (option (b), a
per-citation targeted lookup) — recorded reviewer's-call reasons: (i) writing a code fix is not this
role's job; (ii) forcing a new gate would need a >1000-chunk live fixture the finding itself says was not
built, and inventing one to make a point would be manufacturing evidence, not measuring it; (iii) the
already-accepted unit's own gate/mutant record (`REVIEW-r194`, 2/2 RED) is untouched by this — adding a
hole is the named legitimate exception to "gates frozen," not a reopening. `gates/worthalook-resolve/CONTRACT.md`
§3/§5 updated. `OPEN-FINDINGS.md` `24WALR-P1` closed (delegated) on that basis; reopen if a >1000-chunk
corpus is ever observed live.

## 5. Where the builder was right

`REPORT-24DISP-P1-ask-dispatch-builder.md`'s own HOLES named `overfit-to-the-fifteen` as "the intended
check on whether this generalizes past the 15 rows or merely happens to satisfy them" and explicitly
said *"I did not write that mutant... and cannot self-certify against it."* That is exactly what
happened when I ran it — the builder correctly anticipated the shape of its own gap before the mutant
existed to demonstrate it, and declined to claim a certainty the narrowing round hadn't earned. Recorded
so that channel stays honoured.

## 6. Errors of mine, named

Tried to run the widened `G-DISP-f`'s full `--apply-all` immediately after widening the census, before
committing the widening as its own step — the runner correctly flagged this as `SELF-MUTATION` (my own
uncommitted gate-dir edit sitting alongside each temp-committed product mutant) for the `a`–`e` mutants,
and `INCONCLUSIVE` for the `f` mutants (the widened gate is honestly RED pre-builder-fix, so a mutant
pass against it certifies nothing). No product code or gate content was harmed — the runner restored the
tree correctly each time — but it was a sequencing mistake: widen-and-leave-red is a "gate the next
round" act, not an "acceptance" act, and the two should not have been attempted back-to-back without a
commit boundary between them.

Also initially wrote both new mutant scripts using `VAR=$(cat <<'EOF' ... EOF)`, which does not parse on
this box's bash 3.2 whenever the heredoc body contains a single quote — see §1's build note. Caught by
running `sh -n` before the first `--apply`, not left for the runner to discover.

## 7. Verification

```
sh scripts/mutants.sh --apply gates/ask-dispatch/mutants/g-disp-f-census-narrowing-regresses.sh   # RED
sh scripts/mutants.sh --apply gates/ask-dispatch/mutants/g-disp-f-overfit-to-the-fifteen.sh        # GREEN/VACUOUS (predicted)
CGO_ENABLED=1 go test -tags gate -run TestAskDispatch -v ./gates/ask-dispatch/   # G-DISP-f RED, 6/21, a-e unaffected
sh scripts/citations.sh --check      # violations=0 (cited=364 resolving=359)
sh scripts/lineage.sh --check        # violations=0, files=388
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/   # ok
git status --short cmd/scd/verbs.go  # clean after every mutant apply
```

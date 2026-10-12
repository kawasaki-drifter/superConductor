# REVIEW r269 — accept `gates/grounding-contradiction-wire` (`G-CWP`), `CWP-3` mutant pass

## Orientation

HEAD at session start: `3a34a0c18` (builder: "update G-CWP TODO -- CWP-3 fix done, mutant pass owed to
reviewer"). All four `G-CWP` arms green at HEAD (`CGO_ENABLED=1 go test -tags gate -count=1
./gates/grounding-contradiction-wire/...` → `ok`). Phase A per the reviewer prompt (§2): gates green,
acceptance owed. `gates/grounding-contradiction-wire/mutants/` was already present, untracked, containing
one mutant (`gcwp-revert-wire-prob.{sh,gate}`) — leftover, uncommitted work from an earlier session, dated
before this one started. `CONTRACT.md` §5 names four owed mutants; only one existed.

## What I did

**Wrote the three remaining mutants CONTRACT §5 names:**

1. `gcwp-poison-unconditionally.{sh,gate}` (§5 item 2) — replaces `sentenceContradicts`'s whole body with
   an unconditional `return true`, reproducing `CWP-2`'s own named failure mode directly (refuse on any
   second sentence) rather than just asserting it can't happen.
2. `gcwp-delete-precondition.{sh,gate}` (§5 item 3) — deletes the `sharesTopicalContent` precondition
   entirely, reverting to the bare `lab == LabelContradiction && prob >= v.Threshold` check `CWP-3` was
   filed against.
3. `gcwp-entity-only-precondition.{sh,gate}` (§5 item 4) — narrows `sharesTopicalContent` to the naive
   "shares a capitalized/proper-noun entity" mechanism (`extractEntityWords`, `entityGuard`'s own
   extraction, reused on the refusal side) that `CWP-3`'s own prose names as insufficient.

All three constructed by reading `api/grounding/support.go`'s `sentenceContradicts`/`sharesTopicalContent`/
`extractEntityWords` directly (CONTRACT §3 permits reading at acceptance — the gates are frozen). Each
verifies its mutation against CODE (grep/python3 checks on the post-mutation source), not comments, same
discipline `gates/grounding-backend-parity` and `gates/grounding-frame-precision` both establish for this
unit.

**Fixed a bug in the pre-existing `gcwp-revert-wire-prob.sh`** (not mine originally — found broken when
run). Its precondition check used `grep -c "${anchor}"` where `${anchor}` contains a literal `[best]` —
unescaped in POSIX basic regex, a bracket expression is a one-character class, not literal brackets, so
`grep` never matched the real line (`return labels[best], probs[best], false, nil`) and the mutant failed
to apply with "FAILED TO APPLY — the mutation did not take," even though the line is present verbatim and
the mutant's actual Python-based replacement logic (which uses literal `str.count`, unaffected) was fine.
Fixed by changing that one `grep -c` to `grep -cF` (fixed-string matching) — a one-line, minimal fix, not a
rewrite; the two other `grep` calls in that script already correctly escape `\[best\]` and were untouched.

**Named a discrepancy in `CONTRACT.md` §5 item 3's own text, rather than silently correcting it.** As
written, item 3 predicts "`G-CWP-ctl`/`G-CWP-ctl-genericword` must both go RED while `G-CWP-neg`/`G-CWP-ctl`
stay green" — `G-CWP-ctl` named in both the RED half and the stay-green half of the same mutant's verdict,
which cannot both be true of one gate run. `CONTRACT.md`'s own change-log entry 2 already measured, directly
and independently of this mutant, that `client.Entails` on `G-CWP-ctl`'s own pair returns
`LabelContradiction` at `prob=0.91` — so deleting the precondition that currently shields that row
necessarily flips it to wrongly-poisoned too, exactly like `G-CWP-ctl-genericword`. I read the "stay green"
half as a duplication typo for `G-CWP-sanity` (which calls the Entailer directly, bypassing
`sentenceContradicts`, and so cannot be touched by this mutation either way) and wrote the mutant's
predicted-effect comment to match the measured, actually-possible behaviour, with the discrepancy recorded
in the mutant script's own header rather than hand-editing the frozen `CONTRACT.md` text. Measured, not
assumed: running the mutant confirms `G-CWP-ctl` and `G-CWP-ctl-genericword` both go RED, `G-CWP-neg` and
`G-CWP-sanity` stay green.

## `--apply-all` result, verbatim (final run, after the `grep -cF` fix)

```
gcwp-delete-precondition.sh: RED  (gate TestGroundingContradictionWire caught it, -tags 'gate'; GREEN before the mutation)
gcwp-entity-only-precondition.sh: RED  (gate TestGroundingContradictionWire caught it, -tags 'gate'; GREEN before the mutation)
gcwp-poison-unconditionally.sh: RED  (gate TestGroundingContradictionWire caught it, -tags 'gate'; GREEN before the mutation)
gcwp-revert-wire-prob.sh: RED  (gate TestGroundingContradictionWire caught it, -tags 'gate'; GREEN before the mutation)
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
```

Ran in the foreground to completion, one sweep, per the protocol. Tree confirmed clean (`git status
--short`) before and after. Gate re-confirmed green at HEAD after the pass:
`CGO_ENABLED=1 go test -tags gate -count=1 ./gates/grounding-contradiction-wire/...` → `ok`.

**`gates/grounding-contradiction-wire` (`G-CWP`, `24GROUND-P44`, `24GROUND-P51`/`D-35`'s `CWP-3`
companion) is ACCEPTED.**

## Integrity checks

```
sh scripts/citations.sh --check   → CENSUS: cited=429 resolving=424 declared=0 violations=0
sh scripts/lineage.sh --check     → LINEAGE: files=423 json-bindings=12 violations=0
go test -tags gate -run TestG09 ./gates/D0/  → ok
```

## The builder's HOLES

The builder's `TODO-grounding-contradiction-wire-builder.md` HOLE #1 (operator provisioning needed to
rebuild/repoint the real-entailer artifact) was already resolved by `D-31`/`D-33` and the `gates/entail-pin/`
mechanism before this round — nothing new owed from it. The builder's round-4 report (no new work) is
accurate as of its own writing; this round's acceptance is the unblocking event for the next one.

## The builder was right about

Re-confirming the builder's own round-4 observation that `gates/grounding-frame-class` (`GFRCw`) is a
pre-existing, already-logged red (`24CONF-P37`/`24GROUND-P47-READING`), not a new finding — did not
re-route it or duplicate the filing.

## My own errors, named

The leftover `gcwp-revert-wire-prob.sh` mutant (presumably authored by me or a prior reviewer context in
an interrupted session) shipped with a regex-escaping bug that would have made the mutant pass silently
fail to apply forever, every round, until someone actually ran `--apply-all` to completion instead of just
writing the script and trusting it. That is exactly the "your report is not evidence" / "run it, don't
read it" discipline this role exists to enforce on itself — caught only by actually running the sweep.

## Next

Per the `KEEP THE BUILDER FED` directive: continuing in this same session to gate the next pinned unit
(`L3.7`, thread memory) now that `G-CWP` is accepted and the builder has no other reviewer-gated work
ahead of it.

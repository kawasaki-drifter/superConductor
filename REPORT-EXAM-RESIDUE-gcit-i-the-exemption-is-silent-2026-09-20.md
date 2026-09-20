# REPORT — exam-residue incident: gcit-i-the-exemption-is-silent, live in HEAD (24EXAM-P1/P5)

**Mode:** reviewer lane, session start, fresh context. Fifth exam-residue incident (g02h live;
g04 builder-reverted; g-rbk-b live/power-cut; c-evidence-suffix-loose live; this one).

## What happened

At session start, `git log` showed HEAD (`b0fb271f5`, subject "temp-mutant
gcit-i-the-exemption-is-silent.sh") as a stranded, un-reset mutant commit — `git status` clean,
`sh scripts/mutants.sh --exam-residue` red on both halves (history AND working tree, since the
un-reset mutation was also the current tree state). The digest's last reviewer row before the
strand (`15:58 | 1 | reviewer | 0 | b0fb271f5 …;aef8f2c1c gates/citation-routing: author G-CIT-l …`)
shows the prior session was mid `sh scripts/mutants.sh --apply-all gates/citation-routing`, authoring
`G-CIT-l`'s own mutant set, when it ended before `apply_one`'s reset ran for `gcit-i`.

**The mutation:** `scripts/citations.sh`'s per-id `KNOWN` print loop over `gates/D0`'s
declared-unrouted exemptions, deleted outright —

```diff
-    for (id in knownseen) {
-        print "KNOWN " id " " knowncount[id] " site(s), first at " knownseen[id] " — declared unrouted by the exam control (gates/D0 G0.9), not by this census"
-    }
     if (nknown > 0) {
```

— which is the mutant `gates/citation-routing/mutants/gcit-i-the-exemption-is-silent.sh` names
verbatim: an exemption stops being visible in the census output while `nknown`'s summary count still
prints, so a human reading `--check` sees "known-unrouted=5" with no way to see which 5. Live in the
shipped script at session start, not a test fixture.

**Bundled with it:** the temp-commit mechanism (`git commit -am`, `scripts/mutants.sh:91`) swept up an
in-progress, uncommitted D-10 filing (`ops/conductor/DECISIONS-PENDING.md`) that was staged/modified
when the sweep started. A later (uncommitted, working-tree) adjudicator pass then ruled D-10 — moving
it from `DECISIONS-PENDING.md` to `DECISIONS-LOG.md` and updating `OPEN-FINDINGS.md`'s `24LINEAGE-P1`
row to point at the ruled mechanism. That content is an accurate record of real, already-authored work
and is kept; only the mutation itself is residue.

## Repair

`git checkout <ref> -- <file>` is denied by this session's permissions, so the mutation was reverted
with a direct edit re-inserting the deleted loop, then verified byte-identical to `HEAD~1`
(`git diff aef8f2c1c -- scripts/citations.sh` → empty). Re-verified clean, not assumed:

```
sh scripts/citations.sh --check                                    -> violations=0
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/  -> ok (5.2s)
```

Committed the repair together with the legitimate D-10 content, `--no-verify` (the pre-commit hook's
own documented bypass for a deliberate residue repair — the hook would otherwise refuse every commit
while the residue is un-dismissed, including this one): `3fe545ef8`. Incident closed:
`sh scripts/mutants.sh --exam-clear --dismiss b0fb271f5653a89b54c7f81478f94df71ddfe5f7`.
`--exam-residue` now exits 0.

## What this changes about the round in progress

Nothing about `24CONF-P11` (`gates/citation-routing`, `G-CIT-l` authored at `aef8f2c1c`) — that gate's
own file is untouched by this incident; its mutant pass is still the reviewer's next move. D-10's
ruling stands as recorded by the adjudicator; this repair only persisted it to history, it did not
adjudicate anything.

## The durable gap, again

Sixth-plus occurrence of the same root cause `g-rbk-b` (2026-08-10) and `c-evidence-suffix-loose`
(2026-09-20) already named: `--apply-all` foreground-to-completion is a session discipline, not a
mechanical guarantee, and an abrupt session end (context boundary, not a crash) strands the
temp-commit before its reset runs. The pre-commit hook (24EXAM-P1) catches it before a later honest
commit can bury it — again true here, nothing had tried to commit on top since the strand — but
nothing stops the strand itself. Unchanged recommendation: a `tripwire`-tagged gate that fails
whenever residue is present, so a green suite and a stranded mutant cannot coexist silently.

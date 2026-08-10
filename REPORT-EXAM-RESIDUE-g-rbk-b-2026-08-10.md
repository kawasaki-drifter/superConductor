# REPORT — exam-residue incident: g-rbk-b, power-cut-stranded, live in HEAD (24EXAM-P1 / 24RUN-P11)

**Mode:** ATTENDED, operator-delegate (Claude), at Dave's request after a power cut interrupted a run and
`./drive.sh 12` refused on the residue. Third exam-residue incident (g02h live; g04 builder-reverted; this).
**Durable record** — `scripts/mutants.sh` keeps none of a dismissal.

## What happened

A power cut killed the loop mid-exam. The exam had temp-committed the mutation (`d3e16b22`,
`g-rbk-b-the-membership-test-is-replaced-by-the-structural-reading`) and died before `apply_one`'s reset could
unwind it. A prover out-of-loop pass (`98c3bff8`, pass 111) then committed on top, so `d3e16b22` was BURIED
with the mutation **LIVE in HEAD**, `git status` clean.

**The mutation:** deleted `if derr := certifyImageDeclaresTheMission(db); derr != nil { return derr }` from
`parseCertify` in `services/knowledge/seal_image.go` — so `24SPILL-P36`'s membership certification had **zero
production callers**: the function intact and correct, and unreachable. A real certification hole, invisible to
every ordinary channel.

## Why the D0 fix did not (and cannot) prevent this

The commit-safety guard I added to `apply_one` protects the **reset** path — it refuses to reset when a
concurrent writer's commit is present. A power cut is a `SIGKILL` *before any reset runs*; no in-process guard
can survive it. The `--exam-residue` detector is exactly the safety net for abrupt death, and it fired. D0-fix
and detector are complementary: one prevents the concurrent-writer loss, the other catches the abrupt-death
residue.

## Repair

Restored the deleted check byte-identical to `d3e16b22^` (verified; nothing else in the file changed; builds
clean). `gates/seal-readback` returned to green post-repair (`G-RBK-b` ok). Committed `8872b7df`. Incident
closed: `--exam-clear --dismiss d3e16b22`, clean point now `8872b7df`, `--exam-residue` green.

## The prover pass was sound — it caught its own residue

`98c3bff8` (pass 111) oriented on `d3e16b22` and was NOT fooled by the mutation. It measured that `git status`,
`go build`, `go vet`, `go test`, and the builder's §6.1 coverage census (`130/130, 100 %`) are ALL blind to
the residue, and that only `--exam-residue` and the gate see it — and it filed the residue itself as
**`24EXAM-P1`** with the exact remedy executed here. Its two `24SPILL` findings stand and are KEPT:
- **`24SPILL-P44`** (MED): the §6.1 coverage census calls the detector functions directly, never through
  `parseCertify`/`certifySealedImage`, so it reported `130/130` over product code one statement had been
  DELETED from — a false affirmative about the shipped path, true independent of the mutation (the mutation
  merely exposed it). Its P-c even warns the fix must be behavioural, not a `≥1 caller` grep (`docs/04` #5).
- **`24SPILL-P45`** (LOW): `ReopenCorpus` tests the artefact's byte length, not the corpus's content — a
  well-formed zero-chunk artefact (69 632 bytes) passes `len==0` and is promoted, silently destroying a
  serving corpus. Unrelated to the mutation.

## The durable fix (24EXAM-P1's enforcement half — still OPEN)

This is the THIRD residue, and every time the detector worked and **nothing ran it** until a human invoked
`drive.sh`. `--exam-residue` is an orientation ritual enforced by no hook, no gate, no pre-commit — so a role
(here a prover pass) can orient on, and commit on top of, a residue. The prover's own question is the right
one: *what makes the residue check RUN, rather than be remembered?* Options, cheapest first: a `pre-commit`
hook that runs `--exam-residue` and refuses the commit; the same at the top of every role's entry (not just
`drive.sh`'s round-start); a `tripwire`-tagged gate so a green suite cannot coexist with a residue. Until one
lands, this recurs on every abrupt death. The repair half is discharged; the enforcement half is the work.

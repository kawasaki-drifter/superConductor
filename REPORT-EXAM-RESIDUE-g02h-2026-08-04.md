# REPORT — exam-residue incident: g02h buried live in HEAD (24RUN-P11)

**Mode:** ATTENDED, operator-delegate (Claude), at Dave's request after `drive.sh` refused round 3.
**Durability:** `scripts/mutants.sh` keeps no record of a dismissal, so this file IS the record
(same reason as the prior dismissal noted in `REPORT-TRACKB-SEAL-S1.md`, commit `607ac866`).

## What fired

`./drive.sh` refused to start a round: **HEAD IS AN INTERRUPTED EXAM'S RESIDUE**. The runner's
`--exam-residue` scan (over the range since the last clean point `d9364fb7`) named exactly one
buried temp-commit:

- **`2c917f7b`** — subject `temp-mutant g02h-code-half-ignores-untracked.sh`, BURIED under one honest
  commit, `e590df91` (prover pass 96). `git status` clean over it — the finding, not a symptom
  (24RUN-P11): the mutation lives in a COMMIT, not the worktree.

## The mutation, and that it was LIVE

The temp-commit changed a single line in `scripts/check-gates-protected.sh` (`--code` mode). It made
the protected-path scan SKIP untracked entries:

    - core/*|services/*|api/*|cmd/*|ingestion/*) printf "%s\n" "${p}" ;;
    + core/*|services/*|api/*|cmd/*|ingestion/*) case "${rec}" in "?? "*) : ;; *) printf ... esac ;; # MUTANT g02h

`?? ` is git status's untracked marker, so a NEW untracked file in `core/services/api/cmd/ingestion`
would be invisible to the guard that exists to see it. Verified LIVE: the `MUTANT g02h` marker was
present in both the working tree and the committed HEAD blob, and the diff `2c917f7b^..HEAD` on the
file showed nothing reverted it. Prover pass 96 committed on top without restoring the exam.

## Repair

Restored the one line to its pre-residue form. Verified the file is now **byte-identical** to
`2c917f7b^:scripts/check-gates-protected.sh` (`diff` empty), and zero `MUTANT g02h` markers remain.
`e590df91` never touched this file, so no honest edit was clobbered. Committed at `d51dfb7a`.

## Was the hole exploited? No.

The only commit that sat on top of the live mutation, `e590df91` (prover pass 96), touched three
files and all three are markdown: `AUDIT-FINDINGS-2026-08-04-PROVER96.md` (new),
`AUDIT-LOG.md` (+2), `OPEN-FINDINGS.md` (+2). No code, nothing in a protected tree. A prover pass
writes findings, not source, so the blinded guard admitted nothing while it was blind. Blast radius
is the residue itself.

## Close

Repair verified → incident closed with `scripts/mutants.sh --exam-clear --dismiss 2c917f7b` (a repair
cannot remove the commit from history; the dismissal names it and moves the clean-point bound above
it). `--exam-residue` green afterward; `drive.sh` may resume.

## Note for the loop

The exam that left this residue was interrupted mid-flight (temp-commit made, restore never ran).
`drive.sh` self-logs and refuses to start on residue, which is why this was caught — but the
interruption itself (a session that died after the temp-commit) is the root cause. If it recurs,
the pattern is: `--exam-residue` to name it, `git show <sha>` to read the mutation, repair to the
`<sha>^` blob, then `--exam-clear --dismiss <sha>` + a REPORT like this one.

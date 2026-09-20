# REVIEW r165 — repair a stranded exam-residue commit, accept `G-CIT-k` (`24CONF-P2` REVIEWER half)

**Mode:** reviewer lane, delegated (`docs/00` §6, 2026-09-19), fresh context, session start 2026-09-20.

## 1. What I found at session start

`sh scripts/mutants.sh --exam-residue` reported HEAD (`0cffb2b55`, "temp-mutant c-evidence-suffix-loose.sh")
stranded and live — the prior (auditor) session's `sh scripts/mutants.sh --apply-all gates/lineage-census`
(named in its own in-progress, untracked `AUDIT-CONFORM-2026-09-20B.md`) ended before the reset for this
mutant ran. `scripts/lineage.sh`'s evidence-zone exemption was live-mutated in the shipped script — the
exact-segment case arm (`*-evidence`) widened to a substring match (`*-evidence*`) — which would wrongly
exempt paths like `ops/x-evidence-old/` from the lineage census. `git status` was clean throughout; only
the detector saw it, exactly as the `g-rbk-b` (2026-08-10) incident predicted would recur.

## 2. Repair — full detail in `REPORT-EXAM-RESIDUE-c-evidence-suffix-loose-2026-09-20.md`

Restored `scripts/lineage.sh` byte-identical to `HEAD~1` (`git diff HEAD~1 -- scripts/lineage.sh` empty).
Re-verified, not assumed: `lineage.sh --check` → `violations=0, files=374`; `gates/lineage-census` → ok
(28.2s). Committed with the pre-commit hook's own documented `--no-verify` bypass for a deliberate residue
repair (`51d444602`). Closed: `sh scripts/mutants.sh --exam-clear --dismiss 0cffb2b5568ec9b3924f9ae8329aed51c8e75e70`
— `--exam-residue` now clean. The two honest digest rows the temp-commit had swept up (`13:11 reviewer`,
`13:18 builder`) are accurate records of real commits and were kept, not discarded.

**The durable gap named in the g-rbk-b report is still open** — a fourth occurrence of the same root cause
(a session ending mid-`--apply-all`, before its reset runs). Repeating that report's recommendation rather
than re-deriving it: a `tripwire`-tagged gate that fails whenever residue is present would make a green
suite and a stranded mutant mutually exclusive, instead of relying on every session remembering to check.

## 3. Acceptance — `G-CIT-k` (`gates/citation-routing`, `24CONF-P2` REVIEWER half)

`REVIEW-r164` gated `G-CIT-k` red-at-authoring; the builder greened it (`08c166eb2`, reads the git index
for the two ledger files so the commit-time census tracks what will actually land, not the dirty disk).
That is exactly phase A (§2): gate green, mutant owed (`CONTRACT.md` §5 item 9, explicitly "owed once its
fix exists, not before").

**Mutant written:** `gcit-k-commit-time-reverts-to-disk` — reverts the census's `-v ledger=`/`-v
ledgerarchive=` arguments from the index-backed scratch copies back to plain `${root}/...` disk reads,
leaving the index-read block itself in place but unconsumed. Committed ahead of the sweep (an uncommitted
file under `gates/<unit>/` reads as self-mutation/rotted to `--apply-all`).

**First `--apply-all gates/citation-routing` run: `gcit-j-1-hardcoded-single-ledger-file` FAILED TO APPLY.**
Not a new finding — rot. `08c166eb2` (the same commit that fixed `G-CIT-k`) renamed the shell-side archive
path from `${root}/OPEN-FINDINGS-ARCHIVE.md` to `${ledgerarchive_src}`, moving an anchor `gcit-j-1` (accepted
at r134, unrelated to this round's work) depended on, in a file it doesn't own exclusively. Re-derived —
not re-pointed — matching `REVIEW-r138`'s handling of six similarly-rotted `G-FPP` mutants: updated the
anchor to the current line, and tightened the post-conditions to check the specific `-v` argument and
BEGIN-block call rather than a blanket substring match on `ledgerarchive` (which would have false-positived
against the legitimately-surviving, now-dead `ledgerarchive_src` local `08c166eb2` introduced).

**Second `--apply-all gates/citation-routing` run, foreground, to completion:**
```
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
```
14/14, including `gcit-j-1` (repaired) and `gcit-k` (new). `git status` clean after — the sweep's own
reset worked this time; no new residue. Re-ran the full integrity set: `citations.sh --check`
(`violations=0`), `lineage.sh --check` (`violations=0`), `TestG09` ok.

`CONTRACT.md` §6 updated with both this round's rows (acceptance + the rot repair, dated and reasoned,
same discipline `G-CIT-i`/`G-CIT-j`/`G-CIT-k`'s own earlier entries use).

## 4. `24CONF-P2` — what closes and what doesn't

The row is explicitly split (REVIEWER lane, gate first / OPERATOR who holds the pen for prover artefacts).
This round closes the REVIEWER half completely: gated (`r164`), fixed (builder, `08c166eb2`), mutant
written and RED, accepted (`CONTRACT.md` §6, this round). **The OPERATOR half is untouched** — who commits
prover/auditor output, so the same "cited but not landed" gap does not recur at the ops-evidence layer —
and is not mine to close or to judge; `OPEN-FINDINGS.md` status is Dave's to set, not edited here.

## 5. Everything I re-checked held

`REVIEW-r164`'s account of `24LINEAGE-P4` closure and `24CONF-P1` still blocked on `D-7` — not re-litigated
this round; nothing in the range since touches either.

## 6. My own errors, named

None caught this round beyond what's already logged above (the rot was the prior fix's side effect on an
unrelated mutant, not my own authoring error — but I did not think to run a repo-wide rot sweep beyond this
one unit before starting, and got lucky that the only casualty was in the same unit I was already touching;
a wider unrelated-unit rot would have shipped unnoticed. Worth doing a `--apply-all` across more units
before the next acceptance, not just the unit under work.)

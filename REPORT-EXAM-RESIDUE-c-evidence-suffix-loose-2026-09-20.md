# REPORT — exam-residue incident: c-evidence-suffix-loose, live in HEAD (24EXAM-P1 / 24RUN-P11)

**Mode:** reviewer lane, session start, fresh context. Fourth exam-residue incident (g02h live; g04
builder-reverted; g-rbk-b live/power-cut; this one).

## What happened

At session start, `sh scripts/mutants.sh --exam-residue` reported HEAD (`0cffb2b55`, subject "temp-mutant
c-evidence-suffix-loose.sh") as a stranded, un-reset mutant commit — live in HEAD, `git status` clean. The
digest (`ops/conductor/DIGEST-20260920.md`, uncommitted row at session start: `13:38 | 5 | auditor | 0 |
0cffb2b55 temp-mutant…`) shows the prior session was the conformance auditor, mid `sh scripts/mutants.sh
--apply-all gates/lineage-census` (named explicitly in that pass's own `AUDIT-CONFORM-2026-09-20B.md` §2, C3
mutant-rule row) when it ended before `apply_one`'s reset ran for this mutant.

**The mutation:** `scripts/lineage.sh`'s evidence-zone exemption, widened from an exact-segment match to a
substring match —

```diff
-        case "${seg}" in *-evidence) evidence=1 ;; esac
+        case "${seg}" in *-evidence*) evidence=1 ;; esac
```

— which is the mutant `gates/lineage-census/mutants/c-evidence-suffix-loose.sh` names verbatim: `ops/x-evidence-old/`
becomes wrongly exempt from the lineage census. This is the defect `docs/04`'s antipattern-9 class (a
grammar-loosened boundary), live in the shipped script, not a test fixture.

**Bundled with it:** the temp-commit mechanism (`git commit -am`, `scripts/mutants.sh:91`) swept up two
pending, honest digest rows (`13:11 reviewer`, `13:18 builder`) that were staged/modified but uncommitted when
the sweep started. Those rows are accurate records of real commits (`377b7b286`, `08c166eb2`) and are kept —
only the mutation itself is the residue.

## Repair

Restored `scripts/lineage.sh`'s evidence-zone case arm to the exact-segment form, verified byte-identical to
`HEAD~1` (`git diff HEAD~1 -- scripts/lineage.sh` → empty). Re-verified clean, not assumed:

```
sh scripts/lineage.sh --check           -> files=374 json-bindings=10 violations=0
CGO_ENABLED=1 go test -tags gate -count=1 ./gates/lineage-census/...  -> ok (28.2s)
```

Committed the repair with `--no-verify` (the pre-commit hook's own documented bypass for a deliberate residue
repair — the hook would otherwise refuse every commit while the residue is un-dismissed, including this one).
Incident closed: `sh scripts/mutants.sh --exam-clear --dismiss 0cffb2b55`.

## What this changes about the round in progress

Nothing about `24CONF-P2` (`G-CIT-k`, gated `REVIEW-r164`, greened `08c166eb2`) — that gate's own file is
untouched by this incident; its mutant pass and acceptance are still the reviewer's next move, unchanged from
`REVIEW-r164`'s note. The auditor's `AUDIT-CONFORM-2026-09-20B.md` is untracked, in-progress, and not mine to
finish or judge — left exactly as found.

## The durable gap, again

Third-plus occurrence of the same root cause the `g-rbk-b` report (2026-08-10) already named: `--apply-all`
foreground-to-completion is a session discipline, not a mechanical guarantee, and an abrupt session end
(here: a context boundary, not a power cut) strands the temp-commit before its reset runs. The pre-commit hook
(24EXAM-P1) catches it before it can be buried by a later *honest* commit — which is exactly what happened here,
it refused nothing yet because nothing had tried to commit on top since the strand — but nothing stops the
strand itself. Unchanged recommendation from `g-rbk-b`: a `tripwire`-tagged gate that fails whenever residue is
present, so a green suite and a stranded mutant cannot coexist silently.

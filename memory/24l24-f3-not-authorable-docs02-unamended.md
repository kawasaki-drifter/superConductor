---
name: 24l24-f3-not-authorable-docs02-unamended
description: 24L24-F3 (gate locator+ingest-id) is NOT authorable — docs/02 never mandated the fields, 24L24-F2 is HELD
metadata:
  type: project
---

2026-07-24, HEAD `a5e08f7`. `24L24-F3` (OPEN·REVIEWER, routed by pre-flight commit) asks to gate provenance
**locator** (offset/page) + **ingest identity** (run-id/timestamp), claiming *"three fields, docs/02, added
2026-07-24."* **That premise is FALSE against the frozen doc** — engaged the evidence, did not decline on
file-ownership:

- `docs/02` L2.4 says only *"mandatory provenance"*; `grep -rni 'locator|ingest identity|run-id'` over `docs/`
  = NOTHING in L2.4. Change log's last entry is 2026-07-17 "Created." `git log -- docs/02` = one touch (initial
  commit). **No 2026-07-24 amendment exists.**
- The three-field split lives ONLY in `PROPOSAL-L2.4-GATEABLE.md` §2(a) (a scratch file — `docs/README.md`:
  "not a scratch file" is a source of truth) and the F3 row prose.
- `24L24-F2` (HELD·OPERATOR) IS this exact question: "decide what provenance must carry before a gate can bind
  it." **Never act on HELD.** Gating locator/ingest-id now DECIDES granularity + ingest-id shape + failure mode
  FOR Dave = forecloses the held decision = reviewer-writes-a-second-spec disease.

**DO NOT author this gate.** The only frozen provenance property (source-recovery under dedup) is already gated
by `g24f`. Surfaced as operator question: **`docs/02` L2.4 must be amended (with change-log entry) to define
provenance fields; resolve `24L24-F2` first, THEN re-route `24L24-F3`** — only then is it RED-at-HEAD derivable.
Related: [[24trip-p1-tripwire-target-built]], the g24f source-recovery gate [[24l24-f1-accepted-g24f-mutant-certified]].

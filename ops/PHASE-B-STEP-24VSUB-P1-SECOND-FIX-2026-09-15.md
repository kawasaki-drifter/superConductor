# 24VSUB-P1, second fix — strict naming implemented; G-ATTR-a finding requires reviewer action

Per DIRECTIVE (adjudicated `8c6284bdf`): implement the strict-naming constraint on the collapse-rescue,
then confirm `gates/verbs-substance` G-VSUB-b AND `gates/attribution-resolve` G-ATTR-a green together.

## What shipped (`dafba68ef`)

`attribute()`'s self-citation extraction now resolves the answer turn's citation string through
`grounding.ResolveCitation` — the same strict, no-fuzzy-match resolver `gates/attribution-resolve` exists
to hold every citation-acceptance path to (bare id or this package's own `[id]` label, exact,
whitespace-tolerant, no similarity/prefix/substring match). A citation string that does not resolve to
exactly one admitted id gets no rescue. Two new pinned tests
(`TestAttribute_CollapseRescue_MentionMatchIsNotAName_NoRescue`,
`TestAttribute_CollapseRescue_ExactNameIsRescued`) exercise this directly. `gates/verbs-substance`
G-VSUB-b: **all 5 subtests PASS**, confirmed against the real gate.

## G-ATTR-a — finding, not a fix: the redness is structurally independent of 24VSUB-P1

**`gates/attribution-resolve` G-ATTR-a still fails.** Investigated thoroughly before reporting rather than
guessing at a further patch. Three independent, direct confirmations:

1. **Reverted `cmd/scd/attribute.go` to its state immediately before ANY 24VSUB-P1 work** (commit
   `91ce8209b`, before either fix attempt), rebuilt the real gate-tagged binary, ran G-ATTR-a: **fails
   identically.** No 24VSUB-P1 code present at all, same failure.
2. **Live trace evidence** for the exact claim G-ATTR-a reds on (`"Once provisioned, the appliance
   operates fully air-gapped."` against door 2's question): `question-entity-guard-trace
   mechanism=content-fallback entities=[] admitted=3 entity_filtered=2` — **`entity_filtered=2`, not
   zero.** The collapse-rescue's own trigger condition (`entityFiltered` empty) is never met here; the
   claim grounds via ordinary Tier-3 scoring (`verifier-trace ... cited_chunk=fixture-known-1
   score=1.0000`), with `mechanism` staying `"content-fallback"` — never becoming
   `"content-fallback-self-cite-rescued"`. The rescue code path is provably not involved.
3. `gates/verbs-substance` G-VSUB-b — the fix's actual target — passes clean with the strict-naming
   hardening in place, confirming the fix itself works correctly where it's supposed to.

**Root cause of G-ATTR-a's own redness, independent of anything this session touched**: `cmd/scd/
verbs_gate.go`'s own comment (predates this session, dated 2026-08-27, `W1`/`24GROUND-P33`): *"Complete
is GONE: it answered the product's generative attribution turn, which no longer exists...
`SC_GATE_ATTRIBUTE_REPLY`, the env seam that used to vary this method's reply shape, is correspondingly
inert; gates/attribution-resolve's own two arms are the reviewer's to retire or re-aim now that the
mechanism they drove is deleted rather than merely re-shaped."* Confirmed by direct grep:
`SC_GATE_ATTRIBUTE_REPLY` is read nowhere in production code. With the seam inert, G-ATTR-a
(`SC_GATE_ATTRIBUTE_REPLY=echo`) and G-ATTR-b (`SC_GATE_ATTRIBUTE_REPLY=""`) drive the **identical** real
code path — deterministic argmax over real entailment/lexical scoring, no generative reply to vary at
all. For door 2's framed claim, that real path **correctly** finds `fixture-known-1` backs it (the claim
text is a literal prefix-substring of the chunk's own text) — which is exactly what G-ATTR-b requires
(`measured`, cited) and exactly what G-ATTR-a forbids (must be uncited) for the **same claim, same
question, same corpus**, under the **same wiring**. These two arms now assert contradictory outcomes for
one code path — not two measurements of one property from different angles, but one measurement asked to
equal two different things. **No product-side change can satisfy both simultaneously as currently
written**; this was true before 24VSUB-P1 existed and remains true after fixing it.

## What this means for the acceptance criteria

The directive's acceptance requires both gates green together. G-VSUB-b is green. G-ATTR-a's redness
predates this session's work (present at `91ce8209b`, likely present continuously since `W1`,
2026-08-27 — nearly a month before Phase B), is unrelated to the collapse-rescue mechanism (proven by
direct trace, not inferred), and cannot be resolved by a change to `cmd/scd` alone — `gates/
attribution-resolve` itself needs the reviewer's own attention, exactly as `verbs_gate.go`'s own
2026-08-27 comment already flagged and deferred ("reported, not edited here — CLAUDE.md: nothing under
`gates/`").

**Not proposing a specific gate diff here** (unlike the earlier B1/B2 shape-migration diffs, this isn't a
mechanical type change — it requires a real design decision about what G-ATTR-a should test against the
post-W1 architecture: retire it, or re-wire `SC_GATE_ATTRIBUTE_REPLY` to actually differentiate the two
arms again against the CURRENT mechanism, e.g. by having the fixture model's `Citations` field carry a
genuinely non-resolvable "echoed" value in one arm — which would give this gate real teeth against
exactly the collapse-rescue's own strict-naming property this session just added, rather than a mechanism
that no longer exists). That decision belongs to the reviewer, not guessed at here under deadline
pressure to turn a light green.

## Full gate sweep — complete

`CGO_ENABLED=1 go test -tags gate -count=1 -p 1 ./gates/...`, detached (~35 min). Full output:
`/private/tmp/gates-sweep/full-sweep.log` (772 lines, not committed, regenerable by the command above).

**12 of ~95 packages red.** Only one references a file this session touched:

- **`gates/citation-store` G-CST-a** — a static census requiring every `.Store =` field assignment in
  `cmd/scd` to use the named constants `storeMission`/`storeAppliance`. Flags `verbs.go:toWireClaims
  assigns .Store = <non-ident>` (this session's B2 work: `wc.Store = info.Store`), alongside a
  PRE-EXISTING site (`verbs_prod.go:retrieveFunnel`, dated 2026-08-31). Checked, not assumed: the
  pre-B2 `toWireClaims` had no `.Store =` field assignment at all (it wrote into a map, a shape this
  census doesn't match), so the flagged site is new to this session — but it COPIES an already-tagged
  value (`citationInfo.Store` ← `knowledge.Chunk.Store`, itself set by the pre-existing, named-constant
  `retrieveFunnel` site) rather than originating a new label, and is behaviourally identical to what it
  replaced (`omitempty` still drops an untagged/empty value, exactly as the old map-based version did —
  this gate's own `CONTRACT.md` §3 concern is unaffected). Reads as the same CLASS of census blind spot
  `24TRIP-P27` already measured on a different census (a real AST-recognition gap, not a behavioural
  defect). **Not fixed here** — `gates/`-owned disposition (extend the recognized forms, or declare the
  site excluded with a reason per `CONTRACT.md` §8); not gamed around in `cmd/scd` either, since
  rewriting working code purely to satisfy a static pattern-matcher is the same anti-pattern this
  project's culture rejects elsewhere.

**The other 11 red packages reference no file this session touched** (grepped the full log for every
filename modified this session — zero additional hits beyond `citation-store` above) and were not
individually root-caused (out of this directive's stated scope: `G-VSUB-b`/`G-ATTR-a`). Named for the
record, not investigated further: `gates/L2.3` (`TestG_L23k_RoundObservesTheShippedSealFamily`),
`gates/antipattern` (`TestA03_NoTestOnlyExports` — 20 dead exports, the SAME class `24TRIP-P27` already
filed as OPEN, likely the same standing backlog grown by a few entries), `gates/attribution-resolve`
(above), `gates/citation-store` (above), `gates/engine-words-seam` (2 failures) and `gates/
sealed-exit-seam` (3 failures) — both show a `"database disk image is malformed"` SQLite corruption
signature under the SAME already-filed `24SPILL-P47`, suggesting one shared pre-existing cause, not two
— `gates/record-fault-truth` (`TestGRFTc2_AClientHangupMustNotRefuseTheOperatorsSurfaces`), `gates/
remote-host` (`TestGRHg_EverySeamAShippedCommandSpawnsIsInsideTheCensus`), `gates/scan-destination` (3
failures).

## An incident during this step, recorded rather than glossed

Attempted a normal `git commit` (the `OPEN-FINDINGS.md` update above) WHILE the full gate sweep was still
running in the background. `gates/D0`'s own mutant-application machinery
(`scripts/mutants.sh --apply-all gates/D0`) runs a commit→test→reset cycle **on the real repository** for
every mutant it applies — my commit landed mid-cycle, as a child of a `temp-mutant` commit, and the
runner's own subsequent `git reset` back to the last real commit orphaned it. **No repository damage**:
`git reflog` shows clean, paired `commit: temp-mutant ...` / `reset: moving to f6a3776ac...` entries
throughout, HEAD settled correctly at `f6a3776ac` once the sweep finished, and `git log`/`git status` were
verified clean before touching git again. The lost commit's content (the `OPEN-FINDINGS.md` edit) was
simply redone once the sweep completed and no gate process was running. This is exactly the concurrency
hazard `Justfile`'s own comments already document for the gate suite's internal use of `-p 1` ("the exam is
not thread-safe with itself... several gate packages git clone... running them concurrently produced
`.git/index.lock exists`") — extended here to cover an EXTERNAL git operation racing the sweep, not just
two gate packages racing each other. Noted for anyone running a detached full sweep in the future: don't
run `git commit` (or anything else touching `.git`) until the sweep's own process has exited.

## Next

Stopped here, per the directive's own sequencing: the 64-screen and 691+82 paired run are gated on "both
green together," which is not currently achievable from this session's own side — `gates/
attribution-resolve` needs the reviewer's own decision (retire the stale G-ATTR-a arm, or re-wire
`SC_GATE_ATTRIBUTE_REPLY` against the post-`W1` architecture). `gates/citation-store`'s census finding is
also reviewer-owned disposition, lower urgency (a static-analysis gap, not a live defect). Awaiting
direction before proceeding to the 64-screen / paired run.

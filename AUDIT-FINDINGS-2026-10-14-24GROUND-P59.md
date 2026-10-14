# AUDIT-FINDINGS 2026-10-14 — 24GROUND-P59 (HIGH)

**Where:** `cmd/scd/attribute.go:292-295` (`absenceSelfReferenceMarkers`), consumed by `assertsAbsence`
(`cmd/scd/attribute.go:302-320`), the live wire path, not a gate-only artefact.

## The property claimed

`gates/grounding-absence-cap`'s `CONTRACT.md` (`24GROUND-P58`, HIGH, the operator's own 2026-10-13 20:55
LIVE read: *"No plan to replace the SA80 is mentioned in the provided corpus."* scored 0.9898 and served
`class=measured`) states the fix as two conjoined axes: **(1)** which absence-asserting VERB PHRASES
count (`absenceMarkers` plus three new regexes for passive/bare-negation/existential shapes) and **(2)**
whether the claim's SUBJECT is the corpus/context/documents themselves, as opposed to some other named
artifact (`absenceSelfReferenceMarkers`, seven literal substrings: `"the corpus"`, `"the context"`,
`"the documents provided"`, `"the provided corpus"`, `"the provided context"`, `"the provided documents"`,
`"documents provided"`). `assertsAbsence` requires BOTH axes to fire before capping a claim to
`ungrounded`. `CONTRACT.md` §0 explicitly names axis (1)'s own narrowness as a live risk ("a future pass
may extend coverage to the remaining named siblings") but says nothing about axis (2)'s enumeration being
exhaustive, and no gate, fixture, or mutant anywhere varies it.

## The effect measured

Disposable probe, `cmd/scd/zzprover_abscap_selfref_coverage_test.go` (`!gate` build tag, same package
and convention as the ACCEPTED `cmd/scd/attribute_absence_test.go`), calling `assertsAbsence` directly —
the same unexported production function the real `/v1/ask` attribution path calls, not a copy or a gate
fixture. Held the VERB PHRASE constant (the exact passive shape `"No X is mentioned in …"` CONTRACT.md §3
names as the live-measured shape, G-ABSCAP-a) and varied only the self-reference TAIL to ordinary
near-synonyms a generator model could plausibly produce:

```
assertsAbsence("No successor to the appliance is mentioned in these materials.")              = false
assertsAbsence("No successor to the appliance is mentioned in this corpus.")                   = false
assertsAbsence("No successor to the appliance is mentioned anywhere in the source material.")  = false
assertsAbsence("No successor to the appliance is mentioned in the provided material.")         = false
assertsAbsence("No successor to the appliance is mentioned in the materials provided.")         = false
assertsAbsence("No successor to the appliance is mentioned in the corpus provided.")            = true   (contains "the corpus")
assertsAbsence("No successor to the appliance is mentioned in what was provided.")              = false
assertsAbsence("No successor to the appliance is mentioned in the supplied documents.")         = false
assertsAbsence("No successor to the appliance is mentioned in these documents.")                = false
assertsAbsence("No successor to the appliance is mentioned in the sources provided.")           = false
assertsAbsence("No successor to the appliance is mentioned anywhere in the provided information.")=false
assertsAbsence("No successor to the appliance is mentioned in the documents.")                  = false
assertsAbsence("No successor to the appliance is mentioned in the context.")                    = true   (contains "the context")
```

**10 of 13 plausible self-reference phrasings return `false` — not capped.** Only the two that happen to
contain a listed substring verbatim ("the corpus", "the context") are caught; "this corpus" (one word
different from a covered form) and bare "the documents" (covered only with "provided" attached, in either
order) are not. The asymmetry is arbitrary from the property's own point of view — nothing about "these
documents" is less self-referential than "the documents provided" — it is purely an artefact of which
exact strings were typed into the list.

Each uncaught line is a verbatim quote of a chunk sentence (same construction CONTRACT.md §2 uses for
(a)-(c)), so under the lexical veto it is backed at `ChunkEntailmentScore == 1.0`; under the real NLI
entailer, which CONTRACT.md §1 already establishes is MORE prone to backing an absence claim against a
topically-adjacent-but-silent passage than the lexical backend, it is at least as reachable. Because
`assertsAbsence` checks the claim's TEXT ALONE, independent of backend (CONTRACT.md §1's own stated
reason this is the right test instrument), this measurement transfers to the real entailer without
needing to re-run it there — it is not a lexical-backend-only artefact.

## Why the gate and its mutants (and `24GROUND-P58`'s own fix) missed this

`24GROUND-P58` was filed because `absenceMarkers` was a short, literal-substring enumeration of VERB
phrasings with unguarded siblings. The fix closed the exact measured verb-phrasing gap but introduced a
**second** short, literal-substring enumeration — this time of SUBJECT phrasings — with the identical
"siblings not covered" shape, and nothing names this. `gates/grounding-absence-cap`'s own gate (a)-(c) are
RED today for an unrelated reason (the scripted-model fixture in `cmd/scd/verbs_gate.go` does not yet
propose those three claims — confirmed by direct execution, `go test -tags gate -run TestGABSCAP -v
./gates/grounding-absence-cap/...`, both failure and pass modes verified this pass), so no CI signal
currently exercises `assertsAbsence` on ANY input, covered or not. Even once (a)-(c) go green, all four
frozen fixture sentences (CONTRACT.md §2) use subject phrasings already on the list ("the provided
corpus", "the corpus", "the documents provided") — the fixture was chosen to prove the AXES, not to probe
the SUBJECT enumeration's own completeness, and CONTRACT.md §4 ("what this unit does not freeze") is
explicit that siblings of axis (1) are out of scope, but is silent on axis (2) entirely — the risk this
finding measures was not in view when the CONTRACT was authored.

This is the same "carve-out-never-generalised" pattern passes 216/214/212/etc. named for
`24GROUND-P50`/`P52`/`P55`/`P57`: a fix closes the one measured instance and leaves the governing axis a
short, hand-typed list.

## Reachability / blast radius

No adversary needed — ordinary generator paraphrase diversity, the exact reachability class
`24GROUND-P58` itself was discovered on (the operator's own LIVE question, answered in the generator's own
words). `docs/00` §3's IMMUTABLE asymmetry names this precisely: *"a measured, cited denial of a fact the
corpus documents elsewhere"* is the worse-than-a-false-refusal shape — and this is live, shipped code
(`cmd/scd/attribute.go`), not a gate fixture or an unbuilt mechanism. Graded HIGH, matching `24GROUND-P58`'s
own grade: same IMMUTABLE violation, same reachability, same file, the fix for one just-filed HIGH leaving
an equally-reachable sibling door open in the same function.

**Separately note, not blocking this finding:** `assertsAbsence` firing does not currently reach
`/v1/ask`'s served envelope either way (`servedOnly` strips a `DowngradeReason`-empty ungrounded claim) —
this is the ALREADY-FILED, ALREADY-RULED `D-39` collision (the sixth `downgrade_reason` mechanism,
`24GROUND-P58`'s own row). That gap and this one compose: today, neither an (a)-(c)-covered claim NOR one
of the uncovered siblings measured here reaches the wire looking like `measured` — both are capped
internally OR silently dropped, never served as a fabrication. **This finding is about the mechanism's own
completeness once `D-39`'s reframe lands and `assertsAbsence`'s internal verdict starts reaching the
wire** — at that point, whichever of these two gaps (verb-phrase coverage, now being closed under
`G-ABSCAP-a/-b/-c`; subject-phrase coverage, measured here, not yet named anywhere) is still open
reproduces `24GROUND-P58` exactly. Filing now, before `D-39`'s reframe ships, is cheaper than filing it
again after.

## Fix shape (property, not code, per this role's own discipline)

Not "add more strings to the list." The two enumerations (`absenceMarkers`'s verb phrasings,
`absenceSelfReferenceMarkers`'s subject phrasings) are both short, hand-typed, literal-substring lists
governing an IMMUTABLE safety property, and both have now measured the same "siblings uncovered" failure
mode. The property this unit needs is subject-reference detection that does not enumerate every way a
model might refer to "the whole set of material it was given" — e.g., a check for whether the claim's
negated-existence subject is the retrieval scope itself (a small, closed set of referring expressions:
corpus/context/document-set deictics and generic plurals referring to the input as a whole) versus a
proper-named or otherwise specific artifact, rather than a membership test against seven fixed strings.
Whatever the mechanism, it should be measured against a GENERATED set of self-reference paraphrases (the
same style `24GROUND-P35`'s cliff-measurement used for verb paraphrases), not hand-picked ones, so the
next sibling is caught before a LIVE read finds it rather than after.

## Probe classes run this finding

(1) direct execution of the real unexported production function (`assertsAbsence`), not reasoning from
CONTRACT prose — the prose's own claims about what's "already fixed" were verified against the actual
`cmd/scd/attribute.go` source line-by-line first. (2) a seam check: whether the gate (`gates/grounding-
absence-cap`) actually exercises this function over the real wire today (`go test -tags gate -v`, both
RED a/b/c and GREEN d reproduced, root cause of the RED confirmed as a fixture gap, not a logic gap). (3)
a paraphrase-coverage sweep of the newly-introduced enumeration, mirroring the exact axis the finding this
unit was built to fix was itself discovered on (generator paraphrase diversity), rather than re-checking
the four frozen fixture sentences the CONTRACT already covers. (4) traced the `servedOnly`/`D-39` interaction
to confirm this finding is additive to, not a restatement of, the already-filed and already-ruled wire gap.
(5) full-tree integrity re-confirmed after the disposable probe file was deleted:
`sh scripts/citations.sh --check` (violations=0), `sh scripts/lineage.sh --check` (violations=0), both
clean; `git status --short` clean of the probe file before this finding was committed.

## Tripwires — all 5 standing ones individually re-run this pass, not assumed

**seal-fails-closed** (`TestG_L23a_SoftwareKeyRefused`, `-tags gate`) → PASS. **record-append-only**
(`TestG22a_RecordIsAppendOnly`) → PASS. **no-unauthenticated-file-read**
(`TestGStoreI_TraversalTagFailsClosed`) → PASS. **sandbox-denies-network**
(`TestG12a_NetworkDeniedByEnforcement`, `-tags 'gate livegate'`) → PASS. **provenance-never-launders**
(`TestG13e_MlxLabelledSwapStillRefused`, same tags) → **UNREACHABLE-PER-ROUND, same diagnosed cause as
passes 213/214/215/216 (now FIVE consecutive passes)**: HTTP 503, "no eligible, available model for
capability 'reason' at classification 'unclassified'", not the DIGEST-mismatch signature the oracle
requires — the roster/loadout precondition is unchanged across five consecutive passes now. Per this
role's own §3 discipline, naming this again rather than re-diagnosing: a staleness this long is itself
worth a reviewer/adjudicator look.

## Cleared, not disputed, this pass

Investigated and ruled out two other candidate seams before settling on this one, recorded so a future
pass does not re-run them blind:

- **`gates/retrieval-corpus-disjointness` (G-RCD, `24RETR-P25`):** read `CONTRACT.md` and the test's
  symmetric-substring containment logic in full; traced the one place a DIFFERENT, uncommitted corpus is
  mentioned (`eval/phase2/BAKEOFF-RESULTS.md`'s "round 2" corpus, `~/scd-train/round2/...`) and confirmed
  it is moot — `24RETR-P21` is CLOSED (docs/00 §6, 2026-09-27), the student model never shipped
  ("INCUMBENT STANDS" both rounds), so no artefact trained on an un-gated corpus is live. The gate's own
  scope (the one frozen, committed corpus file Phase 2 training would actually consume if resumed) is
  sound for its stated purpose.
- **`services/knowledge.SweepOrphanedPublish` (G-P41-ORPHAN, `24SPILL-P41`):** hypothesised a cross-process
  race (a second `scd`'s boot-time sweep deleting a first, still-alive `scd`'s legitimate in-flight
  `.tmp-*` publish — the same shape as the `24RETR-P5` corpus-loss incident this repo's CLAUDE.md
  documents). Traced the actual call order in `cmd/scd/main.go`: `knowledge.AcquireStoreLock` (flock,
  `LOCK_NB`) is acquired BEFORE `OpenSealed`/`SweepOrphanedPublish` on the exact same path
  (`storePath`/`sealedPath` are the same value), and is held through the entire close/reseal via LIFO
  defer ordering — a second process attempting to open the same store while the first is mid-publish
  fails the lock and exits before ever reaching the sweep. The race does not materialise; the comment's
  "ONE workspace" claim is enforced structurally, not merely assumed. Also checked the other two `.tmp-*`
  creators (`core/dekblob/dekblob.go:274`, `services/knowledge/seal_commitment.go:189`) for a glob
  collision with `SweepOrphanedPublish`'s pattern — both scope their own temp name to their OWN target
  file's basename, which differs from `store.db`, so no collision.

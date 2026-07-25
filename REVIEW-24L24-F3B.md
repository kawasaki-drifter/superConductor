# REVIEW — 24L24-F3B: g24g locator unit (char vs byte) + g24g acceptance mutant pass

**HEAD at start:** `f03ad93`. **Phase:** ACCEPTANCE of `g24g` (mutants owed) unified with the `OPEN · REVIEWER`
row **24L24-F3B** (prover pass 6, `15b2961`). Both resolve in one pass because they are the same object: the
gate `g24g` and its fixture.

## The finding, confirmed by reading the code (acceptance = I may read the impl)

`ingest.py:87-88` stores the locator as a **Python `str` index** — a character offset, which is what `docs/02`
L2.4 mandates (*"character-offset span for text"*). The original `g24g` (mine, authored `420b7c9`) read the
source with `os.ReadFile` and did `bytes.Index` + `src[loc.Start:loc.End]` — a **byte** slice. On ASCII
char == byte, so the gate was green; on any UTF-8 document with non-ASCII before the chunk the two diverge and
the byte slice recovers the wrong text. The prover measured exactly this (a 35-byte mis-cite on a multilingual
doc). **Storage was correct; my gate and its fixture were wrong.** So the gate and fixture are what changed —
**no product code was touched** (verified: `git diff --stat ingestion/` empty after the pass).

## What I did

- **Re-authored `gates/L2.4/g24g_locator_and_ingest_identity_test.go`** (a *frozen* gate — recorded reason
  below, `docs/03` §4). The locator test now:
  - reads the source, decodes it (`string(srcBytes)`), and slices **by rune** (`runes := []rune(src)`);
  - computes the marker's **character** offset (`utf8.RuneCountInString(src[:byteIdx])`);
  - **asserts the fixture actually diverges** (`byteIdx != markerRunePos`) — so the gate can never silently
    rot back to the ASCII blind spot it was filed for;
  - replaces the weak *"sliced bytes contain the marker"* half with the **load-bearing** effect
    `string(runes[loc.Start:loc.End]) == c.Text` — `ingest.py`'s own promise `text[start:end] == chunk_text`,
    observed through the store. This is strictly tighter: a `(0,len)` whole-doc smear, a byte-offset span, or
    any off-by span all red (the old *"contains marker"* half let a `(0,len)` smear pass).
  The **ingest-identity** test is unchanged — the prover re-probed it and found it solid.
- **Replaced `gates/L2.4/fixtures/provenance/located.txt`** with a deliberately **multibyte** corpus (CJK,
  Japanese, emoji, accents, curly quotes, em-dash before the marker). Measured divergence at the marker:
  **char offset 1218 vs byte offset 1735 → 517 positions**, far exceeding the 75-char marker paragraph, so a
  byte-offset span overshoots the 1475-rune count and cannot hide.
- **Wrote 4 `g24g` mutants** (the acceptance debt) in `gates/L2.4/mutants/`:
  `g24g-byte-offset-locator` (the F3B defect reproduced — invisible on an ASCII fixture, which is *why* the
  fixture had to change), `g24g-smear-locator-full-doc`, `g24g-constant-ingest-id`, `g24g-frozen-timestamp`.
  Each reds **only** its own half.
- **Repaired a rotted sibling mutant**: `g24b-drop-tag-at-write` had silently become fail-to-apply because the
  24L24-F3 build extended the `corpus_chunk` INSERT from a 5-tuple to a 10-tuple. Re-pointed to the current
  shape (effect unchanged: write `""` into `injection_tag`). Tooling repair, not a gate change.
- **`gates/L2.4/CONTRACT.md`**: added the character-unit note to §6a and three change-log rows (re-authoring,
  the latent L2.5 byte-consumer seam, the mutant repair).

## The `--apply-live gates/L2.4` result — verbatim

First run caught the rotted sibling mutant (the reason to run over the WHOLE unit, not just the new gate):

```
g24b-drop-tag-at-write: target INSERT tuple not found in ingestion/corpus.py
  g24b-drop-tag-at-write.sh: FAILED TO APPLY — the mutation did not take.
  ... (all others RED) ...
MUTANT PASS FAILED: a gate stayed green ... or a mutant failed to apply ...
```

After repairing the sibling mutant:

```
  g24b-drop-tag-at-write.sh: RED  (gate TestG24b_InjectionTagTravels caught it, -tags 'gate livegate')
  g24b-neuter-screener.sh: RED  (gate TestG24b_InjectionTagTravels caught it, -tags 'gate livegate')
  g24b-saturate-screener.sh: RED  (gate TestG24b_CleanTextNotFlagged caught it, -tags 'gate livegate')
  g24f-drop-provenance-accumulation.sh: RED  (gate TestG24f_EveryContributingSourceRecoverable caught it, -tags 'gate livegate')
  g24g-byte-offset-locator.sh: RED  (gate TestG24g_LocatorPointsInsideSource caught it, -tags 'gate livegate')
  g24g-constant-ingest-id.sh: RED  (gate TestG24g_IngestIdentityNamesRunAndTime caught it, -tags 'gate livegate')
  g24g-frozen-timestamp.sh: RED  (gate TestG24g_IngestIdentityNamesRunAndTime caught it, -tags 'gate livegate')
  g24g-smear-locator-full-doc.sh: RED  (gate TestG24g_LocatorPointsInsideSource caught it, -tags 'gate livegate')
MUTANT PASS: every recorded mutant made its gate RED.
```

Clean-tree checks after the pass: `git diff --stat ingestion/` empty (product code restored); `g24g` green on
clean code (`go test -tags 'gate livegate' -run TestG24g`); `-tags gate` deterministic tree still green.

**g24g is DONE** — its two effect halves are now mutant-certified, and the char/byte unit is an observed
property rather than an ASCII-fixture accident.

## Why re-authoring a frozen gate was legitimate here (not a weakening)

`docs/03` §4 allows changing a frozen gate with a recorded reason; adding/altering at acceptance is legitimate
**only** when acceptance exposed a hole the gate could not see. That is exactly this case: the prover measured a
real mis-cite the ASCII fixture hid. The change **tightens** observation (rune-slice + exact-text equality) —
the opposite of widening-to-pass. And the fix is entirely in the exam (gate + fixture + mutants); the
implementation was correct and untouched.

## Builder `## HOLES` — resolved / deferred

1. **Char vs byte offset — undecided, ASCII fixture cannot distinguish.** **RESOLVED, and the builder was
   right.** The builder wrote *"a non-ASCII fixture would force the choice"* — that is precisely what the
   prover then measured and what this pass does. `docs/02` L2.4 names *character*, so **storage is
   authoritative** and the gate now slices in that unit against a multibyte fixture. The remaining question —
   whether a future consumer reads bytes — is a **latent L2.5 seam**, recorded in CONTRACT §6a and
   `OPEN-FINDINGS` 24L24-F3B (consumer must treat `Start/End` as character offsets or flip the whole seam).
2. **Dedup collapses N sources onto one chunk, but a locator points into only one.** **DEFERRED.** The builder
   chose "locator points into the canonical/first source"; `g24g`'s single-document fixture does not exercise
   this, so it is ungated. Whether provenance-locator symmetry (a per-source locator) is required is a
   `docs/02` scope question, not a defect against the current frozen deliverable — I decline to manufacture a
   gate for an unstated requirement (that is the shaped-to-code disease in reverse). Left as the builder's
   honest note; flag for the operator if S.6 citation needs per-source offsets.
3. **`loc_page=0` sentinel for text.** **DEFERRED to the LIVE path.** CONTRACT §6a already scopes `Page` as an
   OCR/Docling (LIVE) concern; `g24g` exercises only `Start/End`. The LIVE path that populates `Page` must
   agree 0 means text/no-pagination — recorded, not gateable deterministically now.
4. **Whole-second timestamp; run-distinctness rests on `ingest_id`.** **Acknowledged — the builder is right,
   and `g24g` already matches this.** The distinctness half checks `ingest_id` (uuid4), not the stamp; the
   in-window half tolerates whole-second coarseness. A consumer treating `ingest_time` alone as a run key would
   collide on sub-second runs — a latent consumer assumption, noted, not a defect today.

## What the builder was right about (say it plainly — the channel is load-bearing)

- **The builder named the exact hole the prover then measured and I then closed.** Its HOLE 1 flagged that the
  ASCII fixture could not distinguish char from byte and that *"a non-ASCII fixture would force the choice."*
  That is the whole of 24L24-F3B. The builder did not have to write that down; it did.
- **The builder's owed-mutant predictions were correct.** Its report listed *"write `(0,len)` → interior half
  reds; hardcode a constant ingest-id → two-runs half reds; freeze the timestamp → in-window half reds."* I
  implemented exactly those three, plus the byte-offset mutant the F3B finding demanded.

## My own errors, named

- **The original `g24g` was mine, went green, and was wrong — the reviewer's recurring char/byte blind spot.**
  I authored a gate that byte-sliced a character offset and shipped it green over a fixture I hand-built to be
  ASCII, so my own gate agreed with my own inputs. This is the "gate mints its own agreeing inputs"
  (`docs/06` §0 / `23STORE-F4`) failure, in the reviewer's chair, caught by the prover — exactly the pattern
  the prompt warns is repeated and specific.
- **My original "anti-vacuous" comment overstated its own teeth.** It claimed *"a smear like (0, huge) or a
  degenerate (P,P) span cannot pass"* — but a `(0, len)` smear (within bounds, contains the marker) **would**
  have passed the old *contains-marker* half; only a beyond-length smear was caught. The tight-equality
  re-authoring closes that too, but the original half was weaker than I wrote.

## State after this pass

- **24L24-F3** (REVIEWER-lane gate): **DONE** — `g24g` mutant-certified, `--apply-live` 8/8 RED.
- **24L24-F3B** (REVIEWER-lane, prover): **addressed** — gate re-authored to the stored unit, multibyte fixture
  forces the divergence, char/byte mutant certifies it. Downstream L2.5 byte-consumer seam recorded as latent.
  Dave sets Status.
- **Still open on L2.4:** invariants (a)/(c)/(d)/(e) remain frontier-unauthored (CONTRACT §5); per-source
  locator symmetry (builder HOLE 2) unresolved; `24REC-P1` DDL half is an operator fork; `L2.3` seal
  unbuilt/never-proven.

# gates/ingest-nested-corpus — G-INC

**Finding:** `OPEN-FINDINGS.md` → `24INGEST-P7` (HIGH, REVIEWER lane, gate-first; pulled into v1-dogfood,
`ops/V1-LINE-PROPOSAL-2026-10-12.md`). **Authority:** `docs/02-DELIVERABLES.md` L2.4 (ingestion owns
provisioning-time correctness over the corpus directory it is handed); `docs/00-PRODUCT.md` §2 (absence is
honestly represented; fail-closed, not silent partial behaviour); `docs/04-ANTIPATTERNS.md` #14 — **"Silent
loss reported as success."** Do not restate these; they govern.

## The property this unit freezes

**`ingestion/ingest.py`'s `ingest_dir()` enumerates only the files directly inside the corpus directory
(`os.listdir`, not a tree walk). A subdirectory is encountered and discarded with zero record of it** — not
named, not counted, not in the `skipped` list the function already returns for dotfiles (24INGEST-P4). If the
corpus also contains at least one valid top-level document, the run **completes successfully**, silently
omitting every document the operator placed in a subfolder. Measured on the real appliance, 2026-09-10
(`ops/DEPLOY-WINDOW-RECORD-2026-09-10.md`): a 69-document corpus organised in subfolders ingested as the 2
PDFs that happened to sit at the top level, with no warning, and — because provision is a whole-store REPLACE
— the previously-provisioned 69-document corpus was destroyed in the same call. **This is antipattern #14
exactly: a drop that does not raise, dressed as a clean run.**

**The fix direction this CONTRACT commits to is REFUSE, not WALK.** The finding names both options; this
reviewer picks refuse because: (a) it is the minimal change consistent with the function's own existing
fail-closed shape (the empty-corpus check two lines below does the same thing: stop and say why, rather than
proceed on less than the operator asked for); (b) walking the tree reopens `doc_id` uniqueness (today
`doc_id = os.path.basename(path)`, which collides across subfolders) and the locator/provenance invariants
`docs/02` L2.4 (f)/(g)/(h) already froze for the flat case — a correct tree-walk is a materially larger unit,
not a one-line addition, and inventing it here would be gating code that does not exist. A later unit may
pursue walking the tree; it would need its own `doc_id` scheme and does not relax this one.

**Property:** `ingest_dir(corpus_dir, store_path)` raises `IngestError` — fail-closed, naming the offending
subdirectory — when `corpus_dir` contains a subdirectory that itself contains at least one entry that is not
a dotfile. It does **not** raise merely because a subdirectory exists (an empty subdirectory, or one holding
only dotfiles — the same filesystem noise 24INGEST-P4 already treats as inert — must not block an otherwise
good corpus). When the refusal fires, nothing is written to `store_path` (the existing atomic-write invariant,
`docs/00` §2, extended to this new refusal site — not merely "it errors" but "it errors before writing a
partial corpus").

## Why the embedder is stubbed, not livegate

`ingest_dir` mandatorily embeds every admitted chunk (`docs/02` L2.4 (d)) via the resident model — which is
why `gates/L2.4`'s end-to-end arms are `livegate`. **This unit is not about embedding.** The property under
test is entirely in the initial directory-enumeration loop (`ingest.py:590-597`), which runs *before* any
chunk is read or embedded. Requiring a live resident model to certify a directory-walk refusal would gate an
irrelevant dependency and make this unit flake on a box with no model pulled. Per the same reasoning
`gates/L2.4/g24i` already uses to split the deterministic stage invariants from the live end-to-end ones, this
gate monkeypatches `ingestion.embed.embed` to a fixed, deterministic vector — stubbing a producer this
property does not exercise, not the subject under test (`ingest_dir`'s own control flow), which runs for
real, unmocked, over a real on-disk fixture tree the test builds. `embed.pack` (pure, no network) is left
real. Embedding-correctness stays exactly where `gates/L2.4` already certifies it.

## Gates (executable, `//go:build gate`, deterministic)

Each gate builds a real temp directory tree (no checked-in fixture needed — the tree shape is the whole
point and is cheap to construct per-test) and calls the real `ingestion.ingest.ingest_dir` via a `python3 -c`
subprocess standing in the repo root, exactly as `gates/L2.4/g24i` invokes real stage functions.

| Gate | Fixture | Required effect |
|---|---|---|
| **G-INC-a** | top-level `top.txt` + subdirectory `notes/` containing `nested.txt` | `ingest_dir` **raises** `IngestError`. RED at HEAD — measured: HEAD silently returns `(1 chunk, 0 skipped, 1 parent)`, store written, `notes/nested.txt` gone with no trace. |
| **G-INC-b** | same as (a) | the raised message **names the offending subdirectory** (`notes`) — a generic "refused" with no path would pass (a) and still leave an operator unable to tell which folder to flatten. |
| **G-INC-c** (control) | top-level `top.txt` + an **empty** subdirectory `empty/` | `ingest_dir` **succeeds** (does not raise for this reason) and ingests `top.txt`. Rules out a mutant that refuses on *any* directory entry regardless of content — the "rejects everything" half `docs/03` requires a control against. GREEN at HEAD (today's silent-skip also happens to succeed here) and must stay GREEN after the fix. |
| **G-INC-d** (control) | top-level `top.txt` + subdirectory `noise/` containing only `.DS_Store` | `ingest_dir` **succeeds**, consistent with 24INGEST-P4's ruling that dotfiles are filesystem noise, not documents — a subdirectory containing only noise is itself noise. GREEN at HEAD and after the fix. |
| **G-INC-e** | same fixture as (a) | after the raise, `store_path` **does not exist** on disk — the refusal happens before `corpus.write`, so no partial/empty store artifact is left where a caller might mistake it for a completed provision. RED at HEAD is vacuous today (nothing raises, so this gate is really asserting the *post-fix* shape); kept as its own test so a future mutant that refuses correctly but writes first before raising is caught. |

Confirmed by direct measurement before writing any assertion (not assumed from reading the source):

```
$ python3 -c '... ingest_dir(top.txt + notes/nested.txt) ...'
OK:1:0:1   store exists: True        # notes/nested.txt vanished, no mention in skipped=[]
$ python3 -c '... ingest_dir(top.txt + empty/) ...'
OK:1:0:1   skipped=[]
$ python3 -c '... ingest_dir(top.txt + noise/.DS_Store) ...'
OK:1:0:1   skipped=[]
```

## Not gated here (recorded, not buried)

- **Walking the tree** is not this unit's mechanism (see above) — a future unit that chooses to ingest nested
  documents instead of refusing them needs its own `doc_id`/locator scheme and its own gate; nothing here
  blocks that work, and nothing here is satisfied by it (a tree-walking fix would make G-INC-a's fixture
  *succeed* with 2 chunks, not raise — a deliberately different, equally acceptable-to-the-finding outcome
  that this CONTRACT does not certify; if the operator later prefers that direction, the CONTRACT is amended
  with a recorded reason, per `docs/03` §4, not silently reinterpreted).
- **The shell-side confirmation dialog** (`ProvisionView.swift`) is already shipped (`9c327a974`/`ebc00de3b`,
  2026-10-11) and is Track B; not re-gated here.
- **Whole-store REPLACE destroying the superseded corpus on a now-correctly-refused run** is unaffected
  either way — a refused `ingest_dir` call never reaches `cmd/scd/provision_ingest.go`'s swap step, so the
  previously-served corpus survives a refusal untouched. Not separately asserted here; it falls out of "no
  store written" (G-INC-e) plus the existing (ungated-here) REPLACE-on-success-only contract.

## Owed at acceptance

Once built, the certifying mutant: re-introduce the silent `continue` for non-file entries with no
subdirectory-content check (today's HEAD behaviour) — must turn **G-INC-a** and **G-INC-b** RED while leaving
**G-INC-c**/**G-INC-d** GREEN (proving the mutant is the narrow regression this unit guards, not a
coincidence of some other check).

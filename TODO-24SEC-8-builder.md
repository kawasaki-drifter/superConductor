# TODO — `24SEC-8` (builder, the round after reviewer r31)

Gate: `G-STOREq`, `gates/STORE/gstoreq_manifest_hard_link_test.go`, gated by `REVIEW-24SEC-8-gate.md`.
Fix property as the reviewer states it (§8.2): *the manifest the appliance reads is the object the
appliance's own derivation put there, not bytes that merely have a name in the store* — **at the derived
site, opt-in, not in the shared home.**

Baseline re-run at `a0230d75`, LIVE tree, and every one of the review's seven failing lines reproduces
(`:270 :278 :286 :292 :303 :333 :352`). `TestGStoreQ_AnOperatorNamedArtefactMayStillHaveASecondName` PASS.

---

## 1. THE DECISION THAT SHAPES EVERYTHING ELSE: THE ANSWER MUST COME FROM THE DESCRIPTOR

The law is `24STAGE-P6`/`24STAGE-P9` and it is the one this tree has paid for most often: *check-then-use
must be the same OBJECT, not the same NAME.* An `os.Lstat(path)` → link-count test → `ReadWholeNoFollow(path)`
is two resolutions of one name with a window between them. That window is **already a filed row** —
`24SEC-11`, prover pass 63, measured **5/5** with atomic `RENAME_SWAP` against `derivedDir`'s
lstat-then-open. Writing the same shape into the fix for `24SEC-8` would re-arm a finding that is open in
the queue three items below this one.

`openDecided` already `f.Stat()`s the **descriptor** and hands the `FileInfo` back precisely so the bound is
computed from the object rather than the name (`open.go`: *"a caller that re-stats would be asking about a
NAME a second time when it is holding the descriptor that answered the first"*). The link count sits in the
same `struct stat` as the size. **So the answer is free, and it is free of the window.** Everything below
follows from taking it there.

## 2. WHERE THE DECISION GOES — priced against the rot it inflicts, not argued

Only two placements put the test on the descriptor. Both were costed by grepping the mutant corpus, because
*a refactor that moves a gated function ROTS its mutants* (builder r14) and rot is silent.

| shape | placement | mutants rotted | attribution |
|---|---|---|---|
| **D (CHOSEN)** | the sole-name refusal inside `ReadWholeNoFollow`'s body, between the open and `readWholeOpened` | **1** — `g-br-a-the-no-follow-entry-point-is-read-unbounded` (its `perl` matches the three-line body as one block) | preserved: deleting the new block reds `G-STOREq` only; `OpenRegularNoFollow`→`OpenRegular` still reds `G-STOREo` only |
| E | a THIRD entry point (`ReadWholeSoleName`), `ollama_store.go:313` re-pointed at it | **~9** — every mutant grepping `raw, err = artefact.ReadWholeNoFollow(path, artefact.ControlFileMax)`: both `g-br-a`s, `gstoreo-the-whole-class`, `gstoreo-the-manifest-read-follows-the-link`, `gstoreo-the-bound-stops-naming-the-size`, four `gstorep-*` | **destroyed**: `gstoreo-the-manifest-read-follows-the-link` mutates *that call line*, so under E it becomes `ReadWholeSoleName`→`ReadWhole`, which reds `G-STOREo` **and** `G-STOREq` and certifies neither alone |

Shape E's attribution loss is disqualifying on its own; the 9-vs-1 rot merely agrees.

**And the criterion says shape D is also the RIGHT one, not merely the cheap one.** `OpenRegularNoFollow`'s
doc states who the opt-in is for as a **criterion** — *"an artefact whose NAME THE APPLIANCE DERIVED
ITSELF"* — and `G-STOREq`'s own cross-criterion half insists on it in as many words: *"THE CRITERION IS
ABOUT WHO NAMED THE ARTEFACT, NOT ABOUT WHICH LINK PRIMITIVE IS AT IT."* A symlink at a derived name and a
second name on the object at a derived name are two symptoms of one property, and *N symptoms of ONE
property need ONE clause*. `ReadWholeNoFollow` has exactly ONE caller and it is the site the row is about,
so folding changes behaviour at exactly one site today.

**NOT `OpenRegularNoFollow`**, deliberately: `verifyBlob` calls it, so the check would land on the **blob**
derivation, which `CONTRACT.md:166` exempts, which `24SEC-8` puts out of its own scope, and which the
reviewer has just routed as candidate row **`24SEC-12`** (§4 of the gate review) with two fix options it
has *not* priced. Closing it here would be the builder pre-empting the reviewer's routing.

**NOT `readWholeOpened` / `OpenRegular` / `ReadWhole`** — that is the shared home, it bricks the boot, and
`TestGStoreQ_AnOperatorNamedArtefactMayStillHaveASecondName` is the gate that says so.

## 3. THE MECHANISM

`st_nlink > 1` on the descriptor's own `FileInfo`. The reviewer discharged the admissibility precondition by
measurement (§1: 7/7 real manifests and 1017/1017 real blobs `nlink=1` on the live Ollama 0.31.1 store, and
`ollama cp` — the workflow `scripts/provision-loadout.sh`'s header names — writes a NEW INODE with
`nlink=1`). The gate asserts no mechanism and reads no `st_nlink` anywhere; this is one of the options it
left open, not one it demanded.

`os.FileInfo` has no portable link count, so it needs a platform seam. The tree already owns this exact
helper one layer up — `services/knowledge/staging_links_unix.go`'s `hardLinkCount(fi) (uint64, bool)`, with
the `ok` result carrying *"I could not establish it is never it is gone"*. **L0 may not import L1**
(`docs/05` §1), so it is copied under the same name for the same recorded reason `read.go`'s `kindName`
already carries. New files `linkcount_unix.go` / `linkcount_other.go`, mirroring `open_unix.go` /
`open_other.go`, so no file a mutant greps is disturbed.

On `!unix` `hardLinkCount` cannot answer, and the refusal is **FAIL-SAFE**: *"I could not establish it" is
never "it is fine"* (`derivedDir`'s own rule, and `staging_links_other.go`'s precedent, which refuses EVERY
artefact before a byte is written for exactly this reason). It costs nothing measurable — `ReadWholeNoFollow`
has one caller, and that platform runs neither Ollama nor a mission (`open_other.go` states both).

## 4. THE REFUSAL MUST NOT BECOME THE ORACLE IT CLOSES

Clause 2 requires the three refusals to be INDISTINGUISHABLE once tag, derived path and canary name are
elided (`gstoreoElide` replaces exactly those three substrings). So the refusal carries `path` and **fixed
text and nothing else**.

**In particular it must NOT report the count.** All three canaries happen to reach `nlink=2`, so a count
would survive clause 2 today — and it would still be an oracle of precisely this row's class: the count is a
fact about the OUT-OF-ROOT object (a target that already had three names would report 4), and `link(2)`
needs no read permission to obtain it. The number is not actionable for the operator either; *"it has more
than one name"* is the whole of what they must act on. Refusing to print it is the cheap correct choice and
I am recording that it was a choice.

Ordering: the refusal is **before** `readWholeOpened`, so no `fstat` size is reported (clause 3) and no byte
is read (clause 4). The descriptor is CLOSED on the refusal path — `openDecided`'s own rule, *"a function
that refuses and leaks the fd it refused over has moved the failure rather than reported it"*, and
`readWholeOpened`'s `defer` is not reached from an early return.

---

## 5. ORDERED WORK

1. **[done-by-this-plan]** Baseline `G-STOREq` in the LIVE tree, read every failing line. ✔ 7/7 reproduce.
2. `core/artefact/linkcount_unix.go` + `linkcount_other.go` — `hardLinkCount`, platform seam, both
   documented as holes-with-names where they are one.
3. `core/artefact/read.go` — `refuseASecondName(fi, path)`, and the three lines in `ReadWholeNoFollow` that
   call it. Nothing else in that function moves: the signature, the `OpenRegularNoFollow` line and the
   `readWholeOpened` tail stay byte-identical so shape D's rot stays at one.
4. Run `G-STOREq` scoped. Both functions must pass.
5. **Prove the check BITES on a real violation before trusting its green** (standing rule): in a clone,
   neuter the new block and confirm `G-STOREq` goes red on the same seven lines; and confirm the
   both-halves control and `TestGStoreO_TheBoundStillNamesWhatItRefusedInsideTheRoot` stay green with the
   fix in.
6. **Measure the mutation of my own fix** (`H-r29-1`'s lesson, which paid twice): what sub-decisions can no
   single-site mutation of this fix perturb? Record them for the reviewer *before* it writes the mutants,
   because that is `H-r29-4`'s debt landing on this gate next.
7. `go build ./...`, `go vet`, the whole live `just gates` (quiescent, twice), and the STORE + bounded-read
   scoped suites.
8. `--verify-applies` on `gates/STORE` and `gates/bounded-read` over a COMMITTED tree — the rot census. A
   dirty tree reports false ROT tree-wide.
9. `REPORT-24SEC-8-builder.md` with `## HOLES`.

---

## STATUS — ALL NINE ITEMS DONE. Fix at `bed6488d`. `REPORT-24SEC-8-builder.md` is the deliverable.

`G-STOREq` both functions PASS · live suite **52 ok / 1 FAIL (A03=14) / 0 skips**, run twice, verdict lines
identical · rot **1**, predicted, `g-br-a-the-no-follow-entry-point-is-read-unbounded`, reviewer's to
re-author · six mutations of my own fix measured, **four observed, three not**.

## HOLES

*(Nothing here is a question to Dave — `docs/03` §0. Full argument for each is in the report.)*

- **`H-24SEC-8-1`** — the gate cannot see its own refusal printing the link count (measured, M4: whole tree
  green with `"these bytes have 3 names"` in the refusal). All three canaries reach `nlink=2`, so clause 2's
  indistinguishability has nothing to bite on. **Remedy: one canary given a second name before the plant —
  an ARM on `G-STOREq`, not a new gate.**
- **`H-24SEC-8-2`** — nothing observes the blob-route widening in either direction (measured, M5: the blob
  route flips from `VerifyArtefact == nil` to a refusal, suite unchanged). The reviewer's decision to route
  `24SEC-12` rather than gate it is protected by builder restraint alone.
- **`H-24SEC-8-3`** — the *"I could not establish it"* branch is structurally unreachable on the platform the
  gate runs on (measured, M3: fail-open is a silent no-op).
- **`H-24SEC-8-4`** — consequently the `!unix` half now fails the store's manifest read CLOSED for every
  artefact. A behaviour change no gate and no finding asked for; I believe the direction is right and the
  reviewer should rule rather than inherit it.
- **`H-24SEC-8-5`** — `ReadWholeNoFollow`'s NAME is now narrower than what it does, which is `open_unix.go`'s
  own *the name was the defect in miniature* law. **Not renamed:** ~9 mutants rot and
  `gstoreo-the-manifest-read-follows-the-link`'s attribution dies. Reviewer's call, with BR-9's heading.
- **`H-24SEC-8-6`** — `H-r27-1`'s owed census must now measure TWO properties per site, not one.
- **`H-24SEC-8-7`** — this fix neither closes nor widens `24SEC-11`; its green is not partial credit there.
- **`H-24SEC-8-8`** — Q7, incidental: there are **seven** `drive-unmanned-*.log` at the root, not five, and
  **two are TRACKED** (swept into product commit `41c72a0e`). Q7 has an existing violation to reconcile.

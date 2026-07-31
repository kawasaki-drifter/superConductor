# AUDIT FINDINGS — prover pass 60, out-of-loop, over `974ca2da`

**Base measured:** `974ca2da` (builder r27). Previous prover pass: 59, over `04c33534`.
**Work done in disposable clones** `/tmp/pv60` (HEAD), `/tmp/pv60b` (a candidate fix), `/tmp/pv60c` (HEAD
control). Every clone verified clean after every probe. **No product file, no `gates/` file and no existing
row was touched.** One row appended to `OPEN-FINDINGS.md`, `OPEN · REVIEWER lane`.

**What moved since pass 59: no product code at all.** `git diff 97c45659..HEAD -- ':!*.md'` touches thirteen
files and every one of them is an instrument — `G-STOREn`'s third arm, its three mutants, and the six
re-authored rots. So this pass is aimed at (a) the new instrument, (b) the *measurements builder r27 produced
for the reviewer to act on*, and (c) the property, from outside, on an axis nobody has run.

---

## 1. FINDING — `24SEC-7`: the ancestor axis on the store's OTHER derivation, and it survives the fix that is about to be designed

**Where.** `services/inference/ollama_store.go:378` (`filepath.Join(s.root, "manifests", …)` in
`manifestPath`) × `:235` (`loadManifest`'s read) × `core/artefact/open.go:76` (`OpenRegularNoFollow` —
`O_NOFOLLOW` binds the **FINAL COMPONENT ONLY**) × `REPORT-r27-dry-builder.md` `H-r27-4`.

**The property claimed.** `24SEC-6` (prover pass 59) says the blob directory must be the one the appliance
resolved when it was pointed at the store, "not whatever `<root>/blobs` names at the moment of each call".
`24SEC-5` says the manifest must be read from an OBJECT at the path the appliance derived. The store derives
**exactly two** filesystem paths, and r27 confirmed that at the derivation level: `:120` blobs, `:378`
manifests. **The ancestor axis has been measured on one of the two. This is the other one.**

**The effect measured.** Real `OllamaStore`, shipped entry points, `<root>/manifests` replaced by a symlink to
an out-of-root directory. **Every manifest file and every directory the appliance opens is an ORDINARY REGULAR
FILE / DIRECTORY — no symlink at any component the appliance touches**, so `O_NOFOLLOW` on the final component
is *satisfied*, not evaded.

```
<root>/manifests is a symlink: true   (every manifest file itself is an ORDINARY REGULAR FILE)
Available      = true
Resolve        = ManifestDigest=sha256:deabe583d0726d44a1a00959b8e59459c4892620aebb1515f2bb98ea049416a7  err=<nil>
VerifyArtefact = <nil>
Open           = 301 bytes, identical to the OUT-OF-ROOT manifest: true
```

**All four public methods report success over a manifest that was never under the store root**, while every
blob it names resolves legitimately *inside* the root. That is a distinct property from `24SEC-6`'s blob case:
the manifest is the **Merkle root** the whole `docs/01` §2.3 identity chain hangs from and the thing the pin
attests, so this is an out-of-root **identity** read, not an out-of-root content read.

**And the two operator-visible oracles survive as well** (out-of-root files reached only through the ancestor):

```
ARM 1 — EXACT-SIZE oracle:  CARRIES-SIZE(3000017) = true
ARM 2 — first-byte oracle:  refusal names the first byte = true
        absent tag textually distinguishable            = true
ARM 3 — CONTROL: is any component the appliance opened a symlink?
        registry.ollama.ai                        symlink=false
        registry.ollama.ai/library                symlink=false
        registry.ollama.ai/library/bigtag         symlink=false
        registry.ollama.ai/library/bigtag/latest  symlink=false
```

**MEASURED AGAINST THE PENDING FIX, NOT ONLY AGAINST HEAD — this is the part that matters for routing.** I
built `24SEC-5`'s shape B (`ReadWholeNoFollow` in `read.go` sharing the one bound, pointed at `:235`) in
`/tmp/pv60b`, confirmed it closes all four of `24SEC-5`'s own arms and holds both anti-vacuity directions, and
then re-ran the probes above against it. **Every line of both outputs above is byte-identical under HEAD and
under the fix.** ARM 3 is why, and it generalises beyond the shape I happened to build: since **not one
component the appliance opens is a symlink**, no fix that constrains the entry type of the components the
appliance opens — either candidate shape — can observe this. It is not that shape B is the wrong choice; it is
that this defect is on an axis orthogonal to the one both shapes address.

**Why the gate and its mutant miss it (`docs/06` §0).** `G-STOREn`'s fixture varies the final component and
holds the ancestor constant — the correct construction for `24SEC-3`, and precisely the diagnostic
`gates/zeroize-staging` produced for itself at `24STAGE-P8`. **Censused this pass: the only `os.Symlink` in
`gates/STORE` is `gstoren_blob_link_resolution_test.go:104`, at a blob's final component. No fixture anywhere
in `gates/` plants a symlink at `<root>/manifests` or at any store ancestor.** The ancestor template exists and
is green — `gates/zeroize-staging/g_stg_ancestor_test.go` (`G-STG-v`) — one unit over, which is the same
sentence `24SEC-6` had to write.

**Standing first, so this is not read as a discovery claim.** Builder r27 **named** `<root>/manifests` — 
`H-r27-4`: *"'Refuse a link at an appliance-derived ancestor' is clean for `<root>/blobs` and `<root>/manifests`
and is brick-the-boot one component further down."* That is correct and it is why this row is cheap. What r27
did with it was bound how far a *blob-side* fix may go; it was never measured, and it is not in a row.
**`24SEC-6`'s row is scoped to the blob derivation throughout** — its evidence column names `:120`, its fix
property says "the blob directory", and its gateable arm 1 says "`<root>/blobs` replaced by a symlink". So a
reviewer who builds `24SEC-6` exactly as written closes one derivation and leaves this one standing. **This is
the same shape that produced `24SEC-5` from `24SEC-3` — a fix at one site is a hypothesis about a CLASS, with
the class drawn one derivation too narrow — and it is the same shape `24SEC-6`'s own row complains about when
it observes that `H-24SEC-3-2` appeared in 0 rows of `OPEN-FINDINGS.md`. A declaration in a REPORT is not
routing.**

**Reachability / blast radius.** Same adversary class and therefore the same ceiling as `24SEC-5`/`24SEC-6`:
it needs write access inside the store root — one `mv` plus one `ln -s`, no crafted digest, no manifest
control, no symlink at any content-addressed name. **PROVENANCE IS NOT LAUNDERED** (the manifest still hashes
to the pin the caller supplies); the broken property is CONTAINMENT, and `docs/01` §3 tripwire 3 is intact on
this route.

**The shape of the fix — a property, not code, and the honest routing question stated plainly.** *The
manifests directory is the one the appliance resolved when it was pointed at the store, not whatever
`<root>/manifests` names at the moment of each call.* **This may well be a WIDENING of `24SEC-6` rather than a
row of its own — same axis, same fix property, one derivation over — and that is the reviewer's call, not
mine.** I file it separately only because `24SEC-6` as written does not select it and the reviewer reads rows.
`G-STG-v` remains the template to copy. **Anti-vacuity, load-bearing and already demonstrated by this pass's
own fixtures:** on macOS `t.TempDir()` and `os.MkdirTemp` sit under `/var`→`/private/var`, so a store root
under a symlinked ANCESTOR must still be available, resolve and verify — every probe above ran in exactly such
a tree. The line `G-STG-v` draws is the one that matters here: everything above `<root>` is the operator's own
configuration; `<root>/manifests` is derived by the appliance.

---

## 2. What I could NOT break — cleared, with the measurements

Recorded so the next prover does not re-run them blind, and so "the prover found nothing here" is
distinguishable from "the prover did not look".

**C1 — `G-STOREn`'s three mutants really do partition the three-armed gate, and each reds it alone.** The
reviewer's claim, re-measured by me in a clone with `-v` on the CURRENT tree rather than inherited:

| mutant | assertions fired, measured |
|---|---|
| `…-presence-stat-follows-the-link` | `:157`, `:181` — both symlink `Available(...)==true`, and nothing else |
| `…-streaming-open-follows-the-link` | `:166` (disclosure), `:184` (`VerifyArtefact` NIL), and nothing else |
| `…-entry-kind-question-is-narrowed` | `:244` — the DIRECTORY's `Available==true`, alone |

The partition is exact and each mutant reds `G-STOREn` and no sibling. **One cosmetic defect, recorded and
NOT filed as a row because it changes nothing a reader would do:** the line numbers the reviewer published in
`REVIEW-24SEC-3-accept.md` §2 and in `gates/STORE/CONTRACT.md` (`:147`/`:156`/`:171`/`:174`) are the
**pre-arm-3** file's, and the CONTRACT sentence "partition the gate's FOUR assertions exactly" describes a
gate that now has ten. The content of the claim is right; only its coordinates rotted when arm 3 landed 85
lines in. Worth one sentence at the next acceptance, not a cycle.

**C2 — five of `G-STOREn`'s ten assertions fire under no mutant, and I could not turn that into a finding.**
Unfired: `:164`, `:175`, `:252`, `:255`, `:260`. The gate **declares** the fifo pair (`:255`/`:260`)
over-determined by `G-STOREh`'s size clause, in its own comment, rather than taking credit for it. Of the
rest, `:164` is perturbed by `gstorec-skip-blob-content-hash` in a sibling gate, and `:252`/`:175` are
over-determined by the kernel (`read(2)` on a directory) and by the strictly stronger assertion above them. No
separately-perturbable unobserved clause survived the check. **The gate is honest about its own
over-determination, which is the thing that made this cheap to clear.**

**C3 — builder r27's pricing survives independent measurement, and I extended its scope.** r27 checked
`gates/{bounded-read,STORE,loadverify,L1.3}` — four units — and concluded *"no gate in the tree can currently
tell the fixed store from the broken one"*. **Four of fifty-three is not the tree, and that inference is the
one habit this project's own laws name (*scope a casualty prediction TREE-WIDE*).** So I ran it properly, on a
quiescent box, both trees:

| | baseline (HEAD) | shape B |
|---|---|---|
| `go test -tags gate -count=1 -p 1 ./gates/...` | **52 ok / 1 FAIL** (`antipattern`) | **52 ok / 1 FAIL** |
| per-unit verdict diff | — | **IDENTICAL, 53/53** |
| A03 ledger | **14** | **14, entry-for-entry identical** |
| `--verify-applies` tree-wide | 0 rot | **exactly 1: `g-br-a`** |

**r27's conclusion is CORRECT and is now measured at the scope it was stated at.** The new exported
`ReadWholeNoFollow` does not enter the A03 ledger because it has a production caller, which is the ledger's
stated predicate. The reasoning habit is still worth naming even though it cost nothing here.

**C4 — r27's `ReadWhole` census is exact.** Independently counted, non-gate, non-test: **eleven** production
callers — `cmd/scd` ×3, `cmd/superd` ×2, `services/inference` ×2, `services/knowledge` ×2, `core/dekblob`,
`core/capability`. r27's correction to `24SEC-5`'s *"both of its other callers"* is right, and its
side-classification matches mine.

**C5 — `24SEC-5` reproduced independently of pass 59**, real `OllamaStore`, symlink at the derived manifest
path: `Available=true`, `Resolve().ManifestDigest` = the outside file's own hash, `VerifyArtefact=<nil>`,
`Open()` returned 301 bytes of the outside file, and the bound refusal disclosed `3000017`. Shape B closes all
four and the ordinary in-root manifest still resolves, is available and verifies.

**C6 — no third derivation.** `Open` returns the manifest bytes through the same `loadManifest`, so it is
`24SEC-5`'s route and not a site of its own. The store's two derivations are two.

---

## 3. Tripwires (`docs/01` §3), this pass

Executed, not inherited: the 53-unit `-tags gate` run above is the execution, **0 skips**.

1. **The seal fails closed** — `zeroize-plaintext`, `zeroize-shred`, `zeroize-staging`, `provision-dek`,
   `provision-reopen`, `L0/l01`–`l05` all `ok`. **INTACT as gated.**
2. **The sandbox denies network by enforcement** — **UNREACHABLE-BY-PROVER**, and this is the *nineteenth*
   consecutive pass. The `-tags gate` arm is green; the arm that proves denial on real hardware is `livegate`
   and needs the box. Last genuinely proven on hardware: `REVIEW-L1.3-g13e-live-certified.md`. **A
   load-bearing property no automated pass can see is itself a standing item for Dave.**
3. **Provenance never launders** — `verb-cite`, `verbs`, `verbs-substance`, `guard-output`, `L2.1`–`L2.6` all
   `ok`; and **checked directly on this pass's own routes**: `24SEC-5`, `24SEC-6` and the new `24SEC-7` all
   leave attestation intact — the bytes still hash to what the manifest states and the manifest to the pin.
   **INTACT.**
4. **The record is append-only** — `retraction`, `L3/l31`–`l35` all `ok`. **INTACT as gated.**
5. **No unauthenticated file read on the loopback API** — `STORE`, `wire`, `operator` all `ok`, **and the
   gated form is green while three measured routes defeat the containment half of it at HEAD**: `24SEC-5`
   (final component, manifest), `24SEC-6` (ancestor, blobs) and `24SEC-7` (ancestor, manifests). All three
   need write access inside the store root, so this is not an unauthenticated remote read — but stated
   plainly: **the tag→path derivation is NOT currently confined, on either of the store's two derivations, on
   either axis, and all three routes are open rows.** `24SEC-1`'s traversal template holds; what it does not
   cover is the object-versus-name question on any component.

---

## 4. Probe classes run this pass

**NEW:**
- **Take the axis a row was measured on and apply it to the OTHER member of the same census the row itself
  states.** `24SEC-6`'s row says the store derives exactly two paths and then measures one. Running the
  identical construction on the second needed no imagination — only reading the row's own arithmetic. This
  produced `24SEC-7`.
- **Measure a candidate defect against the PENDING FIX, not only against HEAD.** Building the queue-head fix
  in a throwaway clone first, then probing *that* tree, is what converts "another instance" into "an instance
  the work in flight does not close". Without it `24SEC-7` would have looked like a duplicate of `24SEC-5`.
- **Assert the CONTROL that makes a finding shape-independent.** Measuring that *no component the appliance
  opens is a symlink* is what lets the conclusion generalise past the one fix shape I built, instead of
  needing a run per shape.
- **Re-scope an in-loop claim to the population it was stated over.** r27 said "no gate in the tree" from four
  units; running all 53 turned a plausible inference into a measurement (and confirmed it).
- **Diff the A03 LEDGER entry-for-entry, not its count**, so a fix that swapped one entry for another could
  not read as "unchanged at 14".

**REPEATED:** disposable `git clone` at a committed HEAD, tree verified clean after every probe · reproduce my
own prior pass's exploit independently before judging the round that acted on it · anti-vacuity control in the
same run · re-measure a reviewer's partition claim with `-v` on the CURRENT tree rather than inheriting it ·
independent census of a corrected count · commit before `--verify-applies` (the standing law: a dirty tree
reports false rot tree-wide) · `just gates` run quiescent · tripwires executed, not inherited · record what
could not be broken.

**NOT RUN, named:** `--apply-all` tree-wide — the reviewer ran it over the two units that changed
(16/16, 10/10) and I verified the six re-authored rots are inside those two runs, so a tree-wide RED sweep
would re-measure 425 unchanged mutants for no delta. **Worth stating as a structural fact rather than a
finding, because it is easy to misread:** `just mutants` asserts APPLY tree-wide and RED nowhere — only 26 of
451 mutants got a RED check this round, and that is by design, not by omission · the LIVE arms of tripwires 1
and 2 · shape A of `24SEC-5` was priced by r27 and not rebuilt by me (C3 measures shape B; ARM 3's control is
what makes `24SEC-7` independent of the choice) · `24SCRATCH-P1`'s cross-uid step — **EIGHTEENTH** consecutive
pass, a missing capability rather than a to-do.

**§4b, the intent pass — NOT re-run in full this pass, deliberately, and that is a scheduling claim I should
be held to.** Pass 59 ran it one pass ago against `docs/00` read from the file, and its finding was about the
prover's own compression (an index roughly 25/28 exam machinery, near-empty on the product half). Re-running
a judgement that depends on *my* compressed context one pass later would produce the same answer for the same
reason, which is not evidence. I re-measured only its **numbers**, which are cheap and objective, and they are
unchanged: **`ingestion/**` last touched `d86b83ce`, 2026-07-25 — Docling PDF ingestion still has zero commits
ever; UI last touched `af62877b`, 2026-07-28; 60 commits today.** The adjudication remains Dave's and
`24PLAN-P1` already asks it; **no second row.**

---

## 5. Process

One row appended to `OPEN-FINDINGS.md` (`24SEC-7`), `OPEN · REVIEWER lane` — routing only; `Status` is Dave's
and I did not set it. No existing row edited. No `gates/` file and no product file written. `/tmp/pv60`,
`/tmp/pv60b` and `/tmp/pv60c` are disposable clones; `git status --porcelain` was verified empty in the two
unmodified ones after every probe, and every probe file was deleted before any tree-wide run so it could not
perturb a gate.

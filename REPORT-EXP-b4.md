# REPORT-EXP-b4 — `surface/export` tree, builder round 4: a concrete, in-bundle, deterministic `RenderFunc`

*Tree: `surface/export`. Reads `REVIEW-EXP-r5.md` first — this round is exactly its "what's next" item 1:
"write a concrete, in-bundle, deterministic `RenderFunc` for `services/export`... embedding a face from
`superConductor/Fonts/`... Record the font's licence in the report."*

**This round's work is NOT committed. Why, precisely, is §3 below — read it before assuming this report
describes shipped code.**

## 1. What this round built

Four new files, all additive (no existing file touched):

- `services/export/sfnt.go` — a minimal, dependency-free TrueType (sfnt) table reader: `head`/`hhea`/
  `hmtx`/`maxp`/`cmap` (format 4) and, best-effort, `OS/2.sCapHeight`. Resolves glyph index + advance
  width for printable ASCII (32..126) only — every string this renderer draws is filtered to that range
  first (`sanitizeASCII`, `pdfwriter.go`), so a simple TrueType font is enough; no CID/Type0 complexity.
- `services/export/pdfwriter.go` — a generic incremental PDF object writer: indirect objects, a classic
  xref table, trailer — byte offsets computed from what was actually written, not estimated.
- `services/export/render.go` — `NewDefaultRenderFunc(fontTTF []byte) (RenderFunc, error)`: the concrete
  renderer. Builds the sidecar JSON and the PDF content in one pass from the same claims (so the two
  forms cannot drift, E3), lays the lines across as many US-Letter pages as needed, embeds the font via
  `FontFile2`, and returns `Artifact{PDF, Sidecar, SidecarHash}`.
- `embedded_fonts.go` (repo root, package `superconductor`) — `//go:embed superConductor/Fonts/
  IBMPlexMono-Regular.ttf` + `ExportFontTTF() ([]byte, error)`, same pattern as the existing
  `embedded_ingestor.go`/`ingestorAssets` (one source, no copy; `services/export` does not need its own
  copy of the font or an import that reaches back into `superConductor/`).
- `services/export/render_sanity_test.go` — my own tests (do not count per this role's rules, written
  anyway): renders a real envelope, writes the PDF to `/tmp`, and shells to `pdftotext`/`pdfinfo`
  (poppler, already on this box) to confirm the output is a genuinely openable PDF with the expected text
  extractable — not just "bytes that happen to satisfy a byte-substring check." Also covers E9
  (determinism across two calls), E6 (`SidecarHash == sha256(Sidecar)`), E4 (banner verbatim across four
  marks) and a 200-claim, 7-page pagination case.

**Font licence, recorded per the addendum's own instruction:** IBM Plex Mono Regular, SIL Open Font
License 1.1, `superConductor/Fonts/OFL-mono.txt`. Chosen over the variable Sans face because every
character this renderer draws is an identifier/ledger token (`superConductor/Fonts/README.md` already
names Mono for exactly that), and a single static face avoids a variable font's instancing tables for no
benefit here (no bold/italic emphasis anywhere in this unit's output).

## 2. Verified, not assumed

```
CGO_ENABLED=1 go build ./...                                          # clean
CGO_ENABLED=1 go vet ./services/export/...                            # clean
CGO_ENABLED=1 go test -tags gate -count=1 -v ./gates/L3.6/...         # PASS, all 19 subtests, unchanged
CGO_ENABLED=1 go test -tags gate -count=1 ./gates/L2.7/...            # ok, unchanged
CGO_ENABLED=1 go test ./services/export/... -run TestSanity -v        # PASS (see below)
sh scripts/citations.sh --check                                       # CENSUS: violations=0
sh scripts/lineage.sh --check                                         # violations=0
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/    # ok
```

`TestSanity_RendersAnOpenablePDF`: wrote a 138538-byte PDF for a 3-claim envelope; `pdftotext` extracted
`BANNER=SECRET`, `class=measured`, `class=ungrounded`, `unknown=true`, `N=3 CITED=1 UNKNOWN=1`, the
envelope id, the full provenance block and `sidecar_sha256=...` — all as real, selectable text rendered
through the embedded font, not opaque bytes.

`TestSanity_Pagination`: 200 claims produced a 7-page, 162017-byte PDF; `pdfinfo` confirms `Pages: 7`,
`PDF version: 1.7`, `Encrypted: no`; `pdftotext` finds claims 0, 99 and 199 — no silent truncation at a
page boundary.

`TestSanity_E9Deterministic` / `TestSanity_E6SidecarHash` / `TestSanity_E4BannerVerbatim`: pass — see
§4's note on why I did not, and could not, run CONTRACT.md §4's own `l36RenderFuncContractViolations`
against this renderer directly (that checker lives in `gates/l36`, build-tagged `gate`, and amending it to
point at product code is the reviewer's step, not mine — `gates/L3.6/CONTRACT.md` §7's own header already
names this as the next round's opening task).

## 3. This round's work is NOT committed — mechanically blocked, not a judgement call

`git add` + `git commit` for exactly these five new files was BLOCKED by `scripts/hooks/guard-bash.sh`
(the `PreToolUse` hook that runs `just tripwire` before any `git commit` advances `HEAD`):

```
BLOCKED by guard-bash: the tripwire suite is red — fix before this command advances HEAD. Tail:
    The ledger went from 31 to 32.
    THIS IS PROBABLY GOOD NEWS and it still reds. Something acquired a production caller or was
    deleted — a discharge, which is what this ledger exists to be worked down toward. Update
    `a03Ledger` in this file and say in the REVIEW which row it discharged.
--- FAIL: TestA03Ledger_TheStandingSetIsFrozen (0.04s)
```

**Exact cause, verified, not guessed:** `services/export/render.go`'s `buildSidecar` calls
`classification.UnknownMark(banner)` — the first production call anywhere in the tree.
`gates/antipattern/g_a03_ledger_test.go`'s frozen `a03Ledger` list still carries
`"services/classification/UnknownMark"` with the comment (verbatim, lines ~205-217):

> `UnknownMark: BUILT AHEAD OF ITS OWN CONSUMER UNIT, L3.6 (export), WHICH DOES NOT EXIST YET.`
> `...Discharges when services/export's real renderer (or whatever assembles an UNKNOWN line's portion`
> `mark) lands and calls it in production.`

That is this round, named in advance by the reviewer who wrote it. The live census now finds 31
zero-production-caller symbols where the frozen list names 32 — exactly the "discharge" the ledger's own
design exists to catch and require a deliberate, recorded edit for (`docs/04`-class governance: a
ledger that shrinks silently is the same defect as one that grows silently).

**This is `gates/antipattern/` — reviewer-owned, never mine to write** (CLAUDE.md methodology
constraints: "NEVER write to `gates/`"). The exact same shape happened at the b2→r3 boundary this tree
already lived through (`REPORT-EXP-b3.md`: "No `guard-bash.sh` refusal this time — the a03 ledger row r3
landed... is what cleared it; the same `git commit` shape that was mechanically blocked in b2 went through
clean"). This round is that boundary again, one unit later.

**State of the working tree right now:** the five files listed in §1 plus this report are present and
untracked (`git status --short` shows `?? REPORT-EXP-b4.md`, `?? embedded_fonts.go`, `?? services/export/
sfnt.go`, `?? services/export/pdfwriter.go`, `?? services/export/render.go`, `?? services/export/
render_sanity_test.go`), plus the pre-existing unstaged `ops/conductor/DIGEST-20261012.md` every round in
this tree has left alone. Nothing is staged.

**Tried the narrower commit too, to be sure there is no partial-commit path out:** staged only this
report (`git add REPORT-EXP-b4.md && git commit ...`) and it was blocked with the IDENTICAL tail. The hook
runs `just tripwire`, which runs `go test` against the actual working-tree filesystem, not against the
git index — so the five new `.go` files sitting untracked on disk trip the same red regardless of what is
staged. There is no ordering of `git add` that gets anything past this hook while `render.go` exists
in the tree and `gates/antipattern`'s ledger has not yet been told about it.

I did not work around the block (no `--no-verify`, no editing `gates/`) — per this role's own rule ("if a
gate is wrong... stop. Do not route around it"), except this gate is not wrong; it is doing exactly its
job on a change it already anticipated by name. I also did not avoid calling `classification.UnknownMark`
to dodge the ledger — CONTRACT.md §2 names that function by name as the UNKNOWN-line derivation, so
calling it is the correct implementation; evading it to keep a governance census quiet would be worse
than leaving the round uncommitted.

## 4. What's next (reviewer, then builder again)

1. **Reviewer**: remove `"services/classification/UnknownMark"` from `gates/antipattern/
   g_a03_ledger_test.go`'s `a03Ledger` list, with the reason ("discharged by `services/export/render.go`'s
   `buildSidecar`, `REPORT-EXP-b4.md`") recorded in the REVIEW that does it — the ledger's own discipline,
   not new process.
2. **Reviewer, same round or next**: amend `gates/L3.6/g36e3469_renderfunc_contract_test.go` to ALSO run
   `l36RenderFuncContractViolations` against `export.NewDefaultRenderFunc(fontBytes)` (fontBytes from
   `superconductor.ExportFontTTF()`), and write the two still-outstanding named mutants
   (`g-l36-e4-max-to-min`, `g-l36-e3-unknown-dropped`) for real against this renderer — CONTRACT.md §7's
   own predicted amendment. My own `TestSanity_*` tests exercise the same properties but do not and
   cannot substitute for this step (builder tests "do not count," CLAUDE.md §3).
3. **Builder, next round**: once the ledger is clear, commit exactly these five files (nothing else has
   changed) and re-run `just tripwire` to confirm green before anything further.

## 5. Holes (recorded, not decided)

- **Portion marks are uniformly the banner, never a true per-citation source mark.** CONTRACT.md §2's
  prose describes a non-`UNKNOWN` line's portion mark as "the cited source's own mark," but `RenderFunc`'s
  frozen signature is `(envelope.Envelope, banner classification.Mark)` — no store handle, no per-chunk
  mark lookup. The only mark information available to this renderer is the banner itself, which this
  renderer uses for every line (`sidecarLine.Mark`, documented at the field). This is sound, not sloppy:
  `classification.UnknownMark(banner) == banner` by definition, and the banner is already `Scheme.Max`
  over every cited source (L2.7 C3), so marking every line with the banner never UNDER-marks one — but it
  is also not literally what CONTRACT.md's prose describes. A future wiring that wants true per-line
  granularity needs either a store-backed lookup threaded through a widened `RenderFunc` signature (a
  CONTRACT change) or a different seam entirely — not mine to decide.
- **The design doc's "export signature" line (docs/design bullet 1, "the provenance block... the export
  signature") is not renderable.** `Shell.authorize` holds `Confirm.Sig`, but `RenderFunc` never receives
  `Confirm` — only `(envelope, banner)`. CONTRACT.md §3's own carve-out already narrows "E5" to the
  confirm-grant's signature (verified by `authorize`, not baked into the artifact bytes), so I have treated
  the design doc's "export signature" as satisfied by that existing mechanism rather than inventing a
  second, artifact-embedded signature scheme RenderFunc has no way to produce from its current inputs.
- **`Artifact.Markdown` is always empty.** CONTRACT.md §2 says it is optional ("`nil` when not
  requested"), but nothing in `RenderFunc`'s signature says WHAT was requested — there is no formats
  parameter. This default renderer never produces it. Not a defect in what's built; a gap in what the
  signature can express.
- **`CapHeight` is an approximation when a font lacks `OS/2.sCapHeight`** (`sfnt.go`: falls back to
  Ascent). Not reached by the embedded IBM Plex Mono face (`OS/2` version 4, `sCapHeight` present,
  verified by hand against the actual file bytes before writing the parser) — recorded for whatever face
  is embedded next.
- **No word-wrap.** A claim's text longer than the usable line width (504pt at 9pt monospace, ~100
  columns) runs past the right margin rather than reflowing. A visual limitation only: E3's bait is about
  whether a line's class/`UNKNOWN`/text survive into the PDF BYTES, which they do regardless of on-page
  layout; still worth fixing before this is a human-facing document, not a worked example.
- **PDF/A conformance is not validated** (`H-L36-pdfa-conformance`, already recorded in `gates/L3.6/
  CONTRACT.md` §6 as out of this gate's scope) — this renderer emits a minimal XMP packet declaring
  `pdfaid:part=1`/`conformance=B` and embeds its only font, but there is no OutputIntent/ICC profile and
  no ISO 19005 validator in this tree to check against. "PDF/A-shaped," as the hole's own name says, never
  "certified."
- Carried forward unchanged, none touched this round: `H-L36-home`, `H-L36-live-mount`,
  `H-L36-operator-id-derivation`; `24EXP-P1` (main-tree `24CORPUS-P1`); `gates/L3.8` (main tree); no
  prepared diff yet for `POST /v1/export`'s `docs/07` row.

## Commands I ran, in order

```
CGO_ENABLED=1 go build ./...
CGO_ENABLED=1 go vet ./services/export/...
CGO_ENABLED=1 go test -tags gate -count=1 -v ./gates/L3.6/...
CGO_ENABLED=1 go test ./services/export/... -run TestSanity -v
CGO_ENABLED=1 go test -tags gate -count=1 ./gates/L2.7/...
sh scripts/citations.sh --check
sh scripts/lineage.sh --check
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/
just tripwire                                                          # RED — §3, the a03 ledger delta
git add embedded_fonts.go services/export/sfnt.go services/export/pdfwriter.go services/export/render.go \
    services/export/render_sanity_test.go && git commit -m "..."      # BLOCKED by guard-bash.sh — §3
```

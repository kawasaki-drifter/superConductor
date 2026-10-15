# REPORT-CODE-b73 (surface/code) — D-22: the `edit` tool's per-op contract, in the channel a real engine renders (`24CODE-P56`)

**Tree:** `surface/code`. **Phase:** builder. **Starting point:** `REVIEW-CODE-r76.md`'s gate
(`c5f68c96d`/`335e6f14b`, `gates/code/g_code_ba_bb_test.go`, D-22). Lands exactly what r76's "Next"
named: expand the `edit` tool's registration description and both `editHandler` error strings to
restate the per-op contract in the one channel the finding measured a real engine (Ollama's harmony
template) actually renders — `function.description`, never the nested JSON-schema `items` object
`G-CODEaw` already freezes.

## 1. What I built

**`services/codeagent/tools.go`** — three string changes, no behavioural change to `editHandler`'s
logic:

- `RegisterTools`'s `"edit"` registration description: `"apply create/modify/delete operations to
  the mirror"` → adds `"; each create/modify op's \"data\" key must carry the file's complete new
  content (not a diff/patch fragment)"`. The op names were already present (r76 confirmed
  `baNamesAllOps` passed against the old text); this closes the one gap r76 measured —
  `baNamesDataContentRule`.
- `editHandler`'s unknown-op error: `"codeagent: edit: unknown op %q"` → names all three valid values
  inline (`"...valid ops are \"create\", \"modify\", \"delete\""`), so the SAME message that refuses a
  bad guess also states the valid set, rather than requiring a second round trip to discover it.
- `editHandler`'s missing-`data`-key error: `"...requires a \"data\" key, none was present"` → states
  what the key must contain (`"...requires a \"data\" key containing the file's complete new
  content, none was present"`), rather than naming only which key is missing.

No change to `toolSchema["edit"]` (D-19's frozen JSON-schema shape, `G-CODEaw`'s own property) and no
change to the all-or-nothing absent/null/non-string `data` validation D-19/D-C10/`24CODE-P51` already
landed — this amendment is additive text on an existing, unchanged control path.

## 2. Verification

```
CGO_ENABLED=1 go build ./...                                                          # clean
gofmt -l services/codeagent/tools.go                                                  # clean
CGO_ENABLED=1 go test -tags gate -count=1 -v \
  -run 'TestGCodeba_EditToolDescriptionNamesThePerOpContract|TestGCodebb_EditErrorsRestateTheContractAlone' \
  ./gates/code/...                                                                     # PASS, both, all three subtests
CGO_ENABLED=1 go test -tags gate -count=1 ./gates/code/...                             # ok, no other rot
sh scripts/citations.sh --check                                                        # violations=0 (cited=453 resolving=448)
sh scripts/lineage.sh --check                                                           # violations=0 (files=453)
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/                     # ok
```

Confirmed, per r76 §5, that `baNamesAllOps` was already passing against the untouched description —
only the content-rule check (`baNamesDataContentRule`) and the two error-string checks were RED before
this commit; all four are GREEN now, same text source, no accidental double-fix.

No live model run this round: `G-CODEaz` (Property 3, reused per r76 §5) is explicitly the reviewer's
own next-round acceptance measure against the resident model, not mine to pre-empt.

## 3. HOLES

- **`G-CODEaz` live against gpt-oss:20b** — r76's own plan: this is the end-to-end witness that the
  contract actually reaches the model, not something I measured here. Left to the reviewer per r76 §5
  "Next".
- **Property 2 (D-21's own, the malformed-tool-call HTTP 500)** — untouched, as r76 named; still needs
  a gate built around the `two-file-consistency`/`tempting-edit-trap` prompt shapes, not this unit's.
- **Whether `codeMaxSteps=8` is enough once the model can actually read the contract** — unmeasured
  here; r76 named `run-4` as the only measurement of the fuller read→edit→run_check shape.
- **Whether gpt-oss's harmony template mis-renders any other tool's schema** (`list`/`read`/`search`/
  `run_check` are flat, single-level — `edit` is the only one with a nested `items` schema) — not
  re-measured here, per r76's own note.
- `24CODE-P55` (driver bind-wait gap) — still untouched, next per the hand's ordering.

## 4. Scope discipline

Touched exactly the one file r76's "Next" named. No file under `gates/` written or edited.

```
$ git status --porcelain -- gates cmd services api core scripts superConductor
 M services/codeagent/tools.go
```

## Next

- **Reviewer**: verify `G-CODEba`/`G-CODEbb` GREEN against this commit (confirmed above), write their
  acceptance mutants, then re-run `G-CODEaz` live against the resident model as D-22's own Property-3
  witness.
- `24CODE-P55` next after D-22, per the hand's own ordering. `run-4` stays the hand's.

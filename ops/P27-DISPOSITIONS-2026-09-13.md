# P27 — per-symbol export dispositions, prepared not applied

Per operator DIRECTIVE 2026-09-13 (amended): "(1) prepare — do not apply — the census fix for
function-value-assignment detection as an exact diff; (2) prepare the ledger dispositions ONLY for
symbols still caller-less under the fixed census, each with its reason; (3) both diffs + the per-symbol
investigation live in the work-record; tripwire red at session end is the documented, correct outcome,
labeled 'reviewer application pending.'"

**Neither diff below has been applied.** `gates/` was not written to at any point in this
investigation — verified by `git status --short gates/` reporting empty throughout. Both diffs were
tested against a standalone replica of the census logic, built and run OUTSIDE `gates/`
(`/tmp/p27-census-scratch/main.go`, not committed), so their effect is verified without touching the
directory the reviewer owns.

## The 9 flagged symbols — investigation, not guesswork

`TestA03Ledger_TheStandingSetIsFrozen` (`gates/antipattern/g_a03_ledger_test.go`) flagged 9 exported
`api/grounding` symbols as newly zero-caller once `24TRIP-P26`'s fix restored the gate build (see
`ops/MAINTENANCE-24TRIP-P26-2026-09-11.md`). None of the 9 are exports this session's own A1/A2 work
introduced — checked directly against `claimContentFloor`, `isInBandRefusal`,
`ExtractQuestionEntitiesFromCorpus`, `QuestionHasContent`, `QuestionContentFallbackCovers`: none match.

### The census has a real, measured blind spot: function-value assignment

`a03DeadSet` (`gates/antipattern/antipattern_test.go`) only credits a symbol as "called" when it
appears as `call.Fun` inside an `*ast.CallExpr`. This repo uses a strategy-pattern idiom in exactly the
places 4 of the 9 symbols are actually wired:

```go
scoreOf := grounding.ChunkEntailmentScoreWithFallback   // cmd/scd/attribute.go:337
scoreOf = grounding.WholeChunkEntailmentScoreWithFallback // cmd/scd/attribute.go:339
backsClaim := grounding.ChunkBacksClaimWithFallback       // services/agent/backing.go:147
backsClaim = grounding.WholeChunkBacksClaimWithFallback   // services/agent/backing.go:149
```

The function is assigned to a variable and invoked later via that variable — never via a direct
`grounding.Foo(...)` `CallExpr` the census's `ast.Inspect` visitor recognizes. **Verified empirically**,
not asserted: a standalone Go program replicating `a03DeadSet`'s exact logic (same `walkGo`,
`isEntrypoint`, AST walk) reproduced the real gate's current output exactly (24 total dead symbols,
matching `TestA03Ledger_TheStandingSetIsFrozen`'s own failure body: "the ledger went from 15 to 24").
Adding `*ast.AssignStmt`/`*ast.ValueSpec` handling for the SAME (bare Ident / import-aliased
SelectorExpr) credit logic the existing `CallExpr` case already uses, and re-running, drops the dead-set
to 20 — removing EXACTLY these 4 symbols and no others:

```
api/grounding/ChunkBacksClaimWithFallback
api/grounding/ChunkEntailmentScoreWithFallback
api/grounding/WholeChunkBacksClaimWithFallback
api/grounding/WholeChunkEntailmentScoreWithFallback
```

**Disposition: production caller (confirmed real, census blind spot).** No ledger entry needed for
these 4 once the census fix lands — they have genuine production callers today.

### The remaining 5 — genuinely caller-less, ledger registration prepared

After the census fix, 20 − 15 (frozen) = 5 new entries remain: `ChunkMentionsAllEntities`,
`ExtractEntityWords`, `QuestionRelevanceScoreTruncated`, `WholeChunkBacksClaim`, `RerankAndTrim`. Each
checked directly (not assumed) for a `gates/` caller (the same rescue `ChunkBacksClaim`'s existing
ledger row already documents) — `grep -rl <symbol> gates/` returned empty for all 5. Each has a distinct,
specific reason (RerankAndTrim: deliberate documented retirement; ChunkMentionsAllEntities: superseded
by its own widening; ExtractEntityWords: built for a consumer that took a different final shape;
QuestionRelevanceScoreTruncated: Phase 2b instrumentation parked with its own gated feature;
WholeChunkBacksClaim: the same bare/WithFallback split ChunkBacksClaim's own accepted row already
records, one level over, without that row's gate-driven rescue) — full reasoning is in the ledger diff
below, per-symbol, not a blanket note (the ledger's own rule: docs/04 #11/#12, a recorded governance
decision, not bookkeeping).

**A caution on the operator's own framing, stated plainly rather than silently reconciled**: the
adjudication (`ops/DEPLOY-WINDOW-RECORD-2026-09-10.md`) characterizes all 9 as "test-enabling exports
from the gate-dark period." None of the 5 remaining symbols have any `gates/` reference at all (checked
directly), so that specific framing does not match what this investigation found for these 5 — they
read as ordinary superseded/parked/pending-consumer exports, not test-enabling ones. Noted for the
reviewer's own judgment, not resolved here.

## Diff 1 — census fix (function-value-assignment detection), prepared, NOT applied

Target: `gates/antipattern/antipattern_test.go`. Verified via the standalone replica described above.

```diff
--- a/gates/antipattern/antipattern_test.go
+++ b/gates/antipattern/antipattern_test.go
@@ -83,6 +83,25 @@
 // AMENDMENT (r60, OPEN-FINDINGS `24SPILL-P21`): the census is EXTRACTED from the assertion, unchanged, so
 // that a SECOND gate can read the same one list. A03 is COMMITTED RED by design — it is the
 // governance-precedes-consumer ledger — and a permanently-red verdict cannot carry a signal: `24SPILL-P21`
 // measured a real product mutation whose ONLY effect anywhere in the 65-package exam was this ledger moving
 // from 14 entries to 15, inside a failure body a human has to count by hand. `g_a03_ledger_test.go` is the
 // readable half. Two lists would be `24TRIP-P6`'s defect, so there is one, and it is this one.
+// creditValueRef is the PROPOSED FIX's helper (24TRIP-P27, prepared not applied): credits a bare
+// function-value reference the same way a call is credited -- `x := pkg.Func` / `var x = pkg.Func`.
+// Mirrors the existing CallExpr SelectorExpr handling exactly, so it inherits the same "only an
+// internal import alias counts" discipline that keeps a foreign package from masking a local export.
+func creditValueRef(expr ast.Expr, dir string, aliasDir map[string]string, dotDirs []string, called map[string]bool) {
+	switch e := expr.(type) {
+	case *ast.Ident:
+		called[dir+"\x00"+e.Name] = true
+		for _, dd := range dotDirs {
+			called[dd+"\x00"+e.Name] = true
+		}
+	case *ast.SelectorExpr:
+		if q, ok := e.X.(*ast.Ident); ok {
+			if dd, ok := aliasDir[q.Name]; ok {
+				called[dd+"\x00"+e.Sel.Name] = true
+			}
+		}
+	}
+}
+
 func a03DeadSet(t *testing.T) map[string]string {
@@ -159,22 +178,32 @@
 		ast.Inspect(fi.f, func(n ast.Node) bool {
-			call, ok := n.(*ast.CallExpr)
-			if !ok {
-				return true
-			}
-			switch fn := call.Fun.(type) {
-			case *ast.Ident:
-				// A bare call resolves in the file's own package, or in a dot-imported one.
-				called[fi.dir+"\x00"+fn.Name] = true
-				for _, dd := range dotDirs {
-					called[dd+"\x00"+fn.Name] = true
-				}
-			case *ast.SelectorExpr:
-				// q.Foo(): credit Foo to q's home package ONLY when q is an internal import
-				// alias. `ed25519.Verify` (foreign) and `e.Validate()` (a value receiver) both
-				// fail this and no longer mask a local export.
-				if q, ok := fn.X.(*ast.Ident); ok {
-					if dd, ok := aliasDir[q.Name]; ok {
-						called[dd+"\x00"+fn.Sel.Name] = true
-					}
-				}
-			}
+			switch node := n.(type) {
+			case *ast.CallExpr:
+				switch fn := node.Fun.(type) {
+				case *ast.Ident:
+					called[fi.dir+"\x00"+fn.Name] = true
+					for _, dd := range dotDirs {
+						called[dd+"\x00"+fn.Name] = true
+					}
+				case *ast.SelectorExpr:
+					if q, ok := fn.X.(*ast.Ident); ok {
+						if dd, ok := aliasDir[q.Name]; ok {
+							called[dd+"\x00"+fn.Sel.Name] = true
+						}
+					}
+				}
+			case *ast.AssignStmt:
+				// PROPOSED FIX (24TRIP-P27): credit a bare function-VALUE reference, not only a
+				// call -- see creditValueRef's own doc comment.
+				for _, rhs := range node.Rhs {
+					creditValueRef(rhs, fi.dir, aliasDir, dotDirs, called)
+				}
+			case *ast.ValueSpec:
+				for _, rhs := range node.Values {
+					creditValueRef(rhs, fi.dir, aliasDir, dotDirs, called)
+				}
+			}
 			return true
 		})
```

(Full file-accurate diff: `ops/p27-prepared-diffs/01-census-function-value-assignment-fix.diff`, generated against the real
`gates/antipattern/antipattern_test.go` at this commit — the line numbers above are illustrative of the
change shape; the `/tmp` file is the byte-exact `diff -u` a reviewer can apply directly with `git apply`.)

## Diff 2 — ledger entries for the 5 confirmed-dead symbols, prepared, NOT applied

Target: `gates/antipattern/g_a03_ledger_test.go`, `a03Ledger`'s slice literal. Only valid IF diff 1 lands
first — these 5 are exactly (and only) what remains dead after the census fix.

```diff
--- a/gates/antipattern/g_a03_ledger_test.go
+++ b/gates/antipattern/g_a03_ledger_test.go
@@ -78,4 +78,35 @@
 	"services/seal/SealDEK",
 	"services/seal/UnsealDEK",
+
+	// ADDED 2026-09-13, builder investigation per operator DIRECTIVE (24TRIP-P27 per-symbol
+	// disposition), PREPARED NOT APPLIED -- see ops/P27-DISPOSITIONS-2026-09-13.md.
+	//
+	// RerankAndTrim: DELIBERATE, OPERATOR-DOCUMENTED RETIREMENT. cmd/scd/verbs_prod.go:284: "the
+	// interim cross-encoder reranker is RETIRED FROM THE FUNNEL (26AUG-RET, Dave's DIRECTIVE
+	// 2026-08-31 step 3)... not deleted: services/rerank, cmd/scd-rerank and the loadout's rerank
+	// pins all stay wired and provisioned".
+	"services/knowledge/RerankAndTrim",
+
+	// ChunkMentionsAllEntities: SUPERSEDED BY ITS OWN WIDENING. Its own doc comment:
+	// "ChunkOrDocumentMentionsAllEntities is ChunkMentionsAllEntities widened with a second
+	// evidence scope" -- every real caller moved to the wider function.
+	"api/grounding/ChunkMentionsAllEntities",
+
+	// ExtractEntityWords: BUILT AHEAD OF A CONSUMER THAT TOOK A DIFFERENT SHAPE. Its own doc
+	// comment names cmd/scd/attribute.go as the intended caller; that caller shipped using the
+	// narrower ExtractQuestionEntityWords / ExtractQuestionEntitiesFromCorpus instead.
+	"api/grounding/ExtractEntityWords",
+
+	// QuestionRelevanceScoreTruncated: PHASE 2B INSTRUMENTATION, PARKED WITH ITS OWN FEATURE
+	// (SC_ATTRIBUTION_SECTION_SCOPE_CHALLENGER, unset in every real deployment).
+	"api/grounding/QuestionRelevanceScoreTruncated",
+
+	// WholeChunkBacksClaim: THE SAME BARE/WithFallback SPLIT ChunkBacksClaim'S OWN ACCEPTED ROW
+	// ALREADY RECORDS, one level over -- but with no gates/ caller to rescue it (checked: empty).
+	"api/grounding/WholeChunkBacksClaim",
 }
```

(Full file-accurate diff: `ops/p27-prepared-diffs/02-ledger-entries.diff`.)

## Verification of both diffs together (replica only — `gates/` untouched)

Standalone replica, both fixes applied: dead-set = 20 = 15 (frozen) + 5 (the entries in diff 2) exactly.
Applying both diffs to the real files would make `TestA03Ledger_TheStandingSetIsFrozen` pass.

## Outcome, as instructed

**`just tripwire` remains non-zero-exit at session end.** This is the documented, correct outcome per
the amended DIRECTIVE, not a builder failure: **reviewer application pending** for both diffs above.
Gates green (and Phase B's own gate) stay gated on that application, per this session's own standing
scope (`gates/` is not this session's to write to).

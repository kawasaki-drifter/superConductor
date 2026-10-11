//go:build gate

// Gate L3.9/C3 — Code has no route to the corpus: the TYPE-SURFACE witness.
// docs/design/L3.9-L5.8-code-surface.md C3 · CONTRACT.md §C3.
//
// Written before the implementation, against ../CONTRACT.md, without reading any code.
//
// This gate observes the CALLABLE SURFACE's actual reflect.Type, not an import graph (docs/04
// #10 forbids the latter as a proxy for the former). The jail-enforcement witness — a direct
// read of a store-path canary denied by EFFECT from inside a real RunCheck — is C7's livegate
// file, g_l39_c7_checks_jailed_test.go, which this file's header cross-references rather than
// duplicates. Neither witness alone is the property; CONTRACT.md §C3 says so and §Holes records
// what is NOT covered by either (the tool-dependent bait, deferred to the round C4 lands).
package l39

import (
	"reflect"
	"strings"
	"testing"

	"superconductor/services/codeagent"
)

// forbiddenPkgPrefixes names the import paths a Code-path type must never be built from. Any
// type (including a pointer, slice, array, map key/elem, or channel element of one) whose own
// package path has one of these prefixes is a door shaped to admit corpus material or a store
// handle — the exact thing C3 forbids reaching the Code path in either direction that matters.
var forbiddenPkgPrefixes = []string{
	"superconductor/services/knowledge", // the store
	"superconductor/api/grounding",      // KnownSet, Claim, citation machinery
	"superconductor/services/entail",    // the NLI specialist — reads corpus text
	"superconductor/services/rerank",    // reads corpus text
	"superconductor/core/capability",    // the capability registry — a route to EVERY verb, corpus-reading ones included
}

// walkType recurses through a reflect.Type's structural wrapping (pointer, slice, array, map,
// channel) and calls check on every DISTINCT named type and every primitive it bottoms out at.
// A struct's unexported fields are NOT walked — reflect cannot see into another package's
// unexported fields from here, which is exactly the property under test: if a forbidden type
// could only be reached through an unexported field, it could not be constructed by a caller of
// this package's exported surface either, so there is nothing more for this check to see.
func walkType(t reflect.Type, check func(reflect.Type)) {
	seen := map[reflect.Type]bool{}
	var rec func(reflect.Type)
	rec = func(ty reflect.Type) {
		if ty == nil || seen[ty] {
			return
		}
		seen[ty] = true
		check(ty)
		switch ty.Kind() {
		case reflect.Ptr, reflect.Slice, reflect.Array, reflect.Chan:
			rec(ty.Elem())
		case reflect.Map:
			rec(ty.Key())
			rec(ty.Elem())
		}
	}
	rec(t)
}

// signatureViolations returns one message per offending type found in fn's parameters and
// return values, walked structurally — a type from forbiddenPkgPrefixes, or a bare
// `interface{}`/`any` (a door wide enough to admit a store handle without naming one). A pure
// function, not a t.Fatalf-calling one, so the walker itself can be tested (G-L39-C3b) without
// the meta-testing fragility of driving a second *testing.T.
func signatureViolations(label string, fn reflect.Type) []string {
	var violations []string
	check := func(ty reflect.Type) {
		if ty.Kind() == reflect.Interface && ty.NumMethod() == 0 {
			violations = append(violations, label+" has a bare interface{}/any in its signature — "+
				"a door wide enough to admit a store handle, a corpus chunk, or anything else, "+
				"without ever naming one in an import")
		}
		pkg := ty.PkgPath()
		for _, bad := range forbiddenPkgPrefixes {
			if pkg != "" && strings.HasPrefix(pkg, bad) {
				violations = append(violations, label+" has a type from "+pkg+" in its signature ("+
					ty.String()+")")
			}
		}
	}
	for i := 0; i < fn.NumIn(); i++ {
		walkType(fn.In(i), check)
	}
	for i := 0; i < fn.NumOut(); i++ {
		walkType(fn.Out(i), check)
	}
	return violations
}

func assertSignatureClean(t *testing.T, label string, fn reflect.Type) {
	t.Helper()
	if fn.Kind() != reflect.Func {
		t.Fatalf("assertSignatureClean(%s): not a func type: %v", label, fn)
	}
	for _, v := range signatureViolations(label, fn) {
		t.Errorf("G-L39-C3a FAILED: %s", v)
	}
}

// G-L39-C3a — no exported function or method in services/codeagent has a signature shaped to
// carry a store handle, grounding machinery, or the capability registry.
func TestGL39C3a_NoExportedSignatureCanCarryTheStore(t *testing.T) {
	assertSignatureClean(t, "codeagent.NewWorkspace", reflect.TypeOf(codeagent.NewWorkspace))
	assertSignatureClean(t, "codeagent.DigestTree", reflect.TypeOf(codeagent.DigestTree))
	assertSignatureClean(t, "codeagent.NewMirror", reflect.TypeOf(codeagent.NewMirror))
	assertSignatureClean(t, "codeagent.NewCheckRunner", reflect.TypeOf(codeagent.NewCheckRunner))
	assertSignatureClean(t, "codeagent.RunCheck", reflect.TypeOf(codeagent.RunCheck))

	var ws codeagent.Workspace
	wst := reflect.TypeOf(ws)
	for _, name := range []string{"Root", "Resolve"} {
		m, ok := wst.MethodByName(name)
		if !ok {
			t.Fatalf("Workspace has no method %q", name)
		}
		assertSignatureClean(t, "Workspace."+name, m.Func.Type())
	}

	var m *codeagent.Mirror
	mt := reflect.TypeOf(m)
	for _, name := range []string{"Root", "WriteFile", "Remove", "Close"} {
		mm, ok := mt.MethodByName(name)
		if !ok {
			t.Fatalf("*Mirror has no method %q", name)
		}
		assertSignatureClean(t, "(*Mirror)."+name, mm.Func.Type())
	}
}

// G-L39-C3b — the both-half guard: the walker actually CATCHES a forbidden shape when one is
// present, so G-L39-C3a is not green because the walker is inert. Proven against a LOCAL
// fixture function's bare `interface{}` parameter — the one forbidden shape constructible
// without importing anything (a forbidden PACKAGE cannot be faked without importing it, which
// would defeat the point); planting a real forbidden import in services/codeagent to prove the
// gate would be the thing the gate exists to prevent.
func TestGL39C3b_WalkerCatchesAForbiddenType(t *testing.T) {
	fn := func(x interface{}) int { return 0 }
	v := signatureViolations("fixture", reflect.TypeOf(fn))
	if len(v) == 0 {
		t.Fatal("G-L39-C3b FAILED: signatureViolations found nothing wrong with a bare `interface{}` " +
			"parameter — the walker is inert, and G-L39-C3a's green proves nothing.")
	}
}

//go:build gate

// Shared deterministic helpers for the L3.9 jail-half gate (C1, C2, C3's type-surface witness).
// Reviewer-authored, like everything under gates/.
package l39

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

// repoRoot walks up to go.mod. The gates must work from a clean clone, so nothing here may
// assume a warm dev tree. (Same helper as every other gate package's own copy — each gate
// package is compile-isolated, so it is not shared across directories.)
func repoRoot(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("go.mod not found walking up from cwd")
		}
		dir = parent
	}
}

// mustDir makes a fresh, real (non-symlinked) directory under t.TempDir() and returns its
// EvalSymlinks-resolved path, so every fixture a gate builds starts from a canonical path and
// a later case-folding or symlink probe is testing the production code, not an artefact of the
// test's own setup.
func mustDir(t *testing.T, elem ...string) string {
	t.Helper()
	p := filepath.Join(append([]string{t.TempDir()}, elem...)...)
	if err := os.MkdirAll(p, 0o755); err != nil {
		t.Fatal(err)
	}
	real, err := filepath.EvalSymlinks(p)
	if err != nil {
		t.Fatal(err)
	}
	return real
}

// mustFile writes a file under dir at rel (which may include subdirectories) and returns its
// full path.
func mustFile(t *testing.T, dir, rel string, data []byte) string {
	t.Helper()
	p := filepath.Join(dir, rel)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, data, 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

// publicFuncTypes reflects every exported top-level function in pkg (a package already
// imported by the test binary) whose name is in names, and returns the flattened set of
// parameter and return types it can be called or return a value as. It is used by C3's
// type-surface witness: the claim is not "this file does not import services/knowledge" (an
// import check, forbidden by docs/04 #10) but "no exported signature in this package has a
// door shaped to admit a store handle" — a property about the CALLABLE SURFACE, checked by
// walking the actual reflect.Type of each exported function value the caller passes in.
func publicFuncTypes(t *testing.T, fns map[string]interface{}) map[string][]reflect.Type {
	t.Helper()
	out := map[string][]reflect.Type{}
	for name, fn := range fns {
		rt := reflect.TypeOf(fn)
		if rt == nil || rt.Kind() != reflect.Func {
			t.Fatalf("publicFuncTypes: %q is not a function value", name)
		}
		var types []reflect.Type
		for i := 0; i < rt.NumIn(); i++ {
			types = append(types, rt.In(i))
		}
		for i := 0; i < rt.NumOut(); i++ {
			types = append(types, rt.Out(i))
		}
		out[name] = types
	}
	return out
}

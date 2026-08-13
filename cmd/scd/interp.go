package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Interpreter resolution for provision/ingest, closing 24PROV-P8: the preflight must validate EXACTLY the
// interpreter the ingest child will run — resolved from the CHILD's environment (cmd.Env), not the ambient
// process env, and to an ABSOLUTE path used on both sides so there is one source of truth and no PATH-
// lookup ambiguity anywhere.

// envValue returns the value of key in an env slice of "KEY=VALUE" entries. The LAST match wins, matching
// how exec/POSIX resolve a duplicated key — so a value appended after a base env overrides it.
func envValue(env []string, key string) string {
	prefix := key + "="
	val := ""
	for _, kv := range env {
		if strings.HasPrefix(kv, prefix) {
			val = kv[len(prefix):]
		}
	}
	return val
}

// lookPathIn resolves an executable NAME against a SPECIFIC PATH string (not the ambient process PATH that
// exec.LookPath uses), returning an absolute path. A name that already contains a separator is treated as
// a path and checked directly. This lets the preflight resolve the child's interpreter under cmd.Env.
func lookPathIn(name, pathEnv string) (string, error) {
	if strings.ContainsRune(name, filepath.Separator) {
		if err := executableFile(name); err != nil {
			return "", err
		}
		return filepath.Abs(name)
	}
	for _, dir := range filepath.SplitList(pathEnv) {
		if dir == "" {
			continue
		}
		candidate := filepath.Join(dir, name)
		if err := executableFile(candidate); err == nil {
			return filepath.Abs(candidate)
		}
	}
	return "", fmt.Errorf("%q not found in the child PATH", name)
}

// executableFile reports whether path is a regular (non-directory), executable file.
func executableFile(path string) error {
	info, err := os.Stat(path)
	if err != nil {
		return err
	}
	if info.IsDir() {
		return fmt.Errorf("%s is a directory, not an interpreter", path)
	}
	if info.Mode()&0o111 == 0 {
		return fmt.Errorf("%s is not executable", path)
	}
	return nil
}

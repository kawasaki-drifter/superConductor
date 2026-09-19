//go:build gate

// G-LIN-e / G-LIN-f / G-LIN-g (CONTRACT.md §5, §6, §7) — CANNOT ANSWER proven by execution, `--live` judged
// against a registry the census could actually list, and the evidence zone's contents made visible.
package lineagecensus

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"testing"
)

func wantCannotAnswer(t *testing.T, r result, what string) {
	t.Helper()
	if r.code != 2 {
		t.Errorf("%s — want exit 2 (CANNOT ANSWER), got exit %d:\n%s", what, r.code, r.out)
		return
	}
	if !regexp.MustCompile(`(?m)^LINEAGE: CANNOT ANSWER`).MatchString(r.out) {
		t.Errorf("%s — exit 2 but no `LINEAGE: CANNOT ANSWER` line:\n%s", what, r.out)
	}
	if !noSummary(r.out) {
		t.Errorf("%s — CANNOT ANSWER must print NO summary (a summary is a claim the census ran):\n%s", what, r.out)
	}
}

// denyRead makes p unreadable and PROVES it: a gate that chmods and does not check the chmod bit is a gate
// that cannot fail when the process happens to be root.
func denyRead(t *testing.T, p string, isDir bool) {
	t.Helper()
	if err := os.Chmod(p, 0o000); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(p, 0o755) })
	var err error
	if isDir {
		_, err = os.ReadDir(p)
	} else {
		var f *os.File
		if f, err = os.Open(p); err == nil {
			_ = f.Close()
		}
	}
	if err == nil {
		t.Fatalf("PREMISE UNOBSERVED: %s is still readable after chmod 000 (running as uid %d?) — this gate cannot see "+
			"the effect it exists for, and a skipped gate is a fake control", p, os.Geteuid())
	}
}

// G-LIN-e.1 — an unreadable FILE is CANNOT ANSWER, not a pass over a file never read.
func TestGLin_e_UnreadableFileCannotAnswer(t *testing.T) {
	root := newBase(t)
	baseClean(t, root)
	write(t, root, "svc/locked.sh", "#!/bin/sh\necho hi\n")
	denyRead(t, filepath.Join(root, "svc", "locked.sh"), false)
	wantCannotAnswer(t, census(t, root, nil), "an unreadable svc/locked.sh")
}

// G-LIN-e.2 — an unreadable DIRECTORY holding a bound file. The census's `find` cannot descend into it; the
// exit status of that `find` is what a census must not ignore. Reporting `violations=0` here certifies a
// directory it never opened. (REVIEW-r154 hole 3 stated this as a hypothesis; this makes it a measurement.)
func TestGLin_e_UnreadableDirectoryCannotAnswer(t *testing.T) {
	root := newBase(t)
	baseClean(t, root)
	write(t, root, "svc/locked/bad.sh", boundShell)
	denyRead(t, filepath.Join(root, "svc", "locked"), true)
	wantCannotAnswer(t, census(t, root, nil), "an unreadable directory svc/locked/ holding a bound file")
}

// G-LIN-e.3 — the anti-vacuity floors, and a bad --root. Regression controls: green today, and they stay the
// reason "exit 2" means something in the two gates above.
func TestGLin_e_FloorsAndBadRoot(t *testing.T) {
	t.Run("no_ollama_tag_anywhere", func(t *testing.T) {
		root := t.TempDir()
		for i := 0; i < 30; i++ {
			write(t, root, fmt.Sprintf("svc/s%02d.go", i), "package svc\n")
		}
		wantCannotAnswer(t, census(t, root, nil), "a 30-file tree with no ollama_tag line")
	})
	t.Run("too_few_files", func(t *testing.T) {
		root := t.TempDir()
		write(t, root, "provisioning/loadout.json", "{\n  \"ollama_tag\": \"olmo3:7b\"\n}\n")
		for i := 0; i < 5; i++ {
			write(t, root, fmt.Sprintf("svc/s%02d.go", i), "package svc\n")
		}
		wantCannotAnswer(t, census(t, root, nil), "a 6-file tree")
	})
	t.Run("root_is_not_a_directory", func(t *testing.T) {
		wantCannotAnswer(t, census(t, filepath.Join(t.TempDir(), "does-not-exist"), nil), "a --root that does not exist")
	})
}

// --- G-LIN-f: --live ---------------------------------------------------------------------------------------

// fakeOllama writes an `ollama` executable that answers `list` and nothing else. mode "ok" prints a header
// and the given tags; mode "down" prints an error on stderr and exits 1 with NO stdout (the daemon is down).
func fakeOllama(t *testing.T, mode string, tags ...string) (binDir string) {
	t.Helper()
	binDir = t.TempDir()
	body := "#!/bin/sh\nif [ \"$1\" = \"list\" ]; then\n"
	switch mode {
	case "ok":
		body += "  printf 'NAME ID SIZE MODIFIED\\n'\n"
		for _, tag := range tags {
			body += fmt.Sprintf("  printf '%%s abc123 4.7GB 2 days ago\\n' %q\n", tag)
		}
	case "down":
		body += "  echo 'Error: could not connect to ollama app, is it running?' >&2\n  exit 1\n"
	default:
		t.Fatalf("unknown fake mode %q", mode)
	}
	body += "fi\nexit 0\n"
	if err := os.WriteFile(filepath.Join(binDir, "ollama"), []byte(body), 0o755); err != nil {
		t.Fatal(err)
	}
	return binDir
}

func envWithPath(path string) []string {
	env := []string{"PATH=" + path}
	for _, kv := range os.Environ() {
		if len(kv) >= 5 && kv[:5] == "PATH=" {
			continue
		}
		env = append(env, kv)
	}
	return env
}

func TestGLin_f_LiveRegistryIsJudged(t *testing.T) {
	root := newBase(t)
	baseClean(t, root)
	sysPath := os.Getenv("PATH")

	t.Run("registry_holds_an_excluded_tag", func(t *testing.T) {
		bin := fakeOllama(t, "ok", "olmo3:7b", "qwen3:14b")
		r := census(t, root, envWithPath(bin+":"+sysPath), "--live")
		if r.code != 1 || !regexp.MustCompile(`(?m)^LIVE-WEIGHTS qwen3:14b`).MatchString(r.out) {
			t.Errorf("want exit 1 and a `LIVE-WEIGHTS qwen3:14b` line, got exit %d:\n%s", r.code, r.out)
		}
	})
	t.Run("registry_is_benign", func(t *testing.T) {
		bin := fakeOllama(t, "ok", "olmo3:7b", "gemma3:27b", "gpt-oss:20b")
		wantClean(t, census(t, root, envWithPath(bin+":"+sysPath), "--live"), "a benign registry under --live")
	})
	t.Run("registry_is_empty", func(t *testing.T) {
		bin := fakeOllama(t, "ok")
		wantClean(t, census(t, root, envWithPath(bin+":"+sysPath), "--live"), "a header-only registry under --live")
	})
	// THE HOLE: `ollama list | awk … || cannot …` — the pipeline's status is awk's, so a dead daemon is masked
	// and the census reports violations=0 over weights it never listed.
	t.Run("ollama_list_fails_is_cannot_answer", func(t *testing.T) {
		bin := fakeOllama(t, "down")
		wantCannotAnswer(t, census(t, root, envWithPath(bin+":"+sysPath), "--live"),
			"`ollama list` exiting 1 with no output (daemon down) under --live")
	})
	t.Run("no_ollama_on_path_is_cannot_answer", func(t *testing.T) {
		safe := "/usr/bin:/bin"
		if p, err := exec.LookPath("ollama"); err == nil {
			// LookPath uses THIS process's PATH; only fail the premise if it resolves inside `safe`.
			for _, d := range []string{"/usr/bin/", "/bin/"} {
				if len(p) > len(d) && p[:len(d)] == d {
					t.Fatalf("PREMISE UNOBSERVED: a real ollama sits at %s inside the stripped PATH", p)
				}
			}
		}
		wantCannotAnswer(t, census(t, root, envWithPath(safe), "--live"), "--live with no ollama on PATH")
	})
}

// --- G-LIN-g: the evidence zone's contents are counted -----------------------------------------------------

var evZoneRe = regexp.MustCompile(`(?m)^LINEAGE: evidence-zone bindings: (\d+)$`)

func evidenceCount(t *testing.T, out string) int {
	t.Helper()
	all := evZoneRe.FindAllStringSubmatch(out, -1)
	if len(all) != 1 {
		t.Fatalf("want exactly one `LINEAGE: evidence-zone bindings: <n>` line, found %d in:\n%s", len(all), out)
	}
	n, _ := strconv.Atoi(all[0][1])
	return n
}

// G-LIN-g.1 — a populated zone: 2 files carry a binding; a comment-only file, a *.md, and the gates/ zone do
// not count. Exit stays 0 — the zone is frozen history, not a violation.
func TestGLin_g_EvidenceZoneBindingsAreCounted(t *testing.T) {
	root := newBase(t)
	write(t, root, "ops/x-evidence/probe.py", "MODEL = \"qwen3:14b\"\n")
	write(t, root, "ops/x-evidence/results.json", "{\n  \"model\": \"qwen3:14b\"\n}\n")
	write(t, root, "ops/x-evidence/quiet.py", "# excluded on purpose: qwen\nx = 1\n")
	write(t, root, "ops/x-evidence/NOTES.md", "we ran qwen3:14b once, diagnostic only\n")
	write(t, root, "gates/fx/hostile.go", "package fx\n\nvar attack = \"qwen3:14b\"\n")
	r := census(t, root, nil)
	wantClean(t, r, "a populated evidence zone (frozen history stays exempt)")
	if got := evidenceCount(t, r.out); got != 2 {
		t.Errorf("evidence-zone bindings = %d, want 2 (probe.py + results.json; not quiet.py, NOTES.md or gates/):\n%s", got, r.out)
	}
}

// G-LIN-g.2 — the zero case. A line that is absent at zero cannot be told from a census that never learned to
// count, so the zero is stated too.
func TestGLin_g_EmptyEvidenceZoneStatesZero(t *testing.T) {
	root := newBase(t)
	r := census(t, root, nil)
	wantClean(t, r, "a fixture with no evidence zone")
	if got := evidenceCount(t, r.out); got != 0 {
		t.Errorf("evidence-zone bindings = %d on a fixture with no evidence zone, want 0:\n%s", got, r.out)
	}
}

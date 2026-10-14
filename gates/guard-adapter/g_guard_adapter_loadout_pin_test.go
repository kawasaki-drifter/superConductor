//go:build gate

// G-GO-pin-f / G-GO-pin-g — OPEN-FINDINGS `24GUARD-P2` (f)/(g). Reviewer-authored 2026-10-14, BEFORE any
// fix exists. See CONTRACT.md's "Amendment 2026-10-14" section; this file does not restate the property.
//
// A FIRST DRAFT OF THIS GATE WAS WRONG AND IS CORRECTED HERE (see REVIEW-r308): `cmd/scd/inventory.go`'s
// generic loop over the loadout's served entries already builds a fully-pinned `inventoryModel`
// (Origin/License/Digest/PinnedBy:"loadout") for ANY capability present in the manifest whose NAME
// matches `s.guardModel` — that loop is not role-specific and predates this session (`da9895e7e`). A
// gate that sets `SC_GUARD_MODEL` to literally the same string as the fixture's loadout entry's
// `ollama_tag` passes TODAY, at HEAD, with no fix — it was testing a case the appliance never breaks.
//
// THE ACTUAL DEFECT: `cmd/scd/verbs_prod.go` builds `s.guardModel` ENTIRELY from
// `os.Getenv("SC_GUARD_MODEL")`, defaulting to the hardcoded `"llama-guard3:1b"` when unset — the
// loadout's guard entry is NEVER consulted to CHOOSE the resident tag. So an operator who authors a
// `guard`-capability loadout entry (the attested, single-source-of-truth provenance record `24MBOM-P2`
// asks for) and does NOT also separately set `SC_GUARD_MODEL` to literally the same string by hand gets
// TWO rows at `/v1/inventory`: the loadout's entry, pinned but for a tag nothing serves, and the
// default's tag (`llama-guard3:1b`), unpinned (`PinnedBy: "none"`), which is the one actually in use.
// That is the measured defect this file reproduces — the loadout and the served model can drift, and the
// realistic zero-config deployment (author a loadout, boot) drifts by construction.
//
// Boots the REAL scd binary (no run.sh), SC_LOADOUT pointing at a fixture loadout file, and reads the
// REAL GET /v1/inventory response — the idiom gates/roster/g_roster_boot_test.go and
// gates/posture/g_posture_test.go already established for "boot with SC_LOADOUT, read a System-surface
// verb". No real Ollama engine needs to be reachable: wireVerbs()'s construction path makes no network
// call (NewOllamaStore only resolves a filesystem root string; BindStoreToEngine and router.NewAttesting
// build from closures; NewOllamaProvider refuses only on an empty endpoint string) — only
// handleInventory's own EngineVersion/HeldDigest calls hit the network, and those already degrade to
// engineUp=false / ok=false rather than failing the request when nothing answers. This gate relies on
// that existing, accepted degrade path rather than inventing a new one.
package guardadapter

import (
	"encoding/json"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func ggoPinRepoRoot(t *testing.T) string {
	t.Helper()
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	return filepath.Clean(filepath.Join(wd, "..", ".."))
}

// ggoPinBuildScd builds the REAL PRODUCTION composition — NO "gate" build tag. This is deliberate and
// load-bearing: cmd/scd/verbs_prod.go (the file this unit's defect lives in, guarded by "//go:build
// !gate") is compiled OUT whenever "-tags gate" is set, replaced by verbs_gate.go's fixture-injection
// composition, which never reads SC_LOADOUT into s.guardModel at all and so cannot exercise (or falsify)
// this property either way. Every construction step wireVerbs() takes before s.verbs is assigned
// (NewOllamaStore, BindStoreToEngine, router.NewAttesting, NewOllamaProvider) is a pure/local
// construction — none of them makes a network call — so this boots and serves /v1/inventory with no
// real Ollama reachable, exactly as the //go:build gate composition would, but through the ACTUAL
// production code path this finding is about.
func ggoPinBuildScd(t *testing.T, root, dir string) string {
	t.Helper()
	bin := filepath.Join(dir, "scd")
	build := exec.Command("go", "build", "-o", bin, "./cmd/scd")
	build.Dir = root
	build.Env = append(os.Environ(), "CGO_ENABLED=1")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("G-GO-pin: build scd: %v\n%s", err, out)
	}
	return bin
}

// ggoPinBootScd starts the real scd binary directly — no run.sh, no provision/refresh call — mirroring
// gates/roster's and gates/posture's bootScd idiom (same repo, same precedent).
func ggoPinBootScd(t *testing.T, root, bin string, env []string) (string, string, func()) {
	t.Helper()
	dir := t.TempDir()
	runDir := filepath.Join(dir, "run")
	if err := os.MkdirAll(runDir, 0o755); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(bin, "--run-dir", runDir)
	cmd.Dir = root
	cmd.Env = append(os.Environ(), env...)
	logPath := filepath.Join(dir, "scd.log")
	logf, err := os.Create(logPath)
	if err != nil {
		t.Fatal(err)
	}
	cmd.Stdout, cmd.Stderr = logf, logf
	if err := cmd.Start(); err != nil {
		t.Fatalf("G-GO-pin: start scd: %v", err)
	}
	stop := func() { _ = cmd.Process.Kill(); _, _ = cmd.Process.Wait() }
	var base, token string
	deadline := time.Now().Add(15 * time.Second)
	for time.Now().Before(deadline) {
		a, e1 := os.ReadFile(filepath.Join(runDir, "address"))
		tk, e2 := os.ReadFile(filepath.Join(runDir, "token"))
		if e1 == nil && e2 == nil && len(a) > 0 && len(tk) > 0 {
			base, token = strings.TrimSpace(string(a)), strings.TrimSpace(string(tk))
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	if base == "" {
		b, _ := os.ReadFile(logPath)
		stop()
		t.Fatalf("G-GO-pin: scd did not come up.\n%s", b)
	}
	return base, token, stop
}

// ggoPinLoadout is this fixture's own tag/digest/origin/license — chosen to be unambiguously
// distinguishable from any zero value or the shipped default ("llama-guard3:1b"), so a fix that serves
// SOMETHING non-empty without actually reading the loadout's guard entry still fails the field match.
const (
	ggoPinGuardTag     = "granite3-guardian:8b-pin-gate-fixture"
	ggoPinGuardDigest  = "aa11bb22cc33dd44ee55ff66aa11bb22cc33dd44ee55ff66aa11bb22cc33dd44"
	ggoPinGuardOrigin  = "ibm-granite-pin-gate-fixture"
	ggoPinGuardLicense = "apache-2.0-pin-gate-fixture"
	ggoPinReasonTag    = "sentinel-reason-model:pin-gate-fixture"
	ggoPinReasonDigest = "11aa22bb33cc44dd55ee66ff11aa22bb33cc44dd55ee66ff11aa22bb33cc44dd"
)

// ggoPinLoadoutWithGuard writes a loadout with a reason entry (every manifest needs at least one legal
// entry; router.Manifest.Verify refuses an empty manifest) AND a guard-capability entry naming
// ggoPinGuardTag.
func ggoPinLoadoutWithGuard(t *testing.T, dir string) string {
	t.Helper()
	doc := `{"entries":[` +
		`{"name":"reason-model","ollama_tag":"` + ggoPinReasonTag + `","capability":"reason",` +
		`"tier":"frontier","origin":"local-test","license":"test-only",` +
		`"digest":"sha256:` + ggoPinReasonDigest + `","engine":"gguf","priority":1},` +
		`{"name":"guard-model","ollama_tag":"` + ggoPinGuardTag + `","capability":"guard",` +
		`"tier":"frontier","origin":"` + ggoPinGuardOrigin + `","license":"` + ggoPinGuardLicense + `",` +
		`"digest":"sha256:` + ggoPinGuardDigest + `","engine":"gguf","priority":1}` +
		`]}`
	path := filepath.Join(dir, "loadout.json")
	if err := os.WriteFile(path, []byte(doc), 0o600); err != nil {
		t.Fatalf("G-GO-pin: writing loadout: %v", err)
	}
	return path
}

// ggoPinLoadoutNoGuard writes a loadout with ONLY a reason entry — the honest "no guard pinned" state
// G-GO-pin-g's control needs.
func ggoPinLoadoutNoGuard(t *testing.T, dir string) string {
	t.Helper()
	doc := `{"entries":[` +
		`{"name":"reason-model","ollama_tag":"` + ggoPinReasonTag + `","capability":"reason",` +
		`"tier":"frontier","origin":"local-test","license":"test-only",` +
		`"digest":"sha256:` + ggoPinReasonDigest + `","engine":"gguf","priority":1}` +
		`]}`
	path := filepath.Join(dir, "loadout.json")
	if err := os.WriteFile(path, []byte(doc), 0o600); err != nil {
		t.Fatalf("G-GO-pin: writing loadout: %v", err)
	}
	return path
}

type ggoPinInventoryModel struct {
	Role         string `json:"role"`
	Name         string `json:"name"`
	Origin       string `json:"origin"`
	License      string `json:"license"`
	Digest       string `json:"digest"`
	DigestSource string `json:"digest_source"`
	PinnedBy     string `json:"pinned_by"`
	State        string `json:"state"`
}

type ggoPinInventoryDoc struct {
	Models []ggoPinInventoryModel `json:"models"`
}

func ggoPinGetInventory(t *testing.T, base, token string) ggoPinInventoryDoc {
	t.Helper()
	req, _ := http.NewRequest(http.MethodGet, strings.TrimRight(base, "/")+"/v1/inventory", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("G-GO-pin: GET /v1/inventory: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("G-GO-pin: GET /v1/inventory: status %d, want 200", resp.StatusCode)
	}
	var doc ggoPinInventoryDoc
	if err := json.NewDecoder(resp.Body).Decode(&doc); err != nil {
		t.Fatalf("G-GO-pin: decoding /v1/inventory response: %v", err)
	}
	return doc
}

func ggoPinFindGuardRow(doc ggoPinInventoryDoc, tag string) (ggoPinInventoryModel, bool) {
	for _, m := range doc.Models {
		if m.Role == "guard" && m.Name == tag {
			return m, true
		}
	}
	return ggoPinInventoryModel{}, false
}

// TestGGOPinF_LoadoutGuardEntryIsServedPinnedAtInventory is G-GO-pin-f (24GUARD-P2 (f)): a box booted
// with SC_LOADOUT naming a guard-capability entry, and NO SC_GUARD_MODEL override (the realistic
// zero-config deployment: the operator authors the loadout and boots; they do not also separately set an
// environment variable to duplicate the tag they just wrote into the loadout) serves the LOADOUT'S tag as
// the resident guard, pinned_by "loadout", with the loadout's own origin/license and a loadout-sourced
// digest — never a hardcoded-default row reading pinned_by "none" alongside it.
//
// RED AT AUTHORING: verbs_prod.go builds s.guardModel purely from SC_GUARD_MODEL / the hardcoded default
// "llama-guard3:1b" and never reads the loadout at all — so with no SC_GUARD_MODEL override, the resident
// guard tag is "llama-guard3:1b" regardless of what the loadout's guard entry names, and /v1/inventory
// serves TWO guard rows: the loadout's entry (pinned, but for a tag nothing actually serves) and
// "llama-guard3:1b" (the tag in use, pinned_by "none"). This assertion looks for the LOADOUT's own tag
// served AS THE RESIDENT GUARD and fails today because nothing makes that tag the resident one.
func TestGGOPinF_LoadoutGuardEntryIsServedPinnedAtInventory(t *testing.T) {
	root := ggoPinRepoRoot(t)
	dir := t.TempDir()
	bin := ggoPinBuildScd(t, root, dir)
	loadoutPath := ggoPinLoadoutWithGuard(t, dir)

	base, token, stop := ggoPinBootScd(t, root, bin, []string{
		"SC_LOADOUT=" + loadoutPath,
	})
	defer stop()

	doc := ggoPinGetInventory(t, base, token)

	// Control-within-the-test: if a row for "llama-guard3:1b" (the hardcoded default) exists AND reads
	// pinned_by "none", that is the measured drift itself, named in the failure rather than left silent.
	if defaultRow, ok := ggoPinFindGuardRow(doc, "llama-guard3:1b"); ok && defaultRow.PinnedBy == "none" {
		t.Logf("G-GO-pin-f: observed the drift directly — the hardcoded default tag %q is served "+
			"pinned_by \"none\" alongside (or instead of) the loadout's own guard entry: %+v",
			"llama-guard3:1b", defaultRow)
	}

	row, found := ggoPinFindGuardRow(doc, ggoPinGuardTag)
	if !found {
		t.Fatalf("G-GO-pin-f FAILED (24GUARD-P2 (f)): GET /v1/inventory served no guard row for the "+
			"loadout's own tag %q at all — the loadout names a guard-capability entry for this tag, but "+
			"the appliance's resident guard is still the hardcoded default (\"llama-guard3:1b\"), because "+
			"verbs_prod.go never reads the loadout to choose s.guardModel. Models served: %+v",
			ggoPinGuardTag, doc.Models)
	}
	if row.PinnedBy != "loadout" {
		t.Fatalf("G-GO-pin-f FAILED (24GUARD-P2 (f)): guard row for %q has pinned_by=%q, want \"loadout\". "+
			"Full row: %+v", ggoPinGuardTag, row.PinnedBy, row)
	}
	if row.Origin != ggoPinGuardOrigin {
		t.Errorf("G-GO-pin-f FAILED: guard row origin=%q, want %q (the loadout entry's own origin) — a "+
			"pinned_by:\"loadout\" row that does not carry the loadout's own origin is not actually reading "+
			"the entry.", row.Origin, ggoPinGuardOrigin)
	}
	if row.License != ggoPinGuardLicense {
		t.Errorf("G-GO-pin-f FAILED: guard row license=%q, want %q (the loadout entry's own license).",
			row.License, ggoPinGuardLicense)
	}
	if row.DigestSource != "loadout" {
		t.Errorf("G-GO-pin-f FAILED: guard row digest_source=%q, want \"loadout\" — the digest shown must "+
			"be the operator's pin, not the engine's own report (which this gate's engine cannot even "+
			"supply, since no real Ollama is reachable).", row.DigestSource)
	}
	if row.Digest != ggoPinGuardDigest {
		t.Errorf("G-GO-pin-f FAILED: guard row digest=%q, want %q (the loadout entry's own digest, "+
			"normalised).", row.Digest, ggoPinGuardDigest)
	}

	// The appliance must not ALSO be serving a second, unpinned row for a tag the loadout did not pin —
	// that would mean two guard rows exist (the loadout's, pinned but unused, and the real resident tag's,
	// unpinned) rather than one row that is both resident AND pinned.
	for _, m := range doc.Models {
		if m.Role == "guard" && m.Name != ggoPinGuardTag && m.PinnedBy == "none" {
			t.Fatalf("G-GO-pin-f FAILED (24GUARD-P2 (f)): a SECOND guard row exists for tag %q with "+
				"pinned_by \"none\" — the resident guard and the loadout's pinned entry have drifted apart; "+
				"only one guard should be resident, and it must be the pinned one. All guard-related "+
				"models: %+v", m.Name, doc.Models)
		}
	}
}

// TestGGOPinG_NoGuardEntryIsServedPlainlyNotPinned is G-GO-pin-g's control/companion (24GUARD-P2 (g),
// mechanism-independent half): a box booted with a loadout that has NO guard entry at all, and no
// SC_GUARD_MODEL override — the honest, realistic cold state, resident tag "llama-guard3:1b" by the
// hardcoded default — must never show pinned_by "loadout" for that resident tag, and its state must
// never read "verified" (invVerified, "the engine holds exactly the pinned artefact") — there IS no
// pinned artefact to verify against. "held by engine" (invHeld, "unpinned model: the engine has it;
// nothing attests which bytes") is the CORRECT, already-honest state for this case — inventory.go's own
// existing fallback block, unmodified, already gets this right; this assertion exists so a future (f) fix
// cannot regress that honesty while adding the pinned-case wiring (e.g. by defaulting pinned_by to
// "loadout" for the resident tag regardless of whether any loadout entry actually names it).
func TestGGOPinG_NoGuardEntryIsServedPlainlyNotPinned(t *testing.T) {
	root := ggoPinRepoRoot(t)
	dir := t.TempDir()
	bin := ggoPinBuildScd(t, root, dir)
	loadoutPath := ggoPinLoadoutNoGuard(t, dir)

	base, token, stop := ggoPinBootScd(t, root, bin, []string{
		"SC_LOADOUT=" + loadoutPath,
	})
	defer stop()

	const residentDefaultTag = "llama-guard3:1b"
	doc := ggoPinGetInventory(t, base, token)
	row, found := ggoPinFindGuardRow(doc, residentDefaultTag)
	if !found {
		t.Fatalf("G-GO-pin-g FAILED: GET /v1/inventory served no guard row at all for the resident "+
			"default tag %q — a surface that omits the model actually in use entirely is not reporting "+
			"the cold state plainly, it is reporting nothing.", residentDefaultTag)
	}
	if row.PinnedBy == "loadout" {
		t.Fatalf("G-GO-pin-g FAILED (24GUARD-P2 (g)): guard row pinned_by=\"loadout\" on a box whose "+
			"loadout has NO guard-capability entry at all — this is not a report of the cold state, it is "+
			"a fabricated pin. Full row: %+v", row)
	}
	if row.State == "verified" {
		t.Fatalf("G-GO-pin-g FAILED: guard row state=\"verified\" on a box with no guard entry in its "+
			"loadout — there is no pinned artefact for this tag to verify against, so this state claims "+
			"an attestation that does not exist. Full row: %+v", row)
	}
}

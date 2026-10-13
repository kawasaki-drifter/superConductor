//go:build gate

// Gate G-WIRE-e — the served wire manifest lists every /v1/code route the real binary serves.
//
// docs/design/L3.9-L5.8-code-surface.md "Units and order" names step 3, "Wire conformance," as its
// own prerequisite to L5.8: "api/wire and the conformance gate extended for the /v1/code routes."
// docs/07-APP-API.md rev 3 names all eight. cmd/scd/main.go mounts all eight (24CODE-P3 item 1).
// api/wire/wire.go's `routes` list — the single source of truth the Swift client's bundled copy and
// every response's X-Wire-Version header both derive from (package doc, api/wire/wire.go:10-12) —
// names none of them. A route the binary serves but the manifest does not list is the exact v1
// client-drift shape this package exists to make unrepresentable (G-WIRE-b), just not yet caught for
// this verb. Written against docs/07, without reading api/wire/wire.go's current routes slice beyond
// what is needed to find the import path and JSON shape.
package wire

import (
	"encoding/json"
	"io"
	"net/http"
	"testing"
)

// codeRoutes restates docs/07 rev 3's own list, independently of api/wire — so this gate cannot be
// satisfied by a manifest that merely echoes itself.
var codeRoutes = []struct {
	method string
	path   string
}{
	{http.MethodGet, "/v1/code"},
	{http.MethodPost, "/v1/code/workspace"},
	{http.MethodPost, "/v1/code/task"},
	{http.MethodPost, "/v1/code/check"},
	{http.MethodGet, "/v1/code/file"},
	{http.MethodPost, "/v1/code/apply"},
	{http.MethodPost, "/v1/code/revert"},
	{http.MethodPost, "/v1/code/close"},
}

func TestGWireE_ManifestListsCodeRoutes(t *testing.T) {
	base, token := bootRealBinary(t)

	wireResp := pollUntilAnswer(t, base, "/v1/wire", token, "G-WIRE-e")
	body, err := io.ReadAll(wireResp.Body)
	wireResp.Body.Close()
	if err != nil {
		t.Fatalf("G-WIRE-e FAILED: reading /v1/wire: %v", err)
	}
	if wireResp.StatusCode != http.StatusOK {
		t.Fatalf("G-WIRE-e FAILED: /v1/wire returned %d, want 200.", wireResp.StatusCode)
	}

	var manifest struct {
		Routes []struct {
			Method string `json:"method"`
			Path   string `json:"path"`
			Auth   bool   `json:"auth"`
		} `json:"routes"`
	}
	if err := json.Unmarshal(body, &manifest); err != nil {
		t.Fatalf("G-WIRE-e FAILED: /v1/wire body is not a JSON object with a routes array: %v\nbody: %s", err, body)
	}

	for _, want := range codeRoutes {
		found := false
		for _, got := range manifest.Routes {
			if got.Method == want.method && got.Path == want.path {
				found = true
				if !got.Auth {
					t.Fatalf("G-WIRE-e FAILED: manifest lists %s %s with auth:false — docs/07 rev 3 names every\n"+
						"/v1/code route token-bearing; an unauthenticated entry would be the v1 fail-open shape\n"+
						"in a new place.", want.method, want.path)
				}
				break
			}
		}
		if !found {
			t.Fatalf("G-WIRE-e FAILED: the served manifest (/v1/wire) does not list %s %s. cmd/scd/main.go\n"+
				"mounts it, but api/wire/wire.go's routes list — the single source the Swift client and the\n"+
				"X-Wire-Version header both derive from — does not name it. A route mounted but not\n"+
				"manifested is the v1 client-drift defect this package exists to make unrepresentable.",
				want.method, want.path)
		}
	}
}

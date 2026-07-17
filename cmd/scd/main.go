// Command scd is the superConductor appliance daemon — the D0 skeleton's run target. It serves
// /v1/status from the capability registry and nothing else yet: D0 ships no product capability
// (docs/02-DELIVERABLES.md). As deliverables land they register their capabilities here; the topology
// in docs/05-REPO.md §4 (supervisor + router + knowledge + agent) is the destination, not D0's shape.
//
// /v1/status answers with NO model runtime present — status is skeleton-truth, not a model probe.
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"

	"superconductor/core/capability"
)

func main() {
	runDir := flag.String("run-dir", ".run", "runtime state directory (docs/05-REPO.md §4)")
	flag.Parse()

	if err := os.MkdirAll(*runDir, 0o755); err != nil {
		log.Fatalf("scd: %v", err)
	}

	reg, err := capability.NewRegistry(filepath.Join(*runDir, "status.ledger"))
	if err != nil {
		log.Fatalf("scd: registry: %v", err)
	}

	// D0's one runtime capability: reporting the appliance's own status. Serving /v1/status
	// successfully is what exercises it — a real execution against real input, not a flag.
	statusCap, err := capability.New("status", func(_ context.Context, _ []byte) ([]byte, error) {
		return json.Marshal(reg.Status())
	})
	if err != nil {
		log.Fatalf("scd: %v", err)
	}
	if err := reg.Register(statusCap); err != nil {
		log.Fatalf("scd: %v", err)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/v1/status", func(w http.ResponseWriter, r *http.Request) {
		out, err := reg.Invoke(r.Context(), "status", nil)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(out)
	})

	// Loopback only, never 0.0.0.0 (docs/05-REPO.md §4). Ephemeral port: a hardcoded one would collide
	// with a developer's other instance, and the gate reads .run/address rather than guessing.
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		log.Fatalf("scd: listen: %v", err)
	}

	addr := "http://" + ln.Addr().String()
	if err := os.WriteFile(filepath.Join(*runDir, "address"), []byte(addr+"\n"), 0o644); err != nil { // #nosec G306
		log.Fatalf("scd: writing address: %v", err)
	}
	if err := appendPID(filepath.Join(*runDir, "pids"), os.Getpid()); err != nil {
		log.Fatalf("scd: writing pids: %v", err)
	}

	srv := &http.Server{Handler: mux}
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
	defer stop()
	go func() {
		<-ctx.Done()
		_ = srv.Shutdown(context.Background())
	}()

	log.Printf("scd: serving /v1/status at %s (pid %d)", addr, os.Getpid())
	if err := srv.Serve(ln); err != nil && err != http.ErrServerClosed {
		log.Fatalf("scd: serve: %v", err)
	}
}

func appendPID(path string, pid int) error {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644) // #nosec G304
	if err != nil {
		return err
	}
	defer func() { _ = f.Close() }()
	_, err = fmt.Fprintf(f, "%d\n", pid)
	return err
}

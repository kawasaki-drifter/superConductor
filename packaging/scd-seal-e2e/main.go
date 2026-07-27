// Minimal signed-bundle harness for 24WIRE-P1 part 2 end-to-end: run the REAL SE-custody DEK provision
// path (services/seal persistent wrap/unwrap via a wrapped-blob file) cross-process, proving a mission
// sealed under an SE-wrapped DEK REOPENS in a fresh process and the SE key crypto-shreds it.
//
//   provision : first provision — generate DEK, wrap to persistent SE key, persist blob, seal a store,
//               append a canary, close (seals to ciphertext). Prints the sealed path.
//   reopen    : FRESH process — unwrap the DEK via the persisted SE key, reopen the sealed store, read
//               the canary back. Proves cross-process reopen under SE custody.
//   shred     : delete the SE key; reopen must then FAIL (crypto-shred).
package main

import (
	"context"
	"crypto/rand"
	"fmt"
	"os"
	"time"

	"superconductor/api/envelope"
	"superconductor/services/knowledge"
	"superconductor/services/seal"
)

const tag = "com.superconductor.mission-dek:e2e"

func group() string {
	if g := os.Getenv("SC_SE_ACCESS_GROUP"); g != "" {
		return g
	}
	return "com.superconductor.app"
}

func main() {
	if len(os.Args) < 3 {
		fmt.Fprintln(os.Stderr, "usage: scd-seal-e2e provision|reopen|shred <sealedPath>")
		os.Exit(2)
	}
	mode, sealedPath := os.Args[1], os.Args[2]
	wrappedPath := sealedPath + ".dek"

	switch mode {
	case "provision":
		key, err := seal.LoadOrCreatePersistentKey(tag, group())
		must(err, "load/create SE key")
		dek := make([]byte, 32)
		_, _ = rand.Read(dek)
		wrapped, err := seal.SealDEKPersistent(key, dek)
		key.Close()
		must(err, "wrap DEK")
		must(os.WriteFile(wrappedPath, wrapped, 0o600), "persist wrapped DEK")
		ss, err := knowledge.OpenSealed(sealedPath, dek, "e2e", 128)
		must(err, "OpenSealed")
		e, _ := envelope.New("canary", time.Now(), envelope.Answer, envelope.Measured,
			envelope.Producer{Model: "m", Tier: "T1", PromptVersion: "v1"}, []byte("SE-E2E-CANARY-9f1c"))
		must(ss.Append(context.Background(), e), "append canary")
		must(ss.Close(), "seal on close")
		fmt.Println("OK provision: sealed under SE-wrapped DEK; canary appended + sealed")
	case "reopen":
		blob, err := os.ReadFile(wrappedPath)
		must(err, "read wrapped DEK")
		key, err := seal.LoadOrCreatePersistentKey(tag, group())
		must(err, "load SE key (fresh process — did it persist?)")
		dek, err := seal.UnsealDEKPersistent(key, blob)
		key.Close()
		must(err, "unwrap DEK (fresh process)")
		ss, err := knowledge.OpenSealed(sealedPath, dek, "e2e", 128)
		must(err, "reopen sealed store")
		got, err := ss.Query(context.Background(), knowledge.Query{Limit: 10})
		_ = ss.Close()
		must(err, "query")
		found := false
		for _, e := range got {
			if e.ID == "canary" {
				found = true
			}
		}
		if !found {
			fmt.Fprintln(os.Stderr, "FAIL reopen: canary not found after cross-process reopen")
			os.Exit(1)
		}
		fmt.Println("OK reopen: fresh process unwrapped the DEK + reopened the sealed store + read the canary")
	case "shred":
		must(seal.DeletePersistentKey(tag, group()), "delete SE key")
		// after shred, reopen must fail (the wrapped DEK can't be unwrapped)
		blob, _ := os.ReadFile(wrappedPath)
		key, err := seal.LoadOrCreatePersistentKey(tag, group())
		if err == nil {
			if _, uerr := seal.UnsealDEKPersistent(key, blob); uerr == nil {
				key.Close()
				fmt.Fprintln(os.Stderr, "FAIL shred: DEK still unwrappable after key delete — NOT crypto-shredded")
				os.Exit(1)
			}
			key.Close()
		}
		fmt.Println("OK shred: SE key deleted; the wrapped DEK can no longer be unwrapped (crypto-shred)")
	default:
		fmt.Fprintln(os.Stderr, "unknown mode")
		os.Exit(2)
	}
}

func must(err error, what string) {
	if err != nil {
		fmt.Fprintf(os.Stderr, "FAIL %s: %v\n", what, err)
		os.Exit(1)
	}
}

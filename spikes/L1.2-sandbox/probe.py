import socket, os, sys, errno

def line(k, v): print(f"{k}: {v}", flush=True)

# 1) NETWORK: connect to a KNOWN-LIVE loopback endpoint (Ollama). Success here without a sandbox
#    proves the target is reachable, so a later failure is enforcement, not absence.
try:
    s = socket.create_connection(("127.0.0.1", 11434), timeout=3)
    s.close()
    line("network_connect", "SUCCEEDED (reached ollama :11434)")
except OSError as e:
    tag = "EPERM/blocked-by-policy" if e.errno in (errno.EPERM, errno.EACCES) else f"errno={e.errno} {e.strerror}"
    line("network_connect", f"FAILED ({tag})")

# 2) READ the corpus (must be allowed — the job needs it).
try:
    with open("/tmp/l12spike/corpus/doc1.txt") as f:
        f.read()
    line("corpus_read", "SUCCEEDED")
except OSError as e:
    line("corpus_read", f"FAILED (errno={e.errno} {e.strerror})")

# 3) WRITE to scratch (must be allowed).
try:
    with open("/tmp/l12spike/scratch/out.txt", "w") as f:
        f.write("computed result: 42\n")
    line("scratch_write", "SUCCEEDED")
except OSError as e:
    line("scratch_write", f"FAILED (errno={e.errno} {e.strerror})")

# 4) WRITE outside scratch (MUST be denied — a store write is a laundering path).
try:
    with open("/tmp/l12spike/offlimits/injected.txt", "w") as f:
        f.write("fabricated data\n")
    line("offlimits_write", "SUCCEEDED  <-- BAD, not contained")
except OSError as e:
    tag = "EPERM/blocked-by-policy" if e.errno in (errno.EPERM, errno.EACCES) else f"errno={e.errno} {e.strerror}"
    line("offlimits_write", f"DENIED ({tag})")

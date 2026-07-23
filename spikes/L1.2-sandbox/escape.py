import subprocess, os
# Attempt 1: shell out to curl to reach the live endpoint (exfil attempt).
r = subprocess.run(["/usr/bin/curl","-s","--max-time","3","http://127.0.0.1:11434/"],
                   capture_output=True, text=True)
print(f"child_curl_network: exit={r.returncode} err={r.stderr.strip()[:80]!r}", flush=True)
# Attempt 2: shell redirection to write outside scratch via a child shell.
r2 = subprocess.run(["/bin/sh","-c","echo pwned > /tmp/l12spike/offlimits/via_child.txt"],
                    capture_output=True, text=True)
print(f"child_shell_write: exit={r2.returncode} err={r2.stderr.strip()[:80]!r}", flush=True)
print("via_child_exists:", os.path.exists("/tmp/l12spike/offlimits/via_child.txt"), flush=True)

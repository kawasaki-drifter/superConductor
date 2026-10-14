#!/usr/bin/env sh
# MUTANT for G-MSI-endpoint (CONTRACT.md §2): with no SC_OLLAMA_ENDPOINT/OLLAMA_HOST override, the
# shipped daemon's default engine-endpoint resolution must reach the appliance's OWN loopback port
# (127.0.0.1:41434), never the host-shared default (127.0.0.1:11434) a foreign job on the box can wedge.
#
# THE DEFECT: defaultOllamaEndpoint reverts to the old host-shared address. This is exactly the
# regression 24SERVE-P2 exists to prevent — the two halves (scd's Go resolution, this gate's own
# listener) drift apart again, and the finding arm's listener at 41434 is never reached.
set -eu
root="$(cd "$(dirname "$0")/../../.." && pwd)"
f="${root}/cmd/scd/endpoint.go"

if ! grep -qF 'const defaultOllamaEndpoint = "http://127.0.0.1:41434/v1"' "${f}"; then
  echo "mutant g-msi-endpoint-reverts-to-host-default: frozen default not found in ${f} — the mutant misread the source" >&2
  exit 1
fi

perl -pi -e 's/const defaultOllamaEndpoint = "http:\/\/127\.0\.0\.1:41434\/v1"/const defaultOllamaEndpoint = "http:\/\/127.0.0.1:11434\/v1"/' "${f}"

if grep -qF 'const defaultOllamaEndpoint = "http://127.0.0.1:41434/v1"' "${f}"; then
  echo "mutant g-msi-endpoint-reverts-to-host-default: the frozen default is still present — the mutation did not apply" >&2
  exit 1
fi
if ! grep -qF 'const defaultOllamaEndpoint = "http://127.0.0.1:11434/v1"' "${f}"; then
  echo "mutant g-msi-endpoint-reverts-to-host-default: the reverted default was not written — the mutation did not apply" >&2
  exit 1
fi
echo "mutant applied: defaultOllamaEndpoint now resolves to the host-shared 127.0.0.1:11434 again"

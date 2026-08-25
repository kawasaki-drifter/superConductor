#!/usr/bin/env bash
# build-docling-payload.sh — builds the self-contained Docling PDF-extraction payload at <payload_root>.
# ONLINE, one-time (or once per Docling/model version bump). 24INGEST-P6.
#
#   build-docling-payload.sh <payload_root>
#
# Produces payload_root/{python,venv,models}, together ~1.9 GB (measured 2026-08-25: docling-models 342 MB,
# layout-heron 164 MB, RapidOCR (onnxruntime, en) ~30 MB, the rest is torch + the Python runtime). Feed the
# result to provision-docling.sh to pin it into the signed loadout.
#
# WHY A STANDALONE INTERPRETER, NOT THE BOX'S python3 / uv-shared ONE. `uv venv` by default points
# bin/python3.11 at uv's shared managed install (~/.local/share/uv/python/...) or the system python3 — a
# path OUTSIDE payload_root that this script has no business pinning (it is not this payload's to attest,
# and it can move under `uv python upgrade` or a Homebrew bump). `uv python install --install-dir` instead
# extracts a fully standalone CPython build (python-build-standalone) INTO payload_root, and the venv is
# then pointed at THAT copy. `--link-mode copy` on both the venv creation and the pip install makes every
# package file a real copy too, never a hardlink/symlink into ~/.cache/uv. The result: every byte the
# runtime touches at conversion time lives under payload_root, which is the property provision-docling.sh's
# manifest digest is attesting.
#
# WHY onnxruntime IS INSTALLED EXPLICITLY. Docling's OCR auto-selection (OcrAutoModel, darwin) tries ocrmac,
# then RapidOCR-via-onnxruntime, then RapidOCR-via-torch, in that order — but only if `import onnxruntime`
# succeeds first. `pip install docling` alone does NOT pull in onnxruntime (only `pip install docling
# onnxruntime` does), so a bare `docling` install silently falls through to the torch backend, which has NO
# bundled weights and fetches `.pth` files from modelscope.cn at first OCR use — the exact air-gap failure
# 24INGEST-P6 measured. The onnxruntime backend's three SMALL default models ship INSIDE the rapidocr wheel
# itself (no download at all); `--rapidocr-backend-lang onnxruntime:en` below additionally pre-fetches the
# English recognizer variant, since the bundled default is tuned for Chinese.
set -euo pipefail

if [ "$#" -ne 1 ]; then
  echo "usage: build-docling-payload.sh <payload_root>" >&2
  exit 2
fi

root="$1"
mkdir -p "${root}"

if ! command -v uv >/dev/null 2>&1; then
  echo "build-docling-payload.sh: uv is required (https://docs.astral.sh/uv/)" >&2
  exit 2
fi

echo "== standalone Python interpreter ==" >&2
uv python install --install-dir "${root}/python" 3.11
pybin=$(find "${root}/python" -type f -perm -u+x -path "*/bin/python3.11" | head -1)
if [ -z "${pybin}" ]; then
  echo "build-docling-payload.sh: could not find the installed python3.11 binary under ${root}/python" >&2
  exit 2
fi

echo "== venv (copy-mode, relocatable, pointed at the standalone interpreter above) ==" >&2
rm -rf "${root}/venv"
uv venv --python "${pybin}" --link-mode copy --relocatable "${root}/venv"

echo "== docling + onnxruntime ==" >&2
uv pip install --python "${root}/venv/bin/python3.11" --link-mode copy docling onnxruntime

echo "== model artifacts (docling's own offline-provisioning CLI) ==" >&2
"${root}/venv/bin/python3.11" -m docling.cli.tools models download layout tableformer rapidocr \
  -o "${root}/models" --rapidocr-backend-lang onnxruntime:en

echo "build-docling-payload.sh: payload built at ${root}" >&2
echo "  next: sh scripts/provision-docling.sh ${root} <loadout.json> > <new-loadout.json>" >&2

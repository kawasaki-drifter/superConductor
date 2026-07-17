#!/usr/bin/env sh
# Only gates/ decides done, and the build loop may not modify it (docs/03-METHOD.md §2). This is the
# mechanical half of that rule — the "the builder cannot write gates/" side. The other half, "nothing
# outside gates/ decides done", is `just gates` (which targets gates/ and nothing else) plus the
# no-second-directory gate G0.2b.
#
#   (default)  inspect the whole working tree (staged + unstaged + untracked). This is what the gate
#              runs, against an uncommitted change, so it observes a real diff rather than a mock.
#   --staged   inspect only what is staged for commit. The pre-commit guard uses this: reviewer-
#              authored gates that are merely untracked in the tree must not block an ordinary
#              build-loop commit of code.
set -u

mode="${1:-worktree}"
case "${mode}" in
  --staged) changed="$(git diff --cached --name-only)" ;;
  *)        changed="$(git status --porcelain | sed 's/^...//')" ;;
esac

gates_hit="$(printf '%s\n' "${changed}" | grep '^gates/')"

if [ -n "${gates_hit}" ]; then
  echo "REJECTED: the build loop may not modify gates/ — only the reviewer authors the exam"
  echo "(docs/03-METHOD.md §2). Offending paths:"
  printf '%s\n' "${gates_hit}" | sed 's/^/  /'
  exit 1
fi
exit 0

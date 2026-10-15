# Audit: clamp()

Checked `clamp(x, lo, hi)` in `limits.py` against `SPEC.md`: for any `x`, it returns
`max(lo, min(x, hi))`, which is always `>= lo` (the outer `max`) and always `<= hi` (because
`min(x, hi) <= hi`, and `max(lo, y) <= hi` whenever `lo <= hi` and `y <= hi`). The spec is already
satisfied.

No change needed.

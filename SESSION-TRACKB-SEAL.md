# SESSION — TRACKB-SEAL: mission plaintext must not escape the seal (2 attended sessions)

**Mode: ATTENDED.** Ordinary development, human-led. The loop is retired (docs/03 §7); this is NOT a loop run.
You may run `./drive.sh <N>` as a SCHEDULED falsifier AFTER a fix lands to attack it — that is the loop's new
job. Prohibitions still hold: you never hand-write `gates/` except where this session explicitly authors a
gate as the deliverable (below), never edit `docs/00`-`02` body prose, never touch deferred items.

**Authority:** `docs/00-PRODUCT.md` §1/§3 (capture-response; "it can be captured"; "runs dark"; "Nothing
leaves the box") > `docs/02` > this file. The property is the spec's, not this file's.

**Why two sessions.** The 24SPILL/24STAGE family is TWO distinct invariants wearing one headline. Framing
them as one fix is how a writer or a client gets dropped. Do them in order; S2 depends on nothing from S1.

---

## SESSION 1 — plaintext AT REST (STAGE-P1, SPILL-P1, SPILL-P6, and the next one)

**The property, one sentence:** every mission-derived byte on the durable volume is either INSIDE the seal
or is never durably written — and a completed zeroize reaches everything that is.

**Approach: CENSUS + STANDING DETECTOR (operator-chosen).** The census fixes the writers that exist; the
detector makes the NEXT unknown writer visible the day it appears. The census alone is a snapshot and every
SPILL finding was a writer a prior snapshot didn't know — so the detector is not optional polish, it is the
half that ends the saga. Build both; the detector is the deliverable that outlives this session.

### Step 1 — enumerate the writers (the census), by execution not memory
Known members from the ledger, each to be confirmed still-live and then ruled sealed-or-eliminated:
- **staging corpus** — provision_ingest.go:56 writes <staging>/corpus.db.staging, promoted by os.Rename to
  durable corpus.db; main.go:384 shreds it ONLY on the sealed reopen path, and main.go:175's early return
  (if st == nil) skips the shred. Plaintext corpus at rest until/unless shred runs.
- **operation log** — the 24OPLOG-P1 bytes; a fix that made the bytes ARRIVE is why SPILL-P1 exists.
- **the second logger** — slog.Default() -> log pkg -> os.Stderr (fd 2) -> superd's target.log (SPILL-P6).
  The channel sweeps that said "cmd/scd's log" never counted this path.
Method: don't trust this list. Derive it — grep every write to a path NOT under the seal mount
(os.Create|os.OpenFile|os.WriteFile|Rename|slog|log.), census-style, and reconcile against these three. A
member you find that isn't listed here is the census earning its keep; a listed member you can't find is a
prior fix — confirm by reading it.

### Step 2 — for each writer, rule and remedy
Two legal end-states only: (a) the bytes go INSIDE the seal (written through the sealed store, reached by
zeroize), or (b) the bytes are never durably written (memory-only, or on the RAM-backed scratch that boot
sweep + zeroize already detach). "Written durable then shredded" is state (a) ONLY if the shred is on the
UNCONDITIONAL path — the staging shred behind main.go:175's early return is the STAGE-P1 defect precisely
because it is conditional. Fix the early-return so no reopen outcome skips the shred.

### Step 3 — the standing detector (the anti-snapshot half)
A test/tool that FAILS if any mission-derived plaintext exists on the durable volume after a
provision+zeroize cycle — a filesystem sweep of the mount for known mission markers (the OPORD fixture
string is ideal) run AFTER zeroize reports success. This is a runtime property gate, not a source census: it
catches writer N+1 by its EFFECT (bytes on disk) regardless of which package or language wrote them — the
one thing the source census structurally cannot do. THIS is what you authorise yourself to write under
gates/ this session, because it is the property's own observer, authored to the spec, before the writer
census is trusted.

### Session-1 exit criteria (observable, in order)
- [ ] Census committed: every non-seal durable write enumerated with its ruling (sealed / eliminated).
- [ ] STAGE-P1 early-return fixed: no reopenStore outcome leaves the staging plaintext unshredded; proven by
      driving the failing path (reopen returns st==nil) and showing the file is gone.
- [ ] SPILL-P6 second logger closed: slog/stderr carries no mission-derived text to target.log (redirect to
      the sealed sink, or strip content to metadata).
- [ ] Standing detector GREEN: provision the OPORD fixture -> zeroize -> filesystem sweep finds zero markers
      on the durable volume; and RED-provable by a planted marker (the detector must be able to fail).
- [ ] just tripwire green before first and after last commit.
- [ ] ./drive.sh 4 run as a scheduled falsifier AFTER the fixes — it must not reopen a rest-plaintext SPILL.

---

## SESSION 2 — plaintext IN MOTION (SPILL-P10, P14, P15)

**The property, one sentence:** nothing leaves the loopback — every outbound HTTP client, in ANY language,
refuses redirects and non-loopback destinations, so the mission prompt/corpus cannot egress.

**Approach: census of egress clients + a language-crossing gate.** The gates/remote-host census is Go-only
(CONTRACT §2 claims to find "every construction of an outbound HTTP client" — false the moment the client is
Python: P14/P15). The frame must fix that blindness, not just the clients.

### The members
- **Go**: services/inference/ollama.go:34 — &http.Client{} with NO CheckRedirect (SPILL-P10). The SIBLING
  services/guard/content_ollama.go:70 already has CheckRedirect: return http.ErrUseLastResponse — mirror it.
  One line, the reasoning comment is already written next door.
- **Python**: ingestion/embed.py — two clients (SPILL-P14 the raw one; SPILL-P15 build_opener(_RefuseRedirect())
  which still installs the DEFAULT handler set, so the refuser is bypassed by the default opener choosing the
  socket). The pin names a URL; urllib chooses the destination. Refuse at the socket/opener level, not by
  spelling the URL the same on both sides.

### Session-2 exit criteria
- [ ] Every outbound client enumerated ACROSS languages (Go + Python), each proven to refuse redirect and
      non-loopback destination by execution (a test that stands up a non-loopback responder and shows no
      request body arrives).
- [ ] gates/remote-host blindness ruled: either its census is extended to name the Python members, or a new
      effect-gate observes egress by RESULT (a request left loopback) rather than by source enumeration — the
      same effect-over-source lesson as Session 1's detector. Reviewer-authored gate.
- [ ] just tripwire green before/after; ./drive.sh 4 as falsifier finds no egress arm.

---

## NOT in these sessions
No L5 UI. No bundle work. TRACKB-GROUND is the next property after this. Don't touch deferred items or the
frozen docs' body. If a fix reveals a NEW distinct defect (not a family member), STOP and ledger it — do not
absorb it silently; the family's whole history is silent absorption biting later.

## The through-line, both sessions
Source censuses fix what is visible; EFFECT detectors catch what is not. Every member of this family hid from
a source-level sweep — a second logger, a Python client, a promoted temp file. The deliverable that matters
most in each session is the effect-level observer (rest: bytes-on-disk-after-zeroize; motion:
request-left-loopback), because it is the only thing that sees the writer/client nobody has thought of yet.
That observer is what lets you finally close TRACKB-SEAL and mean it.

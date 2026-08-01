package knowledge

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"database/sql"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
)

// Tamper-evidence for the append-only record (24REC-P1 arm a + 24REC-P2). SQLite triggers block
// UPDATE/DELETE (DML) but NOT DDL: a DROP TRIGGER+DELETE or DROP TABLE destroys the trail and Open silently
// recreates it empty. Prevention at the storage layer is impossible; DETECTION is the design. TWO mechanisms
// compose, because one alone has a blind spot the other covers (audit F1, 2026-07-27):
//
//  1. Per-row HASH CHAIN — row_hash = SHA256(seq ‖ id ‖ time_unix_ns ‖ kind ‖ class ‖ data ‖ prev_hash).
//     Catches MIDDLE-row deletion, reordering, and edits (they break continuity). But it CANNOT see a full
//     WIPE (0 rows reads as a cold appliance) or TAIL-TRUNCATION (deleting the newest rows leaves a
//     self-consistent chain with count==lastSeq) — both leave a valid-looking surviving chain.
//  2. Out-of-table ANCHOR (24REC-P2) — a (count, tail_hash) high-water mark in a SEPARATE table, updated
//     atomically with each Append, MAC-tagged. VerifyRecord cross-checks the walked chain against it, so an
//     empty/short record fails when the anchor attests N rows existed. This closes the wiped==cold and
//     tail-truncation holes the chain alone missed.
//
// HONEST LIMIT: with no MAC key (the unsealed store today) the anchor is STRUCTURAL — it catches an attacker
// who truncates/wipes `record` but does NOT also rewrite the anchor row. A DDL attacker who rewrites BOTH,
// with no external key, returns the store to the cold-shaped state. The sealed mission key MAC-ing the anchor
// (24WIRE-P1) authenticates a PRESENT anchor, so it defeats a FORGED/rewritten one — but NOT a DELETED one on
// its own: VerifyRecord's `!present` branch judges absence before the MAC is read. The DROP-both case on a
// keyed store is closed by a persisted genesis anchor + the out-of-record-table record_keyed marker (24REC-P3,
// InstallAnchorKey/ensureKeyedGenesis): a cold keyed store reads present=true, a WIPED one reads present=false
// with the surviving marker attesting the store was keyed — so absence is tamper, not cold. The L2.3 seal is
// the at-rest confidentiality backstop (docs/00 §3); it and the anchor compose, neither replaces the other.

const genesisPrevHash = "" // the row before the first row hashes over an empty prev

// chainRow computes a row's hash over its immutable fields + the previous row's hash.
func chainRow(seq int64, id string, timeNS int64, kind, class string, data []byte, prevHash string) string {
	h := sha256.New()
	var num [8]byte
	binary.BigEndian.PutUint64(num[:], uint64(seq))
	h.Write(num[:])
	h.Write([]byte(id))
	binary.BigEndian.PutUint64(num[:], uint64(timeNS))
	h.Write(num[:])
	h.Write([]byte(kind))
	h.Write([]byte(class))
	h.Write(data)
	h.Write([]byte(prevHash))
	return hex.EncodeToString(h.Sum(nil))
}


// anchorMACKey is the key that authenticates the record anchor (24REC-P2). When nil (the unsealed store
// today), the anchor is written with a fixed structural tag and provides STRUCTURAL detection only — it
// catches an attacker who truncates/wipes the record but does not also REWRITE the anchor row. When the
// sealed mission key is present (24WIRE-P1), InstallAnchorKey installs it and the anchor is HMAC-authenticated,
// so a present anchor cannot be FORGED. The MAC does NOT by itself defeat an attacker who DELETES the anchor:
// absence is adjudicated before the MAC is read. The genesis anchor + record_keyed marker (24REC-P3) close
// that DELETE-both hole on a keyed store. The key is process-local, never persisted in the DB.
var _ = "anchor" // keep gofmt anchor for the block below

// anchorMAC computes the anchor's authentication tag over (count, tail_hash). With a key it is HMAC-SHA256;
// with no key it is a plain SHA256 STRUCTURAL tag (unforgeable-to-a-naive-attacker, not to a DDL attacker
// who recomputes it — that gap closes when the mission key wires, 24REC-P2/24WIRE-P1).
func (s *Store) anchorMAC(count int64, tailHash string) string {
	var num [8]byte
	binary.BigEndian.PutUint64(num[:], uint64(count))
	if s.anchorKey != nil {
		m := hmac.New(sha256.New, s.anchorKey)
		m.Write(num[:])
		m.Write([]byte(tailHash))
		return "hmac:" + hex.EncodeToString(m.Sum(nil))
	}
	h := sha256.New()
	h.Write(num[:])
	h.Write([]byte(tailHash))
	return "struct:" + hex.EncodeToString(h.Sum(nil))
}

// InstallAnchorKey installs the MAC key that authenticates the record anchor (called by the sealed store once
// the mission key is available, 24WIRE-P1). Until then the anchor is structural-only. On the FIRST keying of a
// store it also persists the keyed marker + genesis anchor (24REC-P3, ensureKeyedGenesis) so a later
// anchor-absence on this keyed store is detectable as tamper rather than read cold. It is called on every open
// of a keyed store (provision re-installs the mission key each open); after the first it is idempotent — it
// NEVER re-writes the genesis, so a wiped anchor stays absent and detectable.
func (s *Store) InstallAnchorKey(key []byte) error {
	s.anchorKey = append([]byte(nil), key...)
	return s.ensureKeyedGenesis(context.Background())
}

// keyedMarkerMAC authenticates the record_keyed marker over a fixed domain label with the installed anchor key.
// Its presence — not this tag — drives the tamper decision (a forged marker only helps the defender, by making
// a store LOOK keyed); the MAC is retained so a forged/absent-key marker can be distinguished if ever needed.
func (s *Store) keyedMarkerMAC() string {
	m := hmac.New(sha256.New, s.anchorKey)
	m.Write([]byte("sc-record-keyed:v1"))
	return "hmac:" + hex.EncodeToString(m.Sum(nil))
}

// rowQueryer is the single-row read both *sql.DB and *sql.Tx provide. The anchor and the keyed marker are
// read through it so the same code can ask the QUESTION OF THE TRANSACTION that is about to extend the
// record, rather than of a second pool connection that is looking at a different moment. That distinction is
// the whole of anchorAgreementTx below: a check-then-use whose check reads a DIFFERENT object from the one
// the use writes has checked nothing.
type rowQueryer interface {
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

// keyedMarkerPresent reports whether the record_keyed marker row exists — i.e. whether this store was ever
// committed to keyed (authenticated) mode. It survives a DROP TABLE record / DROP TABLE record_anchor (separate
// table), which is exactly what lets VerifyRecord tell a WIPED keyed store from a genuinely-cold one.
func (s *Store) keyedMarkerPresent(ctx context.Context) (bool, error) {
	return s.keyedMarkerPresentFrom(ctx, s.db)
}

// keyedMarkerPresentFrom is keyedMarkerPresent against a caller-chosen queryer (the Append transaction).
func (s *Store) keyedMarkerPresentFrom(ctx context.Context, q rowQueryer) (bool, error) {
	var one int
	switch err := q.QueryRowContext(ctx, `SELECT 1 FROM record_keyed WHERE id = 0`).Scan(&one); err {
	case sql.ErrNoRows:
		return false, nil
	case nil:
		return true, nil
	default:
		return false, fmt.Errorf("record keyed-marker read: %w", err)
	}
}

// ensureKeyedGenesis persists, on the FIRST keying of a store, the keyed marker AND (if no anchor yet exists) a
// genesis anchor row (count=0, tail=genesis, MAC'd). Together these make anchor-absence on a keyed store
// unambiguous tamper (24REC-P3): the genesis anchor gives a cold keyed store present=true (so it verifies
// clean), while the marker — which survives the drop-both that destroys record+record_anchor — records that the
// store WAS keyed, so a later present=false is a WIPE. It is idempotent by the marker: once the marker exists it
// returns without touching the anchor, so a reopen after a wipe does NOT re-mint the genesis and re-hide the
// tamper. It does not clobber an existing populated anchor (only writes genesis when record_anchor is empty).
func (s *Store) ensureKeyedGenesis(ctx context.Context) error {
	present, err := s.keyedMarkerPresent(ctx)
	if err != nil {
		return err
	}
	if present {
		return nil // already committed to keyed mode — never re-write the genesis (a wiped anchor must stay absent)
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("keyed genesis: begin tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.ExecContext(ctx,
		`INSERT INTO record_keyed (id, mac) VALUES (0, ?) ON CONFLICT(id) DO NOTHING`, s.keyedMarkerMAC()); err != nil {
		return fmt.Errorf("keyed genesis: write marker: %w", err)
	}
	var have int
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM record_anchor WHERE id = 0`).Scan(&have); err != nil {
		return fmt.Errorf("keyed genesis: read anchor: %w", err)
	}
	if have == 0 {
		// A cold keyed store carries a genesis anchor so present=true; a real anchor (from Append/carry) is
		// left untouched. tail_hash is genesisPrevHash — the same empty tail VerifyRecord walks to on 0 rows.
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO record_anchor (id, count, tail_hash, mac) VALUES (0, 0, ?, ?) ON CONFLICT(id) DO NOTHING`,
			genesisPrevHash, s.anchorMAC(0, genesisPrevHash)); err != nil {
			return fmt.Errorf("keyed genesis: write genesis anchor: %w", err)
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("keyed genesis: commit: %w", err)
	}
	return nil
}

// carryRecord copies the append-only record — every row plus the out-of-table anchor — VERBATIM from src
// into dst, preserving each row's seq and hash chain and the anchor's (count, tail_hash, mac). It is the
// record half of an online corpus reopen (Q2, 24PROV-P2): the ingested corpus file carries only corpus
// tables, so a reopen that swaps the working DB would drop the mission's record and it would read as a cold
// appliance — the wiped==cold case 24REC-P2's anchor exists to defeat, reached through the product reopen
// route. Carrying rows VERBATIM (not re-Appending them, which would re-timestamp and re-chain) keeps the
// chain and the anchor MAC intact, so dst.VerifyRecord attests exactly what src did. dst must already have
// the anchor MAC key installed (if any) before it is served, so anchorMAC over the carried (count,
// tail_hash) matches the carried mac. src is read best-effort as of now; a row appended concurrently during
// the carry may be missed — an accepted edge of a single-operator online reopen (the CONTRACT's in-flight
// deferral).
func carryRecord(ctx context.Context, dst, src *Store) error {
	type recRow struct {
		seq         int64
		id          string
		timeNS      int64
		kind, class string
		data        []byte
		prevHash    string
		rowHash     string
	}
	// Read the whole record oldest-first into memory before writing, so no read cursor is held on src while
	// writing dst.
	rows, err := src.db.QueryContext(ctx,
		`SELECT seq, id, time_unix_ns, kind, class, data, prev_hash, row_hash FROM record ORDER BY seq ASC`)
	if err != nil {
		return fmt.Errorf("carry record: read source record: %w", err)
	}
	var recs []recRow
	for rows.Next() {
		var r recRow
		if serr := rows.Scan(&r.seq, &r.id, &r.timeNS, &r.kind, &r.class, &r.data, &r.prevHash, &r.rowHash); serr != nil {
			_ = rows.Close()
			return fmt.Errorf("carry record: scan source row: %w", serr)
		}
		recs = append(recs, r)
	}
	if cerr := rows.Err(); cerr != nil {
		_ = rows.Close()
		return fmt.Errorf("carry record: iterate source record: %w", cerr)
	}
	_ = rows.Close()

	// The out-of-table anchor (may be absent for a genuinely cold record that never appended).
	var aCount int64
	var aTail, aMAC string
	haveAnchor := true
	switch serr := src.db.QueryRowContext(ctx,
		`SELECT count, tail_hash, mac FROM record_anchor WHERE id = 0`).Scan(&aCount, &aTail, &aMAC); serr {
	case sql.ErrNoRows:
		haveAnchor = false
	case nil:
	default:
		return fmt.Errorf("carry record: read source anchor: %w", serr)
	}

	if len(recs) == 0 && !haveAnchor {
		return nil // genuinely cold source: nothing to carry, dst stays honestly cold
	}

	tx, err := dst.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("carry record: begin dest tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	for _, r := range recs {
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO record (seq, id, time_unix_ns, kind, class, data, prev_hash, row_hash) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
			r.seq, r.id, r.timeNS, r.kind, r.class, r.data, r.prevHash, r.rowHash); err != nil {
			return fmt.Errorf("carry record: insert row seq=%d: %w", r.seq, err)
		}
	}
	if haveAnchor {
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO record_anchor (id, count, tail_hash, mac) VALUES (0, ?, ?, ?)
			 ON CONFLICT(id) DO UPDATE SET count=excluded.count, tail_hash=excluded.tail_hash, mac=excluded.mac`,
			aCount, aTail, aMAC); err != nil {
			return fmt.Errorf("carry record: insert anchor: %w", err)
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("carry record: commit: %w", err)
	}
	return nil
}

// attestedTail is the record's state BEFORE an append, as the anchor attests it and as the record has been
// checked to agree with it: the number of rows the anchor signs for, and the tail row_hash it signs. It is
// produced only by anchorAgreementTx, and it is the ONLY thing updateAnchorTx will extend.
//
// It is a type rather than two int64/string arguments for one reason (24REC-P6): the count that gets signed
// must be derived from the count that was CHECKED, not from a second look at the table. Passing the checked
// pre-state through means deleting the check does not weaken a guard — it removes the value the append needs,
// and the package stops compiling.
type attestedTail struct {
	count int64  // rows the anchor attests existed before this append
	hash  string // the tail row_hash the anchor attests, or genesisPrevHash for an honestly-cold record
}

// ErrRecordUnattested is what every refusal below carries, and it is carried so a CALLER can tell a TAMPER
// VERDICT apart from every other reason an append can fail (OPEN-FINDINGS 24REC-P8).
//
// WHY A SENTINEL AND NOT A MESSAGE MATCH. Append's error reaches cmd/scd on the client's own context, so the
// same return value carries `context.Canceled` (a browser tab closed mid-stream), a disk error, an invalid
// envelope, and — only sometimes — *"the record you are extending was edited behind your back"*. Only the
// last of those is a statement about the RECORD, and only it may be published as the appliance's state: a
// caller that publishes on `err != nil` takes the box down every time a client hangs up, which is 24REC-P7's
// live defect installed at a second site. Discriminating on the prose would put that safety property at the
// mercy of a word this file is free to reword; the sentinel makes it a thing the compiler carries.
//
// ITS TEXT IS THE PREFIX EVERY REFUSAL ALREADY HAD, so wrapping with `%w: ` reproduces each message byte for
// byte — the operator's sentence does not change, and neither does what the gates read off the wire.
//
// It is deliberately NOT carried by the plumbing errors in the same function (extent read, tail read, anchor
// read). Those are how a cancelled context ARRIVES here, and a cancelled context has detected nothing.
var ErrRecordUnattested = errors.New("REFUSING to extend an unattested record")

// anchorAgreementTx establishes, INSIDE the append transaction and BEFORE any row is written, that the record
// about to be extended ALREADY SATISFIES THE ANCHOR IT CARRIES — and returns that anchor's attested tail as
// the thing the append will extend. On disagreement it REFUSES; nothing is written and the fault is left
// exactly as it was found.
//
// 24REC-P6 — THE PRODUCT'S OWN WRITER LAUNDERED THE FORGERY THE PRODUCT'S OWN VERIFIER HAD CAUGHT. Append
// used to read prev_hash from the table's tail and count from MAX(seq)+1 — every input taken from the record
// an attacker had just edited — and then MAC'd the result with the sealed mission key. A raw INSERT (no DDL:
// the append-only triggers refuse UPDATE/DELETE and do not refuse INSERT) made VerifyRecord refuse with
// "anchor attests 2 row(s) but only 3 present"; ONE ordinary served /v1/ask then re-issued the anchor over
// the attacker's row and the appliance attested the forgery on that boot and every boot after it. The
// attacker never touched record_anchor. The product signed it for them.
//
// The chain cannot be the defence here and the reason is worth keeping next to the code: chainRow is an
// UNKEYED SHA-256 over public columns, so a forger computes a valid prev_hash and row_hash with no secret.
// The out-of-table anchor's (count, tail_hash) is the SOLE custodian — and it was exactly what Append
// overwrote.
//
// WHAT IT IS AND IS NOT. It is the cheap STRUCTURAL subset of VerifyRecord: that function's anchor
// cross-checks (count and tail) plus its seq-continuity check. It is NOT the chain walk — no per-row
// SHA-256, no row decode — because putting an unbounded chain walk on every served operation is the cost
// argument that already rejected per-read verification (cmd/scd/main.go), and because a full VerifyRecord
// here would make every append depend on a context whose lifetime is a client's (24REC-P7, open). It does
// not need the walk: the only tamper an anchor re-issue can LAUNDER is one that leaves a self-consistent
// surviving chain and disagrees with the anchor alone. A middle-row EDIT is not laundered by a fresh anchor
// — VerifyRecord recomputes that row's hash and still refuses, whatever the anchor says.
func anchorAgreementTx(ctx context.Context, tx *sql.Tx, s *Store) (attestedTail, error) {
	// The record as it stands, read through THIS transaction.
	var count, lastSeq int64
	if err := tx.QueryRowContext(ctx,
		`SELECT COUNT(*), COALESCE(MAX(seq),0) FROM record`).Scan(&count, &lastSeq); err != nil {
		return attestedTail{}, fmt.Errorf("record extent: %w", err)
	}
	tail, err := lastHashTx(ctx, tx)
	if err != nil {
		return attestedTail{}, fmt.Errorf("record tail: %w", err)
	}

	signedCount, signedTail, present, authentic, err := s.readAnchorFrom(ctx, tx)
	if err != nil {
		return attestedTail{}, err
	}

	if !present {
		// No anchor. Legitimate ONLY for a store that has never appended and was never keyed — the same
		// adjudication VerifyRecord makes, for the same reasons, in the same order.
		if count > 0 {
			return attestedTail{}, fmt.Errorf("%w: %d row(s) present but the anchor is missing — the high-water anchor was removed (record_anchor dropped), so appending would mint a fresh anchor over rows nothing attests", ErrRecordUnattested, count)
		}
		keyed, kerr := s.keyedMarkerPresentFrom(ctx, tx)
		if kerr != nil {
			return attestedTail{}, kerr
		}
		if keyed {
			return attestedTail{}, fmt.Errorf("%w: the store is keyed but the record anchor is absent — a keyed store's genesis anchor must persist, so its absence means record and record_anchor were dropped; appending would re-mint an anchor over a destroyed trail and make the wipe read cold", ErrRecordUnattested)
		}
		return attestedTail{count: 0, hash: genesisPrevHash}, nil // honestly cold: the genesis is what we extend
	}
	if !authentic {
		return attestedTail{}, fmt.Errorf("%w: the anchor's MAC does not verify (count=%d, tail=%q) — the high-water anchor was tampered, and appending would replace it with one that does verify", ErrRecordUnattested, signedCount, short(signedTail))
	}
	// The anchor authenticates. The record must ALREADY match it — these are VerifyRecord's own cross-checks,
	// asked before the write rather than after it.
	if count != signedCount {
		return attestedTail{}, fmt.Errorf("%w: the anchor attests %d row(s) but %d are present — rows were inserted or removed behind the append-only surface, and appending would re-sign the anchor over them (24REC-P6)", ErrRecordUnattested, signedCount, count)
	}
	if tail != signedTail {
		return attestedTail{}, fmt.Errorf("%w: the anchor attests tail %q but the record's tail is %q — the tail row was altered or replaced, and appending would chain onto it and re-sign it (24REC-P6)", ErrRecordUnattested, short(signedTail), short(tail))
	}
	if lastSeq != count {
		return attestedTail{}, fmt.Errorf("%w: seq discontinuity — %d row(s) present but the tail seq is %d, so %d row(s) were deleted from the middle", ErrRecordUnattested, count, lastSeq, lastSeq-count)
	}
	return attestedTail{count: signedCount, hash: signedTail}, nil
}

// updateAnchorTx writes the high-water anchor (count, tail_hash, mac) inside the Append transaction, so the
// anchor and the row it attests commit atomically.
//
// It takes the pre-state it is EXTENDING, not a finished count, and that is the 24REC-P6 fix: the new count
// is `extending.count + 1` — one more than the count the ANCHOR SIGNED FOR and that the record was checked
// to match — never MAX(seq)+1 read back off the table. Bare monotonicity is not enough and this is the
// distinction: with a signed count of 2 and a forged row inserted, MAX(seq)+1 is 4, and 4 exceeds 2, so a
// "the new count must be larger" rule passes and still launders. Only the DERIVATION closes it.
func updateAnchorTx(ctx context.Context, tx *sql.Tx, s *Store, extending attestedTail, tailHash string) error {
	count := extending.count + 1
	_, err := tx.ExecContext(ctx,
		`INSERT INTO record_anchor (id, count, tail_hash, mac) VALUES (0, ?, ?, ?)
		 ON CONFLICT(id) DO UPDATE SET count=excluded.count, tail_hash=excluded.tail_hash, mac=excluded.mac`,
		count, tailHash, s.anchorMAC(count, tailHash))
	return err
}

// readAnchor returns the persisted (count, tail_hash) and whether the anchor exists + authenticates. ok
// is false when the anchor row is missing (a cold store that never appended — legitimate) OR its MAC does
// not verify (tampered anchor). The caller distinguishes cold-store from tamper by whether the record
// itself has rows.
func (s *Store) readAnchor(ctx context.Context) (count int64, tailHash string, present, authentic bool, err error) {
	return s.readAnchorFrom(ctx, s.db)
}

// readAnchorFrom is readAnchor against a caller-chosen queryer (the Append transaction).
func (s *Store) readAnchorFrom(ctx context.Context, q rowQueryer) (count int64, tailHash string, present, authentic bool, err error) {
	var mac string
	row := q.QueryRowContext(ctx, `SELECT count, tail_hash, mac FROM record_anchor WHERE id = 0`)
	switch serr := row.Scan(&count, &tailHash, &mac); serr {
	case sql.ErrNoRows:
		return 0, "", false, false, nil
	case nil:
		return count, tailHash, true, hmac.Equal([]byte(mac), []byte(s.anchorMAC(count, tailHash))), nil
	default:
		return 0, "", false, false, fmt.Errorf("record anchor read: %w", serr)
	}
}

// lastHash returns the row_hash of the current tail (the highest seq), or genesis if the record is empty.
func (s *Store) lastHash(ctx context.Context) (string, error) {
	var rh sql.NullString
	err := s.db.QueryRowContext(ctx,
		`SELECT row_hash FROM record ORDER BY seq DESC LIMIT 1`).Scan(&rh)
	if err == sql.ErrNoRows {
		return genesisPrevHash, nil
	}
	if err != nil {
		return "", err
	}
	if !rh.Valid {
		return genesisPrevHash, nil
	}
	return rh.String, nil
}

// lastHashTx is lastHash within a transaction (used by the chained Append).
func lastHashTx(ctx context.Context, tx *sql.Tx) (string, error) {
	var rh sql.NullString
	err := tx.QueryRowContext(ctx, `SELECT row_hash FROM record ORDER BY seq DESC LIMIT 1`).Scan(&rh)
	if err == sql.ErrNoRows {
		return genesisPrevHash, nil
	}
	if err != nil {
		return "", err
	}
	if !rh.Valid {
		return genesisPrevHash, nil
	}
	return rh.String, nil
}

// VerifyRecord walks the hash chain from genesis and returns an error at the first break — a deleted,
// reordered, truncated, or edited row. A clean empty record verifies (genesis with no rows). This makes
// DDL tampering DETECTABLE though not preventable (24REC-P1).
func (s *Store) VerifyRecord(ctx context.Context) error {
	rows, err := s.db.QueryContext(ctx,
		`SELECT seq, id, time_unix_ns, kind, class, data, prev_hash, row_hash FROM record ORDER BY seq ASC`)
	if err != nil {
		return fmt.Errorf("record verify: query: %w", err)
	}
	defer rows.Close()

	prev := genesisPrevHash
	var count, lastSeq int64
	for rows.Next() {
		var seq, timeNS int64
		var id, kind, class, prevHash, rowHash string
		var data []byte
		if serr := rows.Scan(&seq, &id, &timeNS, &kind, &class, &data, &prevHash, &rowHash); serr != nil {
			return fmt.Errorf("record verify: scan: %w", serr)
		}
		if prevHash != prev {
			return fmt.Errorf("record verify: chain break at seq %d — prev_hash mismatch (row references %q, chain tail is %q): a preceding row was deleted, reordered, or altered", seq, short(prevHash), short(prev))
		}
		want := chainRow(seq, id, timeNS, kind, class, data, prevHash)
		if want != rowHash {
			return fmt.Errorf("record verify: row %d hash mismatch — its contents were edited (stored %q, recomputed %q)", seq, short(rowHash), short(want))
		}
		prev = rowHash
		count++
		lastSeq = seq
	}
	if rerr := rows.Err(); rerr != nil {
		return fmt.Errorf("record verify: iterate: %w", rerr)
	}
	// Continuity of seq: AUTOINCREMENT never reuses, so a gap where count < lastSeq means rows were
	// deleted from the MIDDLE even if the remaining chain happens to be self-consistent.
	if count > 0 && lastSeq != count {
		return fmt.Errorf("record verify: seq discontinuity — %d rows present but tail seq is %d: %d row(s) deleted", count, lastSeq, lastSeq-count)
	}

	// 24REC-P2: cross-check the walked chain against the out-of-record-table anchor. The in-record chain
	// CANNOT see a full WIPE (0 rows reads as cold) or TAIL-TRUNCATION (deleting the newest rows keeps
	// count==lastSeq) — both leave a self-consistent surviving chain. The anchor is the external high-water
	// mark that makes those detectable: it says how many rows existed and what the tail hash was.
	anchorCount, anchorTail, present, authentic, aerr := s.readAnchor(ctx)
	if aerr != nil {
		return aerr
	}
	if !present {
		// No anchor row. Legitimate ONLY for a cold store that has never appended (count==0). If the record
		// has rows but no anchor, the anchor was dropped/never-written — treat as tamper, not cold.
		if count > 0 {
			return fmt.Errorf("record verify: %d rows present but the anchor is missing — the high-water anchor was removed (record_anchor dropped); the trail cannot be attested", count)
		}
		// count==0 AND no anchor. On an UNSEALED store this is a genuinely-cold appliance. But a KEYED store
		// persists a genesis anchor at InstallAnchorKey (24REC-P3): if it was ever keyed yet the anchor is now
		// absent, the anchor (and record) tables were DROPPED — a WIPE of a keyed store reads byte-cold otherwise.
		// The record_keyed marker survives that drop-both (separate table), so its presence disambiguates.
		keyed, kerr := s.keyedMarkerPresent(ctx)
		if kerr != nil {
			return kerr
		}
		if keyed {
			return fmt.Errorf("record verify: the store is keyed but the record anchor is absent — a keyed store's genesis anchor must persist, so its absence means record and record_anchor were dropped (DROP TABLE record; DROP TABLE record_anchor): the authenticated trail was destroyed and reads cold")
		}
		return nil // genuinely cold: no rows, no anchor, never keyed
	}
	if !authentic {
		return fmt.Errorf("record verify: anchor MAC does not verify — the high-water anchor was tampered (count=%d, tail=%q)", anchorCount, short(anchorTail))
	}
	// The anchor authenticates. The surviving record MUST match it exactly, or rows were removed.
	tail := prev // prev now holds the last walked row_hash (genesis if empty)
	if count != anchorCount {
		return fmt.Errorf("record verify: WIPE/TRUNCATION — anchor attests %d row(s) but only %d present: %d row(s) removed (the wiped==cold and tail-truncation cases)", anchorCount, count, anchorCount-count)
	}
	if tail != anchorTail {
		return fmt.Errorf("record verify: tail hash mismatch — anchor tail %q but record tail %q: the tail row was altered or replaced", short(anchorTail), short(tail))
	}
	return nil
}

func short(h string) string {
	if len(h) > 12 {
		return h[:12]
	}
	return h
}

package knowledge

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"database/sql"
	"encoding/binary"
	"encoding/hex"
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
// with no external key, returns the store to the cold-shaped state. Authenticated tamper-evidence (defeating
// that attacker) needs the sealed mission key MAC-ing the anchor, which lands with the seal wiring
// (24WIRE-P1). Until then: structural detection, honestly bounded. The L2.3 seal is the at-rest
// confidentiality backstop (docs/00 §3); it and the anchor compose, neither replaces the other.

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
// catches an attacker who truncates/wipes the record but does not also rewrite the anchor row. When the
// sealed mission key is present (24WIRE-P1), InstallAnchorKey installs it and the anchor is HMAC-authenticated,
// defeating an attacker who rewrites both. The key is process-local, never persisted in the DB.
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
// the mission key is available, 24WIRE-P1). Until then the anchor is structural-only.
func (s *Store) InstallAnchorKey(key []byte) {
	s.anchorKey = append([]byte(nil), key...)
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

// updateAnchorTx writes the high-water anchor (count, tail_hash, mac) inside the Append transaction, so the
// anchor and the row it attests commit atomically. count is the NEW total after this insert; tailHash is
// the new tail row_hash.
func updateAnchorTx(ctx context.Context, tx *sql.Tx, s *Store, count int64, tailHash string) error {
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
	var mac string
	row := s.db.QueryRowContext(ctx, `SELECT count, tail_hash, mac FROM record_anchor WHERE id = 0`)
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
		return nil // genuinely cold: no rows, no anchor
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

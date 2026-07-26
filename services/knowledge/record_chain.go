package knowledge

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/binary"
	"encoding/hex"
	"fmt"
)

// Tamper-evidence for the append-only record (24REC-P1 arm a). SQLite triggers block UPDATE/DELETE
// (DML) but NOT DDL: a DROP TRIGGER+DELETE or DROP TABLE destroys the trail and Open silently recreates
// it empty — a wiped trail indistinguishable from a cold appliance. Prevention at the storage layer is
// impossible; DETECTION is not. Each row carries a hash chained to its predecessor:
//
//	row_hash = SHA256(seq ‖ id ‖ time_unix_ns ‖ kind ‖ class ‖ data ‖ prev_hash)
//
// Any deletion, truncation, reordering, or edit breaks continuity. VerifyRecord walks the chain and
// reports the first break. The genesis row chains to the empty hash. This is the record's OWN integrity;
// the L2.3 seal is the at-rest confidentiality backstop (docs/00 §3) — the two compose, neither replaces
// the other.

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
	// deleted from the tail-inward even if the remaining chain happens to be self-consistent.
	if count > 0 && lastSeq != count {
		return fmt.Errorf("record verify: seq discontinuity — %d rows present but tail seq is %d: %d row(s) deleted", count, lastSeq, lastSeq-count)
	}
	return nil
}

func short(h string) string {
	if len(h) > 12 {
		return h[:12]
	}
	return h
}

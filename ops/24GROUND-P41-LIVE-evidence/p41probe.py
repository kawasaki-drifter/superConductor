"""Dump (span text, state, cited chunk texts) for saved results, for the P41 guard probe. Dev store, read-only."""
import json, sqlite3, sys
db = sqlite3.connect("file:/private/tmp/sc-dev/repo/.run/store.db?mode=ro", uri=True)
rows = []
for path in sys.argv[1:]:
    d = json.load(open(path))
    for s in d.get("body") or []:
        if s["kind"] != "factual" or s["state"] == "unknown":
            continue
        chunks = []
        for c in s.get("citations") or []:
            r = db.execute("select text from corpus_chunk where id=?", (c["chunk_id"],)).fetchone()
            if r: chunks.append(r[0])
        rows.append({"file": path, "text": s["text"], "state": s["state"], "chunks": chunks})
json.dump(rows, open("/private/tmp/sc-dev/p41probe.json", "w"))
print(len(rows), "spans;", sum(1 for r in rows if not r["chunks"]), "without chunk text")

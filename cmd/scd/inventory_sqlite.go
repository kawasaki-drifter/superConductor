package main

import sqlite3 "modernc.org/sqlite/lib"

// sqliteLibraryVersion is the version of the SQLite engine compiled into this binary (the pure-Go
// translation modernc.org/sqlite carries), as that library's own constant states it. For GET /v1/inventory.
const sqliteLibraryVersion = sqlite3.SQLITE_VERSION

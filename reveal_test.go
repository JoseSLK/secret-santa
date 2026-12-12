package main

import (
	"database/sql"
	"path/filepath"
	"testing"
)

func TestRevealFlag(t *testing.T) {
	db, err := openDB(filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	res, _ := db.Exec(`INSERT INTO stores(name, code) VALUES ('Centro', 'X-1')`)
	sid, _ := res.LastInsertId()
	for _, n := range []string{"a", "b", "c"} {
		db.Exec(`INSERT INTO users(store_id, username, name, pass_hash, role) VALUES (?, ?, ?, 'x', 'player')`, sid, n, n)
	}
	if err := runDraw(db, sid); err != nil {
		t.Fatal(err)
	}
	var giver int64
	db.QueryRow(`SELECT giver_id FROM assignments LIMIT 1`).Scan(&giver)
	revealed := func() bool {
		var v bool
		if err := db.QueryRow(`SELECT revealed FROM assignments WHERE giver_id = ?`, giver).Scan(&v); err != nil {
			t.Fatal(err)
		}
		return v
	}
	if revealed() {
		t.Fatal("new assignment should start covered")
	}
	if err := markRevealed(db, giver); err != nil {
		t.Fatal(err)
	}
	if !revealed() {
		t.Fatal("gift should stay revealed")
	}
	var others int
	db.QueryRow(`SELECT count(*) FROM assignments WHERE revealed`).Scan(&others)
	if others != 1 {
		t.Fatalf("only one gift should be revealed, got %d", others)
	}
	if err := resetDraw(db, sid); err != nil {
		t.Fatal(err)
	}
	if err := runDraw(db, sid); err != nil {
		t.Fatal(err)
	}
	if revealed() {
		t.Fatal("a new draw must start covered again")
	}
}

func TestMigrationAddsRevealed(t *testing.T) {
	path := filepath.Join(t.TempDir(), "old.db")
	old, _ := sql.Open("sqlite", path)
	old.Exec(`CREATE TABLE assignments (giver_id INTEGER PRIMARY KEY, receiver_id INTEGER NOT NULL UNIQUE, store_id INTEGER NOT NULL, alias TEXT NOT NULL)`)
	old.Exec(`INSERT INTO assignments VALUES (1, 2, 1, 'Copo')`)
	old.Close()
	db, err := openDB(path)
	if err != nil {
		t.Fatal(err)
	}
	var v bool
	if err := db.QueryRow(`SELECT revealed FROM assignments WHERE giver_id = 1`).Scan(&v); err != nil || v {
		t.Fatalf("want revealed=false after migration, got %v (%v)", v, err)
	}
}

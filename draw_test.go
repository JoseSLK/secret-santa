package main

import (
	"path/filepath"
	"testing"
)

func TestDerangeSingleCycle(t *testing.T) {
	for n := 2; n <= 40; n++ {
		ids := make([]int64, n)
		for i := range ids {
			ids[i] = int64(i + 1)
		}
		for range 50 {
			m := derange(ids)
			if len(m) != n {
				t.Fatalf("n=%d: got %d assignments", n, len(m))
			}
			seen := map[int64]bool{}
			cur, steps := ids[0], 0
			for {
				if m[cur] == cur {
					t.Fatalf("n=%d: %d gives to self", n, cur)
				}
				if seen[cur] {
					break
				}
				seen[cur] = true
				cur = m[cur]
				steps++
			}
			if steps != n || cur != ids[0] {
				t.Fatalf("n=%d: not a single cycle (steps=%d)", n, steps)
			}
			if n >= 3 {
				for g, r := range m {
					if m[r] == g {
						t.Fatalf("n=%d: mutual pair %d<->%d", n, g, r)
					}
				}
			}
		}
	}
}

func TestAliasesDistinct(t *testing.T) {
	for _, n := range []int{1, 10, 144, 300} {
		seen := map[string]bool{}
		for _, a := range aliases(n) {
			if seen[a] {
				t.Fatalf("n=%d: duplicate alias %q", n, a)
			}
			seen[a] = true
		}
		if len(seen) != n {
			t.Fatalf("n=%d: got %d aliases", n, len(seen))
		}
	}
}

func TestRunDrawAndReset(t *testing.T) {
	db, err := openDB(filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	res, _ := db.Exec(`INSERT INTO stores(name, code) VALUES ('Centro', 'X-1')`)
	sid, _ := res.LastInsertId()
	add := func(name string) {
		if _, err := db.Exec(`INSERT INTO users(store_id, username, name, pass_hash, role) VALUES (?, ?, ?, 'x', 'player')`, sid, name, name); err != nil {
			t.Fatal(err)
		}
	}
	add("a")
	add("b")
	if err := runDraw(db, sid); err != errTooFew {
		t.Fatalf("want errTooFew, got %v", err)
	}
	add("c")
	add("d")
	if err := runDraw(db, sid); err != nil {
		t.Fatal(err)
	}
	if err := runDraw(db, sid); err != errAlreadyDraw {
		t.Fatalf("want errAlreadyDraw, got %v", err)
	}
	var n int
	db.QueryRow(`SELECT count(*) FROM assignments WHERE store_id = ?`, sid).Scan(&n)
	if n != 4 {
		t.Fatalf("want 4 assignments, got %d", n)
	}
	var giver int64
	db.QueryRow(`SELECT giver_id FROM assignments LIMIT 1`).Scan(&giver)
	db.Exec(`INSERT INTO messages(giver_id, from_santa, body) VALUES (?, 1, 'hola')`, giver)
	if err := resetDraw(db, sid); err != nil {
		t.Fatal(err)
	}
	db.QueryRow(`SELECT (SELECT count(*) FROM assignments) + (SELECT count(*) FROM messages)`).Scan(&n)
	if n != 0 {
		t.Fatalf("reset left %d rows", n)
	}
}

func TestDrawSkipsNonParticipants(t *testing.T) {
	db, err := openDB(filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	res, _ := db.Exec(`INSERT INTO stores(name, code) VALUES ('Sede', 'X-2')`)
	sid, _ := res.LastInsertId()
	add := func(name string, playing bool) int64 {
		r, err := db.Exec(`INSERT INTO users(store_id, username, name, pass_hash, role, participating) VALUES (?, ?, ?, 'x', 'player', ?)`, sid, name, name, playing)
		if err != nil {
			t.Fatal(err)
		}
		id, _ := r.LastInsertId()
		return id
	}
	add("a", true)
	add("b", true)
	boss := add("organizador", false) // organizes but does not play

	// Three users but only two play: not enough for a draw.
	if err := runDraw(db, sid); err != errTooFew {
		t.Fatalf("want errTooFew, got %v", err)
	}
	add("c", true)
	if err := runDraw(db, sid); err != nil {
		t.Fatal(err)
	}
	var n int
	db.QueryRow(`SELECT count(*) FROM assignments WHERE store_id = ? AND (giver_id = ? OR receiver_id = ?)`, sid, boss, boss).Scan(&n)
	if n != 0 {
		t.Fatalf("non-participant got %d assignments", n)
	}
	db.QueryRow(`SELECT count(*) FROM assignments WHERE store_id = ?`, sid).Scan(&n)
	if n != 3 {
		t.Fatalf("want 3 assignments, got %d", n)
	}
}

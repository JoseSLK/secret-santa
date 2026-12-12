package main

import (
	"database/sql"
	"encoding/xml"
	"io"
	"path/filepath"
	"strings"
	"testing"

	_ "modernc.org/sqlite"
)

func wellFormed(t *testing.T, svg string) {
	t.Helper()
	d := xml.NewDecoder(strings.NewReader(svg))
	for {
		_, err := d.Token()
		if err == io.EOF {
			return
		}
		if err != nil {
			t.Fatalf("invalid SVG: %v\n%s", err, svg)
		}
	}
}

func TestEveryOptionRendersValidSVG(t *testing.T) {
	for range 20 {
		base := randomAvatar()
		for i, c := range avatarCategories {
			for _, o := range c.Options {
				a := base.with(i, o.Key)
				if a.get(i) != o.Key {
					t.Fatalf("with(%s=%s) not applied", c.Field, o.Key)
				}
				wellFormed(t, a.SVG())
			}
		}
	}
}

func TestParseAvatarFallsBack(t *testing.T) {
	if got := parseAvatar(`"><script>.x`).Code(); got != "duende.rojo.nada.nada.feliz.nieve" {
		t.Fatalf("unexpected fallback %q", got)
	}
	a := randomAvatar()
	if parseAvatar(a.Code()) != a {
		t.Fatal("round trip failed")
	}
	if parseAvatar("gato.lila").Species != "gato" {
		t.Fatal("partial code should keep valid parts")
	}
}

func TestMigrationAddsCharacters(t *testing.T) {
	path := filepath.Join(t.TempDir(), "old.db")
	old, _ := sql.Open("sqlite", path)
	old.Exec(`CREATE TABLE users (id INTEGER PRIMARY KEY, store_id INTEGER, username TEXT NOT NULL UNIQUE, name TEXT NOT NULL, pass_hash TEXT NOT NULL, role TEXT NOT NULL, wish_love TEXT NOT NULL DEFAULT '', wish_size TEXT NOT NULL DEFAULT '', wish_avoid TEXT NOT NULL DEFAULT '', gift_ready INTEGER NOT NULL DEFAULT 0, created_at TEXT)`)
	old.Exec(`INSERT INTO users(username, name, pass_hash, role) VALUES ('m', 'M', 'x', 'mega'), ('p', 'P', 'x', 'player')`)
	old.Close()

	db, err := openDB(path)
	if err != nil {
		t.Fatal(err)
	}
	u, err := getUserByUsername(db, "p")
	if err != nil {
		t.Fatal(err)
	}
	if u.Avatar == "" || u.PowerLabel() == "" {
		t.Fatalf("player without character: %+v", u)
	}
	if m, _ := getUserByUsername(db, "m"); m.Avatar != "" {
		t.Fatal("mega user should not get a character")
	}
}

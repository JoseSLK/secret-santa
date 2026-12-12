package main

import (
	"database/sql"
	"fmt"

	_ "modernc.org/sqlite"
)

const schema = `
CREATE TABLE IF NOT EXISTS stores (
	id            INTEGER PRIMARY KEY,
	name          TEXT NOT NULL,
	code          TEXT NOT NULL UNIQUE,
	budget        TEXT NOT NULL DEFAULT '',
	exchange_date TEXT NOT NULL DEFAULT '',
	drawn         INTEGER NOT NULL DEFAULT 0,
	created_at    TEXT NOT NULL DEFAULT (datetime('now'))
);

CREATE TABLE IF NOT EXISTS users (
	id         INTEGER PRIMARY KEY,
	store_id   INTEGER REFERENCES stores(id) ON DELETE CASCADE,
	username   TEXT NOT NULL UNIQUE COLLATE NOCASE,
	name       TEXT NOT NULL,
	pass_hash  TEXT NOT NULL,
	role       TEXT NOT NULL CHECK (role IN ('mega','admin','player')),
	participating INTEGER NOT NULL DEFAULT 1,
	wish_love  TEXT NOT NULL DEFAULT '',
	wish_size  TEXT NOT NULL DEFAULT '',
	wish_avoid TEXT NOT NULL DEFAULT '',
	gift_ready INTEGER NOT NULL DEFAULT 0,
	avatar     TEXT NOT NULL DEFAULT '',
	power      TEXT NOT NULL DEFAULT '',
	created_at TEXT NOT NULL DEFAULT (datetime('now'))
);
CREATE UNIQUE INDEX IF NOT EXISTS one_admin_per_store ON users(store_id) WHERE role = 'admin';

CREATE TABLE IF NOT EXISTS sessions (
	token   TEXT PRIMARY KEY,
	user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
	expires TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS assignments (
	giver_id    INTEGER PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
	receiver_id INTEGER NOT NULL UNIQUE REFERENCES users(id) ON DELETE CASCADE,
	store_id    INTEGER NOT NULL REFERENCES stores(id) ON DELETE CASCADE,
	alias       TEXT NOT NULL,
	revealed    INTEGER NOT NULL DEFAULT 0
);

CREATE TABLE IF NOT EXISTS messages (
	id         INTEGER PRIMARY KEY,
	giver_id   INTEGER NOT NULL REFERENCES assignments(giver_id) ON DELETE CASCADE,
	from_santa INTEGER NOT NULL,
	body       TEXT NOT NULL,
	created_at TEXT NOT NULL DEFAULT (datetime('now'))
);
CREATE INDEX IF NOT EXISTS messages_thread ON messages(giver_id, id);
`

func openDB(path string) (*sql.DB, error) {
	dsn := fmt.Sprintf("file:%s?_pragma=foreign_keys(1)&_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)", path)
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	if _, err := db.Exec(schema); err != nil {
		return nil, err
	}
	if err := migrate(db); err != nil {
		return nil, err
	}
	return db, nil
}

// migrate upgrades databases created before characters (and the revealed
// gift flag) existed and gives every participant without a character a random one.
func migrate(db *sql.DB) error {
	for _, c := range []struct{ table, col, def string }{
		{"users", "avatar", `TEXT NOT NULL DEFAULT ''`},
		{"users", "power", `TEXT NOT NULL DEFAULT ''`},
		{"assignments", "revealed", `INTEGER NOT NULL DEFAULT 0`},
		{"users", "participating", `INTEGER NOT NULL DEFAULT 1`},
	} {
		var n int
		if err := db.QueryRow(`SELECT count(*) FROM pragma_table_info(?) WHERE name = ?`, c.table, c.col).Scan(&n); err != nil {
			return err
		}
		if n == 0 {
			if _, err := db.Exec(`ALTER TABLE ` + c.table + ` ADD COLUMN ` + c.col + ` ` + c.def); err != nil {
				return err
			}
		}
	}
	rows, err := db.Query(`SELECT id FROM users WHERE role != 'mega' AND (avatar = '' OR power = '')`)
	if err != nil {
		return err
	}
	var ids []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return err
		}
		ids = append(ids, id)
	}
	rows.Close()
	for _, id := range ids {
		if _, err := db.Exec(`UPDATE users SET avatar = CASE avatar WHEN '' THEN ? ELSE avatar END, power = CASE power WHEN '' THEN ? ELSE power END WHERE id = ?`, randomAvatar().Code(), randomPower(), id); err != nil {
			return err
		}
	}
	return rows.Err()
}

type User struct {
	ID        int64
	StoreID   sql.NullInt64
	Username  string
	Name      string
	PassHash  string
	Role      string
	WishLove  string
	WishSize  string
	WishAvoid string
	GiftReady bool
	Avatar    string
	Power     string
	Playing   bool
}

func (u *User) PowerLabel() string { return powerLabel(u.Power) }

type Store struct {
	ID           int64
	Name         string
	Code         string
	Budget       string
	ExchangeDate string
	Drawn        bool
}

const userCols = `id, store_id, username, name, pass_hash, role, wish_love, wish_size, wish_avoid, gift_ready, avatar, power, participating`

func scanUser(row interface{ Scan(...any) error }) (*User, error) {
	u := &User{}
	err := row.Scan(&u.ID, &u.StoreID, &u.Username, &u.Name, &u.PassHash, &u.Role, &u.WishLove, &u.WishSize, &u.WishAvoid, &u.GiftReady, &u.Avatar, &u.Power, &u.Playing)
	return u, err
}

func getUser(db *sql.DB, id int64) (*User, error) {
	return scanUser(db.QueryRow(`SELECT `+userCols+` FROM users WHERE id = ?`, id))
}

func getUserByUsername(db *sql.DB, username string) (*User, error) {
	return scanUser(db.QueryRow(`SELECT `+userCols+` FROM users WHERE username = ?`, username))
}

const storeCols = `id, name, code, budget, exchange_date, drawn`

func scanStore(row interface{ Scan(...any) error }) (*Store, error) {
	s := &Store{}
	err := row.Scan(&s.ID, &s.Name, &s.Code, &s.Budget, &s.ExchangeDate, &s.Drawn)
	return s, err
}

func getStore(db *sql.DB, id int64) (*Store, error) {
	return scanStore(db.QueryRow(`SELECT `+storeCols+` FROM stores WHERE id = ?`, id))
}

func getStoreByCode(db *sql.DB, code string) (*Store, error) {
	return scanStore(db.QueryRow(`SELECT `+storeCols+` FROM stores WHERE code = ?`, code))
}

// participants returns every player and admin of a store. Whether each one
// actually plays in the draw is their `participating` flag, not this list.
func participants(db *sql.DB, storeID int64) ([]*User, error) {
	rows, err := db.Query(`SELECT `+userCols+` FROM users WHERE store_id = ? AND role IN ('admin','player') ORDER BY name COLLATE NOCASE`, storeID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*User
	for rows.Next() {
		u, err := scanUser(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, u)
	}
	return out, rows.Err()
}

package main

import (
	"database/sql"
	"errors"
	"fmt"
	"math/rand/v2"
)

const minPlayers = 3

var (
	errTooFew      = fmt.Errorf("se necesitan al menos %d participantes", minPlayers)
	errAlreadyDraw = errors.New("el sorteo ya fue realizado")
)

var (
	aliasNouns = []string{"Duende", "Reno", "Copo", "Pingüino", "Oso Polar", "Búho", "Trineo", "Cascabel", "Muñeco de Nieve", "Bastón", "Gorro", "Calcetín"}
	aliasTails = []string{"de Canela", "de Jengibre", "de Menta", "de Nieve", "de Chocolate", "del Norte", "de Turrón", "de Escarcha", "de Galleta", "de Vainilla", "de Malvavisco", "de Avellana"}
	codeWords  = []string{"NIEVE", "RENO", "COPO", "MUERDAGO", "TRINEO", "ESTRELLA", "GALLETA", "CANELA", "TURRON", "ABETO"}
)

// derange returns a single random cycle over ids: ids[i] gives to the returned map[ids[i]].
// A single cycle guarantees nobody draws themselves and, for n >= 3, no mutual pairs.
func derange(ids []int64) map[int64]int64 {
	p := append([]int64(nil), ids...)
	rand.Shuffle(len(p), func(i, j int) { p[i], p[j] = p[j], p[i] })
	out := make(map[int64]int64, len(p))
	for i, g := range p {
		out[g] = p[(i+1)%len(p)]
	}
	return out
}

// aliases returns n distinct secret names.
func aliases(n int) []string {
	all := make([]string, 0, len(aliasNouns)*len(aliasTails))
	for _, a := range aliasNouns {
		for _, b := range aliasTails {
			all = append(all, a+" "+b)
		}
	}
	rand.Shuffle(len(all), func(i, j int) { all[i], all[j] = all[j], all[i] })
	for i := len(all); i < n; i++ {
		all = append(all, fmt.Sprintf("%s %d", all[i%len(aliasNouns)], i))
	}
	return all[:n]
}

func newStoreCode() string {
	return fmt.Sprintf("%s-%04d", codeWords[rand.IntN(len(codeWords))], rand.IntN(10000))
}

func runDraw(db *sql.DB, storeID int64) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var drawn bool
	if err := tx.QueryRow(`SELECT drawn FROM stores WHERE id = ?`, storeID).Scan(&drawn); err != nil {
		return err
	}
	if drawn {
		return errAlreadyDraw
	}
	rows, err := tx.Query(`SELECT id FROM users WHERE store_id = ? AND role IN ('admin','player') AND participating = 1`, storeID)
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
	if len(ids) < minPlayers {
		return errTooFew
	}

	names := aliases(len(ids))
	i := 0
	for giver, receiver := range derange(ids) {
		if _, err := tx.Exec(`INSERT INTO assignments(giver_id, receiver_id, store_id, alias) VALUES (?, ?, ?, ?)`, giver, receiver, storeID, names[i]); err != nil {
			return err
		}
		i++
	}
	if _, err := tx.Exec(`UPDATE stores SET drawn = 1 WHERE id = ?`, storeID); err != nil {
		return err
	}
	return tx.Commit()
}

// markRevealed remembers that a giver already uncovered their gift, so the
// reveal stays open on later visits. Reset/new draws start covered again.
func markRevealed(db *sql.DB, giverID int64) error {
	_, err := db.Exec(`UPDATE assignments SET revealed = 1 WHERE giver_id = ?`, giverID)
	return err
}

// resetDraw removes assignments (and, via cascade, messages) and reopens registration.
func resetDraw(db *sql.DB, storeID int64) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, q := range []string{
		`DELETE FROM assignments WHERE store_id = ?`,
		`UPDATE users SET gift_ready = 0 WHERE store_id = ?`,
		`UPDATE stores SET drawn = 0 WHERE id = ?`,
	} {
		if _, err := tx.Exec(q, storeID); err != nil {
			return err
		}
	}
	return tx.Commit()
}

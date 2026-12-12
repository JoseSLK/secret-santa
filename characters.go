package main

import (
	"net/http"
	"strconv"
	"strings"
)

type Choice struct {
	Key, Label, Code string
	Selected         bool
}

type Picker struct {
	Field, Label string
	Choices      []Choice
}

func (a *App) characterPage(w http.ResponseWriter, r *http.Request) {
	u := userFrom(r)
	av := parseAvatar(u.Avatar)
	pickers := make([]Picker, len(avatarCategories))
	for i, c := range avatarCategories {
		p := Picker{Field: c.Field, Label: c.Label}
		for _, o := range c.Options {
			p.Choices = append(p.Choices, Choice{o.Key, o.Label, av.with(i, o.Key).Code(), av.get(i) == o.Key})
		}
		pickers[i] = p
	}
	var pw []Choice
	for _, o := range powers {
		pw = append(pw, Choice{Key: o.Key, Label: o.Label, Selected: o.Key == u.Power})
	}
	custom := ""
	if !hasOption(powers, u.Power) {
		custom = u.Power
	}
	a.render(w, r, "character", map[string]any{"Avatar": av.Code(), "Pickers": pickers, "Powers": pw, "CustomPower": custom, "MaxPower": maxPowerLen})
}

func (a *App) saveCharacter(w http.ResponseWriter, r *http.Request) {
	u := userFrom(r)
	current := parseAvatar(u.Avatar)
	parts := make([]string, len(avatarCategories))
	for i, c := range avatarCategories {
		parts[i] = current.get(i)
		if v := r.PostFormValue(c.Field); hasOption(c.Options, v) {
			parts[i] = v
		}
	}
	power, ok := choosePower(r.PostFormValue("power"), r.PostFormValue("power_custom"), u.Power)
	if !ok {
		redirect(w, r, "/personaje", "powerlong")
		return
	}
	if _, err := a.db.Exec(`UPDATE users SET avatar = ?, power = ? WHERE id = ?`, parseAvatar(strings.Join(parts, ".")).Code(), power, u.ID); err != nil {
		serverError(w, err)
		return
	}
	redirect(w, r, "/personaje", "character")
}

func (a *App) randomCharacter(w http.ResponseWriter, r *http.Request) {
	if _, err := a.db.Exec(`UPDATE users SET avatar = ?, power = ? WHERE id = ?`, randomAvatar().Code(), randomPower(), userFrom(r).ID); err != nil {
		serverError(w, err)
		return
	}
	redirect(w, r, "/personaje", "surprise")
}

type Member struct {
	ID                  int64
	Name, Store, Avatar string
	Power               string
	Admin               bool
}

type StoreCount struct {
	ID    int64
	Name  string
	Count int
}

// familyPage lists every participant in the system: "Familia D'Lexus".
// It intentionally shows nothing about assignments.
func (a *App) familyPage(w http.ResponseWriter, r *http.Request) {
	selected, _ := strconv.ParseInt(r.URL.Query().Get("tienda"), 10, 64)

	rows, err := a.db.Query(`
		SELECT s.id, s.name, count(u.id) FROM stores s
		JOIN users u ON u.store_id = s.id AND u.role IN ('admin','player') AND u.participating = 1
		GROUP BY s.id ORDER BY s.name COLLATE NOCASE`)
	if err != nil {
		serverError(w, err)
		return
	}
	var stores []StoreCount
	total := 0
	for rows.Next() {
		var s StoreCount
		if err := rows.Scan(&s.ID, &s.Name, &s.Count); err != nil {
			rows.Close()
			serverError(w, err)
			return
		}
		total += s.Count
		stores = append(stores, s)
	}
	rows.Close()

	rows, err = a.db.Query(`
		SELECT u.id, u.name, s.name, u.avatar, u.power, u.role = 'admin' FROM users u
		JOIN stores s ON s.id = u.store_id
		WHERE u.role IN ('admin','player') AND u.participating = 1 AND (? = 0 OR s.id = ?)
		ORDER BY s.name COLLATE NOCASE, u.name COLLATE NOCASE`, selected, selected)
	if err != nil {
		serverError(w, err)
		return
	}
	defer rows.Close()
	var members []Member
	for rows.Next() {
		var m Member
		if err := rows.Scan(&m.ID, &m.Name, &m.Store, &m.Avatar, &m.Power, &m.Admin); err != nil {
			serverError(w, err)
			return
		}
		m.Avatar = parseAvatar(m.Avatar).Code()
		m.Power = powerLabel(m.Power)
		members = append(members, m)
	}
	a.render(w, r, "family", map[string]any{"Members": members, "Stores": stores, "Total": total, "Selected": selected})
}

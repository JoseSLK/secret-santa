package main

import (
	"context"
	"database/sql"
	"log"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

var usernameRe = regexp.MustCompile(`^[a-zA-Z0-9._-]{3,30}$`)

// minPasswordLen is the only password requirement: a short floor so accounts
// can't be left empty or trivial. Kept low on purpose to ease registration.
const minPasswordLen = 4

// flashes maps short keys (passed in ?m=) to user-facing messages.
var flashes = map[string]string{
	"wishes":      "¡Pistas guardadas! Tu Santa te lo agradece.",
	"sent":        "Mensaje enviado en secreto.",
	"settings":    "Datos del intercambio guardados.",
	"participate": "Tu participación en el sorteo quedó guardada.",
	"drawn":       "¡Sorteo realizado! Cada uno ya puede destapar su regalo.",
	"reset":       "Sorteo reiniciado. Las inscripciones están abiertas otra vez.",
	"removed":     "Participante quitado.",
	"toofew":      "Se necesitan al menos 3 participantes para sortear.",
	"odd":         "Hay un número impar de participantes. Marca la casilla para confirmar.",
	"confirm":     "Marca la casilla de confirmación para continuar.",
	"already":     "El sorteo ya fue realizado.",
	"locked":      "No se puede quitar a nadie después del sorteo. Reinicia el sorteo primero.",
	"store":       "Tienda creada.",
	"admin":       "Administrador listo.",
	"password":    "Contraseña actualizada.",
	"code":        "Nuevo código generado.",
	"codetaken":   "Ese código ya está en uso.",
	"deleted":     "Tienda eliminada.",
	"invalid":     "Revisa los datos del formulario.",
	"taken":       "Ese usuario ya existe.",
	"ready":       "¡Regalo marcado como listo!",
	"notready":    "Regalo marcado como pendiente.",
	"nodraw":      "Todavía no hay sorteo.",
	"selfremove":  "No puedes quitarte a ti mismo.",
	"welcome":     "¡Bienvenido a la Familia D'Lexus! Te tocó este personaje al azar. Personalízalo a tu gusto.",
	"character":   "¡Personaje guardado! Así te verá toda la familia.",
	"surprise":    "¡Sorpresa! Tienes un personaje nuevo.",
	"powerlong":   "Tu superpoder es muy largo: máximo 80 caracteres.",
}

func (a *App) render(w http.ResponseWriter, r *http.Request, page string, data map[string]any) {
	if data == nil {
		data = map[string]any{}
	}
	data["Page"] = page
	data["User"] = userFrom(r)
	if data["User"] == (*User)(nil) {
		data["User"] = a.currentUser(r)
	}
	if m := r.URL.Query().Get("m"); m != "" {
		data["Flash"] = flashes[m]
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := a.pages[page].Execute(w, data); err != nil {
		log.Printf("render %s: %v", page, err)
	}
}

// notFound renders the styled 404 page for any unknown route.
func (a *App) notFound(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusNotFound)
	a.render(w, r, "notfound", nil)
}

func redirect(w http.ResponseWriter, r *http.Request, path, msg string) {
	if msg != "" {
		path += "?m=" + msg
	}
	http.Redirect(w, r, path, http.StatusSeeOther)
}

func serverError(w http.ResponseWriter, err error) {
	log.Print(err)
	http.Error(w, "Algo salió mal. Intenta de nuevo.", http.StatusInternalServerError)
}

// field returns a trimmed form value, reporting whether its length is within [min, max] runes.
func field(r *http.Request, name string, min, max int) (string, bool) {
	v := strings.TrimSpace(r.PostFormValue(name))
	n := utf8.RuneCountInString(v)
	return v, n >= min && n <= max
}

func homeFor(u *User) string {
	if u.Role == "mega" {
		return "/mega"
	}
	return "/"
}

// ---------- public ----------

// home is the Familia D'Lexus panel for logged-in users; visitors land on
// the login screen (the app's entry point).
func (a *App) home(w http.ResponseWriter, r *http.Request) {
	if u := a.currentUser(r); u != nil {
		a.familyPage(w, r.WithContext(context.WithValue(r.Context(), ctxKey{}, u)))
		return
	}
	a.render(w, r, "login", map[string]any{"Splash": a.firstVisit(w, r)})
}

// firstVisit reports whether the entry splash should play: once per browser
// session, tracked with a session cookie.
func (a *App) firstVisit(w http.ResponseWriter, r *http.Request) bool {
	if _, err := r.Cookie("splash"); err == nil {
		return false
	}
	http.SetCookie(w, &http.Cookie{Name: "splash", Value: "1", Path: "/", HttpOnly: true, Secure: a.secureCookies, SameSite: http.SameSiteLaxMode})
	return true
}

// inviteStore returns only the name of the store behind an invite code, or ""
// when the code is unknown, so the register screen can greet the invitee.
func (a *App) inviteStore(code string) string {
	code = strings.ToUpper(strings.TrimSpace(code))
	if code == "" {
		return ""
	}
	var name string
	a.db.QueryRow(`SELECT name FROM stores WHERE code = ?`, code).Scan(&name)
	return name
}

func (a *App) loginPage(w http.ResponseWriter, r *http.Request) {
	if u := a.currentUser(r); u != nil {
		http.Redirect(w, r, homeFor(u), http.StatusSeeOther)
		return
	}
	a.render(w, r, "login", map[string]any{"Splash": a.firstVisit(w, r)})
}

func (a *App) login(w http.ResponseWriter, r *http.Request) {
	username := strings.TrimSpace(r.PostFormValue("username"))
	password := r.PostFormValue("password")
	u, err := getUserByUsername(a.db, username)
	if err != nil {
		checkPassword(dummyHash, password)
	}
	if err != nil || !checkPassword(u.PassHash, password) {
		w.WriteHeader(http.StatusUnauthorized)
		a.render(w, r, "login", map[string]any{"Error": "Ese usuario o contraseña no coinciden. Prueba otra vez.", "Username": username})
		return
	}
	if err := a.startSession(w, u.ID); err != nil {
		serverError(w, err)
		return
	}
	http.Redirect(w, r, homeFor(u), http.StatusSeeOther)
}

func (a *App) logout(w http.ResponseWriter, r *http.Request) {
	a.endSession(w, r)
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (a *App) registerPage(w http.ResponseWriter, r *http.Request) {
	if u := a.currentUser(r); u != nil {
		http.Redirect(w, r, homeFor(u), http.StatusSeeOther)
		return
	}
	code := r.URL.Query().Get("code")
	a.render(w, r, "register", map[string]any{"Code": code, "InviteStore": a.inviteStore(code), "Splash": a.firstVisit(w, r)})
}

func (a *App) register(w http.ResponseWriter, r *http.Request) {
	name, okName := field(r, "name", 1, 60)
	username := strings.TrimSpace(r.PostFormValue("username"))
	password := r.PostFormValue("password")
	code := strings.ToUpper(strings.TrimSpace(r.PostFormValue("code")))
	fail := func(msg string) {
		w.WriteHeader(http.StatusBadRequest)
		a.render(w, r, "register", map[string]any{"Error": msg, "Name": name, "Username": username, "Code": code, "InviteStore": a.inviteStore(code)})
	}
	switch {
	case !okName:
		fail("Escribe tu nombre (máximo 60 caracteres).")
		return
	case !usernameRe.MatchString(username):
		fail("El usuario debe tener 3 a 30 letras, números, punto, guion o guion bajo.")
		return
	case utf8.RuneCountInString(password) < minPasswordLen:
		fail("La contraseña debe tener al menos 4 caracteres.")
		return
	}
	store, err := getStoreByCode(a.db, code)
	if isNoRows(err) {
		fail("No encontramos una tienda con ese código. Pídeselo a tu administrador.")
		return
	} else if err != nil {
		serverError(w, err)
		return
	}
	if store.Drawn {
		fail("El sorteo de esta tienda ya se realizó. Pídele al administrador que lo reinicie.")
		return
	}
	hash, err := hashPassword(password)
	if err != nil {
		serverError(w, err)
		return
	}
	res, err := a.db.Exec(`INSERT INTO users(store_id, username, name, pass_hash, role, avatar, power) VALUES (?, ?, ?, ?, 'player', ?, ?)`, store.ID, username, name, hash, randomAvatar().Code(), randomPower())
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE") {
			fail("Ese usuario ya existe, elige otro.")
			return
		}
		serverError(w, err)
		return
	}
	id, _ := res.LastInsertId()
	if err := a.startSession(w, id); err != nil {
		serverError(w, err)
		return
	}
	redirect(w, r, "/personaje", "welcome")
}

// ---------- players ----------

type Message struct {
	FromSanta bool
	Body      string
	At        string
}

func (a *App) thread(giverID int64) ([]Message, error) {
	rows, err := a.db.Query(`SELECT from_santa, body, strftime('%d/%m %H:%M', created_at) FROM messages WHERE giver_id = ? ORDER BY id`, giverID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Message
	for rows.Next() {
		var m Message
		if err := rows.Scan(&m.FromSanta, &m.Body, &m.At); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

func daysUntil(date string) (int, bool) {
	t, err := time.ParseInLocation("2006-01-02", date, time.Local)
	if err != nil {
		return 0, false
	}
	y, m, d := time.Now().Date()
	today := time.Date(y, m, d, 0, 0, 0, 0, time.Local)
	return int(t.Sub(today).Hours() / 24), true
}

func (a *App) mePage(w http.ResponseWriter, r *http.Request) {
	u := userFrom(r)
	store, err := getStore(a.db, u.StoreID.Int64)
	if err != nil {
		serverError(w, err)
		return
	}
	data := map[string]any{"Store": store}
	if days, ok := daysUntil(store.ExchangeDate); ok {
		data["Days"] = days
	}
	var count int
	a.db.QueryRow(`SELECT count(*) FROM users WHERE store_id = ? AND role IN ('admin','player') AND participating = 1`, store.ID).Scan(&count)
	data["Count"] = count

	if store.Drawn {
		var receiverID int64
		var alias string
		var revealed bool
		err := a.db.QueryRow(`SELECT receiver_id, alias, revealed FROM assignments WHERE giver_id = ?`, u.ID).Scan(&receiverID, &alias, &revealed)
		if err == nil {
			receiver, err := getUser(a.db, receiverID)
			if err != nil {
				serverError(w, err)
				return
			}
			toReceiver, err := a.thread(u.ID)
			if err != nil {
				serverError(w, err)
				return
			}
			data["Receiver"], data["Alias"], data["ToReceiver"] = receiver, alias, toReceiver
			data["Revealed"], data["JustRevealed"] = revealed, r.URL.Query().Get("m") == "revealed"
		}
		var santaID int64
		var santaAlias string
		if err := a.db.QueryRow(`SELECT giver_id, alias FROM assignments WHERE receiver_id = ?`, u.ID).Scan(&santaID, &santaAlias); err == nil {
			fromSanta, err := a.thread(santaID)
			if err != nil {
				serverError(w, err)
				return
			}
			data["SantaAlias"], data["FromSanta"] = santaAlias, fromSanta
		}
	}
	a.render(w, r, "me", data)
}

// revealGift stores that the user uncovered their gift ("Toca para destapar")
// so they don't have to tap it again on every login.
func (a *App) revealGift(w http.ResponseWriter, r *http.Request) {
	if err := markRevealed(a.db, userFrom(r).ID); err != nil {
		serverError(w, err)
		return
	}
	redirect(w, r, "/me", "revealed")
}

func (a *App) saveWishes(w http.ResponseWriter, r *http.Request) {
	u := userFrom(r)
	love, ok1 := field(r, "love", 0, 300)
	size, ok2 := field(r, "size", 0, 300)
	avoid, ok3 := field(r, "avoid", 0, 300)
	if !ok1 || !ok2 || !ok3 {
		redirect(w, r, "/me", "invalid")
		return
	}
	if _, err := a.db.Exec(`UPDATE users SET wish_love = ?, wish_size = ?, wish_avoid = ? WHERE id = ?`, love, size, avoid, u.ID); err != nil {
		serverError(w, err)
		return
	}
	redirect(w, r, "/me", "wishes")
}

func (a *App) toggleReady(w http.ResponseWriter, r *http.Request) {
	u := userFrom(r)
	if _, err := a.db.Exec(`UPDATE users SET gift_ready = NOT gift_ready WHERE id = ?`, u.ID); err != nil {
		serverError(w, err)
		return
	}
	redirect(w, r, "/me", map[bool]string{true: "notready", false: "ready"}[u.GiftReady])
}

func (a *App) sendMessage(w http.ResponseWriter, r *http.Request) {
	u := userFrom(r)
	body, ok := field(r, "body", 1, 500)
	if !ok {
		redirect(w, r, "/me", "invalid")
		return
	}
	var giverID int64
	var fromSanta bool
	var err error
	switch r.PostFormValue("to") {
	case "receiver":
		fromSanta = true
		err = a.db.QueryRow(`SELECT giver_id FROM assignments WHERE giver_id = ?`, u.ID).Scan(&giverID)
	case "santa":
		err = a.db.QueryRow(`SELECT giver_id FROM assignments WHERE receiver_id = ?`, u.ID).Scan(&giverID)
	default:
		err = sql.ErrNoRows
	}
	if isNoRows(err) {
		redirect(w, r, "/me", "nodraw")
		return
	} else if err != nil {
		serverError(w, err)
		return
	}
	if _, err := a.db.Exec(`INSERT INTO messages(giver_id, from_santa, body) VALUES (?, ?, ?)`, giverID, fromSanta, body); err != nil {
		serverError(w, err)
		return
	}
	redirect(w, r, "/me", "sent")
}

// ---------- store admin ----------

func (a *App) adminPage(w http.ResponseWriter, r *http.Request) {
	u := userFrom(r)
	store, err := getStore(a.db, u.StoreID.Int64)
	if err != nil {
		serverError(w, err)
		return
	}
	people, err := participants(a.db, store.ID)
	if err != nil {
		serverError(w, err)
		return
	}
	ready, players := 0, 0
	for _, p := range people {
		if p.Playing {
			players++
			if p.GiftReady {
				ready++
			}
		}
	}
	a.render(w, r, "admin", map[string]any{
		"Store": store, "People": people, "Ready": ready, "Players": players,
		"Odd": players%2 == 1, "TooFew": players < minPlayers,
	})
}

func (a *App) adminSettings(w http.ResponseWriter, r *http.Request) {
	u := userFrom(r)
	budget, ok1 := field(r, "budget", 0, 60)
	date := strings.TrimSpace(r.PostFormValue("date"))
	if _, err := time.Parse("2006-01-02", date); date != "" && err != nil || !ok1 {
		redirect(w, r, "/admin", "invalid")
		return
	}
	if _, err := a.db.Exec(`UPDATE stores SET budget = ?, exchange_date = ? WHERE id = ?`, budget, date, u.StoreID.Int64); err != nil {
		serverError(w, err)
		return
	}
	redirect(w, r, "/admin", "settings")
}

func (a *App) adminDraw(w http.ResponseWriter, r *http.Request) {
	u := userFrom(r)
	var n int
	a.db.QueryRow(`SELECT count(*) FROM users WHERE store_id = ? AND role IN ('admin','player') AND participating = 1`, u.StoreID.Int64).Scan(&n)
	if n%2 == 1 && r.PostFormValue("confirm_odd") != "1" {
		redirect(w, r, "/admin", "odd")
		return
	}
	switch err := runDraw(a.db, u.StoreID.Int64); err {
	case nil:
		redirect(w, r, "/admin", "drawn")
	case errTooFew:
		redirect(w, r, "/admin", "toofew")
	case errAlreadyDraw:
		redirect(w, r, "/admin", "already")
	default:
		serverError(w, err)
	}
}

func (a *App) adminReset(w http.ResponseWriter, r *http.Request) {
	if r.PostFormValue("confirm") != "1" {
		redirect(w, r, "/admin", "confirm")
		return
	}
	if err := resetDraw(a.db, userFrom(r).StoreID.Int64); err != nil {
		serverError(w, err)
		return
	}
	redirect(w, r, "/admin", "reset")
}

// adminParticipate lets the store admin (the organizer) choose whether they
// also play in the draw. Locked once the draw ran, like removals.
func (a *App) adminParticipate(w http.ResponseWriter, r *http.Request) {
	u := userFrom(r)
	store, err := getStore(a.db, u.StoreID.Int64)
	if err != nil {
		serverError(w, err)
		return
	}
	if store.Drawn {
		redirect(w, r, "/admin", "locked")
		return
	}
	playing := 0
	if r.PostFormValue("participate") == "1" {
		playing = 1
	}
	if _, err := a.db.Exec(`UPDATE users SET participating = ? WHERE id = ?`, playing, u.ID); err != nil {
		serverError(w, err)
		return
	}
	redirect(w, r, "/admin", "participate")
}

func (a *App) adminRemove(w http.ResponseWriter, r *http.Request) {
	u := userFrom(r)
	id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if id == u.ID {
		redirect(w, r, "/admin", "selfremove")
		return
	}
	store, err := getStore(a.db, u.StoreID.Int64)
	if err != nil {
		serverError(w, err)
		return
	}
	if store.Drawn {
		redirect(w, r, "/admin", "locked")
		return
	}
	if _, err := a.db.Exec(`DELETE FROM users WHERE id = ? AND store_id = ? AND role = 'player'`, id, store.ID); err != nil {
		serverError(w, err)
		return
	}
	redirect(w, r, "/admin", "removed")
}

// adminResetUserPassword lets the store admin recover a player's forgotten
// password. Unlike removals it stays open after the draw — that is exactly
// when people need it. Old sessions are dropped so only the new key works.
func (a *App) adminResetUserPassword(w http.ResponseWriter, r *http.Request) {
	u := userFrom(r)
	password := r.PostFormValue("password")
	if utf8.RuneCountInString(password) < minPasswordLen {
		redirect(w, r, "/admin", "invalid")
		return
	}
	hash, err := hashPassword(password)
	if err != nil {
		serverError(w, err)
		return
	}
	id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
	tx, err := a.db.Begin()
	if err != nil {
		serverError(w, err)
		return
	}
	defer tx.Rollback()
	res, err := tx.Exec(`UPDATE users SET pass_hash = ? WHERE id = ? AND store_id = ? AND role = 'player'`, hash, id, u.StoreID.Int64)
	if err != nil {
		serverError(w, err)
		return
	}
	if n, _ := res.RowsAffected(); n == 0 {
		redirect(w, r, "/admin", "invalid")
		return
	}
	tx.Exec(`DELETE FROM sessions WHERE user_id = ?`, id)
	if err := tx.Commit(); err != nil {
		serverError(w, err)
		return
	}
	redirect(w, r, "/admin", "password")
}

// ---------- mega user ----------

type StoreRow struct {
	Store
	AdminName, AdminUsername string
	Count, Ready             int
}

func (a *App) megaPage(w http.ResponseWriter, r *http.Request) {
	rows, err := a.db.Query(`
		SELECT s.id, s.name, s.code, s.budget, s.exchange_date, s.drawn,
		       coalesce(ad.name, ''), coalesce(ad.username, ''),
		       (SELECT count(*) FROM users p WHERE p.store_id = s.id AND p.role IN ('admin','player') AND p.participating),
		       (SELECT count(*) FROM users p WHERE p.store_id = s.id AND p.role IN ('admin','player') AND p.participating AND p.gift_ready)
		FROM stores s LEFT JOIN users ad ON ad.store_id = s.id AND ad.role = 'admin'
		ORDER BY s.name COLLATE NOCASE`)
	if err != nil {
		serverError(w, err)
		return
	}
	defer rows.Close()
	var stores []StoreRow
	for rows.Next() {
		var s StoreRow
		if err := rows.Scan(&s.ID, &s.Name, &s.Code, &s.Budget, &s.ExchangeDate, &s.Drawn, &s.AdminName, &s.AdminUsername, &s.Count, &s.Ready); err != nil {
			serverError(w, err)
			return
		}
		stores = append(stores, s)
	}
	a.render(w, r, "mega", map[string]any{"Stores": stores})
}

func (a *App) megaCreateStore(w http.ResponseWriter, r *http.Request) {
	name, ok := field(r, "name", 1, 80)
	if !ok {
		redirect(w, r, "/mega", "invalid")
		return
	}
	for range 10 {
		_, err := a.db.Exec(`INSERT INTO stores(name, code) VALUES (?, ?)`, name, newStoreCode())
		if err == nil {
			redirect(w, r, "/mega", "store")
			return
		}
		if !strings.Contains(err.Error(), "UNIQUE") {
			serverError(w, err)
			return
		}
	}
	redirect(w, r, "/mega", "invalid")
}

func storeID(r *http.Request) int64 {
	id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
	return id
}

// megaSetAdmin creates the store admin. If one already exists it is demoted to player
// (keeping their participation) and the new account takes over.
func (a *App) megaSetAdmin(w http.ResponseWriter, r *http.Request) {
	sid := storeID(r)
	name, okName := field(r, "name", 1, 60)
	username := strings.TrimSpace(r.PostFormValue("username"))
	password := r.PostFormValue("password")
	if !okName || !usernameRe.MatchString(username) || utf8.RuneCountInString(password) < minPasswordLen {
		redirect(w, r, "/mega", "invalid")
		return
	}
	store, err := getStore(a.db, sid)
	if isNoRows(err) {
		a.notFound(w, r)
		return
	} else if err != nil {
		serverError(w, err)
		return
	}
	hash, err := hashPassword(password)
	if err != nil {
		serverError(w, err)
		return
	}
	tx, err := a.db.Begin()
	if err != nil {
		serverError(w, err)
		return
	}
	defer tx.Rollback()
	if _, err := tx.Exec(`UPDATE users SET role = 'player' WHERE store_id = ? AND role = 'admin'`, store.ID); err != nil {
		serverError(w, err)
		return
	}
	playing := 0
	if r.PostFormValue("participate") == "1" {
		playing = 1
	}
	if _, err := tx.Exec(`INSERT INTO users(store_id, username, name, pass_hash, role, avatar, power, participating) VALUES (?, ?, ?, ?, 'admin', ?, ?, ?)`, store.ID, username, name, hash, randomAvatar().Code(), randomPower(), playing); err != nil {
		if strings.Contains(err.Error(), "UNIQUE") {
			redirect(w, r, "/mega", "taken")
			return
		}
		serverError(w, err)
		return
	}
	if err := tx.Commit(); err != nil {
		serverError(w, err)
		return
	}
	redirect(w, r, "/mega", "admin")
}

func (a *App) megaResetAdminPassword(w http.ResponseWriter, r *http.Request) {
	password := r.PostFormValue("password")
	if utf8.RuneCountInString(password) < minPasswordLen {
		redirect(w, r, "/mega", "invalid")
		return
	}
	hash, err := hashPassword(password)
	if err != nil {
		serverError(w, err)
		return
	}
	sid := storeID(r)
	tx, err := a.db.Begin()
	if err != nil {
		serverError(w, err)
		return
	}
	defer tx.Rollback()
	tx.Exec(`DELETE FROM sessions WHERE user_id IN (SELECT id FROM users WHERE store_id = ? AND role = 'admin')`, sid)
	if _, err := tx.Exec(`UPDATE users SET pass_hash = ? WHERE store_id = ? AND role = 'admin'`, hash, sid); err != nil {
		serverError(w, err)
		return
	}
	if err := tx.Commit(); err != nil {
		serverError(w, err)
		return
	}
	redirect(w, r, "/mega", "password")
}

var storeCodeRe = regexp.MustCompile(`^[A-Z0-9][A-Z0-9-]{2,23}$`)

func (a *App) megaNewCode(w http.ResponseWriter, r *http.Request) {
	custom := strings.ToUpper(strings.TrimSpace(r.PostFormValue("code")))
	if custom != "" {
		if !storeCodeRe.MatchString(custom) {
			redirect(w, r, "/mega", "invalid")
			return
		}
		if _, err := a.db.Exec(`UPDATE stores SET code = ? WHERE id = ?`, custom, storeID(r)); err != nil {
			if strings.Contains(err.Error(), "UNIQUE") {
				redirect(w, r, "/mega", "codetaken")
				return
			}
			serverError(w, err)
			return
		}
		redirect(w, r, "/mega", "code")
		return
	}
	for range 10 {
		_, err := a.db.Exec(`UPDATE stores SET code = ? WHERE id = ?`, newStoreCode(), storeID(r))
		if err == nil {
			redirect(w, r, "/mega", "code")
			return
		}
		if !strings.Contains(err.Error(), "UNIQUE") {
			serverError(w, err)
			return
		}
	}
	redirect(w, r, "/mega", "invalid")
}

func (a *App) megaDeleteStore(w http.ResponseWriter, r *http.Request) {
	if r.PostFormValue("confirm") != "1" {
		redirect(w, r, "/mega", "confirm")
		return
	}
	if _, err := a.db.Exec(`DELETE FROM stores WHERE id = ?`, storeID(r)); err != nil {
		serverError(w, err)
		return
	}
	redirect(w, r, "/mega", "deleted")
}

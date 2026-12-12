package main

import (
	"fmt"
	"math/rand/v2"
	"net/http"
	"strings"
	"unicode/utf8"
)

type Option struct{ Key, Label string }

type Category struct {
	Field, Label string
	Options      []Option
}

// Avatar is stored as a dotted code (species.color.hat.acc.face.bg), which is also its image URL.
type Avatar struct{ Species, Color, Hat, Acc, Face, Bg string }

var avatarCategories = []Category{
	{"species", "Personaje", []Option{
		{"duende", "Duende"}, {"reno", "Reno"}, {"pinguino", "Pingüino"}, {"oso", "Oso polar"},
		{"muneco", "Muñeco de nieve"}, {"galleta", "Galleta de jengibre"}, {"gato", "Gato navideño"},
	}},
	{"color", "Color del suéter", []Option{
		{"rojo", "Rojo trineo"}, {"verde", "Verde pino"}, {"azul", "Azul hielo"}, {"mostaza", "Mostaza"},
		{"lila", "Lila"}, {"rosa", "Rosa chicle"}, {"gris", "Gris abrigo"}, {"cafe", "Café chocolate"},
	}},
	{"hat", "En la cabeza", []Option{
		{"nada", "Nada"}, {"santa", "Gorro de Santa"}, {"corona", "Corona de cartón"}, {"cuernos", "Diadema de reno"},
		{"orejeras", "Orejeras"}, {"chef", "Gorro de chef"}, {"mono", "Moño de regalo"}, {"muerdago", "Muérdago"},
	}},
	{"acc", "Accesorio", []Option{
		{"nada", "Nada"}, {"bufanda", "Bufanda"}, {"pajarita", "Corbatín"}, {"lentes", "Lentes"},
		{"cascabel", "Cascabel"}, {"luces", "Luces navideñas"}, {"taza", "Taza de chocolate"},
	}},
	{"face", "Expresión", []Option{
		{"feliz", "Feliz"}, {"guino", "Guiño"}, {"sorpresa", "¡Oh!"}, {"dormido", "Dormilón"},
		{"travieso", "Travieso"}, {"enamorado", "Enamorado"},
	}},
	{"bg", "Fondo", []Option{
		{"nieve", "Nieve"}, {"chimenea", "Chimenea"}, {"bosque", "Bosque"}, {"aurora", "Aurora"},
		{"noche", "Noche estrellada"}, {"caramelo", "Bastón de caramelo"},
	}},
}

// Superpowers, tuned for clothing-store crews.
var powers = []Option{
	{"doblar", "Dobla 100 camisetas por minuto"},
	{"tallas", "Adivina la talla de cualquiera a simple vista"},
	{"bodega", "Encuentra cualquier prenda en bodega a ojos cerrados"},
	{"blackfriday", "Sobrevivió a tres Black Fridays seguidos"},
	{"probador", "Sonríe aunque el probador esté lleno"},
	{"vitrina", "Arma una vitrina en 5 minutos"},
	{"etiquetas", "Quita alarmas con la mirada"},
	{"villancicos", "Canta villancicos desafinados con orgullo"},
	{"galletas", "Detecta galletas a 3 km"},
	{"envolver", "Envuelve regalos sin usar cinta"},
	{"cafe", "Funciona solo con café y aguinaldo"},
	{"siesta", "Duerme 5 minutos y queda como nuevo"},
	{"chisme", "Sabe todo antes que nadie"},
	{"caja", "Cuadra la caja al primer intento"},
}

func (a Avatar) Code() string {
	return strings.Join([]string{a.Species, a.Color, a.Hat, a.Acc, a.Face, a.Bg}, ".")
}

func hasOption(opts []Option, key string) bool {
	for _, o := range opts {
		if o.Key == key {
			return true
		}
	}
	return false
}

// maxPowerLen caps a custom superpower (runes) so it fits on a family card.
const maxPowerLen = 80

// powerLabel shows a superpower: catalog keys map to their label, anything
// else is a custom text the user wrote.
func powerLabel(p string) string {
	if l := optionLabel(powers, p); l != "" {
		return l
	}
	return p
}

// choosePower resolves the superpower form: a catalog key, or "custom" with
// the user's own text. Without JS the radio may stay on a preset while the
// user types, so new text that differs from the current power also wins.
// ok is false only when the custom text is too long.
func choosePower(selected, custom, current string) (string, bool) {
	custom = strings.Join(strings.Fields(custom), " ")
	if utf8.RuneCountInString(custom) > maxPowerLen {
		return "", false
	}
	switch {
	case custom != "" && (selected == "custom" || custom != current):
		return custom, true
	case hasOption(powers, selected):
		return selected, true
	}
	return current, true
}

func optionLabel(opts []Option, key string) string {
	for _, o := range opts {
		if o.Key == key {
			return o.Label
		}
	}
	return ""
}

// parseAvatar decodes a code; unknown or missing parts fall back to the first option.
func parseAvatar(code string) Avatar {
	parts := strings.Split(code, ".")
	var a Avatar
	for i, f := range []*string{&a.Species, &a.Color, &a.Hat, &a.Acc, &a.Face, &a.Bg} {
		opts := avatarCategories[i].Options
		*f = opts[0].Key
		if i < len(parts) && hasOption(opts, parts[i]) {
			*f = parts[i]
		}
	}
	return a
}

func randomAvatar() Avatar {
	parts := make([]string, len(avatarCategories))
	for i, c := range avatarCategories {
		parts[i] = c.Options[rand.IntN(len(c.Options))].Key
	}
	return parseAvatar(strings.Join(parts, "."))
}

func randomPower() string { return powers[rand.IntN(len(powers))].Key }

// with returns a copy of the avatar with category i set to key.
func (a Avatar) with(i int, key string) Avatar {
	parts := strings.Split(a.Code(), ".")
	parts[i] = key
	return parseAvatar(strings.Join(parts, "."))
}

func (a Avatar) get(i int) string { return strings.Split(a.Code(), ".")[i] }

// ---------- SVG rendering (only catalog values reach the SVG, never user input) ----------

const ink = "#3b2f33"

var sweaterColors = map[string]string{
	"rojo": "#e2595b", "verde": "#4f9d7c", "azul": "#6fa8dc", "mostaza": "#e8b44a",
	"lila": "#a98bd4", "rosa": "#f28cb1", "gris": "#8a8f98", "cafe": "#a0704f",
}

func (a Avatar) SVG() string {
	var b strings.Builder
	w := func(format string, args ...any) { fmt.Fprintf(&b, format, args...) }
	w(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 120 120">`)

	switch a.Bg {
	case "chimenea":
		w(`<rect width="120" height="120" fill="#fde3c8"/><g fill="#f2b98d"><rect x="0" y="98" width="28" height="10"/><rect x="32" y="98" width="28" height="10"/><rect x="64" y="98" width="28" height="10"/><rect x="96" y="98" width="24" height="10"/><rect x="16" y="110" width="28" height="10"/><rect x="48" y="110" width="28" height="10"/><rect x="80" y="110" width="28" height="10"/></g>`)
	case "bosque":
		w(`<rect width="120" height="120" fill="#dff1e4"/><g fill="#a6d8b7"><path d="M10 70 L20 40 L30 70Z"/><path d="M90 76 L104 36 L118 76Z"/><path d="M0 100 L8 78 L16 100Z"/></g>`)
	case "aurora":
		w(`<defs><linearGradient id="g" x1="0" y1="0" x2="1" y2="1"><stop offset="0" stop-color="#e3d7ff"/><stop offset=".55" stop-color="#d2f4ea"/><stop offset="1" stop-color="#ffe3f1"/></linearGradient></defs><rect width="120" height="120" fill="url(#g)"/>`)
	case "noche":
		w(`<rect width="120" height="120" fill="#2d3561"/><g fill="#fff7c2"><circle cx="14" cy="18" r="1.6"/><circle cx="100" cy="14" r="2"/><circle cx="108" cy="52" r="1.3"/><circle cx="20" cy="60" r="1.2"/><circle cx="88" cy="30" r="1"/><circle cx="30" cy="34" r="1"/></g><circle cx="100" cy="90" r="9" fill="#fff7c2" opacity=".9"/>`)
	case "caramelo":
		w(`<rect width="120" height="120" fill="#fff0f3"/><g stroke="#f7b3c2" stroke-width="8">`)
		for x := -120; x < 120; x += 28 {
			w(`<path d="M%d 120 L%d 0"/>`, x, x+120)
		}
		w(`</g>`)
	default: // nieve
		w(`<rect width="120" height="120" fill="#e3f1fb"/><g fill="#fff"><circle cx="16" cy="20" r="3"/><circle cx="102" cy="26" r="2.5"/><circle cx="96" cy="70" r="3"/><circle cx="20" cy="76" r="2"/><circle cx="60" cy="10" r="2"/></g>`)
	}

	head, my := "#f7d5bd", 67 // head color and mouth baseline
	// behind the head
	switch a.Species {
	case "reno":
		head, my = "#b07a55", 72
		w(`<g stroke="#8b5a3c" stroke-width="4" stroke-linecap="round" fill="none"><path d="M48 36 L40 14 M43 24 L33 20"/><path d="M72 36 L80 14 M77 24 L87 20"/></g>`)
		w(`<ellipse cx="35" cy="48" rx="8" ry="4" fill="%s" transform="rotate(-25 35 48)"/><ellipse cx="85" cy="48" rx="8" ry="4" fill="%s" transform="rotate(25 85 48)"/>`, head, head)
	case "duende":
		w(`<path d="M38 52 L20 40 L40 64Z" fill="%s"/><path d="M82 52 L100 40 L80 64Z" fill="%s"/>`, head, head)
	case "oso":
		head, my = "#f4f1ec", 70
		w(`<circle cx="40" cy="36" r="8" fill="%[1]s"/><circle cx="80" cy="36" r="8" fill="%[1]s"/><circle cx="40" cy="36" r="4" fill="#ead2c6"/><circle cx="80" cy="36" r="4" fill="#ead2c6"/>`, head)
	case "gato":
		head, my = "#9aa0a8", 69
		w(`<path d="M37 46 L38 22 L55 34Z" fill="%[1]s"/><path d="M83 46 L82 22 L65 34Z" fill="%[1]s"/><path d="M41 40 L41 28 L50 35Z" fill="#f4b6c2"/><path d="M79 40 L79 28 L70 35Z" fill="#f4b6c2"/>`, head)
	case "pinguino":
		head, my = "#2f3640", 72
	case "muneco":
		head, my = "#ffffff", 71
	case "galleta":
		head = "#c98a52"
	}

	// sweater body with an ugly-sweater zigzag
	color := sweaterColors[a.Color]
	w(`<path d="M26 120 Q26 80 60 80 Q94 80 94 120Z" fill="%s"/>`, color)
	w(`<path d="M30 104`)
	for x := 30; x < 90; x += 6 {
		w(` L%d %d`, x+6, 104-4*((x/6)%2))
	}
	w(`" stroke="#fff" stroke-width="2" fill="none" opacity=".6"/>`)

	// head
	stroke := ""
	if a.Species == "muneco" || a.Species == "oso" {
		stroke = ` stroke="#dfe6ee" stroke-width="2"`
	}
	w(`<circle cx="60" cy="56" r="25" fill="%s"%s/>`, head, stroke)

	// species details on the face
	switch a.Species {
	case "reno":
		w(`<ellipse cx="60" cy="67" rx="12" ry="9" fill="#d9b08c"/><circle cx="60" cy="63" r="4.5" fill="#e2453c"/>`)
	case "pinguino":
		w(`<g fill="#fff"><circle cx="51" cy="57" r="10"/><circle cx="69" cy="57" r="10"/><ellipse cx="60" cy="66" rx="15" ry="11"/></g><path d="M55 62 L65 62 L60 68Z" fill="#f5a524"/>`)
	case "oso":
		w(`<ellipse cx="60" cy="66" rx="10" ry="7" fill="#fff"/><ellipse cx="60" cy="63" rx="3.5" ry="2.5" fill="%s"/>`, ink)
	case "muneco":
		w(`<path d="M60 61 L77 64 L60 66Z" fill="#f28c28"/>`)
	case "galleta":
		w(`<circle cx="60" cy="56" r="21" fill="none" stroke="#fff" stroke-width="2" stroke-dasharray="3 4"/>`)
	case "gato":
		w(`<path d="M57 63 L63 63 L60 66Z" fill="#f4a3b4"/><g stroke="%s" stroke-width="1" opacity=".55"><path d="M48 65 L34 62 M48 68 L34 70 M72 65 L86 62 M72 68 L86 70"/></g>`, ink)
	}

	// cheeks
	w(`<g fill="#f49a9a" opacity=".55"><circle cx="45" cy="%d" r="3.5"/><circle cx="75" cy="%d" r="3.5"/></g>`, my-6, my-6)

	// face
	smile := fmt.Sprintf(`<path d="M54 %d Q60 %d 66 %d" stroke="%s" stroke-width="2.5" fill="none" stroke-linecap="round"/>`, my, my+5, my, ink)
	dots := fmt.Sprintf(`<circle cx="51" cy="56" r="3" fill="%[1]s"/><circle cx="69" cy="56" r="3" fill="%[1]s"/>`, ink)
	switch a.Face {
	case "guino":
		w(`<circle cx="51" cy="56" r="3" fill="%s"/><path d="M65 56 Q69 52 73 56" stroke="%s" stroke-width="2.5" fill="none" stroke-linecap="round"/>%s`, ink, ink, smile)
	case "sorpresa":
		w(`%s<ellipse cx="60" cy="%d" rx="3" ry="4" fill="%s"/>`, dots, my+2, ink)
	case "dormido":
		w(`<g stroke="%s" stroke-width="2.5" fill="none" stroke-linecap="round"><path d="M47 56 Q51 60 55 56"/><path d="M65 56 Q69 60 73 56"/><path d="M57 %d L63 %d"/></g><path d="M86 26 h7 l-7 8 h7" stroke="%s" stroke-width="2" fill="none" stroke-linejoin="round"/>`, ink, my+1, my+1, ink)
	case "travieso":
		w(`%s<g stroke="%s" stroke-width="2.5" stroke-linecap="round" fill="none"><path d="M46 49 L55 51"/><path d="M74 49 L65 51"/><path d="M53 %d Q61 %d 67 %d"/></g>`, dots, ink, my, my+4, my-3)
	case "enamorado":
		for _, x := range []int{51, 69} {
			w(`<path d="M%d 60 l-4.5 -4.5 a2.6 2.6 0 0 1 4.5 -3.5 a2.6 2.6 0 0 1 4.5 3.5z" fill="#e2453c"/>`, x)
		}
		b.WriteString(smile)
	default:
		b.WriteString(dots + smile)
	}

	// accessory
	switch a.Acc {
	case "bufanda":
		w(`<rect x="37" y="77" width="46" height="9" rx="4.5" fill="#e2453c"/><rect x="64" y="81" width="9" height="22" rx="3" fill="#c93a32"/><path d="M64 96 h9 M64 92 h9" stroke="#fff" stroke-width="1.5"/>`)
	case "pajarita":
		w(`<path d="M60 85 L47 79 L47 91Z M60 85 L73 79 L73 91Z" fill="%s"/><circle cx="60" cy="85" r="3" fill="%s"/>`, ink, ink)
	case "lentes":
		w(`<g stroke="%s" stroke-width="2" fill="#fff" fill-opacity=".2"><circle cx="51" cy="56" r="7.5"/><circle cx="69" cy="56" r="7.5"/></g><path d="M58.5 56 L61.5 56" stroke="%s" stroke-width="2"/>`, ink, ink)
	case "cascabel":
		w(`<path d="M37 81 Q60 92 83 81" stroke="#e2453c" stroke-width="4" fill="none" stroke-linecap="round"/><circle cx="60" cy="92" r="6" fill="#f6c945" stroke="#d9a62b" stroke-width="1.5"/><path d="M60 92 L60 97" stroke="#a3781b" stroke-width="1.5"/>`)
	case "luces":
		w(`<path d="M28 96 Q60 110 92 96" stroke="#3b6b4f" stroke-width="1.5" fill="none"/>`)
		for i, c := range []string{"#e2453c", "#f6c945", "#6fa8dc", "#4fbf7c", "#f28cb1"} {
			x := 36 + i*12
			y := 99 + []int{1, 4, 5, 4, 1}[i]
			w(`<ellipse cx="%d" cy="%d" rx="3" ry="4.5" fill="%s"/>`, x, y+3, c)
		}
	case "taza":
		w(`<path d="M96 98 q7 0 7 6 q0 6 -7 6" stroke="#fff" stroke-width="3" fill="none"/><rect x="80" y="94" width="17" height="19" rx="3" fill="#fff" stroke="#e3d3c9"/><ellipse cx="88.5" cy="96" rx="7" ry="2" fill="#8b5a3c"/><path d="M85 90 q-2 -4 0 -7 M91 90 q-2 -4 0 -7" stroke="#c9b8b0" stroke-width="1.5" fill="none"/>`)
	}

	// hat
	switch a.Hat {
	case "santa":
		w(`<path d="M36 38 Q42 6 84 14 Q74 22 84 38Z" fill="#e2453c"/><rect x="33" y="33" width="54" height="10" rx="5" fill="#fff"/><circle cx="85" cy="14" r="6" fill="#fff"/>`)
	case "corona":
		w(`<path d="M40 38 L40 20 L50 29 L60 16 L70 29 L80 20 L80 38Z" fill="#f6c945" stroke="#e0a92e" stroke-width="1.5" stroke-linejoin="round"/><circle cx="60" cy="31" r="2.5" fill="#e2453c"/><circle cx="48" cy="33" r="2" fill="#6fa8dc"/><circle cx="72" cy="33" r="2" fill="#4fbf7c"/>`)
	case "cuernos":
		w(`<path d="M37 42 Q60 22 83 42" stroke="%s" stroke-width="3" fill="none"/><g stroke="#c08a5b" stroke-width="4" stroke-linecap="round" fill="none"><path d="M46 33 L40 14 M42 22 L33 18"/><path d="M74 33 L80 14 M78 22 L87 18"/></g>`, ink)
	case "orejeras":
		w(`<path d="M35 54 Q36 22 60 22 Q84 22 85 54" stroke="#e2453c" stroke-width="4" fill="none"/><g fill="#fff" stroke="#f0d6dc" stroke-width="2"><circle cx="35" cy="56" r="8"/><circle cx="85" cy="56" r="8"/></g>`)
	case "chef":
		w(`<g fill="#fff" stroke="#e9e2dc" stroke-width="1.5"><rect x="42" y="22" width="36" height="16" rx="2"/><circle cx="47" cy="20" r="9"/><circle cx="60" cy="14" r="11"/><circle cx="73" cy="20" r="9"/></g><rect x="43" y="23" width="34" height="8" fill="#fff"/>`)
	case "mono":
		w(`<path d="M60 30 L41 18 L43 40Z M60 30 L79 18 L77 40Z" fill="#f28cb1"/><circle cx="60" cy="30" r="5" fill="#e2588f"/>`)
	case "muerdago":
		w(`<g fill="#4f9d7c"><ellipse cx="51" cy="30" rx="9" ry="4.5" transform="rotate(-25 51 30)"/><ellipse cx="69" cy="30" rx="9" ry="4.5" transform="rotate(25 69 30)"/></g><g fill="#e2453c"><circle cx="57" cy="33" r="3"/><circle cx="63" cy="33" r="3"/><circle cx="60" cy="29" r="3"/></g>`)
	}

	w(`</svg>`)
	return b.String()
}

func (app *App) avatarImage(w http.ResponseWriter, r *http.Request) {
	code := strings.TrimSuffix(r.PathValue("code"), ".svg")
	w.Header().Set("Content-Type", "image/svg+xml")
	w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	fmt.Fprint(w, parseAvatar(code).SVG())
}

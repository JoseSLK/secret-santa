# UI de Amigo Secreto

Afiche navideño impreso a mano: papel crema con grano, bloques planos, bordes de
pintura (clip-path), sombras duras navy solo en botones y tarjetas. Sin
degradados, sin glassmorphism, sin morado.

- Estilos: `static/style.css` (un solo archivo, por secciones numeradas).
- JS: `static/app.js`, opcional (mejora progresiva, CSP `script-src 'self'`).
- Imágenes: originales en `assets/`; variantes web en `static/img/`.
- Helper de plantillas: `{{picture "nombre" "clase" "sizes" "lazy|eager|hero"}}`
  (en `ui.go`) genera `<picture>` avif + webp + fallback con `width`/`height`.

## Assets

| Archivo | Original | Transparencia | Recorte web | Variantes (`static/img/`) | Uso |
|---|---|---|---|---|---|
| `montana-fondo.jpeg` | 1408×2816, 2.6 MB | No | sin recorte | 704/1408 avif+webp, 704 jpg | Fondo de la escena del login, del splash. `object-fit: cover` arriba (bloque teal visible), zoom lento sin loop. |
| `gato-ojos-abiertos.png` | 2688×1512, 5.4 MB | Sí | 1293×1399+609+55 | 400/800 avif+webp, 400 png | Gato héroe del login; también el que va delante del trineo. |
| `gato-ojos-cerrados.png` | 2688×1512, 5.5 MB | Sí | 1293×1399+609+55 (mismo) | 400/800 avif+webp, 400 png | Parpadeo, "no mirar" al enfocar la contraseña, loading. |
| `gato-con-chispita-bufanda.png` | 2688×1512, 6.4 MB | Sí | 974×1419+879+48 | 360/720 avif+webp, 360 png | Escena de "Crear cuenta" (desktop), empty state, "¡Santa ya pasó por aquí!". |
| `muneco-nieve-bufanda.png` | 2688×1512, 4.8 MB | Sí | 872×1405+908+54 | 360/720 avif+webp, 360 png | Compañero del gato en registro y empty states; espera del sorteo. |
| `arbol-con-nieve.png` | 2688×1512, 4.8 MB | Sí | 1241×1394+709+58 | 360/720 avif+webp, 360 png | Decoración: pie del formulario de login y ancla del footer. |
| `Regalos.png` (R mayúscula) | 2688×1512, 5.1 MB | Sí | 2569×639+43+462 | 800/1600 avif+webp, 800 png | Franja al pie del panel, empty states, regalo a destapar en "Mi regalo". |
| `trineo.png` | 2688×1512, 4.6 MB | Sí | 1276×873+717+338 | 400/800 avif+webp, 400 png | Solo trineo con regalos (sin gato): se compone con el gato de skis delante en el splash y en la transición de éxito. |

Total web: ~2.6 MB en todas las variantes (antes ~40 MB); cada pantalla carga solo
las que usa.

**Par de gatos.** Mismo lienzo (2688×1512), pero el de ojos cerrados es un
redibujo, no solo los ojos: está ~12 px (0.45% del lienzo) más a la derecha. Ambos
usan el mismo recorte y `.cat-closed` lleva `translateX(-.93%)` (12 px / 1293 px
del recorte), lo que equivale al −0.45% del original. Como los trazos cambian
ligeramente, el cambio de imagen es un crossfade de 80 ms y no un corte seco.

### Regenerar las imágenes

```sh
./tools/optimize-images.sh   # requiere ImageMagick 7 (magick) y avifenc
```

Si cambias un asset o su recorte, actualiza también `images` en `ui.go`
(anchos y tamaño intrínseco de la variante pequeña).

## Paleta

Tokens en `:root` al inicio de `static/style.css`:

| Token | Valor | Uso |
|---|---|---|
| `--paper` | `#F3EAD6` | Fondo (papel crema) |
| `--paper-dark` | `#E6D9BD` | Bordes de inputs, pestaña inactiva |
| `--paper-light` | `#FBF6EA` | Fondo de tarjetas e inputs |
| `--ink` / `--ink-soft` | `#1C1A17` / `#5A5148` | Texto / texto secundario |
| `--red` | `#B8302A` | Títulos, CTA, bloque del panel |
| `--red-dark` | `#962620` | Hover/activo de botones |
| `--navy` | `#1F3A6B` | Bordes, sombras duras, enlaces |
| `--pine` | `#1F4A3A` | Footer, sticker "Sorteado" |
| `--sky` | `#A5C3D2` | Escena y pantalla de revelación |
| `--teal` | `#3E6F7A` | Microcopy (Caveat) |
| `--glow` | `#F4B942` | Anillo de foco, sticker "Por sortear", chip de invitación |
| `--error` | `#B3261E` | Errores (siempre con icono + texto) |

`--red` se ajustó de `#C8322A` a `#B8302A` (y `--red-dark` a `#962620`) según el
rojo muestreado en las bufandas de los assets (~`#B1322C`). El teal del fondo
(`#3E6F7A`–`#48747B`) coincide con `--teal`.

Contraste (WCAG): crema sobre rojo 5.0:1, crema sobre rojo oscuro 6.8:1, rojo
sobre crema 5.0:1, navy sobre crema 9.4:1, error sobre crema 5.5:1, tinta sobre
glow 9.8:1. Rojo sobre `--sky` (3.2:1) solo se usa en texto grande (nombre de la
revelación). Evita texto rojo pequeño sobre `--paper-dark` (4.3:1).

### Cómo cambiar la paleta

1. Edita los valores en `:root` de `static/style.css`. Todo el CSS usa los tokens;
   no hay colores sueltos salvo el relleno de los copos y del grano en sus data URI.
2. Actualiza `<meta name="theme-color">` en `templates/layout.html` si cambia `--paper`.
3. Verifica contraste AA de los pares de arriba (texto normal ≥ 4.5:1, grande ≥ 3:1).
4. Proporción buscada: 60% crema/azul polvo, 25% rojo, 10% navy/pino, 5% amarillo.

## Tipografía

Self-hosted en `static/fonts/` (la CSP bloquea Google Fonts), subset latin
(incluye á é í ó ú ñ ¿ ¡), `font-display: swap`:

- **Archivo Black**: títulos en mayúsculas, botones, pestañas, stickers. Precargada.
- **DM Sans** (variable 400–700): cuerpo, labels, inputs (mínimo 16px). Precargada.
- **Caveat 600**: microcopy a mano (tagline, eyebrows, superpoderes).

## Sin JS vs con JS

| Funciona sin JS (CSS + servidor) | Lo añade `app.js` |
|---|---|
| Pestañas como enlaces `/login` y `/register` (`role="tablist"`) | Flechas ←/→ entre pestañas |
| Ojos cerrados al enfocar la contraseña (`:has(:focus)`) | Parpadeo con intervalo aleatorio 3–5 s (sin JS: parpadeo CSS de ritmo fijo irregular) |
| Splash una vez por sesión (cookie `splash`) que se va solo en ~1.8 s | Saltar el splash con click o tecla |
| Errores del servidor en banner + sacudida del gato al cargar | Errores inline por campo (icono + texto, `aria-invalid`) en vez de los globos nativos |
| Validación nativa del navegador (required, pattern, minlength) | Botón Mostrar/Ocultar contraseña |
| Envío clásico del formulario | Estado "Entrando…" con copo girando; gato con ojos cerrados y balanceo lento |
| Nieve, balanceo, zoom del fondo | Destapar el regalo sin recargar (queda marcado en el servidor) |
| Revelación del regalo con un POST clásico | Envío con fetch: transición de éxito (trineo sale por abajo + fade) o banner de error sin recargar |
| `prefers-reduced-motion` desactiva todo el movimiento | Sin nieve con `saveData` o red 2g |

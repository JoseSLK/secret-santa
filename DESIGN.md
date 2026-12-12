# TAREA: Construir la UI de "Santa Secreto" (la lógica ya existe, NO la toques)

## Contexto
Ya tengo funcionando toda la lógica (auth, grupos, sorteo, etc.). Falta la capa visual. Implementa la UI y el flujo de entrada sobre las rutas/servicios existentes. Adáptate al stack del proyecto (si usa Tailwind, usa Tailwind; si no, CSS variables/CSS modules). No cambies endpoints, estado ni validaciones de negocio: solo conecta la UI a lo que ya existe. Todo el copy va en español.

## PASO 0 (obligatorio antes de codear): inspección de assets
Existe una carpeta `assets/` con estos archivos (ubícala en el proyecto; si está en src/ impórtalos con el bundler, si está en public/ referencia por ruta):

assets/
  arbol-con-nieve.png
  gato-con-chispita-bufanda.png
  gato-ojos-abiertos.png
  gato-ojos-cerrados.png
  montana-fondo.jpeg
  muneco-nieve-bufanda.png
  Regalos.png          (OJO: R mayúscula; respeta mayúsculas/minúsculas exactas, en Linux/producción importan)
  trineo.png

1. Abre cada imagen y reporta en una tabla: dimensiones, si tiene transparencia, peso y qué contiene.
2. Confirma que gato-ojos-abiertos.png y gato-ojos-cerrados.png tienen EXACTAMENTE el mismo tamaño y encuadre (para poder superponerlas sin salto). Si no coinciden, avísame y propón un ajuste con CSS (object-position/escala) en vez de editar los archivos.
3. Si algún asset no es lo que describo abajo (por ejemplo, trineo.png), adapta su uso a lo que realmente contiene y dímelo.
4. NO inventes, generes ni redibujes imágenes. Si falta algo, usa un placeholder color --sky con el nombre del archivo.
5. Optimiza: width/height en cada <img>, loading="lazy" salvo el héroe, y conviértelas a webp/avif si el pipeline lo permite (sin renombrar los originales).

## Mapa de uso de assets
- montana-fondo.jpeg → fondo de la escena de login (la pista nevada, con el bloque azul-verdoso arriba a la derecha). Se usa también en splash y en la pantalla de revelación.
- gato-ojos-abiertos.png + gato-ojos-cerrados.png → gato héroe del login (par para parpadeo y para "no mirar").
- trineo.png → splash de entrada y transición de éxito (el deslizamiento). Si incluye al gato, úsalo tal cual; si es solo el trineo, componlo con el gato.
- gato-con-chispita-bufanda.png → pestaña "Crear cuenta" (celebración), empty state del Home, y pantalla "sorteo realizado".
- muneco-nieve-bufanda.png → compañero del gato en el empty state, errores 404/vacíos y la pestaña "Crear cuenta" en desktop.
- arbol-con-nieve.png → decoración en los bordes de pantallas, ancla del footer.
- Regalos.png → fila al pie del Home, empty states y pantalla de revelación del amigo secreto.

## Dirección de arte
Afiche navideño ilustrado, retro y cálido (calendario ruso vintage + gouache sobre papel + gato con bufanda de luces). Se siente impreso a mano, NO digital/corporativo.

Reglas:
- Fondo = papel crema con grano sutil. No hay grain.png: genéralo con un overlay SVG feTurbulence inline (opacidad 6-10%, pointer-events:none).
- Bloques de color plano. SIN degradados, SIN glassmorphism, SIN sombras difusas.
- Bordes irregulares tipo pintura en bloques grandes (clip-path polygon o máscara SVG).
- Sombras duras offset (4px 4px 0 --navy) solo en botones y tarjetas.
- Radios pequeños (4-6px). Nada de píldoras ni estética SaaS.
- Prohibido: morado, degradados, componentes default de shadcn/Material sin re-estilizar.

## Tokens (CSS variables)
--paper: #F3EAD6   --paper-dark: #E6D9BD   --ink: #1C1A17
--red: #C8322A     --red-dark: #A52620
--navy: #1F3A6B    --pine: #1F4A3A
--sky: #A5C3D2     --teal: #3E6F7A
--glow: #F4B942    --error: #B3261E (siempre con icono + texto)
Proporción: 60% crema/azul polvo, 25% rojo, 10% navy/pino, 5% amarillo.
Si al ver las imágenes reales la paleta se desvía, ajusta los tokens al muestreo de los assets y dime qué cambiaste.

## Tipografía (Google Fonts, con soporte de acentos y ñ)
- Títulos: "Archivo Black", uppercase, letter-spacing -0.01em, line-height 0.95, en --red (o --paper sobre fondos oscuros).
- Cuerpo/UI/inputs: "DM Sans" 400/500/700.
- Detalles a mano (microcopy, tags): "Caveat" 600, con moderación.
Escala: h1 clamp(3rem, 9vw, 7rem); h2 clamp(1.75rem, 4vw, 2.5rem); body 16px; label 14px/500; inputs mínimo 16px (evita zoom en iOS).
Precarga solo Archivo Black y DM Sans 400/700 con font-display: swap.

## FLUJO DE ENTRADA

Paso 1 · Splash (solo primera visita de la sesión, ~1.4s, saltable con click/tecla)
Fondo montana-fondo.jpeg. El trineo/gato cruza en diagonal de arriba-izquierda a abajo-derecha dejando aparecer el logo "SANTA SECRETO" en rojo. Luego transición al Paso 2. Si ya hay sesión, saltar directo al Paso 4.

Paso 2 · Login / Registro (ES LA PANTALLA INICIAL)
Una sola pantalla con dos pestañas: "Entrar" | "Crear cuenta" (rutas /login y /register pueden apuntar a la misma vista con pestaña activa; sin modales).

Desktop (≥1024px), split 50/50:
- Izquierda (escena): fondo montana-fondo.jpeg con object-fit: cover. Encima, el gato centrado (ojos-abiertos + ojos-cerrados apilados en el mismo contenedor, position absolute, mismo tamaño). Animación: balanceo rotate(-2deg↔2deg) + translateY(±6px), 3.5s ease-in-out infinite. Nieve cayendo en 2 capas (parallax, CSS puro o canvas liviano, ~40 partículas). Marco crema de 24px con borde irregular como afiche impreso. Si la imagen de fondo no hace loop sin costura, NO la repitas: déjala fija con un zoom muy lento (scale 1→1.06, 40s alternate) y que se muevan solo nieve y gato.
- Derecha (formulario): fondo --paper con grano. Arriba "SANTA SECRETO" en Archivo Black rojo, grande. Debajo, en Caveat: "Shhh… que nadie se entere." Luego la tarjeta del formulario. Abajo a la derecha, arbol-con-nieve.png asomando decorativo, sin tapar campos.

Móvil (<1024px):
- Escena arriba a ~42vh (fondo + gato, object-position: center).
- Formulario como "bottom sheet" crema que sube solapando la escena, con borde superior irregular (clip-path). El h1 va sobre el sheet.

Comportamiento del gato (microinteracciones):
- Parpadeo: cada 3-5s (aleatorio), mostrar ojos-cerrados 120ms y volver a ojos-abiertos (alternando opacity, sin layout shift).
- Al enfocar el campo Contraseña: ojos-cerrados fijos (el gato "no mira" el secreto). Al salir del campo: vuelve a abrir y retoma el parpadeo.
- En loading del submit: ojos-cerrados + balanceo más lento.
- En error: sacudida corta horizontal (translateX ±6px, 300ms) con ojos-abiertos.

Pestaña "Entrar":
- Campos: Correo, Contraseña (con botón mostrar/ocultar).
- Link "¿Olvidaste tu contraseña?" en --navy (solo si el flujo ya existe; si no, omitir).
- CTA primario "ENTRAR" (rojo, texto crema, Archivo Black, sombra dura navy).
- Footer: "¿Primera vez? Crea tu cuenta" (cambia de pestaña).

Pestaña "Crear cuenta":
- Campos: Nombre ("cómo te verán tus amigos"), Correo, Contraseña (+ indicador simple de fuerza), Confirmar contraseña solo si la lógica actual lo pide.
- CTA: "UNIRME AL INTERCAMBIO".
- Footer: "¿Ya tienes cuenta? Entra".
- En esta pestaña, en desktop, el gato con chispita (gato-con-chispita-bufanda.png) y el muñeco de nieve pueden reemplazar al gato de ojos en la escena, para dar sensación de "celebración". Transición con crossfade de 300ms.
- Si la URL trae código de invitación (?code=XXXX o el parámetro que ya use el proyecto), mostrar arriba un chip: "Te invitaron al grupo «{nombre}»" y conservar el código tras registrarse.

Estados obligatorios:
- Inputs: fondo crema claro, borde 2px --paper-dark, focus = borde --navy + outline 3px --glow. Labels siempre visibles.
- Error inline bajo cada campo (icono + texto en --error). Errores del servidor en banner arriba del form. Mensajes cálidos: "Ese correo o contraseña no coinciden. Prueba otra vez."
- Loading: botón "Entrando…" con copo de nieve girando, deshabilitado.
- Éxito: el trineo/gato acelera y se desliza hacia abajo fuera de pantalla (translateY + scale, 600ms), fade a --paper y navega al Paso 4. Con prefers-reduced-motion: solo fade de 200ms.

Paso 3 · Recuperar contraseña (solo si ya existe en la lógica)
Misma escena, tarjeta con un campo de correo y copy "Te mandamos un trineo con el enlace."

Paso 4 · Home "Mis grupos"
- Header: logo pequeño en rojo + nombre/avatar + "Salir".
- Empty state: gato-con-chispita-bufanda + muneco-nieve-bufanda lado a lado, Regalos.png al pie, título "Santa aún no ha pasado por aquí", CTAs: "CREAR UN GRUPO" (rojo) y "TENGO UN CÓDIGO" (outline navy, abre input de código).
- Con grupos: tarjetas con sombra dura navy, nombre, nº de participantes, fecha del intercambio y sticker de estado: "Por sortear" (amarillo), "Sorteado" (pino), "Intercambio hecho" (navy). Regalos.png como franja decorativa al final de la lista.
Aplica las mismas reglas al resto de pantallas existentes (crear grupo, lista de deseos, revelar amigo secreto). Revelación: fondo --sky, Regalos.png que "se abre" (escala + fade del regalo central) y el nombre en Archivo Black rojo gigante. Sorteo realizado: gato con chispita y texto "¡Santa ya pasó por aquí!".

## Movimiento
- Solo transform/opacity (nada que dispare layout). Duraciones 200-600ms, ease-out.
- prefers-reduced-motion: desactivar balanceo, parpadeo, nieve, zoom del fondo y transición del trineo (el gato queda estático con ojos abiertos).
- Con saveData o conexión lenta: sin nieve animada.

## Accesibilidad y calidad
- Contraste AA mínimo (texto crema sobre --red-dark en botones si hace falta).
- Imágenes decorativas con alt="" y aria-hidden="true", incluido el gato.
- <label>, aria-invalid, aria-describedby para errores, foco visible, teclado completo, tabs con role="tablist".
- Probar en 360px, 768px y 1440px. Sin scroll horizontal. Usar 100dvh en móvil.
- Lighthouse performance ≥ 90 en login: el fondo no debe bloquear el render (dimensiones fijas, fetchpriority="high" solo en el héroe).

## Entregables
1. Tokens globales y fuentes cargadas.
2. Componentes base re-estilizados: Button, Input, Tabs, Card, Chip/Sticker, Banner de error.
3. Componente CatHero (ojos abiertos/cerrados, parpadeo, estados focus-password/loading/error).
4. Login/Registro completo (desktop + móvil) con todos los estados.
5. Splash + transición de éxito.
6. Home "Mis grupos" con empty state.
7. /docs/ui.md con: tabla de assets (nombre, uso, tamaño, transparencia) y cómo cambiar la paleta.

Antes de escribir código: muéstrame (a) la tabla de inspección de assets y (b) el plan de archivos que vas a crear/tocar en máximo 10 líneas. Espera mi OK.
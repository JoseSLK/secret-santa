# Dinámica: Amigo Secreto de la Tienda

Simple, anónima y con un poquito de magia.

## Roles

| Rol | Quién | Qué puede hacer |
|-----|-------|-----------------|
| **Mega usuario** | Una persona de la cadena | Crea tiendas, crea (o reemplaza) al administrador de cada tienda, resetea su contraseña. |
| **Administrador** | Uno por tienda | Comparte el código de la tienda, fija presupuesto y fecha del intercambio, inicia el sorteo. **También juega.** |
| **Jugador** | Cualquier empleado | Se inscribe, escribe su lista de deseos, descubre a quién le regala y conversa en secreto. |

## Mi personaje y la Familia D'Lexus

Al inscribirte te toca un **personaje al azar** (y un superpoder). Puedes dejarlo así o personalizarlo:

| Categoría | Opciones |
|-----------|----------|
| Personaje | Duende, Reno, Pingüino, Oso polar, Muñeco de nieve, Galleta de jengibre, Gato navideño |
| Suéter feo navideño | 8 colores |
| En la cabeza | Gorro de Santa, Corona de cartón, Diadema de reno, Orejeras, Gorro de chef, Moño de regalo, Muérdago |
| Accesorio | Bufanda, Corbatín, Lentes, Cascabel, Luces navideñas, Taza de chocolate |
| Expresión | Feliz, Guiño, ¡Oh!, Dormilón, Travieso, Enamorado |
| Fondo | Nieve, Chimenea, Bosque, Aurora, Noche estrellada, Bastón de caramelo |
| Superpoder | "Dobla 100 camisetas por minuto", "Sobrevivió a tres Black Fridays seguidos", "Quita alarmas con la mirada"... o **el que tú escribas** (máx. 80 caracteres) |

¿No te decides? Usa **¡Sorpréndeme!**.

La **Familia D'Lexus** es la página de inicio (al entrar): el panel con todos los participantes de todas las tiendas: personaje,
nombre, tienda y superpoder. Se puede filtrar por tienda. Al destapar tu regalo también ves el
personaje de quien te tocó.

> El personaje **nunca** aparece en el buzón secreto: ahí el Santa solo usa su nombre secreto.

## Las 5 etapas

### 1. Inscripción con código de tienda
- El administrador comparte el **código de su tienda** (ej. `NIEVE-4821`).
- Cada empleado se registra con su nombre, un usuario, una contraseña y ese código.
  El código es lo que identifica el local: sin código no hay inscripción.

### 2. Lista de deseos (3 pistas)
Cada jugador completa tres pistas para su Santa:
- **Me encanta...** (colores, hobbies, dulces)
- **Mi talla / medidas** (opcional)
- **Por favor no me regales...**

Se puede editar en cualquier momento, incluso después del sorteo.

### 3. El sorteo
- Solo el administrador puede iniciarlo, cuando quiera.
- Se necesitan **mínimo 3 personas**.
- Si la cantidad de participantes es **impar**, la app **advierte** y pide confirmar
  (el sorteo funciona igual, pero se recomienda grupos pares).
- El algoritmo arma **una sola cadena circular** (A → B → C → ... → A):
  nadie se regala a sí mismo y no se forman parejas que se regalan mutuamente
  (cuando hay 3 o más personas).
- Cada Santa recibe un **nombre secreto** aleatorio (ej. *Reno de Canela*).
- Al iniciar el sorteo se cierran las inscripciones.

### 4. ¡Destapa tu regalo!
Al entrar, cada jugador ve una caja de regalo cerrada. Al tocarla se abre y aparece:
- El nombre de la persona a quien le regalas.
- Sus 3 pistas.
- El presupuesto y la cuenta regresiva hasta el día del intercambio.

### 5. Buzón secreto
- Cada jugador tiene dos conversaciones:
  - **Con mi regalado**: le escribes como tu nombre secreto (él no sabe quién eres).
  - **Con mi Santa**: le preguntas cosas a tu Santa (tú tampoco sabes quién es).
- Ideal para pistas, adivinanzas o preguntar la talla sin romper el secreto.
- Cuando tengas el regalo, marca **"¡Regalo listo!"**. El administrador solo ve
  el porcentaje de regalos listos de la tienda, nunca quién le regala a quién.

## Reglas de anonimato
- **Nadie** ve las asignaciones: ni el administrador, ni el mega usuario.
  La interfaz no tiene ninguna pantalla que las muestre.
- Cada persona solo conoce a quién le regala.
- El nombre secreto solo aparece en el buzón.
- La gran revelación ocurre en persona, el día del intercambio.

## Casos especiales
- **Alguien se va antes del sorteo**: el administrador lo puede quitar.
- **Alguien se va después del sorteo**: el administrador puede **rehacer el sorteo**
  (se borran asignaciones y mensajes, todos vuelven a destapar su regalo).

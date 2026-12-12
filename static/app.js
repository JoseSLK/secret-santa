// Santa Secreto: mejoras progresivas. Todo funciona sin este archivo;
// aquí solo se añade lo que CSS no puede hacer. Sin librerías ni eval.
(function () {
  "use strict";
  var root = document.documentElement;
  var reduced = window.matchMedia("(prefers-reduced-motion: reduce)");
  root.classList.add("js");

  // Ahorro de datos o red lenta: sin nieve animada.
  var conn = navigator.connection;
  if (conn && (conn.saveData || /(^|-)2g$/.test(conn.effectiveType || ""))) root.classList.add("no-snow");

  document.addEventListener("DOMContentLoaded", function () {
    initSplash();
    initCustomPower();
    initReveal();
    var auth = document.querySelector(".auth");
    if (!auth) return;
    initBlink(auth);
    initTabs(auth);
    initForm(auth);
  });

  // ---------- Splash: click o tecla para saltarlo ----------
  function initSplash() {
    var splash = document.querySelector(".splash");
    if (!splash) return;
    function skip() {
      splash.classList.add("is-done");
      document.removeEventListener("keydown", skip);
    }
    if (reduced.matches) return skip();
    splash.addEventListener("click", skip);
    document.addEventListener("keydown", skip);
    splash.addEventListener("animationend", function (e) { if (e.animationName === "splash-out") skip(); });
  }

  // ---------- Personaje: escribir el superpoder marca la opción "Escribir el mío" ----------
  function initCustomPower() {
    var input = document.getElementById("power-custom");
    var radio = document.getElementById("power-custom-radio");
    if (!input || !radio) return;
    input.addEventListener("input", function () { if (input.value.trim()) radio.checked = true; });
    radio.addEventListener("change", function () { if (radio.checked) input.focus(); });
  }

  // ---------- Mi regalo: destapar sin recargar (la marca queda guardada en el servidor) ----------
  function initReveal() {
    var form = document.querySelector("form[data-reveal]");
    if (!form) return;
    var card = form.closest(".gift");
    var reveal = card.querySelector(".reveal");
    form.addEventListener("submit", function (e) {
      e.preventDefault();
      form.querySelector("button").disabled = true;
      fetch(form.action, { method: "POST", credentials: "same-origin" })
        .then(function (res) {
          if (!res.ok) throw new Error(res.status);
          card.classList.add("is-opening");
          setTimeout(function () {
            form.remove();
            reveal.hidden = false;
            card.classList.add("is-open");
            reveal.querySelector(".name").focus({ preventScroll: true });
          }, reduced.matches ? 0 : 550);
        })
        .catch(function () { form.submit(); }); // sin red/inesperado: envío clásico
    });
  }

  // ---------- Parpadeo del gato: intervalo aleatorio de 3 a 5 s ----------
  function initBlink(auth) {
    var cat = auth.querySelector(".cat");
    if (!cat) return;
    (function loop() {
      setTimeout(function () {
        if (!reduced.matches && !document.hidden) {
          cat.classList.add("blink");
          setTimeout(function () { cat.classList.remove("blink"); }, 120);
        }
        loop();
      }, 3000 + Math.random() * 2000);
    })();
  }

  // ---------- Tabs: flechas izquierda/derecha entre "Entrar" y "Crear cuenta" ----------
  function initTabs(auth) {
    var tabs = Array.prototype.slice.call(auth.querySelectorAll('[role="tab"]'));
    tabs.forEach(function (tab, i) {
      tab.addEventListener("keydown", function (e) {
        var d = e.key === "ArrowRight" ? 1 : e.key === "ArrowLeft" ? -1 : 0;
        if (!d) return;
        e.preventDefault();
        tabs[(i + d + tabs.length) % tabs.length].focus();
      });
    });
  }

  // ---------- Formulario: mostrar/ocultar, fuerza, errores inline, envío ----------
  function initForm(auth) {
    var form = auth.querySelector("form[data-auth]");
    if (!form) return;
    form.noValidate = true; // reemplazamos los globos nativos por errores inline

    form.querySelectorAll('input[type="password"]').forEach(addRevealButton);
    var strengthInput = form.querySelector("[data-strength]");
    if (strengthInput) addStrengthMeter(strengthInput);

    form.querySelectorAll("input").forEach(function (input) {
      input.addEventListener("input", function () {
        if (input.getAttribute("aria-invalid") === "true" && validate(input)) setError(input, "");
      });
      input.addEventListener("blur", function () {
        if (input.value && input.getAttribute("aria-invalid") !== "true") validate(input, true);
      });
    });

    form.addEventListener("submit", function (e) {
      var invalid = Array.prototype.filter.call(form.querySelectorAll("input"), function (i) { return !validate(i, true); });
      if (invalid.length) {
        e.preventDefault();
        invalid[0].focus();
        shake(auth);
        return;
      }
      e.preventDefault();
      submit(auth, form);
    });
  }

  // Devuelve true si el campo es válido; con show=true pinta el error.
  function validate(input, show) {
    var msg = "";
    var v = input.validity;
    if (v.valueMissing) msg = input.dataset.errRequired;
    else if (v.patternMismatch) msg = input.dataset.errPattern;
    else if (v.tooShort || (input.minLength > 0 && input.value.length < input.minLength)) msg = input.dataset.errShort;
    else if (!v.valid) msg = input.validationMessage;
    if (show) setError(input, msg || "");
    return !msg;
  }

  function setError(input, msg) {
    var id = (input.getAttribute("aria-describedby") || "").split(" ").filter(function (x) { return x.indexOf("err-") === 0; })[0];
    var box = id && document.getElementById(id);
    if (msg) input.setAttribute("aria-invalid", "true"); else input.removeAttribute("aria-invalid");
    if (!box) return;
    box.querySelector("span").textContent = msg;
    box.hidden = !msg;
  }

  function addRevealButton(input) {
    var btn = document.createElement("button");
    btn.type = "button";
    btn.className = "reveal-pass";
    btn.setAttribute("aria-controls", input.id);
    btn.setAttribute("aria-pressed", "false");
    btn.textContent = "Mostrar";
    btn.setAttribute("aria-label", "Mostrar contraseña");
    btn.addEventListener("mousedown", function (e) { e.preventDefault(); }); // no robar el foco al campo
    btn.addEventListener("click", function () {
      var show = input.type === "password";
      input.type = show ? "text" : "password";
      btn.textContent = show ? "Ocultar" : "Mostrar";
      btn.setAttribute("aria-label", show ? "Ocultar contraseña" : "Mostrar contraseña");
      btn.setAttribute("aria-pressed", String(show));
    });
    input.parentNode.appendChild(btn);
  }

  function addStrengthMeter(input) {
    var meter = document.createElement("p");
    meter.className = "strength";
    meter.id = input.id + "-strength";
    meter.setAttribute("aria-live", "polite");
    meter.innerHTML = '<span class="bars" aria-hidden="true"><span></span><span></span><span></span></span><span class="label"></span>';
    input.closest(".field").appendChild(meter);
    input.setAttribute("aria-describedby", input.getAttribute("aria-describedby") + " " + meter.id);
    var labels = ["", "Débil", "Aceptable", "Fuerte"];
    input.addEventListener("input", function () {
      var p = input.value, level = 0;
      if (p) {
        var kinds = [/[a-záéíóúñ]/, /[A-ZÁÉÍÓÚÑ]/, /\d/, /[^\wáéíóúñÁÉÍÓÚÑ]/].filter(function (r) { return r.test(p); }).length;
        level = p.length < 8 ? 1 : (p.length >= 12 && kinds >= 3) ? 3 : (p.length >= 10 || kinds >= 3) ? 2 : 1;
      }
      meter.dataset.level = level;
      meter.querySelector(".label").textContent = p.length && p.length < 8 ? "Muy corta" : labels[level];
    });
  }

  function shake(auth) {
    if (reduced.matches) return;
    var el = auth.querySelector(".cat-shake");
    auth.classList.remove("has-error");
    el.classList.remove("shake");
    void el.offsetWidth; // reinicia la animación
    el.classList.add("shake");
  }

  // Envío con fetch: si el servidor redirige (éxito) animamos la salida y
  // navegamos; si responde con errores, mostramos su banner sin recargar.
  function submit(auth, form) {
    var btn = form.querySelector("button[data-loading]");
    var label = btn.querySelector(".btn-label");
    var original = label.textContent;
    btn.disabled = true;
    btn.classList.add("is-loading");
    btn.setAttribute("aria-busy", "true");
    label.textContent = btn.dataset.loading;
    auth.classList.add("is-loading");

    function reset() {
      btn.disabled = false;
      btn.classList.remove("is-loading");
      btn.removeAttribute("aria-busy");
      label.textContent = original;
      auth.classList.remove("is-loading");
    }

    fetch(form.action, { method: "POST", body: new URLSearchParams(new FormData(form)), credentials: "same-origin" })
      .then(function (res) {
        if (res.ok && res.redirected) return leave(auth, res.url);
        return res.text().then(function (html) {
          var doc = new DOMParser().parseFromString(html, "text/html");
          var banner = doc.querySelector(".auth-banner");
          if (!banner || !banner.children.length) throw new Error("respuesta inesperada");
          reset();
          auth.querySelector(".auth-banner").innerHTML = banner.innerHTML;
          var pass = form.querySelector('input[name="password"]');
          pass.value = "";
          pass.dispatchEvent(new Event("input")); // actualiza el medidor de fuerza
          var user = form.querySelector('input[name="username"]');
          if (form.getAttribute("action") === "/login") {
            // usuario o contraseña no coinciden: ambos campos quedan marcados
            user.setAttribute("aria-invalid", "true");
            pass.setAttribute("aria-invalid", "true");
          }
          user.focus(); // con la contraseña enfocada el gato cerraría los ojos
          shake(auth);
        });
      })
      .catch(function () { form.submit(); }); // sin red/inesperado: envío clásico
  }

  // Con movimiento reducido el CSS deja solo un fade de 200ms.
  function leave(auth, url) {
    auth.classList.add("is-leaving");
    setTimeout(function () { window.location.assign(url); }, reduced.matches ? 200 : 600);
  }
})();

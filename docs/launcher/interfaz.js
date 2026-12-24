// Interfaz común de la app y de la web. `motor` es distinto en cada una.
"use strict";
const $ = id => document.getElementById(id);
const crea = (tipo, datos = {}, ...hijos) => {
  const e = document.createElement(tipo);
  for (const [k, v] of Object.entries(datos)) k in e ? e[k] = v : e.setAttribute(k, v);
  e.append(...hijos.filter(h => h != null));
  return e;
};
const dibujo = (id, clase) => {
  const s = document.createElementNS("http://www.w3.org/2000/svg", "svg"), u = document.createElementNS(s.namespaceURI, "use");
  u.setAttribute("href", "#" + id); s.append(u); s.setAttribute("aria-hidden", "true");
  if (clase) s.setAttribute("class", clase);
  return s;
};
const boton = (texto, clase, alPulsar) => crea("button", {type: "button", className: clase, onclick: alPulsar}, texto);
const rojo = (texto, alPulsar) => { const b = boton("", "rojo", alPulsar); b.append(dibujo("estrella"), texto, dibujo("estrella")); return b; };
const ROMANO = ["", "I", "II", "III", "IV", "V", "VI"];

let vista = null, foto = "", enCuadro = "", ajeno = false;

const TEXTOS = {
  "japones": ["En japonés", "Cierra Vita3K y pulsa el botón. Tu original se guarda al lado."],
  "castellano": ["En castellano", "Todo listo. Abre Vita3K y a jugar."],
  "anterior": ["Hay una versión nueva", "Puedes actualizar sin perder nada."],
  "a-medias": ["Instalación a medias", "Pulsa el botón y la termino."],
  "desconocido": ["Con otro parche", "Pulsa el botón y busco tu original japonés."],
  "sin-parche": ["Sin traducir todavía", "Cuando salga, aparecerá aquí solo."],
  "archivo": ["Hay traducción", "Elige el ZIP del juego o sus archivos .cpk japoneses."],
  "falta": ["No lo encuentro", "Elige la carpeta de Vita3K."],
};

function tarjeta(j) {
  const [titulo, texto] = j.estado === "falta" && vista.buscando ? ["Buscando…", "Miro los sitios donde suele estar Vita3K."] : TEXTOS[j.estado];
  const instala = ["japones", "anterior", "a-medias", "desconocido", "archivo"].includes(j.estado);
  const vuelve = ["castellano", "anterior", "a-medias", "desconocido"].includes(j.estado) && j.originales;
  const li = crea("li", {className: "juego" + (j.estado === "sin-parche" ? " nada" : j.estado === "castellano" ? " pone" : "")},
    ...["e1", "e2", "e3", "e4"].map(c => dibujo("esquina", "e " + c)),
    crea("p", {className: "numero"}, "Juego " + (ROMANO[j.numero] || j.numero)),
    crea("h3", {className: "inicial"}, j.nombre),
    crea("p", {className: "sub"}, [j.subtitulo, j.version].filter(Boolean).join(" · ")),
    crea("p", {className: "estado"}, crea("b", {}, titulo), texto));
  if (j.rutas.length > 1 && j.estado !== "sin-parche")
    li.append(crea("select", {ariaLabel: "Carpeta de " + j.nombre, onchange: e => motor.carpeta(e.target.value)},
      ...j.rutas.map(r => crea("option", {value: r, selected: r === j.ruta}, r))));
  const suyo = b => { b.dataset.id = j.id + b.textContent; b.disabled = !!vista.trabajo; return b; };
  if (instala) {
    const b = suyo(rojo(j.estado === "anterior" ? "Actualizar" : j.estado === "a-medias" ? "Terminar" : j.estado === "archivo" ? "Elegir archivo" : "Instalar", () => hacer(j, "instalar")));
    b.ariaLabel = b.textContent + " " + j.nombre;
    li.append(b);
  }
  if (vuelve) {
    const b = suyo(boton("Volver al japonés", instala ? "enlace" : "claro", () => hacer(j, "restaurar")));
    b.ariaLabel = "Volver al japonés en " + j.nombre;
    li.append(b);
  }
  return li;
}

function pinta(v) {
  const primera = !vista, t = v.trabajo;
  vista = v;
  // Al recargar la página se retoma el progreso; si no, un aviso atrasado no reabre el cuadro.
  if (t && primera) { ajeno = true; progreso(t); }
  else if (t && enCuadro === "trabajo") progreso(t);
  else if (!t && ajeno) { ajeno = false; if (enCuadro === "trabajo") cierra(); }
  const n = JSON.stringify([v.juegos, v.buscando, v.nota, !!t]);
  if (n === foto) return;
  foto = n;
  const foco = document.activeElement?.dataset?.id;
  $("juegos").replaceChildren(...v.juegos.map(tarjeta));
  if (foco) document.querySelector(`[data-id="${CSS.escape(foco)}"]`)?.focus();
  const hay = v.juegos.filter(j => j.ruta).length;
  $("resumen").textContent = hay ? (hay === 1 ? "He encontrado 1 juego." : `He encontrado ${hay} juegos.`)
    : v.buscando ? "Buscando tus juegos…" : v.modo === "web" ? "Elige tu juego:" : "No he encontrado Vita3K. Elige tú la carpeta.";
  $("nota").hidden = !v.nota;
  $("nota").textContent = v.nota || "";
}

// ---- cuadros ----------------------------------------------------------------

function cuadro(que, titulo, cuerpo, ...botones) {
  enCuadro = que;
  $("titulo").textContent = titulo;
  $("cuerpo").replaceChildren(...[cuerpo].flat());
  $("botones").replaceChildren(...botones);
  if (!$("cuadro").open) $("cuadro").showModal();
}
const cierra = () => { enCuadro = ""; $("cuadro").close(); };
$("cuadro").addEventListener("cancel", e => { if (enCuadro === "trabajo" || enCuadro === "fin") e.preventDefault(); else enCuadro = ""; });

function progreso(t) {
  if (enCuadro === "trabajo") {
    $("paso").textContent = t.paso + "…";
    $("cifra").textContent = t.pct + " %";
    $("avance").value = t.pct;
    return;
  }
  const j = vista.juegos.find(x => x.id === t.id);
  cuadro("trabajo", (t.accion === "restaurar" ? "Volviendo al japonés" : t.accion === "descargar" ? "Preparando" : "Instalando") + (j ? ": " + j.nombre : ""),
    [crea("p", {id: "paso", role: "status"}, t.paso + "…"), crea("progress", {id: "avance", max: 100, value: t.pct, ariaLabel: "Progreso"}), crea("p", {id: "cifra"}, t.pct + " %")],
    boton("Cancelar", "claro", e => { e.target.disabled = true; motor.cancelar(); }));
}

async function hacer(j, accion, admin, original) {
  progreso({id: j.id, accion, paso: "Preparando", pct: 0});
  let r;
  try { r = await (original ? motor.original(j.id, original) : motor.hacer(j.id, accion, admin)); }
  catch { r = {texto: "El launcher se ha cerrado. Ábrelo otra vez: si algo quedó a medias, lo arregla solo."}; }
  if (r.bien) {
    cuadro("", accion === "restaurar" ? "Vuelve a estar en japonés" : "¡Listo, en castellano!",
      r.texto || (accion === "restaurar" ? "He dejado tu archivo original en su sitio. Tus partidas siguen ahí." : "Abre Vita3K y a jugar. Tus partidas siguen ahí. Desde aquí puedes volver al japonés cuando quieras."),
      rojo("Vale", cierra));
    return;
  }
  const b = [];
  if (r.admin) b.push(rojo("Dar permiso y seguir", () => hacer(j, accion, true)));
  else if (/original/.test(r.texto) && !/descartado/.test(r.texto)) b.push(rojo("Elegir el original", () => elegir(j)));
  cuadro("", r.admin ? "Hace falta un permiso" : /^Cancelado/.test(r.texto) ? "Cancelado" : "No he podido seguir", r.texto, ...b, boton("Cerrar", "claro", cierra));
}

// Elegir una carpeta (o el archivo original de un juego, si se pasa j).
async function elegir(j) {
  if (motor.elegir) return motor.elegir(j, hacer, cuadro, cierra);
  const campo = crea("input", {type: "text", ariaLabel: "Dirección de la carpeta", spellcheck: false});
  const lista = crea("ul", {className: "lista"});
  const aviso = crea("p", {role: "status"});
  let turno = 0;
  const ve = async dir => {
    const mio = ++turno, l = await motor.listar(dir, j?.id);
    if (mio !== turno) return;
    aviso.textContent = l.texto || "";
    if (l.texto) return;
    campo.value = l.dir;
    const une = n => l.dir.replace(/[\\/]$/, "") + (l.dir.includes("\\") ? "\\" : "/") + n;
    const fila = (t, f, c = "") => crea("li", {}, boton(t, c, f));
    lista.replaceChildren(...[
      ...(l.archivos || []).map(n => fila("Usar " + n, () => hacer(j, "instalar", false, une(n)), "bueno")),
      l.padre && fila("↑ Carpeta de arriba", () => ve(l.padre)),
      ...l.sitios.filter(s => s !== l.dir && !l.dir.startsWith(s)).map(s => fila("⌂ " + s, () => ve(s))),
      ...(l.carpetas || []).map(n => fila(n, () => ve(une(n)))),
    ].filter(Boolean));
    lista.scrollTop = 0;
  };
  campo.onkeydown = e => { if (e.key === "Enter") ve(campo.value.trim()); };
  const usar = rojo("Usar esta carpeta", async () => {
    const r = await motor.carpeta(campo.value.trim());
    r.bien ? cierra() : aviso.textContent = r.texto;
  });
  cuadro("elegir", j ? "Busca el original japonés" : "Elige la carpeta de Vita3K",
    [crea("p", {}, j ? "Entra en la carpeta donde lo guardaste. Los archivos que pueden valer salen en rojo." : "Vale la carpeta de Vita3K o la que tiene dentro «ux0»."),
      crea("div", {className: "sitio"}, campo, boton("Ir", "claro", () => ve(campo.value.trim()))), lista, aviso],
    ...(j ? [] : [usar]), boton("Cancelar", "claro", cierra));
  ve("");
}

$("elegir").onclick = () => elegir();
motor.escucha(pinta, () => cuadro("fin", "El launcher se ha cerrado", "Cierra esta ventana. Para seguir, vuelve a abrir el launcher."));

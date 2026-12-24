// Conexión de la página con el programa que se está ejecutando en este equipo.
"use strict";
const motor = (() => {
  const pide = async (ruta, datos) => {
    const r = await fetch(ruta + "?" + new URLSearchParams(datos), {method: "POST", headers: {"X-DL": "1"}});
    if (!r.ok) throw new Error(r.status);
    return r.json();
  };
  return {
    escucha(cambio, perdido) {
      const e = new EventSource("eventos");
      let fallo;
      e.onmessage = m => { clearTimeout(fallo); fallo = 0; cambio(JSON.parse(m.data)); };
      e.onerror = () => { fallo ||= setTimeout(perdido, 4000); };
    },
    hacer: (id, accion, admin) => pide("hacer", {id, accion, admin: admin ? "1" : ""}),
    cancelar: () => pide("cancelar", {}),
    listar: (dir, id) => pide("listar", {dir, id: id || ""}),
    carpeta: dir => pide("carpeta", {dir}),
    original: (id, dir) => pide("original", {id, dir}),
  };
})();

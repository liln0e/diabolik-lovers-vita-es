// Versión web: todo ocurre en el navegador. Los archivos del juego no se suben a ningún sitio.
"use strict";
const motor = (() => {
  const puede = "showDirectoryPicker" in window;
  const android = /Android/.test(navigator.userAgent);
  const NOTA = android
    ? "En Android, elige el ZIP de tu copia descifrada del juego. Te doy otro ZIP en castellano, y ese lo instalas en Vita3K con + → Archive (ZIP/VPK). Todo se hace en tu móvil, no se sube nada."
    : "Todo se hace en tu equipo, no se sube nada. En el ordenador va mejor la app: encuentra el juego sola." + (puede ? " Aquí, cierra Vita3K y elige su carpeta. Si el navegador no te deja, usa la app." : "");
  let cat, cambio = () => {}, trabajo = null, obrero = null, elegidos = {};
  const dirs = {};

  const datos = async () => {
    const juegos = [];
    for (const j of cat.juegos) {
      const v = {id: j.id, numero: j.numero, nombre: j.nombre, subtitulo: j.subtitulo || "", version: j.version || "", ruta: dirs[j.id] ? "sí" : "", rutas: [], originales: false, estado: "falta"};
      if (!j.archivos?.length) v.estado = "sin-parche";
      else if (dirs[j.id]) Object.assign(v, await mira(j, dirs[j.id]));
      else v.estado = "archivo";
      juegos.push(v);
    }
    return {modo: "web", buscando: false, nota: NOTA, juegos, trabajo};
  };
  const pinta = async () => cambio(await datos());

  async function mira(j, dir) {
    const tam = async n => { try { return (await (await dir.getFileHandle(n)).getFile()).size; } catch { return -1; } };
    const l = [];
    let originales = true;
    for (const a of j.archivos) {
      const t = await tam(a.nombre);
      const e = t < 0 ? "falta" : t === a.original.bytes ? "japones" : t === a.resultado.bytes ? "castellano" : (a.anteriores || []).some(x => x.bytes === t) ? "anterior" : "desconocido";
      l.push(e);
      if (e !== "japones" && await tam(a.nombre + ".japones") !== a.original.bytes) originales = false;
    }
    const n = e => l.filter(x => x === e).length;
    const estado = n("desconocido") ? "desconocido" : n("falta") ? "falta" : n("japones") === l.length ? "japones" : n("castellano") === l.length ? "castellano" : n("anterior") && !n("japones") ? "anterior" : "a-medias";
    return {estado, originales};
  }

  // Acepta la carpeta de datos de Vita3K, ux0, app, la del juego o data.
  async function busca(raiz) {
    const entra = async (d, ruta) => { try { for (const n of ruta) d = await d.getDirectoryHandle(n); return d; } catch { return null; } };
    const res = {};
    for (const j of cat.juegos) {
      const rutas = [["ux0", "app", j.id, "data"], ["app", j.id, "data"], [j.id, "data"], ["fs", "ux0", "app", j.id, "data"], ["portable", "fs", "ux0", "app", j.id, "data"], ["vita", "ux0", "app", j.id, "data"], ["files", "vita", "ux0", "app", j.id, "data"], ["Vita3K", "ux0", "app", j.id, "data"]];
      if (raiz.name === j.id) rutas.push(["data"]);
      for (const r of rutas) { const d = await entra(raiz, r); if (d) { res[j.id] = d; break; } }
    }
    return res;
  }

  function encarga(datosObrero, id) {
    return new Promise(resuelve => {
      obrero = new Worker("obrero.js");
      const fin = r => { obrero?.terminate(); obrero = trabajo = null; pinta().then(() => resuelve(r)); };
      obrero.onerror = () => fin({texto: "El navegador se ha quedado sin memoria o ha cerrado el proceso. El juego sigue como estaba. Prueba con la app."});
      obrero.onmessage = async ({data}) => {
        if (!data.fin) { trabajo = {id, accion: datosObrero.accion, paso: data.paso, pct: data.pct}; cambio({...ultima, trabajo}); return; }
        if (data.salen) for (const s of data.salen) {
          const u = URL.createObjectURL(s.archivo);
          Object.assign(document.createElement("a"), {href: u, download: s.nombre}).click();
          await new Promise(r => setTimeout(r, 1500));
        }
        if (data.fin.tipo) console.warn(data.fin.tipo);
        fin(data.salen ? {bien: true, texto: `${data.salen[0].nombre.endsWith(".zip") ? "Se está descargando el ZIP. Cuando acabe, en Vita3K pulsa + → Archive (ZIP/VPK) y elígelo. Si ya tienes el juego instalado, copia antes tus partidas." : "Se está descargando el archivo. Cuando acabe, guarda el original de la carpeta «data» del juego con otro nombre y pon este en su sitio."}`} : data.fin);
      };
      obrero.postMessage(datosObrero);
    });
  }
  let ultima;

  const pideArchivos = () => new Promise(r => {
    const i = Object.assign(document.createElement("input"), {type: "file", multiple: true});
    if (android) i.accept = "application/zip,application/octet-stream,.zip,.cpk"; // sin esto, Chrome pide la cámara
    i.onchange = () => r([...i.files]); i.oncancel = () => r([]);
    i.click();
  });

  const hazlo = async (id, accion) => {
    const juego = cat.juegos.find(j => j.id === id);
    if (!dirs[id]) {
      const l = await pideArchivos();
      if (!l.length) return {texto: "Cancelado. No he cambiado nada."};
      return encarga({accion: "descargar", juego, elegidos: l}, id);
    }
    const dir = dirs[id];
    if (await dir.requestPermission({mode: "readwrite"}) !== "granted") return {texto: "Sin ese permiso no puedo escribir en la carpeta. El juego sigue como estaba."};
    return encarga({accion, juego, dir, elegidos: elegidos[id]}, id);
  };

  return {
    async escucha(f) {
      cambio = v => { ultima = v; f(v); };
      cat = await (await fetch("catalogo.json")).json();
      cat.juegos = cat.juegos.filter(j => j.plataforma === "vita3k");
      document.getElementById("elegir").hidden = !puede || android;
      pinta();
      addEventListener("beforeunload", e => { if (trabajo) e.preventDefault(); });
    },
    hacer: hazlo,
    cancelar: () => obrero?.postMessage({accion: "cancelar"}),
    async elegir(j, hacer, cuadro, cierra) {
      if (j) {
        const l = await pideArchivos();
        if (l.length) { elegidos[j.id] = l; hacer(j, "instalar"); }
        return;
      }
      let d;
      try { d = await showDirectoryPicker({mode: "readwrite", id: "vita3k"}); } catch { return; }
      const r = await busca(d);
      Object.assign(dirs, r);
      if (Object.keys(r).length) return pinta();
      const b = Object.assign(document.createElement("button"), {type: "button", className: "claro", textContent: "Cerrar", onclick: cierra});
      cuadro("", "Ahí no hay ningún juego", "Elige la carpeta de datos de Vita3K, la que tiene dentro «ux0».", b);
    },
  };
})();

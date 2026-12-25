"""Hace docs/capturas/launcher.png con la interfaz de verdad y el catálogo actual: los juegos con parche salen listos para instalar.
Uso, desde launcher/: python pruebas/foto.py [canal del navegador, p. ej. chrome]"""
import json, pathlib, sys
from playwright.sync_api import sync_playwright
W = pathlib.Path(__file__).resolve().parents[1] / "web"
juegos = []
for j in json.loads((W / "catalogo.json").read_text("utf-8"))["juegos"]:
    r = "ux0/app/" + j["id"] if j.get("archivos") else ""
    juegos.append({"id": j["id"], "numero": j["numero"], "nombre": j["nombre"], "subtitulo": j.get("subtitulo", ""), "version": j.get("version", ""),
                   "estado": "japones" if r else "sin-parche", "originales": False, "ruta": r, "rutas": [r] if r else []})
V = json.dumps({"modo": "app", "sistema": "windows", "buscando": False, "juegos": juegos, "trabajo": None}, ensure_ascii=False)
def sirve(r):
    n = r.request.url.rsplit("/", 1)[1] or "index.html"
    if n == "eventos": return r.fulfill(content_type="text/event-stream", body=f"data: {V}\n\n")
    r.fulfill(path=W / {"motor.js": "motor-app.js"}.get(n, n))
with sync_playwright() as p:
    b = p.chromium.launch(channel=sys.argv[1] if len(sys.argv) > 1 else None)
    g = b.new_page(viewport={"width": 1120, "height": 760}, device_scale_factor=1.5)
    g.route("**/*", sirve); g.goto("http://launcher.test/"); g.wait_for_selector(".juego")
    g.screenshot(path=W.parents[1] / "docs/capturas/launcher.png"); b.close()
print("Con parche:", ", ".join(j["nombre"] for j in juegos if j["ruta"]))

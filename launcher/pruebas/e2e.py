"""Prueba el launcher de principio a fin en un navegador sin ventana.
Uso: python e2e.py <carpeta de preparar.sh> <launcher> [puerto] [canal] [carpeta de fotos]"""
import http.server, threading, sys, subprocess, pathlib, hashlib, time, functools, urllib.request, urllib.error
from playwright.sync_api import sync_playwright, expect
D = pathlib.Path(sys.argv[1]).resolve(); exe = pathlib.Path(sys.argv[2]).resolve()
puerto = int(sys.argv[3]) if len(sys.argv) > 3 else 9123
canal = sys.argv[4] if len(sys.argv) > 4 and sys.argv[4] != "-" else None
fotos = pathlib.Path(sys.argv[5]) if len(sys.argv) > 5 else None
class H(http.server.SimpleHTTPRequestHandler):
    def log_message(self, *a): pass
srv = http.server.ThreadingHTTPServer(("127.0.0.1", puerto), functools.partial(H, directory=str(D / "web")))
threading.Thread(target=srv.serve_forever, daemon=True).start()
datos = D / "Vita3K datos"
def igual(j, a, v):
    x = datos / "ux0/app" / j / "data" / a
    assert hashlib.sha256(x.read_bytes()).digest() == hashlib.sha256((D / "esperado" / f"{j}{a}.{v}").read_bytes()).digest(), (j, a, v)
JUEGOS = {f"PCSG9990{i}": ["GAME.cpk"] for i in range(1, 5)} | {"PCSG99905": ["GAME.cpk", "STORY.cpk", "SYSTEM.cpk"], "PCSG99906": ["STORY.cpk", "SYSTEM.cpk"]}
NOMBRES = ["Haunted Dark Bridal", "More, Blood", "Vandead Carnival", "Dark Fate", "Lunatic Parade", "Lost Eden"]
p = subprocess.Popen([str(exe), "-sin-navegador"], stdout=subprocess.PIPE, text=True)
try:
    url = p.stdout.readline().strip(); assert url.startswith("http://127.0.0.1:"), url
    raiz = url.rsplit("/", 2)[0]
    for u, m, h in [(raiz + "/", "GET", {}), (raiz + "/otra/eventos", "GET", {}), (url + "cancelar", "POST", {}), (url, "GET", {"Host": "malo.example"})]:
        try: urllib.request.urlopen(urllib.request.Request(u, method=m, headers=h)); raise SystemExit("deja pasar " + u)
        except urllib.error.HTTPError as e: assert e.code == 403
    with sync_playwright() as w:
        b = w.chromium.launch(channel=canal); g = b.new_page(viewport={"width": 1120, "height": 860})
        fallos = []; g.on("pageerror", lambda e: fallos.append(str(e))); g.on("console", lambda m: m.type == "error" and fallos.append(m.text))
        g.goto(url); g.wait_for_timeout(1000); print(fallos) if fallos else None; expect(g.locator(".juego")).to_have_count(6)
        g.click("#elegir"); g.wait_for_selector(".lista li"); g.fill(".sitio input", str(D)); g.press(".sitio input", "Enter")
        g.get_by_role("button", name="Vita3K datos").wait_for()
        if fotos: g.screenshot(path=fotos / "elegir.png")
        g.get_by_role("button", name="Usar esta carpeta").click(); time.sleep(.5)
        assert g.locator("dialog[open]").count() == 1          # ahí no hay juegos: lo dice y no se cierra
        g.get_by_role("button", name="Vita3K datos").click(); expect(g.locator(".sitio input")).to_have_value(str(datos))
        g.get_by_role("button", name="Usar esta carpeta").click()
        expect(g.get_by_text("En japonés", exact=True)).to_have_count(6)
        if fotos: g.screenshot(path=fotos / "japones.png", full_page=True)
        for i, (j, l) in enumerate(JUEGOS.items()):
            g.get_by_role("button", name="Instalar " + NOMBRES[i]).click()
            expect(g.locator("#titulo")).to_have_text("¡Listo, en castellano!", timeout=60000)
            for a in l: igual(j, a, "es")
            if fotos and i == 0: g.screenshot(path=fotos / "listo.png")
            g.get_by_role("button", name="Vale").click()
        expect(g.get_by_text("En castellano", exact=True)).to_have_count(6)
        if fotos:
            g.screenshot(path=fotos / "castellano.png", full_page=True)
            g.set_viewport_size({"width": 390, "height": 800}); g.screenshot(path=fotos / "estrecho.png")
            assert g.evaluate("document.documentElement.scrollWidth<=innerWidth"); g.set_viewport_size({"width": 1120, "height": 860})
        # archivo roto: explica y ofrece elegir el original
        r = datos / "ux0/app/PCSG99902/data"; (r / "GAME.cpk").write_bytes(b"x"); (r / "GAME.cpk.japones").rename(D / "guardado.cpk")
        g.reload(); g.get_by_role("button", name="Instalar " + NOMBRES[1]).click()
        expect(g.locator("#titulo")).to_have_text("No he podido seguir")
        if fotos: g.screenshot(path=fotos / "error.png")
        g.get_by_role("button", name="Elegir el original").click(); g.wait_for_selector(".lista li"); g.fill(".sitio input", str(D)); g.press(".sitio input", "Enter")
        g.get_by_role("button", name="Usar guardado.cpk").click()
        expect(g.locator("#titulo")).to_have_text("¡Listo, en castellano!", timeout=60000); igual("PCSG99902", "GAME.cpk", "es")
        g.get_by_role("button", name="Vale").click()
        for i, (j, l) in enumerate(JUEGOS.items()):
            g.get_by_role("button", name="Volver al japonés en " + NOMBRES[i]).click()
            expect(g.locator("#titulo")).to_have_text("Vuelve a estar en japonés", timeout=60000)
            for a in l: igual(j, a, "jp")
            g.get_by_role("button", name="Vale").click()
        expect(g.get_by_text("En japonés", exact=True)).to_have_count(6)
        assert not fallos, fallos
        b.close()
    t = time.time(); p.wait(30); print("OK. Al cerrar la página, el launcher termina solo en %.0f s." % (time.time() - t))
finally:
    if p.poll() is None: p.kill()

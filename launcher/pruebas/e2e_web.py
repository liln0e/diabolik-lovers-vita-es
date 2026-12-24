"""Prueba la versión web sin ventana. La carpeta del juego es una carpeta interna del navegador.
Uso: python e2e_web.py <carpeta de preparar.sh> <sal/web> [navegador: chromium|firefox|webkit] [canal]"""
import zipfile, http.server, threading, sys, pathlib, functools, json, hashlib, shutil, tempfile, time
from playwright.sync_api import sync_playwright, expect
D = pathlib.Path(sys.argv[1]); W = pathlib.Path(sys.argv[2]); nav = sys.argv[3] if len(sys.argv) > 3 else "chromium"; canal = sys.argv[4] if len(sys.argv) > 4 else None
s = pathlib.Path(tempfile.mkdtemp()); 
for f in W.iterdir(): f.is_file() and shutil.copy(f, s)
shutil.copy(D / "web/catalogo.json", s); shutil.copytree(D / "web/p", s / "parches")
shutil.copytree(D / "Vita3K datos", s / "datos")
class H(http.server.SimpleHTTPRequestHandler):
    def log_message(self, *a): pass
srv = http.server.ThreadingHTTPServer(("127.0.0.1", 0), functools.partial(H, directory=str(s)))
threading.Thread(target=srv.serve_forever, daemon=True).start()
url = f"http://127.0.0.1:{srv.server_port}/index.html"
cat = json.loads((D / "web/catalogo.json").read_text("utf-8"))["juegos"]
LEE = """async([id,n])=>{let d=await navigator.storage.getDirectory();for(const x of ['ux0','app',id,'data'])d=await d.getDirectoryHandle(x);
 const f=await(await d.getFileHandle(n)).getFile();return [...new Uint8Array(await crypto.subtle.digest('SHA-256',await f.arrayBuffer()))].map(b=>b.toString(16).padStart(2,'0')).join('')}"""
with sync_playwright() as w:
    b = getattr(w, nav).launch_persistent_context(tempfile.mkdtemp(), channel=canal, viewport={"width": 1120, "height": 860}, accept_downloads=True); g = b.pages[0]
    fallos = []; g.on("pageerror", lambda e: fallos.append(str(e))); g.on("console", lambda m: m.type in ("error", "warning") and fallos.append(m.text))
    t = time.time(); g.on("console", lambda m: print(m.type, m.text)); g.on("pageerror", lambda e: print(e))
    if nav == "chromium":
        g.goto(url)
        g.evaluate("""async l=>{const r=await navigator.storage.getDirectory();for(const [id,n] of l){let d=r;for(const x of ['ux0','app',id,'data'])d=await d.getDirectoryHandle(x,{create:true});
          const w=await(await d.getFileHandle(n,{create:true})).createWritable();await(await fetch(`datos/ux0/app/${id}/data/${n}`)).body.pipeTo(w)}
          window.showDirectoryPicker=async()=>r;FileSystemHandle.prototype.requestPermission=async()=>'granted'}""", [[j["id"], a["nombre"]] for j in cat for a in j["archivos"]])
        g.click("#elegir"); expect(g.get_by_text("En japonés", exact=True)).to_have_count(6)
        for accion, fin, v in (("Instalar ", "¡Listo, en castellano!", "resultado"), ("Volver al japonés en ", "Vuelve a estar en japonés", "original")):
            for j in cat:
                g.get_by_role("button", name=accion + j["nombre"]).click()
                expect(g.locator("#titulo")).to_have_text(fin, timeout=60000)
                for a in j["archivos"]: assert g.evaluate(LEE, [j["id"], a["nombre"]]) == a[v]["sha256"], (j["id"], a["nombre"], v)
                g.get_by_role("button", name="Vale").click()
    # sin carpeta: con los .cpk sueltos, con un ZIP sin comprimir y con uno comprimido
    g.goto(url)
    for modo in ("cpk", "zip64", zipfile.ZIP_STORED, zipfile.ZIP_DEFLATED):
        for j in cat:
            base = D / "Vita3K datos/ux0/app" / j["id"]
            entran = [str(base / "data" / a["nombre"]) for a in j["archivos"]]
            if modo != "cpk":
                z = s / "juego.zip"
                zipfile.ZIP64_LIMIT = 1000 if modo == "zip64" else (1 << 31) - 1
                with zipfile.ZipFile(z, "w", 0 if modo == "zip64" else modo) as q:
                    q.writestr(j["id"] + "/sce_sys/param.sfo", "param")
                    for f in entran: q.write(f, f'{j["id"]}/data/{pathlib.Path(f).name}')
                    q.writestr(j["id"] + "/data/ñ.txt", "fin")
                entran = [str(z)]
            baja = []; g.on("download", baja.append)
            with g.expect_file_chooser() as c: g.get_by_role("button", name="Elegir archivo " + j["nombre"]).click()
            c.value.set_files(entran)
            expect(g.locator("#titulo")).to_have_text("¡Listo, en castellano!", timeout=60000)
            g.wait_for_timeout(500); g.remove_listener("download", baja.append)
            bien = {a["nombre"]: a["resultado"]["sha256"] for a in j["archivos"]}
            if modo == "cpk": sale = {x.suggested_filename: pathlib.Path(x.path()).read_bytes() for x in baja}
            else:
                assert [x.suggested_filename for x in baja] == [j["id"] + "-castellano.zip"]
                with zipfile.ZipFile(baja[0].path()) as q:
                    assert q.testzip() is None
                    sale = {n.split("/")[-1]: q.read(n) for n in q.namelist()}
                    assert sale.pop("param.sfo") == b"param" and sale.pop("ñ.txt") == b"fin"
            assert {n: hashlib.sha256(v).hexdigest() for n, v in sale.items()} == bien
            g.get_by_role("button", name="Vale").click()
    assert not fallos, fallos
    b.close(); print("OK web en", nav, "%.0f s" % (time.time() - t))
shutil.rmtree(s, ignore_errors=True)

"""Crea el ZIP del instalador, sin rutas ni fechas del PC.

Uso: python construir.py <parche.xdelta> <salida.zip>

El parche se crea sin compresión secundaria (el ZIP ya comprime) y sin rutas:
  xdelta3 -e -9 -S none -A -B 1073741824 -s GAME.cpk GAME-es.cpk parche.xdelta
"""
import hashlib, os, sys, zipfile

AQUI = os.path.dirname(os.path.abspath(__file__))
CARPETA = "DL1-castellano-instalador/"
TEXTOS = ["INSTALAR.cmd", "LEEME.txt", "archivos/instalador.ps1", "archivos/Instalador.cs", "archivos/parche.ini"]


def main():
    xdelta, salida = sys.argv[1:3]
    parche = open(xdelta, "rb").read()
    ini = open(os.path.join(AQUI, "archivos", "parche.ini"), encoding="utf-8").read()
    datos = dict(l.split("=", 1) for l in ini.splitlines() if "=" in l and not l.startswith("#"))
    if hashlib.sha256(parche).hexdigest().upper() != datos["xdelta_sha256"] or len(parche) != int(datos["xdelta_bytes"]):
        sys.exit("El parche no es el que dice parche.ini")
    with zipfile.ZipFile(salida, "w", zipfile.ZIP_DEFLATED, compresslevel=9) as z:
        def pon(nombre, contenido):
            i = zipfile.ZipInfo(CARPETA + nombre, (2026, 1, 1, 0, 0, 0))
            i.compress_type, i.create_system, i.external_attr = zipfile.ZIP_DEFLATED, 0, 0
            z.writestr(i, contenido)
        for n in TEXTOS:
            t = open(os.path.join(AQUI, n), encoding="utf-8").read().replace("\r\n", "\n").replace("\n", "\r\n")
            # El Bloc de notas y PowerShell 5.1 reconocen las tildes con el BOM.
            pon(n, t.encode("ascii") if n.endswith((".cmd", ".ps1")) else t.encode("utf-8-sig" if n.endswith((".txt", ".cs")) else "utf-8"))
        pon("archivos/parche.xdelta", parche)
    print(hashlib.sha256(open(salida, "rb").read()).hexdigest().upper(), os.path.getsize(salida))


main()

# Compila todo en sal/. La app de macOS solo se monta en un Mac.
set -e
cd "$(dirname "$0")"; [ -f entorno.sh ] && command -v cygpath >/dev/null && . ./entorno.sh
export CGO_ENABLED=0 GOFLAGS=-trimpath
F="-s -w -buildid="; mkdir -p sal/web
GOOS=js GOARCH=wasm go build -buildvcs=false -ldflags="$F" -o sal/web/motor.wasm ./wasm
cp "$(go env GOROOT)/lib/wasm/wasm_exec.js" web/{index.html,estilo.css,interfaz.js,obrero.js,catalogo.json,licencias.txt} sal/web/
cp web/motor-web.js sal/web/motor.js
app() { GOOS=$1 GOARCH=$2 go build -buildvcs=false -ldflags="$F $4" -o "sal/$3" .; }
app windows amd64 DL-castellano-Windows.exe "-H windowsgui"
app linux amd64 DL-castellano-Linux
app linux arm64 DL-castellano-Linux-arm64
if [ "$(uname)" = Darwin ]; then
  app darwin amd64 m1; app darwin arm64 m2
  A="sal/DL en castellano.app/Contents"; rm -rf "sal/DL en castellano.app"; mkdir -p "$A/MacOS" "$A/Resources"
  lipo -create sal/m1 sal/m2 -output "$A/MacOS/launcher"; rm sal/m1 sal/m2
  cp recursos/Info.plist "$A/"; cp recursos/icono.icns "$A/Resources/"
  codesign --force --sign - "sal/DL en castellano.app"
  (cd sal && ditto -c -k --norsrc --keepParent "DL en castellano.app" DL-castellano-macOS.zip)
fi

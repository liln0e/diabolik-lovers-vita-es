# Uso: bash pruebas/preparar.sh <carpeta de trabajo> [puerto]
# Deja juegos de mentira y un launcher compilado para ellos en cada sistema.
set -e
cd "$(dirname "$0")/.."; [ -f entorno.sh ] && command -v cygpath >/dev/null && . ./entorno.sh
D="$1"; P="${2:-9123}"; U="http://127.0.0.1:$P/"
rm -rf "$D/fuente" "$D/Vita3K datos" "$D/esperado" "$D/guardado.cpk"; mkdir -p "$D/fuente"
cp -r go.mod *.go nucleo vcdiff web "$D/fuente/"
go run ./pruebas/mundo "$D" "$U"
cp "$D/web/catalogo.json" "$D/fuente/web/catalogo.json"
cd "$D/fuente"
for o in ${SISTEMAS:-windows/amd64 linux/amd64 darwin/arm64}; do
  e=; [ "${o%/*}" = windows ] && e=.exe
  GOOS=${o%/*} GOARCH=${o#*/} go build -buildvcs=false -ldflags="-s -w -X main.urlCatalogo=${U}catalogo.json -X dlcastellano/nucleo.Origen=$U" -o "../launcher-${o%/*}$e" .
done

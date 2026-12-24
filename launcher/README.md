# Launcher

Pone y quita los parches de los seis juegos en Vita3K. Es el mismo programa para
Windows, Linux y macOS, y hay una versión web para Android.

- **App:** un solo archivo hecho en Go. Abre una ventana del navegador que solo habla con tu equipo, busca los juegos, descarga el parche que toque y comprueba el SHA-256 de todo. Si algo falla, el juego se queda como estaba.
- **Web:** el mismo motor en WebAssembly. Los archivos se leen y se crean en tu dispositivo, no se suben.
- **Internet:** la app mira si hay catálogo nuevo en la web del proyecto y baja los parches de las releases. Sin conexión, deja el `.xdelta` junto al launcher.

| Carpeta | Qué hay |
|---|---|
| `vcdiff/` | Lector de parches xdelta (VCDIFF, sin compresión secundaria) |
| `nucleo/` | Catálogo, búsqueda de juegos, instalar y volver al japonés |
| `wasm/`, `web/` | Versión web e interfaz común |
| `pruebas/` | Juegos de mentira y pruebas de principio a fin |

Para compilarlo hace falta Go 1.27: `bash construir.sh`. Los parches se crean con
`xdelta3 -e -9 -S none -A -B 1073741824`.

Para añadir un juego o una versión, edita `web/catalogo.json`. Cada juego dice su
plataforma; las que un launcher antiguo no conoce, las salta.

Licencia [MIT](LICENSE), solo para el launcher. La traducción y los parches siguen con
[CC BY-NC-SA 4.0](../LICENSE).

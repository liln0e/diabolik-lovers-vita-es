<p align="center">
  <img src="assets/banner.svg" alt="Diabolik Lovers: parche fan en castellano para PS Vita" width="100%">
</p>

<p align="center">
  <img src="https://img.shields.io/badge/PS_Vita-rePatch-9d4edd" alt="PS Vita con rePatch">
  <img src="https://img.shields.io/badge/Vita3K-PC_y_Android-c77dff" alt="Vita3K en PC y Android">
  <img src="https://img.shields.io/badge/idioma-espa%C3%B1ol_castellano-ff7ab6" alt="Español castellano">
  <img src="https://img.shields.io/badge/formato-xdelta-c77dff" alt="Parches xdelta">
  <img src="https://img.shields.io/badge/juego_1-texto_96,8%25_%C2%B7_UI_84%25-ff7ab6" alt="Juego 1: texto 96,8 %, UI 84 %">
  <a href="https://github.com/liln0e/diabolik-lovers-vita-es/blob/main/LICENSE"><img src="https://img.shields.io/badge/licencia-CC_BY--NC--SA_4.0-7a2a6e" alt="Licencia CC BY-NC-SA 4.0"></a>
</p>

<p align="center">
  <a href="#por-que-hago-esto">Por qué</a> ·
  <a href="#juegos">Juegos</a> ·
  <a href="#descargas">Descargas</a> ·
  <a href="#instalacion">Instalación</a> ·
  <a href="https://github.com/liln0e/diabolik-lovers-vita-es/blob/main/PROBLEMAS_CONOCIDOS.md">Problemas conocidos</a> ·
  <a href="https://github.com/liln0e/diabolik-lovers-vita-es/blob/main/CREDITS.md">Créditos</a>
</p>

Parches fan en **español castellano** para los juegos japoneses de
**Diabolik Lovers** en PS Vita, traducidos **desde el japonés** con ayuda de IA
(Claude) y revisados por mí ([créditos](https://github.com/liln0e/diabolik-lovers-vita-es/blob/main/CREDITS.md)). Se reparten como
parches **xdelta**: no llevan ningún archivo del juego, se aplican sobre tu
propia copia.

El objetivo es una traducción completa: diálogos, elecciones, menús, texto del
sistema y texturas con texto, con tildes y eñes, sin frases cortadas.

> 🧪 **Probado hasta ahora:** Vita3K en PC (Windows). **Sin probar todavía:** PS Vita con rePatch y Vita3K en Android; sus guías siguen el método habitual de cada herramienta.

<a id="por-que-hago-esto"></a>

## 💜 Por qué hago esto

Los Diabolik Lovers de PS Vita solo salieron en japonés. Hay parches de fans en
inglés para algunos, pero en castellano no había nada, y quería poder jugarlos
(y que otras personas pudieran jugarlos) en mi idioma y sin perderme nada.

Así que me puse a ello: sacar los archivos de la consola, entender cómo guarda
el juego el texto, traducirlo desde el japonés y volver a montarlo. Quería que
quedara como si el juego hubiera salido así: no solo los diálogos, también los
menús, las elecciones y las imágenes con texto, con tildes y eñes, y que cada
personaje suene como es.

Es un proyecto que hago en mi tiempo libre, entre la carrera y todo lo demás,
así que va a su ritmo. Lo pruebo todo en Vita3K y, al final, en mi propia Vita 🦇

<a id="juegos"></a>

## 🎮 Juegos

| # | Juego | Title ID | Estado |
|---|---|---|---|
| 1 | Diabolik Lovers Limited V Edition | `PCSG00272` | 🧪 Texto 96,8 % · UI 84 % · pre-release ([detalles](#progreso-juego-1)) |
| 2 | Diabolik Lovers MORE,BLOOD Limited V Edition | `PCSG00476` | 💤 Pendiente |
| 3 | Diabolik Lovers VANDEAD CARNIVAL | `PCSG00472` | 💤 Pendiente |
| 4 | Diabolik Lovers DARK FATE | `PCSG00530` | 💤 Pendiente |
| 5 | Diabolik Lovers LUNATIC PARADE | `PCSG00826` | 💤 Pendiente |
| 6 | Diabolik Lovers LOST EDEN | `PCSG00910` | 💤 Pendiente |

<a id="progreso-juego-1"></a>

### 📊 Progreso del juego 1

**Texto: 96,8 %** (25.065 de 25.887 mensajes)

- Traducidos: el prólogo, las 6 rutas, las 396 elecciones, los menús y los textos del sistema.
- Faltan 822 mensajes de escenas para adultos (452 de la ruta de Laito y 370 de la de Subaru). Esas líneas las traduzco yo y, mientras tanto, salen en japonés.
- Se cuenta por mensajes (cada bloque de texto que sale en pantalla), no por palabras.

**Interfaz: 84 %** (27 de las 32 imágenes con texto)

- Las 27 son propias y están en castellano: pantalla del nombre, títulos de capítulo, Historial, Estado, Opciones, galería, música, vídeos, Heaven, perfiles, aviso legal y avisos de «After desbloqueado».
- Las otras 5 se quedan, por ahora, como en el juego japonés: el logo, el menú del sistema, los valores de Opciones, los nombres de Elige personaje y la pantalla de Elige capítulo. Las mías no cabían o se leían mal, y las estoy rehaciendo.

**Lo que no cuenta** (ni suma ni resta):

- Las palabras que ya están en inglés en el juego japonés original (Speaker, Place, YES/NO, Save, Load…). Son parte del diseño del juego y se quedan así.
- Los títulos de las canciones: se quedan con su nombre oficial, que es como se conocen.

No prometo nada más allá del juego 1: el resto llegará si sale bien (｡•̀ᴗ-)✧

<a id="descargas"></a>

## 📦 Descargas

Cada versión está en [Releases](https://github.com/liln0e/diabolik-lovers-vita-es/releases), con el `.xdelta` y los
SHA-256 del `GAME.cpk` original y del resultado, para que compruebes que tu
copia es la correcta antes de parchear.

| Juego | Archivo original | SHA-256 del original |
|---|---|---|
| 1 | `GAME.cpk` (versión 01.00, 982.757.424 B) | `5B1158FDFB70C3A5D99EC1B77A44B235C021F031DA86432D72B6A9BEE43C009F` |

<a id="instalacion"></a>

## 🚀 Instalación

Hace falta tu propia copia del juego japonés.

La guía completa está en [docs/instalacion.md](https://github.com/liln0e/diabolik-lovers-vita-es/blob/main/docs/instalacion.md): cómo sacar
tu `GAME.cpk`, cómo aplicar el parche xdelta (en PC o en Android) y cómo
instalarlo.

* 💻📱 [Vita3K (PC y Android)](https://github.com/liln0e/diabolik-lovers-vita-es/blob/main/docs/instalacion.md#4a-instalar-en-vita3k-pc-y-android)
* 🕹️ [PS Vita con rePatch](https://github.com/liln0e/diabolik-lovers-vita-es/blob/main/docs/instalacion.md#4b-instalar-en-ps-vita-con-repatch)

## 🧩 Problemas conocidos

Lo que falla, en el juego original, en Vita3K o en el parche, está en
[PROBLEMAS_CONOCIDOS.md](https://github.com/liln0e/diabolik-lovers-vita-es/blob/main/PROBLEMAS_CONOCIDOS.md). Si encuentras algo, abre un
[issue](https://github.com/liln0e/diabolik-lovers-vita-es/issues) con el juego, la ruta, el capítulo y una captura.

## 📜 Créditos

Todos los créditos y las fuentes consultadas están en [CREDITS.md](https://github.com/liln0e/diabolik-lovers-vita-es/blob/main/CREDITS.md).

## 📄 Licencia

La traducción, las guías y las imágenes propias del parche están bajo
[CC BY-NC-SA 4.0](https://github.com/liln0e/diabolik-lovers-vita-es/blob/main/LICENSE): puedes compartirlas y adaptarlas citando la fuente,
sin uso comercial y con la misma licencia. El juego y sus recursos son de sus
titulares y no entran en esta licencia (texto japonés, gráficos, música y voces).

© 2026 Noelia Castro Rodríguez. El archivo [LICENSE](https://github.com/liln0e/diabolik-lovers-vita-es/blob/main/LICENSE) contiene el texto legal completo de la licencia, en inglés.

## 💜 Agradecimientos

Gracias a mi amigo: sin su apoyo no habría podido hacer este proyecto.

## ⚠️ Aviso

Proyecto de fans, sin ánimo de lucro y sin relación con Rejet ni con Idea
Factory. No incluye ningún archivo del juego: hace falta tu propia copia, y el
parche se aplica sobre ella.

El texto está traducido al castellano a partir del japonés original por Claude
(IA de Anthropic) y por Noelia Castro (escenas para adultos y revisión). Para saber quién habla y qué ocurre en cada escena se ha
consultado como contexto la guía de traducciones de dialovers-translations y, en
el juego 1, el parche inglés de fans.

Las personas y proyectos de [CREDITS.md](https://github.com/liln0e/diabolik-lovers-vita-es/blob/main/CREDITS.md) no han participado en este
parche ni lo respaldan.

Si eres titular de derechos o autor de alguna de las obras citadas y quieres que
se corrija o se retire algo, abre un [issue](https://github.com/liln0e/diabolik-lovers-vita-es/issues) y lo reviso.

<p align="center">
  <img src="assets/footer.svg" alt="" width="100%">
</p>

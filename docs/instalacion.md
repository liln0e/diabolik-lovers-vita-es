# 🚀 Instalación

> 🧪 Guía en preparación: el parche del juego 1 todavía está en pruebas.
> **Probado hasta ahora:** Vita3K en PC (Windows) y en un Android virtual, no en un móvil real ([detalles](#android)). En Linux, aplicar el parche, abrir el juego y cargar una partida, pero no los diálogos ([detalles](#linux)). En macOS, solo la herramienta del parche ([detalles](#macos)). **Sin probar todavía:** PS Vita con rePatch, cuya guía sigue el método habitual de la herramienta, y [iPhone](#iphone), que solo tiene emuladores no oficiales.

<a id="instalador-windows"></a>

## La forma fácil: Vita3K en Windows

**Ayuda rápida:** [pantalla negra](#pantalla-negra) · [partidas y versión de Vita3K](#partidas) · [preguntas frecuentes](#preguntas)

1. Descarga [DL1-castellano-instalador-Vita3K.zip](https://github.com/liln0e/diabolik-lovers-vita-es/releases/download/dl1-prerelease1-r2/DL1-castellano-instalador-Vita3K.zip).
2. Clic derecho en el ZIP y **Extraer todo**.
3. Cierra Vita3K y haz doble clic en `INSTALAR.cmd`.
4. Pulsa **Instalar en castellano**. Cuando ponga «¡Listo!», abre Vita3K y juega.

Necesitas Windows 10 u 11, Vita3K con el firmware y las fuentes instalados, el juego japonés ya instalado en Vita3K y 1,2 GB
libres en ese disco. Para volver atrás, abre otra vez el instalador y pulsa
**Volver al japonés**.

| Si pasa esto | Haz esto |
|---|---|
| «No encuentro el juego» | Pulsa **Elegir carpeta…** y elige la carpeta de Vita3K, o la carpeta `PCSG00272` del juego |
| «Este GAME.cpk no es el original» | Lleva otro parche, como el inglés. Si guardaste el japonés, pulsa **Elegir mi GAME.cpk original…**. Si no, [copia tus partidas](#partidas) y reinstala el juego japonés |
| Pantalla negra al abrir el juego | Mira [Pantalla negra](#pantalla-negra) |
| «Vita3K está abierto» | Ciérralo del todo, también en la bandeja del sistema, y pulsa otra vez |
| «Windows no me deja escribir» | Mueve Vita3K fuera de «Archivos de programa» |
| Se fue la luz a medias | Abre otra vez el instalador y pulsa **Instalar en castellano**: recupera el original y empieza de nuevo |

<a id="aviso-windows"></a>

**Si Windows te avisa al abrirlo.** El instalador no tiene firma digital (es de
pago), y Windows desconfía de lo que se descarga sin firma. Pulsa **Más
información** y **Ejecutar de todas formas**, o **Ejecutar**. No lleva ningún
`.exe`: es texto que puedes leer en [instalador/](https://github.com/liln0e/diabolik-lovers-vita-es/tree/main/instalador).
No se conecta a internet. Si tienes activado el Control inteligente de
aplicaciones, puede que Windows no te deje abrirlo: usa la forma manual, no lo
desactives solo por esto.

El original se guarda en la misma carpeta, con el nombre `GAME.cpk.japones`. No
lo borres si quieres poder volver al japonés.

---

## La forma manual: cualquier sistema

Hace falta tu propia copia del juego japonés. El parche es un archivo
**xdelta**: no lleva ningún archivo del juego, solo los cambios. Se aplica sobre
tu `GAME.cpk` y crea uno nuevo en castellano, que luego copias al emulador o a
la consola.

Resumen:

1. [Saca tu `GAME.cpk`](#1-saca-tu-gamecpk) (de Vita3K o de la Vita).
2. [Comprueba que es el correcto](#2-comprueba-que-es-el-correcto).
3. [Aplica el parche xdelta](#3-aplica-el-parche-xdelta) (en PC o en Android).
4. Instálalo: [Vita3K (PC y Android)](#4a-instalar-en-vita3k-pc-y-android) o [PS Vita con rePatch](#4b-instalar-en-ps-vita-con-repatch). Para iPhone y iPad hay [opciones sin probar](#iphone).

## 1. Saca tu GAME.cpk

**Vita3K (PC y Android).** Con el juego instalado en el emulador, el archivo
está dentro de la carpeta de datos de Vita3K, en:

```
ux0/app/PCSG00272/data/GAME.cpk
```

Cópialo a otra carpeta para trabajar con él (y guarda el original).

**PS Vita.** El `GAME.cpk` de la consola está cifrado, así que hay que copiarlo
descifrado con [VitaShell](https://github.com/TheOfficialFloW/VitaShell):

1. En VitaShell, entra en `ux0:app`, ponte encima de la carpeta `PCSG00272` y pulsa △ → **Open decrypted**.
2. Entra en `data`, marca `GAME.cpk` con □ y pulsa △ → **Copy**.
3. Vuelve a la raíz `ux0:` con ○ y pulsa △ → **Paste**. Espera sin dejar que la consola se suspenda.
4. Pásalo al PC (por USB o FTP desde VitaShell).

## 2. Comprueba que es el correcto

| Juego | Versión | Tamaño | SHA-256 |
|---|---|---|---|
| 1 · Haunted Dark Bridal (Limited V Edition) (`PCSG00272`) | 01.00 | 982.757.424 B | `5B1158FDFB70C3A5D99EC1B77A44B235C021F031DA86432D72B6A9BEE43C009F` |

Después de parchear, el `GAME-es.cpk` de la pre-release 1 debe dar
`E10691888054B0C65781C8F1E8540CE68E428375A2B165C96AAD2FB1E51BEAE7`.

En Windows, desde PowerShell, en la carpeta del archivo:

```powershell
Get-FileHash .\GAME.cpk -Algorithm SHA256
```

En Linux o en Android (con Termux): `sha256sum GAME.cpk`. En macOS: `shasum -a 256 GAME.cpk`.

Si el hash no coincide, el parche no se puede aplicar a esa copia.

## 3. Aplica el parche xdelta

Descarga el `.xdelta` de la [Release](https://github.com/liln0e/diabolik-lovers-vita-es/releases) del juego y aplícalo con
una de estas opciones. En todas, el **original** es tu `GAME.cpk` japonés, el
**parche** es el `.xdelta`, y el resultado llámalo `GAME-es.cpk`.

**PC (Windows, Linux o macOS), con ventana: [Delta Patcher](https://github.com/marco-calautti/DeltaPatcher/releases)**

1. Haz una copia de tu `GAME.cpk` y llámala `GAME-es.cpk`: Delta Patcher modifica el archivo que le das.
2. Abre Delta Patcher y, en *Original file*, elige `GAME-es.cpk`.
3. En *XDelta patch*, elige el `.xdelta`.
4. Pulsa *Apply patch*.

**Android: [UniPatcher](https://github.com/btimofeev/UniPatcher)** (también en F-Droid)

1. Copia el `GAME.cpk` y el `.xdelta` al móvil.
2. En UniPatcher, elige el `.xdelta` como parche y el `GAME.cpk` como archivo original.
3. Aplica el parche y guarda el resultado. Necesita algo más de 1 GB libre.

**Línea de comandos: [xdelta3](https://github.com/jmacd/xdelta)**

```
xdelta3 -d -B 1073741824 -s GAME.cpk DL1-castellano-prerelease1-GAME.xdelta GAME-es.cpk
```

En Linux, `xdelta3` está en los repositorios de tu distribución: `sudo apt install xdelta3` (Ubuntu, Mint, Debian), `sudo dnf install xdelta` (Fedora) o `sudo pacman -S xdelta3` (Arch). En macOS, con [Homebrew](https://brew.sh): `brew install xdelta`.

Al acabar, comprueba que el SHA-256 de `GAME-es.cpk` coincide con el que pone en la Release.

## 4a. Instalar en Vita3K (PC y Android)

**En PC (Windows, Linux o macOS):**

1. Cierra Vita3K del todo.
2. Guarda una copia del original: `ux0/app/PCSG00272/data/GAME.cpk` (dentro de la carpeta de datos de Vita3K).
3. Copia `GAME-es.cpk` en esa misma carpeta, con el nombre `GAME.cpk`, encima del original. Tiene que quedar un solo archivo llamado así.
4. Abre Vita3K y juega.

Para volver al japonés, copia de nuevo el original.

<a id="linux"></a>

**En Linux, qué he probado.** El parche da el archivo exacto en Ubuntu 24.04 y 26.04, Fedora 45 y Arch.
Con la AppImage de Vita3K [4437](https://github.com/Vita3K/Vita3K-builds/releases/tag/4437), el juego arranca en castellano
en los dos Ubuntu y en Fedora, y en Ubuntu también abre el menú y carga partidas. Lo probé en un entorno sin tarjeta
gráfica real: ahí los diálogos salen en negro, igual que con el juego japonés, así que esa parte sigue sin comprobar.

<a id="macos"></a>

**En macOS, qué he probado.** En un Mac con chip de Apple (macOS 26), `xdelta3` aplica bien un parche del mismo tamaño,
hecho con datos de prueba, y Vita3K 4437 se ejecuta. No he abierto el juego en un Mac ni he probado los Mac con Intel.

<a id="android"></a>

**En Android.** El archivo y la carpeta son los mismos, pero desde Android 11 el
sistema no deja copiar archivos en las carpetas de otras aplicaciones con un
explorador normal. Hay dos formas de hacerlo:

- **Con un ZIP (probado).** Si tienes el juego en un ZIP de una copia descifrada, cambia el `GAME.cpk` de dentro por el parcheado, con el mismo nombre. Después, en Vita3K: **+** → *Archive (ZIP/VPK)* → *Select archive file*. La primera vez pide permiso para acceder a los archivos.
- **Con otro explorador (sin probar por mí).** Otras personas lo han conseguido con uno que sí llega a esa carpeta, como Material Files, o con ayuda de Shizuku.

**Qué he probado.** Un Android 14 virtual en el PC, con Vita3K [4437](https://github.com/Vita3K/Vita3K-builds/releases/tag/4437):
UniPatcher da el archivo exacto y el juego funciona en castellano, con menús, primeros diálogos, guardado y carga.
Un móvil real tiene otro procesador y otra tarjeta gráfica, así que el rendimiento y los gráficos pueden cambiar.

Si lo pruebas, cuéntame en un [issue](https://github.com/liln0e/diabolik-lovers-vita-es/issues) qué móvil tienes y si ha funcionado.

<a id="iphone"></a>

**En iPhone y iPad (sin probar).** Vita3K no tiene versión oficial para iOS, pero hay emuladores de PS Vita hechos por
otras personas. No he probado ninguno, así que no sé si este juego funciona en ellos. Lo que sigue sale de sus páginas,
consultadas el 24 de diciembre de 2026: los precios y las funciones pueden cambiar.

| Emulador | Precio | Dónde se consigue | Qué hay que saber |
|---|---|---|---|
| [Hinoki](https://github.com/oledz-i/Hinoki) | Gratis | Fuera de la App Store | Código abierto y basado en Vita3K. Aplica parches xdelta en el propio móvil. Necesita JIT |
| [ZETA](https://apps.apple.com/es/app/zeta-emulador-ps2-3ds-wii-psp/id6762959682) | Gratis, con compras dentro | App Store | Varias consolas, entre ellas PS Vita |
| [Texel](https://apps.apple.com/es/app/texel-emulador-de-juegos/id6837833588) | Gratis, con versión Pro de pago | App Store | Varias consolas, entre ellas PS Vita. iOS 18 o posterior |
| [RTM-EMU](https://apps.apple.com/es/app/rtm-emu-xb360-vita-ps2-ps4/id6756944097) | Gratis, con suscripción opcional | App Store | Añadió PS Vita en diciembre de 2026 |
| [Vion](https://apps.apple.com/es/app/vion/id6770823399) | 2,99 € | App Store | Solo PS Vita. En las reseñas de la versión 1.0, muchas personas dicen que los juegos no arrancan; ya va por la 2.0 |
| [Surume](https://apps.apple.com/es/app/surume-ps4-ps3-ps2-vita-xbox/id6763616488) | 7,99 € | App Store | Varias consolas, entre ellas PS Vita. No necesita JIT |

**Hinoki, paso a paso** (según [su guía](https://oledz-i.github.io/Hinoki/guide.html)). Hace falta un iPhone o iPad con chip A12 o posterior:

1. Instálalo con AltStore o SideStore. Son aplicaciones para instalar otras que no están en la App Store, y normalmente hace falta un ordenador la primera vez.
2. Activa el JIT, un permiso que deja al emulador traducir el juego mientras se ejecuta. Sin él, los juegos no arrancan. En iOS 17.4 o posterior se activa con [StikDebug](https://github.com/StephenDev0/StikDebug).
3. Añade el firmware de PS Vita, que se descarga gratis de la web de PlayStation.
4. En *Settings* → *Patch a game file*, elige tu `GAME.cpk` japonés y el `.xdelta`.
5. Cambia el `GAME.cpk` del ZIP de tu copia descifrada por el parcheado, con el mismo nombre, e instala ese ZIP con el botón **+**.

**Con una aplicación de la App Store**, aplica antes el parche en un ordenador y añade el juego ya parcheado. Mira en cada una qué formatos admite.
Antes de pagar, lee las reseñas recientes.

Si pruebas alguna, cuéntame en un [issue](https://github.com/liln0e/diabolik-lovers-vita-es/issues) cuál, en qué iPhone y si ha funcionado.

## 4b. Instalar en PS Vita con rePatch

> 🧪 Sin probar todavía en una consola real.

Hace falta el plugin [rePatch reLoaded](https://github.com/SonicMastr/rePatch-reLoaded/releases),
que sustituye a rePatch reDux0 (ya no se actualiza). Según sus autores, funciona
hasta el firmware 3.74 y también con cartuchos. Se instala
[igual que reDux0](https://github.com/dots-tb/rePatch-reDux0/wiki/).
Con rePatch el juego original de `ux0:app` no se toca: el archivo nuevo va en
una carpeta aparte.

1. Conecta la Vita al PC con VitaShell (USB o FTP).
2. Crea la carpeta `ux0:rePatch/PCSG00272/data/` si no existe.
3. Copia `GAME-es.cpk` dentro, con el nombre `GAME.cpk`.
4. Desconecta, reinicia la consola y abre el juego.

Para volver al japonés, borra `ux0:rePatch/PCSG00272/data/GAME.cpk`.

> 💡 Antes de tocar nada en la consola, haz una copia de tus partidas.

<a id="pantalla-negra"></a>

## 🖤 Pantalla negra o no arranca

Lo primero es saber si el juego funciona **en japonés**. En Windows, pulsa
**Volver al japonés** en el instalador; a mano, vuelve a poner tu `GAME.cpk` original.

**Si en japonés funciona**, el problema está en el archivo del parche:

1. Comprueba que tu juego es el `PCSG00272`. Cada juego necesita su propio parche.
2. Mira que en la carpeta `data` haya un solo `GAME.cpk` y que su SHA-256 sea [el del resultado](#2-comprueba-que-es-el-correcto).
3. Instálalo otra vez, mejor con el [instalador](#instalador-windows).

**Si en japonés tampoco funciona**, el problema está en Vita3K o en el juego:

1. Instala los **dos** paquetes de Sony: el firmware y las fuentes ([guía oficial de Vita3K](https://vita3k.org/quickstart)). Si te sale un aviso de que faltan las fuentes, es el segundo.
2. En los ajustes gráficos de Vita3K, pon **Vulkan** y resolución **1×**, guarda y reinicia Vita3K.
3. Actualiza el controlador de la tarjeta gráfica y [Visual C++ 2015-2022 (x64)](https://learn.microsoft.com/cpp/windows/latest-supported-vc-redist).
4. [Copia tus partidas](#partidas) y reinstala el juego.
5. Si el ordenador es antiguo, prueba con OpenGL en vez de Vulkan.

**Fondos negros o naranjas, o rayas:** es el paso 2, Vulkan y 1×.

<a id="partidas"></a>

## 💾 Partidas y versión de Vita3K

- **Al guardar, ✕ acepta y ○ cancela**, al revés que en el resto del juego. Sale marcado «No»: pasa a «Yes» y pulsa ✕. Si pulsas ○, no se guarda.
- Tus partidas están en `ux0/user/00/savedata/PCSG00272`. Copia esa carpeta antes de actualizar Vita3K o reinstalar el juego.
- La versión con la que he probado el parche es la [4437](https://github.com/Vita3K/Vita3K-builds/releases/tag/4437). Con la 4583, a mí se me cerró al autoguardar; no sé si le pasa a todo el mundo. Si la tuya va bien, no hace falta que la cambies.

<a id="preguntas"></a>

## ❓ Preguntas frecuentes

**¿Qué juego es este?** *Haunted Dark Bridal (Limited V Edition)*, el primero, con el código `PCSG00272`.

**Ya tengo el parche inglés, ¿puedo poner este?** Sí, pero no encima: hace falta el
`GAME.cpk` japonés. El instalador lo busca en la carpeta del juego, aunque tenga
otro nombre, y si no lo encuentra te deja elegirlo. Si no lo guardaste,
[copia tus partidas](#partidas) y reinstala el juego japonés.

**¿Por qué tengo bloqueados los capítulos 9 y 10, o algún final?** No es un fallo:
dependen de los puntos que ganas con tus elecciones.

**¿Vale para PSP, iPhone o Switch?** Para PSP y Switch, no: es solo para la versión de PS Vita.
En iPhone hay emuladores de PS Vita no oficiales, [sin probar](#iphone). Los parcheadores web tampoco son buena idea: el archivo pesa casi 1 GB.

**¿Qué teclas uso en el PC?** Las que trae Vita3K:

| Vita | Teclado | Vita | Teclado |
|---|---|---|---|
| ✕ | X | L / R | Q / E |
| ○ | C | START | Intro |
| □ | Z | SELECT | Mayús derecha |
| △ | V | Cruceta | Flechas |

**No está aquí lo mío.** Mira los [problemas conocidos](https://github.com/liln0e/diabolik-lovers-vita-es/blob/main/PROBLEMAS_CONOCIDOS.md) o abre un [issue](https://github.com/liln0e/diabolik-lovers-vita-es/issues).

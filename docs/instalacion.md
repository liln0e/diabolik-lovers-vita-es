# 🚀 Instalación

> 🧪 Guía en preparación: los parches de los juegos 1, 2 y 3 todavía están en pruebas.
> **Probado hasta ahora:** Vita3K en PC (Windows) y en un Android virtual, no en un móvil real ([detalles](#android)). En Linux, en máquinas virtuales, hasta los primeros diálogos ([detalles](#linux)). En macOS, el launcher y el parche, pero no el juego ([detalles](#macos)). **Sin probar todavía:** PS Vita con rePatch (la guía sigue el método habitual) y [iPhone](#iphone), que solo tiene emuladores no oficiales.

La guía vale para los tres juegos traducidos. Solo cambia el código de la carpeta:

| Juego | Código | Parche para hacerlo a mano |
|---|---|---|
| 1 · Haunted Dark Bridal | `PCSG00272` | [Pre-release 3](https://github.com/liln0e/diabolik-lovers-vita-es/releases/tag/dl1-prerelease3) |
| 2 · More, Blood | `PCSG00476` | [Pre-release 2](https://github.com/liln0e/diabolik-lovers-vita-es/releases/tag/dl2-prerelease2) |
| 3 · Vandead Carnival | `PCSG00472` | [Pre-release 2](https://github.com/liln0e/diabolik-lovers-vita-es/releases/tag/dl3-prerelease2) |

En los ejemplos sale `PCSG00272`. Si es el juego 2, pon `PCSG00476`, y si es el 3, `PCSG00472`.

Hay dos formas de instalarlo. El resultado es el mismo, así que elige la que prefieras:

| | [Con el launcher](#launcher) | [A mano](#a-mano) |
|---|---|---|
| **Qué haces tú** | Pulsar un botón | Aplicar el parche y cambiar el archivo |
| **Sirve para** | Vita3K en Windows, Linux, macOS y Android | Vita3K y PS Vita |
| **Volver al japonés** | Otro botón (en Android, instalar tu ZIP original) | Poner el archivo que guardaste |

**Ayuda rápida:** [avisos de Windows y macOS](#avisos) · [pantalla negra](#pantalla-negra) · [partidas y versión de Vita3K](#partidas) · [preguntas frecuentes](#preguntas)

<a id="vita3k-desde-cero"></a>

## Preparar Vita3K desde cero

Si ya juegas al original en Vita3K, pasa directamente al [launcher](#launcher).

1. **Solo en Windows:** instala [Visual C++ 2015-2022 (x64)](https://aka.ms/vs/17/release/vc_redist.x64.exe), de Microsoft. En un Windows 11 recién instalado no viene, y sin él Vita3K no se abre: sale «no se encontró MSVCP140.dll».
2. Descarga Vita3K [4437](https://github.com/Vita3K/Vita3K-builds/releases/tag/4437), la versión con la que he probado el parche:

   | Sistema | Archivo | Cómo se abre |
   |---|---|---|
   | Windows | `vita3k-4437-…-windows-x86_64.7z` | Ábrelo, pulsa **Extraer todo** (puede estar en el menú **…**) y haz doble clic en `Vita3K`. Si sale «Windows protegió su PC», pulsa **Más información** → **Ejecutar de todas formas** |
   | Windows 11 con ARM (Snapdragon) | `vita3k-4437-…-windows-arm64.7z` | Igual que en Windows, pero [sin probar con el juego](#windows-arm) |
   | Linux | `Vita3K-x86_64.AppImage` | `chmod +x Vita3K-x86_64.AppImage && ./Vita3K-x86_64.AppImage`. Si pregunta si puede buscar actualizaciones, di que no para seguir en la 4437 |
   | macOS | `…-macos-arm64.dmg` (Apple) o `…-macos-intel.dmg` (Intel) | Abre el `.dmg` y copia la app a Aplicaciones |

3. Instala el firmware de Sony, que son **tres** archivos `.PUP`. En la bienvenida de Vita3K hay un botón para descargar cada uno. Después, en **File → Install Firmware (.PUP)**, instálalos en este orden, esperando cada vez a que salga «Firmware installed successfully!»:

   1. **Pre-Install Firmware**
   2. **Firmware**
   3. **Firmware Font Package** (las fuentes)

   El primero y el último se llaman igual, `PSP2UPDAT.PUP`: cámbiales el nombre al guardarlos para no confundirlos. Edge puede avisar de que no se descargan «de manera segura», porque vienen por una dirección sin cifrar. Antes de conservarlos, comprueba que la dirección sea de `playstation.net`.
4. Instala tu copia del juego: **File → Install Package (.pkg)** si es un `.pkg` (selecciona a la vez el `.pkg` y su `work.bin`, con Ctrl), o **File → Install Archive** si es un `.zip`, `.vpk` o `.vci`.
5. Abre el juego una vez en japonés para comprobar que funciona, y cierra Vita3K.

<a id="launcher"></a>

## Con el launcher

Es un solo programa para los seis juegos. De momento instala los tres
primeros; si salen los demás, se añadirán ahí mismo.

| Sistema | Descarga | Cómo se abre |
|---|---|---|
| Windows 10 y 11 | [DL-castellano-Windows.exe](https://github.com/liln0e/diabolik-lovers-vita-es/releases/download/dl3-prerelease2/DL-castellano-Windows.exe) | Doble clic. Si sale un aviso, [mira aquí](#aviso-windows) |
| macOS 13 o posterior | [DL-castellano-macOS.zip](https://github.com/liln0e/diabolik-lovers-vita-es/releases/download/dl3-prerelease2/DL-castellano-macOS.zip) | Doble clic en el ZIP y en la app. La primera vez hay que [darle permiso](#aviso-macos) |
| Linux | [DL-castellano-Linux](https://github.com/liln0e/diabolik-lovers-vita-es/releases/download/dl3-prerelease2/DL-castellano-Linux) ([ARM](https://github.com/liln0e/diabolik-lovers-vita-es/releases/download/dl3-prerelease2/DL-castellano-Linux-arm64)) | `chmod +x DL-castellano-Linux && ./DL-castellano-Linux` |
| Android | [Versión web](https://liln0e.github.io/diabolik-lovers-vita-es/launcher/) | Se abre en Chrome, [sin instalar nada](#launcher-android) |

1. En Vita3K, instala el firmware, las fuentes y tu juego japonés ([cómo se hace desde cero](#vita3k-desde-cero)). Después, ciérralo.
2. Abre el launcher. Busca los juegos por su cuenta; si no encuentra el tuyo, pulsa **Elegir carpeta…**.
3. Pulsa **Instalar**. Cuando ponga «¡Listo, en castellano!», abre Vita3K y juega.

Necesitas conexión para descargar el parche y espacio libre en el disco del juego: 1,2 GB para el juego 1 y 1,5 GB para el 2 o el 3.
El original se guarda al lado, con el nombre `GAME.cpk.japones`: no lo borres si
quieres poder volver al japonés.

| Si pasa esto | Haz esto |
|---|---|
| «No lo encuentro» | Pulsa **Elegir carpeta…** y elige la carpeta de Vita3K, o la del juego (`PCSG00272`, `PCSG00476` o `PCSG00472`) |
| «No es el japonés original» | Lleva otro parche, como el inglés. Si guardaste el japonés, pulsa **Elegir el original**. Si no, [copia tus partidas](#partidas) y reinstala el juego japonés |
| «Vita3K está abierto» | Ciérralo del todo, también en la bandeja del sistema, y pulsa otra vez |
| «Hace falta un permiso» | Vita3K está en una carpeta protegida, como «Archivos de programa». Pulsa **Dar permiso y seguir** y acepta el aviso de Windows |
| Se fue la luz a medias | Abre otra vez el launcher: recupera el original y te deja empezar de nuevo |

**¿Hay que abrirlo como administrador?** No. Si alguna vez hace falta ese permiso, lo pide él.

<a id="launcher-android"></a>

### En Android

1. Copia al móvil el ZIP de tu copia descifrada del juego.
2. Abre la [versión web](https://liln0e.github.io/diabolik-lovers-vita-es/launcher/) en Chrome, pulsa **Elegir archivo** y elige el ZIP.
3. Espera sin cambiar de aplicación. Al acabar se descarga otro ZIP, ya en castellano.
4. En Vita3K, pulsa **+** → *Archive (ZIP/VPK)* → *Select archive file* y elígelo. Si ya tenías el juego instalado, copia antes [tus partidas](#partidas).

Tu juego no se sube a internet: todo se hace en el móvil. Deja libres unos 6 GB, además de lo que ocupe tu ZIP.
La web también funciona en el ordenador, pero la app es más cómoda.

<a id="avisos"></a>

### Avisos al abrirlo

El launcher no lleva firma digital, porque es de pago, y sin ella Windows y macOS
avisan al abrirlo. El código está [en este repositorio](https://github.com/liln0e/diabolik-lovers-vita-es/tree/main/launcher) y
las huellas SHA-256 de cada archivo, en la [página de la descarga](https://github.com/liln0e/diabolik-lovers-vita-es/releases/tag/dl3-prerelease2).

<a id="aviso-windows"></a>

**Windows, al descargarlo con Edge.** Puede retenerlo con el mensaje «DL-castellano-Windows.exe no se descarga habitualmente».
En la lista de descargas, pon el ratón encima y pulsa **…** → **Conservar**. Después, en la flecha del botón **Eliminar**, elige **Mantener de todos modos**.

**Windows, al abrirlo.** Según tu configuración, puede salir uno de estos dos:

- «Windows protegió su PC»: pulsa **Más información** y después **Ejecutar de todas formas**. Ese botón no aparece hasta que pulsas el primero.
- «No se pudo comprobar el editor»: pulsa **Ejecutar**.

Si tienes activado el Control inteligente de aplicaciones, Windows no deja abrirlo. No lo desactives solo por esto: usa la [versión web](https://liln0e.github.io/diabolik-lovers-vita-es/launcher/) o hazlo a mano.

<a id="aviso-macos"></a>

**macOS.** La primera vez no se abre. [Los pasos de Apple](https://support.apple.com/es-es/102445) son estos:

1. Intenta abrir la app y cierra el aviso.
2. Ve a **Ajustes del Sistema** → **Privacidad y seguridad** y baja hasta **Seguridad**.
3. Pulsa **Abrir igualmente** y confirma. Las siguientes veces se abre con doble clic.

### Qué he probado

- **Con el juego de verdad:** la versión web en un Android 14 virtual. El juego que crea es el correcto, byte a byte, y Vita3K lo instala.
- **Pasar de una versión a la siguiente:** la app en Windows y la versión web en Chrome. Actualizan y vuelven al japonés con los archivos exactos.
- **Los juegos 2 y 3:** la app en Windows y la versión web en Chrome, con el juego de verdad. Los archivos salen exactos.
- **Con archivos de prueba:** la app en Windows, Ubuntu y macOS (Apple e Intel). Instala, vuelve al japonés y se recupera de los errores.
- **En una carpeta protegida de Windows:** pide permiso de administrador, instala y vuelve al japonés con los archivos exactos. Si no le das permiso, avisa y no cambia nada.
- **En Linux, con el juego de verdad:** la app en [estas distribuciones](#linux). Instala y vuelve al japonés con los archivos exactos.
- <a id="windows-arm"></a>**En Windows 11 con ARM:** el launcher para Windows, con archivos de prueba. Instala y vuelve al japonés sin problemas. Vita3K tiene versión para ARM, pero no he abierto ahí el juego.
- **Sin probar:** la PS Vita real, un móvil real y el juego en un Mac.

---

<a id="a-mano"></a>

## A mano: cualquier sistema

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

La carpeta de datos está aquí, si no la has cambiado:

- **Windows:** `%APPDATA%\Vita3K\Vita3K`. Pega esa dirección en la barra del Explorador y pulsa Intro.
- **Linux:** `~/.local/share/Vita3K/Vita3K`

En otros sistemas, o si no aparece, búscala en Vita3K, en la línea «VitaFS path» del registro (*Log*) que sale abajo al abrirlo.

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
| 2 · More, Blood (Limited V Edition) (`PCSG00476`) | 01.00 | 1.246.496.696 B | `3032ADA0F2E38EC05F35CE0CED8E077F8C75D632E926FB4306E023221B85EEC7` |
| 3 · Vandead Carnival (`PCSG00472`) | 01.00 | 1.275.848.512 B | `E40819DF170EF584BFE31987212FAA368AA7534F47565BFE851DAF4D703BFDB2` |

Después de parchear, el `GAME-es.cpk` debe dar:

| Juego | SHA-256 del resultado |
|---|---|
| 1, pre-release 3 | `FB08E2F1AC453701766796989C91D7F9FE949CC5DE5E16F505A722DD94E47A22` |
| 2, pre-release 2 | `73B92A36BF3F5E681F8C123CBA7907655DF9185DE6772A9E09FC61D0239694E0` |
| 3, pre-release 2 | `D5797D12C0647FD7C2410FE6FEB79DF5E57880CB78ECFEDB887989050CA1828B` |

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
3. Aplica el parche y guarda el resultado. Necesita algo más de 1 GB libre (1,5 GB en los juegos 2 y 3).

**Línea de comandos: [xdelta3](https://github.com/jmacd/xdelta)**

```
xdelta3 -d -B 1073741824 -s GAME.cpk DL1-castellano-prerelease3-GAME.xdelta GAME-es.cpk
```

Para el juego 2, el parche es `DL2-castellano-prerelease2-GAME.xdelta`; para el 3, `DL3-castellano-prerelease2-GAME.xdelta`.

En Linux, `xdelta3` está en los repositorios de tu distribución: `sudo apt install xdelta3` (Ubuntu, Mint, Debian), `sudo dnf install xdelta` (Fedora), `sudo pacman -S xdelta3` (Arch, Manjaro) o `sudo zypper install xdelta3` (openSUSE). En macOS, con [Homebrew](https://brew.sh): `brew install xdelta`.

Si sale un error con «secondary compressor», tu `xdelta3` no lleva LZMA, que es la compresión del parche. Me ha pasado en Gentoo y en Puppy.
Usa el [launcher](#launcher), que no necesita `xdelta3`, o instala una versión con LZMA. En Gentoo: `sudo USE=lzma emerge dev-util/xdelta`.

Al acabar, comprueba que el SHA-256 de `GAME-es.cpk` coincide con el que pone en la Release.

## 4a. Instalar en Vita3K (PC y Android)

**En PC (Windows, Linux o macOS):**

1. Cierra Vita3K del todo.
2. Guarda una copia del original: `ux0/app/PCSG00272/data/GAME.cpk` (dentro de la carpeta de datos de Vita3K).
3. Copia `GAME-es.cpk` en esa misma carpeta, con el nombre `GAME.cpk`, encima del original. Tiene que quedar un solo archivo llamado así.
4. Abre Vita3K y juega.

Para volver al japonés, copia de nuevo el original.

<a id="linux"></a>

**En Linux, qué he probado.** Con el juego 1, en máquinas virtuales, con la AppImage de Vita3K [4437](https://github.com/Vita3K/Vita3K-builds/releases/tag/4437).
En todas estas distribuciones, el launcher instala el parche y vuelve al japonés, `xdelta3` da el archivo exacto y el juego
funciona en castellano, con el menú, la pantalla del nombre y los primeros diálogos:

- **Debian y familia:** Debian 13.8, Ubuntu 26.04.1, Linux Mint 27, Zorin OS 18.2 y antiX 26.1.
- **Fedora, Red Hat y familia:** Fedora 45, Bazzite 45, AlmaLinux 10.3 y Rocky Linux 10.3.
- **Arch y familia:** Arch, Manjaro 26.1 y EndeavourOS.
- **openSUSE** Tumbleweed.
- **Otras:** Puppy (BookwormPup64 10.0.12), instalando el `xdelta3` de Debian, y Alpine 3.25.1, con un escritorio instalado aparte.

En **Gentoo** funcionan el launcher y el parche, pero no he podido abrir el juego en la máquina virtual.

La gráfica era simulada, así que no sé cómo irá de velocidad en un ordenador real. No hace falta instalar `libfuse2`.
Si la AppImage se cierra con un error de FUSE, como me pasó en Alpine, extráela con `./Vita3K-x86_64.AppImage --appimage-extract` y abre `squashfs-root/AppRun`.
No abras Vita3K como administrador (`sudo`): avisa de que puede dar problemas de permisos.

<a id="macos"></a>

**En macOS, qué he probado.** En dos Mac, uno con chip de Apple (macOS 26) y otro con Intel (macOS 15), el launcher y `xdelta3`
aplican bien un parche hecho con datos de prueba. Vita3K 4437 se abre en el de Apple. En el de Intel se cerró al arrancar,
pero era un equipo remoto y no sé si pasa en un Mac normal. No he abierto el juego en ninguno.

<a id="android"></a>

**En Android.** El archivo y la carpeta son los mismos, pero desde Android 11 el
sistema no deja copiar archivos en las carpetas de otras aplicaciones con un
explorador normal. Hay dos formas de hacerlo:

- **Con un ZIP (probado).** Si tienes el juego en un ZIP de una copia descifrada, cambia el `GAME.cpk` de dentro por el parcheado, con el mismo nombre. Después, en Vita3K: **+** → *Archive (ZIP/VPK)* → *Select archive file*. La primera vez pide permiso para acceder a los archivos.
- **Con otro explorador (sin probar por mí).** Otras personas lo han conseguido con uno que sí llega a esa carpeta, como Material Files, o con ayuda de Shizuku.

**Qué he probado.** Con el juego 1, un Android 14 virtual en el PC, con Vita3K [4437](https://github.com/Vita3K/Vita3K-builds/releases/tag/4437):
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

Lo primero es saber si el juego funciona **en japonés**. Si usaste
el launcher, pulsa **Volver al japonés**; si lo hiciste a mano, vuelve a poner tu
`GAME.cpk` original.

**Si en japonés funciona**, el problema está en el archivo del parche:

1. Comprueba el código de tu juego: `PCSG00272` es el 1; `PCSG00476`, el 2, y `PCSG00472`, el 3. Cada juego necesita su propio parche.
2. Mira que en la carpeta `data` haya un solo `GAME.cpk` y que su SHA-256 sea [el del resultado](#2-comprueba-que-es-el-correcto).
3. Instálalo otra vez, mejor con el [launcher](#launcher).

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

**¿Qué juegos están traducidos?** *Haunted Dark Bridal (Limited V Edition)*, con el código `PCSG00272`; *More, Blood (Limited V Edition)*, con el `PCSG00476`, y *Vandead Carnival*, con el `PCSG00472`.

**Hay escenas en japonés, ¿es un fallo?** No. Son las escenas para adultos y, en los juegos 2 y 3, también los mordiscos y besos con esa carga. De momento salen en japonés: las traduciré al final, las de los seis juegos juntas. En el juego 3 también está en japonés todo el modo Sleeping Vampire.

**Ya tengo el parche inglés, ¿puedo poner este?** Sí, pero no encima: hace falta el
`GAME.cpk` japonés. El launcher lo busca en la carpeta del juego, aunque tenga
otro nombre, y si no lo encuentra te deja elegirlo. Si no lo guardaste,
[copia tus partidas](#partidas) y reinstala el juego japonés.

**En los juegos 1 y 2, ¿por qué tengo bloqueados los capítulos 9 y 10, o algún final?** No es un fallo:
dependen de los puntos que ganas con tus elecciones.

**¿Vale para PSP o iPhone?** Para PSP, no: el parche es solo para la versión de PS Vita.
En iPhone hay emuladores de PS Vita no oficiales, [sin probar](#iphone).

**¿Puedo usar un parcheador web?** Para este parche, usa la versión web del launcher.
Otros parcheadores pueden fallar, porque los archivos pesan 1 GB o más.

**¿Qué teclas uso en el PC?** Las que trae Vita3K:

| Vita | Teclado | Vita | Teclado |
|---|---|---|---|
| ✕ | X | L / R | Q / E |
| ○ | C | START | Intro |
| □ | Z | SELECT | Mayús derecha |
| △ | V | Cruceta | Flechas |

**No está aquí lo mío.** Mira los [problemas conocidos](https://github.com/liln0e/diabolik-lovers-vita-es/blob/main/PROBLEMAS_CONOCIDOS.md) o abre un [issue](https://github.com/liln0e/diabolik-lovers-vita-es/issues).

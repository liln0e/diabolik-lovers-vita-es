# 🚀 Instalación

> 🧪 Guía en preparación: el parche del juego 1 todavía está en pruebas.
> **Probado hasta ahora:** Vita3K en PC (Windows). **Sin probar todavía:** PS Vita con rePatch y Vita3K en Android; sus guías siguen el método habitual de cada herramienta.

<a id="instalador-windows"></a>

## La forma fácil: Vita3K en Windows

1. Descarga [DL1-castellano-instalador-Vita3K.zip](https://github.com/liln0e/diabolik-lovers-vita-es/releases/download/dl1-prerelease1-r2/DL1-castellano-instalador-Vita3K.zip).
2. Clic derecho en el ZIP y **Extraer todo**.
3. Cierra Vita3K y haz doble clic en `INSTALAR.cmd`.
4. Pulsa **Instalar en castellano**. Cuando ponga «¡Listo!», abre Vita3K y juega.

Necesitas Windows 10 u 11, el juego japonés ya instalado en Vita3K y 1,2 GB
libres en ese disco. Para volver atrás, abre otra vez el instalador y pulsa
**Volver al japonés**.

| Si pasa esto | Haz esto |
|---|---|
| «No encuentro el juego» | Pulsa **Elegir carpeta…** y elige la carpeta de Vita3K, o la carpeta `PCSG00272` del juego |
| «Este GAME.cpk no es el original» | Lleva otro parche o es otra versión. Reinstala el juego japonés en Vita3K y abre otra vez el instalador |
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
4. Instálalo: [Vita3K (PC y Android)](#4a-instalar-en-vita3k-pc-y-android) o [PS Vita con rePatch](#4b-instalar-en-ps-vita-con-repatch).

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
| 1 · Limited V Edition (`PCSG00272`) | 01.00 | 982.757.424 B | `5B1158FDFB70C3A5D99EC1B77A44B235C021F031DA86432D72B6A9BEE43C009F` |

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
3. Aplica el parche y guarda el resultado.

**Línea de comandos: [xdelta3](https://github.com/jmacd/xdelta)**

```
xdelta3 -d -B 1073741824 -s GAME.cpk DL1-castellano-prerelease1-GAME.xdelta GAME-es.cpk
```

Al acabar, comprueba que el SHA-256 de `GAME-es.cpk` coincide con el que pone en la Release.

## 4a. Instalar en Vita3K (PC y Android)

Es igual en PC y en Android:

1. Cierra Vita3K del todo.
2. Guarda una copia del original: `ux0/app/PCSG00272/data/GAME.cpk` (dentro de la carpeta de datos de Vita3K).
3. Copia `GAME-es.cpk` en esa misma carpeta, con el nombre `GAME.cpk`, encima del original.
4. Abre Vita3K y juega.

Para volver al japonés, copia de nuevo el original.

## 4b. Instalar en PS Vita con rePatch

Hace falta el plugin [rePatch reDux0](https://github.com/dots-tb/rePatch-reDux0)
instalado ([instrucciones de instalación](https://github.com/dots-tb/rePatch-reDux0/wiki/)).
Con rePatch el juego original de `ux0:app` no se toca: el archivo nuevo va en
una carpeta aparte.

1. Conecta la Vita al PC con VitaShell (USB o FTP).
2. Crea la carpeta `ux0:rePatch/PCSG00272/data/` si no existe.
3. Copia `GAME-es.cpk` dentro, con el nombre `GAME.cpk`.
4. Desconecta, reinicia la consola y abre el juego.

Para volver al japonés, borra `ux0:rePatch/PCSG00272/data/GAME.cpk`.

> 💡 Antes de tocar nada en la consola, haz una copia de tus partidas.

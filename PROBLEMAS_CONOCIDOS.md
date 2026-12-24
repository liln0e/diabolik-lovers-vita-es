# 🧩 Problemas conocidos

Si encuentras un fallo, abre un [issue](https://github.com/liln0e/diabolik-lovers-vita-es/issues) con el juego, la ruta,
el capítulo, si juegas en Vita o en Vita3K (y su versión) y una captura.

Origen: **juego** (pasa también en el japonés original) · **Vita3K** · **parche** · **sin diagnosticar**.

## Juego 1 · Haunted Dark Bridal (Limited V Edition) (pre-release 1)

> 💡 **Consejo:** deja el nombre por defecto de la protagonista (Yui Komori). Así evitas los fallos 3 a 6 de esta tabla.

| # | Problema | Origen | Estado |
|---|---|---|---|
| 1 | Las comillas « » se veían como ≪ ≫ | parche | corregido |
| 2 | En el hueco de guardado, «Prólogo» y «Epílogo» se veían mal (la pantalla de guardado de la consola no tiene esas letras) | parche | se escriben sin tilde («Prologo», «Epilogo») |
| 3 | Si escribes otro nombre, en el cartel del nombre y en la ventana de confirmación sale con huecos («Y U I»). En los diálogos sale bien | parche / juego | sin arreglo por ahora |
| 4 | El selector de nombre solo tiene mayúsculas, sin tildes ni ñ | juego | sin arreglo por ahora |
| 5 | El apellido admite como mucho 5 letras («KOMORI» no cabe) | juego | sin arreglo (pasa igual en japonés) |
| 6 | En la confirmación del nombre, apellido y nombre salen juntos («KOMOIYUI») | juego | sin arreglo (pasa igual en japonés) |
| 7 | Algunas imágenes del juego original tienen palabras en inglés (Speaker, Place, YES/NO…) | juego | se quedan así |
| 8 | Los títulos de las canciones (Special > Sound) salen en su nombre original | juego | se quedan así (es su nombre oficial) |
| 9 | 822 mensajes de escenas para adultos (rutas de Laito y Subaru) siguen en japonés | parche | en traducción |
| 10 | 5 imágenes siguen en japonés: logo, menú del sistema, valores de Opciones, nombres de Elige personaje y Elige capítulo | parche | las estoy rehaciendo |
| 11 | La barra de ayuda de abajo sale sin tildes («Cambiar de pagina», «Menu del sistema») | parche | en estudio |
| 12 | En Estado, «Grado S» y «Grado M» se leen con dificultad | parche | se mejorará al rehacer la imagen |
| 13 | En 7 escenas con texto a pantalla completa se cuelan barras «/» entre las palabras | parche | corregido, saldrá en la pre-release 2 |

## Vita3K

| Problema | Juego | Estado |
|---|---|---|
| En el diálogo de guardado, ✕ acepta y ○ cancela | Todos | normal en Vita3K, no es del parche |
| Fondos negros o naranjas, o rayas | Todos | pon Vulkan y resolución 1× ([guía](https://github.com/liln0e/diabolik-lovers-vita-es/blob/main/docs/instalacion.md#pantalla-negra)) |
| Vita3K 4583 se cierra al autoguardar | 1 | visto en un PC, sin causa confirmada; con la 4437 va bien |
| Fallos gráficos (sprites rotos, personajes que desaparecen) | 5 · Lunatic Parade | ya reportado en Vita3K ([Vita3K #660](https://github.com/Vita3K/compatibility/issues/660)) |
| Fallos gráficos | 6 · Lost Eden | ya reportado en Vita3K ([Vita3K #659](https://github.com/Vita3K/compatibility/issues/659)) |

# 🧩 Problemas conocidos

Si encuentras un fallo, abre un [issue](https://github.com/liln0e/diabolik-lovers-vita-es/issues) con el juego, la ruta,
el capítulo, si juegas en Vita o en Vita3K (y su versión) y una captura.

Origen: **juego** (pasa también en el japonés original) · **Vita3K** · **parche** · **sin diagnosticar**.

## Juego 1 · Haunted Dark Bridal (Limited V Edition) (pre-release 3)

> 💡 **Para escribir tu nombre:** cada pulsación pone dos letras. «María» es Ma + rí + a.

| # | Problema | Origen | Estado |
|---|---|---|---|
| 1 | Las comillas « » se veían como ≪ ≫ | parche | corregido |
| 2 | En el hueco de guardado, «Prologo» y «Epilogo» van sin tilde | juego | sin arreglo: esa pantalla es de la consola y el juego no puede pasarle letras con tilde |
| 3 | El nombre escrito a mano salía con huecos («Y U I») | parche / juego | corregido en la pre-release 2. En una partida antigua sigue el nombre que guardaste |
| 4 | El teclado del nombre estaba en japonés y solo tenía mayúsculas, sin tildes ni ñ | juego | corregido en la pre-release 2 |
| 5 | El apellido solo admitía 5 letras | juego | corregido en la pre-release 2: ahora caben 10 |
| 6 | En la confirmación del nombre, apellido y nombre salen juntos («KomoriYui») | juego | sin arreglo (pasa igual en japonés); en el resto del juego salen bien |
| 7 | Quedan palabras en inglés: Dark, Maniac, Ecstasy, Heaven, After Story, SKIP, AUTO, Opening y Ending | juego | se quedan así |
| 8 | Los títulos de las canciones (Extras > Música) salen en su nombre original | juego | se quedan así (es su nombre oficial) |
| 9 | 822 mensajes de escenas para adultos (rutas de Laito y Subaru) siguen en japonés | parche | en traducción |
| 10 | En la pre-release 1, 5 imágenes seguían en japonés | parche | corregido en la pre-release 2, salvo el logo, que se queda así |
| 11 | La barra de ayuda de abajo salía sin tildes («Cambiar de pagina», «Menu del sistema») | parche | corregido en la pre-release 2 |
| 12 | En Estado, «Grado S» y «Grado M» se leían con dificultad | parche | corregido en la pre-release 2 |
| 13 | En 7 escenas con texto a pantalla completa se colaban barras «/» entre las palabras | parche | corregido en la pre-release 2 |
| 14 | Si jugaste a la pre-release 1 con el nombre «Yui», al empezar otra partida queda una «Y» que no se puede borrar | parche | sin arreglo: ese nombre ya está guardado en tus datos. Puedes seguir con «Yui». En una instalación nueva no pasa |
| 15 | En Elige capítulo, la barra de ayuda de abajo no cabía y se iba desplazando, así que parecía cortada | parche | corregido en la pre-release 3 |
| 16 | Al ver una ilustración en la Galería, la barra de ayuda se desplaza sola | juego | se queda así: son muchos botones y tampoco cabe en japonés. No se pierde texto, va pasando |

## Juego 2 · More, Blood (Limited V Edition) (pre-release 1)

| # | Problema | Origen | Estado |
|---|---|---|---|
| 1 | 10.071 mensajes y 136 elecciones salen en japonés: son escenas sexuales, o mordiscos y besos con esa carga | parche | se quedan así, a propósito |
| 2 | Quedan como en el original el logo, los títulos de las canciones y de los vídeos, y Dark, Maniac, Ecstasy, Heaven, After Story, SKIP y AUTO | juego | se quedan así |
| 3 | Dos veces, al pasar el prólogo en salto rápido, faltó alguna letra en mensajes que siguen en japonés | sin diagnosticar | no se ha podido repetir ni se ha visto con texto en castellano |
| 4 | Sin ver en pantalla: las fichas de perfil abiertas, Resultado, el aviso de After Story, el Epílogo y casi todos los títulos de los finales | parche | por comprobar; si algo sale mal, abre un issue |
| 5 | Nadie lo ha jugado entero todavía, ni en una PS Vita de verdad | parche | por comprobar |

## Vita3K

| Problema | Juego | Estado |
|---|---|---|
| En el diálogo de guardado, ✕ acepta y ○ cancela | Todos | normal en Vita3K, no es del parche |
| Fondos negros o naranjas, o rayas | Todos | pon Vulkan y resolución 1× ([guía](https://github.com/liln0e/diabolik-lovers-vita-es/blob/main/docs/instalacion.md#pantalla-negra)) |
| Vita3K 4583 se cerró una vez al autoguardar | 1 | no se ha podido repetir, ni con la 4583 ni con la 4736. Si te pasa, abre un issue con el archivo `vita3k.log` |
| Fallos gráficos (sprites rotos, personajes que desaparecen) | 5 · Lunatic Parade | ya reportado en Vita3K ([Vita3K #660](https://github.com/Vita3K/compatibility/issues/660)) |
| Fallos gráficos | 6 · Lost Eden | ya reportado en Vita3K ([Vita3K #659](https://github.com/Vita3K/compatibility/issues/659)) |

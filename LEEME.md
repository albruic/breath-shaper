# Breath Shaper 2.1

Ajuste del soplo y de la velocidad **para todos los controladores de viento MIDI**.

Creado con y para la Travel Clarinet de Odisei. Funciona con cualquier controlador que envíe el soplo en un CC MIDI.

```
controlador de viento  →  Breath Shaper  →  puerto MIDI virtual  →  tu DAW / instrumentos virtuales
```

**[Descargar la última versión](../../releases/latest)** En *Assets*, elige `Breath-Shaper-x.y.z-Windows-Linux.zip` o `Breath-Shaper-x.y.z-macOS.zip`.

Otros idiomas: [English](README.md) · [Français](LISEZ-MOI.md)

## Por qué

La mayoría de los instrumentos virtuales y presets están pensados para teclado. Reaccionan a la **velocidad** e ignoran el **soplo** (CC2). Con un controlador de viento esto causa dos problemas:

- Las notas atacadas suavemente, sobre todo las notas sueltas (detaché), llegan con una velocidad muy baja: suenan demasiado débiles o no se oyen.
- El remedio habitual es una **velocidad fija**. Todas las notas se vuelven tocables, pero todos los ataques suenan igual: se pierde el acento.

Breath Shaper mantiene la velocidad variable, así que conservas el acento. Además le da un mínimo (la **base**) y una curva. También ajusta el soplo (rango, curva, suavizado) y puede copiarlo a Expresión (CC11), Volumen (CC7) o aftertouch para los instrumentos que ignoran el CC2.

## Contenido del paquete

Hay dos descargas, una para Windows y Linux y otra para macOS. Las dos contienen también los scripts para DAW y las guías en inglés, francés y español.

| Archivo | Qué es |
|---|---|
| `Breath Shaper.exe` | Aplicación para Windows 10/11 (64 bits). No hay que instalar nada. |
| `breath-shaper-linux-x86_64` | Aplicación para Linux (64 bits). |
| `Breath Shaper.app` | Aplicación para macOS 13 o posterior (Apple silicon e Intel). |
| `breath-shaper-macos` | El mismo programa para Mac sin el envoltorio de aplicación, para abrir desde Terminal. |
| `daw-scripts/Breath Shaper (Logic Scripter).js` | El mismo procesamiento dentro de **Logic Pro** (Mac), sin aplicación ni puerto virtual. |
| `daw-scripts/Breath Shaper.jsfx` | El mismo procesamiento dentro de **REAPER** (Windows, Mac, Linux), sin aplicación ni puerto virtual. |
| `app/` (GitHub) | Código fuente (Go), para desarrolladores. |

## Instalación

### Windows 11 (versión 24H2 o posterior, actualizado)

Windows 11 incluye ahora puertos MIDI virtuales («loopbacks»), así que **no hay que instalar nada más**.

1. Copia `Breath Shaper.exe` donde quieras, por ejemplo en Documentos.
2. Haz doble clic. La primera vez, Windows puede mostrar «Windows protegió tu PC» porque la aplicación no está firmada: haz clic en **Más información › Ejecutar de todas formas**.
3. Se abren dos ventanas: una pequeña negra (déjala abierta mientras tocas, ciérrala para detener) y la ventana de Breath Shaper.
4. **Entrada**: elige tu instrumento (por ejemplo *Travel Clarinet*). **Salida**: elige **Default App Loopback (A)**. Haz clic en **Iniciar**.
5. En tu DAW, activa la entrada **Default App Loopback (B)** y desactiva el propio instrumento (ver *Ajuste del DAW* más abajo).

Si *Default App Loopback (A)* y *(B)* no aparecen en la lista, instala las **Windows MIDI Services Tools**, gratuitas, de Microsoft (https://microsoft.github.io/MIDI/). Abre después la aplicación **MIDI Settings** y crea el loopback predeterminado. Si no es posible, usa loopMIDI como en Windows 10.

### Windows 10 (o Windows 11 sin loopbacks)

1. Instala **loopMIDI** (gratuito, de Tobias Erichsen: https://www.tobias-erichsen.de/software/loopmidi.html), ábrelo y crea un puerto llamado *Breath Shaper*.
2. Abre `Breath Shaper.exe` como arriba. Entrada: tu instrumento. Salida: el puerto loopMIDI *Breath Shaper*. Haz clic en **Iniciar**.
3. En tu DAW, activa el puerto loopMIDI *Breath Shaper* como entrada y desactiva tu instrumento.

En Windows 10, un puerto MIDI normalmente solo puede abrirlo un programa a la vez. Por eso tu DAW no debe abrir el propio instrumento; si no, Breath Shaper no podrá abrirlo.

### Linux

1. Haz el archivo ejecutable: `chmod +x breath-shaper-linux-x86_64`, y ábrelo: `./breath-shaper-linux-x86_64`.
2. La ventana se abre en Chrome, Chromium o Edge si alguno está instalado; si no, en tu navegador predeterminado.
3. **Entrada**: tu instrumento. **Salida**: **Breath Shaper (virtual output)**. Haz clic en **Iniciar**.
4. En tu DAW, usa la entrada MIDI **Breath Shaper Out**. Es un puerto del secuenciador ALSA: REAPER y Bitwig ven directamente los puertos ALSA. Para aplicaciones que solo usan JACK, hay que conectar el puerto a JACK (PipeWire suele hacerlo; si no, usa a2jmidid).

### macOS (13 Ventura o posterior, Apple silicon o Intel)

Breath Shaper crea su propio puerto MIDI virtual: **no hay que instalar nada más** (ni bus IAC).

1. Descomprime la descarga y mueve **Breath Shaper.app** a tu carpeta Aplicaciones.
2. La primera vez, macOS bloquea la aplicación porque no está notarizada por Apple:
   - **macOS 15 Sequoia y posteriores**: haz doble clic en la aplicación y cierra el aviso. Abre **Ajustes del Sistema › Privacidad y seguridad**, baja hasta *Se ha bloqueado «Breath Shaper»* y haz clic en **Abrir igualmente**; después, confirma.
   - **macOS 13 y 14**: haz clic derecho (o Control-clic) en la aplicación, elige **Abrir** y después **Abrir**.
   - O bien, en Terminal: `xattr -dr com.apple.quarantine "/Applications/Breath Shaper.app"`.
3. La ventana se abre en Chrome o Edge si alguno está instalado; si no, en Safari. La aplicación no tiene icono en el Dock: haz clic en **Salir** en la ventana para detenerla. Si cierras la ventana, abre otra vez la aplicación para recuperarla.
4. **Entrada**: tu instrumento. **Salida**: **Breath Shaper (virtual output)**. Haz clic en **Iniciar**.
5. En tu DAW, usa la entrada MIDI **Breath Shaper Out** y desactiva el propio instrumento (ver *Ajuste del DAW* más abajo). Logic Pro detecta automáticamente las nuevas entradas MIDI.

`breath-shaper-macos` es el mismo programa para Terminal: `./breath-shaper-macos` (Ctrl+C para detenerlo).

También puedes prescindir de la aplicación: en **Logic Pro** usa el script de Scripter y en **REAPER** el script JSFX (ver *Dentro de tu DAW*).

### Android e iOS

Todavía no disponible.

## La ventana

### Puertos MIDI

- **Entrada**: tu controlador de viento.
- **Salida**: el puerto virtual que leerá tu DAW.
- **Iniciar / Reiniciar**: conecta. **Detener**: desconecta. La luz verde indica que está en marcha.
- Los ajustes se guardan automáticamente. La próxima vez, Breath Shaper arranca con los mismos puertos.

### Soplo

| Ajuste | Neutro | Qué hace |
|---|---|---|
| CC de soplo de entrada | 2 | CC en el que el instrumento envía el soplo (Travel Clarinet: 2). |
| CC de soplo de salida | 2 | CC enviado al DAW. Deja 2 (Breath) salvo que un instrumento necesite otro. |
| Entrada mín. 🟢 | 0 | Un soplo por debajo de este valor cuenta como silencio. Súbelo para ignorar una pequeña fuga o ruido. |
| Entrada máx. 🟢 | 127 | Soplo que da la salida máxima. Bájalo si nunca llegas arriba sin forzar. |
| Curva | 1,00 | 1 = sin cambios. Por debajo de 1, un soplo suave ya da más; por encima de 1, hay que soplar más fuerte. |
| Salida mín. | 0 | Deja 0 para que el sonido pueda cerrarse por completo. |
| Salida máx. | 127 | Bájalo para limitar el nivel o el brillo máximo. |
| Suavizado (ms) | 0 | Suaviza los cambios rápidos del soplo. No retrasa la velocidad. |
| Enviar también como CC11 / CC7 / aftertouch | desactivado | Copia el soplo ajustado para los instrumentos que ignoran el CC2. El CC7 mueve el volumen de la pista: normalmente es mejor dejarlo desactivado. |

El enlace **Volver el soplo a neutro** devuelve todos estos ajustes a su valor neutro: el soplo pasa entonces sin cambios.

### Velocidad: tres modos, tres colores

| Modo | Color | Qué hace |
|---|---|---|
| Velocidad del instrumento, remodelada | 🔵 azul | Conserva la velocidad de tu instrumento (el acento) y la remodela con mín., máx. y curva. |
| Velocidad fija | 🟠 naranja | Todas las notas tienen la misma velocidad. |
| Velocidad a partir del soplo | 🟢 verde | La velocidad es el valor del soplo en el momento en que empieza la nota, llevado entre mín. y máx. |

Los puntos de color junto a cada ajuste indican qué modos lo usan. Los ajustes que el modo elegido no usa aparecen en gris.

| Ajuste | Lo usa | Qué hace |
|---|---|---|
| Valor fijo | 🟠 | Velocidad de todas las notas en modo fijo. |
| Velocidad mín. (base) | 🔵 🟢 | Ninguna nota será más suave. **Es el remedio principal para ataques demasiado débiles o mudos.** |
| Velocidad máx. | 🔵 🟢 | Ninguna nota será más fuerte. |
| Curva de velocidad | 🔵 🟢 | 1 = lineal. Por debajo de 1, tocar moderado ya da velocidades fuertes. |

Entrada mín. y Entrada máx. (🟢) también los usa *Velocidad a partir del soplo*.

**Buen punto de partida:** soplo neutro, *Velocidad a partir del soplo* o *Velocidad del instrumento, remodelada*, Velocidad mín. entre 8 y 20, Curva de velocidad alrededor de 0,75. Toca notas sueltas suaves y sube Velocidad mín. hasta que ninguna sea demasiado débil. Para antes de que todas las notas suaves suenen igual.

**Ataque más suave:** la curva y el suavizado también cambian el carácter de un patch. Con algo de suavizado (y una curva de soplo por encima de 1), un sonido muy percusivo gana un ataque más lento, tipo pad, mientras que los sonidos rápidos y precisos siguen siendo perfectos para el staccato.

### Monitor

La ventana muestra el soplo recibido y enviado, la velocidad de la última nota (recibida → enviada) y las curvas: el soplo en naranja, la velocidad en el color del modo elegido.

## Ajuste del DAW

El principio es el mismo en todos:

1. Activa **el otro lado** del puerto virtual como entrada MIDI: *Default App Loopback (B)*, el puerto loopMIDI, o *Breath Shaper Out* en macOS y Linux.
2. **Desactiva el propio instrumento** en el DAW. Si no, cada nota llega dos veces: una sin procesar y otra ajustada.

Los nombres de los menús pueden variar un poco según la versión y el idioma.

- **Ableton Live**: *Settings › Link, Tempo & MIDI*. En *MIDI Ports*, activa **Track** para la entrada del puerto virtual y desactívalo para tu instrumento. Los instrumentos de Live no reaccionan por sí solos al CC2: asigna el CC2 en modo MIDI Map (Ctrl/Cmd+M) o usa la opción *Enviar también como CC11*.
- **Bitwig Studio**: *Settings › Controllers*. Añade un *Generic MIDI Keyboard* cuya entrada sea el puerto virtual y elimina el que usa tu instrumento.
- **Cubase / Nuendo**: *Studio › Studio Setup › MIDI Port Setup*. Desmarca *In 'All MIDI Inputs'* para tu instrumento y déjalo marcado para el puerto virtual.
- **FL Studio**: *Options › MIDI settings*. Activa el puerto virtual en la lista de entradas y desactiva tu instrumento.
- **Logic Pro (Mac)**: usa el script de Scripter de abajo (no hace falta ajustar puertos) o la aplicación: en *Logic Pro › Ajustes › MIDI › Entradas*, deja activada **Breath Shaper Out** y desactiva tu instrumento.
- **REAPER**: usa el script JSFX, o *Options › Preferences › MIDI Inputs*: activa el puerto virtual y desactiva tu instrumento.
- **Reason**: *Edit › Preferences › MIDI*. Haz que el teclado o la superficie que usaba tu instrumento apunte al puerto virtual, y desmarca tu instrumento en *Easy MIDI Inputs*.
- **Studio One**: *Options (Mac: Preferences) › External Devices*. Añade un teclado nuevo que reciba del puerto virtual, y elimina o desactiva el que usa tu instrumento.

## Dentro de tu DAW (sin aplicación ni puerto virtual)

### Logic Pro: Scripter

1. En la pista de instrumento de software, haz clic en una ranura **MIDI FX** y elige **Scripter**.
2. Haz clic en **Open Script in Editor**, sustituye todo por el contenido de `Breath Shaper (Logic Scripter).js` y haz clic en **Run Script**.
3. Guárdalo como preset de Scripter para reutilizarlo. Están todos los ajustes de la aplicación, salvo el suavizado.

### REAPER: JSFX

1. *Options › Show REAPER resource path in explorer/finder*, y copia `Breath Shaper.jsfx` en la carpeta **Effects**.
2. En la pista del instrumento, añade **JS: Breath Shaper** como primer efecto, antes del instrumento, o como efecto de entrada.

Los dos scripts fueron probados por un usuario en Logic Pro 13 y REAPER 7 en un Mac con Apple Silicon: sus resultados coinciden exactamente con los de la aplicación. Tus comentarios son bienvenidos.

## Solución de problemas

- **No hay sonido / nada se mueve en el Monitor**: comprueba que la entrada es tu instrumento y que está iniciado (luz verde). En Windows 10, cierra el DAW, abre primero Breath Shaper y después el DAW.
- **«cannot open input»**: otro programa está usando el instrumento (a menudo el DAW). Desactívalo allí o cierra ese programa.
- **Notas dobles, efecto flanger**: el DAW sigue recibiendo el instrumento directamente. Desactívalo en el DAW.
- **Se cerró la ventana**: abre Breath Shaper otra vez. Muestra la ventana de la copia que ya está en marcha.
- **Archivo de ajustes**: Windows `%AppData%\Breath Shaper\settings.json`, Linux `~/.config/Breath Shaper/settings.json`, macOS `~/Library/Application Support/Breath Shaper/settings.json`.

## Notas técnicas

- Todos los demás mensajes (note off, pitch bend, otros CC, cambios de programa…) pasan sin cambios. Los SysEx no pasan.
- Los valores de soplo solo se envían cuando cambian.
- *Velocidad a partir del soplo* usa el último valor de soplo recibido antes de la nota, sin suavizado.
- La ventana es una página local (`http://127.0.0.1:47290`). No acepta conexiones de otros ordenadores ni de sitios web.

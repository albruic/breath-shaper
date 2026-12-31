# Breath Shaper 2.2

Ajuste del soplo y de la velocidad **para todos los controladores de viento MIDI**.

Creado con y para la Travel Clarinet de Odisei. Funciona con cualquier controlador que envíe el soplo en un CC MIDI.

```
controlador de viento  →  Breath Shaper  →  puerto MIDI virtual  →  tu DAW / instrumentos virtuales
```

**[Descargar la última versión](../../releases/latest)** En *Assets*, elige el archivo de tu sistema: `Windows`, `Linux`, `macOS` o `Android`. Si falta alguno, su última versión está en las [versiones anteriores](../../releases).

Otros idiomas: [English](README.md) · [Français](LISEZ-MOI.md)

<img src="docs/breath-shaper-es.png" width="640" alt="La ventana de Breath Shaper: puertos MIDI, ajustes guardados, altura, soplo, velocidad, filtro de salida y monitor">

## Novedades de la versión 2.2

- **Windows 11 (25H2 o posterior): Breath Shaper crea su propio puerto MIDI.** loopMIDI ya no hace falta.
- **Instrumentos Bluetooth en Windows**, sin ningún otro programa.
- **Aplicación para Android** (USB y Bluetooth).
- **Espera en el ataque**: las notas sueltas reciben la fuerza del ataque real, en lugar de un valor casi al azar, y desaparecen las notas parásitas al final de la nota.
- **18 ejemplos** como punto de partida (piano, bajo, vientos, cuerdas, sintetizador…), y **tus propios ajustes guardados** como botones, uno por sonido.
- **Octava y transposición**.
- **Canal y filtro de salida**: elige el canal MIDI y bloquea notas, cambios de programa, pitch bend, aftertouch o números de CC.

## Por qué

La mayoría de los instrumentos virtuales y presets están pensados para teclado. Reaccionan a la **velocidad** e ignoran el **soplo** (CC2). Con un controlador de viento esto causa dos problemas:

- Las notas atacadas suavemente, sobre todo las notas sueltas (detaché), llegan con una velocidad muy baja: suenan demasiado débiles o no se oyen.
- El remedio habitual es una **velocidad fija**. Todas las notas se vuelven tocables, pero todos los ataques suenan igual: se pierde el acento.

Breath Shaper mantiene la velocidad variable, así que conservas el acento. Además le da un mínimo (la **base**) y una curva. También ajusta el soplo (rango, curva, suavizado) y puede copiarlo a Expresión (CC11), Volumen (CC7) o aftertouch para los instrumentos que ignoran el CC2.

## Contenido del paquete

Hay una descarga para cada sistema. Las de ordenador contienen también los scripts para DAW y las guías en inglés, francés y español.

| Archivo | Qué es |
|---|---|
| `Breath Shaper.exe` | Aplicación para Windows 10/11 (64 bits). No hay que instalar nada. |
| `Windows.Devices.Midi2.dll` | Software MIDI de Microsoft, necesario para el puerto propio de Breath Shaper en Windows 11. Déjalo junto a `Breath Shaper.exe`. |
| `Breath-Shaper-x.y.z-Android.apk` | Aplicación para Android 8 o posterior. |
| `breath-shaper-linux-x86_64` | Aplicación para Linux (64 bits). |
| `Breath Shaper.app` | Aplicación para macOS 13 o posterior (Apple silicon e Intel). |
| `breath-shaper-macos` | El mismo programa para Mac sin el envoltorio de aplicación, para abrir desde Terminal. |
| `daw-scripts/Breath Shaper (Logic Scripter).js` | El mismo procesamiento dentro de **Logic Pro** (Mac), sin aplicación ni puerto virtual. |
| `daw-scripts/Breath Shaper.jsfx` | El mismo procesamiento dentro de **REAPER** (Windows, Mac, Linux), sin aplicación ni puerto virtual. |
| `app/` (GitHub) | Código fuente (Go), para desarrolladores. |

## Instalación

### Windows 11 (versión 25H2 o posterior)

Breath Shaper crea su propio puerto MIDI, así que **no hay que instalar nada más**.

1. Descomprime la descarga donde quieras, por ejemplo en Documentos. Deja juntos `Breath Shaper.exe` y `Windows.Devices.Midi2.dll`.
2. Haz doble clic en `Breath Shaper.exe`. La primera vez, Windows puede mostrar «Windows protegió tu PC» porque la aplicación no está firmada: haz clic en **Más información › Ejecutar de todas formas**.
3. Se abren dos ventanas: una pequeña negra (déjala abierta mientras tocas, ciérrala para detener) y la ventana de Breath Shaper.
4. **Entrada**: elige tu instrumento (por ejemplo *Travel Clarinet*). **Salida**: elige **Breath Shaper (virtual output)**. Haz clic en **Iniciar**.
5. **Después** abre tu DAW: la mayoría solo busca los puertos MIDI al arrancar. Activa la entrada **Breath Shaper** y desactiva el propio instrumento (ver *Ajuste del DAW* más abajo).

Para saber qué versión de Windows tienes, pulsa Windows+R, escribe `winver` y pulsa Intro.

Este puerto usa una **versión preliminar** del nuevo software MIDI de Microsoft (Windows MIDI Services), que Microsoft permite incluir en las aplicaciones hasta que forme parte de Windows. Si el MIDI deja de funcionar en todos los programas, reinicia el ordenador e instala las últimas actualizaciones de Windows: Microsoft ha corregido un fallo que podía bloquear el MIDI cuando un programa cerraba su puerto.

### Windows 10, o un Windows 11 anterior

1. Instala **loopMIDI** (gratuito, de Tobias Erichsen: https://www.tobias-erichsen.de/software/loopmidi.html), ábrelo y crea un puerto llamado *Breath Shaper*.
2. Abre `Breath Shaper.exe` como arriba. Entrada: tu instrumento. Salida: el puerto loopMIDI *Breath Shaper*. Haz clic en **Iniciar**.
3. En tu DAW, activa el puerto loopMIDI *Breath Shaper* como entrada y desactiva tu instrumento.

En Windows 11 también sirven los puertos «loopback» de Windows, si los tienes: salida **Default App Loopback (A)** en Breath Shaper, entrada **Default App Loopback (B)** en el DAW.

En Windows 10, un puerto MIDI normalmente solo puede abrirlo un programa a la vez. Por eso tu DAW no debe abrir el propio instrumento; si no, Breath Shaper no podrá abrirlo.

### Bluetooth en Windows

Windows no muestra los instrumentos MIDI Bluetooth a la mayoría de los programas de música, así que Breath Shaper se conecta a ellos directamente. El ordenador necesita Bluetooth; no hace falta emparejar el instrumento en la configuración de Windows.

1. Enciende el instrumento y desconéctalo de tu teléfono, de tu tableta y de cualquier otra app.
2. Haz clic en **Buscar un instrumento Bluetooth**. Tras unos segundos aparece en la lista **Entrada**, con «(Bluetooth)» después de su nombre.
3. Haz clic en **Iniciar** y espera la luz verde.

El instrumento se queda en la lista para la próxima vez. Si se apaga o se aleja demasiado, Breath Shaper termina las notas que suenan y se vuelve a conectar cuando regresa. El Bluetooth añade un pequeño retraso: para grabar, el cable USB es más seguro. Probado con la Travel Clarinet en Windows 11.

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

**Instrumentos Bluetooth**: conéctalos primero en **Configuración de Audio MIDI** (en *Aplicaciones › Utilidades*). Después aparecen en la lista **Entrada** como los demás.

`breath-shaper-macos` es el mismo programa para Terminal: `./breath-shaper-macos` (Ctrl+C para detenerlo).

También puedes prescindir de la aplicación: en **Logic Pro** usa el script de Scripter y en **REAPER** el script JSFX (ver *Dentro de tu DAW*).

### Android (8 o posterior)

1. En tu teléfono o tableta, descarga `Breath-Shaper-x.y.z-Android.apk` y ábrelo. Android pide permiso para instalar apps de esta fuente (tu navegador o gestor de archivos), porque la aplicación no viene de Play Store.
2. Conecta el instrumento con un cable USB, o toca **Buscar un instrumento Bluetooth**. Elígelo como **Entrada**, deja **Breath Shaper (virtual output)** como salida y toca **Iniciar**.
3. En tu app de música, elige **Breath Shaper** como entrada MIDI. Breath Shaper sigue funcionando en segundo plano.

Probado con **BandLab**. **Cubasis** no funciona: no ve los puertos MIDI de otras apps. La aplicación no necesita Internet y no envía nada.

### iOS

Todavía no disponible.

## La ventana

### Puertos MIDI

- **Entrada**: tu controlador de viento.
- **Salida**: el puerto virtual que leerá tu DAW.
- **Buscar un instrumento Bluetooth** (Windows y Android): lo añade a la lista de entradas.
- **Iniciar / Reiniciar**: conecta. **Detener**: desconecta. La luz verde indica que está en marcha.
- Los ajustes se guardan automáticamente. La próxima vez, Breath Shaper arranca con los mismos puertos.

### Ajustes guardados y ejemplos

- **Partir de un ejemplo**: elige el tipo de sonido que tocas (piano, bajo eléctrico, vientos, cuerdas, pad…). Breath Shaper carga unos ajustes adecuados. Por Bluetooth, las notas esperan un poco menos, para compensar el retraso. Los ejemplos son puntos de partida: prueba varios y ajústalos **de oído**.
- **Guardar**: escribe un nombre y pulsa **Guardar**. Tus ajustes se convierten en un botón, uno por sonido. Después de un cambio, pulsa **Guardar cambios** para conservarlo.
- **Neutro**: el soplo y la velocidad pasan sin cambios. Úsalo con los sintetizadores ya pensados para instrumentos de viento. Incluso ahí merece la pena probar el ejemplo *Presets para controladores de viento*: muchos de ellos responden mejor con él.

### Altura

- **Octava**: sube o baja todo, por ejemplo −2 para un bajo eléctrico. Se guarda con cada sonido.
- **Cuando tocas un do, se oye**: transporta todo, por ejemplo a si♭ para leer partituras de clarinete en si♭. No cambia cuando cambias de sonido.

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
| Espera en el ataque (ms) | 🔵 🟠 🟢 | Retiene la primera nota unos milisegundos, hasta que el soplo muestra la fuerza real del ataque. 0 = desactivado. |

**¿Por qué esperar?** Un controlador de viento suele enviar la nota cuando el soplo apenas empieza, así que la velocidad de una nota suelta es casi aleatoria. Con una espera de 5 a 15 ms, Breath Shaper da a la nota la fuerza del ataque real y elimina las pequeñas notas parásitas que algunos controladores envían al final de una nota. Las notas ligadas nunca se retrasan. Si el retraso te molesta, baja este valor.

Entrada mín. y Entrada máx. (🟢) también los usa *Velocidad a partir del soplo*.

**Buen punto de partida:** el ejemplo más parecido a tu sonido. Después toca notas sueltas suaves: sube Velocidad mín. hasta que ninguna sea demasiado débil, y para antes de que todas las notas suaves suenen igual. Si los ataques fuertes y suaves no se distinguen lo suficiente, baja Velocidad mín. o sube la Curva de velocidad.

**Ataque más suave:** la curva y el suavizado también cambian el carácter de un patch. Con algo de suavizado (y una curva de soplo por encima de 1), un sonido muy percusivo gana un ataque más lento, tipo pad, mientras que los sonidos rápidos y precisos siguen siendo perfectos para el staccato.

### Canal y filtro de salida

- **Canal MIDI**: envía todo por un solo canal. Útil cuando una app escucha a la vez tu instrumento y Breath Shaper y toca cada nota dos veces: ajusta la app solo a ese canal.
- **No transmitir lo que venga del instrumento**: bloquea las notas, los cambios de programa y de banco, el pitch bend, el aftertouch o los números de CC que indiques (por ejemplo `1, 64, 102-119`).
- **Notas › excepto de… a…**: deja pasar una zona de notas. Bloquea todas las notas para enviar solo el soplo (por ejemplo para tocar las notas en un teclado), o deja pasar tu tesitura real para eliminar notas graves parásitas.
- **Ejemplos de usuarios**: un Zefiro de Artinoise que solo envía el soplo, mientras las notas vienen de otro instrumento. O una pedalera cuyos cambios de programa cambiaban también los sonidos de los plugins de Cherry Audio: un solo filtro aquí sustituye a un filtro en cada patch del programa de directo (Cantabile).
- Ahí se muestran la última nota y el último otro mensaje recibidos: así ves lo que envía tu instrumento.

### Monitor

La ventana muestra el soplo recibido y enviado, la velocidad de la última nota (recibida → enviada) y las curvas: el soplo en naranja, la velocidad en el color del modo elegido.

## Ajuste del DAW

El principio es el mismo en todos:

1. Activa el puerto virtual como entrada MIDI: *Breath Shaper* en Windows 11 y Android, *Breath Shaper Out* en macOS y Linux, o el puerto loopMIDI.
2. **Desactiva el propio instrumento** en el DAW. Si no, cada nota llega dos veces: una sin procesar y otra ajustada.

Los nombres de los menús pueden variar un poco según la versión y el idioma.

- **Ableton Live**: *Settings › Link, Tempo & MIDI*. En *MIDI Ports*, activa **Track** para la entrada del puerto virtual y desactívalo para tu instrumento. Los instrumentos de Live no reaccionan por sí solos al CC2: asigna el CC2 en modo MIDI Map (Ctrl/Cmd+M) o usa la opción *Enviar también como CC11*.
- **Bitwig Studio**: *Settings › Controllers*. Añade un *Generic MIDI Keyboard* cuya entrada sea el puerto virtual y elimina el que usa tu instrumento.
- **Cubase / Nuendo**: *Studio › Studio Setup › MIDI Port Setup*. Desmarca *In 'All MIDI Inputs'* para tu instrumento y déjalo marcado para el puerto virtual.
- **FL Studio**: *Options › MIDI settings*. Activa el puerto virtual en la lista de entradas y desactiva tu instrumento. Si un sonido ignora el soplo, marca *Enviar también como CC7*: un usuario lo conecta así al volumen.
- **GarageBand (Mac, 10.4 o posterior)**: *GarageBand › Ajustes › Audio/MIDI*. En *Controlador MIDI*, elige **Breath Shaper Out**. Esta indicación viene de la guía de Apple y todavía no se ha probado con Breath Shaper: cuéntanos si funciona.
- **Logic Pro (Mac)**: usa el script de Scripter de abajo (no hace falta ajustar puertos) o la aplicación: en *Logic Pro › Ajustes › MIDI › Entradas*, deja activada **Breath Shaper Out** y desactiva tu instrumento.
- **REAPER**: usa el script JSFX, o *Options › Preferences › MIDI Inputs*: activa el puerto virtual y desactiva tu instrumento.
- **Reason**: *Edit › Preferences › MIDI*. Haz que el teclado o la superficie que usaba tu instrumento apunte al puerto virtual, y desmarca tu instrumento en *Easy MIDI Inputs*. Deja *Enviar también como CC7* desactivado: en Reason también cambia el volumen del metrónomo.
- **Studio One**: *Options (Mac: Preferences) › External Devices*. Añade un teclado nuevo que reciba del puerto virtual, y elimina o desactiva el que usa tu instrumento.

### Sintetizadores y presets

La mayoría de los presets para instrumentos de viento escuchan el CC2. En un sintetizador con macros (Serum 2, Vital, Massive…), asigna el CC2 a la macro que abre el sonido, a menudo la Macro 1 («breath»).

Ya tocados con Breath Shaper: Serum 2, Nefesynth1, Airtek, Analog V de Arturia, y en Reason: Objekt, Friktion, Radical Piano, Algoritm, Polytone, Thor, Europa, Grain y Subtractor.

## Dentro de tu DAW (sin aplicación ni puerto virtual)

Los scripts ajustan el soplo y la velocidad como la aplicación. Todavía no tienen las novedades de la versión 2.2 (espera en el ataque, altura, ajustes guardados, filtro).

### Logic Pro: Scripter

1. En la pista de instrumento de software, haz clic en una ranura **MIDI FX** y elige **Scripter**.
2. Haz clic en **Open Script in Editor**, sustituye todo por el contenido de `Breath Shaper (Logic Scripter).js` y haz clic en **Run Script**.
3. Guárdalo como preset de Scripter para reutilizarlo. Están todos los ajustes de soplo y de velocidad, salvo el suavizado.

### REAPER: JSFX

1. *Options › Show REAPER resource path in explorer/finder*, y copia `Breath Shaper.jsfx` en la carpeta **Effects**.
2. En la pista del instrumento, añade **JS: Breath Shaper** como primer efecto, antes del instrumento, o como efecto de entrada.

Los dos scripts fueron probados por un usuario en Logic Pro 13 y REAPER 7 en un Mac con Apple Silicon: sus resultados coinciden exactamente con los de la versión 2.1 de la aplicación. Tus comentarios son bienvenidos.

## Solución de problemas

- **No hay sonido / nada se mueve en el Monitor**: comprueba que la entrada es tu instrumento y que está iniciado (luz verde). En Windows 10, cierra el DAW, abre primero Breath Shaper y después el DAW.
- **«cannot open input»**: otro programa está usando el instrumento (a menudo el DAW). Desactívalo allí o cierra ese programa.
- **Notas dobles, efecto flanger**: el DAW sigue recibiendo el instrumento directamente. Desactívalo en el DAW.
- **El DAW no muestra «Breath Shaper»** (Windows 11): comprueba que la salida sea *Breath Shaper (virtual output)*. Después de actualizar desde la 2.1, sigue en loopMIDI hasta que la cambies. Después reinicia el DAW. Búscalo entre las entradas MIDI: Breath Shaper no es un plugin. Si la página dice que no puede crear su propio puerto, el motivo aparece debajo de los puertos.
- **Bluetooth: no se encuentra nada**: enciende el instrumento, desconéctalo de tu teléfono y de cualquier otra app, y vuelve a buscar.
- **Se abre una versión antigua**: haz clic primero en **Salir** en su ventana. Cerrar la ventana con la cruz no detiene el programa.
- **El metrónomo de Reason sigue al soplo**: desmarca *Enviar también como CC7*.
- **Otro problema en Windows**: crea un archivo vacío llamado `virtual-port.log` junto a `Breath Shaper.exe`, ábrelo de nuevo y repite el problema. Breath Shaper anota ahí lo que ocurre; adjúntalo a tu mensaje.
- **Se cerró la ventana**: abre Breath Shaper otra vez. Muestra la ventana de la copia que ya está en marcha.
- **Archivo de ajustes**: Windows `%AppData%\Breath Shaper\settings.json`, Linux `~/.config/Breath Shaper/settings.json`, macOS `~/Library/Application Support/Breath Shaper/settings.json`.

## Notas técnicas

- Todos los demás mensajes (note off, pitch bend, otros CC, cambios de programa…) pasan sin cambios, salvo si los bloqueas. Los SysEx no pasan.
- Los valores de soplo solo se envían cuando cambian.
- *Velocidad a partir del soplo* usa el último valor de soplo recibido antes de la nota, sin suavizado.
- La ventana es una página local (`http://127.0.0.1:47290`). No acepta conexiones de otros ordenadores ni de sitios web.

## Agradecimientos

A Shawn, Julien, MusicTeam365 y a todas las personas que han enviado ideas, pruebas y comentarios. La conexión Bluetooth en Windows sigue el orden de pasos de [Perfect Bluetooth MIDI for Windows](https://github.com/mayerwin/Perfect-Bluetooth-MIDI-For-Windows) (Erwin Mayer, licencia MIT). `Windows.Devices.Midi2.dll` forma parte de [Windows MIDI Services](https://aka.ms/midi) (Microsoft, licencia MIT).

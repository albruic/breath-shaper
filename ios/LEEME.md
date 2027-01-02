# Breath Shaper para iPhone y iPad: notas para desarrolladores

*[English version, more detailed](README.md)*

**Estado: primera versión, todavía sin probar en un iPhone o un iPad de verdad, ni con un instrumento.** Compila, y las pruebas pasan en el simulador. iOS 15 o posterior. Sin bibliotecas externas ni acceso a internet. Licencia MIT: se puede usar todo, o solo el motor, en otra app, comercial o no, conservando el aviso de licencia.

## Para probarla

1. Clonar el repositorio completo, rama `ios` (la app usa la misma página que las demás versiones, `app/ui/index.html`).
2. Abrir `ios/BreathShaper.xcodeproj` con Xcode 16 o posterior, elegir vuestro equipo en *Signing & Capabilities* y ejecutar.
3. En la app: conectar el Travel Clarinet por USB, o buscarlo por Bluetooth, y pulsar **Iniciar**.
4. En la app de sintetizador: elegir **Breath Shaper** como entrada MIDI, y no el instrumento.

## Qué comprobar primero

- **Bluetooth** con un instrumento real: buscar, conectar, tocar, apagarlo y volver a encenderlo.
- **USB**, con el adaptador de Lightning a USB de Apple en los modelos antiguos.
- **Tocar mucho rato en otra app**, también con la pantalla apagada: iOS suspende las apps que no se ven. Breath Shaper reproduce silencio para seguir activa.
- **Notas dobles** por USB, si la app de sintetizador escucha todas las entradas a la vez.

## Para usar solo el motor

`BreathShaper/Engine.swift` basta: velocidad, soplo, espera al ataque, filtro y transposición, sin ninguna clase de iOS. El ejemplo está en la [versión inglesa](README.md#only-the-engine). El resultado es idéntico al de la versión de escritorio, mensaje por mensaje: lo comprueba `test/run.sh`.

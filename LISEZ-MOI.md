# Breath Shaper 2.1

Mise en forme du souffle et de la vélocité **pour tous les contrôleurs à vent MIDI**.

Conçu avec et pour la Travel Clarinet d'Odisei. Il fonctionne avec tout contrôleur qui envoie le souffle sur un CC MIDI.

```
contrôleur à vent  →  Breath Shaper  →  port MIDI virtuel  →  votre DAW / instruments virtuels
```

**[Télécharger la dernière version](../../releases/latest)** Sous *Assets*, prenez `Breath-Shaper-x.y.z-Windows-Linux.zip` ou `Breath-Shaper-x.y.z-macOS.zip`.

Autres langues : [English](README.md) · [Español](LEEME.md)

## Pourquoi

La plupart des instruments virtuels et des presets sont pensés pour le clavier. Ils réagissent à la **vélocité** et ignorent le **souffle** (CC2). Avec un contrôleur à vent, cela pose deux problèmes :

- Les notes attaquées doucement, surtout les détachés, arrivent avec une vélocité très faible : elles sonnent trop faiblement ou ne s'entendent pas du tout.
- Le remède habituel est une **vélocité fixe**. Toutes les notes deviennent jouables, mais toutes les attaques sonnent pareil : on perd l'accent.

Breath Shaper garde la vélocité variable, donc vous gardez l'accent. Il lui donne en plus un minimum (la **base**) et une courbe. Il retravaille aussi le souffle (plage, courbe, lissage) et peut le recopier vers l'Expression (CC11), le Volume (CC7) ou l'aftertouch pour les instruments qui ignorent le CC2.

## Contenu du paquet

Il y a deux téléchargements, l'un pour Windows et Linux, l'autre pour macOS. Les deux contiennent aussi les scripts pour DAW et les modes d'emploi en anglais, français et espagnol.

| Fichier | Rôle |
|---|---|
| `Breath Shaper.exe` | Application Windows 10/11 (64 bits). Rien à installer. |
| `breath-shaper-linux-x86_64` | Application Linux (64 bits). |
| `Breath Shaper.app` | Application macOS 13 ou plus récent (Apple silicon et Intel). |
| `breath-shaper-macos` | Le même programme Mac sans l'emballage d'application, à lancer depuis le Terminal. |
| `daw-scripts/Breath Shaper (Logic Scripter).js` | Le même traitement directement dans **Logic Pro** (Mac), sans application ni port virtuel. |
| `daw-scripts/Breath Shaper.jsfx` | Le même traitement directement dans **REAPER** (Windows, Mac, Linux), sans application ni port virtuel. |
| `app/` (GitHub) | Code source (Go), pour les développeurs. |

## Installation

### Windows 11 (version 24H2 ou plus récente, à jour)

Windows 11 contient désormais des ports MIDI virtuels (« loopbacks ») : **il n'y a rien d'autre à installer**.

1. Copiez `Breath Shaper.exe` où vous voulez, par exemple dans vos Documents.
2. Double-cliquez dessus. La première fois, Windows peut afficher « Windows a protégé votre ordinateur », parce que l'application n'est pas signée : cliquez sur **Informations complémentaires › Exécuter quand même**.
3. Deux fenêtres s'ouvrent : une petite fenêtre noire (laissez-la ouverte pendant que vous jouez, fermez-la pour arrêter) et la fenêtre de Breath Shaper.
4. **Entrée** : choisissez votre instrument (par exemple *Travel Clarinet*). **Sortie** : choisissez **Default App Loopback (A)**. Cliquez sur **Démarrer**.
5. Dans votre DAW, activez l'entrée **Default App Loopback (B)** et désactivez l'instrument lui-même (voir *Réglage du DAW* plus bas).

Si *Default App Loopback (A)* et *(B)* n'apparaissent pas dans la liste, installez les **Windows MIDI Services Tools**, gratuits, de Microsoft (https://microsoft.github.io/MIDI/). Ouvrez ensuite l'application **MIDI Settings** et créez le loopback par défaut. Si ce n'est pas possible, utilisez loopMIDI comme sous Windows 10.

### Windows 10 (ou Windows 11 sans loopbacks)

1. Installez **loopMIDI** (gratuit, de Tobias Erichsen : https://www.tobias-erichsen.de/software/loopmidi.html), lancez-le et créez un port nommé *Breath Shaper*.
2. Lancez `Breath Shaper.exe` comme ci-dessus. Entrée : votre instrument. Sortie : le port loopMIDI *Breath Shaper*. Cliquez sur **Démarrer**.
3. Dans votre DAW, activez le port loopMIDI *Breath Shaper* en entrée et désactivez votre instrument.

Sous Windows 10, un port MIDI ne peut en général être ouvert que par un seul programme à la fois. Votre DAW ne doit donc pas ouvrir l'instrument lui-même, sinon Breath Shaper ne pourra pas l'ouvrir.

### Linux

1. Rendez le fichier exécutable : `chmod +x breath-shaper-linux-x86_64`, puis lancez-le : `./breath-shaper-linux-x86_64`.
2. La fenêtre s'ouvre dans Chrome, Chromium ou Edge si l'un d'eux est installé, sinon dans votre navigateur par défaut.
3. **Entrée** : votre instrument. **Sortie** : **Breath Shaper (virtual output)**. Cliquez sur **Démarrer**.
4. Dans votre DAW, utilisez l'entrée MIDI **Breath Shaper Out**. C'est un port du séquenceur ALSA : REAPER et Bitwig voient directement les ports ALSA. Pour les applications qui ne connaissent que JACK, il faut relier le port à JACK (PipeWire le fait en général ; sinon, utilisez a2jmidid).

### macOS (13 Ventura ou plus récent, Apple silicon ou Intel)

Breath Shaper crée son propre port MIDI virtuel : **rien d'autre à installer** (pas de bus IAC).

1. Décompressez le téléchargement et placez **Breath Shaper.app** dans votre dossier Applications.
2. La première fois, macOS bloque l'application car elle n'est pas notarisée par Apple :
   - **macOS 15 Sequoia et plus récent** : double-cliquez sur l'application, puis fermez le message. Ouvrez **Réglages Système › Confidentialité et sécurité**, descendez jusqu'à *« Breath Shaper » a été bloqué* et cliquez sur **Ouvrir quand même**, puis confirmez.
   - **macOS 13 et 14** : clic droit (ou Ctrl-clic) sur l'application, choisissez **Ouvrir**, puis cliquez sur **Ouvrir**.
   - Ou, dans le Terminal : `xattr -dr com.apple.quarantine "/Applications/Breath Shaper.app"`.
3. La fenêtre s'ouvre dans Chrome ou Edge si l'un d'eux est installé, sinon dans Safari. L'application n'a pas d'icône dans le Dock : cliquez sur **Quitter** dans la fenêtre pour l'arrêter. Si vous fermez la fenêtre, rouvrez l'application pour la retrouver.
4. **Entrée** : votre instrument. **Sortie** : **Breath Shaper (virtual output)**. Cliquez sur **Démarrer**.
5. Dans votre DAW, utilisez l'entrée MIDI **Breath Shaper Out** et désactivez l'instrument lui-même (voir *Réglage du DAW* ci-dessous). Logic Pro voit automatiquement les nouvelles entrées MIDI.

`breath-shaper-macos` est le même programme pour le Terminal : `./breath-shaper-macos` (Ctrl+C pour l'arrêter).

Vous pouvez aussi vous passer de l'application : dans **Logic Pro**, utilisez le script Scripter, dans **REAPER** le script JSFX (voir *Directement dans votre DAW*).

### Android et iOS

Pas encore disponible.

## La fenêtre

### Ports MIDI

- **Entrée** : votre contrôleur à vent.
- **Sortie** : le port virtuel que votre DAW lira.
- **Démarrer / Redémarrer** : connecte. **Arrêter** : déconnecte. Le voyant vert indique que tout tourne.
- Les réglages sont enregistrés automatiquement. La fois suivante, Breath Shaper redémarre avec les mêmes ports.

### Souffle

| Réglage | Neutre | Effet |
|---|---|---|
| CC souffle en entrée | 2 | CC sur lequel l'instrument envoie le souffle (Travel Clarinet : 2). |
| CC souffle en sortie | 2 | CC envoyé au DAW. Gardez 2 (Breath), sauf si un instrument en attend un autre. |
| Entrée min 🟢 | 0 | Un souffle sous cette valeur compte comme du silence. Montez-la pour ignorer une petite fuite ou du bruit. |
| Entrée max 🟢 | 127 | Souffle qui donne la sortie maximale. Baissez-la si vous n'atteignez jamais le haut sans forcer. |
| Courbe | 1,00 | 1 = inchangé. Sous 1, un souffle doux donne déjà plus ; au-dessus de 1, il faut souffler plus fort. |
| Sortie min | 0 | Gardez 0 pour que le son puisse se fermer complètement. |
| Sortie max | 127 | Baissez-la pour limiter le niveau ou la brillance maximum. |
| Lissage (ms) | 0 | Adoucit les variations rapides du souffle. Ne retarde pas la vélocité. |
| Envoyer aussi en CC11 / CC7 / aftertouch | désactivé | Recopie le souffle retravaillé pour les instruments qui ignorent le CC2. Le CC7 fait varier le volume de la piste : mieux vaut en général le laisser décoché. |

Le lien **Remettre le souffle au neutre** remet tous ces réglages à leur valeur neutre : le souffle passe alors sans modification.

### Vélocité : trois modes, trois couleurs

| Mode | Couleur | Effet |
|---|---|---|
| Vélocité de l'instrument, remodelée | 🔵 bleu | Garde la vélocité de votre instrument (l'accent) et la remodèle avec min, max et courbe. |
| Vélocité fixe | 🟠 orange | Toutes les notes ont la même vélocité. |
| Vélocité tirée du souffle | 🟢 vert | La vélocité est la valeur du souffle au moment où la note démarre, ramenée entre min et max. |

Les points de couleur à côté de chaque réglage indiquent les modes qui l'utilisent. Les réglages que le mode choisi n'utilise pas passent en gris.

| Réglage | Utilisé par | Effet |
|---|---|---|
| Valeur fixe | 🟠 | Vélocité de toutes les notes en mode fixe. |
| Vélocité min (base) | 🔵 🟢 | Aucune note ne sera plus douce. **C'est le principal remède aux attaques trop faibles ou muettes.** |
| Vélocité max | 🔵 🟢 | Aucune note ne sera plus forte. |
| Courbe de vélocité | 🔵 🟢 | 1 = linéaire. Sous 1, un jeu modéré donne déjà des vélocités fortes. |

Entrée min et Entrée max (🟢) servent aussi à *Vélocité tirée du souffle*.

**Bon point de départ :** souffle au neutre, *Vélocité tirée du souffle* ou *Vélocité de l'instrument, remodelée*, Vélocité min autour de 8–20, Courbe de vélocité autour de 0,75. Jouez des détachés doux et montez Vélocité min jusqu'à ce qu'aucune note ne soit trop faible. Arrêtez-vous avant que les notes douces sonnent toutes pareil.

**Attaque plus douce :** la courbe et le lissage changent aussi le caractère d'un patch. Avec un peu de lissage (et une courbe de souffle au-dessus de 1), un son très percussif prend une attaque plus lente, façon pad, tandis que les sons rapides et précis restent parfaits pour le staccato.

### Contrôle

La fenêtre affiche le souffle reçu et envoyé, la vélocité de la dernière note (reçue → envoyée) et les courbes : le souffle en orange, la vélocité dans la couleur du mode choisi.

## Réglage du DAW

Le principe est le même partout :

1. Activez **l'autre côté** du port virtuel comme entrée MIDI : *Default App Loopback (B)*, le port loopMIDI, ou *Breath Shaper Out* sous macOS et Linux.
2. **Désactivez l'instrument lui-même** dans le DAW. Sinon, chaque note arrive deux fois : une fois brute et une fois retravaillée.

Les noms de menus peuvent varier un peu selon les versions et la langue.

- **Ableton Live** : *Settings › Link, Tempo & MIDI*. Dans *MIDI Ports*, activez **Track** pour l'entrée du port virtuel et désactivez-le pour votre instrument. Les instruments de Live ne réagissent pas d'eux-mêmes au CC2 : assignez le CC2 en mode MIDI Map (Ctrl/Cmd+M) ou utilisez l'option *Envoyer aussi en CC11*.
- **Bitwig Studio** : *Settings › Controllers*. Ajoutez un *Generic MIDI Keyboard* dont l'entrée est le port virtuel, et supprimez celui qui utilise votre instrument.
- **Cubase / Nuendo** : *Studio › Studio Setup › MIDI Port Setup*. Décochez *In 'All MIDI Inputs'* pour votre instrument et laissez-le coché pour le port virtuel.
- **FL Studio** : *Options › MIDI settings*. Activez le port virtuel dans la liste des entrées et désactivez votre instrument.
- **Logic Pro (Mac)** : utilisez soit le script Scripter ci-dessous (aucun réglage de port n'est nécessaire), soit l'application : dans *Logic Pro › Réglages › MIDI › Entrées*, laissez **Breath Shaper Out** activé et désactivez votre instrument.
- **REAPER** : utilisez le script JSFX, ou *Options › Preferences › MIDI Inputs* : activez le port virtuel et désactivez votre instrument.
- **Reason** : *Édition › Préférences › MIDI*. Faites pointer le clavier ou la surface qui utilisait votre instrument vers le port virtuel, et décochez votre instrument dans les *Entrées MIDI simples*.
- **Studio One** : *Options (Mac : Preferences) › External Devices*. Ajoutez un nouveau clavier qui reçoit du port virtuel, et supprimez ou désactivez celui qui utilise votre instrument.

## Directement dans votre DAW (sans application ni port virtuel)

### Logic Pro : Scripter

1. Sur la piste d'instrument logiciel, cliquez sur un emplacement **MIDI FX** et choisissez **Scripter**.
2. Cliquez sur **Open Script in Editor**, remplacez tout par le contenu de `Breath Shaper (Logic Scripter).js`, puis cliquez sur **Run Script**.
3. Enregistrez-le comme preset Scripter pour le réutiliser. Tous les réglages de l'application sont disponibles, sauf le lissage.

### REAPER : JSFX

1. *Options › Show REAPER resource path in explorer/finder*, puis copiez `Breath Shaper.jsfx` dans le dossier **Effects**.
2. Sur la piste de l'instrument, ajoutez **JS: Breath Shaper** comme premier effet, avant l'instrument, ou comme effet d'entrée.

Les deux scripts ont été testés par un utilisateur dans Logic Pro 13 et REAPER 7 sur un Mac Apple Silicon : leurs résultats correspondent exactement à ceux de l'application. Vos retours sont les bienvenus.

## Dépannage

- **Pas de son, rien ne bouge dans Contrôle** : vérifiez que l'entrée est bien votre instrument et que Breath Shaper est démarré (voyant vert). Sous Windows 10, fermez le DAW, lancez d'abord Breath Shaper, puis le DAW.
- **« cannot open input »** : un autre programme utilise l'instrument (souvent le DAW). Désactivez-le dans ce programme, ou fermez-le.
- **Notes doublées, effet de flanger** : le DAW reçoit encore l'instrument directement. Désactivez-le dans le DAW.
- **La fenêtre a été fermée** : relancez Breath Shaper. Il affiche la fenêtre de la copie déjà en marche.
- **Fichier de réglages** : Windows `%AppData%\Breath Shaper\settings.json`, Linux `~/.config/Breath Shaper/settings.json`, macOS `~/Library/Application Support/Breath Shaper/settings.json`.

## Notes techniques

- Tous les autres messages (note off, pitch bend, autres CC, changements de programme…) passent sans modification. Les SysEx ne passent pas.
- Les valeurs de souffle ne sont envoyées que lorsqu'elles changent.
- *Vélocité tirée du souffle* utilise la dernière valeur de souffle reçue avant la note, sans lissage.
- La fenêtre est une page locale (`http://127.0.0.1:47290`). Elle n'accepte aucune connexion venant d'autres ordinateurs ou de sites web.

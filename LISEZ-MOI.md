# Breath Shaper 2.2

Mise en forme du souffle et de la vélocité **pour tous les contrôleurs à vent MIDI**.

Conçu avec et pour la Travel Clarinet d'Odisei. Il fonctionne avec tout contrôleur qui envoie le souffle sur un CC MIDI.

```
contrôleur à vent  →  Breath Shaper  →  port MIDI virtuel  →  votre DAW / instruments virtuels
```

**[Télécharger la dernière version](../../releases/latest)** Sous *Assets*, prenez le fichier de votre système : `Windows`, `Linux`, `macOS` ou `Android`. S'il en manque un, sa dernière version se trouve dans les [versions précédentes](../../releases).

Autres langues : [English](README.md) · [Español](LEEME.md)

<img src="docs/breath-shaper-fr.png" width="640" alt="La fenêtre de Breath Shaper : ports MIDI, réglages enregistrés, hauteur, souffle, vélocité, filtre de sortie et contrôle">

## Nouveautés de la version 2.2

- **Windows 11 (25H2 ou plus récent) : Breath Shaper crée son propre port MIDI.** loopMIDI n'est plus nécessaire.
- **Instruments Bluetooth sous Windows**, sans autre programme.
- **Application Android** (USB et Bluetooth).
- **Attente à l'attaque** : les notes détachées reçoivent la force de la vraie attaque, au lieu d'une valeur presque aléatoire, et les notes parasites en fin de note disparaissent.
- **18 exemples** comme points de départ (piano, basse, vent, cordes, synthé…), et **vos propres réglages enregistrés** sous forme de boutons, un par son.
- **Octave et transposition**.
- **Canal et filtre de sortie** : choix du canal MIDI, blocage des notes, des changements de programme, du pitch bend, de l'aftertouch ou de numéros de CC.

## Pourquoi

La plupart des instruments virtuels et des presets sont pensés pour le clavier. Ils réagissent à la **vélocité** et ignorent le **souffle** (CC2). Avec un contrôleur à vent, cela pose deux problèmes :

- Les notes attaquées doucement, surtout les détachés, arrivent avec une vélocité très faible : elles sonnent trop faiblement ou ne s'entendent pas du tout.
- Le remède habituel est une **vélocité fixe**. Toutes les notes deviennent jouables, mais toutes les attaques sonnent pareil : on perd l'accent.

Breath Shaper garde la vélocité variable, donc vous gardez l'accent. Il lui donne en plus un minimum (la **base**) et une courbe. Il retravaille aussi le souffle (plage, courbe, lissage) et peut le recopier vers l'Expression (CC11), le Volume (CC7) ou l'aftertouch pour les instruments qui ignorent le CC2.

## Contenu du paquet

Il y a un téléchargement par système. Ceux pour ordinateur contiennent aussi les scripts pour DAW et les modes d'emploi en anglais, français et espagnol.

| Fichier | Rôle |
|---|---|
| `Breath Shaper.exe` | Application Windows 10/11 (64 bits). Rien à installer. |
| `Windows.Devices.Midi2.dll` | Logiciel MIDI de Microsoft, nécessaire au port de Breath Shaper sous Windows 11. À garder à côté de `Breath Shaper.exe`. |
| `Breath-Shaper-x.y.z-Android.apk` | Application pour Android 8 ou plus récent. |
| `breath-shaper-linux-x86_64` | Application Linux (64 bits). |
| `Breath Shaper.app` | Application macOS 13 ou plus récent (Apple silicon et Intel). |
| `breath-shaper-macos` | Le même programme Mac sans l'emballage d'application, à lancer depuis le Terminal. |
| `daw-scripts/Breath Shaper (Logic Scripter).js` | Le même traitement directement dans **Logic Pro** (Mac), sans application ni port virtuel. |
| `daw-scripts/Breath Shaper.jsfx` | Le même traitement directement dans **REAPER** (Windows, Mac, Linux), sans application ni port virtuel. |
| `app/` (GitHub) | Code source (Go), pour les développeurs. |

## Installation

### Windows 11 (version 25H2 ou plus récente)

Breath Shaper crée son propre port MIDI : **il n'y a rien d'autre à installer**.

1. Décompressez le téléchargement où vous voulez, par exemple dans vos Documents. Gardez `Breath Shaper.exe` et `Windows.Devices.Midi2.dll` ensemble.
2. Double-cliquez sur `Breath Shaper.exe`. La première fois, Windows peut afficher « Windows a protégé votre ordinateur », parce que l'application n'est pas signée : cliquez sur **Informations complémentaires › Exécuter quand même**.
3. Deux fenêtres s'ouvrent : une petite fenêtre noire (laissez-la ouverte pendant que vous jouez, fermez-la pour arrêter) et la fenêtre de Breath Shaper.
4. **Entrée** : choisissez votre instrument (par exemple *Travel Clarinet*). **Sortie** : choisissez **Breath Shaper (virtual output)**. Cliquez sur **Démarrer**.
5. Lancez **ensuite** votre DAW : la plupart ne cherchent les ports MIDI qu'à leur démarrage. Activez l'entrée **Breath Shaper** et désactivez l'instrument lui-même (voir *Réglage du DAW* plus bas).

Pour connaître votre version de Windows, appuyez sur Windows+R, tapez `winver` et validez.

Ce port utilise une **version préliminaire** du nouveau logiciel MIDI de Microsoft (Windows MIDI Services), que Microsoft permet de fournir avec les applications en attendant qu'il fasse partie de Windows. Si le MIDI ne marche plus dans aucun programme, redémarrez l'ordinateur et installez les dernières mises à jour de Windows : Microsoft a corrigé un défaut qui pouvait bloquer le MIDI quand un programme fermait son port.

### Windows 10, ou Windows 11 plus ancien

1. Installez **loopMIDI** (gratuit, de Tobias Erichsen : https://www.tobias-erichsen.de/software/loopmidi.html), lancez-le et créez un port nommé *Breath Shaper*.
2. Lancez `Breath Shaper.exe` comme ci-dessus. Entrée : votre instrument. Sortie : le port loopMIDI *Breath Shaper*. Cliquez sur **Démarrer**.
3. Dans votre DAW, activez le port loopMIDI *Breath Shaper* en entrée et désactivez votre instrument.

Sous Windows 11, les ports « loopback » de Windows conviennent aussi si vous les avez : sortie **Default App Loopback (A)** dans Breath Shaper, entrée **Default App Loopback (B)** dans le DAW.

Sous Windows 10, un port MIDI ne peut en général être ouvert que par un seul programme à la fois. Votre DAW ne doit donc pas ouvrir l'instrument lui-même, sinon Breath Shaper ne pourra pas l'ouvrir.

### Bluetooth sous Windows

Windows ne montre pas les instruments MIDI Bluetooth à la plupart des logiciels de musique : Breath Shaper s'y connecte donc lui-même. L'ordinateur doit avoir le Bluetooth ; il n'est pas nécessaire d'associer l'instrument dans les paramètres de Windows.

1. Allumez l'instrument et déconnectez-le de votre téléphone, de votre tablette et de toute autre appli.
2. Cliquez sur **Chercher un instrument Bluetooth**. Après quelques secondes, il apparaît dans la liste **Entrée**, avec « (Bluetooth) » après son nom.
3. Cliquez sur **Démarrer** et attendez le voyant vert.

L'instrument reste dans la liste pour les fois suivantes. S'il s'éteint ou s'éloigne trop, Breath Shaper arrête les notes en cours et se reconnecte à son retour. Le Bluetooth ajoute un petit retard : pour enregistrer, le câble USB est plus sûr. Testé avec la Travel Clarinet sous Windows 11.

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

**Instruments Bluetooth** : connectez-les d'abord dans **Configuration audio et MIDI** (dans *Applications › Utilitaires*). Ils apparaissent ensuite dans la liste **Entrée** comme les autres.

`breath-shaper-macos` est le même programme pour le Terminal : `./breath-shaper-macos` (Ctrl+C pour l'arrêter).

Vous pouvez aussi vous passer de l'application : dans **Logic Pro**, utilisez le script Scripter, dans **REAPER** le script JSFX (voir *Directement dans votre DAW*).

### Android (8 ou plus récent)

1. Sur votre téléphone ou votre tablette, téléchargez `Breath-Shaper-x.y.z-Android.apk` et ouvrez-le. Android demande l'autorisation d'installer des applis depuis cette source (votre navigateur ou gestionnaire de fichiers), car l'application ne vient pas du Play Store.
2. Branchez l'instrument avec un câble USB, ou touchez **Chercher un instrument Bluetooth**. Choisissez-le en **Entrée**, gardez **Breath Shaper (virtual output)** en sortie et touchez **Démarrer**.
3. Dans votre appli de musique, choisissez **Breath Shaper** comme entrée MIDI. Breath Shaper continue de tourner en arrière-plan.

Testé avec **BandLab**. **Cubasis** ne convient pas : il ne voit pas les ports MIDI des autres applis. L'application n'a pas besoin d'Internet et n'envoie rien.

### iOS

Pas encore disponible.

## La fenêtre

### Ports MIDI

- **Entrée** : votre contrôleur à vent.
- **Sortie** : le port virtuel que votre DAW lira.
- **Chercher un instrument Bluetooth** (Windows et Android) : l'ajoute à la liste des entrées.
- **Démarrer / Redémarrer** : connecte. **Arrêter** : déconnecte. Le voyant vert indique que tout tourne.
- Les réglages sont enregistrés automatiquement. La fois suivante, Breath Shaper redémarre avec les mêmes ports.

### Réglages enregistrés et exemples

- **Partir d'un exemple** : choisissez le type de son que vous jouez (piano, basse électrique, vent, cordes, nappe…). Breath Shaper charge des réglages qui lui conviennent. En Bluetooth, les notes attendent un peu moins, pour compenser le retard. Les exemples sont des points de départ : essayez-en plusieurs et ajustez **à l'oreille**.
- **Enregistrer** : tapez un nom et appuyez sur **Enregistrer**. Vos réglages deviennent un bouton, un par son. Après un changement, appuyez sur **Mettre à jour** pour le garder.
- **Neutre** : le souffle et la vélocité passent sans modification. À utiliser avec les synthés déjà conçus pour les instruments à vent. Même là, l'exemple *Presets pour contrôleurs à vent* vaut un essai : beaucoup d'entre eux réagissent mieux ainsi.

### Hauteur

- **Octave** : monte ou descend tout, par exemple −2 pour une basse électrique. Enregistrée avec chaque son.
- **Quand vous jouez un do, on entend** : transpose tout, par exemple en si♭ pour lire une partition de clarinette en si♭. Ce choix ne change pas quand vous changez de son.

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
| Attente à l'attaque (ms) | 🔵 🟠 🟢 | Retient la première note quelques millisecondes, le temps que le souffle montre la vraie force de l'attaque. 0 = désactivé. |

**Pourquoi attendre ?** Un contrôleur à vent envoie souvent la note alors que le souffle démarre à peine : la vélocité d'une note détachée est alors presque aléatoire. Avec une attente de 5 à 15 ms, Breath Shaper donne à la note la force de la vraie attaque, et supprime les petites notes parasites que certains contrôleurs envoient en fin de note. Les notes liées ne sont jamais retardées. Si le retard vous gêne, baissez cette valeur.

Entrée min et Entrée max (🟢) servent aussi à *Vélocité tirée du souffle*.

**Bon point de départ :** l'exemple le plus proche de votre son. Jouez ensuite des détachés doux : montez Vélocité min jusqu'à ce qu'aucune note ne soit trop faible, et arrêtez-vous avant que les notes douces sonnent toutes pareil. Si les attaques fortes et douces ne se distinguent pas assez, baissez Vélocité min ou montez la Courbe de vélocité.

**Attaque plus douce :** la courbe et le lissage changent aussi le caractère d'un patch. Avec un peu de lissage (et une courbe de souffle au-dessus de 1), un son très percussif prend une attaque plus lente, façon pad, tandis que les sons rapides et précis restent parfaits pour le staccato.

### Canal et filtre de sortie

- **Canal MIDI** : envoie tout sur un seul canal. Utile quand une appli écoute à la fois votre instrument et Breath Shaper et joue chaque note deux fois : réglez l'appli sur ce canal seulement.
- **Ne pas transmettre, venant de l'instrument** : bloque les notes, les changements de programme et de banque, le pitch bend, l'aftertouch ou les numéros de CC que vous indiquez (par exemple `1, 64, 102-119`).
- **Notes › sauf de… à…** : laisse passer une zone de notes. Bloquez toutes les notes pour n'envoyer que le souffle (par exemple pour jouer les notes sur un clavier), ou laissez passer votre vraie tessiture pour éliminer des notes graves parasites.
- **Exemples d'utilisateurs** : un Zefiro d'Artinoise qui n'envoie que le souffle, pendant que les notes viennent d'un autre instrument. Ou un pédalier dont les changements de programme modifiaient aussi les sons des plugins Cherry Audio : un seul filtre ici remplace un filtre dans chaque patch du logiciel de scène (Cantabile).
- La dernière note et le dernier autre message reçus s'affichent à cet endroit : vous voyez ainsi ce qu'envoie votre instrument.

### Contrôle

La fenêtre affiche le souffle reçu et envoyé, la vélocité de la dernière note (reçue → envoyée) et les courbes : le souffle en orange, la vélocité dans la couleur du mode choisi.

## Réglage du DAW

Le principe est le même partout :

1. Activez le port virtuel comme entrée MIDI : *Breath Shaper* sous Windows 11 et Android, *Breath Shaper Out* sous macOS et Linux, ou le port loopMIDI.
2. **Désactivez l'instrument lui-même** dans le DAW. Sinon, chaque note arrive deux fois : une fois brute et une fois retravaillée.

Les noms de menus peuvent varier un peu selon les versions et la langue.

- **Ableton Live** : *Settings › Link, Tempo & MIDI*. Dans *MIDI Ports*, activez **Track** pour l'entrée du port virtuel et désactivez-le pour votre instrument. Les instruments de Live ne réagissent pas d'eux-mêmes au CC2 : assignez le CC2 en mode MIDI Map (Ctrl/Cmd+M) ou utilisez l'option *Envoyer aussi en CC11*.
- **Bitwig Studio** : *Settings › Controllers*. Ajoutez un *Generic MIDI Keyboard* dont l'entrée est le port virtuel, et supprimez celui qui utilise votre instrument.
- **Cubase / Nuendo** : *Studio › Studio Setup › MIDI Port Setup*. Décochez *In 'All MIDI Inputs'* pour votre instrument et laissez-le coché pour le port virtuel.
- **FL Studio** : *Options › MIDI settings*. Activez le port virtuel dans la liste des entrées et désactivez votre instrument. Si un son ignore le souffle, cochez *Envoyer aussi en CC7* : un utilisateur le relie ainsi au volume.
- **GarageBand (Mac, 10.4 ou plus récent)** : *GarageBand › Réglages › Audio/MIDI*. Dans *Contrôleur MIDI*, choisissez **Breath Shaper Out**. Cette indication vient du guide d'Apple et n'a pas encore été essayée avec Breath Shaper : dites-nous si cela fonctionne.
- **Logic Pro (Mac)** : utilisez soit le script Scripter ci-dessous (aucun réglage de port n'est nécessaire), soit l'application : dans *Logic Pro › Réglages › MIDI › Entrées*, laissez **Breath Shaper Out** activé et désactivez votre instrument.
- **REAPER** : utilisez le script JSFX, ou *Options › Preferences › MIDI Inputs* : activez le port virtuel et désactivez votre instrument.
- **Reason** : *Édition › Préférences › MIDI*. Faites pointer le clavier ou la surface qui utilisait votre instrument vers le port virtuel, et décochez votre instrument dans les *Entrées MIDI simples*. Laissez *Envoyer aussi en CC7* décoché : dans Reason, il fait aussi varier le volume du métronome.
- **Studio One** : *Options (Mac : Preferences) › External Devices*. Ajoutez un nouveau clavier qui reçoit du port virtuel, et supprimez ou désactivez celui qui utilise votre instrument.

### Synthés et presets

La plupart des presets pour instruments à vent écoutent le CC2. Dans un synthé à macros (Serum 2, Vital, Massive…), assignez le CC2 à la macro qui ouvre le son, souvent la Macro 1 (« breath »).

Déjà joués avec Breath Shaper : Serum 2, Nefesynth1, Airtek, Analog V d'Arturia, et dans Reason : Objekt, Friktion, Radical Piano, Algoritm, Polytone, Thor, Europa, Grain et Subtractor.

## Directement dans votre DAW (sans application ni port virtuel)

Les scripts remodèlent le souffle et la vélocité comme l'application. Ils n'ont pas encore les nouveautés de la version 2.2 (attente à l'attaque, hauteur, réglages enregistrés, filtre).

### Logic Pro : Scripter

1. Sur la piste d'instrument logiciel, cliquez sur un emplacement **MIDI FX** et choisissez **Scripter**.
2. Cliquez sur **Open Script in Editor**, remplacez tout par le contenu de `Breath Shaper (Logic Scripter).js`, puis cliquez sur **Run Script**.
3. Enregistrez-le comme preset Scripter pour le réutiliser. Tous les réglages de souffle et de vélocité sont disponibles, sauf le lissage.

### REAPER : JSFX

1. *Options › Show REAPER resource path in explorer/finder*, puis copiez `Breath Shaper.jsfx` dans le dossier **Effects**.
2. Sur la piste de l'instrument, ajoutez **JS: Breath Shaper** comme premier effet, avant l'instrument, ou comme effet d'entrée.

Les deux scripts ont été testés par un utilisateur dans Logic Pro 13 et REAPER 7 sur un Mac Apple Silicon : leurs résultats correspondent exactement à ceux de la version 2.1 de l'application. Vos retours sont les bienvenus.

## Dépannage

- **Pas de son, rien ne bouge dans Contrôle** : vérifiez que l'entrée est bien votre instrument et que Breath Shaper est démarré (voyant vert). Sous Windows 10, fermez le DAW, lancez d'abord Breath Shaper, puis le DAW.
- **« cannot open input »** : un autre programme utilise l'instrument (souvent le DAW). Désactivez-le dans ce programme, ou fermez-le.
- **Notes doublées, effet de flanger** : le DAW reçoit encore l'instrument directement. Désactivez-le dans le DAW.
- **Le DAW ne montre pas « Breath Shaper »** (Windows 11) : vérifiez que la sortie est *Breath Shaper (virtual output)*. Après une mise à jour depuis la 2.1, elle reste sur loopMIDI tant que vous ne la changez pas. Redémarrez ensuite le DAW. Cherchez parmi les entrées MIDI : Breath Shaper n'est pas un plugin. Si la page indique que Breath Shaper ne peut pas créer son propre port, la raison est écrite sous les ports.
- **Bluetooth : rien trouvé** : allumez l'instrument, déconnectez-le de votre téléphone et de toute autre appli, puis relancez la recherche.
- **Une ancienne version s'ouvre** : cliquez d'abord sur **Quitter** dans sa fenêtre. Fermer la fenêtre avec la croix n'arrête pas le programme.
- **Le métronome de Reason suit le souffle** : décochez *Envoyer aussi en CC7*.
- **Autre problème sous Windows** : créez un fichier vide nommé `virtual-port.log` à côté de `Breath Shaper.exe`, relancez et reproduisez le problème. Breath Shaper y note ce qui se passe ; joignez-le à votre message.
- **La fenêtre a été fermée** : relancez Breath Shaper. Il affiche la fenêtre de la copie déjà en marche.
- **Fichier de réglages** : Windows `%AppData%\Breath Shaper\settings.json`, Linux `~/.config/Breath Shaper/settings.json`, macOS `~/Library/Application Support/Breath Shaper/settings.json`.

## Notes techniques

- Tous les autres messages (note off, pitch bend, autres CC, changements de programme…) passent sans modification, sauf si vous les bloquez. Les SysEx ne passent pas.
- Les valeurs de souffle ne sont envoyées que lorsqu'elles changent.
- *Vélocité tirée du souffle* utilise la dernière valeur de souffle reçue avant la note, sans lissage.
- La fenêtre est une page locale (`http://127.0.0.1:47290`). Elle n'accepte aucune connexion venant d'autres ordinateurs ou de sites web.

## Remerciements

À Shawn, Julien, MusicTeam365 et à toutes les personnes qui ont envoyé des idées, des tests et des retours. La connexion Bluetooth sous Windows suit l'ordre des étapes mis au point par [Perfect Bluetooth MIDI for Windows](https://github.com/mayerwin/Perfect-Bluetooth-MIDI-For-Windows) (Erwin Mayer, licence MIT). `Windows.Devices.Midi2.dll` fait partie de [Windows MIDI Services](https://aka.ms/midi) (Microsoft, licence MIT).

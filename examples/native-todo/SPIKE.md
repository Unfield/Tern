# Spike: Tern Native, Phase 0

> **Phase 1, Meilenstein 1.** Die wiederverwendbaren Teile liegen jetzt außerhalb von `examples/`: `@ternkit/tern/native`, `internal/layout`, `mobile` und `mobile/ios/TernNative`. Diese App benutzt sie nur noch. Aufbau, unterstützte Elemente und CSS sowie aktuelle Zahlen stehen in [docs/native](../../docs/native/README.md). Neu in der App: ein Tab mit 1000 Zeilen (eigener Scroll-View, nur sichtbare Zeilen haben Views), `bind:value` und `bind:checked`, SF Pro über CoreText.
>
> **Meilenstein 2.** `go tool tern native dev` startet die App im Dev-Host (Simulator, oder `-device ID -team TEAMID`) und lädt sie nach jedem Speichern in 55–90 ms neu, ohne nativen Build; das Bundle läuft dort in QuickJS. `go tool tern native build` (`-device -team TEAMID` für das iPhone) ersetzt `gen.sh` und `ios/build.sh`; die Einstellungen stehen in `tern.json`, `ios/NativeTodo/TernSetup.swift` übernimmt die Startargumente. `go tool tern native bundle -o core/bundle` erzeugt das Go-Bundle für die Tests in `core`. Siehe docs/native/.
>
> Starten (Meilenstein 1, jetzt mit `tern native build`): `go tool tern native build`, dann `xcrun simctl install booted dist/ios/iphonesimulator/Todos.app`. Startargumente: `-bench` (Messlauf: 500 Todos, danach die 1000 Zeilen mit Tippen, Häkchen und Scrollen über 8 s), `-demo` (Schritte für Screenshots), `-todos N`, `-rows N`, `-tab rows`, `-verbose`. Die `tern:`-Zeilen stehen in der Konsole und in `Documents/tern.log`.
>
> Gerätezahlen (iPhone 15 Pro) für Meilenstein 1: noch offen, das Gerät war beim Messen gesperrt. Der Release-Build ist installiert. Messen mit `xcrun devicectl device process launch --device <id> --terminate-existing --console land.tern.spike.nativetodo -bench`.
>
> Der Rest dieses Dokuments beschreibt Phase 0.

Ein Spike, kein Feature. Die Frage: Kann ganz normales Svelte 5 (HTML-Elemente und eine CSS-Teilmenge) als echte iOS-App laufen, mit UIKit-Views, ohne WebView und ohne JavaScript-Engine auf dem Gerät? Antwort: **Ja.** Eine Todo-App läuft im iOS-Simulator, dieselbe Komponente läuft unverändert im Browser.

## Was gebaut wurde

`src/App.svelte` ist eine gewöhnliche Komponente: `div`, `h1`, `p`, `span`, `ul/li`, `button`, `input` mit `value` und `oninput`, `{#each}` mit Keys und `{:else}`, `class:`-Direktiven, `$state`, `$derived`, `$props`, und ein `<style>`-Block mit Flex, `gap`, Padding, Margins, Farben, `border-radius`, `font-size`/`font-weight`, `text-decoration`. Kein `<View>`, kein `<Text>`, kein Import aus einem Native-Paket.

```
                     Build (Mac)                                         Gerät
 ┌──────────────┐   vite + svelte    ┌──────────────┐  Terns JS→Go   ┌─────────────────────────────────────────────┐
 │ App.svelte   │──customRenderer──▶ │ app.js       │──Compiler────▶ │ Go (gomobile, Ternnative.xcframework)       │
 │ (+ <style>)  │                    │ Svelte-      │  (internal/    │                                             │
 └──────┬───────┘                    │ Client-Lauf- │   native)      │  bundle   Svelte-Laufzeit + Renderer als Go │
        │ CSS (scoped, extrahiert)   │ zeit+Renderer│                │     │ Ops: create/insert/remove/setText/…   │
        └──────────────────────────▶ └──────────────┘                │     ▼                                       │
                                                       core/app.css  │  core     Spiegelbaum (html.Node)           │
                                                     ───────────────▶│     │ pdf.Layout: Kaskade, Block, Inline,   │
                                                                     │     ▼ Flex (Terns PDF-Layouter), Breite=Bildsch.│
                                                                     │  Views (box/button/input/text/rect, Frames) │
                                                                     │     │ Diff gegen letzten Stand              │
                                                                     └─────┼───────────────────────────────────────┘
                                                                           │ Patches (JSON): add/set/del/page
                                                                           ▼
                                                                     ┌─────────────────────────────────────────────┐
                                                                     │ Swift (ios/NativeTodo, ~350 Zeilen)         │
                                                                     │ UIScrollView ▸ UIView, UIControl (Button),  │
                                                                     │ UITextField, UILabel; Go-Fonts registriert  │
                                                                     └─────┬───────────────────────────────────────┘
                                                                           │ Ereignisse: click, input {value}, keydown {key}
                                                                           └──▶ Go (synchron, Main-Thread)
```

- `@ternkit/tern/native` (`packages/tern/src/native/renderer.ts`): ein Custom Renderer (`svelte/renderer`, Svelte 5.60.2) mit einfachen Objekten als Knoten. Er protokolliert jede Änderung als Operation; Go liest sie nach jedem `flushSync` ab. Er lässt Ereignisse wie im DOM aufsteigen.
- `src/native.js`: was Go aufruft (`mount`, `event`, `unmount`), drei Zeilen mit `createNativeApp`. `src/web.js` + `index.html`: dieselbe Komponente im Browser (`pnpm dev`).
- `build.mjs`/`gen.sh`: `buildNative` aus `@ternkit/tern/native/build` baut das Bundle mit Vite und `experimental.customRenderer` (`bind:value`/`bind:checked`/`bind:group` schreibt ein Präprozessor in Attribut plus Handler um), Terns Compiler macht daraus `core/bundle/native.go` (0 Probleme), das scoped CSS landet in `core/app.css`.
- `core/`: Spiegelbaum aus `html.Node`, Layout über `pdf.Layout` (neu, `pdf/native.go`), Views, Diff, Patches. `cmd/headless` treibt alles ohne Telefon und misst.
- `mobile/`: die gomobile-Schnittstelle (`Start`, `Event`, `Stats`, Fonts).
- `ios/`: XcodeGen-Projekt und drei Swift-Dateien plus `Demo.swift`. `ios/build.sh` baut alles (gen.sh, `go tool gomobile bind`, xcodegen, xcodebuild).

```bash
cd examples/native-todo
pnpm install && go run ./cmd/headless -v      # ohne Telefon
pnpm dev                                      # im Browser
ios/build.sh && xcrun simctl install booted ios/build/products/Debug-iphonesimulator/NativeTodo.app
xcrun simctl launch --console-pty booted land.tern.spike.nativetodo [-demo | -bench | -todos N]
```

### Was am Layouter geändert wurde

Wiederverwendet, nicht neu geschrieben. Nötig waren in `pdf/` rund 60 geänderte Zeilen und eine neue Datei (`native.go`, 200 Zeilen):

- `box.src` und `item.node`: Jedes gezeichnete Element weiß, zu welchem Element es gehört (`layouter.owner`). Mit `keepBoxes` gibt es auch für unsichtbare Elemente eine Box (Buttons ohne Hintergrund brauchen einen Frame).
- `pdf/native.go`: `NewLayout(css)`, `Layout.Lay(root, width)` liefert Items in CSS-Pixeln auf einer unendlich hohen Seite; ein kleines UA-Stylesheet für `button` und `input` (Dokumente blenden sie aus).
- Ein Style-Cache für lebende Bäume (`styler.cache`): Elemente mit gleichem Elternstil und gleichen Attributen behalten ihren berechneten Stil. Abgeschaltet, sobald ein Selektor von Geschwistern abhängt (`:first-child`, `+`, `~`).

### Zwei echte Fehler unterwegs

- **`native/js`: Iterieren über einen Proxy war quadratisch.** `Array.prototype.values` las bei jedem Schritt das ganze Array über den Proxy (jeder Zugriff ein Signal-Read). `{#each}` über ein `$state`-Array mit 500 Einträgen brauchte 56 ms pro Klick statt 3 ms. Behoben (Länge und ein Element pro Schritt, wie in der Spezifikation), mit Konformanzfall `iterate_proxy.js`. **Gehört unabhängig vom Spike auf `main`.**
- Der Renderer aus `spike/custom-renderer` nutzte Arrays mit `indexOf` für Geschwister: auch quadratisch. Hier eine doppelt verkettete Liste.

## Was funktioniert

Im Simulator (Xcode 27.2, eigenes Gerät „Tern Native Spike“, iPhone 17, iOS 27.2). Screenshots in `screenshots/`:

| | |
|---|---|
| `demo-0.png` | Start: drei Todos, eines erledigt (grüner Haken, durchgestrichen) |
| `demo-1.png` | „Milch kaufen“ getippt, Tastatur offen, Cursor am Ende |
| `demo-2.png` | Hinzugefügt, Feld geleert (Go hat `value=""` gepatcht) |
| `demo-3.png` | Zweites Todo abgehakt |
| `demo-4.png` | Filter „Erledigt“ |
| `demo-5.png` | Filter „Alle“, erstes Todo gelöscht |
| `bench-500.png` | 500 Todos |
| `web.jpg` | Dieselbe Komponente im Browser (Vite), nach Tippen + Enter |

- **Gleiche Komponente, zwei Ziele.** Browser und iOS sehen fast gleich aus; Abweichungen kommen von der Schrift (Go-Font nativ, System-UI im Browser).
- **Texteingabe bleibt nativ.** Das `UITextField` wird einmal erzeugt; Tastendrücke gehen als `input`-Ereignis nach Go, Svelte setzt `value`, Go schickt einen Patch, Swift setzt den Text nur, wenn er sich unterscheidet und keine Komposition (Marked Text) läuft. Der Cursor springt nicht („caret at end: true“ im Demo-Log). Enter kommt als `keydown {key: "Enter"}` an, wie im Browser.
- **Feingranulare Patches.** Abhaken: 3 Ops aus Svelte, 5 Patches (Kreis-Farbe, Haken-Label weg/da, Textfarbe, Durchstreichung, Zähler). Tippen: 1 Op, 1 Patch.
- **Layout aus dem PDF-Layouter**: Flex-Zeilen mit `flex: 1`, `gap`, `align-items: center`, Inline-Text mit Umbruch, Margins, Radien, Ränder, Durchstreichung als eigenes Rechteck.
- **Schrift exakt**: Go registriert die Go-Fonts beim Start in CoreText, dieselben Metriken wie beim Layout; Labels sitzen auf der berechneten Grundlinie.
- **Tastatur-Ausweichen** (Content-Inset), Buttons mit Druckzustand und `accessibilityLabel`/`.button`-Trait.

Die Demo (`-demo`) bedient die App über dieselben UIKit-Wege wie ein Finger (`sendActions(for: .touchUpInside)`, `insertText` auf dem Feld). Echte Touches über das Simulator-Panel waren in dieser Sitzung nicht freigegeben; das ist der einzige Teil, der nicht mit dem Finger geprüft ist.

## Zahlen

Mac: M4. Simulator: gleiche Maschine, arm64. Ein echtes iPhone wird für Go eher 1,5–2× langsamer sein; das fehlt noch.

### Start und Speicher (Release, Simulator, 3 Todos)

| | |
|---|---|
| Prozessstart → erster Frame (warm, 4 Starts) | **288–322 ms** |
| davon bis `didFinishLaunching` (dyld, Go-Init) | ~222 ms |
| `Start` in Go (Realm, Mount, Layout, Diff) | 1,5–2 ms |
| Fonts registrieren + 31 Patches anwenden | 11,6 ms |
| erster Start nach Installation | 1,85 s (Go-Mount 52 ms, kalte Caches) |
| Speicher (phys_footprint) nach erstem Frame | **20 MB** |
| 500 Todos: erster Frame / Speicher | 520 ms / **124 MB** (Go-Heap live 20 MB, Go-Sys 67 MB, Rest 3382 UIViews) |

### Größe (Release, Gerät arm64, unsigniert)

| | |
|---|---|
| App-Binary | **10,0 MB** |
| `.app` gezippt (≈ Download) | **3,9 MB** |
| davon Go | fast alles: die Swift-Seite sind vier kleine Dateien; im Binary sind `__gopclntab` allein 2,4 MB |

Zum Vergleich `spike/mobile` (WebView + ganzer Tern-Server mit SQLite, Accounts, Suche): 28 MB installiert, 10,6 MB gezippt. Native ist kleiner, aber es ist auch nur der Client. Der Go-Anteil wächst mit der Svelte-Laufzeit (~215 KiB JS → 760 KB Go-Quelltext) nicht mit der Zahl der Komponenten im selben Maß.

### Interaktion: Ereignis → Patches angewendet

| | Go gesamt | davon JS / Layout / Diff | Swift anwenden | Ops → Patches |
|---|---|---|---|---|
| Tippen, 3 Todos (Simulator, Debug) | 0,10–0,26 ms | 0,03 / 0,07 / 0,01 ms | 0,3 ms | 1 → 1 |
| Hinzufügen, 3 Todos | 0,7 ms | 0,48 / 0,16 / 0,02 ms | 12,9 ms¹ | 42 → 10 |
| Abhaken, 3 Todos | 0,3–0,4 ms | | 0,6 ms | 3 → 5 |
| Filter wechseln, 3 Todos | 0,3–2 ms | | 0,4–2,3 ms | 5–77 → 17 |
| Abhaken, 500 Todos (Simulator, Release, Median von 20) | 8,8 ms | | 1,2 ms | 3 → 5 |
| Tippen, 500 Todos (Median von 12) | 7,6 ms | | 1,3 ms | 1 → 1 |
| Abhaken, 500 Todos (Mac, headless, warm) | 8,6 ms | 0,6 / 6,4 / 1,5 ms | – | 3 → 5 |
| Erstes von 500 löschen (Mac, headless) | 12 ms | 3,7 / 7,4 / 1,0 ms | – | 2 → 1310 |

¹ Erste Erzeugung von UIControl/Label-Klassen; danach unter 1 ms.

Zum Vergleich Node (V8) mit demselben Bundle: Hinzufügen bei 500 Todos 0,6 ms; Terns kompiliertes Go 2,8 ms (nach dem Proxy-Fix, vorher 56 ms).

### Scrollen

500 Todos (3382 Views, flach in einem `UIScrollView`), programmatisch 32 786 pt hinunter und wieder hinauf in 8 s, ein Schritt pro Display-Refresh: **480 Frames, 0 verpasst, schlechtester Frame 16,7 ms** (60 Hz). Scrollen berührt Go nicht: Es sind reine UIKit-Views. Mit Finger und Simulator-Physik nicht gemessen; auf dem Gerät mit 120 Hz nicht gemessen.

`spike/mobile` hat keine Scroll- oder Interaktionszahlen; dort steht nur „Scrollen auf langen Listen nicht probiert“.

## Was nicht funktioniert (ehrlich)

- **Layout ist nicht inkrementell.** Jedes Ereignis legt den ganzen Baum neu aus. Bei 3 Todos egal (0,1–0,5 ms), bei 500 sind es 6–8 ms: Tippen in einer langen Liste kostet einen halben Frame. Nötig: Dirty-Flags pro Teilbaum und/oder Virtualisierung (nur sichtbare Zeilen auslegen und als Views halten, wie `FlatList`). Die 3382 Views für 500 Zeilen kosten außerdem ~60 MB.
- **Flache View-Hierarchie.** Alle Views liegen absolut im Scroll-Content. Das erste von 500 Todos zu löschen verschiebt alles darunter: 1310 Patches. Verschachtelte Views mit relativen Frames würden das auf ~500 senken und sind ohnehin nötig für Clipping (`overflow`), Accessibility-Gruppen und Animationen.
- **`bind:value` geht nicht.** Svelte lehnt `bind:` auf Elementen bei Custom Renderern beim Kompilieren ab. `value` + `oninput` geht in beiden Welten. Ohne Änderung an Svelte bleibt das so; für Tern UI (alle Eingabefelder nutzen `bind:`) ist das ein echter Bruch.
- **Schriften.** Gemessen wird mit den eingebauten Go-Fonts, deshalb sieht die App nicht nach iOS aus. Systemschrift (SF Pro) würde verlangen, dass Go über eine Brücke CoreText misst (Rückruf aus dem Layout) oder dass die App eigene TTF-Dateien mitbringt (`pdf.Options.Fonts` kann das). CFF-OpenType geht nicht.
- **IME/Autokorrektur**: Komposition wird abgewartet (`markedTextRange`), aber mit japanischer/chinesischer Eingabe nicht getestet. Autokorrektur ersetzt Text ohne `editingChanged`-Probleme, nicht systematisch getestet.
- **Accessibility**: nur Buttons haben Label und Trait; Texte sind einzelne Labels pro Zeile/Lauf, keine Gruppen, keine Rollen aus HTML (`h1` → Header-Trait fehlt), keine Reihenfolge außer Paint-Order.
- **Gesten, Scroll-Physik, Navigation, Bilder**: nur Tap und eine Root-Scroll-View. Kein `overflow: scroll` innen, kein Swipe-to-delete, kein Long-Press, keine Seitennavigation, keine `<img>` (der Layouter kann Bilder, die Brücke nicht), keine Animationen/Transitions (Svelte lehnt sie bei Custom Renderern ab).
- **CSS-Teilmenge** des PDF-Layouters: kein `position`, kein `grid` (als Block), keine Schatten, kein `opacity`, keine `:hover`/`:active`/`:focus`-Zustände, keine Media Queries für Bildschirmbreite, keine `transform`. Nur ein Radius pro View (UIKit), Ränder auf allen Seiten gleich.
- **Kein Dark Mode, keine Safe-Area-Variablen, keine Rotation** (Layout bekommt die Breite nur beim Start).
- **Android**: nicht angefasst. Go und gomobile können es; es braucht eine zweite Host-Schicht (Views + Brücke) in Kotlin.

## Risiken

- **Svelte-API-Stabilität.** `experimental.customRenderer` ist experimentell. Die Grenzen (`bind:`, Transitions, `{@html}`, `<svelte:window>`) liegen im Compiler, nicht bei uns.
- **Wo Go läuft.** Hier: synchron auf dem Main-Thread, für die Dauer jedes Aufrufs (Swift ruft `TernnativeEvent`, Go läuft auf diesem Thread, Patches kommen zurück, Swift wendet an). Vorteil: keine Synchronisation, kein Flackern, Eingabe und Patch im selben Runloop-Durchgang. Der GC läuft nebenläufig auf eigenen Threads; Stop-the-World-Pausen sind kurz (gctrace: ~0,03 ms) und treffen den Main-Thread nur, solange er gerade in Go ist. Teurer sind GC-Assists während eines Aufrufs (Allokation im Layout: ~20 MB pro Lauf bei 500 Zeilen). Wenn Layout inkrementell wird, ist das klein; sonst muss Go auf einen Hintergrund-Thread mit einer Patch-Queue, und dann braucht Texteingabe eine Versionsnummer gegen Rennen.
- **Binary-Größe.** 10 MB für ein Todo-Beispiel ist okay (RN/Expo liegt ähnlich), aber Go-Binaries wachsen mit; `-ldflags=-s -w` und Dead-Code-Elimination für die kompilierte Laufzeit sind ungetestet.
- **Leistung des kompilierten JS.** Terns Go ist für diese Laufzeit ~5× langsamer als V8 (Hinzufügen 2,8 vs. 0,6 ms bei 500). Jeder quadratische Pfad wie der Proxy-Iterator fällt hier hart auf. Die Konformanztests decken Semantik ab, nicht Komplexität.
- **Zwei Layout-Welten.** Der Browser legt mit Blink aus, nativ der PDF-Layouter. Wo sie abweichen (Button-Zentrierung, `line-height: normal`, Mindestbreiten), sieht dieselbe Komponente anders aus. Das ist RNs Problem andersherum: Dort ist Native die Wahrheit, hier das Web.
- **App-Store 4.2**: unkritisch, es sind echte native Views.

## Empfehlung

**Als Experiment weiterverfolgen, aber gestuft.** Phase 0 hat die Kernfrage beantwortet: Normales Svelte mit HTML und CSS läuft ohne Engine als UIKit-App, interaktiv, mit Startzeiten um 300 ms, 20 MB Speicher, Interaktionen unter einer Millisekunde bei kleinen Bäumen und flüssigem Scrollen. Die Grenzen sind klar benannt und lösbar, aber Arbeit: inkrementelles Layout, verschachtelte Views, Schriften, `bind:`.

Phase 1, nur iOS, in dieser Reihenfolge:

1. **`native/js`-Proxy-Fix auf `main`** (aus diesem Branch), plus ein Komplexitätstest (Zugriffe zählen) für Iteratoren und Array-Methoden auf Proxies.
2. **`tern native dev`**: Ein Dev-Client im Simulator, der das Bundle in **QuickJS** (schon in Tern, `modernc.org/quickjs`) statt kompiliert ausführt, sodass Hot Reload ohne Go-Build und Xcode geht: `tern native dev` baut mit Vite, schickt Bundle + CSS über einen lokalen Socket, der Client ersetzt den Realm und mountet neu. Release: kompiliertes Go wie hier (`tern native build`).
3. **Layout-Kern**: Teilbäume mit Dirty-Flags neu auslegen; verschachtelte Views mit relativen Frames; Virtualisierung für lange `{#each}`-Listen in Scroll-Containern (`overflow: auto`), damit 5000 Zeilen nicht 30 000 Views sind.
4. **Schrift**: Systemschrift über einen CoreText-Mess-Rückruf (Go fragt Swift nach Breiten, mit Cache) oder App-Fonts aus `static/`.
5. **Navigation**: Seiten als Routen wie in Tern (`src/routes`), auf `UINavigationController` gemappt (Push/Pop, Zurück-Geste, Titel aus `<h1>` oder einer Option).
6. **Tern-Backend-Client**: `load`/Actions der Tern-App über HTTP gegen den echten Server, mit den generierten Typen; dieselben Seiten laufen damit im Web mit SSR und nativ als Client.
7. **Ein messbares Ziel für Phase 1**: Shelf (Tutorial-App) als native App, auf einem echten iPhone gemessen: Start < 400 ms, Tippen in einer 1000er-Liste < 4 ms in Go, 120 Hz Scrollen ohne verpasste Frames.

Was nicht in Phase 1 gehört: Android, Tern UI nativ (braucht `bind:`), Animationen.

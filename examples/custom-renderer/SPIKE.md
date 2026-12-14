# Spike: Sveltes Custom Renderer für Tern

Branch `spike/custom-renderer`. Ein Spike, kein Feature: Er klärt, was Sveltes Custom Renderer für Tern bedeuten. Nichts davon ist auf `main`.

## Was Custom Renderer sind

Seit Svelte 5.36 (experimentell, im Repo ist 5.60.2) kann Sveltes **Client**-Laufzeit statt in das DOM in einen beliebigen Baum rendern:

- `createRenderer({...})` aus `svelte/renderer` bekommt rund 20 Funktionen: Knoten erzeugen (`createElement`, `createText`, `createComment`, `createFragment`), den Baum lesen und ändern (`getFirstChild`, `getNextSibling`, `getParent`, `insert`, `remove`), Text und Attribute setzen und Listener anhängen (`addEventListener`). Optional `embed`/`host`, um Renderer ineinander zu schachteln, zum Beispiel einen Canvas-Renderer in einer DOM-Seite.
- Der Compiler braucht `experimental.customRenderer` (Pfad zum Renderer-Modul) oder pro Komponente `<svelte:options customRenderer="…">`. Gemountet wird mit `mount(Component, { target, renderer, props })`. Außerhalb des Browsers muss die Auflösungsbedingung `svelte-custom-renderer` gesetzt sein.
- Unterstützt sind Runes, Props, Snippets, Kontext, `{#if}`/`{#each}`/`{#await}`, `bind:` auf Komponenten und `bind:this`. Attribute, `class` und `style` kommen als Attribute an, `onclick` und Ähnliches als `addEventListener`.
- Compile-Fehler sind: `bind:` auf Elementen, Transitions und Animationen, `{@html}`, `<svelte:head>`, `<svelte:window>`, `<svelte:document>`, `<svelte:body>` und `on:`. CSS wird gescoped, aber nicht eingefügt. Events steigen nicht auf.
- **Auf dem Server rendern solche Komponenten nichts.** Sie entstehen erst im Browser nach dem Laden.

## Der Prototyp

`examples/custom-renderer`:

- `src/tree.js` ist ein Renderer, dessen Knoten einfache Objekte sind. `toText` zeichnet den Baum als Terminal-UI, `toNative` macht daraus einen View-Baum (`VStack`, `HStack`, `Text`, `Button`), aus dem eine SwiftUI- oder Compose-Shell Widgets bauen könnte.
- `src/Board.svelte` ist eine kleine Aufgabenliste mit `$state`, `$derived`, `{#each}` mit Keys, `{:else}`, `{#if}`, Klicks, `push` und `splice`.
- `build.mjs` baut mit Vite und `vite-plugin-svelte` zwei Bundles: `dist/app` (Client-Laufzeit mit Renderer) und `dist/ssr` (dieselbe Komponente als Sveltes Server-Ausgabe, so wie Tern heute Seiten rendert).
- `gen.sh` baut beide, lässt sie in Node laufen (`dist/want.txt`) und kompiliert beide mit Terns JS→Go-Compiler (`internal/native`) nach `native/app` und `native/ssr`.
- `main.go` treibt die Komponente aus Go: einmal **nativ** (JS nach Go kompiliert, ohne Engine) und einmal in **QuickJS**. Es mountet, klickt sechs Mal und vergleicht Text und View-Baum mit Node.
- `survey.mjs` kompiliert jede `.svelte`-Datei im Repo für einen Custom Renderer.

```bash
cd examples/custom-renderer && ./gen.sh && go run .
```

### Was funktioniert hat

- **Dieselbe Komponente läuft in Node, QuickJS und als Go**, mit byte-gleichem Text und View-Baum:

  ```
  ┌─ Heute ─────────────────────────┐
  │ 1 von 1 offen                   │
  │ [ ] Neu 1                       │
  │ [Filter: all] [Neu] [Aufräumen] │
  └─────────────────────────────────┘
  ```

- **Terns JS→Go-Compiler schafft die ganze Client-Laufzeit** (Signale, Effekte, Scheduler, Proxies, 212 KiB unminifiziert) ohne ein einziges „not supported“. Go kann also interaktive Svelte-Komponenten ohne Browser und ohne JS-Engine ausführen.
- **Updates sind feingranular:** 2000 Klicks auf eine Checkbox lösen ungefähr 2 `setText` und 0,5 `setAttribute` pro Klick aus, keine neuen Knoten. Ein nativer Host bekäme also kleine Patches, nicht ganze Bäume.
- **Der Renderer ist klein:** rund 150 Zeilen inklusive Terminal- und View-Ausgabe.

### Messwerte (M-Serie-Mac, warm, je 2000 Durchläufe)

| | Start | erstes Mount | Klick |
|---|---|---|---|
| Node 24 (V8) | – | 1,9 ms | 12,5 µs |
| Tern nativ (Go) | 0,6–1,5 ms (Realm) | 0,8–1,8 ms | 33–41 µs |
| QuickJS | 7,7 ms | 0,9 ms | 104 µs |

Serverseitiges Rendern derselben Komponente, beides nach Go kompiliert:

| | pro Seite |
|---|---|
| `svelte/server` (Terns heutiger Weg) | **13 µs** |
| Mount über den Renderer + Baum lesen + Unmount | **200 µs** |

Bundle für den Browser (minifiziert/gzip): DOM-Build 58,0/18,2 KiB, Custom-Renderer-Build 79,2/24,4 KiB. Die DOM-Pfade bleiben im Bundle, weil die Laufzeit beide Wege enthält.

### Was nicht funktioniert hat

- **Zwei echte Fehler in `native/js`**, die der Server-Build nie auslöst, weil er keine `$state`-Proxies verändert:
  1. Mutierende Array-Methoden (`push`, `pop`, `shift`, `unshift`, `splice`, `reverse`, `sort`, `fill`) auf einem Proxy oder Array-like stürzten mit einem Go-Nil-Pointer ab. Diesen Absturz fängt kein JS-`try` ab.
  2. Ein Schreibzugriff über einen Proxy ohne `set`-Trap auf ein Array-Ziel landete als Eigenschaft auf dem Proxy statt im Ziel.

  Beide sind auf dem Branch behoben (`native/js/builtins_array.go`, `native/js/object.go`) und durch den neuen Konformanzfall `internal/native/testdata/conformance/array_methods_on_proxy.js` abgedeckt. Sie gehören unabhängig vom Spike auf `main`.
- **`queueMicrotask` fehlt in Terns Realm.** Die Client-Laufzeit braucht es; der Prototyp ergänzt eine Zeile in `src/entry.js`.
- **Bestehender Code ist nur teilweise kompatibel** (`survey.mjs`, erster Fehler pro Datei):

  | Bereich | kompiliert |
  |---|---|
  | Tern UI | 101 von 121 |
  | Beispiele | 266 von 347 |
  | tern.land | 108 von 120 |

  Die Ursachen sind `<svelte:head>` (86 Dateien, fast alle Seiten), `bind:` auf Elementen (24, in Tern UI alle Eingabefelder: `Input`, `Select`, `Checkbox`, `CodeEditor` …), `{@html}` (4) und `<svelte:window>` (2). „Kompiliert“ heißt außerdem nur, dass es kompiliert: Tern UI besteht aus `div`, `button` und CSS-Klassen, und 41 der 121 Komponenten fassen im Script DOM-APIs an. Ein Terminal- oder Native-Renderer könnte damit nichts anfangen.
- **Kein SSR und keine Hydration:** Custom-Renderer-Komponenten rendern auf dem Server nichts. Für Tern-Seiten sind sie damit nur als Inseln denkbar, die erst im Browser erscheinen.

## Die drei Fragen

### 1. Kann Terns native SSR einen Custom Renderer nutzen, statt oder neben der heutigen Kompilierung?

**Statt: nein.** Tern kompiliert Sveltes *Server*-Ausgabe, also String-Verkettung ohne Reaktivität. Ein Custom Renderer gehört zur *Client*-Laufzeit: Signale, Effekte und ein Scheduler bauen einen Baum auf, der danach serialisiert wird. Das ist in Go 15-mal langsamer (200 statt 13 µs), braucht mehr Laufzeit (Microtasks, Proxies) und hat schon in diesem kleinen Test zwei Laufzeitfehler gefunden. Svelte selbst rendert solche Komponenten auf dem Server gar nicht.

**Daneben: ja, und das ist das eigentlich Neue.** Der native Compiler übersetzt die Client-Laufzeit samt Renderer ohne Probleme. Go kann damit Svelte-Komponenten interaktiv ausführen: Ereignisse schicken und den Baum lesen, ohne Browser. Das öffnet zwei Türen:

- **Komponententests in `go test`:** mounten, klicken, Baum prüfen, in Millisekunden statt mit Playwright.
- **Ein Ziel für Native** (siehe Frage 2), weil Go mit gomobile schon auf dem Telefon läuft (`spike/mobile`).

### 2. Kann Tern damit andere Ziele bedienen: iOS/Android, Terminal, E-Mails, PDFs?

- **E-Mails: nein.** E-Mails sind HTML, und Tern rendert sie seit v1.13 nativ über die Server-Ausgabe (`ssr.Native.Email`). Ein Custom Renderer brächte nichts und würde auf dem Server nichts rendern.
- **PDFs: eher nein.** Ein PDF ist eine einmalige, statische Ausgabe. Dafür reicht die Server-Ausgabe mit eigenen Tags (wie oben `<box>`, `<text>`), die ein Go-Layouter liest. Das ist 15-mal schneller und braucht keine Laufzeit. Custom Renderer lohnen sich nur für langlebige, interaktive Ziele.
- **Terminal-UIs: technisch ja, der Prototyp zeigt es.** Es fehlen Tastatur und Fokus, Layout (Breiten, Umbrüche) und ein Komponentensatz. Für Tern ist das eine Nische: Die CLI ist Go, und dort sind Go-TUI-Bibliotheken der naheliegende Weg.
- **iOS/Android: möglich, aber ein großes Projekt.** Der Weg wäre Svelte-Komponente → Client-Laufzeit mit Renderer → nach Go kompiliert → per gomobile auf dem Gerät → Patches über eine Brücke an SwiftUI- oder Compose-Views. Die Bausteine existieren; der Prototyp zeigt Laufzeit, Renderer und Go-Kompilierung. Es fehlen ein nativer Komponentensatz (Tern UI ist DOM und CSS), Layout und Styling (CSS gilt hier nicht), Texteingabe ohne `bind:value` (geht mit `value` plus `oninput`), Gesten, Navigation und die Brücke selbst. Das ist der Umfang von React Native. Der Web-View-Weg aus `spike/mobile` bleibt der günstige. Nebenbei: `mobile/SPIKE.md` schreibt, Svelte 5 habe kein Custom-Renderer-API. Das stimmt seit Svelte 5.36 nicht mehr.

### 3. Wird Hydration oder die `@ternkit/tern`-Laufzeit einfacher?

**Nein.** Seiten bleiben DOM: Router, Formulare und `page`-Zustand in `packages/tern` arbeiten mit Links, History und `fetch`, und daran ändert ein Renderer nichts. Custom-Renderer-Komponenten haben kein SSR und damit keine Hydration. Das Bundle wird um etwa 6 KiB gzip größer. Für Canvas- oder WebGL-Inseln in einer Seite gäbe es einen Nutzen (`embed`/`host`), aber Terns Diagramme sind SVG im DOM und rendern auf dem Server schon gut.

## Empfehlung: beobachten

Nicht übernehmen: Für Terns Kern (SSR, Hydration, Laufzeit, E-Mails) bringen Custom Renderer nichts, und das API ist noch experimentell. Aber auch nicht verwerfen: Dass Go interaktive Svelte-Komponenten ohne Engine ausführen kann, ist eine Fähigkeit, die nur Tern hat.

Nächste Schritte:

1. **Die zwei `native/js`-Fehler auf `main` bringen**, mit dem Konformanzfall, unabhängig vom Rest. Dazu `queueMicrotask` im Realm ergänzen.
2. **Ein `go test`-Helfer für Komponenten** als kleines, nützliches Experiment: eine Komponente mit einem Test-Renderer mounten, Ereignisse schicken und den Baum prüfen. Vorher klären, wie viel schneller und stabiler das als Playwright ist, und ob es sich für Tern UI lohnt, obwohl die Eingabefelder `bind:` benutzen.
3. **Native erst wieder anfassen, wenn `spike/mobile` an Grenzen stößt** (Scrollen, Gesten, Store-Review 4.2). Dann: ein Renderer, der Patches über die vorhandene Swift-Brücke an SwiftUI schickt, mit drei Komponenten (`Text`, `Button`, `List`), gemessen gegen den Web-View.
4. **Svelte beobachten:** Sobald `experimental.customRenderer` stabil ist oder Svelte serverseitiges Rendern für Custom Renderer anbietet, diesen Bericht neu bewerten.

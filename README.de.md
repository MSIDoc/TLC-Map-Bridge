# TLC-Map-Bridge

Lokale Telemetrie- & Karten-Brücke für **The Last Caretaker** (Unreal Engine 5 / Projektname *Voyage*).  
Dieses Projekt liest Echtzeit-Koordinaten (`X, Y, Z`), Blickrichtung (`Yaw`) und Welt-POIs über eine schlanke **UE4SS Lua-Mod** aus dem laufenden Spiel aus und stellt sie über einen ressourcenschonenden **Go-Server** per lokaler HTTP-API für das **Corsair XENEON EDGE iCUE-Widget** (`TLC-iCUE-Widget`) bereit.

---

## Architektur & Komponenten

```text
[The Last Caretaker (UE5)]
        │
        ▼  (UE4SS Lua-Mod: TLC_CoordExporter)
%LOCALAPPDATA%\TLC_MapBridge\
   ├── live_coords.json   (atomares Echtzeit-Schreiben)
   └── pois.json          (Welt-POIs & Kategorien)
        │
        ▼  (Go HTTP-Bridge: 127.0.0.1:8765)
[TLC-iCUE-Widget / Corsair XENEON EDGE]
```

1. **UE4SS Lua-Mod (`TLC_CoordExporter` + `poi_scanner.lua`):**
   * Schreibt im laufenden Spiel atomar (`live_coords.tmp` → `live_coords.json`) die Spieler-Position und Blickrichtung.
   * Enthält einen modularen On-Demand-POI-Scanner (`poi_scanner.lua`), der alle Welt-Locators (inkl. noch unentdeckter Locator-Properties) ausliest und `pois.json` erzeugt, sobald `scan_now.txt` angelegt wird.
2. **Go HTTP-Bridge (`bridge-go`):**
   * Überwacht das lokale Datenverzeichnis (`%LOCALAPPDATA%\TLC_MapBridge\`) und stellt die Daten lokal über `http://127.0.0.1:8765` bereit.
   * Unterstützt Mehrsprachigkeit (`de` / `en`) und enthält eine SHA-256-gesicherte Developer-Schnittstelle zum Auslösen neuer Welt-POI-Scans direkt aus dem Widget.

---

## Installation & Einrichtung

### 1. UE4SS Mod installieren
Kopiere den Ordner `TLC_CoordExporter` in das UE4SS-Mod-Verzeichnis des Spiels:
```text
...\The Last Caretaker\Voyage\Binaries\Win64\ue4ss\Mods\TLC_CoordExporter\
```
Stelle sicher, dass `enabled.txt` im Mod-Ordner liegt und in der `mods.txt` von UE4SS aktiviert ist.

### 2. Go-Bridge starten oder kompilieren
Im Ordner `bridge-go`:

* **Direkt starten (Entwicklung):**
  ```powershell
  go run .
  ```
* **Ausführbare `.exe` bauen (Release):**
  ```powershell
  go build -o TLC_MapBridge.exe .
  ```

Beim ersten Start legt die Bridge automatisch das Arbeitsverzeichnis unter `%LOCALAPPDATA%\TLC_MapBridge\` an.

---

## Lokale API-Endpunkte

Standard-Adresse: `http://127.0.0.1:8765`

| Methode | Pfad | Beschreibung |
| :--- | :--- | :--- |
| `GET` | `/health` | Prüft, ob die Bridge läuft. |
| `GET` | `/coords` | Liefert den aktuellen Weltstatus (`inWorld`), Spielerposition (`x`, `y`, `z`) und Blickrichtung (`yaw`). |
| `GET` | `/pois` | Liefert die aktuell gespeicherte Liste der Welt-POIs aus `pois.json`. |
| `POST` | `/api/dev/verify` | Prüft den übermittelten `X-Dev-Key`-Header gegen den hinterlegten SHA-256-Hash. |
| `POST` | `/api/dev/scan-pois` | Erstellt `scan_now.txt` im Datenverzeichnis und triggert damit den POI-Scan in UE4SS (erfordert gültigen `X-Dev-Key`). |

---

## Developer-Schnittstelle & Passwort-Setup (SHA-256)

Um neue Spiel-Updates auf veränderte oder neue POIs zu scannen, besitzt das Widget ein verstecktes Entwickler-Panel. Damit kein Klartext-Passwort im Quellcode gespeichert wird, prüft der Go-Server ausschließlich gegen einen **SHA-256-Hash** (zeitkonstanter Vergleich via `crypto/subtle`).

### 1. SHA-256-Hash in PowerShell generieren
Führe folgenden Befehl in einer **PowerShell**-Konsole aus und ersetze `DEIN_WUNSCH_KEY_HIER` durch dein persönliches Entwickler-Passwort:

```powershell
\(key = "DEIN_WUNSCH_KEY_HIER"; [BitConverter]::ToString([System.Security.Cryptography.SHA256]::Create().ComputeHash([System.Text.Encoding]::UTF8.GetBytes(\)key))).Replace("-","").ToLower()
```

Die Ausgabe ist eine 64-stellige hexadezimale Prüfsumme (z. B. `a8f5f167f44f4964e6c998dee827110c...`).

### 2. Hash in `main.go` hinterlegen
Trage die erzeugte 64-stellige Prüfsumme in `bridge-go/main.go` in die Konstante `devKeySHA256Hex` ein:

```go
const devKeySHA256Hex = "HIER_DEINEN_64_STELLIGEN_SHA256_HASH_EINFUEGEN"
```

Kompiliere anschließend die Bridge neu (`go build -o TLC_MapBridge.exe .`).

### 3. Passwort in Corsair iCUE eintragen
1. Öffne in **Corsair iCUE** die Widget-Einstellungen von **TLC Live Map**.
2. Trage dein gewähltes Klartext-Passwort (`DEIN_WUNSCH_KEY_HIER`) in das Feld **Developer API-Key (Optional)** ein.
3. Öffne auf dem XENEON EDGE das Widget-Menü (`⋮` → Einstellungen) – bei gültigem Hash erscheint der Bereich **Entwickler-Werkzeuge** mit dem Button **POIs aus Spiel scannen**.

---

## Hinweise zu Lizenzen & Assets

* Eigener Quellcode (Lua-Mod & Go-Bridge) steht unter den Bedingungen der jeweiligen Projektlizenz (siehe `LICENSE` / `THIRD PARTY NOTICES.txt`).
* Alle im zugehörigen Widget verwendeten POI-Vektorgrafiken (`resources/icons/`) sind eigenständig erstellte Grafiken ohne Verwendung geschützter Original-Assets.

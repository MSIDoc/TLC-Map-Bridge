# TLC-Map-Bridge

Local telemetry and map bridge for **The Last Caretaker** (Unreal Engine 5 / internal project name *Voyage*).  
This project extracts real-time player coordinates (`X, Y, Z`), heading (`Yaw`), and world Points of Interest (POIs) from the running game via a lightweight **UE4SS Lua mod**, and serves them over a low-overhead **Go HTTP server** for the **Corsair XENEON EDGE iCUE widget** (`TLC-iCUE-Widget`).

> 🇩🇪 **Deutsche Dokumentation:** Siehe [README.de.md](README.de.md)

---

## Architecture & Components

```text
[The Last Caretaker (UE5)]
        │
        ▼  (UE4SS Lua Mod: TLC_CoordExporter)
%LOCALAPPDATA%\TLC_MapBridge\
   ├── live_coords.json   (atomic real-time writes)
   └── pois.json          (world POIs & categories)
        │
        ▼  (Go HTTP Bridge: 127.0.0.1:8765)
[TLC-iCUE-Widget / Corsair XENEON EDGE]
```

1. **UE4SS Lua Mod (`TLC_CoordExporter` + `poi_scanner.lua`):**
   * Atomically writes player position and heading (`live_coords.tmp` → `live_coords.json`) while in-game.
   * Includes a modular on-demand POI scanner (`poi_scanner.lua`) that reads all world locators (including unrevealed locator properties) and generates `pois.json` whenever `scan_now.txt` is created.
2. **Go HTTP Bridge (`bridge-go`):**
   * Watches the local data directory (`%LOCALAPPDATA%\TLC_MapBridge\`) and exposes the data locally via `http://127.0.0.1:8765`.
   * Supports localization (`en` / `de`) and provides a SHA-256-secured developer endpoint to trigger fresh world POI scans directly from the widget.

---

## Installation & Setup

### 1. Install the UE4SS Mod
Copy the `TLC_CoordExporter` folder into the game's UE4SS mods directory:
```text
...\The Last Caretaker\Voyage\Binaries\Win64\ue4ss\Mods\TLC_CoordExporter\
```
Make sure `enabled.txt` is present inside the mod folder and that the mod is enabled in UE4SS `mods.txt`.

### 2. Run or Build the Go Bridge
Inside the `bridge-go` directory:

* **Run directly (Development):**
  ```powershell
  go run .
  ```
* **Build executable `.exe` (Release):**
  ```powershell
  go build -o TLC_MapBridge.exe .
  ```

On first startup, the bridge automatically creates its working directory at `%LOCALAPPDATA%\TLC_MapBridge\`.

---

## Local API Endpoints

Default base URL: `http://127.0.0.1:8765`

| Method | Path | Description |
| :--- | :--- | :--- |
| `GET` | `/health` | Health check indicating whether the bridge is running. |
| `GET` | `/coords` | Returns the current world state (`inWorld`), player coordinates (`x`, `y`, `z`), and heading (`yaw`). |
| `GET` | `/pois` | Returns the currently stored list of world POIs from `pois.json`. |
| `POST` | `/api/dev/verify` | Validates the provided `X-Dev-Key` header against the configured SHA-256 hash. |
| `POST` | `/api/dev/scan-pois` | Creates `scan_now.txt` in the data directory to trigger a POI scan in UE4SS (requires valid `X-Dev-Key`). |

---

## Developer Interface & Password Setup (SHA-256)

To scan future game updates for new or changed POIs, the widget includes a hidden developer panel. To avoid storing any plaintext password in the source code, the Go server validates strictly against a **SHA-256 hash** (using constant-time comparison via `crypto/subtle`).

### 1. Generate a SHA-256 Hash in PowerShell
Run the following command in a **PowerShell** terminal, replacing `YOUR_CUSTOM_KEY_HERE` with your personal developer password:

```powershell
\(key = "YOUR_CUSTOM_KEY_HERE"; [BitConverter]::ToString([System.Security.Cryptography.SHA256]::Create().ComputeHash([System.Text.Encoding]::UTF8.GetBytes(\)key))).Replace("-","").ToLower()
```

This outputs a 64-character hexadecimal checksum (e.g., `a8f5f167f44f4964e6c998dee827110c...`).

### 2. Add the Hash to `main.go`
Paste the generated 64-character checksum into the `devKeySHA256Hex` constant in `bridge-go/main.go`:

```go
const devKeySHA256Hex = "PASTE_YOUR_64_CHAR_SHA256_HASH_HERE"
```

Then rebuild the bridge (`go build -o TLC_MapBridge.exe .`).

### 3. Enter the Password in Corsair iCUE
1. Open **Corsair iCUE** and go to the widget settings for **TLC Live Map**.
2. Enter your chosen plaintext password (`YOUR_CUSTOM_KEY_HERE`) into the **Developer API-Key (Optional)** field.
3. Open the widget menu (`⋮` → Settings) on your XENEON EDGE — if the hash matches, the **Developer Tools** section will appear with the **Scan POIs from Game** button.

---

## Licensing & Assets

* Original source code (Lua mod & Go bridge) is licensed under the project's respective license terms (see `LICENSE` / `THIRD PARTY NOTICES.txt`).
* All POI vector graphics (`resources/icons/`) used in the companion widget are custom-created assets and do not include copyrighted original game artwork.

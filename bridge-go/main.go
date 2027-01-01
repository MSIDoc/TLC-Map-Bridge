package main

import (
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

const serviceVersion = "1.0.0"

// HealthResponse bildet das Lebenszeichen der Bridge ab.
type HealthResponse struct {
	Status    string `json:"status"`
	Service   string `json:"service"`
	Version   string `json:"version"`
	Language  string `json:"language"`
	DataDir   string `json:"dataDir"`
	Timestamp int64  `json:"timestamp"`
}

// PlayerCoords beschreibt die Position und Blickrichtung des Spielers.
type PlayerCoords struct {
	X   float64 `json:"x"`
	Y   float64 `json:"y"`
	Z   float64 `json:"z"`
	Yaw float64 `json:"yaw"`
}

// CoordsPayload bildet die live_coords.json aus UE4SS ab.
type CoordsPayload struct {
	Version int          `json:"version"`
	InWorld bool         `json:"inWorld"`
	Status  string       `json:"status,omitempty"`
	Player  PlayerCoords `json:"player"`
}

// FallbackCoordsResponse wird geliefert, wenn noch keine live_coords.json existiert.
type FallbackCoordsResponse struct {
	Version int    `json:"version"`
	InWorld bool   `json:"inWorld"`
	Status  string `json:"status"`
}

// POIItem beschreibt einen einzelnen Ort mit fester ID und spielerspezifischen Koordinaten.
type POIItem struct {
	ID   string  `json:"id"`
	Name string  `json:"name"`
	X    float64 `json:"x"`
	Y    float64 `json:"y"`
}

// POIsFile bildet die Struktur der pois.json in %LOCALAPPDATA%\TLC_MapBridge ab.
type POIsFile struct {
	Version int       `json:"version"`
	POIs    []POIItem `json:"pois"`
}

// ensureDefaultPOIsFile legt beim ersten Start eine Standard-pois.json an, falls noch keine existiert.
func ensureDefaultPOIsFile(filePath string) error {
	if _, err := os.Stat(filePath); err == nil {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(filePath), 0755); err != nil {
		return err
	}

	initial := POIsFile{
		Version: 1,
		POIs: []POIItem{
			{
				ID:   "dock_37",
				Name: "Dock 37",
				X:    11,
				Y:    8,
			},
		},
	}

	raw, err := json.MarshalIndent(initial, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filePath, raw, 0644)
}

func getDefaultDataDir() string {
	if runtime.GOOS == "windows" {
		if localAppData := os.Getenv("LOCALAPPDATA"); localAppData != "" {
			return filepath.Join(localAppData, "TLC_MapBridge")
		}
	}
	// Sauberer Fallback für Linux / SteamOS / macOS
	if configDir, err := os.UserConfigDir(); err == nil {
		return filepath.Join(configDir, "TLC_MapBridge")
	}
	return "."
}

// setCORSHeaders erlaubt dem iCUE-Widget (Chromium) und lokalen Browser-Tools den Zugriff.
func setCORSHeaders(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type, X-Dev-Key")
	w.Header().Set("Cache-Control", "no-store, no-cache, must-revalidate")
}

func main() {
	// Vorab --lang aus den Start-Argumenten prüfen, damit auch --help direkt übersetzt ist
	preLang := ""
	for i, arg := range os.Args {
		if (arg == "--lang" || arg == "-lang") && i+1 < len(os.Args) {
			preLang = os.Args[i+1]
		} else if len(arg) > 7 && arg[:7] == "--lang=" {
			preLang = arg[7:]
		}
	}
	tr := NewTranslator(preLang)

	port := flag.Int("port", 8765, tr.T("flag_port_desc"))
	dataDir := flag.String("dir", getDefaultDataDir(), tr.T("flag_dir_desc"))
	_ = flag.String("lang", tr.Lang, tr.T("flag_lang_desc"))
	flag.Parse()

	coordsFilePath := filepath.Join(*dataDir, "live_coords.json")
	poisFilePath := filepath.Join(*dataDir, "pois.json")
	if err := ensureDefaultPOIsFile(poisFilePath); err != nil {
		log.Printf("Warning: could not initialize pois.json: %v", err)
	}

	mux := http.NewServeMux()

	// Dev API
	mux.HandleFunc("/api/dev/verify", func(w http.ResponseWriter, r *http.Request) {
		setCORSHeaders(w)
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		handleDevVerify(w, r)
	})
	mux.HandleFunc("/api/dev/scan-pois", func(w http.ResponseWriter, r *http.Request) {
		setCORSHeaders(w)
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		handleDevScanPois(w, r, *dataDir)
	})
	// DEV API END

	// 1. Lebenszeichen-Endpoint (/health)
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		setCORSHeaders(w)
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		resp := HealthResponse{
			Status:    "ok",
			Service:   "tlc-map-bridge",
			Version:   serviceVersion,
			Language:  tr.Lang,
			DataDir:   *dataDir,
			Timestamp: time.Now().Unix(),
		}
		_ = json.NewEncoder(w).Encode(resp)
	})

	// 2. Echtzeit-Koordinaten-Endpoint (/coords)
	mux.HandleFunc("/coords", func(w http.ResponseWriter, r *http.Request) {
		setCORSHeaders(w)
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		data, err := os.ReadFile(coordsFilePath)
		if err != nil {
			fallback := FallbackCoordsResponse{
				Version: 1,
				InWorld: false,
				Status:  "waiting_for_game",
			}
			_ = json.NewEncoder(w).Encode(fallback)
			return
		}

		var payload CoordsPayload
		if err := json.Unmarshal(data, &payload); err != nil {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write(data)
			return
		}

		// UE5-Zentimeter in Ingame-Kartenkoordinaten (÷ 10.000) umrechnen
		payload.Player.X /= 10000.0
		payload.Player.Y /= 10000.0
		payload.Player.Z /= 10000.0

		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(payload)

	})

	// 3. POI-Koordinaten-Endpoint (/pois)
	mux.HandleFunc("/pois", func(w http.ResponseWriter, r *http.Request) {
		setCORSHeaders(w)
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		data, err := os.ReadFile(poisFilePath)
		if err != nil {
			fallback := POIsFile{
				Version: 1,
				POIs:    []POIItem{},
			}
			_ = json.NewEncoder(w).Encode(fallback)
			return
		}

		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(data)
	})

	addr := fmt.Sprintf("127.0.0.1:%d", *port)

	log.Print(tr.T("server_started", serviceVersion, addr, tr.Lang))
	log.Print(tr.T("watching_file", coordsFilePath))

	// Status-Check für Developer API-Key beim Serverstart
	keyFilePath := filepath.Join(*dataDir, "dev_key.txt")
	if rawKey, err := os.ReadFile(keyFilePath); err == nil && strings.TrimSpace(string(rawKey)) != "" {
		log.Printf("[DEV-API] Aktiviert (Gültigen Developer Key gefunden)")
	} else {
		log.Printf("[DEV-API] Deaktiviert (keine gültige dev_key.txt)")
	}

	server := &http.Server{
		Addr:         addr,
		Handler:      mux,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 5 * time.Second,
	}

	if err := server.ListenAndServe(); err != nil {
		log.Fatalf(tr.T("server_error", err))
	}
}

// Nur der SHA-256-Hash deines Developer-Keys – das echte Passwort steht nirgendwo im Code!
// const devKeySHA256Hex = "HIER_DEINEN_64_STELLIGEN_SHA256_HASH_EINFUEGEN"
const devKeySHA256Hex = "9fe3bc2716ef4377007617c075a702046a96fb3d71b568cb45ae93042628f65a"

func validateDevKey(r *http.Request) bool {
	provided := strings.TrimSpace(r.Header.Get("X-Dev-Key"))
	if provided == "" || len(devKeySHA256Hex) != 64 {
		return false
	}

	sum := sha256.Sum256([]byte(provided))
	providedHex := hex.EncodeToString(sum[:])

	// Konstante Vergleichszeit gegen Timing-Angriffe
	return subtle.ConstantTimeCompare([]byte(providedHex), []byte(devKeySHA256Hex)) == 1
}

func handleDevVerify(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	valid := validateDevKey(r)
	json.NewEncoder(w).Encode(map[string]bool{
		"valid": valid,
	})
}

func handleDevScanPois(w http.ResponseWriter, r *http.Request, dataDir string) {
	w.Header().Set("Content-Type", "application/json")
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !validateDevKey(r) {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	triggerPath := filepath.Join(dataDir, "scan_now.txt")
	if err := os.WriteFile(triggerPath, []byte("scan\n"), 0644); err != nil {
		http.Error(w, "Failed to write scan trigger", http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(map[string]any{
		"ok":      true,
		"message": "Scan-Trigger gesetzt (scan_now.txt angelegt).",
	})
}

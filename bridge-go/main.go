package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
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

// FallbackCoordsResponse wird geliefert, wenn noch keine live_coords.json existiert.
type FallbackCoordsResponse struct {
	Version int    `json:"version"`
	InWorld bool   `json:"inWorld"`
	Status  string `json:"status"`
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
	w.Header().Set("Access-Control-Allow-Methods", "GET, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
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
	mux := http.NewServeMux()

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

		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(data)
	})

	addr := fmt.Sprintf("127.0.0.1:%d", *port)
	log.Print(tr.T("server_started", serviceVersion, addr, tr.Lang))
	log.Print(tr.T("watching_file", coordsFilePath))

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

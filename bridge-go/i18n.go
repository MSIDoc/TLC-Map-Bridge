package main

import (
	"embed"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"
)

//go:embed locales/*.json
var localeFS embed.FS

type Translator struct {
	Lang     string
	messages map[string]string
	fallback map[string]string
}

// detectSystemLang ermittelt automatisch die Betriebssystem-Sprache (z. B. "de" oder "en").
func detectSystemLang() string {
	// 1. Auf Windows zuerst die echte System-Culture prüfen (da VS Code/Git oft LANG=en setzt)
	if runtime.GOOS == "windows" {
		cmd := exec.Command("powershell", "-NoProfile", "-Command", "(Get-Culture).TwoLetterISOLanguageName")
		if out, err := cmd.Output(); err == nil {
			if code := normalizeLangCode(string(out)); code != "" {
				return code
			}
		}
	}

	// 2. Linux / macOS / Terminal-Umgebungsvariablen prüfen
	for _, envVar := range []string{"LC_ALL", "LC_MESSAGES", "LANG"} {
		if val := os.Getenv(envVar); val != "" && val != "C" && val != "POSIX" {
			return normalizeLangCode(val)
		}
	}

	return "en"
}

func normalizeLangCode(raw string) string {
	clean := strings.TrimSpace(strings.ToLower(raw))
	if len(clean) >= 2 {
		return clean[:2]
	}
	return ""
}

func loadLocaleMap(lang string) map[string]string {
	data, err := localeFS.ReadFile(fmt.Sprintf("locales/%s.json", lang))
	if err != nil {
		return nil
	}
	var result map[string]string
	if err := json.Unmarshal(data, &result); err != nil {
		return nil
	}
	return result
}

// NewTranslator lädt Englisch als Fallback und die gewünschte/erkannte Sprache darüber.
func NewTranslator(requestedLang string) *Translator {
	fallback := loadLocaleMap("en")
	if fallback == nil {
		fallback = make(map[string]string)
	}

	lang := normalizeLangCode(requestedLang)
	if lang == "" {
		lang = detectSystemLang()
	}

	messages := loadLocaleMap(lang)
	if messages == nil {
		lang = "en"
		messages = fallback
	}

	return &Translator{
		Lang:     lang,
		messages: messages,
		fallback: fallback,
	}
}

// T gibt den übersetzten Text (optional formatiert) zurück.
func (t *Translator) T(key string, args ...any) string {
	tmpl, ok := t.messages[key]
	if !ok {
		tmpl, ok = t.fallback[key]
		if !ok {
			return key
		}
	}
	if len(args) > 0 {
		return fmt.Sprintf(tmpl, args...)
	}
	return tmpl
}

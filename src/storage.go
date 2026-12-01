package main

import (
	"encoding/json"
	"errors"
	"log"
	"os"
	"path/filepath"

	"github.com/FullMoonGames/GameOff2026/game"
)

// Settings are persisted between runs.
type Settings struct {
	Bindings   Bindings `json:"bindings"`
	Master     float64  `json:"master"`
	Effects    float64  `json:"effects"`
	Muted      bool     `json:"muted"`
	Fullscreen bool     `json:"fullscreen"`
}

func defaultSettings() Settings {
	return Settings{Bindings: defaultBindings(), Master: 0.8, Effects: 0.8}
}

// store reads and writes settings and the save file. With dir empty (debug
// runs) it does nothing, so scripted runs never touch the player's files.
type store struct{ dir string }

func newStore() *store {
	base, err := os.UserConfigDir()
	if err != nil {
		log.Println("no config dir, progress will not be saved:", err)
		return &store{}
	}
	dir := filepath.Join(base, "GameOff2026")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		log.Println("cannot create save dir:", err)
		return &store{}
	}
	return &store{dir: dir}
}

func (s *store) path(name string) string { return filepath.Join(s.dir, name) }

func (s *store) loadSettings() Settings {
	set := defaultSettings()
	if s.dir == "" {
		return set
	}
	data, err := os.ReadFile(s.path("settings.json"))
	if err != nil {
		return set
	}
	// Start from the defaults so anything missing from an older or damaged
	// file keeps a sane value, then clamp what was read.
	in := defaultSettings()
	if err := json.Unmarshal(data, &in); err != nil {
		log.Println("ignoring corrupt settings:", err)
		return set
	}
	in.Master, in.Effects = clamp01(in.Master), clamp01(in.Effects)
	return in
}

func (s *store) saveSettings(set Settings) {
	if s.dir == "" {
		return
	}
	data, _ := json.MarshalIndent(set, "", "  ")
	if err := os.WriteFile(s.path("settings.json"), data, 0o644); err != nil {
		log.Println("cannot save settings:", err)
	}
}

func (s *store) loadGame() (game.SaveData, bool) {
	if s.dir == "" {
		return game.SaveData{}, false
	}
	data, err := os.ReadFile(s.path("save.json"))
	if err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			log.Println("cannot read save:", err)
		}
		return game.SaveData{}, false
	}
	var sd game.SaveData
	if err := json.Unmarshal(data, &sd); err != nil || sd.Room < 1 {
		return game.SaveData{}, false
	}
	return sd, true
}

func (s *store) saveGame(sd game.SaveData) {
	if s.dir == "" {
		return
	}
	data, _ := json.MarshalIndent(sd, "", "  ")
	if err := os.WriteFile(s.path("save.json"), data, 0o644); err != nil {
		log.Println("cannot save game:", err)
	}
}

func clamp01(v float64) float64 { return max(0, min(1, v)) }

// clearGame deletes the save: a finished game has nothing to continue.
func (s *store) clearGame() {
	if s.dir == "" {
		return
	}
	if err := os.Remove(s.path("save.json")); err != nil && !errors.Is(err, os.ErrNotExist) {
		log.Println("cannot clear save:", err)
	}
}

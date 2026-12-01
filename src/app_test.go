package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	e "github.com/hajimehoshi/ebiten/v2"

	"github.com/FullMoonGames/GameOff2026/game"
)

func TestRebindingStealsKeyFromOldAction(t *testing.T) {
	b := defaultBindings()
	b.set(ActKick, 0, e.KeyU)
	b.set(ActThrow, 1, e.KeyU) // U is taken: Kick must lose it
	if b[ActKick][0] != keyNone {
		t.Fatalf("kick should be unbound, got %v", b[ActKick][0])
	}
	if b[ActThrow][1] != e.KeyU {
		t.Fatal("throw should own U")
	}
}

func TestDefaultBindingsHaveNoDuplicates(t *testing.T) {
	seen := map[e.Key]Action{}
	b := defaultBindings()
	for a := range b {
		for _, k := range b[a] {
			if k == keyNone {
				continue
			}
			if prev, dup := seen[k]; dup {
				t.Errorf("%v bound to both %s and %s", k, actionNames[prev], actionNames[a])
			}
			seen[k] = Action(a)
		}
	}
	for a := range actCount {
		if actionNames[a] == "" {
			t.Errorf("action %d has no name", a)
		}
	}
}

func TestSettingsRoundTrip(t *testing.T) {
	s := &store{dir: t.TempDir()}
	in := defaultSettings()
	in.Master, in.Effects, in.Muted, in.Fullscreen = 0.3, 0.6, true, true
	in.Bindings.set(ActKick, 0, e.KeyU)
	in.Bindings[ActKick][1] = keyNone // an unbound slot must survive too
	s.saveSettings(in)

	out := s.loadSettings()
	if out != in {
		t.Fatalf("settings changed across save/load:\n got %+v\nwant %+v", out, in)
	}
}

func TestSettingsFallBackWhenFileIsDamaged(t *testing.T) {
	s := &store{dir: t.TempDir()}
	if got := s.loadSettings(); got != defaultSettings() {
		t.Fatal("missing file should give defaults")
	}
	if err := os.WriteFile(filepath.Join(s.dir, "settings.json"), []byte("{not json"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := s.loadSettings(); got != defaultSettings() {
		t.Fatal("corrupt file should give defaults")
	}
	// Out-of-range values are clamped / ignored instead of trusted.
	bad := `{"master": 7, "effects": -2, "bindings": {"left": ["Nonsense", "ArrowLeft"], "nope": ["A", "B"]}}`
	if err := os.WriteFile(filepath.Join(s.dir, "settings.json"), []byte(bad), 0o644); err != nil {
		t.Fatal(err)
	}
	got := s.loadSettings()
	if got.Master != 1 || got.Effects != 0 {
		t.Fatalf("volumes should clamp to 0..1, got %v / %v", got.Master, got.Effects)
	}
	if got.Bindings[ActLeft][0] != defaultBindings()[ActLeft][0] || got.Bindings[ActRight] != defaultBindings()[ActRight] {
		t.Fatal("an invalid key name or unknown action must fall back to the default binding")
	}
}

func TestSaveGameRoundTrip(t *testing.T) {
	s := &store{dir: t.TempDir()}
	if _, ok := s.loadGame(); ok {
		t.Fatal("no save yet")
	}
	want := game.SaveData{Room: 4, Aura: 1234, HP: 55, Energy: 2.5, Ult: 40}
	s.saveGame(want)
	got, ok := s.loadGame()
	if !ok || got != want {
		t.Fatalf("got %+v ok=%v, want %+v", got, ok, want)
	}
	if err := os.WriteFile(filepath.Join(s.dir, "save.json"), []byte(`{"room":0}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, ok := s.loadGame(); ok {
		t.Fatal("a save with no room is not a valid save")
	}
}

func TestHeadlessStoreWritesNothing(t *testing.T) {
	s := &store{}
	s.saveSettings(defaultSettings())
	s.saveGame(game.SaveData{Room: 2})
	if _, ok := s.loadGame(); ok {
		t.Fatal("a store with no directory must not persist anything")
	}
}

func TestEverySoundHasAnAudibleClip(t *testing.T) {
	for id := game.Sound(0); id < game.SoundCount; id++ {
		c, ok := clips[id]
		if !ok {
			t.Errorf("sound %d has no clip", id)
			continue
		}
		pcm := synth(c)
		if len(pcm) == 0 || len(pcm)%4 != 0 {
			t.Errorf("sound %d: bad PCM length %d", id, len(pcm))
		}
		loud := false
		for i := 0; i+1 < len(pcm); i += 2 {
			if pcm[i] != 0 || pcm[i+1] != 0 {
				loud = true
				break
			}
		}
		if !loud {
			t.Errorf("sound %d is silent", id)
		}
	}
}

func TestSliderLabel(t *testing.T) {
	if got := slider(0.8); got != "[########--]  80%" {
		t.Fatalf("got %q", got)
	}
	if got := slider(1); got != "[##########] 100%" {
		t.Fatalf("got %q", got)
	}
}

// A missing, busy or failed audio device must silence the game, never crash it.
func TestBrokenAudioIsSilentNotFatal(t *testing.T) {
	var none *Audio
	none.Tick()
	none.Play(game.SndHit) // a nil Audio is silent

	set := defaultSettings()
	broken := &Audio{failed: true, settings: &set, pcm: map[game.Sound][]byte{game.SndHit: synth(clips[game.SndHit])}}
	broken.Tick()
	broken.Play(game.SndHit) // a device that failed to start must not be touched

	muted := set
	muted.Muted = true
	quiet := &Audio{settings: &muted, ready: true, pcm: broken.pcm}
	quiet.Play(game.SndHit) // muted: returns before any device call
}

// The credits are one menu item away from the main menu and the pause menu, and
// name every provider the game uses.
func TestCreditsAreInBothMenusAndNameEveryProvider(t *testing.T) {
	a := newApp(true)
	open := func(m *listMenu) {
		t.Helper()
		for _, it := range m.items {
			if it.label() == "Credits" {
				it.activate()
				return
			}
		}
		t.Fatal("the menu has no Credits item")
	}
	open(a.mainMenu)
	if a.scene != scCredits || a.credBack != scMenu {
		t.Fatalf("the main menu should open the credits and return to it: scene %v, back %v", a.scene, a.credBack)
	}
	open(a.pauseMenu)
	if a.scene != scCredits || a.credBack != scPause {
		t.Fatalf("the pause menu should open the credits and return to it: scene %v, back %v", a.scene, a.credBack)
	}
	all := strings.Join(creditLines, "\n")
	for _, want := range []string{
		"Quaternius", "CC0", "Universal Animation Library", "Universal Base Characters",
		"Modular Character Outfits", "Cyberpunk Game Kit", "Ebitengine", "toml", "pulse", "Blender",
	} {
		if !strings.Contains(all, want) {
			t.Errorf("the credits should mention %q", want)
		}
	}
}

func TestTheCreditsRollAndCloseBackToWhereTheyWereOpened(t *testing.T) {
	a := newApp(true)
	a.openCredits(scPause)
	start := a.credScroll
	for range 90 {
		a.updateCredits(uiInput{})
	}
	if a.credScroll <= start {
		t.Fatal("the credits should roll")
	}
	// A press right after opening does not close them (it is the press that opened them)...
	b := newApp(true)
	b.openCredits(scMenu)
	b.updateCredits(uiInput{Select: true})
	if b.scene != scCredits {
		t.Fatal("the key that opened the credits must not close them at once")
	}
	// ...but a later one does.
	a.updateCredits(uiInput{Back: true})
	if a.scene != scPause {
		t.Fatalf("closing returns to the pause menu, got scene %v", a.scene)
	}
	// The roll stops with the last line on screen.
	for range 60 * 120 {
		b.updateCredits(uiInput{})
	}
	if b.credScroll > creditsLength()+game.ScreenH {
		t.Errorf("the roll should stop, scrolled %.0f of %.0f", b.credScroll, creditsLength())
	}
}

// The game ends when the hero walks out of the boss's room: the credits roll, the
// save is gone, and closing the credits returns to the main menu.
func TestWalkingOutOfTheBossRoomEndsTheGame(t *testing.T) {
	a := newApp(true)
	a.startRun(game.SaveData{Room: 6, HP: 100, Energy: 3})
	a.hasSave = true
	if a.world.Boss() == nil {
		t.Fatal("room 6 should hold the boss")
	}
	a.world.Slay(true)
	for range 10 {
		a.Update()
	}
	// Pick up the key he dropped, then walk into the door.
	a.world.Teleport(a.world.Key.Pos.X, a.world.Key.Pos.Y)
	for range 5 {
		a.Update()
	}
	if !a.world.HasKey || !a.world.DoorOpen() {
		t.Fatal("setup: the hero should hold the key and the door should be open")
	}
	if a.scene != scPlay {
		t.Fatalf("the credits wait for the exit, scene %v", a.scene)
	}
	a.world.Teleport(game.DoorX(), 10)
	for range 3 {
		a.Update()
	}
	if a.scene != scCredits || a.credBack != scMenu || !a.world.Escaped {
		t.Fatalf("walking out should end the game and roll the credits: scene %v, back %v, escaped %v", a.scene, a.credBack, a.world.Escaped)
	}
	if a.hasSave {
		t.Error("a finished game has no save to continue")
	}
	a.credFrames = creditFadeIn + 1
	a.updateCredits(uiInput{Select: true})
	if a.scene != scMenu {
		t.Fatalf("closing the credits returns to the main menu, scene %v", a.scene)
	}
	for range 30 {
		a.Update()
	}
	if a.scene != scMenu {
		t.Fatalf("the game does not start again by itself, scene %v", a.scene)
	}
}

func TestClearingAFinishedGameDeletesTheSave(t *testing.T) {
	s := &store{dir: t.TempDir()}
	s.saveGame(game.SaveData{Room: 6, HP: 50})
	if _, ok := s.loadGame(); !ok {
		t.Fatal("setup: the save should load")
	}
	s.clearGame()
	if _, ok := s.loadGame(); ok {
		t.Error("the save should be gone")
	}
	s.clearGame() // nothing to delete: not an error
}

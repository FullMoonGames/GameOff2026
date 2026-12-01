package game

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// withBalance runs the test with a modified copy of the built-in balance.
func withBalance(t *testing.T, tweak func(b *Balance)) {
	t.Helper()
	old := bal
	b := DefaultBalance()
	tweak(b)
	UseBalance(b)
	t.Cleanup(func() { UseBalance(old) })
}

// The balance file that ships in the game must be valid; a typo in it is a
// build-time failure, not something a player finds.
func TestShippedBalanceIsValid(t *testing.T) {
	b, err := ParseBalance(defaultBalanceTOML)
	if err != nil {
		t.Fatal(err)
	}
	if b.SchemaVersion != balanceSchema {
		t.Fatalf("schema %d", b.SchemaVersion)
	}
	for _, k := range b.Rooms.EliteOrder {
		if b.Elite(k) == nil {
			t.Fatalf("elite_order names an elite that does not exist: %q", k)
		}
	}
}

// Every field of every struct is filled in from the file, so no gameplay number
// silently stays at Go's zero value. (Numbers that are 0 on purpose are listed.)
func TestEveryBalanceNumberComesFromTheFile(t *testing.T) {
	zeroOK := map[string]bool{
		"Elites.Duelist.KeepMin":         true, // a swordsman wants to be close
		"Elites.Duelist.Slash.MinRange":  true,
		"Elites.Rocketeer.Jump.MinRange": true,
		"Elites.Gunner.Jump.MinRange":    true,
		"Boss.KeepMin":                   true, // he wants to be close
		"Boss.Slash.MinRange":            true,
		"Boss.Slash.Cooldown":            true, // the boss has no move cooldowns on these: his plan decides
		"Boss.Gun.Cooldown":              true,
		"Boss.Missiles.MinRange":         true,
		"Boss.Missiles.Cooldown":         true,
	}
	var walk func(v reflect.Value, path string)
	walk = func(v reflect.Value, path string) {
		switch v.Kind() {
		case reflect.Pointer:
			if !v.IsNil() {
				walk(v.Elem(), path)
			}
		case reflect.Struct:
			for i := range v.NumField() {
				p := v.Type().Field(i).Name
				if path != "" {
					p = path + "." + p
				}
				walk(v.Field(i), p)
			}
		case reflect.Float64:
			if v.Float() == 0 && !zeroOK[path] {
				t.Errorf("%s is zero: is it missing from balance.toml?", path)
			}
		case reflect.Int:
			if v.Int() == 0 && !zeroOK[path] {
				t.Errorf("%s is zero: is it missing from balance.toml?", path)
			}
		}
	}
	walk(reflect.ValueOf(DefaultBalance()), "")
}

func TestBalanceRejectsBadFiles(t *testing.T) {
	good := string(defaultBalanceTOML)
	cases := []struct {
		name, want string
		edit       func(s string) string
	}{
		{"a typo'd key", "unknown key", func(s string) string {
			return strings.Replace(s, "move_speed = 320.0", "move_sped = 320.0", 1)
		}},
		{"a missing key", "missing key hero.move_speed", func(s string) string {
			return strings.Replace(s, "move_speed = 320.0", "", 1)
		}},
		{"a negative number", "must not be negative", func(s string) string {
			return strings.Replace(s, "max_hp = 100.0", "max_hp = -5.0", 1)
		}},
		{"a zero hit point total", "must be above zero", func(s string) string {
			return strings.Replace(s, "max_hp = 100.0", "max_hp = 0.0", 1)
		}},
		{"a wrong schema", "schema_version", func(s string) string {
			return strings.Replace(s, "schema_version = 3", "schema_version = 7", 1)
		}},
		{"a chance above one", "chance", func(s string) string {
			return strings.Replace(s, "block_chance = 0.7", "block_chance = 1.7", 1)
		}},
		{"an attack faster than the minimum wind-up", "min_windup", func(s string) string {
			return strings.Replace(s, "windup = 0.45", "windup = 0.05", 1)
		}},
		{"an elite that does not exist", "not an elite", func(s string) string {
			return strings.Replace(s, `"duelist", "rocketeer"`, `"duelist", "ghost"`, 1)
		}},
		{"a move without its table", "has no [elites.gunner.jump] table", func(s string) string {
			i := strings.Index(s, "[elites.gunner.jump]")
			j := i + strings.Index(s[i:], "\n# ---") // the table runs to the next section divider
			return s[:i] + s[j:]
		}},
		{"a table without its move", "does not list", func(s string) string {
			return strings.Replace(s, `moves = ["gun", "jump"]`, `moves = ["gun"]`, 1)
		}},
		{"a power that costs more than the energy bar", "could never be used", func(s string) string {
			return strings.Replace(s, "[powers.size]              # 3: the coin shield, and tissue that binds\ncost = 1.0", "[powers.size]\ncost = 9.0", 1)
		}},
		{"broken TOML", "", func(s string) string { return s + "\n[[[" }},
	}
	for _, c := range cases {
		edited := c.edit(good)
		if edited == good {
			t.Fatalf("%s: the test edit did not change the file", c.name)
		}
		_, err := ParseBalance([]byte(edited))
		if err == nil {
			t.Errorf("%s: should be rejected", c.name)
			continue
		}
		if !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: error %q should mention %q", c.name, err, c.want)
		}
	}
}

// All the problems in a file are reported together.
func TestBalanceReportsEveryProblemAtOnce(t *testing.T) {
	s := strings.Replace(string(defaultBalanceTOML), "max_hp = 100.0", "max_hp = -1.0", 1)
	s = strings.Replace(s, "max_ult = 100.0", "max_ult = -2.0", 1)
	_, err := ParseBalance([]byte(s))
	if err == nil || !strings.Contains(err.Error(), "hero.max_hp") || !strings.Contains(err.Error(), "hero.max_ult") {
		t.Fatalf("both bad numbers should be listed: %v", err)
	}
}

// A balance file on disk can replace the built-in one without a rebuild.
func TestBalanceFileOverridesTheBuiltInOne(t *testing.T) {
	s := strings.Replace(string(defaultBalanceTOML), "max_hp = 100.0", "max_hp = 250.0", 1)
	path := filepath.Join(t.TempDir(), "balance.toml")
	if err := os.WriteFile(path, []byte(s), 0o644); err != nil {
		t.Fatal(err)
	}
	b, err := LoadBalanceFile(path)
	if err != nil {
		t.Fatal(err)
	}
	old := bal
	UseBalance(b)
	t.Cleanup(func() { UseBalance(old) })
	if w := NewWorld(); w.Hero.HP != 250 {
		t.Fatalf("the hero should start with the file's health, got %.0f", w.Hero.HP)
	}
	if _, err := LoadBalanceFile(filepath.Join(t.TempDir(), "nope.toml")); err == nil {
		t.Fatal("a missing file is an error")
	}
}

// The numbers in the file are the ones the game uses: change one and the game changes.
func TestChangingTheBalanceChangesTheGame(t *testing.T) {
	kick := func() float64 {
		w, e := arena(Melee)
		e.cd = 99
		e.HP, e.MaxHP = 1000, 1000
		w.Hero.Facing = Vec3{X: 1}
		step(w, 1, Input{Kick: true})
		return 1000 - e.HP
	}
	base := kick()
	withBalance(t, func(b *Balance) { b.Hero.Kick.Damage *= 3 })
	if got := kick(); got < base*2.5 {
		t.Fatalf("tripling hero.kick.damage should show: %.1f -> %.1f", base, got)
	}

	withBalance(t, func(b *Balance) { b.Enemies.Melee.HP = 77 })
	if e := newEnemy(Melee, Vec3{X: 100, Y: 100}, 1); e.HP != 77 {
		t.Fatalf("enemies.melee.hp should set the health, got %.0f", e.HP)
	}
	withBalance(t, func(b *Balance) { b.Elites.Duelist.HP = 333 })
	if e := newElite("duelist", Vec3{X: 100, Y: 100}, 1); e.HP != 333 {
		t.Fatalf("elites.duelist.hp should set the health, got %.0f", e.HP)
	}
	withBalance(t, func(b *Balance) { b.Powers.Gravity.Cost = 2 })
	w := emptyArena()
	w.Hero.Energy = 1.5
	step(w, 1, Input{Force: true})
	if w.Grav != nil {
		t.Fatal("powers.gravity.cost = 2 should refuse a cast with 1.5 bars")
	}
}

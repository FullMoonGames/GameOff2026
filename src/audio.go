package main

import (
	"bytes"
	"log"
	"math"
	"math/rand/v2"

	"github.com/ebitengine/oto/v3"

	"github.com/FullMoonGames/GameOff2026/game"
)

const sampleRate = 44100

type wave int

const (
	waveSine wave = iota
	waveSquare
	waveSaw
)

// clip describes one synthesised sound: a pitch sweep with optional noise and
// a decaying envelope. There are no audio assets; everything is generated.
type clip struct {
	f0, f1 float64 // start and end frequency (Hz)
	dur    float64 // seconds
	wave   wave
	noise  float64 // 0..1 share of white noise
	vol    float64
}

var clips = map[game.Sound]clip{
	game.SndKick:     {180, 90, 0.09, waveSine, 0.35, 0.5},
	game.SndFinisher: {140, 50, 0.22, waveSine, 0.5, 0.7},
	game.SndHit:      {260, 120, 0.08, waveSquare, 0.5, 0.35},
	game.SndThrow:    {600, 1500, 0.08, waveSine, 0.6, 0.25},
	game.SndShoot:    {900, 200, 0.12, waveSaw, 0.3, 0.3},
	game.SndPhaseIn:  {1000, 180, 0.18, waveSine, 0, 0.45},
	game.SndPhaseOut: {180, 1000, 0.16, waveSine, 0, 0.4},
	game.SndEject:    {120, 700, 0.25, waveSaw, 0.2, 0.45},
	game.SndSlam:     {110, 35, 0.28, waveSine, 0.6, 0.7},
	game.SndMomentum: {300, 800, 0.22, waveSquare, 0, 0.3},
	game.SndSize:     {200, 420, 0.25, waveSine, 0, 0.45},
	game.SndForce:    {90, 45, 0.5, waveSaw, 0.15, 0.55},
	game.SndTime:     {700, 50, 0.7, waveSine, 0, 0.6},
	game.SndHurt:     {240, 70, 0.22, waveSaw, 0.3, 0.55},
	game.SndKill:     {500, 1100, 0.16, waveSquare, 0, 0.3},
	game.SndDodge:    {1200, 1800, 0.1, waveSine, 0, 0.35},
	game.SndBlock:    {700, 500, 0.09, waveSquare, 0.3, 0.35},
	game.SndTell:     {420, 620, 0.07, waveSquare, 0, 0.22},
	game.SndDash:     {420, 1300, 0.09, waveSine, 0.2, 0.35},
	game.SndKey:      {900, 1500, 0.14, waveSine, 0, 0.4},
	game.SndDoor:     {260, 880, 0.4, waveSaw, 0, 0.4},
	game.SndUIMove:   {660, 660, 0.04, waveSine, 0, 0.25},
	game.SndUISelect: {660, 990, 0.08, waveSquare, 0, 0.3},
	game.SndUIBack:   {520, 340, 0.07, waveSquare, 0, 0.3},
}

// synth renders a clip as 16-bit little-endian stereo PCM.
func synth(c clip) []byte {
	n := int(c.dur * float64(sampleRate))
	buf := make([]byte, n*4)
	rng := rand.New(rand.NewPCG(1, 2))
	phase := 0.0
	attack := sampleRate * 3 / 1000
	for i := range n {
		t := float64(i) / float64(n)
		phase += 2 * math.Pi * (c.f0 + (c.f1-c.f0)*t) / sampleRate
		var s float64
		switch c.wave {
		case waveSine:
			s = math.Sin(phase)
		case waveSquare:
			s = math.Copysign(1, math.Sin(phase))
		case waveSaw:
			s = 2 * (phase/(2*math.Pi) - math.Floor(phase/(2*math.Pi)+0.5))
		}
		s = s*(1-c.noise) + (rng.Float64()*2-1)*c.noise
		env := (1 - t) * (1 - t)
		if i < attack {
			env *= float64(i) / float64(attack)
		}
		v := int16(max(-1, min(1, s*env*c.vol)) * 32767)
		buf[i*4], buf[i*4+1] = byte(v), byte(v>>8)
		buf[i*4+2], buf[i*4+3] = byte(v), byte(v>>8)
	}
	return buf
}

// Audio plays the synthesised effects. A nil *Audio is silent, and so is an
// Audio whose device failed to start: a missing, busy or odd audio device must
// never stop the game from running.
type Audio struct {
	ctx      *oto.Context
	readyCh  <-chan struct{}
	ready    bool
	failed   bool
	pcm      map[game.Sound][]byte
	settings *Settings
	active   []*oto.Player
	lastTick map[game.Sound]int
	tick     int
}

// newAudio opens the audio device. It returns nil (silent) if that fails.
func newAudio(s *Settings) *Audio {
	ctx, ready, err := oto.NewContext(&oto.NewContextOptions{
		SampleRate:   sampleRate,
		ChannelCount: 2,
		Format:       oto.FormatSignedInt16LE,
	})
	if err != nil {
		log.Println("sound is off, audio device unavailable:", err)
		return nil
	}
	a := &Audio{
		ctx:      ctx,
		readyCh:  ready,
		pcm:      make(map[game.Sound][]byte, len(clips)),
		settings: s,
		lastTick: map[game.Sound]int{},
	}
	for id, c := range clips {
		a.pcm[id] = synth(c)
	}
	return a
}

// usable reports whether the device has finished starting and is working. The
// device initialises in the background, so this also notices a late failure.
func (a *Audio) usable() bool {
	if a.failed {
		return false
	}
	if !a.ready {
		select {
		case <-a.readyCh:
			if err := a.ctx.Err(); err != nil {
				log.Println("sound is off, audio device failed to start:", err)
				a.failed = true
				return false
			}
			a.ready = true
		default:
			return false
		}
	}
	return true
}

// Tick advances the audio clock and frees finished players; call once per update.
func (a *Audio) Tick() {
	if a == nil {
		return
	}
	a.tick++
	live := a.active[:0]
	for _, p := range a.active {
		if p.IsPlaying() {
			live = append(live, p)
		} else {
			p.Close()
		}
	}
	a.active = live
}

func (a *Audio) Play(s game.Sound) {
	if a == nil || a.settings.Muted || !a.usable() {
		return
	}
	vol := a.settings.Master * a.settings.Effects
	pcm, ok := a.pcm[s]
	if vol <= 0 || !ok {
		return
	}
	// Collapse bursts of the same effect (a combo can raise several per frame).
	if last, seen := a.lastTick[s]; seen && a.tick-last < 3 {
		return
	}
	a.lastTick[s] = a.tick
	if len(a.active) >= 24 {
		return
	}
	p := a.ctx.NewPlayer(bytes.NewReader(pcm))
	p.SetVolume(vol)
	p.Play()
	a.active = append(a.active, p) // keep a reference so it is not collected mid-play
}

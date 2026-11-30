package game

import (
	"image/color"

	"github.com/FullMoonGames/GameOff2026/entity"
)

type (
	Vec3   = entity.Vec3
	Entity = entity.Entity
)

const (
	ScreenW = 1280
	ScreenH = 720

	// Room dimensions in world units.
	RoomW = 1000.0
	RoomD = 420.0
	RoomH = 260.0

	Dt      = 1.0 / 60.0
	Gravity = 1100.0

	MaxHP     = 100.0
	MaxEnergy = 5.0
	MaxUlt    = 100.0
)

// Energy bars each shift costs. Time shift runs off the ult gauge instead.
const (
	CostDimension = 1
	CostMomentum  = 1
	CostSize      = 1
	CostForce     = 1
)

// Projectile speeds. Enemy shots are fast, so the shooter's wind-up animation
// is what gives the player time to react.
const (
	BulletSpeed = 820.0
	ThrowSpeed  = 780.0
)

// Catppuccin Mocha-ish palette to match the clear colour used in the prototype.
var (
	colBase    = color.RGBA{17, 17, 27, 255}
	colWall    = color.RGBA{30, 30, 46, 255}
	colSide    = color.RGBA{24, 24, 37, 255}
	colFloor   = color.RGBA{38, 39, 58, 255}
	colGrid    = color.RGBA{69, 71, 90, 255}
	colText    = color.RGBA{205, 214, 244, 255}
	colRed     = color.RGBA{243, 139, 168, 255}
	colPeach   = color.RGBA{250, 179, 135, 255}
	colYellow  = color.RGBA{249, 226, 175, 255}
	colGreen   = color.RGBA{166, 227, 161, 255}
	colTeal    = color.RGBA{148, 226, 213, 255}
	colSky     = color.RGBA{137, 220, 235, 255}
	colBlue    = color.RGBA{137, 180, 250, 255}
	colMauve   = color.RGBA{203, 166, 247, 255}
	colSurface = color.RGBA{49, 50, 68, 255}
	colSkin    = color.RGBA{245, 224, 220, 255}
	colWhite   = color.RGBA{255, 255, 255, 255}
)

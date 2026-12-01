package game

import (
	_ "embed"
	"fmt"
	"math"
	"os"
	"reflect"
	"slices"
	"strings"

	"github.com/BurntSushi/toml"
)

// Balance is every tunable gameplay number, loaded from balance.toml. The file
// is the single source of truth: the structs below only give its keys a type.
// Adding a number means adding it to both, and the loader refuses a file that
// has a key the structs do not know, or lacks one they expect.
type Balance struct {
	SchemaVersion int `toml:"schema_version"`

	World       WorldCfg       `toml:"world"`
	Scoring     ScoringCfg     `toml:"scoring"`
	Aura        AuraCfg        `toml:"aura"`
	Synergy     SynergyCfg     `toml:"synergy"`
	Hero        HeroCfg        `toml:"hero"`
	Powers      PowersCfg      `toml:"powers"`
	Enemies     EnemiesCfg     `toml:"enemies"`
	Projectiles ProjectilesCfg `toml:"projectiles"`
	Rooms       RoomsCfg       `toml:"rooms"`
	Elites      ElitesCfg      `toml:"elites"`
	Boss        BossCfg        `toml:"boss"`
}

// balanceSchema is the schema_version this build understands.
const balanceSchema = 3

type WorldCfg struct {
	Gravity        float64 `toml:"gravity"`
	RetryMinHP     float64 `toml:"retry_min_hp"`
	RetryMinEnergy float64 `toml:"retry_min_energy"`
}

type ScoringCfg struct {
	ComboWindow    float64 `toml:"combo_window"`
	ComboStep      float64 `toml:"combo_step"`
	HitAura        float64 `toml:"hit_aura"`
	KillAura       float64 `toml:"kill_aura"`
	DodgeAura      float64 `toml:"dodge_aura"`
	DodgeEnergy    float64 `toml:"dodge_energy"`
	DodgeUlt       float64 `toml:"dodge_ult"`
	CrashAura      float64 `toml:"crash_aura"`
	ChainCrashAura float64 `toml:"chain_crash_aura"`
	SmashAura      float64 `toml:"smash_aura"`
	BlockAura      float64 `toml:"block_aura"`
	BlastAura      float64 `toml:"blast_aura"`
	BombAura       float64 `toml:"bomb_aura"`
	LaserAura      float64 `toml:"laser_aura"`
}

type AuraCfg struct {
	Max            float64 `toml:"max"`
	PerPoint       float64 `toml:"per_point"`
	DecayPerSecond float64 `toml:"decay_per_second"`
	HitLoss        float64 `toml:"hit_loss"`
	RegenBonus     float64 `toml:"regen_bonus"`
	GainBonus      float64 `toml:"gain_bonus"`
	UltRegenAtFull float64 `toml:"ult_regen_at_full"`
}

type SynergyCfg struct {
	BoundMult  float64 `toml:"bound_mult"`
	CaughtMult float64 `toml:"caught_mult"`
	ThrownMult float64 `toml:"thrown_mult"`
	MaxMult    float64 `toml:"max_mult"`
}

type DashCfg struct {
	Distance float64 `toml:"distance"`
	Duration float64 `toml:"duration"`
	Cooldown float64 `toml:"cooldown"`
}

type HeroCfg struct {
	MaxHP               float64  `toml:"max_hp"`
	MaxEnergy           float64  `toml:"max_energy"`
	MaxUlt              float64  `toml:"max_ult"`
	StartEnergy         float64  `toml:"start_energy"`
	EnergyRegen         float64  `toml:"energy_regen"`
	MoveSpeed           float64  `toml:"move_speed"`
	Radius              float64  `toml:"radius"`
	Height              float64  `toml:"height"`
	HurtInvulnerability float64  `toml:"hurt_invulnerability"`
	HurtKnockback       float64  `toml:"hurt_knockback"`
	Kick                KickCfg  `toml:"kick"`
	Dash                DashCfg  `toml:"dash"`
	Throw               ThrowCfg `toml:"throw"`
}

type KickCfg struct {
	Cooldown          float64 `toml:"cooldown"`
	ComboWindow       float64 `toml:"combo_window"`
	Lunge             float64 `toml:"lunge"`
	Reach             float64 `toml:"reach"`
	FrontDot          float64 `toml:"front_dot"`
	HeightTolerance   float64 `toml:"height_tolerance"`
	AutoAimRange      float64 `toml:"auto_aim_range"`
	Damage            float64 `toml:"damage"`
	Knockback         float64 `toml:"knockback"`
	Stun              float64 `toml:"stun"`
	EnergyGain        float64 `toml:"energy_gain"`
	UltGain           float64 `toml:"ult_gain"`
	FinisherDamage    float64 `toml:"finisher_damage"`
	FinisherKnockback float64 `toml:"finisher_knockback"`
	FinisherLift      float64 `toml:"finisher_lift"`
}

type ThrowCfg struct {
	Cooldown       float64 `toml:"cooldown"`
	Speed          float64 `toml:"speed"`
	AutoAimRange   float64 `toml:"auto_aim_range"`
	Life           float64 `toml:"life"`
	PenDamage      float64 `toml:"pen_damage"`
	CoinDamage     float64 `toml:"coin_damage"`
	TissueDamage   float64 `toml:"tissue_damage"`
	TissueBind     float64 `toml:"tissue_bind"`
	KnockBase      float64 `toml:"knock_base"`
	KnockPerDamage float64 `toml:"knock_per_damage"`
	Stun           float64 `toml:"stun"`
	EnergyGain     float64 `toml:"energy_gain"`
	UltGain        float64 `toml:"ult_gain"`
}

type PowersCfg struct {
	Dimension DimensionCfg `toml:"dimension"`
	Momentum  MomentumCfg  `toml:"momentum"`
	Size      SizeCfg      `toml:"size"`
	Gravity   GravityCfg   `toml:"gravity"`
	Time      TimeCfg      `toml:"time"`
}

type DimensionCfg struct {
	Cost            float64 `toml:"cost"`
	BlendTime       float64 `toml:"blend_time"`
	MinStay         float64 `toml:"min_stay"`
	DrainPerSecond  float64 `toml:"drain_per_second"`
	SlideSpeedMult  float64 `toml:"slide_speed_mult"`
	ChainRange      float64 `toml:"chain_range"`
	ChainDamage     float64 `toml:"chain_damage"`
	ChainKnockback  float64 `toml:"chain_knockback"`
	ChainLift       float64 `toml:"chain_lift"`
	ChainStun       float64 `toml:"chain_stun"`
	ChainEnergyGain float64 `toml:"chain_energy_gain"`
	ChainUltGain    float64 `toml:"chain_ult_gain"`
	DodgeWindow     float64 `toml:"dodge_window"`
	ChargeWindow    float64 `toml:"charge_window"`
	ChargeMult      float64 `toml:"charge_mult"`
	ShiftRange      float64 `toml:"shift_range"`
	ShiftNear       float64 `toml:"shift_near" neg:"ok"`
	ShiftHalfWidth  float64 `toml:"shift_half_width"`
	ShiftWiden      float64 `toml:"shift_widen"`
	ProjectileHold  float64 `toml:"projectile_hold"`
}

type MomentumCfg struct {
	Cost            float64 `toml:"cost"`
	Range           float64 `toml:"range"`
	ThrowSpeed      float64 `toml:"throw_speed"`
	ThrowStun       float64 `toml:"throw_stun"`
	ThrowLift       float64 `toml:"throw_lift"`
	UltPerTarget    float64 `toml:"ult_gain_per_target"`
	EnergyPerTarget float64 `toml:"energy_per_target"`
	CrashMult       float64 `toml:"crash_mult"`
	UltPerBullet    float64 `toml:"ult_gain_per_bullet"`
	PullStop        float64 `toml:"pull_stop"`
	PullMinSpeed    float64 `toml:"pull_min_speed"`
	ItemWindow      float64 `toml:"item_window"`
	ItemSpeedMult   float64 `toml:"item_speed_mult"`
	ItemDamageMult  float64 `toml:"item_damage_mult"`
}

type SizeCfg struct {
	Cost          float64 `toml:"cost"`
	MaxRadius     float64 `toml:"max_radius"`
	GrowTime      float64 `toml:"grow_time"`
	Life          float64 `toml:"life"`
	HalfThickness float64 `toml:"half_thickness"`
	SpawnDistance float64 `toml:"spawn_distance"`
	TissueRadius  float64 `toml:"tissue_radius"`
	TissueBind    float64 `toml:"tissue_bind"`
	PushSpeed     float64 `toml:"push_speed"`
	Friction      float64 `toml:"friction"`
	PushLife      float64 `toml:"push_life"`
	MovingSpeed   float64 `toml:"moving_speed"`
	RamBase       float64 `toml:"ram_base"`
	RamPerSpeed   float64 `toml:"ram_per_speed"`
	RamCap        float64 `toml:"ram_cap"`
	RamStun       float64 `toml:"ram_stun"`
	SmashBase     float64 `toml:"smash_base"`
	SmashPerSpeed float64 `toml:"smash_per_speed"`
	SmashCap      float64 `toml:"smash_cap"`
	ShoveDamage   float64 `toml:"shove_damage"`
	ShoveKnock    float64 `toml:"shove_knockback"`
	EnergyGain    float64 `toml:"energy_gain"`
	UltGain       float64 `toml:"ult_gain"`
}

type GravityCfg struct {
	Cost               float64 `toml:"cost"`
	BallSpeed          float64 `toml:"ball_speed"`
	FlightTime         float64 `toml:"flight_time"`
	Life               float64 `toml:"life"`
	Radius             float64 `toml:"radius"`
	Height             float64 `toml:"height"`
	PeakAccel          float64 `toml:"peak_accel"`
	OpenTime           float64 `toml:"open_time"`
	MaxSpeed           float64 `toml:"max_speed"`
	Drag               float64 `toml:"drag"`
	Hold               float64 `toml:"hold"`
	CoreRadius         float64 `toml:"core_radius"`
	ProjectilePull     float64 `toml:"projectile_pull"`
	ProjectileMaxSpeed float64 `toml:"projectile_max_speed"`
	CoinPullMult       float64 `toml:"coin_pull_mult"`
	Boost              float64 `toml:"boost"`
	BoostMin           float64 `toml:"boost_min"`
	BoostMax           float64 `toml:"boost_max"`
	BoostCrashMult     float64 `toml:"boost_crash_mult"`
	CoreDamageRadius   float64 `toml:"core_damage_radius"`
	CoreDamagePerSec   float64 `toml:"core_damage_per_second"`
}

type TimeCfg struct {
	Duration   float64 `toml:"duration"`
	AppearTime float64 `toml:"appear_time"`
	StrikeTime float64 `toml:"strike_time"`
	HoldTime   float64 `toml:"hold_time"`
	Damage     float64 `toml:"damage"`
	Knockback  float64 `toml:"knockback"`
	Lift       float64 `toml:"lift"`
	Stun       float64 `toml:"stun"`
}

type EnemiesCfg struct {
	Common CommonEnemyCfg `toml:"common"`
	Melee  MeleeCfg       `toml:"melee"`
	Ranged RangedCfg      `toml:"ranged"`
	Bomber BomberCfg      `toml:"bomber"`
	Beamer BeamerCfg      `toml:"beamer"`
}

type CommonEnemyCfg struct {
	Accel            float64 `toml:"accel"`
	Decel            float64 `toml:"decel"`
	ImpactThreshold  float64 `toml:"impact_threshold"`
	FallDamagePerSpd float64 `toml:"fall_damage_per_speed"`
	CeilingDamage    float64 `toml:"ceiling_damage"`
	CrashMin         float64 `toml:"crash_min"`
	ThrownMin        float64 `toml:"thrown_min"`
	CrashWallBase    float64 `toml:"crash_wall_base"`
	CrashWallPerSpd  float64 `toml:"crash_wall_per_speed"`
	CrashWallCap     float64 `toml:"crash_wall_cap"`
	CrashEnemyBase   float64 `toml:"crash_enemy_base"`
	CrashEnemyPerSpd float64 `toml:"crash_enemy_per_speed"`
	CrashEnemyCap    float64 `toml:"crash_enemy_cap"`
	CrashSelfDamage  float64 `toml:"crash_self_damage"`
	CrashStun        float64 `toml:"crash_stun"`
	CrashEnergyGain  float64 `toml:"crash_energy_gain"`
	CrashUltGain     float64 `toml:"crash_ult_gain"`
	MinWindup        float64 `toml:"min_windup"`
	WalkMult         float64 `toml:"walk_mult"`
	RunDistance      float64 `toml:"run_distance"`
	MaxAttackers     int     `toml:"max_attackers"`
	PhaseBlend       float64 `toml:"phase_blend"`
	PhaseHold        float64 `toml:"phase_hold"`
	InSurfaceDrag    float64 `toml:"in_surface_drag"`
	EjectBoost       float64 `toml:"eject_boost"`
	EjectTime        float64 `toml:"eject_time"`
	EjectHitBase     float64 `toml:"eject_hit_base"`
	EjectHitPerSpd   float64 `toml:"eject_hit_per_speed"`
	EjectHitCap      float64 `toml:"eject_hit_cap"`
	EjectSlamBase    float64 `toml:"eject_slam_base"`
	EjectSlamPerSpd  float64 `toml:"eject_slam_per_speed"`
	EjectSlamCap     float64 `toml:"eject_slam_cap"`
}

type MeleeCfg struct {
	HP                  float64 `toml:"hp"`
	Radius              float64 `toml:"radius"`
	Height              float64 `toml:"height"`
	MoveSpeed           float64 `toml:"move_speed"`
	StopDistance        float64 `toml:"stop_distance"`
	AttackRange         float64 `toml:"attack_range"`
	Windup              float64 `toml:"windup"`
	StrikeTime          float64 `toml:"strike_time"`
	LungeSpeed          float64 `toml:"lunge_speed"`
	Damage              float64 `toml:"damage"`
	Reach               float64 `toml:"reach"`
	ArcDot              float64 `toml:"arc_dot"`
	HeightTolerance     float64 `toml:"height_tolerance"`
	Recovery            float64 `toml:"recovery"`
	FirstCooldown       float64 `toml:"first_cooldown"`
	FirstCooldownSpread float64 `toml:"first_cooldown_spread"`
}

type RangedCfg struct {
	HP                  float64 `toml:"hp"`
	Radius              float64 `toml:"radius"`
	Height              float64 `toml:"height"`
	MoveSpeed           float64 `toml:"move_speed"`
	StrafeSpeed         float64 `toml:"strafe_speed"`
	RetreatDistance     float64 `toml:"retreat_distance"`
	ApproachDistance    float64 `toml:"approach_distance"`
	AttackRange         float64 `toml:"attack_range"`
	Windup              float64 `toml:"windup"`
	AimLock             float64 `toml:"aim_lock"`
	Damage              float64 `toml:"damage"`
	Cooldown            float64 `toml:"cooldown"`
	CooldownSpread      float64 `toml:"cooldown_spread"`
	FirstCooldown       float64 `toml:"first_cooldown"`
	FirstCooldownSpread float64 `toml:"first_cooldown_spread"`
	StrafeFlipChance    float64 `toml:"strafe_flip_chance"`
}

type ProjectilesCfg struct {
	Bullet  BulletCfg  `toml:"bullet"`
	Missile MissileCfg `toml:"missile"`
	Bomb    BombCfg    `toml:"bomb"`
	Laser   LaserCfg   `toml:"laser"`
	Reflect ReflectCfg `toml:"reflect"`
}

type BulletCfg struct {
	Speed  float64 `toml:"speed"`
	Life   float64 `toml:"life"`
	Radius float64 `toml:"radius"`
}

type MissileCfg struct {
	LaunchSpeed float64 `toml:"launch_speed"`
	CruiseSpeed float64 `toml:"cruise_speed"`
	Accel       float64 `toml:"accel"`
	TurnRate    float64 `toml:"turn_rate"`
	ArmTime     float64 `toml:"arm_time"`
	Life        float64 `toml:"life"`
	Radius      float64 `toml:"radius"`
	Damage      float64 `toml:"damage"`
	LaunchClimb float64 `toml:"launch_climb"`
	ClimbSpread float64 `toml:"climb_spread"`
	ArmStagger  float64 `toml:"arm_stagger"`
	HurtInvuln  float64 `toml:"hurt_invulnerability"`
}

type ReflectCfg struct {
	SpeedUp    float64 `toml:"speed_up"`
	DamageMult float64 `toml:"damage_mult"`
	MinLife    float64 `toml:"min_life"`
}

type RoomsCfg struct {
	HPScalePerRoom         float64  `toml:"hp_scale_per_room"`
	RegularBase            int      `toml:"regular_base"`
	RegularPerRooms        int      `toml:"regular_per_rooms"`
	RegularMax             int      `toml:"regular_max"`
	RangedShare            float64  `toml:"ranged_share"`
	BomberFromRoom         int      `toml:"bomber_from_room"`
	BeamerFromRoom         int      `toml:"beamer_from_room"`
	SpawnMargin            float64  `toml:"spawn_margin"`
	SpawnMinHeroDistance   float64  `toml:"spawn_min_hero_distance"`
	EliteOrder             []string `toml:"elite_order"`
	ClearHealHP            float64  `toml:"clear_heal_hp"`
	ClearEnergy            float64  `toml:"clear_energy"`
	ArrivalInvulnerability float64  `toml:"arrival_invulnerability"`
	KeyPickupRadius        float64  `toml:"key_pickup_radius"`
	KeyMagnetRadius        float64  `toml:"key_magnet_radius"`
	KeyMagnetSpeed         float64  `toml:"key_magnet_speed"`
	DoorXFraction          float64  `toml:"door_x_fraction"`
	DoorHalfWidth          float64  `toml:"door_half_width"`
	DoorDepth              float64  `toml:"door_depth"`
}

type ElitesCfg struct {
	Common    EliteCommonCfg `toml:"common"`
	Duelist   EliteCfg       `toml:"duelist"`
	Rocketeer EliteCfg       `toml:"rocketeer"`
	Gunner    EliteCfg       `toml:"gunner"`
}

type EliteCommonCfg struct {
	StunScale        float64 `toml:"stun_scale"`
	PushScale        float64 `toml:"push_scale"`
	AttackPause      float64 `toml:"attack_pause"`
	BlockDamageMult  float64 `toml:"block_damage_mult"`
	BlockKnockMult   float64 `toml:"block_knock_mult"`
	BlockDuration    float64 `toml:"block_duration"`
	BlockCooldown    float64 `toml:"block_cooldown"`
	BlockRange       float64 `toml:"block_range"`
	BlockChance      float64 `toml:"block_chance"`
	DodgeDistance    float64 `toml:"dodge_distance"`
	DodgeTime        float64 `toml:"dodge_time"`
	DodgeImmuneTime  float64 `toml:"dodge_immune_time"`
	DodgeCooldown    float64 `toml:"dodge_cooldown"`
	DodgeReactTime   float64 `toml:"dodge_react_time"`
	DodgeReactChance float64 `toml:"dodge_react_chance"`
	DodgeIdleChance  float64 `toml:"dodge_idle_chance"`
	KeyBobHeight     float64 `toml:"key_bob_height"`
}

// EliteCfg is one kind of elite. Moves names what it can do, and each name needs
// its table below (and nothing else may have one).
type EliteCfg struct {
	Name      string   `toml:"name"`
	HP        float64  `toml:"hp"`
	Radius    float64  `toml:"radius"`
	Height    float64  `toml:"height"`
	MoveSpeed float64  `toml:"move_speed"`
	KeepMin   float64  `toml:"keep_min"`
	KeepMax   float64  `toml:"keep_max"`
	CanBlock  bool     `toml:"can_block"`
	CanDodge  bool     `toml:"can_dodge"`
	Moves     []string `toml:"moves"`

	Slash       *SlashCfg       `toml:"slash"`
	DodgeAttack *DodgeAttackCfg `toml:"dodge_attack"`
	Jump        *JumpCfg        `toml:"jump"`
	Gun         *GunCfg         `toml:"gun"`
	Missiles    *MissilesCfg    `toml:"missiles"`
}

type SlashCfg struct {
	MinRange   float64 `toml:"min_range"`
	MaxRange   float64 `toml:"max_range"`
	Windup     float64 `toml:"windup"`
	StrikeTime float64 `toml:"strike_time"`
	LungeSpeed float64 `toml:"lunge_speed"`
	Damage     float64 `toml:"damage"`
	Reach      float64 `toml:"reach"`
	ArcDot     float64 `toml:"arc_dot"`
	Recovery   float64 `toml:"recovery"`
	Cooldown   float64 `toml:"cooldown"`
}

type DodgeAttackCfg struct {
	MinRange     float64 `toml:"min_range"`
	MaxRange     float64 `toml:"max_range"`
	Windup       float64 `toml:"windup"`
	LockTime     float64 `toml:"lock_time"`
	DashSpeed    float64 `toml:"dash_speed"`
	DashStop     float64 `toml:"dash_stop"`
	FollowWindup float64 `toml:"follow_windup"`
	StrikeTime   float64 `toml:"strike_time"`
	Damage       float64 `toml:"damage"`
	Reach        float64 `toml:"reach"`
	ArcDot       float64 `toml:"arc_dot"`
	Recovery     float64 `toml:"recovery"`
	Cooldown     float64 `toml:"cooldown"`
}

type JumpCfg struct {
	MinRange float64 `toml:"min_range"`
	MaxRange float64 `toml:"max_range"`
	Windup   float64 `toml:"windup"`
	LockTime float64 `toml:"lock_time"`
	AirTime  float64 `toml:"air_time"`
	Apex     float64 `toml:"apex"`
	Radius   float64 `toml:"radius"`
	Damage   float64 `toml:"damage"`
	Recovery float64 `toml:"recovery"`
	Cooldown float64 `toml:"cooldown"`
}

type GunCfg struct {
	MinRange float64 `toml:"min_range"`
	MaxRange float64 `toml:"max_range"`
	Windup   float64 `toml:"windup"`
	AimLock  float64 `toml:"aim_lock"`
	Burst    int     `toml:"burst"`
	Interval float64 `toml:"interval"`
	Damage   float64 `toml:"damage"`
	Spread   float64 `toml:"spread"`
	Recovery float64 `toml:"recovery"`
	Cooldown float64 `toml:"cooldown"`
}

type MissilesCfg struct {
	MinRange  float64 `toml:"min_range"`
	MaxRange  float64 `toml:"max_range"`
	Windup    float64 `toml:"windup"`
	Count     int     `toml:"count"`
	SalvoTime float64 `toml:"salvo_time"`
	Fan       float64 `toml:"fan"`
	Recovery  float64 `toml:"recovery"`
	Cooldown  float64 `toml:"cooldown"`
}

// Elite returns the elite kind with that key ("duelist", "rocketeer", "gunner").
func (b *Balance) Elite(kind string) *EliteCfg {
	switch kind {
	case "duelist":
		return &b.Elites.Duelist
	case "rocketeer":
		return &b.Elites.Rocketeer
	case "gunner":
		return &b.Elites.Gunner
	}
	return nil
}

//go:embed balance.toml
var defaultBalanceTOML []byte

// bal is the balance in force. It starts as the embedded balance.toml and can be
// replaced once at start-up with UseBalance (see LoadBalanceFile).
var bal = DefaultBalance()

// DefaultBalance parses the balance.toml built into the game. It panics if the
// file is invalid: a broken shipped file is a build error, which a test catches.
func DefaultBalance() *Balance {
	b, err := ParseBalance(defaultBalanceTOML)
	if err != nil {
		panic("embedded balance.toml: " + err.Error())
	}
	return b
}

// UseBalance makes b the balance for every world created from now on.
func UseBalance(b *Balance) { bal = b }

// CurrentBalance returns the balance in force.
func CurrentBalance() *Balance { return bal }

// LoadBalanceFile reads and validates a balance file from disk.
func LoadBalanceFile(path string) (*Balance, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	b, err := ParseBalance(data)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return b, nil
}

// ParseBalance decodes and validates balance TOML. Every problem found is
// reported together, so a designer can fix a file in one go.
func ParseBalance(data []byte) (*Balance, error) {
	var b Balance
	md, err := toml.Decode(string(data), &b)
	if err != nil {
		return nil, err
	}
	var errs []string
	for _, k := range md.Undecoded() {
		errs = append(errs, "unknown key "+k.String())
	}
	checkKeys(md, reflect.ValueOf(b), nil, &errs)
	if len(errs) == 0 {
		errs = b.validate()
	}
	if len(errs) > 0 {
		return nil, fmt.Errorf("invalid balance:\n  %s", strings.Join(errs, "\n  "))
	}
	return &b, nil
}

// checkKeys walks the structs and reports keys the file lacks and numbers that
// are not finite or are negative (a field tagged neg:"ok" may be negative).
// Optional tables (pointer fields) are only checked when present.
func checkKeys(md toml.MetaData, v reflect.Value, path []string, errs *[]string) {
	t := v.Type()
	for i := range t.NumField() {
		f := t.Field(i)
		p := append(slices.Clone(path), f.Tag.Get("toml"))
		fv := v.Field(i)
		if fv.Kind() == reflect.Pointer {
			if fv.IsNil() {
				continue
			}
			fv = fv.Elem()
		}
		if fv.Kind() == reflect.Struct {
			checkKeys(md, fv, p, errs)
			continue
		}
		name := strings.Join(p, ".")
		if !md.IsDefined(p...) {
			*errs = append(*errs, "missing key "+name)
			continue
		}
		switch fv.Kind() {
		case reflect.Float64:
			x := fv.Float()
			switch {
			case math.IsNaN(x) || math.IsInf(x, 0):
				*errs = append(*errs, name+" is not a finite number")
			case x < 0 && f.Tag.Get("neg") != "ok":
				*errs = append(*errs, fmt.Sprintf("%s = %g must not be negative", name, x))
			}
		case reflect.Int:
			if fv.Int() < 0 {
				*errs = append(*errs, fmt.Sprintf("%s = %d must not be negative", name, fv.Int()))
			}
		}
	}
}

var eliteMoves = []string{"slash", "dodge_attack", "jump", "gun", "missiles"}

// validate holds the rules that need more than a range per number.
func (b *Balance) validate() []string {
	var errs []string
	bad := func(format string, a ...any) { errs = append(errs, fmt.Sprintf(format, a...)) }
	pos := func(name string, v float64) {
		if v <= 0 {
			bad("%s = %g must be above zero", name, v)
		}
	}
	chance := func(name string, v float64) {
		if v > 1 {
			bad("%s = %g is a chance and cannot be above 1", name, v)
		}
	}
	// Every attack is announced: nothing may land sooner than min_windup.
	windup := func(name string, v float64) {
		if v < b.Enemies.Common.MinWindup {
			bad("%s = %g is below enemies.common.min_windup (%g)", name, v, b.Enemies.Common.MinWindup)
		}
	}

	if b.SchemaVersion != balanceSchema {
		bad("schema_version = %d, this build reads %d", b.SchemaVersion, balanceSchema)
	}
	h := b.Hero
	pos("hero.max_hp", h.MaxHP)
	pos("hero.dash.distance", h.Dash.Distance)
	pos("hero.dash.duration", h.Dash.Duration)
	pos("aura.max", b.Aura.Max)
	if b.Synergy.MaxMult < 1 {
		bad("synergy.max_mult = %g must be at least 1", b.Synergy.MaxMult)
	}
	pos("hero.max_energy", h.MaxEnergy)
	pos("hero.max_ult", h.MaxUlt)
	pos("hero.move_speed", h.MoveSpeed)
	pos("hero.radius", h.Radius)
	pos("hero.height", h.Height)
	if h.StartEnergy > h.MaxEnergy {
		bad("hero.start_energy = %g is above hero.max_energy", h.StartEnergy)
	}
	for name, c := range map[string]float64{
		"powers.dimension.cost": b.Powers.Dimension.Cost, "powers.momentum.cost": b.Powers.Momentum.Cost,
		"powers.size.cost": b.Powers.Size.Cost, "powers.gravity.cost": b.Powers.Gravity.Cost,
	} {
		if c > h.MaxEnergy {
			bad("%s = %g is more than hero.max_energy, the power could never be used", name, c)
		}
	}
	pos("powers.gravity.radius", b.Powers.Gravity.Radius)
	pos("powers.gravity.flight_time", b.Powers.Gravity.FlightTime)
	pos("powers.gravity.open_time", b.Powers.Gravity.OpenTime)
	pos("powers.momentum.range", b.Powers.Momentum.Range)
	pos("powers.size.max_radius", b.Powers.Size.MaxRadius)
	pos("powers.size.grow_time", b.Powers.Size.GrowTime)
	pos("powers.time.duration", b.Powers.Time.Duration)
	pos("powers.time.strike_time", b.Powers.Time.StrikeTime)
	if t := b.Powers.Time; t.AppearTime+t.StrikeTime+t.HoldTime+0.3 > t.Duration {
		bad("powers.time: appear_time + strike_time + hold_time leave less than 0.3 s for the wind-up of the punch")
	}
	pos("enemies.common.run_distance", b.Enemies.Common.RunDistance)
	if m := b.Enemies.Common.WalkMult; m <= 0 || m > 1 {
		bad("enemies.common.walk_mult = %g, want more than 0 and at most 1", m)
	}
	pos("world.gravity", b.World.Gravity)

	pos("enemies.melee.hp", b.Enemies.Melee.HP)
	pos("enemies.ranged.hp", b.Enemies.Ranged.HP)
	pos("enemies.common.accel", b.Enemies.Common.Accel)
	pos("enemies.common.decel", b.Enemies.Common.Decel)
	pos("enemies.common.min_windup", b.Enemies.Common.MinWindup)
	windup("enemies.melee.windup", b.Enemies.Melee.Windup)
	windup("enemies.ranged.windup", b.Enemies.Ranged.Windup)
	windup("enemies.bomber.windup", b.Enemies.Bomber.Windup)
	windup("enemies.beamer.blink_time", b.Enemies.Beamer.BlinkTime)
	pos("enemies.bomber.hp", b.Enemies.Bomber.HP)
	pos("enemies.beamer.hp", b.Enemies.Beamer.HP)
	pos("enemies.beamer.beam_time", b.Enemies.Beamer.BeamTime)
	pos("projectiles.bomb.fuse", b.Projectiles.Bomb.Fuse)
	pos("projectiles.bomb.flight_time", b.Projectiles.Bomb.FlightTime)
	pos("projectiles.bomb.gravity", b.Projectiles.Bomb.Gravity)
	pos("projectiles.bomb.blast_radius", b.Projectiles.Bomb.BlastRadius)
	pos("projectiles.laser.width", b.Projectiles.Laser.Width)
	pos("projectiles.laser.range", b.Projectiles.Laser.Range)
	chance("enemies.bomber.strafe_flip_chance", b.Enemies.Bomber.StrafeFlipChance)
	chance("enemies.beamer.strafe_flip_chance", b.Enemies.Beamer.StrafeFlipChance)
	if b.Projectiles.Bomb.Fuse <= b.Projectiles.Bomb.FlightTime {
		bad("projectiles.bomb.fuse = %g must be longer than flight_time = %g, or a bomb would blow up in the air", b.Projectiles.Bomb.Fuse, b.Projectiles.Bomb.FlightTime)
	}
	if b.Enemies.Beamer.LockTime >= b.Enemies.Beamer.BlinkTime {
		bad("enemies.beamer.lock_time = %g must be shorter than blink_time = %g", b.Enemies.Beamer.LockTime, b.Enemies.Beamer.BlinkTime)
	}
	if b.Rooms.BomberFromRoom < 1 || b.Rooms.BeamerFromRoom < 1 {
		bad("rooms.bomber_from_room and beamer_from_room must be at least 1")
	}
	chance("enemies.ranged.strafe_flip_chance", b.Enemies.Ranged.StrafeFlipChance)
	pos("projectiles.bullet.speed", b.Projectiles.Bullet.Speed)
	pos("projectiles.missile.cruise_speed", b.Projectiles.Missile.CruiseSpeed)
	pos("projectiles.missile.turn_rate", b.Projectiles.Missile.TurnRate)
	pos("projectiles.missile.life", b.Projectiles.Missile.Life)

	r := b.Rooms
	pos("rooms.regular_per_rooms", float64(r.RegularPerRooms))
	chance("rooms.ranged_share", r.RangedShare)
	chance("rooms.door_x_fraction", r.DoorXFraction)
	if r.RegularMax < r.RegularBase {
		bad("rooms.regular_max = %d is below rooms.regular_base = %d", r.RegularMax, r.RegularBase)
	}
	if len(r.EliteOrder) == 0 {
		bad("rooms.elite_order must name at least one elite")
	}
	for _, n := range r.EliteOrder {
		if b.Elite(n) == nil {
			bad("rooms.elite_order: %q is not an elite (duelist, rocketeer, gunner)", n)
		}
	}

	c := b.Elites.Common
	for name, v := range map[string]float64{
		"block_chance": c.BlockChance, "dodge_react_chance": c.DodgeReactChance,
		"dodge_idle_chance": c.DodgeIdleChance, "block_damage_mult": c.BlockDamageMult,
		"block_knock_mult": c.BlockKnockMult, "stun_scale": c.StunScale, "push_scale": c.PushScale,
	} {
		chance("elites.common."+name, v)
	}
	pos("elites.common.dodge_time", c.DodgeTime)
	pos("elites.common.block_duration", c.BlockDuration)
	for _, name := range []string{"duelist", "rocketeer", "gunner"} {
		errs = append(errs, b.validateElite(name, windup, pos)...)
	}
	errs = append(errs, b.validateBoss(windup, pos, chance)...)
	return errs
}

func (b *Balance) validateElite(key string, windup func(string, float64), pos func(string, float64)) []string {
	var errs []string
	e := b.Elite(key)
	p := "elites." + key
	bad := func(format string, a ...any) { errs = append(errs, fmt.Sprintf(format, a...)) }
	pos(p+".hp", e.HP)
	pos(p+".radius", e.Radius)
	pos(p+".height", e.Height)
	pos(p+".move_speed", e.MoveSpeed)
	if e.KeepMax < e.KeepMin {
		bad("%s.keep_max = %g is below keep_min = %g", p, e.KeepMax, e.KeepMin)
	}
	if len(e.Moves) == 0 {
		bad("%s.moves must list at least one move", p)
	}
	has := map[string]bool{
		"slash": e.Slash != nil, "dodge_attack": e.DodgeAttack != nil, "jump": e.Jump != nil,
		"gun": e.Gun != nil, "missiles": e.Missiles != nil,
	}
	listed := map[string]bool{}
	for _, m := range e.Moves {
		if !slices.Contains(eliteMoves, m) {
			bad("%s.moves: %q is not a move (%s)", p, m, strings.Join(eliteMoves, ", "))
			continue
		}
		listed[m] = true
		if !has[m] {
			bad("%s lists the move %q but has no [%s.%s] table", p, m, p, m)
		}
	}
	for m, ok := range has {
		if ok && !listed[m] {
			bad("%s has a [%s.%s] table but does not list %q in moves", p, p, m, m)
		}
	}
	// Cooldowns keep any move from being spammed; windups keep it reactable.
	if s := e.Slash; s != nil {
		windup(p+".slash.windup", s.Windup)
		pos(p+".slash.cooldown", s.Cooldown)
	}
	if d := e.DodgeAttack; d != nil {
		windup(p+".dodge_attack.windup", d.Windup)
		pos(p+".dodge_attack.cooldown", d.Cooldown)
		pos(p+".dodge_attack.dash_speed", d.DashSpeed)
	}
	if j := e.Jump; j != nil {
		windup(p+".jump.windup", j.Windup)
		pos(p+".jump.cooldown", j.Cooldown)
		pos(p+".jump.air_time", j.AirTime)
	}
	if g := e.Gun; g != nil {
		windup(p+".gun.windup", g.Windup)
		pos(p+".gun.cooldown", g.Cooldown)
		if g.Burst < 1 {
			bad("%s.gun.burst must be at least 1", p)
		}
	}
	if m := e.Missiles; m != nil {
		windup(p+".missiles.windup", m.Windup)
		pos(p+".missiles.cooldown", m.Cooldown)
		if m.Count < 1 {
			bad("%s.missiles.count must be at least 1", p)
		}
	}
	return errs
}

// BomberCfg is the enemy that lobs bombs.
type BomberCfg struct {
	HP                  float64 `toml:"hp"`
	Radius              float64 `toml:"radius"`
	Height              float64 `toml:"height"`
	MoveSpeed           float64 `toml:"move_speed"`
	StrafeSpeed         float64 `toml:"strafe_speed"`
	RetreatDistance     float64 `toml:"retreat_distance"`
	ApproachDistance    float64 `toml:"approach_distance"`
	MinRange            float64 `toml:"min_range"`
	AttackRange         float64 `toml:"attack_range"`
	Windup              float64 `toml:"windup"`
	AimLock             float64 `toml:"aim_lock"`
	Cooldown            float64 `toml:"cooldown"`
	CooldownSpread      float64 `toml:"cooldown_spread"`
	FirstCooldown       float64 `toml:"first_cooldown"`
	FirstCooldownSpread float64 `toml:"first_cooldown_spread"`
	StrafeFlipChance    float64 `toml:"strafe_flip_chance"`
	MaxLive             int     `toml:"max_live"`
}

// BeamerCfg is the enemy that fires a laser beam.
type BeamerCfg struct {
	HP                  float64 `toml:"hp"`
	Radius              float64 `toml:"radius"`
	Height              float64 `toml:"height"`
	MoveSpeed           float64 `toml:"move_speed"`
	StrafeSpeed         float64 `toml:"strafe_speed"`
	RetreatDistance     float64 `toml:"retreat_distance"`
	ApproachDistance    float64 `toml:"approach_distance"`
	AttackRange         float64 `toml:"attack_range"`
	BlinkTime           float64 `toml:"blink_time"`
	LockTime            float64 `toml:"lock_time"`
	BeamTime            float64 `toml:"beam_time"`
	Cooldown            float64 `toml:"cooldown"`
	CooldownSpread      float64 `toml:"cooldown_spread"`
	FirstCooldown       float64 `toml:"first_cooldown"`
	FirstCooldownSpread float64 `toml:"first_cooldown_spread"`
	StrafeFlipChance    float64 `toml:"strafe_flip_chance"`
}

type BombCfg struct {
	FlightTime  float64 `toml:"flight_time"`
	Gravity     float64 `toml:"gravity"`
	Fuse        float64 `toml:"fuse"`
	Radius      float64 `toml:"radius"`
	BlastRadius float64 `toml:"blast_radius"`
	Damage      float64 `toml:"damage"`
	EnemyDamage float64 `toml:"enemy_damage"`
	BlastKnock  float64 `toml:"blast_knock"`
	BlastLift   float64 `toml:"blast_lift"`
	BlastStun   float64 `toml:"blast_stun"`
	EnergyGain  float64 `toml:"energy_gain"`
	UltGain     float64 `toml:"ult_gain"`
	Bounce      float64 `toml:"bounce"`
	Friction    float64 `toml:"friction"`
	PushSpeed   float64 `toml:"push_speed"`
	PushLift    float64 `toml:"push_lift"`
	PushMinFuse float64 `toml:"push_min_fuse"`
}

type LaserCfg struct {
	Range        float64 `toml:"range"`
	Width        float64 `toml:"width"`
	Damage       float64 `toml:"damage"`
	Bend         float64 `toml:"bend"`
	AbsorbRadius float64 `toml:"absorb_radius"`
	CoinDrain    float64 `toml:"coin_drain"`
}

// BossCfg is the boss: a cybernetic human with the hero's own powers (see boss.go).
// He reuses the elite's sword, gun and missile moves and adds the gap close, the
// gravity holes, the shove, the nullify pulse and the ultimate. Nothing here is
// optional.
type BossCfg struct {
	Name      string  `toml:"name"`
	Room      int     `toml:"room"` // the room that holds him instead of the usual enemies
	HP        float64 `toml:"hp"`
	Radius    float64 `toml:"radius"`
	Height    float64 `toml:"height"`
	MoveSpeed float64 `toml:"move_speed"`
	KeepMin   float64 `toml:"keep_min"`
	KeepMax   float64 `toml:"keep_max"`

	Phase2HP    float64   `toml:"phase2_hp"`    // below this share of his health he speeds up
	Phase2Speed float64   `toml:"phase2_speed"` // ... his pauses and cooldowns are this share as long
	PlanPause   float64   `toml:"plan_pause"`   // rest between two plans
	ChainWindup float64   `toml:"chain_windup"` // wind-up of the second and third hit of a chain
	ChainGap    float64   `toml:"chain_gap"`    // pause between the moves of one plan
	StunArmor   float64   `toml:"stun_armor"`   // hits that would stun him for less than this do not interrupt him
	UltHP       []float64 `toml:"ult_hp"`       // he uses his ultimate each time his health falls below one of these

	Weights  BossWeightsCfg `toml:"weights"`
	Slash    SlashCfg       `toml:"slash"`
	Gun      GunCfg         `toml:"gun"`
	Missiles MissilesCfg    `toml:"missiles"`
	GapClose GapCloseCfg    `toml:"gap_close"`
	Hole     HoleCfg        `toml:"hole"`
	Push     PushCfg        `toml:"push"`
	Nullify  NullifyCfg     `toml:"nullify"`
	Ult      BossUltCfg     `toml:"ult"`
}

// BossWeightsCfg is how likely each plan is when it is available.
type BossWeightsCfg struct {
	Blade   float64 `toml:"blade"`    // two sword hits, then a missile swarm
	GunRush float64 `toml:"gun_rush"` // bullets, a gap close, then one to three sword hits
	Hole    float64 `toml:"hole"`
	Push    float64 `toml:"push"`
	Nullify float64 `toml:"nullify"`
}

type GapCloseCfg struct {
	TriggerDistance float64 `toml:"trigger_distance"` // farther than this for trigger_time and he closes in
	TriggerTime     float64 `toml:"trigger_time"`
	DashSpeed       float64 `toml:"dash_speed"`
	DashStop        float64 `toml:"dash_stop"`
	FollowWindup    float64 `toml:"follow_windup"` // the short beat between landing and the first hit
	StrikeTime      float64 `toml:"strike_time"`
	Damage          float64 `toml:"damage"`
	Reach           float64 `toml:"reach"`
	ArcDot          float64 `toml:"arc_dot"`
	Recovery        float64 `toml:"recovery"`
	Cooldown        float64 `toml:"cooldown"`
}

// HoleCfg is his gravity shift: a ball that opens into a black hole (pulls) or a
// white hole (pushes). The hero's opposite hole cancels it.
type HoleCfg struct {
	Windup      float64 `toml:"windup"`
	MinRange    float64 `toml:"min_range"`
	MaxRange    float64 `toml:"max_range"`
	FlightTime  float64 `toml:"flight_time"`
	Life        float64 `toml:"life"`
	PullSpeed   float64 `toml:"pull_speed"`  // the strongest drag on the hero, at the centre
	CoreRadius  float64 `toml:"core_radius"` // damage inside this
	CoreDamage  float64 `toml:"core_damage"` // per tick
	CoreTick    float64 `toml:"core_tick"`
	BlackChance float64 `toml:"black_chance"` // the rest are white holes
	Recovery    float64 `toml:"recovery"`
	Cooldown    float64 `toml:"cooldown"`
}

// PushCfg is his momentum shift. A push throws the hero away; a pull drags him in.
// The hero's opposite Momentum cast, made shortly before it lands, cancels it.
type PushCfg struct {
	Windup        float64 `toml:"windup"`
	Range         float64 `toml:"range"`
	Speed         float64 `toml:"speed"`
	Decay         float64 `toml:"decay"` // per second: the shove covers about speed / decay units
	Damage        float64 `toml:"damage"`
	WallDamage    float64 `toml:"wall_damage"`
	WallSpeed     float64 `toml:"wall_speed"`
	CounterWindow float64 `toml:"counter_window"`
	PullChance    float64 `toml:"pull_chance"` // chance of a pull when the hero is farther than pull_from
	PullFrom      float64 `toml:"pull_from"`
	Stagger       float64 `toml:"stagger"` // how long a countered shove leaves him open
	Recovery      float64 `toml:"recovery"`
	Cooldown      float64 `toml:"cooldown"`
}

// NullifyCfg is the pulse that switches the hero's powers off.
type NullifyCfg struct {
	Windup     float64 `toml:"windup"`
	RingSpeed  float64 `toml:"ring_speed"`
	RingRadius float64 `toml:"ring_radius"`
	Duration   float64 `toml:"duration"`
	FirstDelay float64 `toml:"first_delay"`
	Recovery   float64 `toml:"recovery"`
	Cooldown   float64 `toml:"cooldown"`
}

// BossUltCfg is his 4D shift. Only the hero's own ultimate, cast during the
// wind-up, stops it.
type BossUltCfg struct {
	Windup       float64 `toml:"windup"`
	StrikeTime   float64 `toml:"strike_time"` // how long time is frozen
	ImpactAt     float64 `toml:"impact_at"`   // when in that time the blows land
	Damage       float64 `toml:"damage"`
	ClashDamage  float64 `toml:"clash_damage"` // what he takes when the hero's ultimate meets his
	ClashStagger float64 `toml:"clash_stagger"`
	Recovery     float64 `toml:"recovery"`
	Cooldown     float64 `toml:"cooldown"`
}

func (b *Balance) validateBoss(windup, pos func(string, float64), chance func(string, float64)) []string {
	var errs []string
	bad := func(format string, a ...any) { errs = append(errs, fmt.Sprintf(format, a...)) }
	c := &b.Boss
	if c.Room < 2 {
		bad("boss.room = %d must be at least 2", c.Room)
	}
	pos("boss.hp", c.HP)
	pos("boss.radius", c.Radius)
	pos("boss.height", c.Height)
	pos("boss.move_speed", c.MoveSpeed)
	if c.KeepMax < c.KeepMin {
		bad("boss.keep_max = %g is below keep_min = %g", c.KeepMax, c.KeepMin)
	}
	if c.Phase2HP <= 0 || c.Phase2HP >= 1 {
		bad("boss.phase2_hp = %g must be between 0 and 1", c.Phase2HP)
	}
	if c.Phase2Speed <= 0 || c.Phase2Speed > 1 {
		bad("boss.phase2_speed = %g must be above 0 and at most 1", c.Phase2Speed)
	}
	for _, h := range c.UltHP {
		if h <= 0 || h >= 1 {
			bad("boss.ult_hp has %g: each must be between 0 and 1", h)
		}
	}
	windup("boss.chain_windup", c.ChainWindup)
	windup("boss.slash.windup", c.Slash.Windup)
	windup("boss.gun.windup", c.Gun.Windup)
	windup("boss.missiles.windup", c.Missiles.Windup)
	windup("boss.gap_close.follow_windup", c.GapClose.FollowWindup)
	windup("boss.hole.windup", c.Hole.Windup)
	windup("boss.push.windup", c.Push.Windup)
	windup("boss.nullify.windup", c.Nullify.Windup)
	windup("boss.ult.windup", c.Ult.Windup)
	pos("boss.gap_close.dash_speed", c.GapClose.DashSpeed)
	pos("boss.gap_close.trigger_time", c.GapClose.TriggerTime)
	pos("boss.hole.flight_time", c.Hole.FlightTime)
	pos("boss.hole.life", c.Hole.Life)
	pos("boss.hole.core_tick", c.Hole.CoreTick)
	pos("boss.push.speed", c.Push.Speed)
	pos("boss.push.decay", c.Push.Decay)
	pos("boss.push.counter_window", c.Push.CounterWindow)
	pos("boss.nullify.ring_speed", c.Nullify.RingSpeed)
	pos("boss.nullify.ring_radius", c.Nullify.RingRadius)
	pos("boss.nullify.duration", c.Nullify.Duration)
	pos("boss.ult.strike_time", c.Ult.StrikeTime)
	chance("boss.hole.black_chance", c.Hole.BlackChance)
	chance("boss.push.pull_chance", c.Push.PullChance)
	if c.Gun.Burst < 1 {
		bad("boss.gun.burst must be at least 1")
	}
	if c.Missiles.Count < 1 {
		bad("boss.missiles.count must be at least 1")
	}
	if c.Ult.ImpactAt <= 0 || c.Ult.ImpactAt >= c.Ult.StrikeTime {
		bad("boss.ult.impact_at = %g must be inside strike_time = %g", c.Ult.ImpactAt, c.Ult.StrikeTime)
	}
	w := c.Weights
	if w.Blade+w.GunRush+w.Hole+w.Push+w.Nullify <= 0 {
		bad("boss.weights must not all be zero")
	}
	return errs
}

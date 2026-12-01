# Death & Metal

**You wake up locked in a lab. Fight your way out.**

Death & Metal is a fast 2.5D combat game made by Full Moon Games for GameOff 2026. Slip into walls to dodge, throw enemies across the room, turn a coin into a shield, open black holes, and stop time. Fight through five rooms of guards, drones and elites, then face the boss and walk out of the lab. It is a short game, built to be finished in one sitting.

![A room fight: a gunner elite, a drone, a Momentum throw and a gravity field](docs/images/room.png)

## The theme

The jam's theme is **Shift**. Death & Metal answers it with **physical concept shifts**: every power shifts one physical concept (dimension, momentum, size, gravity and time), and you use each one on your enemies and on yourself.

## Install

You need a Windows 10 or 11 PC (64-bit) with a graphics card that supports DirectX 11 (anything from the last ten years or so). Nothing else: no installs, no extra downloads, no internet.

1. **Get the installer**, `DeathAndMetal-Setup-0.1.0.exe`, from the [Releases page](https://github.com/FullMoonGames/GameOff2026/releases).
2. **Double-click it** and follow the wizard. It asks where to put the game (the default is fine, and needs no administrator rights), and whether you want a desktop shortcut.
3. **Click Finish.** Leave "Launch the game" ticked and the game starts. Later, start it from the **Start Menu** (or the desktop shortcut).

`DeathAndMetal.exe` is in the folder you chose, and that is the whole game.

**If Windows says "unknown publisher"** (SmartScreen): the game is not code-signed yet. Click **More info**, then **Run anyway**. Some antivirus programs are cautious about new, unsigned programs for the same reason. The installer adds the game folder, the shortcuts and an uninstall entry; the game itself only writes its own save and settings.

**Uninstall:** Windows Settings, Apps, Installed apps, Death & Metal, Uninstall. It asks whether to delete your saved game as well.

**No installer wanted?** The portable `.zip` on the same page just unzips anywhere: double-click `DeathAndMetal.exe` and play. Nothing is installed.

**Your save and settings** live in `%APPDATA%\GameOff2026\` (type that into the Explorer address bar to open it).

Only Windows is supported for now. Anyone who wants to run it on another system can build it from source: see [DEVELOPING.md](DEVELOPING.md).

## How to play

The goal: **clear five rooms, beat the boss in the sixth, and walk out of his door.**

![The boss, The Warden, throwing a black hole at the hero](docs/images/boss.png)

Each room is locked. Beat everything in it, including the **elite** who holds the key, pick up the key it drops, and walk into the door in the back wall. The top of the screen always says what to do next.

You fight with a kick combo, thrown items (pens, coins, tissues), a dash, and five **shifts**. Every shift except the last costs one of your five energy bars, which refill as you hit enemies, dodge and block, and slowly over time.

### Controls

These are the defaults. Every action can be rebound in **Settings, Key bindings**.

| Key | Action |
|---|---|
| **W A S D** or arrow keys | Move |
| **J** (or Z) | Kick. Chain three for a launching finisher |
| **K** (or X) | Throw a pen, coin or tissue (aims itself at the nearest enemy) |
| **C** (or Left Ctrl) | Dash |
| **Space** | **Dimension shift**: slip into a wall, the floor or the ceiling. Nothing can hit you there. Press again to leave |
| **2** | **Momentum shift**: throw nearby enemies and bullets away. **Hold Shift** to pull enemies to you instead |
| **3** | **Size shift**: a coin balloons into a shield, and tissue binds nearby enemies |
| **4** | **Gravity shift**: a black hole that drags things in. **Hold Shift** for a white hole that throws things out |
| **5** (or R) | **Time shift (4D)**: stops time while copies of you pummel every enemy. Needs a full ult gauge |
| **Esc** (or P) | Pause |
| **Enter** | Retry the room after you fall |

**Choosing where to shift:** hold a direction while you press Space. A, D, W and S pick the left, right, back and front walls, **E** the floor and **Q** the ceiling. Holding Shift with Space shifts the *space in front of you* instead of yourself: enemies and bullets get pressed into the wall.

Menus always use the arrow keys (or W and S), Enter, and Esc, so a bad rebind can never lock you out.

### The screen

- **HP** (top left): your health.
- **EN**: the energy bars. Dimension, Momentum, Size and Gravity cost one each.
- **UL**: the ult gauge. When it is full, the 4D time shift is ready.
- **AU**: the aura meter. It fills as you chain hits, dodges and crashes, and makes everything regenerate faster. **Getting hit drains it.** Your points total is the SCORE.

### Tips

- **Powers combine.** A Momentum throw inside a gravity field multiplies the speed, so enemies crash much harder. Enemies bound by tissue or caught in gravity take extra damage from kicks, and for a moment after you leave a dimension shift everything you hit is charged.
- **Enemies take damage mostly from crashes.** Throw them into walls, into each other and into your coin.
- **Every attack is announced.** Look for the wind-up: a raised fist, a charging gun, an arm going back with a bomb, a blinking laser line. That is your cue to dodge.
- **Dodging pays.** Shifting into a surface at the last moment counts as a dodge and refills energy and the ult gauge.
- **The drones** throw bombs and fire lasers. Momentum throws a bomb away; the coin and gravity stop a laser.

### The enemies

Guards that punch and shoot, **bomber** drones (from room 2) and **beamer** drones (from room 3), and in every room one **elite** with the key: the **Duelist** (sword and dash), the **Rocketeer** (a homing missile salvo) and the **Gunner** (fast bursts). Elites can dodge and block, and they leap, which is when you should hit back.

### The boss

**The Warden** is a cybernetic man with *your* powers, and he fights alone. Every power of his is announced, and **doing the opposite cancels it**. The screen names the answer under his health bar while he winds up.

| He uses | You answer with |
|---|---|
| A **black hole** | A **white hole** thrown onto it. Both vanish. (And the other way round) |
| A **push** | Momentum **pulled** (Shift) just before it hits. A pull is answered with a normal Momentum throw |
| A **nullify pulse** (a red ring that switches your powers off for a few seconds) | Slip into a wall with the Dimension shift as it passes. Your ultimate is never switched off |
| His **4D shift** (a white ring closes in, then time stops and his copies strike for 55) | **Only your own ultimate**, used while his is winding up |

He also fights with his sword and gun: two sword hits and a missile swarm, or a burst of bullets, a dash that closes the gap with no warning, and one to three sword hits. **Running away does not work**: he closes the distance, so time your dodges. Below half health he gets faster.

When he falls he drops the key to the exit. Take it, and walk out of the door.

## Menus and settings

The main menu has **Continue**, **New game**, **Settings**, **Credits** and **Quit**. Pause with **Esc** to resume, restart the room, open Settings or Credits, or go back to the main menu.

- **Continue** resumes from the start of the last room you reached. Your progress is saved every room.
- **Settings:** master and effects volume, mute, fullscreen, and key bindings.
- **Credits:** everyone whose work is in the game. They also roll when you escape, and then you are back at the main menu.

## Credits

The characters, drones, boss and every animation are 3D models by **[Quaternius](https://quaternius.com)** (CC0), rendered to sprites for this game. The game is built with [Ebitengine](https://ebitengine.org/). The full list, with every licence, is in [CREDITS.md](CREDITS.md) and in the game under **Credits**.

## For developers

Running from source, tests, building the installer, the debug hooks, the balance file and the code layout are in [DEVELOPING.md](DEVELOPING.md). Every mechanic in full detail is in [docs/MECHANICS.md](docs/MECHANICS.md).

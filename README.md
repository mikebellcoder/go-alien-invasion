# Go Alien Invasion

A faithful Go port of the classic *Alien Invasion* pygame project, rewritten with
[Ebitengine](https://ebitengine.org/) and structured as an idiomatic Go module.

## Features

| Feature | Detail |
|---------|--------|
| 3 alien types | Crab / Squid / Octopus — pixel-art sprites with walk animation |
| Shields | Four destructible arch-bunkers (3-hit blocks that darken as they take damage) |
| Alien AI | Random alien fires; fire-rate and count increase every level |
| Progression | Each cleared fleet increases speed, alien fire-rate, and point value |
| HUD | Score · High score · Level · Life-ship icons |
| Persistence | High score saved to `high_score.json` between sessions |
| Star field | 180-star twinkling parallax background |

## Controls

| Key | Action |
|-----|--------|
| `← / →` | Move ship |
| `SPACE` | Fire |
| `P` or `ENTER` | Start / restart |
| `Q` or `ESC` | Quit |
| Mouse click | Play / Quit buttons on the menu |

## Project layout

```
go-alien-invasion/
├── cmd/alien-invasion/   # main package — window setup + RunGame
├── internal/
│   ├── draw/             # low-level Ebitengine helpers (Polygon, Ellipse, Line)
│   ├── entities/         # Ship, Alien, PlayerBullet, AlienBullet, ShieldBlock
│   └── game/             # Game loop, fleet/shield builders, HUD, stats
└── pkg/settings/         # all tuneable constants + per-level scaling
```

## Building & running

```bash
# Prerequisites (Fedora / RHEL)
sudo dnf install -y libX11-devel libXrandr-devel libXcursor-devel \
    libXinerama-devel libXi-devel libXxf86vm-devel mesa-libGL-devel

# Build
go build -o alien-invasion ./cmd/alien-invasion

# Run
./alien-invasion
```

## Dependencies

- [Ebitengine v2](https://github.com/hajimehoshi/ebiten) — 2D game engine
- [golang.org/x/image](https://pkg.go.dev/golang.org/x/image) — Go font (goregular TTF embedded)

package main

import (
	"fmt"
	"image/color"
	"log"
	"math/rand"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
)

type Game struct {
	chip *Chip8
}

var (
	game *Game = &Game{
		chip: NewChip8(),
	}

	cyclesPerFrame = 20

	currentROMName string

	paused bool

	yes = map[bool]string{
		true:  "paused",
		false: "running",
	}
)

func (g *Game) Update() error {
	if !g.chip.romLoaded || paused {
		return nil
	}

	g.chip.keys[0x1] = ebiten.IsKeyPressed(ebiten.Key1)
	g.chip.keys[0x2] = ebiten.IsKeyPressed(ebiten.Key2)
	g.chip.keys[0x3] = ebiten.IsKeyPressed(ebiten.Key3)
	g.chip.keys[0xC] = ebiten.IsKeyPressed(ebiten.Key4)

	g.chip.keys[0x4] = ebiten.IsKeyPressed(ebiten.KeyQ)
	g.chip.keys[0x5] = ebiten.IsKeyPressed(ebiten.KeyW)
	g.chip.keys[0x6] = ebiten.IsKeyPressed(ebiten.KeyE)
	g.chip.keys[0xD] = ebiten.IsKeyPressed(ebiten.KeyR)

	g.chip.keys[0x7] = ebiten.IsKeyPressed(ebiten.KeyA)
	g.chip.keys[0x8] = ebiten.IsKeyPressed(ebiten.KeyS)
	g.chip.keys[0x9] = ebiten.IsKeyPressed(ebiten.KeyD)
	g.chip.keys[0xE] = ebiten.IsKeyPressed(ebiten.KeyF)

	g.chip.keys[0xA] = ebiten.IsKeyPressed(ebiten.KeyZ)
	g.chip.keys[0x0] = ebiten.IsKeyPressed(ebiten.KeyX)
	g.chip.keys[0xB] = ebiten.IsKeyPressed(ebiten.KeyC)
	g.chip.keys[0xF] = ebiten.IsKeyPressed(ebiten.KeyV)

	for range cyclesPerFrame {
		g.chip.Cycle()
	}
	return nil
}
func (g *Game) Draw(screen *ebiten.Image) {
	ebiten.SetWindowTitle(
		fmt.Sprintf(
			"CHIP-8 | %s | %d cycles/frame | %s",
			currentROMName,
			cyclesPerFrame,
			yes[paused],
		),
	)

	for y := range 32 {
		for x := range 64 {
			if g.chip.display[y*64+x] == 1 {
				screen.Set(x, y, color.White)
			}
		}
	}
}

func (g *Game) Layout(outsideW, outsideH int) (int, int) {
	return 64, 32
}

func main() {
	rand.Seed(time.Now().UnixNano())

	ebiten.SetWindowSize(640, 320)
	ebiten.SetWindowTitle("CHIP-8")

	go setupTray()

	go func() {
		ticker := time.NewTicker(time.Second / 60)

		for range ticker.C {
			if game.chip.delayTimer > 0 {
				game.chip.delayTimer--
			}

			if game.chip.soundTimer > 0 {
				game.chip.soundTimer--
			}
		}
	}()

	if err := ebiten.RunGame(game); err != nil {
		log.Fatal(err)
	}
}

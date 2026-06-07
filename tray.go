package main

import (
	_ "embed"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/getlantern/systray"
	"github.com/ncruces/zenity"
	"github.com/sqweek/dialog"
)

//go:embed assets\icon.ico
var iconData []byte

var (
	debugOpcodes        bool
	debugUnknownOpcodes bool
	debugRegister       bool
)

func setupTray() {
	systray.Run(onReady, onExit)
}

func onReady() {
	systray.SetIcon(iconData)
	systray.SetTitle("Chip8 Emulator")
	systray.SetTooltip("Bro its le chip8")

	var (
		consoleVisible = false
	)

	mLoadROM := systray.AddMenuItem("Load ROM File", "Load le file for roms")
	mClearROM := systray.AddMenuItem("Clear ROM", "Clear the current ROM")
	mClearROM.Disable()

	mPause := systray.AddMenuItem("Pause", "Pause and unpause the emulator")
	mPause.Disable()

	mStep := systray.AddMenuItem("Step One Instruction", "Execute a single cycle")
	mStep.Disable()

	sCPUSpeed := systray.AddMenuItem(fmt.Sprintf("CPU Speed: %d", cyclesPerFrame), "Select amount of cycles/frame")

	sCPUSpeedPreset := sCPUSpeed.AddSubMenuItem("Presets", "Presets")
	mCPU1 := sCPUSpeedPreset.AddSubMenuItem("1", "")
	mCPU10 := sCPUSpeedPreset.AddSubMenuItem("10", "")
	mCPU20 := sCPUSpeedPreset.AddSubMenuItem("20", "")
	mCPU50 := sCPUSpeedPreset.AddSubMenuItem("50", "")
	mCPU100 := sCPUSpeedPreset.AddSubMenuItem("100", "")
	mCPU200 := sCPUSpeedPreset.AddSubMenuItem("200", "")

	mCPUSpeedCustom := sCPUSpeed.AddSubMenuItem("Custom", "Type out a custom speed in cycles/frame")

	setSpeed := func(c *Chip8, speed int) {
		cyclesPerFrame = speed
		sCPUSpeed.SetTitle(fmt.Sprintf("CPU Speed: %d", cyclesPerFrame))
		log.Printf("Set CPU Speed to %d cycles per frame\n", cyclesPerFrame)
	}

	systray.AddSeparator()

	mToggleConsole := systray.AddMenuItem("Show Console Window", "Show or hide the console window")

	sDebug := systray.AddMenuItem("Debug Messages", "Select what debug messages you want to show up")
	mDebugUnknownOpcodes := sDebug.AddSubMenuItem("Report Unknown Opcodes", "Report unknown opcodes that the emulator comes across")
	mDebugOpcodes := sDebug.AddSubMenuItem("Dump Opcodes", "Show all opcodes")
	mDebugRegister := sDebug.AddSubMenuItem("Dump Register", "Dump Register")

	systray.AddSeparator()

	mQuit := systray.AddMenuItem("Quit", "Stop le emulator for le chip8")

	go func() {
		for {
			select {
			case <-mLoadROM.ClickedCh:
				filename, err := dialog.File().
					Filter("CHIP-8 ROMs", "ch8").
					Load()

				if err != nil {
					log.Println("No file selected")
					continue
				}

				log.Println("Selected:", filename)

				rom, err := os.ReadFile(filename)
				if err != nil {
					log.Println("Failed to read ROM:", err)
					continue
				}

				game.chip.LoadROM(rom)

				currentROMName = filepath.Base(filename)
				mClearROM.Enable()
				mPause.Enable()
				mStep.Enable()

			case <-mClearROM.ClickedCh:
				log.Println("ROM cleared")
				game.chip.ClearROM()

				mClearROM.Disable()
				mPause.Disable()
				mStep.Disable()

			case <-mPause.ClickedCh:
				paused = !paused

				if paused {
					log.Println("Emulator has been paused")
					mPause.SetTitle("Unpause")
				} else {
					log.Println("Emulator has been unpaused")
					mPause.SetTitle("Pause")
				}

			case <-mToggleConsole.ClickedCh:
				consoleVisible = !consoleVisible
				showConsole(consoleVisible)

				if consoleVisible {
					mToggleConsole.SetTitle("Hide Console Window")
				} else {
					mToggleConsole.SetTitle("Show Console Window")
				}

			case <-mStep.ClickedCh:
				game.chip.Cycle()
				log.Println("Stepped one instruction")

			case <-mCPU1.ClickedCh:
				setSpeed(game.chip, 1)

			case <-mCPU10.ClickedCh:
				setSpeed(game.chip, 10)

			case <-mCPU20.ClickedCh:
				setSpeed(game.chip, 20)

			case <-mCPU50.ClickedCh:
				setSpeed(game.chip, 50)

			case <-mCPU100.ClickedCh:
				setSpeed(game.chip, 100)

			case <-mCPU200.ClickedCh:
				setSpeed(game.chip, 200)

			case <-mCPUSpeedCustom.ClickedCh:
				speed, err := zenity.Entry("Enter a specific amount of cycles/frame for the CPU to execute: (1 - 500)")
				if err != nil {
					if strings.Contains(err.Error(), "dialog canceled") {
						continue
					}

					log.Println(err)
					continue
				}

				intSpeed, err := strconv.Atoi(speed)
				if err != nil {
					log.Println(err)
					continue
				}

				if intSpeed < 1 {
					intSpeed = 1
				}

				if intSpeed > 500 {
					intSpeed = 500
				}

				setSpeed(game.chip, intSpeed)

			case <-mDebugUnknownOpcodes.ClickedCh:
				if mDebugUnknownOpcodes.Checked() {
					mDebugUnknownOpcodes.Uncheck()
				} else {
					mDebugUnknownOpcodes.Check()
				}

				debugUnknownOpcodes = mDebugUnknownOpcodes.Checked()

				if mDebugUnknownOpcodes.Checked() {
					log.Println("Debug messages for unknown opcodes have been turned on")
				} else {
					log.Println("Debug messages for unknown opcodes have been turned off")
				}

			case <-mDebugOpcodes.ClickedCh:
				if mDebugOpcodes.Checked() {
					mDebugOpcodes.Uncheck()
				} else {
					mDebugOpcodes.Check()
				}

				debugOpcodes = mDebugOpcodes.Checked()

				if mDebugOpcodes.Checked() {
					log.Println("Debug messages for opcodes have been turned on")
				} else {
					log.Println("Debug messages for opcodes have been turned off")
				}

			case <-mDebugRegister.ClickedCh:
				if mDebugRegister.Checked() {
					mDebugRegister.Uncheck()
				} else {
					mDebugRegister.Check()
				}

				debugRegister = mDebugRegister.Checked()

				if mDebugRegister.Checked() {
					log.Println("Debug messages for registers have been turned on")
				} else {
					log.Println("Debug messages for registers have been turned off")
				}

			case <-mQuit.ClickedCh:
				systray.Quit()
				os.Exit(0)
				return
			}
		}
	}()

}

func onExit() {
	freeConsole.Call()
}

package main

import "log"

func (c *Chip8) LoadROM(data []byte) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.reset()

	log.Println("ROM size:", len(data))

	if len(data) > len(c.memory)-0x200 {
		log.Println("ROM too large")
		return
	}

	for i, b := range data {
		c.memory[0x200+i] = b
	}

	c.romLoaded = true
}

func (c *Chip8) ClearROM() {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.reset()
}

func (c *Chip8) reset() {
	if !game.chip.romLoaded {
		return
	}
	
	c.PC = 0x200
	c.I = 0
	c.SP = 0

	c.delayTimer = 0
	c.soundTimer = 0

	for i := range c.V {
		c.V[i] = 0
	}

	for i := range c.stack {
		c.stack[i] = 0
	}

	for i := range c.keys {
		c.keys[i] = false
	}

	for i := range c.display {
		c.display[i] = 0
	}

	for i := range c.memory {
		c.memory[i] = 0
	}

	c.LoadFonts()

	c.romLoaded = false
}

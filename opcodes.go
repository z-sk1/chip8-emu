package main

import (
	"log"
	"math/rand"
)

func (c *Chip8) Execute(opcode uint16) {
	switch opcode & 0xF000 {
	case 0x0000:
		switch opcode {

		case 0x00E0:
			for i := range c.display {
				c.display[i] = 0
			}

		case 0x00EE:
			if c.SP == 0 {
				log.Println("Stack underflow")
				return
			}

			c.SP--
			c.PC = c.stack[c.SP]
		}
	case 0xE000:
		x := (opcode & 0x0F00) >> 8

		switch opcode & 0x00FF {

		case 0x9E:
			if c.keys[c.V[x]] {
				c.PC += 2
			}

		case 0xA1:
			if !c.keys[c.V[x]] {
				c.PC += 2
			}
		}
	case 0xF000:
		x := (opcode & 0x0F00) >> 8

		switch opcode & 0x00FF {
		case 0x1E:
			c.I += uint16(c.V[x])
		case 0x29:
			c.I = uint16(c.V[x]) * 5
		case 0x33:
			value := c.V[x]

			c.memory[c.I] = value / 100
			c.memory[c.I+1] = (value / 10) % 10
			c.memory[c.I+2] = value % 10
		case 0x55:
			for i := uint16(0); i <= x; i++ {
				c.memory[c.I+i] = c.V[i]
			}
		case 0x65:
			for i := uint16(0); i <= x; i++ {
				c.V[i] = c.memory[c.I+i]
			}
		case 0x07:
			c.V[x] = c.delayTimer
		case 0x15:
			c.delayTimer = c.V[x]
		case 0x18:
			c.soundTimer = c.V[x]
		case 0x0A:
			keyFound := false

			for i := 0; i < 16; i++ {
				if c.keys[i] {
					c.V[x] = byte(i)
					keyFound = true
					break
				}
			}

			if !keyFound {
				c.PC -= 2
			}

		}
	case 0x5000:
		x := (opcode & 0x0F00) >> 8
		y := (opcode & 0x00F0) >> 4

		if (opcode & 0x000F) == 0x0 {
			if c.V[x] == c.V[y] {
				c.PC += 2
			}
		}
	case 0x6000:
		x := (opcode & 0x0F00) >> 8
		value := byte(opcode & 0x00FF)

		c.V[x] = value
	case 0x7000:
		x := (opcode & 0x0F00) >> 8
		value := byte(opcode & 0x00FF)

		c.V[x] += value
	case 0x8000:
		x := (opcode & 0x0F00) >> 8
		y := (opcode & 0x00F0) >> 4

		switch opcode & 0x000F {
		case 0x0:
			c.V[x] = c.V[y]
		case 0x1:
			c.V[x] |= c.V[y]
		case 0x2:
			c.V[x] &= c.V[y]
		case 0x3:
			c.V[x] ^= c.V[y]
		case 0x4:
			sum := uint16(c.V[x]) + uint16(c.V[y])

			if sum > 255 {
				c.V[0xF] = 1
			} else {
				c.V[0xF] = 0
			}

			c.V[x] = byte(sum)
		case 0x5:
			if c.V[x] > c.V[y] {
				c.V[0xF] = 1
			} else {
				c.V[0xF] = 0
			}

			c.V[x] = c.V[x] - c.V[y]
		case 0x6:
			c.V[0xF] = c.V[x] & 1
			c.V[x] >>= 1
		case 0x7:
			if c.V[y] > c.V[x] {
				c.V[0xF] = 1
			} else {
				c.V[0xF] = 0
			}

			c.V[x] = c.V[y] - c.V[x]
		case 0xE:
			c.V[0xF] = (c.V[x] & 0x80) >> 7
			c.V[x] <<= 1
		}
	case 0x9000:
		x := (opcode & 0x0F00) >> 8
		y := (opcode & 0x00F0) >> 4

		if (opcode & 0x000F) == 0x0 {
			if c.V[x] != c.V[y] {
				c.PC += 2
			}
		}
	case 0x1000:
		address := opcode & 0x0FFF
		c.PC = address
	case 0xA000:
		c.I = opcode & 0x0FFF
	case 0x3000:
		x := (opcode & 0x0F00) >> 8
		value := byte(opcode & 0x00FF)

		if c.V[x] == value {
			c.PC += 2
		}
	case 0x4000:
		x := (opcode & 0x0F00) >> 8
		value := byte(opcode & 0x00FF)

		if c.V[x] != value {
			c.PC += 2
		}
	case 0xC000:
		x := (opcode & 0x0F00) >> 8
		kk := byte(opcode & 0x00FF)

		r := byte(rand.Intn(256))
		c.V[x] = r & kk
	case 0x2000:
		address := opcode & 0x0FFF

		if c.SP >= 16 {
			log.Println("Stack overflow")
			return
		}

		c.stack[c.SP] = c.PC
		c.SP++

		c.PC = address
	case 0xB000:
		address := opcode & 0x0FFF
		c.PC = address + uint16(c.V[0])
	case 0xD000:
		x := (opcode & 0x0F00) >> 8
		y := (opcode & 0x00F0) >> 4
		height := opcode & 0x000F

		posX := int(c.V[x])
		posY := int(c.V[y])

		c.V[0xf] = 0

		for row := 0; row < int(height); row++ {
			spriteByte := c.memory[c.I+uint16(row)]

			for col := 0; col < 8; col++ {
				spritePixel := (spriteByte >> (7 - col)) & 1

				if spritePixel == 1 {
					x := (posX + col) % 64
					y := (posY + row) % 32
					screenIndex := y*64 + x

					if c.display[screenIndex] == 1 {
						c.V[0xf] = 1
					}

					c.display[screenIndex] ^= 1
				}
			}
		}
	default:
		if debugUnknownOpcodes {
			log.Printf("Unknown opcode: %04X\n", opcode)
		}
	}

}

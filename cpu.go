package main

import (
	"log"
)

func (c *Chip8) Fetch() uint16 {
	if c.PC+1 >= 4096 {
		log.Println("PC out of bounds:", c.PC)
		c.PC = 0x200
		return 0
	}

	opcode :=
		uint16(c.memory[c.PC])<<8 |
			uint16(c.memory[c.PC+1])

	c.PC += 2

	return opcode
}

func (c *Chip8) Cycle() {
	c.mu.Lock()
	defer c.mu.Unlock()

	opcode := c.Fetch()

	if debugOpcodes {
		log.Printf("PC: %04X OPCODE: %04X\n", c.PC-2, opcode)
	}

	if debugRegister {
		c.DumpRegisters()
	}

	c.Execute(opcode)
}

package main

import (
	"log"
)

func (c *Chip8) DumpRegisters() {
	log.Printf("SP=%d ", c.SP)

	for i := range 16 {
		log.Printf("V%X=%02X ", i, c.V[i])
	}

	log.Println()
}

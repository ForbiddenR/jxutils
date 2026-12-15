package crc

import (
	"crypto/rand"
	"encoding/binary"
	"fmt"
	m "math/rand/v2"
	"testing"
)

func TestNewCRC16(t *testing.T) {
	for range 1000 {
		randomBytes := make([]byte, m.IntN(100)+100)
		_, err := rand.Read(randomBytes)
		if err != nil {
			t.Fatal(err)
		}
		crc16 := NewCRC16()
		_, _ = crc16.Write(randomBytes)
		if binary.LittleEndian.Uint16(CheckSum(randomBytes)) != crc16.Sum16() {
			t.Fatal(err)
		}
	}
}

func TestCrc16(t *testing.T) {
	const (
		poly = 0x1021
		init = 0xFFFF
	)

	var crcTable [256]uint16
	var crcTableHi [256]uint8

	for i := range 256 {
		crc := uint16(i)
		for range 8 {
			if crc&1 == 1 {
				crc = (crc >> 1) ^ poly
			} else {
				crc >>= 1
			}
		}
		crcTable[i] = crc
		crcTableHi[i] = uint8(crc >> 8)
	}

	for _, v := range crcTable {
		fmt.Printf("0x%X, ", v)
	}
}

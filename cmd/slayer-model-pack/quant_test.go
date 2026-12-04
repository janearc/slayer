package main

import (
	"encoding/binary"
	"math"
	"testing"
)

func TestAffineGroupAnchorsAndPacks(t *testing.T) {
	var input [groupSize * bfloatBytes]byte
	for i := range groupSize {
		bits := toBFloat(float32(i % 16))
		binary.LittleEndian.PutUint16(input[i*bfloatBytes:], bits)
	}
	var packed [groupSize / 2]byte
	scale, bias, err := quantGroup(input[:], packed[:])
	if err != nil || scale != toBFloat(-1) || bias != toBFloat(15) {
		t.Fatalf("scale %#x bias %#x error %v", scale, bias, err)
	}
	if packed[0] != 0xef || packed[7] != 0x01 {
		t.Fatalf("little-endian nibbles are %x", packed[:8])
	}
	binary.LittleEndian.PutUint16(input[:], toBFloat(float32(math.Inf(1))))
	if _, _, err := quantGroup(input[:], packed[:]); err == nil {
		t.Fatal("accepted nonfinite weight")
	}
}

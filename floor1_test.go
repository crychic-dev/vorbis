package vorbis

import "testing"

func TestFloor1ZeroPartitions(t *testing.T) {
	// LSB-first bitstream:
	//   5 bits: partitions = 0
	//   2 bits: multiplier-1 = 1 (multiplier = 2)
	//   4 bits: rangebits = 6
	//   5 bits: trailing sentinel = 0b10101
	var bits uint16 = 0 | (1 << 5) | (6 << 7) | (0b10101 << 11)
	r := bitReader{data: []byte{byte(bits), byte(bits >> 8)}}

	var f floor1
	if err := f.ReadFrom(&r); err != nil {
		t.Fatalf("ReadFrom failed: %v", err)
	}
	if len(f.classes) != 0 {
		t.Fatalf("len(classes) = %d, want 0", len(f.classes))
	}
	if f.multiplier != 2 {
		t.Fatalf("multiplier = %d, want 2", f.multiplier)
	}
	if f.rangebits != 6 {
		t.Fatalf("rangebits = %d, want 6", f.rangebits)
	}
	if len(f.xList) != 2 || f.xList[0] != 0 || f.xList[1] != 1<<6 {
		t.Fatalf("xList = %v, want [0 64]", f.xList)
	}
	if got := r.Read8(5); got != 0b10101 {
		t.Fatalf("trailing bits = %05b, want 10101", got)
	}
}

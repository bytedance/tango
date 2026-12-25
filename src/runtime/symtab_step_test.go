// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package runtime_test

import (
	"runtime"
	"testing"
)

func appendUvarint(b []byte, v uint32) []byte {
	for v >= 0x80 {
		b = append(b, byte(v)|0x80)
		v >>= 7
	}
	return append(b, byte(v))
}

func zigzag(v int32) uint32 {
	return uint32(v<<1) ^ uint32(v>>31)
}

type stepEntry struct {
	valDelta int32
	pcDelta  uint32
}

// TestStepExp checks that step_exp (GOEXPERIMENT=stepopt) decodes pcvalue
// tables like the original step, in particular across the varint length
// boundaries of both deltas and at the terminating zero.
func TestStepExp(t *testing.T) {
	var entries []stepEntry
	// The first entry may have a zero value delta.
	entries = append(entries, stepEntry{0, 1})
	vals := []int32{1, -1, 63, -64, 64, -65, 0x1fff, -0x2000, 0x2000, -0x2001, 1 << 20, -(1 << 20), 1<<30 - 1, -(1 << 30)}
	pcs := []uint32{0, 1, 0x7f, 0x80, 0x3fff, 0x4000, 1 << 20, 1<<28 - 1, 1 << 28}
	for _, v := range vals {
		for _, pc := range pcs {
			entries = append(entries, stepEntry{v, pc})
		}
	}
	var table []byte
	for _, e := range entries {
		table = appendUvarint(table, zigzag(e.valDelta))
		table = appendUvarint(table, e.pcDelta)
	}
	table = append(table, 0) // terminator

	type state struct {
		p   []byte
		pc  uintptr
		val int32
	}
	ref := state{p: table, val: -1}
	exp := state{p: table, val: -1}
	cur := state{p: table, val: -1}
	for i, e := range entries {
		first := i == 0
		ref.val += e.valDelta
		ref.pc += uintptr(e.pcDelta) * runtime.PCQuantum
		ref.p = ref.p[len(appendUvarint(appendUvarint(nil, zigzag(e.valDelta)), e.pcDelta)):]

		var ok bool
		exp.p, ok = runtime.StepExp(exp.p, &exp.pc, &exp.val, first)
		if !ok || exp.pc != ref.pc || exp.val != ref.val || len(exp.p) != len(ref.p) {
			t.Fatalf("StepExp entry %d (%+v): ok=%v pc=%#x val=%d rest=%d, want pc=%#x val=%d rest=%d",
				i, e, ok, exp.pc, exp.val, len(exp.p), ref.pc, ref.val, len(ref.p))
		}
		cur.p, ok = runtime.Step(cur.p, &cur.pc, &cur.val, first)
		if !ok || cur.pc != ref.pc || cur.val != ref.val || len(cur.p) != len(ref.p) {
			t.Fatalf("Step entry %d (%+v): ok=%v pc=%#x val=%d rest=%d, want pc=%#x val=%d rest=%d",
				i, e, ok, cur.pc, cur.val, len(cur.p), ref.pc, ref.val, len(ref.p))
		}
	}
	// The terminator must leave pc and val unchanged.
	if p, ok := runtime.StepExp(exp.p, &exp.pc, &exp.val, false); ok || p != nil || exp.pc != ref.pc || exp.val != ref.val {
		t.Errorf("StepExp at terminator: ok=%v pc=%#x val=%d rest=%d, want false pc=%#x val=%d nil",
			ok, exp.pc, exp.val, len(p), ref.pc, ref.val)
	}
	if p, ok := runtime.Step(cur.p, &cur.pc, &cur.val, false); ok || p != nil || cur.pc != ref.pc || cur.val != ref.val {
		t.Errorf("Step at terminator: ok=%v pc=%#x val=%d rest=%d, want false pc=%#x val=%d nil",
			ok, cur.pc, cur.val, len(p), ref.pc, ref.val)
	}
}

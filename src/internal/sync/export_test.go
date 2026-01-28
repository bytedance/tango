// Copyright 2024 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package sync

import (
	"internal/abi"
	"internal/goarch"
	"unsafe"
)

// NewBadHashTrieMap creates a new HashTrieMap for the provided key and value
// but with an intentionally bad hash function.
func NewBadHashTrieMap[K, V comparable]() *HashTrieMap[K, V] {
	// Stub out the good hash function with a terrible one.
	// Everything should still work as expected.
	var m HashTrieMap[K, V]
	m.init()
	m.keyHash = func(_ unsafe.Pointer, _ uintptr) uintptr {
		return 0
	}
	return &m
}

// NewTruncHashTrieMap creates a new HashTrieMap for the provided key and value
// but with an intentionally bad hash function.
func NewTruncHashTrieMap[K, V comparable]() *HashTrieMap[K, V] {
	// Stub out the good hash function with a terrible one.
	// Everything should still work as expected.
	var m HashTrieMap[K, V]
	var mx map[string]int
	mapType := abi.TypeOf(mx).MapType()
	hasher := mapType.Hasher
	m.keyHash = func(p unsafe.Pointer, n uintptr) uintptr {
		return hasher(p, n) & ((uintptr(1) << 4) - 1)
	}
	return &m
}

// NewHashTrieMapWithHash creates a new HashTrieMap that uses hash as its
// key hash function.
func NewHashTrieMapWithHash[K comparable, V any](hash func(K) uintptr) *HashTrieMap[K, V] {
	var m HashTrieMap[K, V]
	m.init()
	m.keyHash = func(p unsafe.Pointer, _ uintptr) uintptr {
		return hash(*(*K)(p))
	}
	return &m
}

// NewXor1HashTrieMap creates a new HashTrieMap whose hashes for k1 and k2
// differ only in the lowest bit, so the two keys share every level of the
// trie down to the last one. Other keys hash to 0.
func NewXor1HashTrieMap[K comparable, V any](k1, k2 K) *HashTrieMap[K, V] {
	var m HashTrieMap[K, V]
	m.init()
	m.keyHash = func(p unsafe.Pointer, _ uintptr) uintptr {
		k := *(*K)(p)
		if k == k1 {
			return ^uintptr(1)
		}
		if k == k2 {
			return ^uintptr(0)
		}
		return 0
	}
	return &m
}

// NewFinalBitCollisionHashTrieMap creates a new HashTrieMap in which k1 and
// k2 share a node at the last level of the trie and differ only in the lowest
// hash bit, while k3 shares their grandparent node but takes a different slot
// in their parent node. Deleting both k1 and k2 then removes the last-level
// node and its parent from the trie, which must not touch k3.
// Other keys hash to 0.
func NewFinalBitCollisionHashTrieMap[K comparable, V any](k1, k2, k3 K) *HashTrieMap[K, V] {
	const (
		ptrBits = 8 * goarch.PtrSize
		// Number of hash bits used by the last level of the trie.
		finalBits   = (ptrBits%nChildrenLog2+nChildrenLog2-1)%nChildrenLog2 + 1
		parentShift = finalBits
		grandShift  = finalBits + nChildrenLog2
		prefixShift = grandShift + nChildrenLog2
		parentSlot  = uintptr(0x5)
		siblingSlot = uintptr(0xa)
	)
	shift := uint(prefixShift) // Not a constant, so the high bits may be dropped.
	sharedPrefix := uintptr(0x9ABCDEF1) << shift
	h1 := sharedPrefix | siblingSlot<<grandShift | parentSlot<<parentShift
	h2 := h1 | 1
	h3 := sharedPrefix | siblingSlot<<grandShift | siblingSlot<<parentShift

	var m HashTrieMap[K, V]
	m.init()
	m.keyHash = func(p unsafe.Pointer, _ uintptr) uintptr {
		k := *(*K)(p)
		switch k {
		case k1:
			return h1
		case k2:
			return h2
		case k3:
			return h3
		default:
			return 0
		}
	}
	return &m
}

// NewNaNChainHashTrieMap creates a new HashTrieMap in which the first hash of
// a NaN collides on all bits with the hash of a, so storing a and then a NaN
// puts the NaN at the head of a chain holding a. Every later hash of a NaN
// differs from the hash of a at the second level of the trie, where b differs
// from both of them, while all three share a slot of the root node.
// Other keys hash to 0.
func NewNaNChainHashTrieMap[V any](a, b float64) *HashTrieMap[float64, V] {
	const (
		rootShift   = 8*goarch.PtrSize - nChildrenLog2
		secondShift = rootShift - nChildrenLog2
	)
	ha := uintptr(0x5) << rootShift
	hb := ha | uintptr(1)<<secondShift
	hnan := ha | uintptr(2)<<secondShift
	nanHashes := 0

	var m HashTrieMap[float64, V]
	m.init()
	m.keyHash = func(p unsafe.Pointer, _ uintptr) uintptr {
		k := *(*float64)(p)
		switch {
		case k != k:
			nanHashes++
			if nanHashes == 1 {
				return ha
			}
			return hnan
		case k == a:
			return ha
		case k == b:
			return hb
		default:
			return 0
		}
	}
	return &m
}

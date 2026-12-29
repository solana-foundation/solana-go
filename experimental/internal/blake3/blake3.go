// Copyright 2026 github.com/gagliardetto
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//      http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

// Package blake3 implements the hash mode of BLAKE3, as described in section 2
// of the BLAKE3 paper.
package blake3

import (
	"encoding/binary"
	"math/bits"
)

const (
	blockLen = 64
	chunkLen = 1024
)

// Domain separation flags.
const (
	chunkStart uint32 = 1 << iota
	chunkEnd
	parent
	root
)

var iv = [8]uint32{
	0x6A09E667, 0xBB67AE85, 0x3C6EF372, 0xA54FF53A, 0x510E527F, 0x9B05688C, 0x1F83D9AB, 0x5BE0CD19,
}

// permutation reorders the message words after each round.
var permutation = [16]int{2, 6, 3, 10, 7, 0, 4, 13, 1, 11, 12, 5, 9, 14, 15, 8}

// Sum256 returns the 32-byte BLAKE3 hash of data.
func Sum256(data []byte) [32]byte {
	var out [32]byte
	for i, word := range subtree(data, 0, root) {
		binary.LittleEndian.PutUint32(out[4*i:], word)
	}
	return out
}

// subtree returns the chaining value of data, which starts at chunk index
// counter. Only the last compression gets flags.
func subtree(data []byte, counter uint64, flags uint32) [8]uint32 {
	if len(data) <= chunkLen {
		return chunk(data, counter, flags)
	}
	// The left subtree is the largest full one that leaves data for the right.
	split := 1 << (bits.Len(uint(len(data)-1)) - 1)
	left := subtree(data[:split], counter, 0)
	right := subtree(data[split:], counter+uint64(split/chunkLen), 0)
	var block [16]uint32
	copy(block[:8], left[:])
	copy(block[8:], right[:])
	return compress(iv, block, 0, blockLen, flags|parent)
}

func chunk(data []byte, counter uint64, flags uint32) [8]uint32 {
	cv, start := iv, chunkStart
	for ; len(data) > blockLen; data = data[blockLen:] {
		cv = compress(cv, words(data), counter, blockLen, start)
		start = 0
	}
	last := make([]byte, blockLen)
	copy(last, data)
	return compress(cv, words(last), counter, uint32(len(data)), flags|start|chunkEnd)
}

func words(block []byte) (out [16]uint32) {
	for i := range out {
		out[i] = binary.LittleEndian.Uint32(block[4*i:])
	}
	return out
}

func compress(cv [8]uint32, block [16]uint32, counter uint64, length, flags uint32) [8]uint32 {
	state := [16]uint32{
		cv[0], cv[1], cv[2], cv[3], cv[4], cv[5], cv[6], cv[7],
		iv[0], iv[1], iv[2], iv[3], uint32(counter), uint32(counter >> 32), length, flags,
	}
	for range 7 {
		mix(&state, 0, 4, 8, 12, block[0], block[1])
		mix(&state, 1, 5, 9, 13, block[2], block[3])
		mix(&state, 2, 6, 10, 14, block[4], block[5])
		mix(&state, 3, 7, 11, 15, block[6], block[7])
		mix(&state, 0, 5, 10, 15, block[8], block[9])
		mix(&state, 1, 6, 11, 12, block[10], block[11])
		mix(&state, 2, 7, 8, 13, block[12], block[13])
		mix(&state, 3, 4, 9, 14, block[14], block[15])
		previous := block
		for i, from := range permutation {
			block[i] = previous[from]
		}
	}
	for i := range cv {
		cv[i] = state[i] ^ state[i+8]
	}
	return cv
}

func mix(state *[16]uint32, a, b, c, d int, x, y uint32) {
	state[a] += state[b] + x
	state[d] = bits.RotateLeft32(state[d]^state[a], -16)
	state[c] += state[d]
	state[b] = bits.RotateLeft32(state[b]^state[c], -12)
	state[a] += state[b] + y
	state[d] = bits.RotateLeft32(state[d]^state[a], -8)
	state[c] += state[d]
	state[b] = bits.RotateLeft32(state[b]^state[c], -7)
}

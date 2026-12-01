package mmr

import (
	"errors"
	"fmt"
	"hash"
	"math"
	"math/bits"
)

// IncludedRoot calculates the accumulator peak for the provided
// proof and node value. Note that both interior and leaf nodes are handled
// identically
//
// Arguments:
//   - i is the index the nodeHash is to be shown at
//   - nodehash the value whose inclusion is to be shown
//   - proof is the path of ibling values committing i. They recreate the unique
//     accumulator peak that committed i to the MMR state from which the proof was
//     produced.
func IncludedRoot(hasher hash.Hash, i uint64, nodeHash []byte, proof [][]byte) []byte {

	root := nodeHash

	g := IndexHeight(i)

	for _, sibling := range proof {

		// If the index after i is higher, it is the left parent,
		// and i is the right sibling

		if IndexHeight(i+1) > g {

			// The parent of a right sibling is stored immediately after
			i = i + 1

			// Set `root` to `H(i+1 || sibling || root)`
			root = HashPosPair64(hasher, i+1, sibling, root)
		} else {

			// The parent of a left sibling is stored immediately after
			// its right sibling.

			i = i + (2 << g)

			//  Set `root` to `H(i+1 || root || sibling)`
			root = HashPosPair64(hasher, i+1, root, sibling)
		}

		// Set g to the height of the next item in the path.
		g = g + 1
	}

	return root
}

const (
	// MaxIncludedPathHeight bounds IndexHeight(i) + len(path) for a single
	// inclusion path (draft -01 section 6.1, protocol ADR-0072 D10.4).
	MaxIncludedPathHeight = 62
	// IncludedPathElementLen is the length of every path element (SHA-256).
	IncludedPathElementLen = 32
)

var (
	ErrIndexOutOfRange   = errors.New("mmr index is outside the range the tree can address")
	ErrPathTooLong       = errors.New("index height plus path length exceeds 62")
	ErrPathElementLength = errors.New("path element is not 32 bytes")
)

// IncludedRootChecked is IncludedRoot for a single inclusion path from an
// untrusted source. It returns an error where IncludedRoot would wrap or hash
// a malformed path:
//   - ErrIndexOutOfRange if i, or any index or position on the walk, would not
//     fit in 64 bits;
//   - ErrPathTooLong if IndexHeight(i) + len(proof) exceeds 62;
//   - ErrPathElementLength if a path element is not 32 bytes.
//
// IncludedRoot and the functions that walk catenated paths stay unbounded:
// consistency verification uses them (protocol ADR-0072 D10.9).
func IncludedRootChecked(hasher hash.Hash, i uint64, nodeHash []byte, proof [][]byte) ([]byte, error) {

	if i == math.MaxUint64 {
		return nil, fmt.Errorf("%w: index %d", ErrIndexOutOfRange, i)
	}

	g := IndexHeight(i)
	if g+uint64(len(proof)) > MaxIncludedPathHeight {
		return nil, fmt.Errorf("%w: height %d, path %d", ErrPathTooLong, g, len(proof))
	}
	for k, sibling := range proof {
		if len(sibling) != IncludedPathElementLen {
			return nil, fmt.Errorf("%w: element %d has %d bytes", ErrPathElementLength, k, len(sibling))
		}
	}

	root := nodeHash
	for _, sibling := range proof {
		if IndexHeight(i+1) > g {
			// i is a right sibling: the parent is stored at i+1
			i++
			root = HashPosPair64(hasher, i+1, sibling, root)
		} else {
			// i is a left sibling: the parent is stored 2<<g later
			next, carry := bits.Add64(i, 2<<g, 0)
			if carry != 0 || next == math.MaxUint64 {
				return nil, fmt.Errorf("%w: parent of %d", ErrIndexOutOfRange, i)
			}
			i = next
			root = HashPosPair64(hasher, i+1, root, sibling)
		}
		if i == math.MaxUint64 {
			return nil, fmt.Errorf("%w: parent position", ErrIndexOutOfRange)
		}
		g++
	}
	return root, nil
}

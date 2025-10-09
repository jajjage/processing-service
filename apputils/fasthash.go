package apputils

import (
	"hash/fnv"

	"github.com/cespare/xxhash/v2"
)

// FastHashBytes returns a fast non-cryptographic hash of the given data.
// Use this for deduplication, quick comparisons, etc. (NOT security!)
func FastHashBytes(data []byte) uint64 {
	if len(data) == 0 {
		return 0
	}

	// Option 1: Use xxhash (very fast)
	return xxhash.Sum64(data)
}

// Optional: FNV fallback if you don't want external deps
func FNVHashBytes(data []byte) uint64 {
	h := fnv.New64a()
	_, _ = h.Write(data) // Error is ignored as Write on hash never returns an error

	return h.Sum64()
}

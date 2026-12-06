package sketches

import (
	"math"
	"math/bits"
)

// Checks whether a item was is present or not
// with guaranteed true negative but with some
// chance of false positive rate, whose desired
// value set by user
type BloomFilter[K Allowed] struct {
	// m bit array
	m uint64
	// number of hash functions
	k uint32
	// array structure
	array []uint8
}

// Initialize a new bloom filter for a data type with the number
// of bits for the array and number of hash functions to be used.
func NewBloomFilterExplicit[K Allowed](totalBits uint64, hashFunctions uint32) *BloomFilter[K] {
	bf := BloomFilter[K]{}
	bf.m = totalBits
	bf.k = hashFunctions
	bf.array = make([]uint8, (bf.m+7)/8)

	return &bf
}

// Initialize a new bloom filter with respect to desired
// false positive rate and number of unique elements to be inserted
// fpr range: 0 to 1
func NewBloomFilter[K Allowed](fpr float64, expectedUniqueElements uint64) *BloomFilter[K] {
	bf := BloomFilter[K]{}
	bf.m = -uint64(float64(expectedUniqueElements) * (math.Log(fpr)) / (ln2 * ln2))
	bf.k = uint32(float64(bf.m) * ln2 / float64(expectedUniqueElements))
	bf.array = make([]uint8, (bf.m+7)/8)
	return &bf
}

// Insert any hashable item into the filter
func (bf *BloomFilter[K]) Insert(item K) {
	h1, h2 := getHash(item)
	for i := range uint64(bf.k) {
		hash, _ := bits.Mul64(h1+i*h2, bf.m)
		idx, shift := hash/8, hash%8
		bf.array[idx] |= (1 << shift)
	}
}

// Query for a item, false means item guaranteed to be absent.
// True means it may be there with false positive rate of
// (1−e^(−kn/m))^k
func (bf *BloomFilter[K]) Query(item K) bool {
	h1, h2 := getHash(item)
	for i := range uint64(bf.k) {
		hash, _ := bits.Mul64(h1+i*h2, bf.m)
		idx, shift := hash/8, hash%8
		if (bf.array[idx] & (1 << shift)) == 0 {
			return false
		}
	}
	return true
}

func (bf *BloomFilter[K]) GetParams() (uint64, uint64, uint64) {
	return uint64(bf.m), uint64(bf.k), uint64(len(bf.array))
}

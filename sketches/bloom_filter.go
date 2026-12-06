package sketches

import (
	"encoding/binary"
	"math"
	"math/bits"

	"github.com/twmb/murmur3"
)

var ln2 float64 = math.Log(2)

type Allowed interface {
	string | []byte |
		int | int8 | int16 | int32 | int64 |
		uint | uint8 | uint16 | uint32 | uint64 |
		float32 | float64
}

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

// ---- HELPER FUNCTIONS ----

// gets the hash value from the item
func getHash[K Allowed](x K) (h1, h2 uint64) {
	var b [8]byte

	switch v := any(x).(type) {
	case string:
		return murmur3.StringSum128(v)
	case []byte:
		return murmur3.Sum128(v)
	case int:
		binary.LittleEndian.PutUint64(b[:], uint64(v))
		return murmur3.Sum128(b[:])
	case int8:
		binary.LittleEndian.PutUint64(b[:], uint64(v))
		return murmur3.Sum128(b[:])
	case int16:
		binary.LittleEndian.PutUint64(b[:], uint64(v))
		return murmur3.Sum128(b[:])
	case int32:
		binary.LittleEndian.PutUint64(b[:], uint64(v))
		return murmur3.Sum128(b[:])
	case int64:
		binary.LittleEndian.PutUint64(b[:], uint64(v))
		return murmur3.Sum128(b[:])
	case uint:
		binary.LittleEndian.PutUint64(b[:], uint64(v))
		return murmur3.Sum128(b[:])
	case uint8:
		binary.LittleEndian.PutUint64(b[:], uint64(v))
		return murmur3.Sum128(b[:])
	case uint16:
		binary.LittleEndian.PutUint64(b[:], uint64(v))
		return murmur3.Sum128(b[:])
	case uint32:
		binary.LittleEndian.PutUint64(b[:], uint64(v))
		return murmur3.Sum128(b[:])
	case uint64:
		binary.LittleEndian.PutUint64(b[:], v)
		return murmur3.Sum128(b[:])
	case float32:
		binary.LittleEndian.PutUint32(b[:4], math.Float32bits(v))
		return murmur3.Sum128(b[:4])
	case float64:
		binary.LittleEndian.PutUint64(b[:], math.Float64bits(v))
		return murmur3.Sum128(b[:])
	default:
		panic("Invalid Data Type")
	}

}

func (bf *BloomFilter[K]) GetParams() (uint64, uint64, uint64) {
	return uint64(bf.m), uint64(bf.k), uint64(len(bf.array))
}

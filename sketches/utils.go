package sketches

import (
	"encoding/binary"
	"math"

	"github.com/twmb/murmur3"
)

var ln2 float64 = math.Log(2)

type Allowed interface {
	string | []byte |
		int | int8 | int16 | int32 | int64 |
		uint | uint8 | uint16 | uint32 | uint64 |
		float32 | float64
}

// ---- HELPER FUNCTIONS ----

func isPrime(x uint64) bool {
	if x < 2 {
		return false
	}
	if x%2 == 0 {
		return x == 2
	}
	if x%3 == 0 {
		return x == 3
	}
	for i := uint64(5); (i * i) <= x; i += 6 {
		if x%i == 0 || x%(i+2) == 0 {
			return false
		}
	}
	return true
}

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

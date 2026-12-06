package sketches

import (
	"math"
	"math/bits"
)

type CountMinSketch[K Allowed] struct {
	// number of rows
	d uint32
	// number of counters
	w uint32
	// total items inserted
	N uint64
	// matrix [represented as array here]
	matrix []uint64
}

// Gets count of how many times the item appeared
// with error of eps*N, eps between (0.0, 1.0)
// N is the total number of items in the stream.
// Don't use if distribution is tail heavy, as the
// error may exceed the actual count itself.
func NewCountMinSketch[K Allowed](eps float64) *CountMinSketch[K] {
	if eps <= 0.0 || eps >= 1.0 {
		panic("Choose eps between (0.0, 1.0) only!")
	}

	cst := 1 - (0.5 / (math.E * math.E))
	cms := CountMinSketch[K]{}

	// For number of rows
	cms.d = max(uint32(math.Ceil(math.Log(1/(eps*cst)))), 1)

	// For number of counters
	baseline := max(uint32(math.Ceil(2*math.E/eps)), 4)
	for trials := uint64(baseline + 1); ; trials++ {
		if isPrime(trials) {
			cms.w = uint32(trials)
			break
		}
	}
	cms.matrix = make([]uint64, cms.d*cms.w)
	return &cms
}

// Increasing number of rows would not guarantee higher confidence levels
// as Kirsch–Mitzenmacher optimization is used for hashing
func NewCountMinSketchExplict[K Allowed](rows, counters uint32) *CountMinSketch[K] {
	cms := CountMinSketch[K]{}
	cms.d = rows
	cms.w = counters
	cms.matrix = make([]uint64, cms.d*cms.w)
	return &cms
}

// insert the item K with count
func (cms *CountMinSketch[K]) Insert(item K, count uint64) {
	h1, h2 := getHash(item)
	for i := range cms.d {
		hash, _ := bits.Mul64(h1+uint64(i)*h2, uint64(cms.w))
		cms.matrix[uint64(i*cms.w)+hash] += count
	}
	cms.N += count
}

// query for count, with overestimate error of eps*N
func (cms *CountMinSketch[K]) Query(item K) uint64 {
	h1, h2 := getHash(item)
	count := uint64(math.MaxUint64)
	for i := range cms.d {
		hash, _ := bits.Mul64(h1+uint64(i)*h2, uint64(cms.w))
		count = min(count, cms.matrix[uint64(i*cms.w)+hash])
	}
	return count
}

func (cms *CountMinSketch[K]) GetParams() (uint64, uint64) {
	return uint64(cms.d), uint64(cms.w)
}

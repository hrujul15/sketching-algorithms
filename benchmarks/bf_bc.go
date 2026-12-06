package benchmarks

import (
	"fmt"
	"maps"
	"math"
	"math/rand/v2"
	"runtime"

	"github.com/hrujul15/sketching-algorithms/sketches"
)

var ln2 float64 = math.Log(2)

func BloomBenchmark(fpr float64, seed uint64, elements uint64) {
	r := rand.New(rand.NewPCG(seed, seed+1))
	// comparison with hash map
	bf := sketches.NewBloomFilter[uint64](fpr, elements)
	hashmap := make(map[uint64]bool, elements)
	for i := range elements {
		var num uint64
		switch i % 5 {
		case 0:
			num = i // sequential
		case 1:
			num = i << 40 // differs only in high bits
		case 2:
			num = i * 4096 // large power-of-two stride
		case 3:
			num = i * 0x0101010101010101 // low entropy
		default:
			num = r.Uint64() // random
		}
		bf.Insert(num)
		hashmap[num] = true
	}

	// true negative, false positive
	tn, fp := 0, 0

	r2 := rand.New(rand.NewPCG(seed+2, seed+3))
	for range elements {
		num := r2.Uint64()
		bloomResult := bf.Query(num)
		actualResult := hashmap[num]
		if actualResult == false {
			if bloomResult == false {
				tn++
			} else {
				fp++
			}
		} else {
			if bloomResult == false {
				panic("False Negative!")
			}
		}
	}
	actualFPR := float64(fp) / float64(fp+tn)

	m := -uint64(float64(elements) * (math.Log(fpr)) / (ln2 * ln2))
	k := uint32(float64(m) * ln2 / float64(elements))
	theoreticalFPR := math.Pow(1-math.Exp(-float64(k)*float64(elements)/float64(m)), float64(k))
	fmt.Println("--- BLOOM FILTER ---")
	fmt.Println("EXPECTED NUMBER OF UNIQUE ELEMENTS:", elements)
	fmt.Println("EXPECTED FPR:", fpr)
	fmt.Println("ACTUAL FPR:", actualFPR)
	fmt.Println("THEORETICAL FPR:", theoreticalFPR)

	// comparing size of exact hashmap with bf
	var m1, m2 runtime.MemStats
	runtime.GC() // Run GC to get a clean baseline
	runtime.ReadMemStats(&m1)
	hmap := make(map[uint64]bool, elements)
	maps.Copy(hmap, hashmap)
	runtime.ReadMemStats(&m2)

	fmt.Println("EXACT SIZE (in KB):", float64(m2.HeapAlloc-m1.HeapAlloc)/1024.0)
	_, _, arrlen := bf.GetParams()
	fmt.Println("BF SIZE (in KB):", float64(arrlen+12)/1024.0)
}

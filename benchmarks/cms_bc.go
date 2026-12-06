package benchmarks

import (
	"fmt"
	"math"
	"math/rand/v2"
	"runtime"
	"slices"

	"github.com/hrujul15/sketching-algorithms/sketches"
)

func CountMinSketchBenchmark(eps, delta float64, seed uint64, elements uint64, uniqueElements uint64, s float64) {

	// first run against ZIPF distribution (standard default)
	arr := make([]uint64, uniqueElements)
	exactCounts := make([]uint64, uniqueElements)

	r := rand.New(rand.NewPCG(seed, seed+1))
	for i := range arr {
		arr[i] = r.Uint64()
	}
	// summation of 1/n^s till N
	harmonicNumber := 0.0

	for i := 0; i < int(uniqueElements); i++ {
		harmonicNumber += math.Pow(1.0/(float64(i)+1.0), s)
	}
	// cummulative probability distribution
	cdf := make([]float64, uniqueElements)
	cdf[0] = 1.0 / (harmonicNumber)
	for i := 1; i < len(cdf); i++ {
		cdf[i] = cdf[i-1] + 1.0/(harmonicNumber*math.Pow(float64(i)+1.0, s))
	}

	cms := sketches.NewCountMinSketch[uint64](eps, delta)
	for range elements {
		rndnum := r.Float64()
		idx, _ := slices.BinarySearch(cdf, rndnum)

		exactCounts[idx]++
		cms.Insert(arr[idx], 1)
	}

	// eps*N thres
	thres := uint64(eps * float64(elements))
	// a_pred - a_exact >= thres
	failure := 0
	meanAbsError := float64(0)
	maxAbsError := uint64(0)
	worstRelError := 0.0
	worstRelErrorRank := 0
	top1PercentRelError := 0.0
	top10RelErr := 0.0
	top100RelErr := 0.0
	falsePositives := 0
	for i, item := range arr {
		cnt := cms.Query(item)
		exact := exactCounts[i]

		if cnt-exact > thres {
			failure++
		}
		if int64(cnt)-int64(exact) < 0 {
			panic("UNDERESTIMATE!")
		}
		maxAbsError = max(maxAbsError, cnt-exact)
		meanAbsError += float64(cnt - exact)
		relError := float64(cnt-exact) / float64(exact)

		if cnt > 0 && exact == 0 {
			falsePositives++
			continue
		}
		if i < int(0.01*float64(uniqueElements)) && exact > 0 {
			top1PercentRelError += relError
		}
		if i < 10 {
			top10RelErr += relError
		}
		if i < 100 {
			top100RelErr += relError
		}
		if relError > worstRelError && exact > 0 {

			worstRelError = relError
			worstRelErrorRank = i + 1
		}
	}

	fmt.Println("--- COUNT MIN SKETCH BENCHMARK ---")
	fmt.Println("	-- VARIABLES --")
	fmt.Println("TOTAL ELEMENTS INSERTED:", elements)
	fmt.Println("UNIQUE ELEMENTS:", uniqueElements)
	fmt.Println("EPS:", eps)
	fmt.Println("DELTA:", delta)
	fmt.Println("ZIPF 's':", s)
	fmt.Println("THRESHOLD (eps*N):", thres)
	fmt.Println("	-- RESULTS --")
	fmt.Println("FAILURE (a_pred - a_exact >= eps*N):", failure)
	fmt.Println("MAX ABSOLUTE ERROR (a_pred - a_exact):", maxAbsError)
	fmt.Println("MEAN ABSOLUTE ERROR (a_pred - a_exact):", meanAbsError/float64(uniqueElements))
	fmt.Println("WORST RELATIVE ERROR (a_pred - a_exact)/a_exact:", worstRelError, "with rank", worstRelErrorRank)
	// ADD PRECISION RECALL LATER
	fmt.Println("MEAN RELATIVE ERROR FOR TOP 1% (a_pred - a_exact)/a_exact:", top1PercentRelError/(0.01*float64(uniqueElements)))
	fmt.Println("MEAN RELATIVE ERROR FOR TOP 10 (a_pred - a_exact)/a_exact:", top10RelErr/float64(min(10, uniqueElements)))
	fmt.Println("MEAN RELATIVE ERROR FOR TOP 100 (a_pred - a_exact)/a_exact:", top100RelErr/float64(min(100, uniqueElements)))
	fmt.Println("NEVER INSERTED BUT HAVE COUNTS > 0:", falsePositives)
	// comparing size of exact hashmap with cms
	var m1, m2 runtime.MemStats
	runtime.GC() // Run GC to get a clean baseline
	runtime.ReadMemStats(&m1)
	hashmap := make(map[uint64]uint64, uniqueElements)
	for i := range uniqueElements {
		hashmap[arr[i]] = exactCounts[i]
	}
	runtime.ReadMemStats(&m2)
	fmt.Println("EXACT SIZE (in KB):", float64(m2.HeapAlloc-m1.HeapAlloc)/1024.0)
	d, w := cms.GetParams()
	fmt.Println("CMS SIZE (in KB):", float64(d*w+2)*8.0/1024.0)

	// second run against uniform (worst case for relative error)
	// later :P
}

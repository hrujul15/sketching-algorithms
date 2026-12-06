package main

import (
	"fmt"
	"github.com/hrujul15/sketching-algorithms/benchmarks"
)

func main() {
	benchmarks.BloomBenchmark(0.01, 0, 1e6)
	fmt.Println("----------------------------------------")
	benchmarks.CountMinSketchBenchmark(0.001, 0.001, 0, 1e7, 1e5, 0.9)
}

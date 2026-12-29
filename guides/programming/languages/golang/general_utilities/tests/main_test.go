package main

import (
	"fmt"
	"testing"
)

// tests live in files ending in _test.go, in the SAME folder as the code they test
// (intmin.go -> intmin_test.go), functions are named TestXxx. "go test" only looks at those files.
func TestIntMinBasic(t *testing.T) {
	ans := IntMin(2, -2)
	if ans != -2 {
		// errors would be reported,
		// but the tests will continue and will stop only if t.Fatal error will arise.
		t.Errorf("IntMin(2, -2) = %d; want -2", ans)
	}
}

// typically its idiomatic to have a table of testing cases and loop over it, if they are repetitive
func TestIntMinTableDriven(t *testing.T) {
	var tests = []struct {
		a, b int
		want int
	}{
		{0, 1, 0},
		{1, 0, 0},
		{2, -2, -2},
		{0, -1, -1},
		{-1, 0, -1},
	}

	for _, tt := range tests {

		testname := fmt.Sprintf("%d,%d", tt.a, tt.b)
		// t.Run enables running subtests, one for each table entry as we are in a range of tests entries,
		// they are shown, separately in command line, so the main test execution and all the nested t.Run() ones
		t.Run(testname, func(t *testing.T) {
			ans := IntMin(tt.a, tt.b)
			if ans != tt.want {
				t.Errorf("got %d, want %d", ans, tt.want)
			}
		})
	}
}

// benchmarks are BenchmarkXxx functions in _test.go files
//
// testing runner executes each benchmark function several times,
// until it has a precise measurement (b.Loop handles this).
// you can change for how long the benchmark will work in cli
//
// benchmarks are runned with: go test -bench=. // -bench takes a regexp
// other tests are runned with: go test -v
func BenchmarkIntMin(b *testing.B) {
	for b.Loop() {
		IntMin(1, 2)
	}
}

// fuzzing generates inputs for you: go test -fuzz=FuzzIntMin -fuzztime=10s
func FuzzIntMin(f *testing.F) {
	f.Add(1, 2)
	f.Fuzz(func(t *testing.T, a, b int) {
		if got := IntMin(a, b); got != min(a, b) {
			t.Errorf("IntMin(%d, %d) = %d", a, b, got)
		}
	})
}

// also: t.Parallel(), t.Helper(), t.Cleanup(), t.TempDir(), go test -cover -race

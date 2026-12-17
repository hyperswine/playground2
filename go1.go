//go:build ignore

package main

// cannot do this, must use new lines
// import ("bufio" "cmp" "fmt" "log" "os" "slices" "strconv" "strings")

import (
	"bufio"
	"cmp"
	"fmt"
	"log"
	"os"
	"slices"
	"strconv"
	"strings"
)

type idCount struct{ ID, Count int }

// n most frequent IDs
func topN(ids []int, n int) []idCount {
	counts := make(map[int]int) // basically let counts = map.new, inferred but explicit T and mutable

	// range based looping with destructuring over the current element and index. ignore index, take id only
	for _, id := range ids {
		counts[id]++ // postfix mutable increment
	}

	entries := make([]idCount, 0, len(counts)) // create a new array of type idCount struct (AoS)

	for id, c := range counts {
		entries = append(entries, idCount{id, c}) // append a new idCount structure with values id, c to entries array, may need to realloc under the hood
	}

	// passing a lambda function into SortFunc. SortFunc appears to be a method for the type slices
	slices.SortFunc(entries, func(a, b idCount) int {
		// some languages have this like python with walrus operator, assign and compare in one go. Note they use a "cmp" namespace to compare integers
		// cmp.Compare is true when a1 > a2. If c is 0 then skip
		if c := cmp.Compare(b.Count, a.Count); c != 0 {
			return c
		}
		return cmp.Compare(a.ID, b.ID)
	})

	// from index 0 to index m where m is min(n, |entries|)
	return entries[:min(n, len(entries))]

	// 1. collect ids and counts together in a suitable data structure
	// 2. sort the collection in descending order
	// 3. take the slice of the first n entries, or just the whole array if n > |array|
}

func product(entries []idCount) int {
	p := 1 // let p = 1 --> let p : int = lit(1) --> let p : int = static_int(1)

	// range based loop over entries, ignore index so we only care about the elements, just multiply them together into the product accumulator p
	for _, e := range entries {
		p *= e.ID
	}
	return p // semantically returns the value, could be good to just move it if its a pointer to a large number - but will have to make a pointer in the first place
}

// this takes both the job of opening the filepath, getting a handle then reading the actual stuff
func readIDs(path string) ([]int, error) {
	f, err := os.Open(path) // common pattern in go it appears. Return a handle and an error code, handle not valid if error code is an error

	// coarse grained way to check if theres any error at all. If there is it wont be nil, if no error then error will be nil
	if err != nil {
		return nil, err // matches the ([]int, err) type of readIDs
	}

	var ids []int // declare an explicitly typed variable, unintialized

	sc := bufio.NewScanner(f) // create a scanner object using the file handle. Typical OOP practice

	for line := 1; sc.Scan(); line++ {
		s := strings.TrimSpace(sc.Text()) // trim all the leading and trailing spaces
		if s == "" {
			continue // empty line, just skip. Typically something like multiple broken lines or newlines at the end of the file
		}

		id, err := strconv.Atoi(s) // ascii to integer, get an id

		if err != nil {
			return nil, fmt.Errorf("%s:%d: %w", path, line, err) // string formatting in go, format and print stderr at the same time, like C
		}

		ids = append(ids, id) // append id to the mutable ids array
	}

	return ids, sc.Err()
}

func main1() {
	sample := []int{57, 57, 55, 57, 76, 78, 57, 45, 43, 78, 43, 76, 43, 78, 57, 45, 57, 76, 43, 43, 76}

	// always succeeds, assumed
	sampleTop := topN(sample, 3)
	fmt.Println("Sample top three:", sampleTop)
	fmt.Println("Sample answer:", product(sampleTop))

	ids, err := readIDs("data/d1.txt")
	if err != nil {
		log.Fatal(err)
	}

	// always succeeds, assumed
	top := topN(ids, 3)

	fmt.Printf("Top three: %v; answer: %d\n", top, product(top))
}

/// D2

// Day 2: Fulminating Farmland — total distance the robot travels.

const waypoints = "roygbv"

// travel returns the distance covered by following program from a red waypoint.
func travel(program string) (int, error) {
	pos, total := 0, 0

	// not using range based loop
	for i := 0; i < len(program); i++ {
		// function for strings namespace
		next := strings.IndexByte(waypoints, program[i])

		if next < 0 {
			return 0, fmt.Errorf("invalid waypoint color %q at offset %d", program[i], i)
		}
		// Distance to the next waypoint of that color, 1..6.
		// Go's % keeps the dividend's sign, so add 6 before taking it.
		total += (next-pos+5)%6 + 1
		pos = next // manual way to do it
	}
	return total, nil
}

func main2() {
	// provided examples
	for _, p := range []string{"obbvb", "roygbv", "vbgyor", "vvvvvv"} {
		d, err := travel(p)
		if err != nil {
			log.Fatal(err) // e.g. 2026/12/16 19:35:57 invalid waypoint color 'k' at offset 0 if you add "kkkkk"
		}

		fmt.Printf("%s: %d\n", p, d)
	}

	// read the input
	data, err := os.ReadFile("data/d2.txt")
	if err != nil {
		log.Fatal(err)
	}

	// trim leading and trailing spaces then run travel on it directly without intermediate vars
	d, err := travel(strings.TrimSpace(string(data)))
	if err != nil {
		log.Fatal(err)
	}

	// will get down to here if it fails in the travel, print both success and error
	fmt.Println("d2.txt:", d)
}

func main() {
	main2()
}

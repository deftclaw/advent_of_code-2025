package pz02

import (
	"fmt"
	"strconv"
	"strings"
)

type Range struct {
	shigh string
	slow  string
	high  int
	low   int
	half  int
}

func Puzzle2(list []string) (result int) {
	var err error
	var invalidIds []int

	for _, line := range delim(list[0], ",") {
		ends := delim(line, "-")

		if easySkip(ends) { continue }

		r := Range {
			shigh: ends[1],
			slow: ends[0],
		}
		r.high, err = strconv.Atoi(r.shigh)
		if check(err) { return 1 }
		r.low,  err = strconv.Atoi(r.slow)
		if check(err) { return 1 }
		// fmt.Printf("Range Defined: %d - %d : ", r.low,  r.high)  // Debug

		// - Guard Clauses - //
		// Increment lower-bound until even in length
		if !isEven(len(r.slow)) { r.low = rangeMod(r, "low") }
		// Skip to next range if upper-bound is less than even-adjusted lower-bound
		if r.high < r.low {
			fmt.Println("LowerBound rounded to even digits is too large:", r.low)
			continue
		}
		r.slow = strconv.Itoa(r.low)  // Save the even-adjusted lower-bound as string
		r.half = len(r.slow) / 2      // Qty of digits is half of lower-bound

		// Decrement upper-bound until even in length
		if !isEven(len(r.shigh)) { r.high = rangeMod(r, "high") }
		// Skip to next range if even-adjusted upper-bound is less than even-adjusted upper-bound
		if r.high < r.low {
			fmt.Println("UpperBound rounded to even digits is too small:", r.high)
			continue
		}

		// Skip to next range if the first half of the lower-bound repeated is larger than the upper-bound
		if repInt(r.slow[:r.half]) > r.high {
			// fmt.Println("First Too Big:", repInt(r.slow[:r.half]))  // Debug
			continue
		}
		// - End Guard Clauses - //

		for _, id := range findInvalidIds(r) {
			invalidIds = append(invalidIds, id)
		}
	}

	for _, addend := range invalidIds { result += addend }
	return
}


func check(err error) bool {
	if err == nil { return false }

	fmt.Printf("Error: %s\n", err)
	return true
}


func delim(text, delim string) []string {
	return strings.Split(text, delim)
}


func easySkip(ends []string) bool {
	if !isEven(len(ends[0])) && len(ends[0]) == len(ends[1]) {
		return true
	}

	return false
}


func findInvalidIds(r Range) (invalid []int) {
	half    := r.slow[:r.half]
	rep_int := repInt(half)
	
	// fmt.Printf("RangeStart: %d Test: %d ", r.low, rep_int)
	for rep_int <= r.high {
		if rep_int >= r.low {
			invalid = append(invalid, rep_int)
		}

		ihalf, err := strconv.Atoi(half)
		if check(err) { 
			fmt.Println("ERROR:", err)
			return
		}
		
		rep_int = repInt(strconv.Itoa(ihalf + 1))
		half    = strconv.Itoa(ihalf + 1)
		// fmt.Println("Check:", rep_int)  // Debug
	}
  // fmt.Println("Found:", invalid)  // Debug

	return
}


func rangeMod(r Range, term string) int {
	switch term {
	case "low":
		return addLoop(r.low, len(r.slow))
	case "high":
		return subLoop(r.high, len(r.shigh))
	default:
		fmt.Print(fmt.Errorf("ERROR: rangeMod only accepts 'high' or 'low' as <term>\n"))
		return 1
	}
}


func repInt(half string) int {
	combined, err := strconv.Atoi(fmt.Sprintf("%s%s", half, half))
	check(err)

	return combined
}

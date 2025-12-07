package main

import (
	"fmt"
	. "d01"
	//. "d02"
)

func main() {
	err := fmt.Errorf("")
	content := make(map[string][]string)
	input := make(map[string][]string)

	content["p1"], err = readLines("d01/input")
	if check(err) { return }
	content["p2"], err = readLines("d02/input")
	if check(err) { return }

	input["p1"] = content["p1"]

	for _, line := range content["p2"] {
		for _, ele := range delimComma(line) {
			fmt.Printf("ele: %s\n", ele)
			input["p2"] = append(input["p2"], ele)
		}
	}


	if check(err) { return }

	fmt.Println("Puzzle1 returned:", Puzzle1(input["p1"]))
	// fmt.Println("Puzzle2 returned:", Puzzle2(input["p2"]))
}

package pz02

import (
	"strconv"
)


func addLoop(end, length int) int {
	for !isEven(length) {
		end   += 1
		length = len(strconv.Itoa(end))
	}

	return end
}


func isEven(test_val int) bool {
	return test_val%2 == 0
}


func sigDig(end string) int {
	out, err := strconv.Atoi(string([]byte(end)[0]))
	check(err)

	return out
}


func subLoop(end, length int) int {
	for !isEven(length) {
		end   -= 1
		length = len(strconv.Itoa(end))
	}

	return end
}

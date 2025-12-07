package pz01

import (
	"fmt"
	"strconv"
)


func Puzzle1(list []string) (counter int64) {
	var current int64 = 50
	var new     int64
	var passes  int64

	for _, line := range list {
		if len(line) == 0 { return }

		dist, err := strconv.ParseInt(line[1:], 10, 64)
		if err != nil {
			fmt.Print(fmt.Errorf("Failed parsing int: %s\n", err))
		}

		switch line[0] {
		case 76:
			passes, new = move(moveLeft, dist, current) 

			// fmt.Println("move left", dist, "to", new)
			if new > current && current != 0 { passes += 1  }
		case 82:
			passes, new = move(moveRight, dist, current)  

			// fmt.Println("move right", dist, "to", new)
			if new < current && new != 0 { passes += 1 }
		default:
				fmt.Println("Invalid input:", line)
		}

		counter += passes

		if new == 0 {
			counter += 1
			// fmt.Println("---------- COUNT == 0:", counter, "-----------")
		}

		current = new
	}


	return
}


func move(direction func(int64, int64) int64, dist int64, current int64) (passes, new int64) {
	passes = dist / 100

	return passes, direction(current, (dist % 100))
}


func moveLeft(current, clicks int64) int64 {
	if current > clicks {
		return current - clicks
	} else if current < clicks {
		return 100 + current - clicks
	} else { return 0 }
}


func moveRight(current, clicks int64) int64 {
	return (current + clicks) % 100
}

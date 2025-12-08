package pz01

import (
	"fmt"
	"strconv"
)


func Puzzle1(list []string) (counter int64) {
	var current int64 = 50  // The dial starts on 50
	var new     int64       // Somewhere to store the location after a move

	for _, line := range list {
		if len(line) == 0 { return }

		dist, err := strconv.ParseInt(line[1:], 10, 64)  // Convert a string to integer (base10 - not hex/binary - store as u64)
		if err != nil {
			fmt.Print(fmt.Errorf("Failed parsing int: %s\n", err))
		}

		switch line[0] {
		// 76 is the byte value of 'L'
		case 76:
			// Modulus '%' is the remainder after dividing-by so L764 gets treated as 64
			// idk about you, but I'm not about spinning the dial 7 full-circles when I
			// only care about the end-value.
			new = moveLeft(current, (dist % 100))

			fmt.Println("move left", dist, "to", new)

		// 82 is the byte-value of 'R'
		case 82:
			new = moveRight(current, (dist % 100))

			fmt.Println("move right", dist, "to", new)
		default:
				fmt.Println("Invalid input:", line)
		}

		if new == 0 {
			counter += 1
			fmt.Println("---------- COUNT == 0:", counter, "-----------")
		}

		current = new
	}

	return
}


func moveLeft(current, clicks int64) int64 {
	if current > clicks {
		// We didn't wrap because we're moving left and didn't cross 0
		return current - clicks
	} else if current < clicks {
		// Wrapped, add 100 to the final value because a dial is never negative
		return 100 + current - clicks
	} else { return 0 }  // We moved to 0, >= would be a better first condition...
}


func moveRight(current, clicks int64) int64 {
	// This can only return 0-99 and wraps back to zero if higher
	return (current + clicks) % 100
}

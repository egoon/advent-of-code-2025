package main

import (
	"fmt"
)

func init() {
	dayDelimiters[1] = '\n'
	dayFuncs[1] = func(input chan string, print func(a ...any)) (int, int, error) {
		state := 50

		res1 := 0
		res2 := 0

		for token := range input {
			var (
				dir string
				val int
			)

			if _, err := fmt.Sscanf(token, "%1s%d", &dir, &val); err != nil {
				return 0, 0, fmt.Errorf("scan failed: %w", err)
			}

			x := 1
			if dir == "L" {
				x = -1
			}

			for i := 0; i < val; i++ {
				state += x

				switch state {
				case -1:
					state = 99
				case 100, 0:
					state = 0
					res2++
				}
			}

			if state == 0 {
				res1++
			}

			print(token, state, res1, res2)
		}

		return res1, res2, nil
	}
}

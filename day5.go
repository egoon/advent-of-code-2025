package main

import (
	"fmt"
	"strconv"
)

func init() {
	dayDelimiters[5] = '\n'
	dayFuncs[5] = func(input chan string, debug func(a ...any)) (int, int, error) {
		var res1, res2 int
		ranges := map[int]int{}

		intersects := func(l1, h1, l2, h2 int) bool {
			return l1 <= h2 && l2 <= h1
		}

		for token := range input {
			if token == "" {
				break
			}
			var low, high int
			_, err := fmt.Sscanf(token, "%d-%d", &low, &high)
			if err != nil {
				return 0, 0, err
			}

			for l, h := range ranges {
				if intersects(low, high, l, h) {
					delete(ranges, l)
					if l < low {
						low = l
					}
					if h > high {
						high = h
					}
				}
			}

			ranges[low] = high
		}

		for token := range input {
			pid, err := strconv.Atoi(token)
			if err != nil {
				return 0, 0, err
			}

			for low, high := range ranges {
				if pid >= low && pid <= high {
					res1++
					break
				}
			}
		}

		for l, h := range ranges {
			res2 += h - l + 1
		}

		return res1, res2, nil
	}
}

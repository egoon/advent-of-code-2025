package main

import "fmt"

func init() {
	type tile struct {
		x, y int
	}

	abs := func(x int) int {
		if x < 0 {
			return -x
		}
		return x
	}

	area := func(t1, t2 tile) int {
		return (abs(t1.x-t2.x) + 1) * (abs(t1.y-t2.y) + 1)
	}

	line := func(t1, t2 tile) []tile {
		var l []tile
		for x := t1.x; x < t2.x; x++ {
			l = append(l, tile{x, t1.y})
		}
		for x := t2.x; x < t1.x; x++ {
			l = append(l, tile{x, t1.y})
		}
		for y := t1.y; y < t2.y; y++ {
			l = append(l, tile{t1.x, y})
		}
		for y := t2.y; y < t1.y; y++ {
			l = append(l, tile{t1.x, y})
		}
		return l
	}

	containsAny := func(c1, c2 tile, ts []tile) bool {
		for _, t := range ts {
			if c1.x < t.x && t.x < c2.x && c1.y < t.y && t.y < c2.y ||
				c1.x > t.x && t.x > c2.x && c1.y < t.y && t.y < c2.y ||
				c1.x < t.x && t.x < c2.x && c1.y > t.y && t.y > c2.y ||
				c1.x > t.x && t.x > c2.x && c1.y > t.y && t.y > c2.y {
				return true
			}
		}

		return false
	}

	dayDelimiters[9] = '\n'
	dayFuncs[9] = func(input chan string, debug func(a ...any)) (int, int, error) {
		var res1, res2 int

		var corners []tile
		var edges []tile

		for token := range input {
			t := tile{}
			_, err := fmt.Sscanf(token, "%d,%d", &t.x, &t.y)
			if err != nil {
				return 0, 0, err
			}

			for _, t2 := range corners {
				a := area(t, t2)
				if a > res1 {
					res1 = a
				}
			}

			corners = append(corners, t)
		}

		edges = append(edges, line(corners[0], corners[len(corners)-1])...)
		for i := 0; i < len(corners)-1; i++ {
			edges = append(edges, line(corners[i], corners[i+1])...)
		}

		for i, c1 := range corners {
			for _, c2 := range corners[i+1:] {
				a := area(c1, c2)
				if a > res2 && !containsAny(c1, c2, edges) {
					res2 = a
					debug(c1, c2, a)
				}
			}
		}

		return res1, res2, nil
	}
}

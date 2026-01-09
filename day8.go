package main

import (
	"fmt"
	"maps"
	"math"
	"slices"
)

func init() {
	type point struct {
		x, y, z int
	}

	type distance struct {
		d      float64
		p1, p2 point
	}

	square := func(x int) float64 {
		return float64(x) * float64(x)
	}

	dist := func(p1, p2 point) float64 {
		return math.Sqrt(square(p1.x-p2.x) + square(p1.y-p2.y) + square(p1.z-p2.z))
	}

	dayDelimiters[8] = '\n'
	dayFuncs[8] = func(input chan string, debug func(a ...any)) (int, int, error) {
		var res1, res2 int
		var points []point
		var distances []distance
		circuits := map[point][]point{}
		//maxPairs := 1000

		for token := range input {
			var p point
			_, err := fmt.Sscanf(token, "%d,%d,%d", &p.x, &p.y, &p.z)
			if err != nil {
				return 0, 0, fmt.Errorf("scan failed: %w", err)
			}
			points = append(points, p)
		}

		//if len(points) < 100 {
		//	maxPairs = 10
		//}

		for i := 0; i < len(points); i++ {
			for j := i + 1; j < len(points); j++ {
				d := dist(points[i], points[j])
				distances = append(distances, distance{d, points[i], points[j]})
				for k := 0; k < len(distances); k++ {
					if d < distances[k].d {
						for l := len(distances) - 1; l > k; l-- {
							distances[l] = distances[l-1]
						}
						distances[k] = distance{d, points[i], points[j]}
						break
					}
				}

			}
		}

		debug(distances)

		for _, d := range distances {
			cSet := map[point]bool{d.p1: true, d.p2: true}
			if ps, ok := circuits[d.p1]; ok {
				for _, p := range ps {
					cSet[p] = true
				}
			}

			if ps, ok := circuits[d.p2]; ok {
				for _, p := range ps {
					cSet[p] = true
				}
			}

			cs := slices.Collect(maps.Keys(cSet))

			if len(cs) == len(points) {
				res2 = d.p1.x * d.p2.x
				break
			}

			for _, c := range cs {
				circuits[c] = cs
			}
		}

		//largest := make([]int, 3)
		//
		//for _, ps := range circuits {
		//	size := len(ps)
		//	for i := 0; i < len(largest); i++ {
		//		if size > largest[i] {
		//			for j := len(largest) - 1; j > i; j-- {
		//				largest[j] = largest[j-1]
		//			}
		//			largest[i] = size
		//			break
		//		}
		//	}
		//	for _, p := range ps {
		//		delete(circuits, p)
		//	}
		//}

		//res1 = largest[0] * largest[1] * largest[2]

		return res1, res2, nil
	}
}

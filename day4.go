package main

import "fmt"

func init() {
	neighbors := [][]int{{-1, -1}, {0, -1}, {1, -1}, {1, 0}, {1, 1}, {0, 1}, {-1, 1}, {-1, 0}}

	accessible := func(rows [][]byte) int {
		cnt := 0
		for i := 0; i < len(rows[0]); i++ {
			blockers := 0
			if rows[1][i] == '@' {
				for _, n := range neighbors {
					if rows[1+n[0]][i+n[1]] == '@' {
						blockers++
					}
				}
				if blockers < 4 {
					rows[1][i] = 'x'
					cnt++
				}
			}
		}

		return cnt
	}

	dayDelimiters[4] = '\n'
	dayFuncs[4] = func(input chan string, print func(a ...any)) (int, int, error) {
		init := true
		var rows [][]byte
		res2 := 0

		for token := range input {
			if init {
				init = false
				rows = append(rows, make([]byte, len(token)+2))
			}

			rows = append(rows, []byte(fmt.Sprintf(" %s ", token)))

		}

		rows = append(rows, make([]byte, len(rows[0])+2))

		for {
			cnt := 0
			for i := 1; i < len(rows)-1; i++ {
				print(string(rows[i]))

				cnt += accessible(rows[i-1 : i+2])
			}
			res2 += cnt

			print(cnt)

			if cnt == 0 {
				break
			}
		}

		return 0, res2, nil
	}
}

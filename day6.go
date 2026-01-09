package main

import (
	"fmt"
	"strconv"
	"strings"
)

func init() {
	dayDelimiters[6] = '\n'
	dayFuncs[6] = func(input chan string, debug func(a ...any)) (int, int, error) {
		var res1, res2 int
		problems := map[int][]int{}

		var lines [][]byte
		var longestLine int

		fold := func(nums []int, f func(a, b int) int) int {
			res := nums[0]
			for _, n := range nums[1:] {
				res = f(res, n)
			}
			return res
		}

		op := func(s string) func(a, b int) int {
			switch s {
			case "+":
				return func(a, b int) int { return a + b }
			case "*":
				return func(a, b int) int { return a * b }
			default:
				panic("unknown op: " + s)
			}
		}

		for token := range input {
			lines = append(lines, []byte(token))
			if len(token) > longestLine {
				longestLine = len(token)
			}
			debug(token)
			i := 0
			if !strings.Contains(token, "+") && !strings.Contains(token, "*") {
				for _, t := range strings.Split(token, " ") {
					if t == "" {
						continue
					}

					val, err := strconv.Atoi(t)
					if err != nil {
						return 0, 0, fmt.Errorf("atoi failed: %w", err)
					}

					problems[i] = append(problems[i], val)
					i++
				}
			} else {
				for _, s := range strings.Split(token, " ") {
					if s == "" {
						continue
					}

					res1 += fold(problems[i], op(s))

					i++
				}
			}
		}

		var f func(a, b int) int
		var vs []int
		for i := 0; i < longestLine; i++ {
			if i < len(lines[len(lines)-1]) {
				if c := lines[len(lines)-1][i]; c != ' ' {
					if len(vs) > 0 {
						debug(vs[:len(vs)-1])
						res2 += fold(vs[:len(vs)-1], f)
						vs = nil
					}
					f = op(string(c))
				}
			}

			v := 0

			for j := 0; j < len(lines)-1; j++ {
				if i >= len(lines[j]) {
					continue
				}
				c := lines[j][i]
				switch {
				case c == ' ':
					continue
				default:
					v = v*10 + int(lines[j][i]-'0')
				}
			}

			vs = append(vs, v)
		}

		debug(vs)
		res2 += fold(vs, f)

		debug(res2)

		return res1, res2, nil
	}
}

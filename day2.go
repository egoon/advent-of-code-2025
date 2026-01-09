package main

import (
	"fmt"
	"strconv"
	"strings"
)

func init() {
	dayDelimiters[2] = ','
	dayFuncs[2] = func(input chan string, print func(a ...any)) (int, int, error) {
		res1 := 0
		res2 := 0

		handled := map[int]bool{}

		for token := range input {
			parts := strings.Split(token, "-")
			low, err := strconv.Atoi(parts[0])
			if err != nil {
				return 0, 0, err
			}
			high, err := strconv.Atoi(parts[1])
			if err != nil {
				return 0, 0, err
			}

			for i := intLen(low); i <= intLen(high); i++ {
				n := 1
				for {
					if intLen(n) > i/2 {
						break
					}

					inv := expand(n, i)

					if inv == 100 {
						fmt.Println("why", i, n, inv, low, high)
					}

					if inv >= low && inv <= high && !handled[inv] {
						res2 += inv
						print(inv)
						if intLen(n)*2 == intLen(inv) {
							res1 += inv
						}

						handled[inv] = true
					}

					n++

					if inv > high {
						continue
					}
				}
			}
		}

		return res1, res2, nil
	}
}

func pow(n, p int) int {
	res := 1
	for i := 0; i < p; i++ {
		res *= n
	}
	return res
}

func expand(n, length int) int {
	nLen := intLen(n)
	e := pow(10, nLen)
	res := n
	for nLen < length {
		res = e*res + n
		length -= nLen
	}
	return res
}

func intLen(n int) int {
	l := 1
	for {
		if n < 10 {
			return l
		}
		n /= 10
		l++
	}
}

package main

func init() {
	dayDelimiters[7] = '\n'
	dayFuncs[7] = func(input chan string, print func(a ...any)) (int, int, error) {
		var res1, res2 int

		tachyon := map[int]int{}

		for token := range input {
			for i, l := range []byte(token) {
				switch l {
				case 'S':
					tachyon[i] = 1
					res2 += 1
				case '^':
					if n, ok := tachyon[i]; ok {
						res1++
						res2 += n
						delete(tachyon, i)
						tachyon[i-1] += n
						tachyon[i+1] += n
					}
				}
			}
		}

		return res1, res2, nil
	}
}

package main

func init() {
	dayDelimiters[3] = '\n'
	dayFuncs[3] = func(input chan string, print func(a ...any)) (int, int, error) {
		res1 := 0
		res2 := 0

		for token := range input {
			idx10 := 0
			idx1 := 1
			for i := 1; i < len(token); i++ {
				if token[idx10] < token[i] && i < len(token)-1 {
					idx10 = i
					idx1 = i + 1
					continue
				}
				if token[idx1] < token[i] {
					idx1 = i
				}
			}

			print(int(token[idx10]-'0')*10 + int(token[idx1]-'0'))

			res1 += int(token[idx10]-'0')*10 + int(token[idx1]-'0')

			// part 2

			idx := []int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11}
			for i := 1; i < len(token); i++ {
				for j := 0; j < len(idx); j++ {
					if i < idx[j] {
						break
					}
					if 12-j+i > len(token) {
						continue
					}
					if token[idx[j]] < token[i] {
						print(token[idx[j]]-'0', "<", token[i]-'0')

						idx[j] = i
						for k := j; k < 12; k++ {
							idx[k] = k - j + i
						}
						print(i, j, idx)

						break
					}
				}
			}

			jolt := 0
			for _, i := range idx {
				jolt *= 10
				jolt += int(token[i] - '0')
			}

			print(jolt)

			res2 += jolt
		}

		return res1, res2, nil
	}
}

//go:build test

package main

import "fmt"

func find_max_n() {
	max := 0
	best_i := 0
	for i := 0; i < 12307; i++ {
		n := i

		f := true
		for n < 12307 {
			if n < 0 {
				n = n * -1
			} else if n%7 == 0 {
				n = n * 39
			} else if n%9 == 0 {
				n = (n * 13) + 1
				continue
			} else {
				n = (n + 2) * 3
			}
			if n%13 == 0 && n%9 == 0 {
				f = false
				break
			} else {
				n = n + 1
			}

		}
		if f && n > max {
			max = n
			best_i = i
		}
	}
	fmt.Print(max, best_i)

}

func main() {
	find_max_n()
}

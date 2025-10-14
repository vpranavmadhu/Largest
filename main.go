package main

import "fmt"

func getLargest(a, b, c int) int {

	if a > b {
		if a > c {
			return a
		} else {
			return c
		}
	} else {
		if b > c {
			return b
		} else {
			return c
		}
	}

}

func main() {
	fmt.Println(getLargest(5, 10, 14))
}

package main

import "fmt"

func getLargest(a, b, c int) int {

	largestNum := a

	if b > largestNum {
		largestNum = b
	}
	if c > largestNum {
		largestNum = c
	}

	return largestNum
}

func main() {
	fmt.Println(getLargest(17, 16, 17))
}

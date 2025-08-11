package main

import "fmt"

func main() {
	result := []int{2, 3, 4}
	fmt.Println(SquareSum(result))
}

func SquareSum(numbers []int) int {
	total := 0
	for _, number := range numbers {
		total += number * number
	}
	return total
}

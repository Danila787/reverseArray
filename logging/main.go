package main

import "fmt"

func findMax(array [5]int) int {

	max := array[0]

	for i := 1; i < 5; i++ {
		if array[i] > max {
			max = array[i]
		}
	}

	return max
}

func findMin(array [5]int) int {

	min := array[0]
	for i := 1; i < 5; i++ {
		if array[i] < min {
			min = array[i]

		}
	}

	return min
}

func main() {

	transactions := [5]int{500, 12000, 300, 4500, 950}

	payoutMax := findMax(transactions)
	payoutMin := findMin(transactions)

	fmt.Printf("Самый крупный перевод: %d руб.\n", payoutMax)
	fmt.Printf("Самый маленький перевод: %d руб.\n", payoutMin)
}

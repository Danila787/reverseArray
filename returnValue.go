package main

import "fmt"

func reversePins(arr [3]int) [3]int {
	var result [3]int

	for i, _ := range arr {
		result[2-i] = arr[i]

	}
	return result
}

func main() {

	startPins := [3]int{12, 20, 30}

	fmt.Printf("Исходный массив: %d\n", startPins)

	finalPins := reversePins(startPins)

	fmt.Printf("Конечный массив: %d\n", finalPins)

}

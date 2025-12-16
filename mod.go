package main

import "fmt"

func main() {
	var weight float64 = 70.5
	var height float64 = 1.75
	var bmi float64

	bmi = weight / (height * height)

	fmt.Println(bmi)
}

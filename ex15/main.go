package main

import (
	"fmt"
	"math"
)

type ShortSides struct {
	a float64
	b float64
}

func computeHypotenuse(a float64, b float64) float64 {
	return math.Sqrt(math.Pow(a, 2) + math.Pow(b, 2))
}

func (s ShortSides) Hypotenuse() float64 {
	return math.Sqrt(math.Pow(s.a, 2) + math.Pow(s.b, 2))
}

func main() {
	fmt.Println(computeHypotenuse(3, 4))  // 5
	fmt.Println(computeHypotenuse(5, 12)) // 13
	fmt.Println(computeHypotenuse(8, 15)) // 17
	fmt.Println(computeHypotenuse(1, 1))  // 1.4142135623730951

	fmt.Println(ShortSides{a: 3, b: 4}.Hypotenuse())  // 5
	fmt.Println(ShortSides{a: 5, b: 12}.Hypotenuse()) // 13
	fmt.Println(ShortSides{a: 8, b: 15}.Hypotenuse()) // 17
	fmt.Println(ShortSides{a: 1, b: 1}.Hypotenuse())  // 1.4142135623730951
}

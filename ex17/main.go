package main

import "fmt"

type Celsius float64
type Fahrenheit float64

func convertCelsiusToFahrenheit(celsius float64) float64 {
	return celsius*9/5 + 32
}

func convertFahrenheitToCelsius(fahrenheit float64) float64 {
	return (fahrenheit - 32) * 5 / 9
}

func (c Celsius) ConvertToFahrenheit() Fahrenheit {
	return Fahrenheit(c*9/5 + 32)
}

func (f Fahrenheit) ConvertToCelsius() Celsius {
	return Celsius((f - 32) * 5 / 9)
}

func main() {
	var first = convertCelsiusToFahrenheit(23.0)
	var second = convertCelsiusToFahrenheit(0.0)
	var third = convertCelsiusToFahrenheit(100.0)
	fmt.Println(first, second, third)

	fmt.Println(convertFahrenheitToCelsius(first))
	fmt.Println(convertFahrenheitToCelsius(second))
	fmt.Println(convertFahrenheitToCelsius(third))

	var cozy Celsius = 23.0
	fmt.Println(cozy.ConvertToFahrenheit())

	var cold Fahrenheit = 15.3
	fmt.Println(cold.ConvertToCelsius())

	var freezing Celsius = 0.0
	fmt.Println(freezing.ConvertToFahrenheit())
	fmt.Println(freezing.ConvertToFahrenheit().ConvertToCelsius())

	var boiling Celsius = 100.0
	fmt.Println(boiling.ConvertToFahrenheit())
	fmt.Println(boiling.ConvertToFahrenheit().ConvertToCelsius())
}

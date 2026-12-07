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
	var first = convertCelsiusToFahrenheit(23.0)  // 73.4
	var second = convertCelsiusToFahrenheit(0.0)  // 32
	var third = convertCelsiusToFahrenheit(100.0) // 212
	fmt.Println(first, second, third)

	fmt.Println(convertFahrenheitToCelsius(first))  // 23.000000000000004
	fmt.Println(convertFahrenheitToCelsius(second)) // 0
	fmt.Println(convertFahrenheitToCelsius(third))  // 100

	var cozy Celsius = 23.0
	fmt.Println(cozy.ConvertToFahrenheit()) // 73.4

	var cold Fahrenheit = 15.3
	fmt.Println(cold.ConvertToCelsius()) // -9.277777777777779

	var freezing Celsius = 0.0
	fmt.Println(freezing.ConvertToFahrenheit())                    // 32
	fmt.Println(freezing.ConvertToFahrenheit().ConvertToCelsius()) // 0

	var boiling Celsius = 100.0
	fmt.Println(boiling.ConvertToFahrenheit())                    // 212
	fmt.Println(boiling.ConvertToFahrenheit().ConvertToCelsius()) // 100

	// Zusatzfrage: Die Methoden-Notation finde ich übersichtlicher, weil man
	// die Aufrufe von links nach rechts lesen kann statt von innen nach aussen.
	fmt.Println(convertFahrenheitToCelsius(convertCelsiusToFahrenheit(23.0))) // 23.000000000000004

	var c Celsius = 23
	fmt.Println(c.ConvertToFahrenheit().ConvertToCelsius()) // 23.000000000000004
}

package main

import (
	"errors"
	"fmt"
)

func computeGrade(gotPoints, maxPoints float64) (float64, error) {
	if maxPoints <= 0 {
		return 0, errors.New("maxPoints must be greater than 0")
	}
	if gotPoints < 0 {
		return 0, errors.New("gotPoints must not be negative")
	}
	if gotPoints > maxPoints {
		return 0, errors.New("gotPoints must not be greater than maxPoints")
	}
	return gotPoints/maxPoints*5 + 1, nil
}

func main() {
	grade, err := computeGrade(17.5, 28.0) // 4.125
	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Println("Grade:", grade)
	}

	grade, err = computeGrade(28.0, 28.0) // 6
	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Println("Grade:", grade)
	}

	grade, err = computeGrade(0.0, 28.0) // 1
	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Println("Grade:", grade)
	}

	grade, err = computeGrade(-3.0, 28.0) // Error: gotPoints must not be negative
	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Println("Grade:", grade)
	}

	grade, err = computeGrade(30.0, 28.0) // Error: gotPoints must not be greater than maxPoints
	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Println("Grade:", grade)
	}

	grade, err = computeGrade(0.0, 0.0) // Error: maxPoints must be greater than 0
	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Println("Grade:", grade)
	}
}

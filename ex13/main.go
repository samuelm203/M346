package main

import "fmt"

type Student struct {
	FirstName string
	LastName  string
}

type Class struct {
	Students []Student
}

func main() {
	classA := Class{
		Students: []Student{
			{FirstName: "Anna", LastName: "Müller"},
			{FirstName: "Luca", LastName: "Meier"},
			{FirstName: "Nina", LastName: "Keller"},
		},
	}

	classB := Class{
		Students: []Student{
			{FirstName: "Jonas", LastName: "Weber"},
			{FirstName: "Lea", LastName: "Schmid"},
			{FirstName: "Tim", LastName: "Huber"},
		},
	}

	modules := map[int][]Class{
		104: {classA},
		117: {classB},
		346: {classA, classB},
	}

	fmt.Println("Class A:", classA)
	fmt.Println("Class B:", classB)
	fmt.Println("Modules:", modules)
}

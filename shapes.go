package main

import "fmt"

type triangle struct {
	base, height float64
}
type square struct {
	sideLength float64
}

type shape interface {
	getArea() float64
}

func (t triangle) getArea() float64 {
	return t.base * t.height / 2
}

func (s square) getArea() float64 {
	return s.sideLength * s.sideLength
}

func printArea(s shape) {
	fmt.Println("Area:", s.getArea())
}

func runShapesExercise() {
	t := triangle{base: 3, height: 4}
	s := square{sideLength: 5}
	printArea(t)
	printArea(s)
}

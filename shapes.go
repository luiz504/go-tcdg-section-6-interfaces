package main

import "fmt"

type shape interface {
	getArea() float64
}
type triangle struct {
	base, height float64
}
type square struct {
	sideLength float64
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
	t := triangle{base: 10, height: 10}
	s := square{sideLength: 10}
	printArea(t)
	printArea(s)
}

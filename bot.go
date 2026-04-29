package main

import "fmt"

type bot interface {
	getGreeting() string
}

type englishBot struct{}
type spanishBot struct{}

func (eb englishBot) getGreeting() string {
	//Very custom logic for generating english greeting
	return "Hi There!"
}

func (sb spanishBot) getGreeting() string {
	//Very custom logic for generating spanish greeting
	return "Hola todo traks?"
}

func printGreeting(b bot) {
	fmt.Println(b.getGreeting())
}

func runBotExercise() {
	eb := englishBot{}
	sb := spanishBot{}

	printGreeting(eb)
	printGreeting(sb)
}

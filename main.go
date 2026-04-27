package main

import "fmt"

func main() {

	eb := englishBot{}
	sb := spanishBot{}

	printEnGreeting(eb)
	printSpGreeting(sb)
}

type englishBot struct{}
type spanishBot struct{}

func (eb englishBot) getGreeting() string {
	return "Hello"
}

func (sb spanishBot) getGreeting() string {
	return "Hola"
}

func printEnGreeting(eb englishBot) {
	fmt.Println(eb.getGreeting())
}

func printSpGreeting(sb spanishBot) {
	fmt.Println(sb.getGreeting())
}

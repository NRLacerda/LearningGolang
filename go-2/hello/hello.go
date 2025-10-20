package main

import (
	"fmt"
	"log"

	"example.com/greetings"
)

func main() {
	configureLogging()
	message, err := greetings.Hello("")

	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(message)
}

func configureLogging() {
	log.SetPrefix("greetings: ")
	log.SetFlags(0)
}

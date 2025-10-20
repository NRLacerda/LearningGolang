package main

import (
	"fmt"

	"example.com/greetings"
)

func main() {
	message := greetings.Hello("sucker")
	fmt.Println(message)
}

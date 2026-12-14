package main

import "fmt"

func main () {
	const name = "Saul Goodman"
	const openrate = 30.52
    //example below of Sprintf function
	msg := fmt.Sprintf("Hi %s your open rate is %.1f percent", name, openrate)

	fmt.Println(msg)
}
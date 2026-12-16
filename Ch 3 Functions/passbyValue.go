//go uses pass by value type, here is an example:

package main

import "fmt"

func main () {
	x := 5 
	increment(x)
	fmt.Println(x)
	//this will still print 5, as increment recieves a copy of x
}

func increment (x int) {
	x++
}
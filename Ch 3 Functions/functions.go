package main

import "fmt"

func concat (s1 string, s2 string) string {
    return s1 + s2  //Concatenation
}

func main () {
	fmt.Println(concat("Ishan,", " You are gonna rock"))
	fmt.Println(concat("Ishani,", " You are gonna rock"))

}
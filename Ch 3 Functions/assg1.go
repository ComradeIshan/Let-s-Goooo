package main

import "fmt"

func main() {
	sendsSoFar := 430
	const sendsToAdd = 25
	sendsSoFar = incrementSends(sendsSoFar, sendsToAdd)
	fmt.Println("you've sent", sendsSoFar, "messages")
}

func incrementSends(sendsSoFar, sendsToAdd int) int { //The first int in the bracket tells that both the input values are integers,
	sendsSoFar = sendsSoFar + sendsToAdd              //The second int tells Go that the function will return an integer.
    return sendsSoFar
}
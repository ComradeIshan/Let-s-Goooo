package main

import "fmt"

func main () {
	//Initializing variables-
	var SMSsendingLimit int
	var CostperSMS float64
	var hasPermission bool
	var username string

	fmt.Printf(
		"%v %f %v %q/n",          //WHY IS THIS WRITTEN??
		SMSsendingLimit, CostperSMS, hasPermission, username,
	)
}
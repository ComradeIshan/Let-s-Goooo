package main

import ( 
	"fmt"
)
 
type messageToSend struct {
	message string
	sender user
	recipient user
}
 
type user struct  {      //Notice that the user struct is a nested struct within the messageToSend
    name string                      //struct. Both sender and recipient are user struct types.
    number int
}

func canSendMessage(mToSend messageToSend) bool {
	if mToSend.sender.name == "" { //This means if name field is empty(time stamp- 1:21:39)
		return false
	}
	if mToSend.recipient.name == "" {
		return false
	}
	if mToSend.sender.number == 0 {
        return false
	}
	if mToSend.recipient.number == 0 {
		return false
	}
	return true
}

func main() {

    msg := messageToSend{
        message: "Hello!",
        sender: user{
            name:   "Ishan",
            number: 12345,
        },
        recipient: user{
            name:   "Rahul",
            number: 67890,
        },
    }

    fmt.Println("Message:", msg.message)
    fmt.Println("Sender:", msg.sender.name)
    fmt.Println("Recipient:", msg.recipient.name)
    fmt.Println("Can send message:", canSendMessage(msg))
}


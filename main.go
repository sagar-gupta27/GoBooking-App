package main

import (
	"fmt"

	eventhelper "github.com/sagar-gupta27/gobooking/eventHelper"
	LOG "github.com/sagar-gupta27/gobooking/logger"
	dataTypes "github.com/sagar-gupta27/gobooking/structs"
	userhelper "github.com/sagar-gupta27/gobooking/userHelper"
)

func main() {
	LOG.InitLogger() // initialize logger
	var ch chan struct{}
	go eventhelper.EventGenerator(ch)
	go eventhelper.EventConsumer()
	fmt.Println("Welcome to our booking App !")
	var opt int
signIn:
	fmt.Println("Please Enter\n 1:LOGIN \n2:SIGNUP")
	fmt.Scan(&opt)

	switch opt {

	case 1:
		ok, user := userhelper.SignIn()

		if ok {
			displayOptions(user)
		} else {
			fmt.Println("Sign Failed , Please try again!")
			goto signIn
		}

	case 2:
		ok, user := userhelper.SignUp()
		if ok {
			displayOptions(user)
		} else {
			fmt.Println("Sign Up Failed , Please try again!")
			goto signIn
		}
	}

}

func displayOptions(user dataTypes.UserInfo) {

	var userOption int
input:
	fmt.Println("1:Register For Event")
	fmt.Println("2:Cancel Event Registeration")
	fmt.Println("3:See All Events")
	fmt.Println("4:Exit")

	fmt.Scan(&userOption)

	switch userOption {

	case 1:
		eventhelper.RegisterForEvent(user)
		goto input
	case 2:
		eventhelper.CancelRegistration(user)
		goto input
	case 3:
		eventhelper.EventDisplayer()
		goto input
	case 4:
		return
	default:
		fmt.Println("Invalid Option Please Select correct option!")
		goto input
	}
}

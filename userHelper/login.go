package userhelper

import (
	"fmt"
	"regexp"

	LOG "github.com/sagar-gupta27/gobooking/logger"
	dataTypes "github.com/sagar-gupta27/gobooking/structs"
)

// will be shared b/w multiple goroutines
var userDb = map[int]dataTypes.UserInfo{}

func SignIn() (status bool, token dataTypes.UserInfo) {
	//check if user exists in userDb
	//if yes show options
	//else ask to signUp
	user := dataTypes.UserInfo{}
	fmt.Println("Enter User ID")
	fmt.Scan(&user.ID)
	if ok, user := checkUser(user.ID); ok {
		fmt.Printf("User  %v logged In", user.Name)
		return true, user
	} else {
		fmt.Println("Account not found!")
		fmt.Println("Would you like to sign up yes/no??")
		var opt string
		fmt.Scan(&opt)
		if opt == "yes" {
			return SignUp()
		} else {
			return false, dataTypes.UserInfo{}
		}
	}
}

func SignUp() (status bool, token dataTypes.UserInfo) {
	LOG.Print("SignUp Called")
	fmt.Println("Please Enter your details below as per prompted")

userInput:
	user := dataTypes.UserInfo{}
	fmt.Println("Enter your name")
	fmt.Scan(&user.Name)

	fmt.Println("Enter your Age")
	fmt.Scan(&user.Age)

	fmt.Println("Enter your Email")
	fmt.Scan(&user.Email)

	if ok, err := validateUserInput(user); ok {
		fmt.Println("Account Created!")

		AddUser(user)
		return true, user
	} else {
		fmt.Println("Invalid input , pls try again", err)
		goto userInput
	}

}

func validateUserInput(user dataTypes.UserInfo) (valid bool, err string) {
	//validate name
	if len(user.Name) < 3 {
		return false, "Invalid Name"
	}

	if user.Age < 5 {
		return false, "Age is below limit"
	}

	//check email string
	re := regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)

	if re.MatchString(user.Email) == false {
		return false, "Invalid Email"
	}
	return true, ""

}

// multiple users can be added to db

// Database operations
func AddUser(user dataTypes.UserInfo) {
	// this need to be done asynchronously
	LOG.Print("User Added to DB")
	userDb[user.ID] = user

}

func checkUser(id int) (ok bool, user dataTypes.UserInfo) {
	if value, ok := userDb[id]; ok {
		return ok, value
	}
	return false, dataTypes.UserInfo{}
}

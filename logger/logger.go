package logger

import (
	"fmt"
	"log"
	"os"
)

var Log log.Logger

func InitLogger() {
	file, err := os.OpenFile("eventLogs", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)

	if err == nil {
		Log = *log.New(file, "", log.LstdFlags|log.Lshortfile)
	} else {
		fmt.Println(err)
		panic(err)
	}
}

func Print(a ...any) {
	Log.Println(a...)
}

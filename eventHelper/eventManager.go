package eventhelper

import (
	"bufio"
	"fmt"
	"math/rand"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	LOG "github.com/sagar-gupta27/gobooking/logger"
	dataTypes "github.com/sagar-gupta27/gobooking/structs"
)

var eventList = make(dataTypes.EventMap)
var eventAddChan = make(chan *dataTypes.Event)
var eventRemChan = make(chan int)
var eventDBMutex sync.Mutex

func printEventDetails(id int) {

	if ok, event := getEventFromDB(id); ok {
		LOG.Print(event)
	} else {
		LOG.Print("Event Doesn't Exist")
	}
}

func AddEventDB(event *dataTypes.Event) {
	eventDBMutex.Lock()
	eventList[event.ID] = event
	eventDBMutex.Unlock()
}

func EventConsumer() {
	LOG.Print("EventConsumer Fired!")
	for event := range eventAddChan {
		AddEventDB(event)
		LOG.Print("Event with ID:", event.ID, "Duration:", event.Duration, "Added")
	}
}

var MAX_EVENTS int = 20

// forever running goroutine , unless stopped
func EventGenerator(stop <-chan struct{}) {
	//calculate random duration for an event
	//create event
	LOG.Print("Event Generator Fired !")
	activeEvents := 0
	ticker := time.NewTicker(10 * time.Second)

	for {
		select {
		case <-ticker.C:

			if activeEvents >= MAX_EVENTS {
				continue
			}
			min := 1 * time.Second
			max := 3 * time.Minute

			d := time.Duration(rand.Int63n(int64(max-min))) + min
			id := GetID()
			var event = &dataTypes.Event{ID: id, Duration: d, Seats: 10, Timer: time.AfterFunc(d, func() { EventDestructor(id) })}
			eventAddChan <- event
			activeEvents++
		case <-eventRemChan:
			activeEvents--
		case <-stop:
		}
	}
}

func EventDestructor(id int) {
	LOG.Print("EventDestructor Called")
	eventRemChan <- id
}

func RemoveEventDB(id int) {
	eventDBMutex.Lock()
	delete(eventList, id)
	eventDBMutex.Unlock()

}
func EventRemover() {
	//remove the completed/cancelled events from global event list
	for id := range eventRemChan {
		RemoveEventDB(id)
		LOG.Print("Event ID", id, "Removed")
	}
}

func EventDisplayer() {
	//show list of all events , currently running , ready to host in future
	LOG.Print("EventDisplayer called")
	fmt.Printf("\n######Available Events Are####\n")
	for _, event := range eventList {
		fmt.Printf("Event ID:%v , Duration %dm\n", event.ID, (event.Duration / time.Minute))
	}
	LOG.Print("EventDisplayer End")
	fmt.Printf("\n##############################\n")
}

func RegisterForEvent(user dataTypes.UserInfo) {

	EventDisplayer()
	fmt.Println("Enter ID  the event you want to register for")
	var id, tickets int
	fmt.Scan(&id)
	fmt.Println("Enter Number of Tickets")
	fmt.Scan(&tickets)
	if ok, err := bookEvent(id, tickets); ok {
		fmt.Println("Congratulations Registration Succesful!")
	} else {
		fmt.Println("Error Ocurred", err)
	}
}

var dbMutex sync.Mutex

func getEventFromDB(id int) (ok bool, e *dataTypes.Event) {
	LOG.Print("getEventFromDB called with id: ", id)
	event, status := eventList[id]
	LOG.Print("getEventFromDB", event, status)
	return status, event
}

func bookEvent(id int, tickets int) (status bool, err string) {
	status = false
	err = ""
	if ok, event := getEventFromDB(id); ok {
		LOG.Print("bookEvent ", ok)
		status, err = event.BookTickets(tickets)
	} else {
		return ok, "Event Not Found!"
	}

	LOG.Print("bookEvent ", status, err)
	return status, err
}

func cancelEvent(id int, tickets int) {
	if ok, event := getEventFromDB(id); ok {
		event.CancelTickets(tickets)
	}
}

func CancelRegistration(user dataTypes.UserInfo) {
	fmt.Println("You arr currently Registered for these events")

	for _, booking := range user.EventMap {
		printEventDetails(booking.EventId)
		LOG.Print(booking.Tickets)
	}

	LOG.Print("\nEnter Id of Events")

	scanner := bufio.NewScanner(os.Stdin)

	scanner.Scan()
	line := scanner.Text()

	parts := strings.Fields(line)

	var ids []int

	for _, p := range parts {
		id, err := strconv.Atoi(p)
		if err != nil {
			continue
		}
		ids = append(ids, id)
	}

	for _, booking := range user.EventMap {
		cancelEvent(booking.EventId, booking.Tickets)
	}
}

package dataTypes

import (
	"sync"
	"time"
)

type UserInfo struct {
	ID       int
	Name     string
	Age      int
	Email    string
	EventMap []Booking
}

type Booking struct {
	EventId int
	Tickets int
}
type Event struct {
	ID        int
	Name      string
	Venue     string
	Seats     int
	Date      string
	Location  string
	mutex     sync.Mutex
	Attendees map[int]UserInfo
	Duration  time.Duration
	Timer     *time.Timer
}

type EventMap map[int]*Event

func (user *UserInfo) addEvent(id int, tickets int) {
	user.EventMap = append(user.EventMap, Booking{EventId: id, Tickets: tickets})
}
func (event *Event) getAvailableTickets() (tickets int) {
	return event.Seats
}

func (event *Event) BookTickets(num int) (status bool, err string) {
	event.mutex.Lock()
	if tickets := event.getAvailableTickets(); tickets >= num {
		event.Seats = event.Seats - num
		event.mutex.Unlock()
		return true, ""
	} else {
		event.mutex.Unlock()
		return false, "Not Enough Seats Available"
	}
}

func (event *Event) CancelTickets(num int) (satatus bool, err string) {
	event.mutex.Lock()
	event.Seats = event.Seats + num
	event.mutex.Unlock()

	return true, ""
}

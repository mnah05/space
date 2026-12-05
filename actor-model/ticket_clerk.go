package main

import (
	"fmt"
	"sync"
)

// Note 1: Each BookingRequest is a message: the customer name plus a private
// reply channel the clerk uses to answer that specific customer.
type BookingRequest struct {
	name  string
	reply chan string
}

// Note 2: The clerk is an actor. It owns bookedBy, and since only this
// goroutine touches it, no mutex is needed. The receive-only channel type
// (<-chan) documents that the clerk never writes to inbox.
func ticketClerk(inbox <-chan BookingRequest) {
	bookedBy := ""

	// Note 3: Ranging over a channel handles requests one at a time until the
	// channel is closed, which serializes access to bookedBy.
	for req := range inbox {
		if bookedBy == "" {
			bookedBy = req.name
			// Note 4: Sending on req.reply returns the answer to the customer
			// waiting on their own channel: a request/response pair.
			req.reply <- "A7 is booked by you"
		} else {
			req.reply <- "A7 is booked by " + bookedBy
		}
	}
}

func main() {
	// Note 5: The buffer lets both customers queue a request without blocking.
	// "go" then starts the clerk concurrently with main.
	in := make(chan BookingRequest, 2)
	go ticketClerk(in)

	// Note 6: The WaitGroup tracks outstanding customers: Add up front, Done
	// via defer, and Wait blocks until the counter reaches zero.
	var Customers sync.WaitGroup
	askForSeat := func(name string) {
		defer Customers.Done()
		reply := make(chan string) // unbuffered: send and receive rendezvous
		in <- BookingRequest{name: name, reply: reply}
		fmt.Println(name, "heard:", <-reply)
	}

	// Note 7: The two goroutines race to reach the clerk, so the winner is
	// nondeterministic. Wait ensures both replies are read before close ends
	// the clerk's range loop.
	Customers.Add(2)
	go askForSeat("someone")
	go askForSeat("sometwo")
	Customers.Wait()
	close(in)
}

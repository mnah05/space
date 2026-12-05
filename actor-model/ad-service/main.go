package main

import (
	"log"
	"time"

	"github.com/anthdm/hollywood/actor"
)

func main() {
	e, err := actor.NewEngine(actor.NewEngineConfig())
	if err != nil {
		log.Fatal(err)
	}

	adServerPID := e.Spawn(newAdServer(), "adserver", actor.WithID("us-east"))

	// 1. Register 3 advertiser campaigns as children of AdServer
	e.Send(adServerPID, RegisterAD{advertiser: "nike", budget: 3.00, maxBid: 2.00, buggy: false})
	e.Send(adServerPID, RegisterAD{advertiser: "spotify", budget: 5.00, maxBid: 1.50, buggy: false})
	e.Send(adServerPID, RegisterAD{advertiser: "broken-ad", budget: 10.00, maxBid: 3.00, buggy: true})
	time.Sleep(100 * time.Millisecond)

	// 2. Two webpage ad slots arrive back-to-back
	e.Send(adServerPID, AdSlotReq{slotID: "slot-1", topic: "sports"})
	time.Sleep(200 * time.Millisecond)

	e.Send(adServerPID, AdSlotReq{slotID: "slot-2", topic: "music"})
	time.Sleep(time.Second)
}

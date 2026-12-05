package main

import (
	"fmt"

	"github.com/anthdm/hollywood/actor"
)

type AdServer struct {
	campaigns map[string]*actor.PID
	claimed   map[string]bool // tracks if a slot is already sold
}

func (s *AdServer) Receive(c *actor.Context) {
	switch msg := c.Message().(type) {
	case actor.Started:
		fmt.Println("[AdServer] ready for real-time auctions")

	case RegisterAD:
		pid := c.SpawnChild(
			newCampaign(msg.advertiser, msg.budget, msg.maxBid, msg.buggy),
			"campaign",
			actor.WithID(msg.advertiser),
		)
		s.campaigns[msg.advertiser] = pid

	case AdSlotReq:
		fmt.Printf("\n[AdServer] new ad slot %q (%s) -> requesting bids\n", msg.slotID, msg.topic)
		// Fan out to all child campaigns concurrently in memory
		for _, pid := range s.campaigns {
			c.Send(pid, msg)
		}

	case Bid:
		// Award the slot to the first valid bid above $1.00
		if !s.claimed[msg.slotID] && msg.amount >= 1.00 {
			s.claimed[msg.slotID] = true
			fmt.Printf("[AdServer] sold %q to %s for $%.2f\n", msg.slotID, msg.advertiser, msg.amount)
			// Notify the winning child campaign to deduct its budget
			c.Send(s.campaigns[msg.advertiser], BidWon{amount: msg.amount})
		}
	}
}

func newAdServer() actor.Producer {
	return func() actor.Receiver {
		return &AdServer{
			campaigns: make(map[string]*actor.PID),
			claimed:   make(map[string]bool),
		}
	}
}

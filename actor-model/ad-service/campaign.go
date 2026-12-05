package main

import (
	"fmt"

	"github.com/anthdm/hollywood/actor"
)

type RegisterAD struct {
	advertiser string
	budget     float64
	maxBid     float64
	buggy      bool
}

type AdSlotReq struct {
	slotID string
	topic  string
}

type Bid struct {
	slotID     string
	advertiser string
	amount     float64
}

type BidWon struct {
	amount float64
}

type Campaign struct {
	advertiser string
	budget     float64
	maxBid     float64
	buggy      bool
}

func (camp *Campaign) Receive(c *actor.Context) {
	switch msg := c.Message().(type) {
	case actor.Started:
		fmt.Printf("  [Campaign:%s] active (budget: $%.2f)\n", camp.advertiser, camp.budget)
	case AdSlotReq:
		if camp.buggy {
			panic("corrupt bidding model")
		}
		if camp.budget >= camp.maxBid {
			fmt.Printf("  [Campaign:%s] bidding $%.2f for slot %s\n", camp.advertiser, camp.maxBid, msg.slotID)
			c.Send(c.Parent(), Bid{
				slotID:     msg.slotID,
				advertiser: camp.advertiser,
				amount:     camp.maxBid,
			})
		} else {
			fmt.Printf("  [Campaign:%s] out of budget, skipping slot %s\n", camp.advertiser, msg.slotID)
		}
	case BidWon:
		camp.budget -= msg.amount
		fmt.Printf("  [Campaign:%s] WON! Remaining budget: $%.2f\n", camp.advertiser, camp.budget)
	}
}

func newCampaign(advertiser string, budget, maxBid float64, buggy bool) actor.Producer {
	return func() actor.Receiver {
		return &Campaign{
			advertiser: advertiser,
			budget:     budget,
			maxBid:     maxBid,
			buggy:      buggy,
		}
	}
}

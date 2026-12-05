package main

import (
	"fmt"
	"log"
	"time"

	"github.com/anthdm/hollywood/actor"
)

type TakeDamage struct {
	amt int
}

type Player struct {
	hp int
}

func newPlayer(hp int) actor.Producer {
	return func() actor.Receiver {
		return &Player{
			hp: hp,
		}
	}
}

func (p *Player) Receive(c *actor.Context) {
	switch msg := c.Message().(type) {
	case actor.Started:
		fmt.Println("player actor is started - read state from DB")
	case actor.Stopped:
		fmt.Println("player actor is stopped - save state to DB")
	case TakeDamage:
		fmt.Println("player is taking damage:", msg.amt)
	}
}

func main() {
	e, err := actor.NewEngine(actor.NewEngineConfig())
	if err != nil {
		log.Fatal(err)
	}

	pid := e.Spawn(newPlayer(100), "player", actor.WithID("my_user_id_69"))
	fmt.Println("process id:", pid)

	msg := TakeDamage{amt: 999}
	for range 100 {
		e.Send(pid, msg)
	}

	time.Sleep(time.Second * 2)
}

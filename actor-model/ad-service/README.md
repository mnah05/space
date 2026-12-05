# ad-service: request flow

This example runs a tiny real-time ad auction with Hollywood actors. Three files:

| file | role |
| --- | --- |
| `main.go` | Creates the engine, spawns the `AdServer`, sends `RegisterAD` and `AdSlotReq` messages |
| `adserver.go` | `AdServer` actor: owns campaigns, fans out ad-slot requests, awards slots on `Bid` |
| `campaign.go` | `Campaign` actor: replies to ad-slot requests with a `Bid`, deducts budget on `BidWon`; also defines all message structs |

## Actor topology

```
main goroutine
    |
    | RegisterAD x3, then AdSlotReq x2
    v
AdServer  (pid: adserver/us-east)
    |
    +-- Campaign "nike"       (pid: adserver/us-east/campaign/nike)
    +-- Campaign "spotify"    (pid: adserver/us-east/campaign/spotify)
    +-- Campaign "broken-ad"  (pid: adserver/us-east/campaign/broken-ad)
```

Campaigns are spawned by the `AdServer` in the `RegisterAD` case, so the AdServer is their **parent**. That is why `c.Parent()` inside a campaign resolves to the AdServer.

## Messages

All defined in `campaign.go`:

| message | sent by | received by | meaning |
| --- | --- | --- | --- |
| `actor.Started` | engine | every actor | actor is running; sent once at spawn and again after every restart |
| `RegisterAD` | `main` | `AdServer` | create a campaign actor |
| `AdSlotReq` | `main` -> `AdServer` -> every campaign | `AdServer`, `Campaign` | an ad slot is available; bid on it |
| `Bid` | `Campaign` | `AdServer` (via `c.Parent()`) | campaign offers `maxBid` for a slot |
| `BidWon` | `AdServer` | winning `Campaign` | deduct `amount` from the campaign budget |

## Flow 1: startup (`main.go:11-22`)

1. `actor.NewEngine(...)` creates the engine (`main.go:11`).
2. `e.Spawn(newAdServer(), "adserver", actor.WithID("us-east"))` (`main.go:16`) starts the AdServer. Hollywood spawns synchronously, so before `Spawn` returns the AdServer receives `actor.Started` and prints:
   ```
   [AdServer] ready for real-time auctions
   ```
3. `e.Send(adServerPID, RegisterAD{...})` is called three times (`main.go:19-21`): nike ($3.00 budget, $2.00 max bid), spotify ($5.00, $1.50), broken-ad ($10.00, $3.00, `buggy: true`).
4. `time.Sleep(100 * time.Millisecond)` (`main.go:22`) gives the engine time to deliver and process all registrations.

`e.Send` is asynchronous: main only drops the message into the AdServer mailbox. The AdServer processes them one at a time, in order.

## Flow 2: `AdServer.Receive` cases (`adserver.go:14-42`)

### `case actor.Started` (`adserver.go:16-17`)

Triggered once by the engine when the actor starts (and again after a crash/restart). Prints the "ready" banner. No state change.

### `case RegisterAD` (`adserver.go:19-24`)

Triggered by each of the three `RegisterAD` messages from `main.go:19-21`. One at a time, in the order main sent them:

1. `c.SpawnChild(newCampaign(...), "campaign", actor.WithID(msg.advertiser))` creates a child Campaign actor. The producer copies `budget`, `maxBid`, and `buggy` into the new struct.
2. The child starts immediately, gets `actor.Started`, and prints `[Campaign:<name>] active (budget: $<budget>)`.
3. The returned PID is stored in `s.campaigns[msg.advertiser]`.

Because spawn is synchronous, the campaign "active" lines appear interleaved between the registrations. The resulting state is:

| key in `s.campaigns` | budget | maxBid | buggy |
| --- | --- | --- | --- |
| `nike` | 3.00 | 2.00 | false |
| `spotify` | 5.00 | 1.50 | false |
| `broken-ad` | 10.00 | 3.00 | true |

### `case AdSlotReq` (`adserver.go:30-33`)

Triggered by `main.go:25` (`slot-1`, topic `sports`) and `main.go:28` (`slot-2`, topic `music`).

1. Prints `[AdServer] new ad slot "<slotID>" (<topic>) -> requesting bids`.
2. Iterates `s.campaigns` and calls `c.Send(pid, msg)` for every campaign, fanning the same request out to all of them.

Two details matter here:

- `c.Send` is asynchronous, so the AdServer does not wait for bids. It finishes the message and waits for `Bid` messages to arrive in its own mailbox.
- Go map iteration order is randomized, so the order in which campaigns receive the slot is not fixed. It does not change the outcome, because each campaign replies independently.

### `case Bid` (`adserver.go:34-41`)

Triggered once for **every** `Bid` message that arrives from any campaign (sent at `campaign.go:48-52`). Bids are delivered to the AdServer because the campaign uses `c.Parent()`.

Handler logic:

1. Check `!s.claimed[msg.slotID] && msg.amount >= 1.00`.
2. If both hold:
   - mark `s.claimed[msg.slotID] = true` (permanent for the server's lifetime),
   - print `[AdServer] sold "<slotID>" to <advertiser> for $<amount>`,
   - send `BidWon{amount: msg.amount}` back to the winning campaign's PID.
3. Otherwise the bid is silently ignored. Note that rejected bids still enter this `case`; the `if` is what discards them.

There is no "highest bid wins" logic. Every campaign bids its fixed `maxBid`, and the winner is simply **the first valid bid to reach the mailbox**. For `slot-1` the race is between nike ($2.00) and spotify ($1.50); either can win depending on scheduling. The loser's bid then hits the `claimed` guard and is dropped.

`c.Send(s.campaigns[msg.advertiser], ...)` is a no-op if that PID is nil or no longer registered in the engine (Hollywood broadcasts a DeadLetter event instead of panicking).

## Flow 3: `Campaign.Receive` cases (`campaign.go:38-60`)

### `case actor.Started` (`campaign.go:40-41`)

Triggered when the campaign is spawned by `RegisterAD`, and again on every restart. Prints `[Campaign:<name>] active (budget: $<budget>)`.

### `case AdSlotReq` (`campaign.go:42-55`)

Triggered when the AdServer fans out a slot. Three possible paths:

1. **Buggy campaign** (`campaign.go:43-45`): `campaign.buggy == true` -> `panic("corrupt bidding model")`. The bid is never sent. See "Restart behavior" below.
2. **In budget** (`campaign.go:46-52`): `camp.budget >= camp.maxBid` -> prints `[Campaign:<name>] bidding $<maxBid> for slot <slotID>` and sends `Bid{slotID, advertiser, amount: camp.maxBid}` to `c.Parent()` (the AdServer).
3. **Out of budget** (`campaign.go:53-55`): prints `[Campaign:<name>] out of budget, skipping slot <slotID>` and sends nothing.

The check is `budget >= maxBid`, not an affordability check against the actual winning price. A campaign bids as long as its remaining budget covers its own max bid. Budget is only decremented in `BidWon`, so losing bids cost nothing.

### `case BidWon` (`campaign.go:56-58`)

Triggered only for the campaign that won (the AdServer sends `BidWon` to `s.campaigns[msg.advertiser]`):

1. `camp.budget -= msg.amount`
2. prints `[Campaign:<name>] WON! Remaining budget: $<budget>`

## End-to-end timeline

Approximate times for the three sleeps in `main.go`:

| time | event |
| --- | --- |
| ~0 ms | AdServer starts, prints ready |
| ~0 ms | `RegisterAD` x3 processed; three Campaigns start and print active |
| ~100 ms | `AdSlotReq{slot-1, sports}` sent |
| ~100 ms | AdServer prints the slot line and fans out to nike, spotify, broken-ad |
| ~100 ms | nike and spotify print their bid lines and send `Bid`; broken-ad panics |
| ~100 ms | AdServer receives the first bid, marks `slot-1` claimed, prints "sold", sends `BidWon` |
| ~100 ms | Winning campaign prints "WON" and subtracts the amount; the other bid is ignored |
| ~300 ms | `AdSlotReq{slot-2, music}` sent |
| ~300 ms | AdServer fans out; broken-ad is in its restart cycle, so slot-2 queues in its mailbox |
| ~300 ms | nike is out of budget (if it won slot-1, budget is $1.00 < $2.00) and skips; spotify bids $1.50 |
| ~300 ms | AdServer sells `slot-2` to spotify, spotify prints remaining budget $3.50 |
| ~1300 ms | `main` returns; the process exits, which also ends broken-ad's restart loop |

## Example output

From an actual run (bid order can vary between runs):

```
[AdServer] ready for real-time auctions
  [Campaign:nike] active (budget: $3.00)
  [Campaign:spotify] active (budget: $5.00)
  [Campaign:broken-ad] active (budget: $10.00)

[AdServer] new ad slot "slot-1" (sports) -> requesting bids
  [Campaign:nike] bidding $2.00 for slot slot-1
[AdServer] sold "slot-1" to nike for $2.00
  [Campaign:spotify] bidding $1.50 for slot slot-1
  [Campaign:nike] WON! Remaining budget: $1.00
2026/12/05 23:47:51 ERROR Actor crashed and restarted pid=adserver/us-east/campaign/broken-ad ... restarts=1

[AdServer] new ad slot "slot-2" (music) -> requesting bids
  [Campaign:spotify] bidding $1.50 for slot slot-2
[AdServer] sold "slot-2" to spotify for $1.50
  [Campaign:spotify] WON! Remaining budget: $3.50
  [Campaign:nike] out of budget, skipping slot slot-2
  [Campaign:broken-ad] active (budget: $10.00)
2026/12/05 23:47:52 ERROR Actor crashed and restarted pid=adserver/us-east/campaign/broken-ad ... restarts=2
  [Campaign:broken-ad] active (budget: $10.00)
```

If spotify wins `slot-1` instead:

- spotify budget becomes $3.50 and still bids on `slot-2`, winning it too (remaining $2.00),
- nike still skips `slot-2` because its $3.00 budget is never spent.

Either way, `slot-2` always goes to spotify.

## Restart behavior of `broken-ad`

Hollywood does not kill an actor on the first panic. Default options (`github.com/anthdm/hollywood/actor/opts.go`) are `MaxRestarts = 3` and `RestartDelay = 500ms`:

1. `panic` in `Campaign.Receive` at `campaign.go:44` is recovered by the actor's inbox (`process.go`), which logs `Actor crashed and restarted` via `slog`.
2. The unprocessed `AdSlotReq` is saved in a message buffer and replayed after the restart.
3. The producer (`newCampaign`) runs again, creating a **fresh** `Campaign` with `buggy: true` and the original `budget: 10.00`. That is why the "active" line repeats with $10.00 and why the replayed request panics again.
4. After 3 restarts the actor is stopped and removed from the registry. Any further sends to its PID become DeadLetter events.

Because `main` only sleeps about 1.3 s in total and each restart costs 500 ms, the program usually exits before `broken-ad` exhausts all restarts. `main` never poisons or shuts down the actors explicitly; the engine dies with the process.

## Things to notice

- **First valid bid wins, not the highest.** `Bid.amount` is always the campaign's fixed `maxBid`, so the "auction" is really a race to get a message into the AdServer mailbox first.
- **A slot is sold at most once, forever.** `s.claimed` is never reset, so a repeated `AdSlotReq` for `slot-1` produces no sale.
- **Bids below $1.00 are ignored** by the hardcoded floor `msg.amount >= 1.00` in `adserver.go:35`. Every campaign here bids above it.
- **Only the winner pays.** Budget is deducted in `BidWon`, never when a bid is placed.
- **`broken-ad` still receives every fan-out** while it remains in `s.campaigns`; the AdServer never removes PIDs of crashed campaigns.
- **Fan-out order is random** because it iterates a Go map. Bid winner order is also scheduler-dependent, so stdout ordering varies between runs.
- **Main never blocks on the engine.** All sends are fire-and-forget; the sleeps are the only synchronization.

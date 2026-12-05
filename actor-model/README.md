# actor-model

A small Go example of the actor model: a ticket clerk goroutine owns the
booking state and customers talk to it through channels.

## Usage

```sh
make run     # run the program
make build   # build ./actor-model
make check   # format check, vet, and test
make help    # list targets
```

Run the program a few times: the first customer to reach the clerk is
nondeterministic, so who books seat A7 can change.

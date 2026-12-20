# Transfer Fare

Simulate how a fixed transfer window and a daily cap change transit costs.

**Go 1.22+** · Standard library · Stateful pricing

## Run it

```sh
go run . < example.json
go test ./...
```

The example covers a transfer followed by the daily cap. To try your own data, send one JSON object to standard input.

```json
{"rides":[[0,20],[20,15],[70,25]],"window":60,"discount":10,"cap":40}
```

The result is written to standard output.

```json
[20,5,15]
```

## How it works

Each pair is the boarding minute and base fare in integer units. The first boarding opens a fixed transfer window. Rides inside that window receive a discount down to zero. Discounted rides do not extend it. Apply a daily cap after discounts. All rules are fictional.

Read [the implementation](fare.go) and [the test cases](fare_test.go) together. The tests also cover a free transfer and an invalid boarding time. Invalid input produces a message on standard error and a nonzero exit status.

## Try extending it

Support distinct discounts per transit operator.

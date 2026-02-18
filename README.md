# Stock Price Moving Average Tracker

A Go implementation of a sliding-window moving average calculator for stock prices, using a **circular buffer** for O(1) time and O(n) space complexity.

## Overview

`StockPriceTracker` maintains a fixed-size window of the most recent prices. Each call to `Update` evicts the oldest price and adds the new one, keeping an internal running sum so that the average can be computed in constant time without iterating over the window.

## Project Structure

```
.
├── main.go          # Entry point / usage example
├── tracker.go       # StockPriceTracker struct and methods
├── tracker_test.go  # Unit tests
└── README.md
```

## Usage

```go
tracker, err := NewStockPriceTracker(3)
if err != nil {
    log.Fatal(err)
}

tracker.Update(100)
tracker.Update(200)
tracker.Update(300)

avg, err := tracker.MovingAverage()
if err != nil {
    log.Fatal(err)
}
fmt.Printf("Moving average: %.2f\n", avg) // Moving average: 200.00
```

## API

### `NewStockPriceTracker(windowSize int) (*StockPriceTracker, error)`

Creates a new tracker with the given sliding-window size. Returns `ErrInvalidWindowSize` if `windowSize <= 0`.

### `(*StockPriceTracker) Update(price float64)`

Adds a price to the tracker. Once the window is full, the oldest price is automatically evicted.

### `(*StockPriceTracker) MovingAverage() (float64, error)`

Returns the average of the prices currently in the window. Returns `ErrNoData` if no price has been recorded yet.

## Running

```bash
go run .
```

## Testing

```bash
go test ./...
```

To see verbose output:

```bash
go test -v ./...
```

## Complexity

| Operation       | Time | Space |
|-----------------|------|-------|
| `Update`        | O(1) | O(n)  |
| `MovingAverage` | O(1) | O(1)  |

where `n` is the window size.

package main

import "errors"

var (
	ErrInvalidWindowSize = errors.New("window size must be greater than zero")
	ErrNoData            = errors.New("no price data available")
)

// StockPriceTracker maintains a sliding window of stock prices and computes
// the moving average in O(1) time per update using a circular buffer.
type StockPriceTracker struct {
	prices     []float64
	windowSize int
	head       int
	count      int
	sum        float64
}

func NewStockPriceTracker(windowSize int) (*StockPriceTracker, error) {
	if windowSize <= 0 {
		return nil, ErrInvalidWindowSize
	}
	return &StockPriceTracker{
		prices:     make([]float64, windowSize),
		windowSize: windowSize,
	}, nil
}

// Update adds a new price to the tracker. Once the window is full, the oldest is removed
func (tracker *StockPriceTracker) Update(price float64) {
	if tracker.count == tracker.windowSize {
		tracker.sum -= tracker.prices[tracker.head]
	} else {
		tracker.count++
	}
	tracker.prices[tracker.head] = price
	tracker.sum += price
	tracker.head = (tracker.head + 1) % tracker.windowSize
}

// MovingAverage returns the average of the prices within the current window.
func (tracker *StockPriceTracker) MovingAverage() (float64, error) {
	if tracker.count == 0 {
		return 0, ErrNoData
	}
	return tracker.sum / float64(tracker.count), nil
}

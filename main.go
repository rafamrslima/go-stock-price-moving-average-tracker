package main

import (
	"fmt"
	"log"
)

func main() {
	tracker, err := NewStockPriceTracker(3)
	if err != nil {
		log.Fatal(err)
	}

	prices := []float64{100, 200, 300, 400, 100}
	for _, price := range prices {
		tracker.Update(price)
	}

	avg, err := tracker.MovingAverage()
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Moving average (last %d prices): %.2f\n", tracker.windowSize, avg)
}

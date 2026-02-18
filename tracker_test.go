package main

import (
	"errors"
	"testing"
)

func TestNewStockPriceTracker(t *testing.T) {
	tests := []struct {
		name       string
		windowSize int
		wantErr    error
	}{
		{"valid size", 5, nil},
		{"size of one", 1, nil},
		{"zero size", 0, ErrInvalidWindowSize},
		{"negative size", -3, ErrInvalidWindowSize},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tracker, err := NewStockPriceTracker(tt.windowSize)
			if !errors.Is(err, tt.wantErr) {
				t.Errorf("NewStockPriceTracker(%d) error = %v, want %v", tt.windowSize, err, tt.wantErr)
			}
			if tt.wantErr == nil && tracker == nil {
				t.Error("expected non-nil tracker")
			}
		})
	}
}

func TestMovingAverage(t *testing.T) {
	tests := []struct {
		name        string
		windowSize  int
		prices      []float64
		wantAverage float64
		wantErr     error
	}{
		{
			name:       "no data returns error",
			windowSize: 3,
			prices:     nil,
			wantErr:    ErrNoData,
		},
		{
			name:        "partial window averages recorded prices",
			windowSize:  3,
			prices:      []float64{100, 200},
			wantAverage: 150,
		},
		{
			name:        "exactly full window",
			windowSize:  3,
			prices:      []float64{100, 200, 300},
			wantAverage: 200,
		},
		{
			name:        "sliding window evicts oldest price",
			windowSize:  3,
			prices:      []float64{100, 200, 300, 400, 100},
			wantAverage: (300 + 400 + 100) / 3.0,
		},
		{
			name:        "window size one always returns last price",
			windowSize:  1,
			prices:      []float64{100, 200, 300},
			wantAverage: 300,
		},
		{
			name:        "all equal prices",
			windowSize:  4,
			prices:      []float64{50, 50, 50, 50, 50},
			wantAverage: 50,
		},
		{
			name:        "single price equals itself",
			windowSize:  5,
			prices:      []float64{42},
			wantAverage: 42,
		},
		{
			name:        "many updates keep sum consistent",
			windowSize:  3,
			prices:      []float64{10, 20, 30, 40, 50, 60},
			wantAverage: (40 + 50 + 60) / 3.0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tracker, err := NewStockPriceTracker(tt.windowSize)
			if err != nil {
				t.Fatalf("NewStockPriceTracker(%d) unexpected error: %v", tt.windowSize, err)
			}

			for _, p := range tt.prices {
				tracker.Update(p)
			}

			avg, err := tracker.MovingAverage()
			if !errors.Is(err, tt.wantErr) {
				t.Errorf("MovingAverage() error = %v, want %v", err, tt.wantErr)
			}
			if tt.wantErr == nil && avg != tt.wantAverage {
				t.Errorf("MovingAverage() = %.4f, want %.4f", avg, tt.wantAverage)
			}
		})
	}
}

func TestUpdate_SumRemainsAccurate(t *testing.T) {
	// Verifies that the running sum stays accurate over a full rotation of the circular buffer.
	tracker, err := NewStockPriceTracker(3)
	if err != nil {
		t.Fatal(err)
	}

	steps := []struct {
		price   float64
		wantAvg float64
	}{
		{10, 10},
		{20, 15},
		{30, 20},
		{40, 30},  // window: [20, 30, 40]
		{50, 40},  // window: [30, 40, 50]
		{60, 50},  // window: [40, 50, 60]
	}

	for _, s := range steps {
		tracker.Update(s.price)
		avg, err := tracker.MovingAverage()
		if err != nil {
			t.Fatalf("MovingAverage() unexpected error: %v", err)
		}
		if avg != s.wantAvg {
			t.Errorf("after Update(%.0f): MovingAverage() = %.4f, want %.4f", s.price, avg, s.wantAvg)
		}
	}
}

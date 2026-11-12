package payout_test

import (
	"math"
	"testing"

	"github.com/SoWieMarkus/narfy-market/pkg/payout"
)

func sum(values []int64) int64 {
	total := int64(0)
	for _, v := range values {
		total += v
	}
	return total
}

func TestDistribute(t *testing.T) {
	tests := []struct {
		name    string
		pot     int64
		weights []float64
		want    []int64
	}{
		{name: "single winner takes all", pot: 300, weights: []float64{100, 0, 0}, want: []int64{300, 0, 0}},
		{name: "proportional split", pot: 1000, weights: []float64{100, 300}, want: []int64{250, 750}},
		{name: "remainder goes to largest fraction", pot: 10, weights: []float64{1, 1, 1}, want: []int64{4, 3, 3}},
		{name: "fractional weights", pot: 100, weights: []float64{0.5, 0.25, 0.25}, want: []int64{50, 25, 25}},
		{name: "all zero means nobody wins", pot: 100, weights: []float64{0, 0}, want: nil},
		{name: "empty pot", pot: 0, weights: []float64{1}, want: nil},
		{name: "no participants", pot: 100, weights: nil, want: nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := payout.Distribute(tt.pot, tt.weights)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if len(got) != len(tt.want) {
				t.Fatalf("got %v, want %v", got, tt.want)
			}
			for i := range got {
				if got[i] != tt.want[i] {
					t.Fatalf("got %v, want %v", got, tt.want)
				}
			}
		})
	}
}

func TestDistributeNeverLosesCoins(t *testing.T) {
	weights := []float64{0.1, 1e-9, 3.3333, 7, 0, 42.42, math.SmallestNonzeroFloat64}
	for pot := int64(1); pot < 5000; pot += 97 {
		got, err := payout.Distribute(pot, weights)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if sum(got) != pot {
			t.Fatalf("pot %d: distributed %d", pot, sum(got))
		}
	}
}

func TestDistributeRejectsInvalidWeights(t *testing.T) {
	for _, w := range []float64{-1, math.NaN(), math.Inf(1)} {
		if _, err := payout.Distribute(10, []float64{1, w}); err == nil {
			t.Fatalf("expected error for weight %v", w)
		}
	}
}

func TestProximityScore(t *testing.T) {
	tests := []struct {
		guess, actual, halfLife, want float64
	}{
		{guess: 100, actual: 100, halfLife: 10, want: 1},
		{guess: 110, actual: 100, halfLife: 10, want: 0.5},
		{guess: 80, actual: 100, halfLife: 10, want: 0.25},
		{guess: 1, actual: 2, halfLife: 0, want: 0},
	}
	for _, tt := range tests {
		got := payout.ProximityScore(tt.guess, tt.actual, tt.halfLife)
		if math.Abs(got-tt.want) > 1e-12 {
			t.Errorf("ProximityScore(%v, %v, %v) = %v, want %v", tt.guess, tt.actual, tt.halfLife, got, tt.want)
		}
	}
}

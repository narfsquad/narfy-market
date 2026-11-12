// Package payout splits a pot of indivisible coins between participants.
//
// It is deliberately free of any project specific types so it can be reused
// by anything that needs pari-mutuel style settlement: the sum of all shares
// is always exactly the pot, no coin is ever created or lost to rounding.
package payout

import (
	"errors"
	"math"
	"math/big"
	"sort"
)

// ErrInvalidWeight is returned for negative, NaN or infinite weights.
var ErrInvalidWeight = errors.New("payout: weights must be finite and non-negative")

// Distribute splits pot proportionally to weights using the largest remainder
// method. Every participant first receives the floor of their exact share,
// the leftover coins go to the largest fractional remainders (ties are broken
// by the lower index, so callers control fairness through ordering).
//
// It returns nil without error when all weights are zero, meaning nobody is
// entitled to anything and the caller has to decide (usually: refund).
func Distribute(pot int64, weights []float64) ([]int64, error) {
	total := new(big.Rat)
	exact := make([]*big.Rat, len(weights))
	for i, w := range weights {
		if w < 0 || math.IsNaN(w) || math.IsInf(w, 0) {
			return nil, ErrInvalidWeight
		}
		exact[i] = new(big.Rat).SetFloat64(w)
		total.Add(total, exact[i])
	}
	if total.Sign() == 0 || pot <= 0 {
		return nil, nil
	}

	shares := make([]int64, len(weights))
	remainders := make([]*big.Rat, len(weights))
	potRat := new(big.Rat).SetInt64(pot)
	distributed := int64(0)
	for i, w := range exact {
		share := new(big.Rat).Mul(potRat, w)
		share.Quo(share, total)
		floor := new(big.Int).Quo(share.Num(), share.Denom())
		shares[i] = floor.Int64()
		remainders[i] = share.Sub(share, new(big.Rat).SetInt(floor))
		distributed += shares[i]
	}

	order := make([]int, len(weights))
	for i := range order {
		order[i] = i
	}
	sort.SliceStable(order, func(a, b int) bool {
		return remainders[order[a]].Cmp(remainders[order[b]]) > 0
	})
	for i := int64(0); i < pot-distributed; i++ {
		shares[order[i]]++
	}
	return shares, nil
}

// ProximityScore rates how close a guess is to the actual value on a scale
// from 1 (perfect) towards 0. Every `halfLife` of distance halves the score,
// so a guess that is off by exactly halfLife earns half the weight of a
// perfect guess, off by 2*halfLife a quarter, and so on.
func ProximityScore(guess, actual, halfLife float64) float64 {
	if halfLife <= 0 {
		return 0
	}
	return math.Exp2(-math.Abs(guess-actual) / halfLife)
}

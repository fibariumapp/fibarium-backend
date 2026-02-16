package domain

import (
	"math/rand/v2"
)

type GameSpinList []GameSpinItem

type GameSpinItem struct {
	Title       string
	ID          uint32
	Increase    GameSpinsCount
	Points      Points
	Probability float64
}

func (b GameSpinList) Len() int {
	return len(b)
}

func (b GameSpinList) Swap(i, j int) {
	b[i], b[j] = b[j], b[i]
}

// Less sort by probability DESC
func (b GameSpinList) Less(i, j int) bool {
	return b[i].Probability > b[j].Probability
}

func (b GameSpinList) Total() float64 {
	var total float64
	for i := range b {
		total += b[i].Probability
	}

	return total
}

func (b GameSpinList) Spin() GameSpinItem {
	rnd := rand.Float64() * b.Total()

	var cumulative float64
	for i := range b {
		cumulative += b[i].Probability
		if rnd < cumulative {
			return b[i]
		}
	}

	return b[0]
}

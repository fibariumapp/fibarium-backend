package game_spins //nolint:revive,stylecheck

import (
	_ "embed"
	"fmt"

	jsoniter "github.com/json-iterator/go"
)

var json = jsoniter.ConfigCompatibleWithStandardLibrary

//go:embed spins.json
var data []byte

type GameSpin struct {
	Title       string  `json:"title"`
	Points      int     `json:"points"`
	Increase    int     `json:"increase,omitempty"`
	IsActive    bool    `json:"is_active"`
	Probability float32 `json:"probability"`
}

func GetGameSpins() ([]GameSpin, error) {
	var items []GameSpin

	var total float32
	err := json.Unmarshal(data, &items)
	if err != nil {
		return nil, err
	}

	for i := range items {
		total += items[i].Probability
	}

	if total > 1.0 {
		return nil, fmt.Errorf("total probability for game spins > 1.0! Current %.2f", total)
	}

	if total < 0.95 {
		return nil, fmt.Errorf("total probability for game spins < 0.95! Current %.2f", total)
	}

	return items, nil
}

package domain

import (
	"fmt"
	"time"
)

type (
	BoosterID    uint32
	BoosterType  uint32
	BoosterGroup uint32
)

var (
	BoosterTypeFrensBronze BoosterType = 1
	BoosterTypeFrensSilver BoosterType = 2
	BoosterTypeFrensGold   BoosterType = 3
	BoosterTypeBattery     BoosterType = 4
)

var (
	BoosterGroupUnknown BoosterType = 0
	BoosterGroupFrens   BoosterType = 1
)

type BoosterNFT struct {
	CollectionAddress string `json:"collection"`
	ChainID           uint32 `json:"chain_id"`
}

type Booster struct {
	CreatedAt       time.Time
	UpdatedAt       time.Time
	Name            string
	Data            any
	PropData        []byte
	ID              BoosterID
	Type            BoosterType
	BoosterGroup    BoosterGroup
	PositionGroup   uint32
	WarmupTime      uint32 // in seconds
	LifeTime        uint32 // in seconds
	IsActive        bool
	PriorityInGroup uint32
}

func (b *Booster) GetTimeRange(currentTime time.Time) (*time.Time, *time.Time) {
	var startedAt time.Time
	if b.WarmupTime > 0 {
		startedAt = currentTime.Add(time.Duration(b.WarmupTime) * time.Second)
	}

	var completedAt time.Time
	if b.LifeTime > 0 {
		if startedAt.IsZero() == false {
			completedAt = startedAt.Add(time.Duration(b.LifeTime) * time.Second)
		} else {
			completedAt = currentTime.Add(time.Duration(b.LifeTime) * time.Second)
		}
	}

	var from, to *time.Time
	if startedAt.IsZero() == false {
		from = &startedAt
	}

	if completedAt.IsZero() == false {
		to = &completedAt
	}

	return from, to
}

func (b *Booster) UnmarshalJSON(data []byte) error {
	var err error
	switch b.Type {
	case BoosterTypeFrensBronze,
		BoosterTypeFrensSilver,
		BoosterTypeFrensGold:
		var action BoosterFrensPayload
		err = json.Unmarshal(data, &action)
		b.Data = action
	case BoosterTypeBattery:
		var action BoosterBatteryPayload
		err = json.Unmarshal(data, &action)
		b.Data = action
	default:
		err = fmt.Errorf("unknown booster type %d", b.Type)
	}

	return err
}

type BoosterFrensPayload struct { // NFT
	PointerBoost        uint32 `json:"points_booster"` // +5%, +10% или +15%
	MinWithdrawalUSD    uint32 `json:"min_withdrawal_usd"`
	HasPriorityWithdraw bool   `json:"has_withdrawal_priority"`
}

type BoosterBatteryPayload struct {
	PointerBoost uint32 `json:"points_booster"` // +5%, +10% или +15%
}

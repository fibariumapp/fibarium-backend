package boosters

import (
	_ "embed"

	"fibarium/go-kit/constants"

	jsoniter "github.com/json-iterator/go"
)

var json = jsoniter.ConfigCompatibleWithStandardLibrary

var prod []byte

type propDataOnchain struct {
	Collection            string `json:"collection"`
	Rarity                string `json:"rarity"`
	PointsBooster         uint32 `json:"points_booster"`
	MinWithdrawalUsd      uint32 `json:"min_withdrawal_usd"`
	ChainId               uint32 `json:"chain_id"`
	HasWithdrawalPriority bool   `json:"has_withdrawal_priority"`
}

type Booster struct {
	Name            string              `json:"name"`
	PropData        jsoniter.RawMessage `json:"prop_data"`
	ID              uint32              `json:"-"`
	WarmupTime      uint32              `json:"warmup_time"`
	LifeTime        uint32              `json:"life_time"`
	Type            uint32              `json:"type"`
	BoosterGroup    uint32              `json:"booster_group"`
	PriorityInGroup uint32              `json:"priority_in_group"`
	IsActive        bool                `json:"is_active"`
}

func GetBoosters(environment constants.ServiceEnvironment, frensCollection string) ([]Booster, error) {
	var items []Booster
	var data []byte
	if environment == constants.ServiceEnvironmentProd {
		data = prod
	} else {
		panic("unknown environment")
	}

	err := json.Unmarshal(data, &items)
	if err != nil {
		return nil, err
	}

	for i := range items {
		if items[i].Name == "Fibarium Frens Bronze" ||
			items[i].Name == "Fibarium Frens Silver" ||
			items[i].Name == "Fibarium Frens Gold" {
			var taskValue propDataOnchain
			err = json.Unmarshal(items[i].PropData, &taskValue)
			if err != nil {
				return nil, err
			}
			taskValue.Collection = frensCollection

			items[i].PropData, err = json.Marshal(taskValue)
			if err != nil {
				return nil, err
			}
		}
	}

	return items, nil
}

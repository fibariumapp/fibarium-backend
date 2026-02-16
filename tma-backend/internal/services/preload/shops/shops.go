package shops

import (
	_ "embed"

	"fibarium/go-kit/constants"

	"github.com/google/uuid"
	jsoniter "github.com/json-iterator/go"
)

var json = jsoniter.ConfigCompatibleWithStandardLibrary

//go:embed prod/spinner.json
var prodSpinner []byte

//go:embed dev/spinner.json
var devSpinner []byte

type ShopItem struct {
	Name         string              `json:"name"`
	Description  string              `json:"description"`
	Payload      jsoniter.RawMessage `json:"payload"`
	Price        uint32              `json:"price"`
	Status       uint32              `json:"status"`
	Category     uint32              `json:"category"`
	CurrencyType uint32              `json:"currency_type"`
	CanBeStacked bool                `json:"can_be_stacked"`
	ID           uuid.UUID           `json:"id"`
	CurrencyID   uuid.UUID           `json:"-"`
}

func GetSpinnerShopItemList(environment constants.ServiceEnvironment) ([]ShopItem, error) {
	var data []byte
	if environment == constants.ServiceEnvironmentProd {
		data = prodSpinner
	} else if environment == constants.ServiceEnvironmentDev {
		data = devSpinner
	} else if environment == constants.ServiceEnvironmentLocal {
		data = devSpinner
	} else {
		panic("unknown environment")
	}

	var items []ShopItem
	err := json.Unmarshal(data, &items)
	if err != nil {
		return nil, err
	}

	return items, nil
}

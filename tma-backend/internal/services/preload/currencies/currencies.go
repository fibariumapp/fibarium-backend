package currencies

import (
	_ "embed"

	"github.com/google/uuid"
	"fibarium/go-kit/constants"

	jsoniter "github.com/json-iterator/go"
)

var json = jsoniter.ConfigCompatibleWithStandardLibrary

//go:embed currencies_prod.json
var prod []byte

//go:embed currencies_dev.json
var dev []byte

//go:embed currencies_local.json
var local []byte

type Currency struct {
	Name                 string    `json:"name"`
	Symbol               string    `json:"symbol"`
	Type                 uint32    `json:"type"`
	ChainID              uint32    `json:"chain_id"`
	ID                   uuid.UUID `json:"-"`
	PriceUSD             float64   `json:"price_usd"`
	ActiveForPayments    bool      `json:"active_for_payments"`
	ActiveForWithdrawals bool      `json:"active_for_withdrawals"`
}

func GetCurrencies(environment constants.ServiceEnvironment) ([]Currency, error) {
	var items []Currency
	var data []byte
	if environment == constants.ServiceEnvironmentProd {
		data = prod
	} else if environment == constants.ServiceEnvironmentDev {
		data = dev
	} else if environment == constants.ServiceEnvironmentLocal {
		data = local
	} else {
		panic("unknown environment")
	}

	err := json.Unmarshal(data, &items)
	if err != nil {
		return nil, err
	}

	return items, nil
}

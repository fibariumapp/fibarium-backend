package contracts

import (
	_ "embed"

	"fibarium/go-kit/constants"

	jsoniter "github.com/json-iterator/go"
)

var json = jsoniter.ConfigCompatibleWithStandardLibrary

//go:embed prod.json
var prod []byte

//go:embed dev.json
var dev []byte

//go:embed local.json
var local []byte

type Contract struct {
	Address     string              `json:"address"`
	Name        string              `json:"name"`
	Description string              `json:"description"`
	PropData    jsoniter.RawMessage `json:"prop_data"`
	ChainID     uint32              `json:"chain_id"`
	Status      uint32              `json:"status"`
}

func GetContracts(environment constants.ServiceEnvironment, frensCollection string) ([]Contract, error) {
	var items []Contract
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

	for i := range items {
		if items[i].Name == "Fibarium Frens" {
			items[i].Address = frensCollection
		}
	}

	return items, nil
}

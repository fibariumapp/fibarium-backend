package achievements

import (
	_ "embed"

	"tma-backend/internal/domain"

	"fibarium/go-kit/constants"

	jsoniter "github.com/json-iterator/go"
)

var json = jsoniter.ConfigCompatibleWithStandardLibrary

//go:embed achievements_prod.json
var prod []byte

//go:embed achievements_dev.json
var dev []byte

type Achievement struct {
	Description *string                `json:"description,omitempty"`
	BannerURL   *string                `json:"banner_url"`
	Name        string                 `json:"name"`
	LogoURL     string                 `json:"logo_url"`
	PropData    jsoniter.RawMessage    `json:"prop_data,omitempty"`
	Type        domain.AchievementType `json:"type"`
	Points      domain.Points          `json:"points"`
	IsActive    bool                   `json:"is_active"`
	ID          domain.AchievementID   `json:"-"`
}

func GetAllAchievements(environment constants.ServiceEnvironment) ([]Achievement, error) {
	var items []Achievement

	var data []byte
	if environment == constants.ServiceEnvironmentProd {
		data = prod
	} else if environment == constants.ServiceEnvironmentDev {
		data = dev
	} else if environment == constants.ServiceEnvironmentLocal {
		data = dev
	} else {
		panic("unknown environment")
	}

	err := json.Unmarshal(data, &items)
	if err != nil {
		return nil, err
	}

	return items, nil
}

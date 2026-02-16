package guilds //nolint:revive,stylecheck

import (
	"database/sql/driver"
	_ "embed"
	"errors"

	"tma-backend/internal/domain"
	"tma-backend/pkg/utils"

	"fibarium/go-kit/constants"

	jsoniter "github.com/json-iterator/go"
)

var json = jsoniter.ConfigCompatibleWithStandardLibrary

var propData = []byte("{}")

var prod []byte

type Guild struct {
	Description *string             `json:"description,omitempty"`
	ShortInfo   *string             `json:"short_info,omitempty"`
	Name        string              `json:"name"`
	LogoURL     string              `json:"logo_url"`
	Whitelist   []domain.TelegramID `json:"whitelist"`
	Moderators  []domain.TelegramID `json:"moderators"`
	Blacklist   []domain.TelegramID `json:"blacklist"`
	PropData    jsoniter.RawMessage `json:"prop_data,omitempty"`
	BotAdminID  domain.TelegramID   `json:"bot_admin_id"`
	ChatID      domain.ChatID       `json:"chat_id"`
	Status      domain.GuildStatus  `json:"status"`
	Points      domain.Points       `json:"points"`
	UUID        domain.GuildID      `json:"-"`
	IsProd      bool                `json:"is_prod"`
}

func GetAllGuilds(environment constants.ServiceEnvironment) ([]Guild, error) {
	var guilds []Guild
	var data []byte
	if environment == constants.ServiceEnvironmentProd {
		data = prod
	} else {
		panic("unknown environment")
	}

	err := json.Unmarshal(data, &guilds)
	if err != nil {
		return nil, err
	}

	var filtered []Guild
	for i := range guilds {
		if guilds[i].IsProd == true && environment != constants.ServiceEnvironmentProd {
			continue
		}

		if guilds[i].PropData == nil {
			guilds[i].PropData = propData
		}
		guilds[i].UUID = domain.GuildID(utils.NewID())
		filtered = append(filtered, guilds[i])
	}

	return filtered, nil
}

func (up *Guild) Value() (driver.Value, error) {
	return json.Marshal(up)
}

func (up *Guild) Scan(value interface{}) error {
	b, ok := value.([]byte)
	if !ok {
		return errors.New("type assertion to []byte failed")
	}
	return json.Unmarshal(b, &up)
}

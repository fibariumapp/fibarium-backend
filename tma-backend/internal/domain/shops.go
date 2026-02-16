package domain

import (
	"fmt"
	"time"

	"github.com/google/uuid"
)

type ShopItemID uuid.UUID

type ShopItemCategory uint32

const (
	ShopItemCategoryUnknown ShopItemCategory = 0
	ShopItemCategorySpinner ShopItemCategory = 1
	ShopItemCategoryGuild   ShopItemCategory = 3
)

type ShopItemStatus uint32

const (
	ShopItemStatusUnknown  ShopItemStatus = 0
	ShopItemStatusActive   ShopItemStatus = 1
	ShopItemStatusDisabled ShopItemStatus = 2
)

type ShopItem struct {
	Data           any
	DeadlineAt     *time.Time
	Booster        *Booster
	Name           string
	Description    string
	ImageURL       string
	Payload        []byte
	Currency       Currency
	Price          float64
	Status         ShopItemStatus
	Category       ShopItemCategory
	TotalItems     uint32
	AvailableItems uint32
	ID             ShopItemID
	IsHidden       bool
	CanBeStacked   bool
}

type ShopItemSpinnerPayload struct {
	Count GameSpinsCount `json:"count"`
}

type ShopItemGuildPayload struct {
	GuildID         GuildID `json:"guild_id"`
	IsPremiumAccess bool    `json:"is_premium_access,omitempty"`
}

func (si *ShopItem) UnmarshalJSON(data []byte) error {
	var err error
	switch si.Category {
	case ShopItemCategorySpinner:
		var action ShopItemSpinnerPayload
		err = json.Unmarshal(data, &action)
		si.Data = action
	case ShopItemCategoryGuild:
		var action ShopItemGuildPayload
		err = json.Unmarshal(data, &action)
		si.Data = action
	default:
		err = fmt.Errorf("unknown property type %d", si.Category)
	}

	return err
}

type GetShopItemListRequest struct {
	Category   ShopItemCategory
	CurrencyID uuid.UUID
}

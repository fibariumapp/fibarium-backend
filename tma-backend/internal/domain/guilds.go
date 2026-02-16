package domain

import (
	"database/sql/driver"

	"fibarium/go-kit/pkg/network"
	"fibarium/go-kit/utils"

	"github.com/google/uuid"
	jsoniter "github.com/json-iterator/go"
)

var json = jsoniter.ConfigCompatibleWithStandardLibrary

type (
	GuildAccessStatus uint32
	ChatID            int64
)

var (
	GuildAccessStatusUnspecified GuildAccessStatus = 0
	GuildAccessStatusReady       GuildAccessStatus = 1
	GuildAccessStatusAccepted    GuildAccessStatus = 2
	GuildAccessStatusForbidden   GuildAccessStatus = 3
	GuildAccessStatusBanned      GuildAccessStatus = 4
)

type GuildAccess struct {
	Points         *Points
	ReferralPoints *Points
	TelegramID     TelegramID
	ChatID         ChatID
	Status         GuildAccessStatus
}

type GuildStatus uint32

var (
	GuildStatusUnspecified GuildStatus = 0
	GuildStatusActive      GuildStatus = 1
	GuildStatusDisabled    GuildStatus = 2
)

type GuildID uuid.UUID

type Guild struct {
	InviteLink  *string
	Name        string
	Description string
	ShortInfo   string
	LogoURL     string
	Whitelist   []TelegramID
	Moderators  []TelegramID
	PropData    GuildProperty
	BotAdminID  TelegramID
	ChatID      ChatID
	Status      GuildStatus
	ID          uint32
	ExternalID  GuildID
	Points      Points
}

type GuildForUser struct {
	Description       *string
	ShortInfo         *string
	InviteLink        *string
	LogoURL           *string
	Name              string
	PhotoUsers        []string
	Members           []GuildMember
	ChatID            ChatID
	GuildAccessStatus GuildAccessStatus
	CountUsers        uint32
	ID                GuildID
	Score             float64
	Points            Points
}

type GuildMember struct {
	Username   string
	LogoURL    string
	TelegramID TelegramID
	Points     Points
}

type GetGuildListFilter struct {
	BotAdminID  TelegramID
	ModeratorID TelegramID
	Status      GuildStatus
}

type GetUserGuildsFilter struct {
	Status GuildAccessStatus
}

type UpdateGuildRequest struct {
	InviteLink string
	Creator    []byte
	ChatID     ChatID
}

type GuildOffchain struct {
	Points    Points `json:"points"`
	Referrals uint32 `json:"referrals"` // referrals count for ambassadors
	Position  uint32 `json:"position"`
}

type SocialType string

var SocialTypeTelegram SocialType = "telegram"

type OnchainType string

var (
	OnchainTypeNFT   OnchainType = "nft"
	OnchainTypeToken OnchainType = "token"
)

type GuildOnchain struct {
	Name        string          `json:"name"` // jetton name or NFT collection name
	Address     string          `json:"address"`
	OnchainType OnchainType     `json:"type"`
	Balance     uint64          `json:"balance"`
	ChainID     network.ChainID `json:"chain_id"`
	Position    uint32          `json:"position"`
}

func (onchain *GuildOnchain) IsValid() bool {
	if onchain.OnchainType == OnchainTypeToken {
		return onchain.ChainID > 0 && onchain.Balance > 0 && onchain.Address != ""
	} else if onchain.OnchainType == OnchainTypeNFT {
		return onchain.ChainID > 0 && onchain.Address != ""
	}

	return false
}

type GuildSocial struct {
	Link       string     `json:"link"`
	SocialType SocialType `json:"type"`
	ChatID     ChatID     `json:"chat_id"`
	Position   uint32     `json:"position"`
}

type GuildProperty struct {
	Onchain  []GuildOnchain  `json:"onchain"`
	Socials  []GuildSocial   `json:"socials"`
	Offchain []GuildOffchain `json:"offchain"`
}

func (up *GuildProperty) Value() (driver.Value, error) {
	return json.Marshal(up)
}

func (up *GuildProperty) Scan(value interface{}) error {
	var data []byte
	switch t := value.(type) {
	case string:
		data = utils.String2Bytes(t)
	case []byte:
		data = t
	case nil:
		return nil
	default:
		return ErrTypeAssertionFailed
	}

	return json.Unmarshal(data, &up)
}

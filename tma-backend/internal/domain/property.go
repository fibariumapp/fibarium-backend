package domain

import (
	"database/sql/driver"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	jsoniter "github.com/json-iterator/go"
	"fibarium/go-kit/pkg/network"
	"fibarium/go-kit/utils"
)

type BindObjectType uint32

var (
	BindObjectTypeWeb           BindObjectType = 1
	BindObjectTypeNft           BindObjectType = 2
	BindObjectTypeWallet        BindObjectType = 3
	BindObjectTypeDomain        BindObjectType = 4
	BindObjectTypeReferralClaim BindObjectType = 5
)

type PropertyType uint32

var (
	PropertyTypeGM                  PropertyType = 1
	PropertyTypeTelegramPremium     PropertyType = 2
	PropertyTypeTelegramWelcome     PropertyType = 3
	PropertyTypeTonWallet           PropertyType = 4
	PropertyTypeFibariumID          PropertyType = 5
	PropertyTypeReferralCommon      PropertyType = 6
	PropertyTypeReferralPremium     PropertyType = 7
	PropertyTypeJoinTelegramChannel PropertyType = 8
	PropertyTypeJoinTelegramBot     PropertyType = 9
	PropertyTypeJoinTwitterChannel  PropertyType = 10
	PropertyTypeLikeTwitterPost     PropertyType = 11
	PropertyTypeClaim1Friend        PropertyType = 12
	PropertyTypeClaim3Friend        PropertyType = 13
	PropertyTypeClaim5Friend        PropertyType = 14
	PropertyTypeClaim10Friend       PropertyType = 15
	PropertyTypeJoinFarcastChannel  PropertyType = 16
	PropertyTypeGameSpinsAction     PropertyType = 17
	PropertyTypeEmail               PropertyType = 21
	PropertyTypeTwitter             PropertyType = 22
	PropertyTypeDiscord             PropertyType = 23
	PropertyTypeEvmWallet           PropertyType = 24
	PropertyTypeSolanaWallet        PropertyType = 25
	PropertyTypeFarcaster           PropertyType = 26
	PropertyTypeTelegram            PropertyType = 27
	PropertyTypeBAB                 PropertyType = 10000
	PropertyTypeGalxePassport       PropertyType = 10001
	PropertyTypeSpaceID             PropertyType = 10002
	PropertyTypeENS                 PropertyType = 10003
	PropertyTypeUD                  PropertyType = 10004
	PropertyTypeTonDNS              PropertyType = 10005
	PropertyTypeCountOnchainAction  PropertyType = 10006 // count transactions (specified smart-contract or any txs)
	PropertyTypeOnchainBalance      PropertyType = 10007 // onchain balance by native or smart-contract currency or NFT
)

func (p PropertyType) Name() string {
	switch p {
	case PropertyTypeGM:
		return "gm"
	case PropertyTypeTelegramPremium:
		return "telegram premium"
	case PropertyTypeTelegramWelcome:
		return "welcome"
	case PropertyTypeTonWallet:
		return "ton wallet"
	case PropertyTypeFibariumID:
		return "fibarium"
	case PropertyTypeTonDNS:
		return "ton DNS"
	default:
		return "unknown"
	}
}

func (p PropertyType) ToReward() RewardType {
	switch p {
	case PropertyTypeTonWallet,
		PropertyTypeJoinTelegramChannel,
		PropertyTypeJoinTelegramBot,
		PropertyTypeJoinTwitterChannel,
		PropertyTypeLikeTwitterPost,
		PropertyTypeClaim1Friend,
		PropertyTypeClaim3Friend,
		PropertyTypeClaim5Friend,
		PropertyTypeClaim10Friend,
		PropertyTypeJoinFarcastChannel,
		PropertyTypeTonDNS,
		PropertyTypeGameSpinsAction,
		PropertyTypeOnchainBalance:
		return RewardTypeTask
	}

	return RewardTypeUnknown
}

type TaskCategory uint32

// unknown / hidden / referral_claim / all / tasks
var (
	TaskCategoryUnknown       TaskCategory = 0
	TaskCategoryHidden        TaskCategory = 1
	TaskCategoryReferralClaim TaskCategory = 2
	TaskCategoryAll           TaskCategory = 3
	TaskCategoryTask          TaskCategory = 4
)

type Task struct {
	CreatedAt          time.Time
	Data               PropertyData // TelegramChannelData
	ShortInfo          *string
	Description        *string
	RequiredInfo       *string // required info if task can be bind after parent task bind
	ParentPropertyID   *uint32
	Name               string
	LogoURLs           []string
	UserID             UserID
	Points             Points
	ID                 uint32
	UserPropertyID     uint32
	PropertyType       PropertyType
	TaskCategory       TaskCategory
	CurrentCountAction uint32
	Completed          bool
	ParentCompleted    bool
	Available          bool // can be bound in future
	IsActive           bool
	IsOneTime          bool
}

func (t *Task) WithRedirect() bool {
	return t.PropertyType == PropertyTypeJoinTelegramChannel ||
		t.PropertyType == PropertyTypeJoinTwitterChannel ||
		t.PropertyType == PropertyTypeJoinFarcastChannel ||
		t.PropertyType == PropertyTypeLikeTwitterPost
}

func (t *Task) WithReferralClaims() bool {
	return t.PropertyType == PropertyTypeClaim1Friend ||
		t.PropertyType == PropertyTypeClaim3Friend ||
		t.PropertyType == PropertyTypeClaim5Friend ||
		t.PropertyType == PropertyTypeClaim10Friend
}

func (t *Task) WithCountAction() bool {
	return t.Data != nil && t.Data.GetCounter() > 0
}

type PropertyData interface {
	GetCounter() uint32
	GetData() any
	IsOnchainTask() bool
}

func (t *Task) UnmarshalJSON(data []byte) error {
	var err error
	switch t.PropertyType {
	case PropertyTypeJoinTelegramChannel,
		PropertyTypeJoinTwitterChannel,
		PropertyTypeJoinFarcastChannel,
		PropertyTypeLikeTwitterPost:
		var action CommunityConditionTask
		err = json.Unmarshal(data, &action)
		t.Data = &action
	case PropertyTypeClaim1Friend,
		PropertyTypeClaim3Friend,
		PropertyTypeClaim5Friend,
		PropertyTypeClaim10Friend:
		var action ReferralConditionTask
		err = json.Unmarshal(data, &action)
		t.Data = &action
	case PropertyTypeTonDNS,
		PropertyTypeCountOnchainAction,
		PropertyTypeOnchainBalance:
		var action OnchainActionTask
		err = json.Unmarshal(data, &action)
		t.Data = &action
	case PropertyTypeGameSpinsAction:
		var action OffchainActionTask
		err = json.Unmarshal(data, &action)
		t.Data = &action
	case PropertyTypeTonWallet: // tasks without property data
		return nil
	default:
		err = fmt.Errorf("unknown property type %d", t.PropertyType)
	}

	return err
}

type CommunityConditionTask struct {
	Link      string       `json:"link"`
	GroupName string       `json:"group_name,omitempty"`
	ChatID    ChatID       `json:"chat_id,omitempty"`
	Position  uint32       `json:"position,omitempty"`
	Type      PropertyType `json:"type,omitempty"`
}

func (up *CommunityConditionTask) GetData() any {
	return up
}

func (up *CommunityConditionTask) IsOnchainTask() bool {
	return false
}

func (up *CommunityConditionTask) GetCounter() uint32 {
	return 0
}

func (up *CommunityConditionTask) Value() (driver.Value, error) {
	return json.Marshal(up)
}

func (up *CommunityConditionTask) Scan(value interface{}) error {
	b, ok := value.(string)
	if !ok {
		return ErrTypeAssertionFailed
	}

	return json.Unmarshal(utils.String2Bytes(b), &up)
}

type ReferralConditionTask struct {
	Count uint32 `json:"count"`
}

func (up *ReferralConditionTask) IsOnchainTask() bool {
	return false
}

func (up *ReferralConditionTask) GetCounter() uint32 {
	return up.Count
}

func (up *ReferralConditionTask) GetData() any {
	return up
}

func (up *ReferralConditionTask) Value() (driver.Value, error) {
	return json.Marshal(up)
}

func (up *ReferralConditionTask) Scan(value interface{}) error {
	b, ok := value.(string)
	if !ok {
		return ErrTypeAssertionFailed
	}

	return json.Unmarshal(utils.String2Bytes(b), &up)
}

type OffchainActionTask struct {
	Count uint32 `json:"count"` // minimum count (spins for example)
}

func (up *OffchainActionTask) IsOnchainTask() bool {
	return false
}

func (up *OffchainActionTask) GetCounter() uint32 {
	return up.Count
}

func (up *OffchainActionTask) GetData() any {
	return up
}

func (up *OffchainActionTask) Value() (driver.Value, error) {
	return json.Marshal(up)
}

func (up *OffchainActionTask) Scan(value interface{}) error {
	b, ok := value.(string)
	if !ok {
		return ErrTypeAssertionFailed
	}

	return json.Unmarshal(utils.String2Bytes(b), &up)
}

type OnchainActionTask struct {
	Address  string          `json:"address"`
	Balance  int64           `json:"balance,omitempty"`
	Count    uint32          `json:"count,omitempty"` // minimum count (transaction for example)
	ChainID  network.ChainID `json:"chain_id,omitempty"`
	Position uint32          `json:"position,omitempty"`
	Type     PropertyType    `json:"type,omitempty"`
}

func (up *OnchainActionTask) IsOnchainTask() bool {
	return true
}

func (up *OnchainActionTask) GetCounter() uint32 {
	return up.Count
}

func (up *OnchainActionTask) GetData() any {
	return up
}

func (up *OnchainActionTask) Value() (driver.Value, error) {
	return json.Marshal(up)
}

func (up *OnchainActionTask) Scan(value interface{}) error {
	b, ok := value.(string)
	if !ok {
		return ErrTypeAssertionFailed
	}

	return json.Unmarshal(utils.String2Bytes(b), &up)
}

type WalletProperty struct {
	Wallet         string         `json:"wallet"`
	IsCustody      bool           `json:"is_custody"`
	BindObjectType BindObjectType `json:"bind_obj_type,omitempty"`
}

type WebProperty struct {
	UniqueID       string         `json:"unique_id,omitempty"`
	Value          string         `json:"value"`
	BindObjectType BindObjectType `json:"bind_obj_type,omitempty"`
	ServiceType    ServiceType    `json:"service_type,omitempty"`
}

type ReferralClaimProperty struct {
	Value          string         `json:"value"`
	BindObjectType BindObjectType `json:"bind_obj_type,omitempty"`
}

type ServiceType uint32

var (
	ServiceTypeEmail  ServiceType = 1
	ServiceTypeNft    ServiceType = 2
	ServiceTypeSocial ServiceType = 3
	ServiceTypeDomain ServiceType = 4
)

func (s ServiceType) Name() string {
	switch s {
	case ServiceTypeEmail:
		return "email"
	case ServiceTypeNft:
		return "nft"
	case ServiceTypeSocial:
		return "social"
	case ServiceTypeDomain:
		return "domain"
	default:
		return "unknown"
	}
}

type CreateRepoUserPropertyReq struct {
	Data       jsoniter.RawMessage
	Points     Points
	ID         uint32
	UserID     UserID
	PropertyID uint32
	WithTx     pgx.Tx
}

type UserTask struct {
	ID     uint32
	TaskID uint32
	UserID UserID
}

type BindTask struct {
	ID     uint32
	Points Points
}

type UserTaskState struct {
	ID        uint32
	IsClaimed bool
}

package domain

import (
	"time"
)

type (
	UserID         uint64
	TelegramID     int64
	Points         uint32
	GameSpinsCount uint32
	UserLanguage   string
)

const (
	UserLanguageUnknown UserLanguage = ""
	UserLanguageEnglish UserLanguage = "en"
	UserLanguageRussian UserLanguage = "ru"
	UserLanguageSpanish UserLanguage = "es"
	UserLanguageArabian UserLanguage = "ar"
)

type GameSpinsUpdateResponse struct {
	Spins  GameSpinsCount
	Points Points
	Size   int
}

type InvitedUser struct {
	Username  string
	ID        UserID
	IsPremium bool
}

type InvitedByUser struct {
	ID           UserID
	TelegramID   TelegramID
	InvitedByID  UserID     // invite this user for a multi-level system
	InviteBonus  float64    // points, stars, ton
	UserStatus   UserStatus // if userStatus != active => skip bonuses
	CurrencyType CurrencyType
}

type TelegramUserGift struct {
	ID        uint32 // telegram Task ID
	IsOneTime bool
	Points    Points
}

type CreateTelegramUserRequest struct {
	FirstName      string
	UserName       string
	UserLanguage   UserLanguage
	ReferralCode   string
	PhotoURL       string
	Gifts          []TelegramUserGift
	TelegramID     TelegramID
	GameSpinsCount GameSpinsCount
	IsPremium      bool
	IsTMA          bool
}

func (t *CreateTelegramUserRequest) GetUsername() string {
	if t.UserName == "" {
		return t.FirstName
	}

	return t.UserName
}

type TelegramUser struct {
	TonWallet             *string
	InvitedBy             *UserID
	UserPrivilege         *UserPrivilege
	FirstName             string
	UserName              string
	UserLanguage          UserLanguage
	ReferralCode          string
	ProfileURL            string
	UnclaimedAchievements []Achievement
	TelegramID            TelegramID
	ID                    UserID // telegram user id (internal)
	BalancePoints         Points
	TotalPoints           Points
	GameSpinsCount        GameSpinsCount
	Status                UserStatus
	IsWeb                 bool // has auth from web3
	IsTMA                 bool
}

func (t *TelegramUser) GetUsername() string {
	if t.UserName == "" {
		return t.FirstName
	}

	return t.UserName
}

type GameSpinInfo struct {
	JobUpdatedAt   time.Time
	GameSpinsCount GameSpinsCount
}

type GameSpinsCreateForUserResponse struct {
	DelaySeconds float32
	Points       Points
	SpinsCount   GameSpinsCount
	SpinID       uint32
}

type TonWalletUser struct {
	Wallet     string
	RawWallet  string
	UserID     UserID
	TelegramID TelegramID
}

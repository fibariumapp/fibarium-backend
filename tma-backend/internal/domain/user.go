package domain

import (
	"time"
)

type (
	UserStatus        uint32
	UserRole          uint32
	UserBoosterStatus uint32
)

const (
	UserStatusUnknown     UserStatus = 0
	UserStatusActive      UserStatus = 1
	UserStatusBanned      UserStatus = 2
	UserStatusDeactivated UserStatus = 3
)

const (
	UserRoleCustomer  UserRole = 0
	UserRoleModerator UserRole = 1
)

const (
	UserBoosterStatusUnknown  UserBoosterStatus = 0
	UserBoosterStatusPending  UserBoosterStatus = 1
	UserBoosterStatusActive   UserBoosterStatus = 2
	UserBoosterStatusDisabled UserBoosterStatus = 3 // if found better booster temporarily disabled
	UserBoosterStatusRemoved  UserBoosterStatus = 4
)

type UserPrivilegeCompare struct {
	CurrentPointerBoost      uint32
	PreviousPointerBoost     uint32
	CurrentMinWithdrawalUSD  uint32
	PreviousMinWithdrawalUSD uint32
	CurrentMaxTonWallets     uint32
	PreviousMaxTonWallets    uint32
}

type UserPrivilege struct {
	CreatedAt             time.Time
	UpdatedAt             time.Time
	ID                    uint32
	UserID                UserID
	PointerBoost          uint32
	MinWithdrawalUSD      uint32
	HasWithdrawalPriority bool
	MaxTonWallets         uint32
}

type User struct {
	FirstName      string
	UserName       string
	LanguageCode   string
	ProfileURL     string
	ReferralCode   string
	TelegramID     int64
	ID             UserID // telegram user id (internal)
	BalancePoints  Points
	EarnedPoints   Points
	GameSpinsCount GameSpinsCount
	Role           UserRole
	Status         UserStatus
	TotalPoints    uint32
	IsWeb          bool
}

type UserAuth struct {
	TelegramID        int64
	ID                UserID // telegram user id (internal)
	IsWelcome         bool
	IsTelegramPremium bool
	IsGM              bool
	WelcomePoints     Points
	PremiumPoints     Points
	GmPoints          Points
}

type CreateTonWalletRequest struct {
	Wallet           string
	RawWallet        string
	UserID           UserID
	TelegramID       TelegramID
	IsTelegramWallet bool // wallet created inside telegram app
	IsCustodial      bool // user doesnt have PK from wallet
}

type UpdateUserInfoRequest struct {
	ProfileURL *string
	Username   *string
	FirstName  *string
	IsTMA      *bool
	UserID     UserID
	TelegramID TelegramID
	UserStatus UserStatus
}

type CreateUserBoosterRequest struct {
	StartedAt   *time.Time
	CompletedAt *time.Time
	UserID      UserID
	BoosterID   BoosterID
	Status      UserBoosterStatus
}

type CreateUserPrivilegesRequest struct {
	UserID                UserID
	PointerBoost          uint32 // +5%, +10%, +15%
	MinWithdrawalUsd      uint32
	HasWithdrawalPriority bool
	MaxTonWallets         uint32
}

type UpdateUserBoosterRequest struct {
	StartedAt   *time.Time
	CompletedAt *time.Time
	UserID      UserID
	BoosterID   BoosterID
	ID          uint32
	Status      UserBoosterStatus
}

type UserBooster struct {
	StartedAt   *time.Time
	CompletedAt *time.Time
	Booster     *Booster // get from cache
	UserID      UserID
	ID          uint32
	BoosterID   BoosterID
	Status      UserBoosterStatus
}

func (u UserBooster) CanBeStarted(currentTime time.Time) bool {
	if u.StartedAt == nil {
		return true
	}

	return u.StartedAt.Before(currentTime)
}

func (u UserBooster) Completed(currentTime time.Time) bool {
	if u.CompletedAt == nil {
		return false
	}

	return u.CompletedAt.Before(currentTime)
}

func (u UserBooster) CanBeCompleted(currentTime time.Time) bool {
	if u.CompletedAt == nil {
		return true
	}

	return u.CompletedAt.Before(currentTime)
}

type HandleUserBoosterRequest struct {
	UserID    UserID
	BoosterID BoosterID
	Status    UserBoosterStatus
}

type GetUserBoostersRequest struct {
	CurrentTime   time.Time
	Statuses      []UserBoosterStatus
	UserID        UserID
	Page          uint32
	Limit         uint32
	WithStarted   bool
	WithCompleted bool
}

type UpdateUserBalanceRequest struct {
	Balance      Points
	CurrencyType CurrencyType
	UserID       UserID
	ExternalType UserBalanceHistoryType
	ExternalID   uint64
}

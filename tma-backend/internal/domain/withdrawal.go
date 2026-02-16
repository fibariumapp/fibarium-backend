package domain

import (
	"time"

	"github.com/google/uuid"
)

type WithdrawalID uuid.UUID

type WithdrawalStatus uint32

const (
	WithdrawalStatusUnknown   WithdrawalStatus = 0
	WithdrawalStatusActive    WithdrawalStatus = 1
	WithdrawalStatusApproved  WithdrawalStatus = 2
	WithdrawalStatusRejected  WithdrawalStatus = 3
	WithdrawalStatusCompleted WithdrawalStatus = 4
)

type CreateWithdrawalOrderRequest struct {
	UserAddress string
	UserID      UserID
	Amount      float64
	CurrencyID  uuid.UUID
}

type WithdrawalOrder struct {
	Hash        *string
	CompletedAt *time.Time
	UserAddress string
	Currency    Currency
	UserID      UserID
	Amount      float64
	Status      WithdrawalStatus
	ID          WithdrawalID
}

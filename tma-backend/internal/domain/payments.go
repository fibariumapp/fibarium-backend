package domain

import (
	"time"

	"github.com/google/uuid"
)

type CurrencyType uint32

const (
	CurrencyTypeUnknown CurrencyType = 0
	CurrencyTypePoints  CurrencyType = 1
	CurrencyTypeXTR     CurrencyType = 2 // Telegram STARS
	CurrencyTypeTON     CurrencyType = 3
)

func (c CurrencyType) String() string {
	switch c {
	case CurrencyTypePoints:
		return "Points"
	case CurrencyTypeXTR:
		return "Stars"
	case CurrencyTypeTON:
		return "TON"
	}

	return "Unknown"
}

type PaymentID uuid.UUID

type PaymentStatus uint32

const (
	PaymentStatusUnknown   PaymentStatus = 0
	PaymentStatusNew       PaymentStatus = 1
	PaymentStatusPending   PaymentStatus = 2
	PaymentStatusCompleted PaymentStatus = 3
	PaymentStatusCanceled  PaymentStatus = 4
)

type PaymentMethod string

const (
	PaymentMethodTelegram PaymentMethod = "telegram"
)

type Currency struct {
	Name                 string       `json:"name"`
	Symbol               string       `json:"symbol"`
	Type                 CurrencyType `json:"type"`
	ID                   uuid.UUID    `json:"id"`
	PriceUSD             float64      `json:"price_usd"`
	ChainID              uint32       `json:"chain_id"`
	ActiveForPayments    bool         `json:"active_for_payments"`
	ActiveForWithdrawals bool         `json:"active_for_withdrawals"`
}

type CreatePaymentInvoiceRequest struct {
	PaymentLink   string
	PaymentMethod PaymentMethod
	UserID        UserID
	Price         float64
	ShopItemID    ShopItemID
	PaymentID     PaymentID
	CurrencyID    uuid.UUID
}

type CreatePaymentInvoiceResponse struct {
	Link string `json:"link"`
}

type CheckPaymentStatusRequest struct {
	Currency    string
	Payload     []byte
	TotalAmount float64
	TelegramID  TelegramID
}

type CheckPaymentStatusResponse struct {
	Status         PaymentStatus
	ShopItemStatus ShopItemStatus
}

type PaymentStatusResponse struct {
	PaymentID      PaymentID
	PaymentStatus  PaymentStatus
	ShopItemStatus ShopItemStatus
}

type Payment struct {
	PaymentMethod     PaymentMethod
	ExternalPaymentID string
	Currency          Currency
	ShopItem          ShopItem
	UserID            UserID
	Price             float64
	Status            PaymentStatus
	ID                PaymentID
}

type UserProduct struct {
	DeadlineAt *time.Time
	UserID     UserID
	ShopItemID ShopItemID
	IsActive   bool
}

type CreatePaymentSuccessfulRequest struct {
	ExternalProviderID string
	TelegramID         TelegramID
	ID                 PaymentID
}

type CreateUserProductRequest struct {
	Deadline   *time.Time
	UserID     UserID
	ShopItemID ShopItemID
}

type UpdateUserProductRequest struct {
	Deadline   *time.Time
	UserID     UserID
	ShopItemID ShopItemID
	IsActive   bool
}

type PaymentPayload struct {
	PaymentID PaymentID
}

type GetCurrencyListRequest struct {
	ActiveForPayments    bool
	ActiveForWithdrawals bool
}

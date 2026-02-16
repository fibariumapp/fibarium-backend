package domain

type CreateReferralRewardRequest struct {
	UserID       UserID
	TelegramID   TelegramID // oneof [UserID, TelegramID]
	Amount       float64    // buy something from a shop or earned in tasks
	RewardType   RewardType
	CurrencyType CurrencyType
}

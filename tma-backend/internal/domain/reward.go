package domain

type RewardType uint32

var (
	RewardTypeUnknown      RewardType = 0
	RewardTypeSpinner      RewardType = 1
	RewardTypeShopPayment  RewardType = 2
	RewardTypeGuildPayment RewardType = 3
	RewardTypeAchievement  RewardType = 4
	RewardTypeTask         RewardType = 5
	RewardTypeGuildAccess  RewardType = 6
	RewardTypeGuildGame    RewardType = 7 // quiz polling
)

type UserBalanceHistoryType uint32

var (
	UserBalanceHistoryTypeUnknown     UserBalanceHistoryType = 0
	UserBalanceHistoryTypeTask        UserBalanceHistoryType = 1
	UserBalanceHistoryTypeDailyTask   UserBalanceHistoryType = 2
	UserBalanceHistoryTypeAchievement UserBalanceHistoryType = 3
	UserBalanceHistoryTypeReferral    UserBalanceHistoryType = 4
	UserBalanceHistoryTypeGuild       UserBalanceHistoryType = 5
)

type CreateRewardForReferralsRequest struct {
	UserID     UserID
	Points     Points
	RewardType RewardType
}

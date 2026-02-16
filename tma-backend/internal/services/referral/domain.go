package referral

import (
	_ "embed"

	"tma-backend/internal/domain"

	jsoniter "github.com/json-iterator/go"
)

var json = jsoniter.ConfigCompatibleWithStandardLibrary

//go:embed referral_bonus.json
var data []byte

type referralBonus struct {
	PremiumUserInvitePercentages []uint32      `json:"premium_user_invite_percentages"`
	CommonUserInvitePercentages  []uint32      `json:"common_user_invite_percentages"`
	SpinnerRewardPercentages     []uint32      `json:"spinner_reward_percentages"`
	ShopPaymentPercentages       []uint32      `json:"shop_payment_percentages"`
	GuildPaymentPercentages      []uint32      `json:"guild_payment_percentages"`
	AchievementRewardPercentages []uint32      `json:"achievement_reward_percentages"`
	TaskRewardPercentages        []uint32      `json:"task_reward_percentages"`
	GuildAccessPercentages       []uint32      `json:"guild_access_percentages"`
	GuildGamePercentages         []uint32      `json:"guild_game_percentages"` // quiz polling
	PremiumBasePoints            domain.Points `json:"premium_base_points"`
	CommonBasePoints             domain.Points `json:"common_base_points"`
}

func getReferralBonus() (referralBonus, error) {
	var resp referralBonus

	err := json.Unmarshal(data, &resp)
	if err != nil {
		return resp, err
	}

	return resp, nil
}

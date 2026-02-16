package message

import (
	"fmt"
	"time"

	"tma-backend/internal/domain"
)

type Message struct {
	TextEn string
	TextRu string
}

func (m *Message) GetText(lang domain.UserLanguage) string {
	if lang == domain.UserLanguageRussian && m.TextRu != "" {
		return m.TextRu
	}

	return m.TextEn
}

func AchievementUnlocked(name string, points domain.Points) Message {
	return Message{
		TextEn: fmt.Sprintf(`🎯*New Achievement Unlocked*🏆
*Achievement Unlocked: %s*.
Open Fibairum App and claim *%d points* availabile for you 👍`, name, points),
	}
}

func NewReferralInvited(invitedUsername string, depth int, points domain.Points) Message {
	if depth == 0 {
		return Message{
			TextEn: fmt.Sprintf(`🎯*New Referral Invited*🏆
Congratulations! User *%s* has joined via your referral link. Your earn *%d points* for your excellent work.`, invitedUsername, points),
		}
	}

	return Message{
		TextEn: fmt.Sprintf(`🎯*New Referral Invited*🏆
Congratulations! A new user has been added to your referral tree. Your earn *%d points* for your excellent work.`, points),
	}
}

func NewReferralReward(amount float64, currencyType domain.CurrencyType) Message {
	return Message{
		TextEn: fmt.Sprintf(`🎯*Reward from Referrals*🏆
Congratulations! Your earn *%0.2f %s* for your excellent work.`, amount, currencyType.String()),
	}
}

func AcceptedAccessGuild(name string) Message {
	return Message{
		TextEn: fmt.Sprintf(`🎉*Congratulations*🎉
You successful join the *%s* guild!💎
Say Hello your new friends in guild! Be polite with frens and respect other peoples opinions`, name),
	}
}

func ForbiddenAccessGuild(name, list string) Message {
	return Message{
		TextEn: fmt.Sprintf(`⛔️*Access In %s Guild Temporary Forbidden*⛔
To join the guild you must fulfill the following conditions.
You can complete this task and re-enter the guild.
%s`, name, list),
	}
}

func PollingCompleted() Message {
	return Message{
		TextEn: fmt.Sprintf(`🎉*Quiz Completed*🎉
It was a great game! Congratulations to everyone! The awards have already found their winners!🥇
Don't be disappointed and keep an eye out for the next games, catch your life change💰!`),
	}
}

func TaskSuccessfulCompleted(points domain.Points) Message {
	return Message{
		TextEn: fmt.Sprintf(`🎯*Task Successful Completed*🏆
*Congratulations! You Fibarium Frens owner*
You earned %d points.`, points),
	}
}

func FrensNftReceived(wallet, name, description, url string) Message {
	started := time.Now().UTC().Add(7 * 24 * time.Hour).Format(time.RFC850)

	return Message{
		TextEn: fmt.Sprintf(`🎯*New Frens NFT Received*🏆
*Wow You got new NFT on you wallet: %s*.
Name: *%s*
Description: %s
Utility Started From: %s
Link: [Open NFT](%s)`, wallet, name, description, started, url),
		TextRu: fmt.Sprintf(`🎯*Получена новая Frens NFT*🏆
*Вы получили Frens NFT на ваш кошелек: %s*.
Имя: *%s*
Описания: %s
Начала буста: %s
Ссылка: [Открыть NFT](%s)`, wallet, name, description, started, url),
	}
}

func UpdateBoostInfo(privilege domain.UserPrivilegeCompare) Message {
	return Message{
		TextEn: fmt.Sprintf(`🚀 *Boost Updated Successfully!* ✨

*Your current privileges:*
💰 *Point Boost:* +%d%% → *+%d%%*
💸 *Min Withdrawal:* %d USD → *%d USD*
👛 *Max TON Wallets:* *%d*`,
			privilege.PreviousPointerBoost,
			privilege.CurrentPointerBoost,
			privilege.PreviousMinWithdrawalUSD,
			privilege.CurrentMinWithdrawalUSD,
			privilege.CurrentMaxTonWallets,
		),
		TextRu: fmt.Sprintf(`🚀 *Буст успешно обновлен!* ✨

*Ваши текущие привилегии:*
💰 *Point буст:* +%d%% → *+%d%%*
💸 *Мин. вывод:* %d USD → *%d USD*
👛 *Макс. TON кошельков:* *%d*`,
			privilege.PreviousPointerBoost,
			privilege.CurrentPointerBoost,
			privilege.PreviousMinWithdrawalUSD,
			privilege.CurrentMinWithdrawalUSD,
			privilege.CurrentMaxTonWallets,
		),
	}
}

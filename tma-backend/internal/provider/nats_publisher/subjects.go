package nats_publisher //nolint:revive,stylecheck

const (
	notificationPersonalMsgSubject   = "notifications.personal.messages"
	notificationInternalSubject      = "notifications.alert.internal"
	matcherGuildAccessSubject        = "matcher.guild.access"
	matcherUpdateAccessSubject       = "matcher.update.access"
	rewardsAchievementsCreateSubject = "rewards.achievements.create"
	usersProfileUpdateSubject        = "users.profile.update"
	referralsInvitedCreateSubject    = "referrals.invited.create"
	referralsRewardCreateSubject     = "referrals.reward.create"
	boosterUserEventsSubject         = "booster.user.events"
)

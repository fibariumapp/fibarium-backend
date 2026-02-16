package nats

import (
	"time"

	"fibarium/go-kit/queue/nats/subscription"
)

type subscribeHandler struct {
	handler      func(*Subscriber) subscription.Handler
	stream       string
	durable      string
	subject      string
	workers      int
	pullInterval time.Duration
	timeout      time.Duration
}

func createHandlers() []subscribeHandler {
	handlers := []subscribeHandler{
		{
			stream:       "matcher",
			durable:      "matcher-guild-access",
			subject:      "matcher.guild.access",
			workers:      3,
			pullInterval: 50 * time.Millisecond,
			timeout:      15 * time.Second,
			handler:      matcherGuildAccessStatusHandler,
		},
		{
			stream:       "matcher",
			durable:      "matcher-update-access",
			subject:      "matcher.update.access",
			workers:      3,
			pullInterval: 50 * time.Millisecond,
			timeout:      15 * time.Second,
			handler:      matcherUpdateAccessStatusHandler,
		},
		{
			stream:       "rewards",
			durable:      "rewards-achievements-create",
			subject:      "rewards.achievements.create",
			workers:      3,
			pullInterval: 50 * time.Millisecond,
			timeout:      15 * time.Second,
			handler:      rewardsAchievementsCreateHandler,
		},
		{
			stream:       "users",
			durable:      "users-profile-update",
			subject:      "users.profile.update",
			workers:      3,
			pullInterval: 50 * time.Millisecond,
			timeout:      15 * time.Second,
			handler:      usersProfileUpdateHandler,
		},
		{
			stream:       "referrals",
			durable:      "referrals-invite-create",
			subject:      "referrals.invite.create",
			workers:      3,
			pullInterval: 50 * time.Millisecond,
			timeout:      15 * time.Second,
			handler:      referralInvitedHandler,
		},
		{
			stream:       "referrals",
			durable:      "referrals-reward-create",
			subject:      "referrals.reward.create",
			workers:      3,
			pullInterval: 50 * time.Millisecond,
			timeout:      15 * time.Second,
			handler:      rewardsForReferralHandler,
		},
		{
			stream:       "indexer",
			durable:      "indexer-ton-events",
			subject:      "indexer.ton.events",
			workers:      3,
			pullInterval: 50 * time.Millisecond,
			timeout:      15 * time.Second,
			handler:      tonIndexerHandler,
		},
		{
			stream:       "booster",
			durable:      "booster-user-events",
			subject:      "booster.user.events",
			workers:      3,
			pullInterval: 50 * time.Millisecond,
			timeout:      15 * time.Second,
			handler:      boosterUserEventHandler,
		},
	}

	return handlers
}

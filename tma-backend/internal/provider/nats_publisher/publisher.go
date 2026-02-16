package nats_publisher //nolint:revive,stylecheck

import (
	"context"
	"fmt"
	"time"

	v12 "tma-backend/events/v1"

	v1Event "fibarium/go-kit/events/v1"
	"fibarium/go-kit/log"
	natsKit "fibarium/go-kit/queue/nats"
	v1 "fibarium/notification/pkg/api/notification/v1"

	"github.com/nats-io/nats.go"
	"github.com/nats-io/nuid"
	"google.golang.org/protobuf/proto"
)

type Publisher struct {
	logger                           *log.Logger
	natsSvc                          *natsKit.Service
	js                               nats.JetStreamContext
	nuid                             *nuid.NUID
	personalMessageSubject           string
	personalMessageOpts              []nats.PubOpt
	notificationInternalSubject      string
	notificationInternalOpts         []nats.PubOpt
	matcherGuildAccessSubject        string
	matcherGuildAccessOpts           []nats.PubOpt
	matcherUpdateAccessSubject       string
	matcherUpdateAccessOpts          []nats.PubOpt
	rewardsAchievementsCreateSubject string
	rewardsAchievementsCreateOpts    []nats.PubOpt
	usersProfileUpdateSubject        string
	usersProfileUpdateOpts           []nats.PubOpt
	referralsInvitedCreateSubject    string
	referralsInvitedCreateOpts       []nats.PubOpt
	referralsRewardCreateSubject     string
	referralsRewardCreateOpts        []nats.PubOpt
	boosterUserEventsSubject         string
	boosterUserEventsOpts            []nats.PubOpt
}

func New(
	natsCfg natsKit.Config,
	logger *log.Logger,
) (*Publisher, error) {
	natsSvc, err := natsKit.New(natsCfg, logger)
	if err != nil {
		return nil, err
	}

	return &Publisher{
		natsSvc:                natsSvc,
		js:                     natsSvc.GetJetStream(),
		logger:                 logger,
		nuid:                   nuid.New(),
		personalMessageSubject: notificationPersonalMsgSubject,
		personalMessageOpts: []nats.PubOpt{
			nats.RetryWait(5 * time.Second),
			nats.RetryAttempts(3),
		},
		notificationInternalSubject: notificationInternalSubject,
		notificationInternalOpts: []nats.PubOpt{
			nats.RetryWait(5 * time.Second),
			nats.RetryAttempts(3),
		},
		matcherGuildAccessSubject: matcherGuildAccessSubject,
		matcherGuildAccessOpts: []nats.PubOpt{
			nats.RetryWait(5 * time.Second),
			nats.RetryAttempts(3),
		},
		matcherUpdateAccessSubject: matcherUpdateAccessSubject,
		matcherUpdateAccessOpts: []nats.PubOpt{
			nats.RetryWait(5 * time.Second),
			nats.RetryAttempts(3),
		},
		rewardsAchievementsCreateSubject: rewardsAchievementsCreateSubject,
		rewardsAchievementsCreateOpts: []nats.PubOpt{
			nats.RetryWait(5 * time.Second),
			nats.RetryAttempts(3),
		},
		usersProfileUpdateSubject: usersProfileUpdateSubject,
		usersProfileUpdateOpts: []nats.PubOpt{
			nats.RetryWait(5 * time.Second),
			nats.RetryAttempts(3),
		},
		referralsInvitedCreateSubject: referralsInvitedCreateSubject,
		referralsInvitedCreateOpts: []nats.PubOpt{
			nats.RetryWait(5 * time.Second),
			nats.RetryAttempts(3),
		},
		referralsRewardCreateSubject: referralsRewardCreateSubject,
		referralsRewardCreateOpts: []nats.PubOpt{
			nats.RetryWait(5 * time.Second),
			nats.RetryAttempts(3),
		},
		boosterUserEventsSubject: boosterUserEventsSubject,
		boosterUserEventsOpts: []nats.PubOpt{
			nats.RetryWait(5 * time.Second),
			nats.RetryAttempts(3),
		},
	}, nil
}

func (p *Publisher) NotificationPersonalMsgSend(_ context.Context, data *v1.NotificationEvent) error {
	b, err := proto.Marshal(data)
	if err != nil {
		return fmt.Errorf("publisher: NotificationPersonalMsgSend couldn't marshall data %w", err)
	}

	return p.publish(p.personalMessageSubject, b, p.nuid.Next(), p.personalMessageOpts...)
}

func (p *Publisher) NotificationInternalMsgSend(_ context.Context, data *v1.NotificationEvent) error {
	b, err := proto.Marshal(data)
	if err != nil {
		return fmt.Errorf("publisher: NotificationInternalMsgSend couldn't marshall data %w", err)
	}

	return p.publish(p.notificationInternalSubject, b, p.nuid.Next(), p.notificationInternalOpts...)
}

func (p *Publisher) MatcherGuildAccessSend(_ context.Context, data *v1Event.MatcherGuildAccessStatus) error {
	b, err := proto.Marshal(data)
	if err != nil {
		return fmt.Errorf("publisher: MatcherGuildAccessSend couldn't marshall data %w", err)
	}

	return p.publish(p.matcherGuildAccessSubject, b, p.nuid.Next(), p.matcherGuildAccessOpts...)
}

func (p *Publisher) MatcherUpdateAccessSend(_ context.Context, data *v1Event.MatcherUpdateAccessStatus) error {
	b, err := proto.Marshal(data)
	if err != nil {
		return fmt.Errorf("publisher: MatcherUpdateAccessSend couldn't marshall data %w", err)
	}

	return p.publish(p.matcherUpdateAccessSubject, b, p.nuid.Next(), p.matcherUpdateAccessOpts...)
}

func (p *Publisher) RewardsAchievementsCreateSend(_ context.Context, data *v1Event.RewardAchievementCreateForUser) error {
	b, err := proto.Marshal(data)
	if err != nil {
		return fmt.Errorf("publisher: RewardsAchievementsCreateSend couldn't marshall data %w", err)
	}

	return p.publish(p.rewardsAchievementsCreateSubject, b, p.nuid.Next(), p.rewardsAchievementsCreateOpts...)
}

func (p *Publisher) UsersProfileUpdateSend(_ context.Context, data *v1Event.UserProfileUpdateEvent) error {
	b, err := proto.Marshal(data)
	if err != nil {
		return fmt.Errorf("publisher: UsersProfileUpdateSend couldn't marshall data %w", err)
	}

	return p.publish(p.usersProfileUpdateSubject, b, p.nuid.Next(), p.usersProfileUpdateOpts...)
}

func (p *Publisher) ReferralsInvitedCreateSend(_ context.Context, data *v1Event.ReferralUserInvited) error {
	b, err := proto.Marshal(data)
	if err != nil {
		return fmt.Errorf("publisher: ReferralInvitedCreateSend couldn't marshall data %w", err)
	}

	return p.publish(p.referralsInvitedCreateSubject, b, p.nuid.Next(), p.referralsInvitedCreateOpts...)
}

func (p *Publisher) ReferralsRewardCreateSend(_ context.Context, data *v1Event.RewardForReferral) error {
	b, err := proto.Marshal(data)
	if err != nil {
		return fmt.Errorf("publisher: ReferralRewardCreateSend couldn't marshall data %w", err)
	}

	return p.publish(p.referralsRewardCreateSubject, b, p.nuid.Next(), p.referralsInvitedCreateOpts...)
}

func (p *Publisher) BoosterUserEventSend(_ context.Context, data *v12.BoosterEvent) error {
	b, err := proto.Marshal(data)
	if err != nil {
		return fmt.Errorf("publisher: BoosterUserEventSend couldn't marshall data %w", err)
	}

	return p.publish(p.boosterUserEventsSubject, b, p.nuid.Next(), p.boosterUserEventsOpts...)
}

func (p *Publisher) publish(subject string, data []byte, msgID string, opts ...nats.PubOpt) error {
	msg := nats.NewMsg(subject)
	msg.Data = data
	msg.Header.Set(nats.MsgIdHdr, msgID)
	_, err := p.js.PublishMsg(msg, opts...)
	return err
}

func (p *Publisher) Close() {
	p.natsSvc.CloseWithFlush()
}

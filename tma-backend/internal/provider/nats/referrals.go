package nats

import (
	"context"
	"fmt"
	"time"

	"tma-backend/internal/domain"

	"github.com/prometheus/client_golang/prometheus"
	v1Event "fibarium/go-kit/events/v1"
	"fibarium/go-kit/queue/nats/subscription"

	"github.com/nats-io/nats.go"
	"go.uber.org/zap"
	"google.golang.org/protobuf/proto"
)

var (
	rewardsForReferralLabel = prometheus.Labels{"handler": "forReferral"}
	referralInvitedLabel    = prometheus.Labels{"handler": "referralInvited"}
)

func referralInvitedHandler(s *Subscriber) subscription.Handler {
	return func(ctx context.Context, msg *nats.Msg) error {
		defer func(startTime time.Time) {
			s.metricsList.referralHandlerDuration.With(referralInvitedLabel).Observe(time.Since(startTime).Seconds())
			s.metricsList.referralHandlerTotal.With(referralInvitedLabel).Inc()
		}(time.Now())

		var data v1Event.ReferralUserInvited
		err := proto.Unmarshal(msg.Data, &data)
		if err != nil {
			termErr := msg.Term()
			if termErr != nil {
				s.logger.Error("referralInvitedHandler couldn't term", zap.Error(err), zap.Error(termErr))
			}

			return err
		}

		err = s.referralSvc.CreateUserInvitedReward(ctx,
			domain.InvitedUser{
				Username:  data.GetUsername(),
				ID:        domain.UserID(data.GetUserId()),
				IsPremium: data.GetIsPremium(),
			},
			data.GetReferralCode(),
		)
		if err != nil {
			if nakErr := msg.Nak(); nakErr != nil {
				s.logger.Error("referralInvitedHandler: couldn't nak", zap.Error(err), zap.Error(nakErr))
			}

			return fmt.Errorf("referralInvitedHandler couldnt handle %w %v", err, &data)
		}

		if ackErr := msg.AckSync(); ackErr != nil {
			s.logger.Error("referralInvitedHandler: couldn't ack", zap.Error(ackErr))
		}

		return err
	}
}

func rewardsForReferralHandler(s *Subscriber) subscription.Handler {
	return func(ctx context.Context, msg *nats.Msg) error {
		defer func(startTime time.Time) {
			s.metricsList.referralHandlerDuration.With(rewardsForReferralLabel).Observe(time.Since(startTime).Seconds())
			s.metricsList.referralHandlerTotal.With(rewardsForReferralLabel).Inc()
		}(time.Now())

		var data v1Event.RewardForReferral
		err := proto.Unmarshal(msg.Data, &data)
		if err != nil {
			termErr := msg.Term()
			if termErr != nil {
				s.logger.Error("rewardsForReferralHandler couldn't term", zap.Error(err), zap.Error(termErr))
			}

			return err
		}

		err = s.referralSvc.CreateReferralReward(ctx, domain.CreateReferralRewardRequest{
			UserID:       domain.UserID(data.GetUserID()),
			TelegramID:   domain.TelegramID(data.GetTelegramID()),
			Amount:       data.GetEarned(),
			RewardType:   domain.RewardType(data.GetRewardType()),
			CurrencyType: domain.CurrencyType(data.GetCurrencyType()),
		})
		if err != nil {
			if nakErr := msg.Nak(); nakErr != nil {
				s.logger.Error("rewardsForReferralHandler: couldn't nak", zap.Error(err), zap.Error(nakErr))
			}

			return fmt.Errorf("rewardsForReferralHandler couldnt handle request %w %v", err, &data)
		}

		if ackErr := msg.AckSync(); ackErr != nil {
			s.logger.Error("rewardsForReferralHandler: couldn't ack", zap.Error(ackErr))
		}

		return err
	}
}

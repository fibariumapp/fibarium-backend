package nats

import (
	"context"
	"fmt"
	"time"

	"tma-backend/internal/domain"
	"tma-backend/internal/services/matcher"

	"github.com/prometheus/client_golang/prometheus"
	v1Event "fibarium/go-kit/events/v1"
	"fibarium/go-kit/queue/nats/subscription"
	"fibarium/go-kit/utils"

	"github.com/nats-io/nats.go"
	"go.uber.org/zap"
	"google.golang.org/protobuf/proto"
)

var (
	matcherGuildAccessStatusLabel  = prometheus.Labels{"handler": "matcherGuildAccess"}
	matcherUpdateAccessStatusLabel = prometheus.Labels{"handler": "matcherUpdateAccess"}
)

func matcherGuildAccessStatusHandler(s *Subscriber) subscription.Handler {
	return func(ctx context.Context, msg *nats.Msg) error {
		defer func(startTime time.Time) {
			s.metricsList.matcherHandlerDuration.With(matcherGuildAccessStatusLabel).Observe(time.Since(startTime).Seconds())
			s.metricsList.matcherHandlerTotal.With(matcherGuildAccessStatusLabel).Inc()
		}(time.Now())

		var data v1Event.MatcherGuildAccessStatus
		err := proto.Unmarshal(msg.Data, &data)
		if err != nil {
			termErr := msg.Term()
			if termErr != nil {
				s.logger.Error("matcherGuildAccessStatusHandler couldn't term", zap.Error(err), zap.Error(termErr))
			}

			return fmt.Errorf("matcherGuildAccessStatusHandler guild access status %w", err)
		}

		_, err = s.matcherSvc.HasAccessInGuild(ctx, domain.TelegramID(data.GetTelegramID()), domain.ChatID(data.GetChatID()), data.FromInviteLink)
		if err != nil {
			if nakErr := msg.Nak(); nakErr != nil {
				s.logger.Error("matcherGuildAccessStatusHandler: couldn't nak", zap.Error(err), zap.Error(nakErr))
			}

			return fmt.Errorf("matcherGuildAccessStatusHandler couldnt handle access in guild %w %v", err, &data)
		}

		if ackErr := msg.AckSync(); ackErr != nil {
			s.logger.Error("matcherGuildAccessStatusHandler: couldn't ack", zap.Error(ackErr))
		}

		return err
	}
}

func matcherUpdateAccessStatusHandler(s *Subscriber) subscription.Handler {
	return func(ctx context.Context, msg *nats.Msg) error {
		defer func(startTime time.Time) {
			s.metricsList.matcherHandlerDuration.With(matcherUpdateAccessStatusLabel).Observe(time.Since(startTime).Seconds())
			s.metricsList.matcherHandlerTotal.With(matcherUpdateAccessStatusLabel).Inc()
		}(time.Now())

		var data v1Event.MatcherUpdateAccessStatus
		err := proto.Unmarshal(msg.Data, &data)
		if err != nil {
			termErr := msg.Term()
			if termErr != nil {
				s.logger.Error("matcherUpdateAccessStatusHandler couldn't term", zap.Error(err), zap.Error(termErr))
			}

			return fmt.Errorf("matcherUpdateAccessStatusHandler update access status %w", err)
		}

		err = s.matcherSvc.GuildUpdateAccess(ctx, matcher.GuildUpdateAccessRequest{
			TelegramID: domain.TelegramID(data.GetTelegramID()),
			UserID:     domain.UserID(data.GetUserID()),
			ChatID:     domain.ChatID(data.GetChatID()),
			Status:     domain.GuildAccessStatus(data.GetGuildAccessStatus()),
			UserStatus: utils.Ptr(domain.UserStatus(data.GetUserStatus())),
		})
		if err != nil {
			if nakErr := msg.Nak(); nakErr != nil {
				s.logger.Error("matcherUpdateAccessStatusHandler: couldn't nak", zap.Error(err), zap.Error(nakErr))
			}

			return fmt.Errorf("matcherUpdateAccessStatusHandler couldnt handle access in guild %w %v", err, &data)
		}

		if ackErr := msg.AckSync(); ackErr != nil {
			s.logger.Error("matcherUpdateAccessStatusHandler: couldn't ack", zap.Error(ackErr))
		}

		return err
	}
}

package nats

import (
	"context"
	"fmt"
	"time"

	"tma-backend/internal/domain"

	v1Event "fibarium/go-kit/events/v1"
	"fibarium/go-kit/queue/nats/subscription"

	"github.com/nats-io/nats.go"
	"go.uber.org/zap"
	"google.golang.org/protobuf/proto"
)

func usersProfileUpdateHandler(s *Subscriber) subscription.Handler {
	return func(ctx context.Context, msg *nats.Msg) error {
		defer func(startTime time.Time) {
			s.metricsList.usersProfileHandlerDuration.With(promLabel).Observe(time.Since(startTime).Seconds())
			s.metricsList.usersProfileHandlerTotal.With(promLabel).Inc()
		}(time.Now())

		var data v1Event.UserProfileUpdateEvent
		err := proto.Unmarshal(msg.Data, &data)
		if err != nil {
			termErr := msg.Term()
			if termErr != nil {
				s.logger.Error("userAchievementsCreateHandler couldn't term", zap.Error(err), zap.Error(termErr))
			}

			return err
		}

		err = s.appSvc.UpdateUserProfile(ctx, domain.UpdateUserInfoRequest{
			ProfileURL: data.ProfileURL,
			Username:   data.Username,
			FirstName:  data.FirstName,
			UserID:     domain.UserID(data.GetUserID()),
			TelegramID: domain.TelegramID(data.GetTelegramID()),
			UserStatus: domain.UserStatus(data.GetUserStatus()),
			IsTMA:      data.IsTMA,
		})
		if err != nil {
			if nakErr := msg.Nak(); nakErr != nil {
				s.logger.Error("userAchievementsCreateHandler: couldn't nak", zap.Error(err), zap.Error(nakErr))
			}

			return fmt.Errorf("userAchievementsCreateHandler couldnt handle user achievements %w %v", err, &data)
		}

		if ackErr := msg.AckSync(); ackErr != nil {
			s.logger.Error("userAchievementsCreateHandler: couldn't ack", zap.Error(ackErr))
		}

		return err
	}
}

package nats

import (
	"context"
	"fmt"
	"time"

	"tma-backend/internal/domain"
	"tma-backend/internal/services/rewards"

	v1Event "fibarium/go-kit/events/v1"
	"fibarium/go-kit/queue/nats/subscription"

	"github.com/nats-io/nats.go"
	"go.uber.org/zap"
	"google.golang.org/protobuf/proto"
)

func rewardsAchievementsCreateHandler(s *Subscriber) subscription.Handler {
	return func(ctx context.Context, msg *nats.Msg) error {
		defer func(startTime time.Time) {
			s.metricsList.rewardsAchievementsHandlerDuration.With(promLabel).Observe(time.Since(startTime).Seconds())
			s.metricsList.rewardsAchievementsHandlerTotal.With(promLabel).Inc()
		}(time.Now())

		var data v1Event.RewardAchievementCreateForUser
		err := proto.Unmarshal(msg.Data, &data)
		if err != nil {
			termErr := msg.Term()
			if termErr != nil {
				s.logger.Error("rewardsAchievementsCreateHandler couldn't term", zap.Error(err), zap.Error(termErr))
			}

			return err
		}

		err = s.rewardSvc.CreateAchievement(ctx, rewards.AchievementCreateForUser{
			UserID:          domain.UserID(data.UserID),
			AchievementType: domain.AchievementType(data.AchievementType),
		})
		if err != nil {
			if nakErr := msg.Nak(); nakErr != nil {
				s.logger.Error("rewardsAchievementsCreateHandler: couldn't nak", zap.Error(err), zap.Error(nakErr))
			}

			return fmt.Errorf("rewardsAchievementsCreateHandler couldnt handle user achievements %w %v", err, &data)
		}

		if ackErr := msg.AckSync(); ackErr != nil {
			s.logger.Error("rewardsAchievementsCreateHandler: couldn't ack", zap.Error(ackErr))
		}

		return err
	}
}

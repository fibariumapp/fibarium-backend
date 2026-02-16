package nats

import (
	"context"
	"fmt"
	"time"

	v1 "tma-backend/events/v1"
	"tma-backend/internal/domain"

	"fibarium/go-kit/queue/nats/subscription"

	"github.com/nats-io/nats.go"
	"github.com/prometheus/client_golang/prometheus"
	"go.uber.org/zap"
	"google.golang.org/protobuf/proto"
)

var boosterIndexerLabel = prometheus.Labels{}

func boosterUserEventHandler(s *Subscriber) subscription.Handler {
	return func(ctx context.Context, msg *nats.Msg) error {
		defer func(startTime time.Time) {
			s.metricsList.boosterUserEventHandlerDuration.With(boosterIndexerLabel).Observe(time.Since(startTime).Seconds())
			s.metricsList.boosterUserEventHandlerTotal.With(boosterIndexerLabel).Inc()
		}(time.Now())

		var data v1.BoosterEvent
		err := proto.Unmarshal(msg.Data, &data)
		if err != nil {
			termErr := msg.Term()
			if termErr != nil {
				s.logger.Error("boosterUserEventHandler couldn't term", zap.Error(err), zap.Error(termErr))
			}

			return fmt.Errorf("boosterUserEventHandler unmarshal error %w", err)
		}

		req := domain.HandleUserBoosterRequest{
			UserID:    domain.UserID(data.UserId),
			BoosterID: domain.BoosterID(data.BoosterId),
		}

		if data.BoosterEventType == v1.BoosterEventType_BoosterEventTypeCreate {
			req.Status = domain.UserBoosterStatusActive
		} else if data.BoosterEventType == v1.BoosterEventType_BoosterEventTypeRemove {
			req.Status = domain.UserBoosterStatusRemoved
		} else if data.BoosterEventType == v1.BoosterEventType_BoosterEventTypeUnspecified {
			termErr := msg.Term()
			if termErr != nil {
				s.logger.Error("boosterUserEventHandler couldn't term", zap.Error(err), zap.Error(termErr))
			}

			return nil
		}

		err = s.boosterSvc.HandleBoosterForUser(ctx, req)
		if err != nil {
			if nakErr := msg.Nak(); nakErr != nil {
				s.logger.Error("boosterUserEventHandler: couldn't nak", zap.Error(err), zap.Error(nakErr))
			}

			return fmt.Errorf("boosterUserEventHandler couldnt handle access in guild %w %v", err, &data)
		}

		if ackErr := msg.AckSync(); ackErr != nil {
			s.logger.Error("boosterUserEventHandler: couldn't ack", zap.Error(ackErr))
		}

		return err
	}
}

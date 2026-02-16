package nats

import (
	"context"
	"fmt"
	"time"

	v1 "tma-backend/events/v1"

	"github.com/nats-io/nats.go"
	"github.com/prometheus/client_golang/prometheus"
	"fibarium/go-kit/queue/nats/subscription"
	"go.uber.org/zap"
	"google.golang.org/protobuf/proto"
)

var tonIndexerLabel = prometheus.Labels{}

func tonIndexerHandler(s *Subscriber) subscription.Handler {
	return func(ctx context.Context, msg *nats.Msg) error {
		defer func(startTime time.Time) {
			s.metricsList.tonIndexerHandlerDuration.With(tonIndexerLabel).Observe(time.Since(startTime).Seconds())
			s.metricsList.tonIndexerHandlerTotal.With(tonIndexerLabel).Inc()
		}(time.Now())

		var data v1.TonIndexerEvent
		err := proto.Unmarshal(msg.Data, &data)
		if err != nil {
			termErr := msg.Term()
			if termErr != nil {
				s.logger.Error("tonIndexerHandler couldn't term", zap.Error(err), zap.Error(termErr))
			}

			return fmt.Errorf("tonIndexerHandler unmarshal error %w", err)
		}

		err = s.indexerSvc.TonIndexerEventHandler(ctx, &data)
		if err != nil {
			if nakErr := msg.Nak(); nakErr != nil {
				s.logger.Error("tonIndexerHandler: couldn't nak", zap.Error(err), zap.Error(nakErr))
			}

			return fmt.Errorf("tonIndexerHandler couldnt handle access in guild %w %v", err, &data)
		}

		if ackErr := msg.AckSync(); ackErr != nil {
			s.logger.Error("tonIndexerHandler: couldn't ack", zap.Error(ackErr))
		}

		return err
	}
}

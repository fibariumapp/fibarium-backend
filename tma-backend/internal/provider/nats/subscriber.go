package nats

import (
	"context"

	"tma-backend/internal/services/booster"
	"tma-backend/internal/services/indexer"
	"tma-backend/internal/services/matcher"
	"tma-backend/internal/services/referral"
	"tma-backend/internal/services/rewards"
	"tma-backend/internal/usecase/tgapp"

	"fibarium/go-kit/log"
	metricsSvc "fibarium/go-kit/monitoring"
	"fibarium/go-kit/queue/nats"
	"fibarium/go-kit/queue/nats/mw"
	"fibarium/go-kit/queue/nats/subscription"

	"github.com/pkg/errors"
	"golang.org/x/sync/errgroup"
)

type Subscriber struct {
	matcherSvc    *matcher.Service
	rewardSvc     *rewards.Service
	referralSvc   *referral.Service
	appSvc        *tgapp.Service
	indexerSvc    *indexer.Service
	boosterSvc    *booster.Service
	logger        *log.Logger
	metricsList   *metricsList
	metricsSvc    *metricsSvc.Metrics
	subscriptions []*subscription.Subscription
	cfg           nats.Config
}

func NewSubscriber(
	cfg nats.Config,
	logger *log.Logger,
	appSvc *tgapp.Service,
	metricsSvc *metricsSvc.Metrics,
	matcherSvc *matcher.Service,
	rewardSvc *rewards.Service,
	referralSvc *referral.Service,
	indexerSvc *indexer.Service,
	boosterSvc *booster.Service,
) *Subscriber {
	return &Subscriber{
		logger:      logger,
		cfg:         cfg,
		appSvc:      appSvc,
		matcherSvc:  matcherSvc,
		metricsSvc:  metricsSvc,
		rewardSvc:   rewardSvc,
		referralSvc: referralSvc,
		indexerSvc:  indexerSvc,
		boosterSvc:  boosterSvc,
	}
}

func (s *Subscriber) Start(ctx context.Context) error {
	s.createMetrics()

	handlers := createHandlers()
	s.subscriptions = make([]*subscription.Subscription, 0, len(handlers))
	for _, h := range handlers {
		sub, err := subscription.NewSubscription(
			s.cfg,
			s.logger,
			h.stream,
			h.durable,
			h.subject,
			h.pullInterval,
			s.cfg.GracePeriod,
			h.workers,
			mw.Panic(s.logger)(mw.Timeout(h.timeout)(h.handler(s))),
		)
		if err != nil {
			return err
		}

		err = sub.Start(ctx)
		if err != nil {
			return err
		}

		s.subscriptions = append(s.subscriptions, sub)
	}

	return nil
}

func (s *Subscriber) Stop(ctx context.Context) error {
	g, _ := errgroup.WithContext(ctx)

	for _, sub := range s.subscriptions {
		s := sub
		g.Go(func() error {
			return s.Stop()
		})
	}

	if err := g.Wait(); err != nil {
		return errors.WithStack(err)
	}

	return nil
}

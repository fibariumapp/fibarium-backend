package nats

import (
	"github.com/prometheus/client_golang/prometheus"
)

var promLabel = prometheus.Labels{}

type metricsList struct {
	matcherHandlerDuration *prometheus.HistogramVec
	matcherHandlerTotal    *prometheus.CounterVec

	rewardsAchievementsHandlerDuration *prometheus.HistogramVec
	rewardsAchievementsHandlerTotal    *prometheus.CounterVec

	referralHandlerDuration *prometheus.HistogramVec
	referralHandlerTotal    *prometheus.CounterVec

	usersProfileHandlerDuration *prometheus.HistogramVec
	usersProfileHandlerTotal    *prometheus.CounterVec

	tonIndexerHandlerDuration *prometheus.HistogramVec
	tonIndexerHandlerTotal    *prometheus.CounterVec

	boosterUserEventHandlerDuration *prometheus.HistogramVec
	boosterUserEventHandlerTotal    *prometheus.CounterVec
}

const (
	namespace         = "nats"
	matcherSubsystem  = "matcher"
	rewardsSubsystem  = "rewards"
	referralSubsystem = "referrals"
	indexerSubsystem  = "indexer"
	usersSubsystem    = "users"
)

func (s *Subscriber) createMetrics() {
	s.metricsList = &metricsList{}

	s.metricsList.matcherHandlerDuration = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Namespace: namespace,
			Subsystem: matcherSubsystem,
			Name:      "check_guild_access_duration_seconds",
			Help:      "check guild access handler duration.",
		}, []string{"handler"},
	)
	s.metricsSvc.MustRegister(s.metricsList.matcherHandlerDuration)

	s.metricsList.matcherHandlerTotal = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Namespace: namespace,
			Subsystem: matcherSubsystem,
			Name:      "check_guild_access_total",
			Help:      "check guild access total",
		}, []string{"handler"},
	)
	s.metricsSvc.MustRegister(s.metricsList.matcherHandlerTotal)

	s.metricsList.rewardsAchievementsHandlerDuration = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Namespace: namespace,
			Subsystem: rewardsSubsystem,
			Name:      "achievements_duration_seconds",
			Help:      "rewards achievements handler duration.",
		}, []string{},
	)
	s.metricsSvc.MustRegister(s.metricsList.rewardsAchievementsHandlerDuration)

	s.metricsList.rewardsAchievementsHandlerTotal = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Namespace: namespace,
			Subsystem: rewardsSubsystem,
			Name:      "achievements_total",
			Help:      "rewards achievements total",
		},
		[]string{},
	)
	s.metricsSvc.MustRegister(s.metricsList.rewardsAchievementsHandlerTotal)

	s.metricsList.referralHandlerDuration = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Namespace: namespace,
			Subsystem: referralSubsystem,
			Name:      "handler_duration_seconds",
			Help:      "referral handler duration.",
		}, []string{"handler"},
	)
	s.metricsSvc.MustRegister(s.metricsList.referralHandlerDuration)

	s.metricsList.referralHandlerTotal = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Namespace: namespace,
			Subsystem: referralSubsystem,
			Name:      "total",
			Help:      "referral handler total",
		}, []string{"handler"},
	)
	s.metricsSvc.MustRegister(s.metricsList.referralHandlerTotal)

	s.metricsList.usersProfileHandlerDuration = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Namespace: namespace,
			Subsystem: usersSubsystem,
			Name:      "profile_update_duration_seconds",
			Help:      "profile update handler duration.",
		}, []string{},
	)
	s.metricsSvc.MustRegister(s.metricsList.usersProfileHandlerDuration)

	s.metricsList.usersProfileHandlerTotal = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Namespace: namespace,
			Subsystem: usersSubsystem,
			Name:      "profile_update_total",
			Help:      "profile update total",
		},
		[]string{},
	)
	s.metricsSvc.MustRegister(s.metricsList.usersProfileHandlerTotal)

	s.metricsList.tonIndexerHandlerDuration = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Namespace: namespace,
			Subsystem: indexerSubsystem,
			Name:      "ton_indexer_duration_seconds",
			Help:      "ton indexer handler duration.",
		}, []string{},
	)
	s.metricsSvc.MustRegister(s.metricsList.tonIndexerHandlerDuration)

	s.metricsList.tonIndexerHandlerTotal = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Namespace: namespace,
			Subsystem: indexerSubsystem,
			Name:      "ton_indexer_total",
			Help:      "ton indexer total",
		},
		[]string{},
	)
	s.metricsSvc.MustRegister(s.metricsList.tonIndexerHandlerTotal)
}

package middleware

import (
	"fibarium/go-kit/monitoring"

	"github.com/prometheus/client_golang/prometheus"
)

type Metrics struct {
	ReqInFlight  prometheus.Gauge
	ReqTotal     *prometheus.CounterVec
	ReqDuration  *prometheus.HistogramVec
	defaultLabel prometheus.Labels
}

const (
	subsystem = "transport"
)

func NewMetrics(service monitoring.MetricsService, namespace string) *Metrics {
	metrics := &Metrics{defaultLabel: prometheus.Labels{}}

	metrics.ReqInFlight = prometheus.NewGauge(
		prometheus.GaugeOpts{
			Namespace: namespace,
			Subsystem: subsystem,
			Name:      "http_requests_in_flight",
			Help:      "Amount of currently processing API requests.",
		},
	)
	service.MustRegister(metrics.ReqInFlight)

	metrics.ReqTotal = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Namespace: namespace,
			Subsystem: subsystem,
			Name:      "http_requests_total",
			Help:      "Amount of processed API requests.",
		},
		[]string{ResourceLabel, MethodLabel, CodeLabel},
	)
	service.MustRegister(metrics.ReqTotal)

	metrics.ReqDuration = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Namespace: namespace,
			Subsystem: subsystem,
			Name:      "http_request_duration_seconds",
			Help:      "API request latency distributions.",
		},
		[]string{ResourceLabel, MethodLabel, CodeLabel},
	)
	service.MustRegister(metrics.ReqDuration)

	return metrics
}
